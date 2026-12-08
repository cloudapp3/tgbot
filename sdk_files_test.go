package tgbot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBotDownloadFileStreamsLargePayloadsAndReleasesDeadlineOnClose(t *testing.T) {
	const (
		token       = "123456:download-secret-token"
		payloadSize = 8192
	)
	payload := bytes.Repeat([]byte("tgbot-stream-"), payloadSize/13+1)[:payloadSize]
	gated := newStreamGatedReader(payload)
	transportEntered := make(chan struct{})
	var bodyClosed atomic.Bool
	var requestCanceledBeforeClose atomic.Bool

	bot, err := NewBot(
		token,
		// Intentionally smaller than payloadSize to verify DownloadFile is not
		// capped by WithResponseBodyLimit.
		WithResponseBodyLimit(64),
	)
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	bot.client.Transport = roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet {
			t.Errorf("Method = %q, want GET", request.Method)
		}
		wantPath := "/file/bot" + url.PathEscape(token) + "/documents/bench%20card%20%231%3F.png"
		if got := request.URL.EscapedPath(); got != wantPath {
			t.Errorf("EscapedPath() = %q, want %q", got, wantPath)
		}
		if request.URL.RawQuery != "" {
			t.Errorf("RawQuery = %q, want empty", request.URL.RawQuery)
		}
		deadline, hasDeadline := request.Context().Deadline()
		if !hasDeadline {
			t.Error("download request context has no default deadline")
		} else {
			assertRemainingTimeout(t, deadline, defaultBotUploadTimeout)
		}
		close(transportEntered)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: &contextObservingReadCloser{
				Reader: gated,
				onRead: func() {
					if request.Context().Err() != nil {
						requestCanceledBeforeClose.Store(true)
					}
				},
				onClose: func() {
					bodyClosed.Store(true)
				},
			},
		}, nil
	})

	type downloadResult struct {
		stream io.ReadCloser
		err    error
	}
	opened := make(chan downloadResult, 1)
	go func() {
		stream, downloadErr := bot.DownloadFile(context.Background(), " /documents/bench card #1?.png ")
		opened <- downloadResult{stream: stream, err: downloadErr}
	}()

	select {
	case <-transportEntered:
	case <-time.After(time.Second):
		t.Fatal("download transport was not entered")
	}

	// DownloadFile must return the streaming ReadCloser before gated releases bytes.
	var stream io.ReadCloser
	select {
	case res := <-opened:
		if res.err != nil {
			t.Fatalf("DownloadFile() error = %v", res.err)
		}
		stream = res.stream
	case <-time.After(time.Second):
		t.Fatal("DownloadFile() prebuffered instead of returning stream immediately")
	}

	gated.release()
	got, err := io.ReadAll(stream)
	if err != nil {
		_ = stream.Close()
		t.Fatalf("ReadAll(stream) error = %v", err)
	}
	if !bytes.Equal(got, payload) {
		_ = stream.Close()
		t.Fatalf("downloaded bytes = %d, want %d matching payload", len(got), len(payload))
	}
	if requestCanceledBeforeClose.Load() {
		_ = stream.Close()
		t.Fatal("download context was canceled before caller finished reading")
	}
	if err := stream.Close(); err != nil {
		t.Fatalf("first Close() error = %v", err)
	}
	if err := stream.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}
	if !bodyClosed.Load() {
		t.Fatal("underlying response body was not closed")
	}
}

func TestBotDownloadFileRejectsInvalidAndTraversalPaths(t *testing.T) {
	var transportCalled atomic.Bool
	bot, err := NewBot("123:secret-token", WithHTTPClient(&http.Client{
		Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			transportCalled.Store(true)
			return okTelegramResponse(), nil
		}),
	}))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	invalidPaths := []string{
		"",
		"   ",
		"/",
		"///",
		".",
		"..",
		"../secret.txt",
		"photos/../secret.txt",
		"photos/./file.png",
		"photos//file.png",
		"photos/dir/",
		`photos\file.png`,
		"photos/file\x00.png",
	}
	for _, invalid := range invalidPaths {
		stream, downloadErr := bot.DownloadFile(context.Background(), invalid)
		if downloadErr == nil {
			_ = stream.Close()
			t.Fatalf("DownloadFile(%q) error = nil, want validation error", invalid)
		}
		if strings.Contains(downloadErr.Error(), "secret-token") {
			t.Fatalf("DownloadFile(%q) error leaked token: %v", invalid, downloadErr)
		}
	}
	if transportCalled.Load() {
		t.Fatal("transport was called for an invalid file path")
	}
}

func TestBotDownloadFileRetriesTelemetryAndRedactsSecrets(t *testing.T) {
	const token = "987654:ultra-secret-file-token"
	var attempts atomic.Int32
	var events []RequestEvent

	bot, err := NewBot(
		token,
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			switch attempts.Add(1) {
			case 1:
				return requestTestResponse(http.StatusTooManyRequests,
					`{"ok":false,"error_code":429,"description":"slow down","parameters":{"retry_after":1}}`), nil
			case 2:
				return nil, fmt.Errorf("upstream failed for %s", request.URL.String())
			default:
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader("ok-bytes")),
				}, nil
			}
		})}),
		WithRetryPolicy(RetryPolicyFunc(func(attempt RetryAttempt) (bool, time.Duration) {
			return attempt.Attempt < 3, 0
		})),
		WithRequestObserver(func(event RequestEvent) {
			events = append(events, event)
		}),
	)
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	stream, err := bot.DownloadFile(context.Background(), "photos/card.png")
	if err != nil {
		t.Fatalf("DownloadFile() error = %v", err)
	}
	data, err := io.ReadAll(stream)
	_ = stream.Close()
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if string(data) != "ok-bytes" {
		t.Fatalf("downloaded data = %q, want ok-bytes", data)
	}
	if got := attempts.Load(); got != 3 {
		t.Fatalf("attempts = %d, want 3", got)
	}
	if len(events) != 3 {
		t.Fatalf("events = %d, want 3", len(events))
	}
	for index, event := range events {
		if event.Method != "downloadFile" || event.Upload || !event.Replayable {
			t.Fatalf("event[%d] = %+v", index, event)
		}
		if strings.Contains(fmt.Sprintf("%+v", event), "ultra-secret-file-token") {
			t.Fatalf("event[%d] leaked token: %+v", index, event)
		}
	}
}

