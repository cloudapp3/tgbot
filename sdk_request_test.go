package tgbot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestDefaultRequestPolicyDoesNotRetry(t *testing.T) {
	var attempts atomic.Int32
	bot, err := NewBot("token", WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		attempts.Add(1)
		return requestTestResponse(http.StatusServiceUnavailable,
			`{"ok":false,"error_code":503,"description":"unavailable"}`), nil
	})}))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	err = bot.Call(context.Background(), "sendMessage", map[string]any{"text": "hello"}, nil)
	if err == nil {
		t.Fatal("Call() error = nil, want service error")
	}
	if got := attempts.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestExponentialRetryPolicy(t *testing.T) {
	policy := ExponentialRetryPolicy{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     150 * time.Millisecond,
	}

	tests := []struct {
		name      string
		attempt   RetryAttempt
		wantRetry bool
		wantDelay time.Duration
	}{
		{
			name: "rate limit retry after",
			attempt: RetryAttempt{
				Attempt:      1,
				Replayable:   true,
				APIErrorCode: http.StatusTooManyRequests,
				RetryAfter:   12 * time.Second,
			},
			wantRetry: true,
			wantDelay: 12 * time.Second,
		},
		{
			name: "HTTP server failure",
			attempt: RetryAttempt{
				Attempt:    1,
				Replayable: true,
				StatusCode: http.StatusServiceUnavailable,
			},
			wantRetry: true,
			wantDelay: 100 * time.Millisecond,
		},
		{
			name: "API server failure capped",
			attempt: RetryAttempt{
				Attempt:      2,
				Replayable:   true,
				APIErrorCode: http.StatusBadGateway,
			},
			wantRetry: true,
			wantDelay: 150 * time.Millisecond,
		},
		{
			name: "network failure",
			attempt: RetryAttempt{
				Attempt:      1,
				Replayable:   true,
				NetworkError: true,
			},
			wantRetry: true,
			wantDelay: 100 * time.Millisecond,
		},
		{
			name: "client failure",
			attempt: RetryAttempt{
				Attempt:    1,
				Replayable: true,
				StatusCode: http.StatusBadRequest,
			},
		},
		{
			name: "outside server failure range",
			attempt: RetryAttempt{
				Attempt:      1,
				Replayable:   true,
				APIErrorCode: 600,
			},
		},
		{
			name: "non replayable",
			attempt: RetryAttempt{
				Attempt:      1,
				NetworkError: true,
			},
		},
		{
			name: "attempts exhausted",
			attempt: RetryAttempt{
				Attempt:      3,
				Replayable:   true,
				NetworkError: true,
			},
		},
		{
			name: "context canceled",
			attempt: RetryAttempt{
				Attempt:      1,
				Replayable:   true,
				NetworkError: true,
				Err:          context.Canceled,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			retry, delay := policy.ShouldRetry(test.attempt)
			if retry != test.wantRetry {
				t.Fatalf("retry = %t, want %t", retry, test.wantRetry)
			}
			if delay != test.wantDelay {
				t.Fatalf("delay = %v, want %v", delay, test.wantDelay)
			}
		})
	}
}

func TestExponentialRetryPolicyJitterBounds(t *testing.T) {
	policy := ExponentialRetryPolicy{
		MaxAttempts:  2,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     time.Second,
		Jitter:       0.25,
	}

	retry, delay := policy.ShouldRetry(RetryAttempt{
		Attempt:      1,
		Replayable:   true,
		NetworkError: true,
	})
	if !retry {
		t.Fatal("retry = false, want true")
	}
	if min, max := 75*time.Millisecond, 100*time.Millisecond; delay < min || delay > max {
		t.Fatalf("delay = %v, want in [%v, %v]", delay, min, max)
	}
}

