package tgbot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultRetryInitialDelay = 200 * time.Millisecond
	defaultRetryMaxDelay     = 5 * time.Second
)

// RequestEvent contains safe metadata for one Telegram request attempt. It
// never contains the bot token, request URL, request parameters, or body.
type RequestEvent struct {
	Method       string
	Attempt      int
	Upload       bool
	Replayable   bool
	StatusCode   int
	APIErrorCode int
	RetryAfter   time.Duration
	Duration     time.Duration
	Err          error
}

// RequestObserver observes completed Telegram request attempts.
type RequestObserver func(RequestEvent)

// RetryAttempt contains the safe request outcome passed to a RetryPolicy.
type RetryAttempt struct {
	Method       string
	Attempt      int
	Upload       bool
	Replayable   bool
	StatusCode   int
	APIErrorCode int
	RetryAfter   time.Duration
	NetworkError bool
	Err          error
}

// RetryPolicy decides whether another request attempt should be made.
//
// WARNING: Telegram methods can have side effects. A retry can repeat an
// operation that Telegram completed when its response was lost. Callers must
// decide which methods are safe to retry and opt in explicitly.
type RetryPolicy interface {
	ShouldRetry(RetryAttempt) (retry bool, delay time.Duration)
}

// RetryPolicyFunc adapts a function to RetryPolicy.
type RetryPolicyFunc func(RetryAttempt) (retry bool, delay time.Duration)

// ShouldRetry implements RetryPolicy.
func (fn RetryPolicyFunc) ShouldRetry(attempt RetryAttempt) (bool, time.Duration) {
	if fn == nil {
		return false, 0
	}
	return fn(attempt)
}

// ExponentialRetryPolicy retries rate limits, server failures, and network
// errors with bounded exponential backoff. MaxAttempts includes the initial
// request. Jitter is the fraction, between 0 and 1, randomly subtracted from
// the calculated delay. Telegram retry_after values take precedence over the
// exponential delay and aren't capped or jittered.
//
// WARNING: This policy doesn't distinguish read-only from side-effecting
// methods. Wrap it in RetryPolicyFunc when retries must be limited by method.
type ExponentialRetryPolicy struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Jitter       float64
}

// ShouldRetry implements RetryPolicy.
func (policy ExponentialRetryPolicy) ShouldRetry(attempt RetryAttempt) (bool, time.Duration) {
	if policy.MaxAttempts <= 1 || attempt.Attempt >= policy.MaxAttempts || !attempt.Replayable {
		return false, 0
	}
	if errors.Is(attempt.Err, context.Canceled) || errors.Is(attempt.Err, context.DeadlineExceeded) {
		return false, 0
	}

	rateLimited := attempt.StatusCode == http.StatusTooManyRequests || attempt.APIErrorCode == http.StatusTooManyRequests
	serverFailure := attempt.StatusCode >= http.StatusInternalServerError && attempt.StatusCode < 600 ||
		attempt.APIErrorCode >= http.StatusInternalServerError && attempt.APIErrorCode < 600
	if !rateLimited && !serverFailure && !attempt.NetworkError {
		return false, 0
	}
	if rateLimited && attempt.RetryAfter > 0 {
		return true, attempt.RetryAfter
	}

	return true, policy.exponentialDelay(attempt.Attempt)
}

func (policy ExponentialRetryPolicy) exponentialDelay(attempt int) time.Duration {
	initialDelay := policy.InitialDelay
	if initialDelay <= 0 {
		initialDelay = defaultRetryInitialDelay
	}
	maxDelay := policy.MaxDelay
	if maxDelay <= 0 {
		maxDelay = defaultRetryMaxDelay
	}
	if initialDelay > maxDelay {
		initialDelay = maxDelay
	}

	delay := initialDelay
	for exponent := 1; exponent < attempt; exponent++ {
		if delay >= maxDelay || delay > maxDelay/2 {
			delay = maxDelay
			break
		}
		delay *= 2
	}
	if delay > maxDelay {
		delay = maxDelay
	}

	jitter := policy.Jitter
	if jitter <= 0 {
		return delay
	}
	if jitter > 1 {
		jitter = 1
	}
	return time.Duration(float64(delay) * (1 - rand.Float64()*jitter))
}

type requestConfig struct {
	observer    RequestObserver
	logger      *slog.Logger
	retryPolicy RetryPolicy
}