func TestBotDownloadFileRedactsErrorsOnFailureAndMidStream(t *testing.T) {
	const token = "111222:midstream-secret-token"

	t.Run("HTTP 404 error redacts echoed token", func(t *testing.T) {
		bot, err := NewBot(token, WithHTTPClient(&http.Client{
			Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
				return requestTestResponse(http.StatusNotFound,
					fmt.Sprintf("gateway 404 for %s", request.URL.String())), nil
			}),
		}))
		if err != nil {
			t.Fatalf("NewBot() error = %v", err)
		}
		_, err = bot.DownloadFile(context.Background(), "photos/missing.png")
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
			t.Fatalf("DownloadFile() error = %v, want 404 *APIError", err)
		}
		for _, secret := range []string{token, "midstream-secret-token", url.PathEscape(token)} {
			if strings.Contains(err.Error(), secret) || strings.Contains(apiErr.Message, secret) {
				t.Fatalf("error leaked %q: %v", secret, err)
			}
		}
	})

	t.Run("mid-stream read error redacts token", func(t *testing.T) {
		sentinel := errors.New("connection reset mid-stream")
		bot, err := NewBot(token, WithHTTPClient(&http.Client{
			Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body: io.NopCloser(&failingReader{
						err: fmt.Errorf("read %s: %w", request.URL.String(), sentinel),
					}),
				}, nil
			}),
		}))
		if err != nil {
			t.Fatalf("NewBot() error = %v", err)
		}
		stream, err := bot.DownloadFile(context.Background(), "photos/partial.png")
		if err != nil {
			t.Fatalf("DownloadFile() error = %v", err)
		}
		defer stream.Close()

		_, readErr := io.ReadAll(stream)
		if !errors.Is(readErr, sentinel) {
			t.Fatalf("ReadAll() error = %v, want wrapped sentinel", readErr)
		}
		for _, secret := range []string{token, "midstream-secret-token", url.PathEscape(token)} {
			if strings.Contains(readErr.Error(), secret) {
				t.Fatalf("mid-stream error leaked %q: %v", secret, readErr)
			}
		}
	})
}

func TestBotMeCachesSuccessAndRetriesTransientFailures(t *testing.T) {
	var calls atomic.Int32
	bot, err := NewBot("123:me-token", WithHTTPClient(&http.Client{
		Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			switch calls.Add(1) {
			case 1:
				return requestTestResponse(http.StatusBadGateway, `{"ok":false,"error_code":502,"description":"bad gateway"}`), nil
			case 2:
				return requestTestResponse(http.StatusOK, `{"ok":true,"result":{"id":0,"is_bot":true}}`), nil
			default:
				time.Sleep(15 * time.Millisecond)
				return requestTestResponse(http.StatusOK, `{"ok":true,"result":{"id":77,"is_bot":true,"first_name":"Tester","username":"tester_bot"}}`), nil
			}
		}),
	}))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	if _, err := bot.Me(context.Background()); err == nil {
		t.Fatal("first Me() error = nil, want 502 error")
	}
	if _, err := bot.Me(context.Background()); err == nil {
		t.Fatal("second Me() error = nil, want invalid zero-ID user error")
	}

	const goroutines = 8
	var wg sync.WaitGroup
	users := make([]User, goroutines)
	errs := make([]error, goroutines)
	for index := 0; index < goroutines; index++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			users[index], errs[index] = bot.Me(context.Background())
		}(index)
	}
	wg.Wait()

	for index := 0; index < goroutines; index++ {
		if errs[index] != nil {
			t.Fatalf("Me()[%d] error = %v", index, errs[index])
		}
		if users[index].ID != 77 || users[index].Username != "tester_bot" {
			t.Fatalf("Me()[%d] = %+v", index, users[index])
		}
	}
	if got := calls.Load(); got != 3 {
		t.Fatalf("getMe network calls = %d, want 3 (2 failures + 1 shared success)", got)
	}
}

type streamGatedReader struct {
	inner     *bytes.Reader
	released  chan struct{}
	releaseFn sync.Once
}

func newStreamGatedReader(data []byte) *streamGatedReader {
	return &streamGatedReader{
		inner:    bytes.NewReader(data),
		released: make(chan struct{}),
	}
}

func (reader *streamGatedReader) Read(buffer []byte) (int, error) {
	<-reader.released
	return reader.inner.Read(buffer)
}

func (reader *streamGatedReader) release() {
	reader.releaseFn.Do(func() { close(reader.released) })
}

type contextObservingReadCloser struct {
	io.Reader
	onRead  func()
	onClose func()
}

func (reader *contextObservingReadCloser) Read(buffer []byte) (int, error) {
	if reader.onRead != nil {
		reader.onRead()
	}
	return reader.Reader.Read(buffer)
}

func (reader *contextObservingReadCloser) Close() error {
	if reader.onClose != nil {
		reader.onClose()
	}
	return nil
}
