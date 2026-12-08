package tgbot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	defaultRetryInitialDelay = 200 * time.Millisecond
	defaultRetryMaxDelay     = 5 * time.Second
)

// ErrResponseTooLarge indicates that a Telegram API response body exceeded the
// configured response body size limit.
var ErrResponseTooLarge = errors.New("telegram response body exceeds limit")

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
	observer          RequestObserver
	logger            *slog.Logger
	retryPolicy       RetryPolicy
	responseBodyLimit int64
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

// WithResponseBodyLimit overrides the maximum JSON response body size read by
// Bot API calls (default 4 MiB). Non-positive values are ignored. Streaming
// downloads returned by Bot.DownloadFile are not subject to this limit.
func WithResponseBodyLimit(limit int64) BotOption {
	return func(bot *Bot) {
		if bot != nil && limit > 0 {
			bot.request.responseBodyLimit = limit
		}
	}
}

func (bot *Bot) effectiveResponseBodyLimit() int64 {
	if bot == nil || bot.request.responseBodyLimit <= 0 {
		return defaultBotResponseBodySize
	}
	return bot.request.responseBodyLimit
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
		return redactBotError(err, bot.token)
	}
	ctx, cancel := bot.withDefaultRequestTimeout(ctx, methodName, params, plan.upload)
	defer cancel()

	requestURL := fmt.Sprintf("%s/bot%s/%s", bot.apiURL, bot.token, methodName)
	for attempt := 1; ; attempt++ {
		started := time.Now()
		outcome := bot.executeRequestAttempt(ctx, requestURL, methodName, plan, result)
		outcome.err = redactBotError(outcome.err, bot.token)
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
		return newRequestAttemptOutcome(0, false,
			fmt.Errorf("build telegram request: %w", redactBotError(err, bot.token)))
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
		return newRequestAttemptOutcome(0, false,
			fmt.Errorf("stream telegram multipart request: %w", redactBotError(bodyErr, bot.token)))
	}
	if requestErr != nil {
		return newRequestAttemptOutcome(0, true,
			fmt.Errorf("send telegram request: %w", redactBotError(requestErr, bot.token)))
	}
	if response == nil || response.Body == nil {
		return newRequestAttemptOutcome(0, true, fmt.Errorf("send telegram request: empty response"))
	}
	defer response.Body.Close()

	limit := bot.effectiveResponseBodyLimit()
	responseBody, tooLarge, err := readBoundedResponseBody(response.Body, limit)
	if err != nil {
		return newRequestAttemptOutcome(response.StatusCode, true,
			fmt.Errorf("read telegram response: %w", redactBotError(err, bot.token)))
	}

	var envelope APIResponse
	var envelopeErr error
	if !tooLarge && len(responseBody) > 0 {
		envelopeErr = json.Unmarshal(responseBody, &envelope)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return newRequestAttemptOutcome(response.StatusCode, false,
			redactBotError(buildBotAPIError(response.StatusCode, envelope, responseBody), bot.token))
	}
	if tooLarge {
		return newRequestAttemptOutcome(response.StatusCode, false,
			fmt.Errorf("read telegram response for %s (%d-byte limit): %w",
				safeRequestMethod(methodName, bot.token), limit, ErrResponseTooLarge))
	}
	if len(responseBody) == 0 {
		return requestAttemptOutcome{statusCode: response.StatusCode}
	}
	if envelopeErr != nil {
		return newRequestAttemptOutcome(response.StatusCode, false,
			fmt.Errorf("decode telegram envelope: %w", redactBotError(envelopeErr, bot.token)))
	}
	if !envelope.OK {
		return newRequestAttemptOutcome(response.StatusCode, false,
			redactBotError(buildBotAPIError(response.StatusCode, envelope, responseBody), bot.token))
	}
	if result == nil || len(envelope.Result) == 0 {
		return requestAttemptOutcome{statusCode: response.StatusCode}
	}
	safeMethod := safeRequestMethod(methodName, bot.token)
	if handled, err := decodeIntoKnownUnionResult(result, envelope.Result); handled {
		if err != nil {
			return newRequestAttemptOutcome(response.StatusCode, false,
				fmt.Errorf("decode telegram union result for %s: %w", safeMethod, redactBotError(err, bot.token)))
		}
		return requestAttemptOutcome{statusCode: response.StatusCode}
	}
	if err := json.Unmarshal(envelope.Result, result); err != nil {
		return newRequestAttemptOutcome(response.StatusCode, false,
			fmt.Errorf("decode telegram result for %s: %w", safeMethod, redactBotError(err, bot.token)))
	}
	return requestAttemptOutcome{statusCode: response.StatusCode}
}