func TestRequestRetriesRateLimit(t *testing.T) {
	var attempts atomic.Int32
	var policyAttempts []RetryAttempt
	var events []RequestEvent
	bot, err := NewBot("token",
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			if attempts.Add(1) == 1 {
				return requestTestResponse(http.StatusOK,
					`{"ok":false,"error_code":429,"description":"slow down","parameters":{"retry_after":19}}`), nil
			}
			return okTelegramResponse(), nil
		})}),
		WithRetryPolicy(RetryPolicyFunc(func(attempt RetryAttempt) (bool, time.Duration) {
			policyAttempts = append(policyAttempts, attempt)
			return attempt.Attempt == 1, 0
		})),
		WithRequestObserver(func(event RequestEvent) {
			events = append(events, event)
		}),
	)
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	if err := bot.Call(context.Background(), "sendMessage", map[string]any{"text": "hello"}, nil); err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if got := attempts.Load(); got != 2 {
		t.Fatalf("attempts = %d, want 2", got)
	}
	if len(policyAttempts) != 1 {
		t.Fatalf("policy attempts = %d, want 1", len(policyAttempts))
	}
	if got := policyAttempts[0].APIErrorCode; got != http.StatusTooManyRequests {
		t.Errorf("APIErrorCode = %d, want 429", got)
	}
	if got := policyAttempts[0].RetryAfter; got != 19*time.Second {
		t.Errorf("RetryAfter = %v, want 19s", got)
	}
	if len(events) != 2 {
		t.Fatalf("events = %d, want 2", len(events))
	}
	if got := events[0].StatusCode; got != http.StatusOK {
		t.Errorf("first event StatusCode = %d, want 200", got)
	}
	if got := events[0].APIErrorCode; got != http.StatusTooManyRequests {
		t.Errorf("first event APIErrorCode = %d, want 429", got)
	}
	if got := events[0].RetryAfter; got != 19*time.Second {
		t.Errorf("first event RetryAfter = %v, want 19s", got)
	}
	if events[1].StatusCode != http.StatusOK || events[1].APIErrorCode != 0 || events[1].Err != nil {
		t.Errorf("success event = %+v", events[1])
	}
}

func TestRequestRetriesServerAndNetworkFailures(t *testing.T) {
	tests := []struct {
		name     string
		firstErr bool
	}{
		{name: "server failure"},
		{name: "network failure", firstErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var attempts atomic.Int32
			bot, err := NewBot("token",
				WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					if attempts.Add(1) == 1 {
						if test.firstErr {
							return nil, errors.New("temporary network failure")
						}
						return requestTestResponse(http.StatusServiceUnavailable,
							`{"ok":false,"error_code":503,"description":"unavailable"}`), nil
					}
					return okTelegramResponse(), nil
				})}),
				WithRetryPolicy(ExponentialRetryPolicy{
					MaxAttempts:  2,
					InitialDelay: time.Nanosecond,
					MaxDelay:     time.Nanosecond,
				}),
			)
			if err != nil {
				t.Fatalf("NewBot() error = %v", err)
			}

			if err := bot.Call(context.Background(), "getMe", nil, nil); err != nil {
				t.Fatalf("Call() error = %v", err)
			}
			if got := attempts.Load(); got != 2 {
				t.Fatalf("attempts = %d, want 2", got)
			}
		})
	}
}

func TestExponentialRetryPolicyMaxAttemptsIncludesInitialRequest(t *testing.T) {
	var attempts atomic.Int32
	bot, err := NewBot("token",
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			attempts.Add(1)
			return requestTestResponse(http.StatusServiceUnavailable,
				`{"ok":false,"error_code":503,"description":"unavailable"}`), nil
		})}),
		WithRetryPolicy(ExponentialRetryPolicy{
			MaxAttempts:  3,
			InitialDelay: time.Nanosecond,
			MaxDelay:     time.Nanosecond,
		}),
	)
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	if err := bot.Call(context.Background(), "getMe", nil, nil); err == nil {
		t.Fatal("Call() error = nil, want service error")
	}
	if got := attempts.Load(); got != 3 {
		t.Fatalf("attempts = %d, want 3", got)
	}
}