// WithRequestObserver registers an observer for safe per-attempt metadata.
func WithRequestObserver(observer RequestObserver) BotOption {
	return func(bot *Bot) {
		bot.request.observer = observer
	}
}

// WithLogger sets the structured logger used when WithDebug is enabled.
func WithLogger(logger *slog.Logger) BotOption {
	return func(bot *Bot) {
		if logger != nil {
			bot.request.logger = logger
		}
	}
}

// WithRetryPolicy enables request retries with the supplied policy. The
// default is nil and performs exactly one attempt.
//
// WARNING: Retrying side-effecting Telegram methods can duplicate operations
// when Telegram completed a request but its response was lost. The caller is
// responsible for deciding whether and where retries are appropriate.
func WithRetryPolicy(policy RetryPolicy) BotOption {
	return func(bot *Bot) {
		bot.request.retryPolicy = policy
	}
}

func (bot *Bot) configureRequestLogger() {
	if bot.request.logger != nil {
		return
	}
	if bot.debug {
		bot.request.logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
		return
	}
	bot.request.logger = slog.Default()
}

func (bot *Bot) call(ctx context.Context, method string, params any, result any) error {
	if bot == nil {
		return fmt.Errorf("telegram bot client is nil")
	}
	if strings.TrimSpace(bot.token) == "" {
		return fmt.Errorf("telegram bot token is empty")
	}
	methodName := strings.TrimSpace(method)
	if methodName == "" {
		return fmt.Errorf("telegram method is empty")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	plan, err := buildBotRequestPlan(params)
	if err != nil {
		return err
	}
	ctx, cancel := bot.withDefaultRequestTimeout(ctx, methodName, params, plan.upload)
	defer cancel()

	requestURL := fmt.Sprintf("%s/bot%s/%s", bot.apiURL, bot.token, methodName)
	for attempt := 1; ; attempt++ {
		started := time.Now()
		outcome := bot.executeRequestAttempt(ctx, requestURL, methodName, plan, result)
		safeErr := safeRequestError(outcome)
		event := RequestEvent{
			Method:       safeRequestMethod(methodName, bot.token),
			Attempt:      attempt,
			Upload:       plan.upload,
			Replayable:   plan.replayable,
			StatusCode:   outcome.statusCode,
			APIErrorCode: outcome.apiErrorCode,
			RetryAfter:   outcome.retryAfter,
			Duration:     time.Since(started),
			Err:          safeErr,
		}
		bot.reportRequestEvent(ctx, event)

		if outcome.err == nil {
			return nil
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if bot.request.retryPolicy == nil || !plan.replayable {
			return outcome.err
		}

		retry, delay := bot.request.retryPolicy.ShouldRetry(RetryAttempt{
			Method:       event.Method,
			Attempt:      attempt,
			Upload:       event.Upload,
			Replayable:   event.Replayable,
			StatusCode:   event.StatusCode,
			APIErrorCode: event.APIErrorCode,
			RetryAfter:   event.RetryAfter,
			NetworkError: outcome.networkError,
			Err:          safeErr,
		})
		if !retry {
			return outcome.err
		}
		if !sleepWithContext(ctx, delay) {
			return ctx.Err()
		}
	}
}

type requestAttemptOutcome struct {
	statusCode   int
	apiErrorCode int
	retryAfter   time.Duration
	networkError bool
	err          error
}

func (bot *Bot) executeRequestAttempt(
	ctx context.Context,
	requestURL string,
	methodName string,
	plan *botRequestPlan,
	result any,
) requestAttemptOutcome {
	body := plan.newBody()
	var bodyReader io.Reader
	if body != nil {
		bodyReader = body.reader
	}

	httpMethod := http.MethodGet
	if plan.hasBody {
		httpMethod = http.MethodPost
	}
	request, err := http.NewRequestWithContext(ctx, httpMethod, requestURL, bodyReader)
	if err != nil {
		if body != nil {
			_ = body.finish()
		}
		return newRequestAttemptOutcome(0, false, fmt.Errorf("build telegram request: %w", err))
	}
	if httpMethod == http.MethodPost {
		request.Header.Set("Content-Type", body.contentType)
	}

	response, requestErr := bot.client.Do(request)
	var bodyErr error
	if body != nil {
		bodyErr = body.finish()
	}
	if meaningfulMultipartError(bodyErr, ctx) {
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		return newRequestAttemptOutcome(0, false, fmt.Errorf("stream telegram multipart request: %w", bodyErr))
	}
	if requestErr != nil {
		return newRequestAttemptOutcome(0, true, fmt.Errorf("send telegram request: %w", requestErr))
	}
	if response == nil || response.Body == nil {
		return newRequestAttemptOutcome(0, true, fmt.Errorf("send telegram request: empty response"))
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, defaultBotResponseBodySize))
	if err != nil {
		return newRequestAttemptOutcome(response.StatusCode, true, fmt.Errorf("read telegram response: %w", err))
	}

	var envelope APIResponse
	var envelopeErr error
	if len(responseBody) > 0 {
		envelopeErr = json.Unmarshal(responseBody, &envelope)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return newRequestAttemptOutcome(response.StatusCode, false, buildBotAPIError(response.StatusCode, envelope, responseBody))
	}
	if len(responseBody) == 0 {
		return requestAttemptOutcome{statusCode: response.StatusCode}
	}
	if envelopeErr != nil {
		return newRequestAttemptOutcome(response.StatusCode, false, fmt.Errorf("decode telegram envelope: %w", envelopeErr))
	}
	if !envelope.OK {
		return newRequestAttemptOutcome(response.StatusCode, false, buildBotAPIError(response.StatusCode, envelope, responseBody))
	}
	if result == nil || len(envelope.Result) == 0 {
		return requestAttemptOutcome{statusCode: response.StatusCode}
	}
	if handled, err := decodeIntoKnownUnionResult(result, envelope.Result); handled {
		if err != nil {
			return newRequestAttemptOutcome(response.StatusCode, false,
				fmt.Errorf("decode telegram union result for %s: %w", methodName, err))
		}
		return requestAttemptOutcome{statusCode: response.StatusCode}
	}
	if err := json.Unmarshal(envelope.Result, result); err != nil {
		return newRequestAttemptOutcome(response.StatusCode, false,
			fmt.Errorf("decode telegram result for %s: %w", methodName, err))
	}
	return requestAttemptOutcome{statusCode: response.StatusCode}
}

func newRequestAttemptOutcome(statusCode int, networkError bool, err error) requestAttemptOutcome {
	outcome := requestAttemptOutcome{
		statusCode:   statusCode,
		networkError: networkError,
		err:          err,
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		outcome.apiErrorCode = apiErr.Code
		if apiErr.RetryAfter > 0 {
			outcome.retryAfter = time.Duration(apiErr.RetryAfter) * time.Second
		}
	}
	return outcome
}

func safeRequestError(outcome requestAttemptOutcome) error {
	if outcome.err == nil {
		return nil
	}
	if errors.Is(outcome.err, context.Canceled) {
		return context.Canceled
	}
	if errors.Is(outcome.err, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	if outcome.apiErrorCode != 0 || outcome.statusCode != 0 {
		return errors.New("telegram API request failed")
	}
	if outcome.networkError {
		return errors.New("telegram network request failed")
	}
	return errors.New("telegram request failed")
}

func (bot *Bot) reportRequestEvent(ctx context.Context, event RequestEvent) {
	if bot.request.observer != nil {
		bot.request.observer(event)
	}
	if !bot.debug || bot.request.logger == nil {
		return
	}

	attrs := []any{
		"method", event.Method,
		"attempt", event.Attempt,
		"upload", event.Upload,
		"replayable", event.Replayable,
		"status", event.StatusCode,
		"api_error_code", event.APIErrorCode,
		"retry_after", event.RetryAfter,
		"duration", event.Duration,
	}
	if event.Err != nil {
		attrs = append(attrs, "error", event.Err.Error())
	}
	bot.request.logger.DebugContext(ctx, "telegram request", attrs...)
}

func redactToken(value, token string) string {
	if token == "" {
		return value
	}
	return strings.ReplaceAll(value, token, "[REDACTED]")
}

func safeRequestMethod(method, token string) string {
	redacted := redactToken(method, token)
	for _, char := range redacted {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '_' {
			continue
		}
		return "invalid"
	}
	return redacted
}

func sleepWithContext(ctx context.Context, delay time.Duration) bool {
	if delay <= 0 {
		select {
		case <-ctx.Done():
			return false
		default:
			return true
		}
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