func readBoundedResponseBody(reader io.Reader, limit int64) ([]byte, bool, error) {
	if limit <= 0 {
		limit = defaultBotResponseBodySize
	}
	if limit == math.MaxInt64 {
		body, err := io.ReadAll(reader)
		return body, false, err
	}

	body, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, false, err
	}
	if int64(len(body)) > limit {
		return body[:limit], true, nil
	}
	return body, false, nil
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

func tokenRedactionVariants(token string) []string {
	if token == "" {
		return nil
	}
	variants := make([]string, 0, 5)
	addVariant := func(candidate string) {
		if candidate == "" {
			return
		}
		for _, existing := range variants {
			if existing == candidate {
				return
			}
		}
		variants = append(variants, candidate)
	}

	addVariant(token)
	pathEscaped := url.PathEscape(token)
	addVariant(pathEscaped)
	addVariant(lowerPercentHex(pathEscaped))
	queryEscaped := url.QueryEscape(token)
	addVariant(queryEscaped)
	addVariant(lowerPercentHex(queryEscaped))
	return variants
}

func lowerPercentHex(escaped string) string {
	if !strings.Contains(escaped, "%") {
		return escaped
	}
	bytesOut := []byte(escaped)
	for index := 0; index+2 < len(bytesOut); index++ {
		if bytesOut[index] != '%' {
			continue
		}
		for offset := 1; offset <= 2; offset++ {
			ch := bytesOut[index+offset]
			if ch >= 'A' && ch <= 'F' {
				bytesOut[index+offset] = ch + ('a' - 'A')
			}
		}
	}
	return string(bytesOut)
}

func containsToken(value, token string) bool {
	if value == "" || token == "" {
		return false
	}
	for _, variant := range tokenRedactionVariants(token) {
		if strings.Contains(value, variant) {
			return true
		}
	}
	return false
}

func redactToken(value, token string) string {
	if value == "" || token == "" {
		return value
	}
	redacted := value
	for _, variant := range tokenRedactionVariants(token) {
		redacted = strings.ReplaceAll(redacted, variant, "[REDACTED]")
	}
	return redacted
}

type redactedError struct {
	message string
	cause   error
}

func (err *redactedError) Error() string {
	return err.message
}

func (err *redactedError) Unwrap() error {
	return err.cause
}

type redactedMultiError struct {
	message string
	causes  []error
}

func (err *redactedMultiError) Error() string {
	return err.message
}

func (err *redactedMultiError) Unwrap() []error {
	return err.causes
}

func errorTreeContainsToken(err error, token string) bool {
	if err == nil || token == "" {
		return false
	}
	if containsToken(err.Error(), token) {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) && containsToken(urlErr.URL, token) {
		return true
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) && containsToken(apiErr.Message, token) {
		return true
	}
	return false
}

func redactBotError(err error, token string) error {
	if !errorTreeContainsToken(err, token) {
		return err
	}

	if urlErr, ok := err.(*url.Error); ok {
		return &url.Error{
			Op:  urlErr.Op,
			URL: redactToken(urlErr.URL, token),
			Err: redactBotError(urlErr.Err, token),
		}
	}
	if apiErr, ok := err.(*APIError); ok {
		cloned := *apiErr
		cloned.Message = redactToken(cloned.Message, token)
		return &cloned
	}
	if single, ok := err.(interface{ Unwrap() error }); ok {
		cause := redactBotError(single.Unwrap(), token)
		return &redactedError{
			message: redactToken(err.Error(), token),
			cause:   cause,
		}
	}
	if multi, ok := err.(interface{ Unwrap() []error }); ok {
		rawCauses := multi.Unwrap()
		causes := make([]error, len(rawCauses))
		for index, item := range rawCauses {
			causes[index] = redactBotError(item, token)
		}
		return &redactedMultiError{
			message: redactToken(err.Error(), token),
			causes:  causes,
		}
	}
	return errors.New(redactToken(err.Error(), token))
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