func TestRetrySleepHonorsCancellation(t *testing.T) {
	policyCalled := make(chan struct{})
	var attempts atomic.Int32
	bot, err := NewBot("token",
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			attempts.Add(1)
			return requestTestResponse(http.StatusServiceUnavailable,
				`{"ok":false,"error_code":503,"description":"unavailable"}`), nil
		})}),
		WithRetryPolicy(RetryPolicyFunc(func(RetryAttempt) (bool, time.Duration) {
			close(policyCalled)
			return true, time.Hour
		})),
	)
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- bot.Call(ctx, "getMe", nil, nil)
	}()
	select {
	case <-policyCalled:
	case <-time.After(time.Second):
		t.Fatal("retry policy was not called")
	}
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Call() error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Call() did not stop after cancellation")
	}
	if got := attempts.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestRequestObserverAndLoggerRedactSecrets(t *testing.T) {
	const (
		token  = "123456:super-secret-token"
		secret = "private-message-text"
	)
	var events []RequestEvent
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	bot, err := NewBot(token,
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			body, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				return nil, readErr
			}
			return nil, fmt.Errorf("failed URL %s with body %s", request.URL.String(), body)
		})}),
		WithRequestObserver(func(event RequestEvent) {
			events = append(events, event)
		}),
		WithLogger(logger),
		WithDebug(true),
	)
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	err = bot.Call(context.Background(), "sendMessage", map[string]any{"text": secret}, nil)
	if err == nil {
		t.Fatal("Call() error = nil, want transport error")
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	event := events[0]
	if event.Method != "sendMessage" || event.Attempt != 1 || event.Upload || !event.Replayable || event.StatusCode != 0 {
		t.Fatalf("event = %+v", event)
	}
	if event.Duration <= 0 {
		t.Errorf("Duration = %v, want positive", event.Duration)
	}
	if event.Err == nil {
		t.Fatal("Err = nil")
	}

	observed := fmt.Sprintf("%+v", event)
	logged := logs.String()
	for _, leaked := range []string{token, secret, "/bot" + token} {
		if strings.Contains(observed, leaked) {
			t.Errorf("observer leaked %q in %q", leaked, observed)
		}
		if strings.Contains(logged, leaked) {
			t.Errorf("logger leaked %q in %q", leaked, logged)
		}
	}
	for _, expected := range []string{`"method":"sendMessage"`, `"attempt":1`, `"replayable":true`} {
		if !strings.Contains(logged, expected) {
			t.Errorf("structured log %q does not contain %q", logged, expected)
		}
	}
}

func TestRequestObserverDoesNotExposeInvalidMethodFragments(t *testing.T) {
	var event RequestEvent
	bot, err := NewBot("token",
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("transport failed")
		})}),
		WithRequestObserver(func(observed RequestEvent) {
			event = observed
		}),
	)
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	if err := bot.Call(context.Background(), "sendMessage?secret=value", nil, nil); err == nil {
		t.Fatal("Call() error = nil, want transport error")
	}
	if event.Method != "invalid" {
		t.Fatalf("observer Method = %q, want invalid", event.Method)
	}
}

func TestReaderUploadIsNeverRetried(t *testing.T) {
	var attempts atomic.Int32
	var policyCalls atomic.Int32
	var events []RequestEvent
	bot, err := NewBot("token",
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			attempts.Add(1)
			_, _ = io.Copy(io.Discard, request.Body)
			return nil, errors.New("temporary network failure")
		})}),
		WithRetryPolicy(RetryPolicyFunc(func(RetryAttempt) (bool, time.Duration) {
			policyCalls.Add(1)
			return true, 0
		})),
		WithRequestObserver(func(event RequestEvent) {
			events = append(events, event)
		}),
	)
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	err = bot.Call(context.Background(), "sendDocument", struct {
		Document InputFile `json:"document"`
	}{Document: FileFromReader("document.txt", strings.NewReader("content"))}, nil)
	if err == nil {
		t.Fatal("Call() error = nil, want transport error")
	}
	if got := attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1", got)
	}
	if got := policyCalls.Load(); got != 0 {
		t.Errorf("policy calls = %d, want 0", got)
	}
	if len(events) != 1 || !events[0].Upload || events[0].Replayable {
		t.Fatalf("events = %+v, want one non-replayable upload", events)
	}
}

func TestPathUploadCanBeRetried(t *testing.T) {
	path := filepath.Join(t.TempDir(), "document.txt")
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	var attempts atomic.Int32
	var bodies [][]byte
	bot, err := NewBot("token",
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			body, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				return nil, readErr
			}
			bodies = append(bodies, body)
			if attempts.Add(1) == 1 {
				return requestTestResponse(http.StatusServiceUnavailable,
					`{"ok":false,"error_code":503,"description":"unavailable"}`), nil
			}
			return okTelegramResponse(), nil
		})}),
		WithRetryPolicy(ExponentialRetryPolicy{
			MaxAttempts:  2,
			InitialDelay: time.Nanosecond,
			MaxDelay:     time.Nanosecond,
		}),
	)
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	err = bot.Call(context.Background(), "sendDocument", struct {
		Document InputFile `json:"document"`
	}{Document: FileFromPath(path)}, nil)
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if got := attempts.Load(); got != 2 {
		t.Fatalf("attempts = %d, want 2", got)
	}
	if len(bodies) != 2 {
		t.Fatalf("multipart bodies = %d, want 2", len(bodies))
	}
	for index, body := range bodies {
		if !bytes.Contains(body, []byte("content")) {
			t.Errorf("multipart body %d does not contain the file content", index+1)
		}
	}
}

func TestRetriesShareOneDefaultDeadline(t *testing.T) {
	var attempts atomic.Int32
	var deadlines []time.Time
	var deadlinesMu sync.Mutex
	bot, err := NewBot("token", WithRetryPolicy(RetryPolicyFunc(func(attempt RetryAttempt) (bool, time.Duration) {
		return attempt.Attempt == 1, 0
	})))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	bot.client.Transport = roundTripFunc(func(request *http.Request) (*http.Response, error) {
		deadline, ok := request.Context().Deadline()
		if !ok {
			t.Error("request context has no deadline")
		}
		deadlinesMu.Lock()
		deadlines = append(deadlines, deadline)
		deadlinesMu.Unlock()
		if attempts.Add(1) == 1 {
			return requestTestResponse(http.StatusServiceUnavailable,
				`{"ok":false,"error_code":503,"description":"unavailable"}`), nil
		}
		return okTelegramResponse(), nil
	})

	if err := bot.Call(context.Background(), "getMe", nil, nil); err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if len(deadlines) != 2 {
		t.Fatalf("deadlines = %d, want 2", len(deadlines))
	}
	if !deadlines[0].Equal(deadlines[1]) {
		t.Fatalf("attempt deadlines differ: %v != %v", deadlines[0], deadlines[1])
	}
	assertRemainingTimeout(t, deadlines[0], defaultBotRequestTimeout)
}

func requestTestResponse(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestReturnedErrorsRedactBotTokenAndPreserveUnwrap(t *testing.T) {
	const token = "123456789:SUPER_SECRET_BOT_TOKEN"

	assertNoTokenLeak := func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("error = nil")
		}
		formatted := fmt.Sprintf("%v | %+v", err, err)
		for _, forbidden := range []string{
			token,
			"SUPER_SECRET_BOT_TOKEN",
			"123456789%3ASUPER_SECRET_BOT_TOKEN",
			"123456789%3aSUPER_SECRET_BOT_TOKEN",
		} {
			if strings.Contains(formatted, forbidden) {
				t.Fatalf("returned error leaked %q in %q", forbidden, formatted)
			}
		}
	}

	t.Run("real net/http url.Error redacts URL and preserves url.Error unwrap", func(t *testing.T) {
		bot, err := NewBot(token, WithAPIURL("http://127.0.0.1:1"))
		if err != nil {
			t.Fatalf("NewBot() error = %v", err)
		}
		_, err = bot.GetMe(context.Background(), &GetMeParams{})
		assertNoTokenLeak(t, err)

		var urlErr *url.Error
		if !errors.As(err, &urlErr) {
			t.Fatalf("Call() error = %v, want *url.Error in unwrap chain", err)
		}
		if strings.Contains(urlErr.URL, "SUPER_SECRET_BOT_TOKEN") || !strings.Contains(urlErr.URL, "[REDACTED]") {
			t.Fatalf("urlErr.URL = %q, want redacted URL", urlErr.URL)
		}
	})

	t.Run("wrapped sentinel and multi-error preserve errors.Is while redacting raw and escaped tokens", func(t *testing.T) {
		sentinelA := errors.New("upstream proxy reset")
		sentinelB := errors.New("secondary transport fault")
		bot, err := NewBot(token, WithHTTPClient(&http.Client{
			Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
				escapedLower := strings.ReplaceAll(request.URL.String(), ":", "%3a")
				return nil, errors.Join(
					fmt.Errorf("primary %s: %w", request.URL.String(), sentinelA),
					fmt.Errorf("escaped %s: %w", escapedLower, sentinelB),
				)
			}),
		}))
		if err != nil {
			t.Fatalf("NewBot() error = %v", err)
		}

		err = bot.Call(context.Background(), "getMe", nil, nil)
		assertNoTokenLeak(t, err)
		if !errors.Is(err, sentinelA) || !errors.Is(err, sentinelB) {
			t.Fatalf("Call() error = %v, want errors.Is for both sentinels", err)
		}
	})

	t.Run("non-JSON HTTP gateway body echoing token is redacted in APIError", func(t *testing.T) {
		bot, err := NewBot(token, WithHTTPClient(&http.Client{
			Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
				return requestTestResponse(http.StatusBadGateway,
					fmt.Sprintf("<html>502 Bad Gateway: %s</html>", request.URL.String())), nil
			}),
		}))
		if err != nil {
			t.Fatalf("NewBot() error = %v", err)
		}

		err = bot.Call(context.Background(), "sendMessage", map[string]any{"chat_id": 1, "text": "hi"}, nil)
		assertNoTokenLeak(t, err)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadGateway {
			t.Fatalf("Call() error = %v, want 502 *APIError", err)
		}
		if !strings.Contains(apiErr.Message, "[REDACTED]") {
			t.Fatalf("APIError.Message = %q, want [REDACTED]", apiErr.Message)
		}
	})
}

func TestResponseBodyLimitOverflowDetection(t *testing.T) {
	const exactBody = `{"ok":true,"result":true}`
	limit := int64(len(exactBody))

	t.Run("exact limit succeeds", func(t *testing.T) {
		bot, err := NewBot("token",
			WithResponseBodyLimit(limit),
			WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return requestTestResponse(http.StatusOK, exactBody), nil
			})}),
		)
		if err != nil {
			t.Fatalf("NewBot() error = %v", err)
		}
		var ok bool
		if err := bot.Call(context.Background(), "getMe", nil, &ok); err != nil {
			t.Fatalf("Call() at exact limit error = %v", err)
		}
		if !ok {
			t.Fatal("result = false, want true")
		}
	})

	t.Run("limit+1 on 200 OK returns ErrResponseTooLarge without retrying", func(t *testing.T) {
		var attempts atomic.Int32
		oversized := `{"ok":true,"result":"` + strings.Repeat("a", int(limit)) + `"}`
		bot, err := NewBot("token",
			WithResponseBodyLimit(limit),
			WithRetryPolicy(ExponentialRetryPolicy{
				MaxAttempts:  3,
				InitialDelay: time.Nanosecond,
				MaxDelay:     time.Nanosecond,
			}),
			WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				attempts.Add(1)
				return requestTestResponse(http.StatusOK, oversized), nil
			})}),
		)
		if err != nil {
			t.Fatalf("NewBot() error = %v", err)
		}

		err = bot.Call(context.Background(), "getUpdates", nil, nil)
		if !errors.Is(err, ErrResponseTooLarge) {
			t.Fatalf("Call() error = %v, want ErrResponseTooLarge", err)
		}
		if got := attempts.Load(); got != 1 {
			t.Fatalf("attempts = %d, want 1 (oversized 200 OK must not retry)", got)
		}
	})

	t.Run("oversized HTTP 502 error body preserves APIError status and retries", func(t *testing.T) {
		var attempts atomic.Int32
		bot, err := NewBot("token",
			WithResponseBodyLimit(limit),
			WithRetryPolicy(ExponentialRetryPolicy{
				MaxAttempts:  2,
				InitialDelay: time.Nanosecond,
				MaxDelay:     time.Nanosecond,
			}),
			WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				if attempts.Add(1) == 1 {
					return requestTestResponse(http.StatusBadGateway, strings.Repeat("gateway-error-", 8)), nil
				}
				return okTelegramResponse(), nil
			})}),
		)
		if err != nil {
			t.Fatalf("NewBot() error = %v", err)
		}

		if err := bot.Call(context.Background(), "getMe", nil, nil); err != nil {
			t.Fatalf("Call() error = %v, want retry recovery", err)
		}
		if got := attempts.Load(); got != 2 {
			t.Fatalf("attempts = %d, want 2", got)
		}
	})

	t.Run("non-positive limit keeps default", func(t *testing.T) {
		bot, err := NewBot("token", WithResponseBodyLimit(0), WithResponseBodyLimit(-10))
		if err != nil {
			t.Fatalf("NewBot() error = %v", err)
		}
		if got := bot.effectiveResponseBodyLimit(); got != defaultBotResponseBodySize {
			t.Fatalf("effectiveResponseBodyLimit() = %d, want %d", got, defaultBotResponseBodySize)
		}
	})
}
