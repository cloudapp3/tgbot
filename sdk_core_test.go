package tgbot

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func okTelegramResponse() *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"ok":true,"result":true}`)),
	}
}

func TestAPIResponseParametersJSON(t *testing.T) {
	var response APIResponse
	if err := json.Unmarshal([]byte(`{
		"ok": false,
		"error_code": 429,
		"description": "retry after migration",
		"parameters": {"migrate_to_chat_id": -1001234567890, "retry_after": 17}
	}`), &response); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if response.Parameters == nil {
		t.Fatal("Parameters = nil")
	}
	if got, want := response.Parameters.MigrateToChatID, int64(-1001234567890); got != want {
		t.Fatalf("MigrateToChatID = %d, want %d", got, want)
	}
	if got, want := response.Parameters.RetryAfter, 17; got != want {
		t.Fatalf("RetryAfter = %d, want %d", got, want)
	}
}

func TestBotAPIErrorsPreserveResponseParameters(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		body           string
		wantCode       int
		wantMessage    string
		wantMigrateID  int64
		wantRetryAfter int
		wantRateLimit  bool
	}{
		{
			name:           "HTTP error response",
			statusCode:     http.StatusTooManyRequests,
			body:           `{"ok":false,"error_code":429,"description":"too many requests","parameters":{"migrate_to_chat_id":-1001234567890,"retry_after":23}}`,
			wantCode:       http.StatusTooManyRequests,
			wantMessage:    "too many requests",
			wantMigrateID:  -1001234567890,
			wantRetryAfter: 23,
			wantRateLimit:  true,
		},
		{
			name:           "unsuccessful API envelope",
			statusCode:     http.StatusOK,
			body:           `{"ok":false,"error_code":400,"description":"group migrated","parameters":{"migrate_to_chat_id":-1009876543210,"retry_after":7}}`,
			wantCode:       http.StatusBadRequest,
			wantMessage:    "group migrated",
			wantMigrateID:  -1009876543210,
			wantRetryAfter: 7,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			bot := newDefaultBotWithTransport(t, roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: test.statusCode,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(test.body)),
				}, nil
			}))

			err := bot.Call(context.Background(), "sendMessage", nil, nil)
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("Call() error = %v, want *APIError", err)
			}
			if got, want := apiErr.StatusCode, test.statusCode; got != want {
				t.Errorf("StatusCode = %d, want %d", got, want)
			}
			if got, want := apiErr.Code, test.wantCode; got != want {
				t.Errorf("Code = %d, want %d", got, want)
			}
			if got, want := apiErr.Message, test.wantMessage; got != want {
				t.Errorf("Message = %q, want %q", got, want)
			}
			if apiErr.Parameters == nil {
				t.Fatal("Parameters = nil")
			}
			if got, want := apiErr.Parameters.MigrateToChatID, test.wantMigrateID; got != want {
				t.Errorf("Parameters.MigrateToChatID = %d, want %d", got, want)
			}
			if got, want := apiErr.Parameters.RetryAfter, test.wantRetryAfter; got != want {
				t.Errorf("Parameters.RetryAfter = %d, want %d", got, want)
			}
			if got, want := apiErr.RetryAfter, test.wantRetryAfter; got != want {
				t.Errorf("RetryAfter = %d, want %d", got, want)
			}
			if got := IsTooManyRequests(err); got != test.wantRateLimit {
				t.Errorf("IsTooManyRequests() = %t, want %t", got, test.wantRateLimit)
			}
		})
	}
}

func TestBotRequestDeadlines(t *testing.T) {
	t.Run("ordinary request", func(t *testing.T) {
		deadline := callAndCaptureDeadline(t, "getMe", map[string]any{"language": "en"})
		assertRemainingTimeout(t, deadline, defaultBotRequestTimeout)
	})

	t.Run("long polling request", func(t *testing.T) {
		deadline := callAndCaptureDeadline(t, "getUpdates", map[string]any{"timeout": int64(41)})
		assertRemainingTimeout(t, deadline, 41*time.Second+defaultBotLongPollGrace)
	})

	t.Run("upload request", func(t *testing.T) {
		deadline := callAndCaptureDeadline(t, "sendDocument", struct {
			Document InputFile `json:"document"`
		}{Document: FileFromReader("report.txt", strings.NewReader("content"))})
		assertRemainingTimeout(t, deadline, defaultBotUploadTimeout)
	})
}

func TestCallerDeadlineIsAuthoritative(t *testing.T) {
	callerCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	want, _ := callerCtx.Deadline()

	got := make(chan time.Time, 1)
	bot := newDefaultBotWithTransport(t, roundTripFunc(func(request *http.Request) (*http.Response, error) {
		deadline, ok := request.Context().Deadline()
		if !ok {
			t.Error("request context has no deadline")
		}
		got <- deadline
		return okTelegramResponse(), nil
	}))

	if err := bot.Call(callerCtx, "getMe", nil, nil); err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if deadline := <-got; !deadline.Equal(want) {
		t.Fatalf("request deadline = %v, want caller deadline %v", deadline, want)
	}
}

func TestCustomHTTPClientIsAuthoritative(t *testing.T) {
	var sawDeadline bool
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		_, sawDeadline = request.Context().Deadline()
		return okTelegramResponse(), nil
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	if err := bot.Call(context.Background(), "getMe", nil, nil); err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if sawDeadline {
		t.Fatal("custom client request unexpectedly received a library deadline")
	}
	if bot.client != client {
		t.Fatal("custom HTTP client was replaced")
	}
}

func TestMultipartUploadStreamsWithoutPrebuffering(t *testing.T) {
	reader := newGatedReader([]byte("streamed content"))
	transportEntered := make(chan struct{})
	received := make(chan string, 1)
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		close(transportEntered)
		body, err := io.ReadAll(request.Body)
		if err != nil {
			return nil, err
		}
		received <- string(body)
		return okTelegramResponse(), nil
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	callDone := make(chan error, 1)
	go func() {
		callDone <- bot.Call(context.Background(), "sendDocument", struct {
			Document InputFile `json:"document"`
		}{Document: FileFromReader("stream.txt", reader)}, nil)
	}()

	select {
	case <-transportEntered:
	case <-time.After(time.Second):
		t.Fatal("transport was not entered before the upload reader was released")
	}

	reader.release()
	select {
	case err := <-callDone:
		if err != nil {
			t.Fatalf("Call() error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("streaming upload did not finish")
	}

	if body := <-received; !strings.Contains(body, "streamed content") {
		t.Fatalf("multipart body does not contain streamed content: %q", body)
	}
}

func TestMultipartUploadSupportsNestedInputFile(t *testing.T) {
	type inputMedia struct {
		Type  string    `json:"type"`
		Media InputFile `json:"media"`
	}
	type mediaGroupParams struct {
		ChatID int64        `json:"chat_id"`
		Media  []inputMedia `json:"media"`
	}

	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		mediaType, params, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
		if err != nil {
			return nil, err
		}
		if mediaType != "multipart/form-data" {
			t.Errorf("Content-Type = %q, want multipart/form-data", mediaType)
		}
		form, err := multipart.NewReader(request.Body, params["boundary"]).ReadForm(1 << 20)
		if err != nil {
			return nil, err
		}
		defer form.RemoveAll()

		values := form.Value["media"]
		if len(values) != 1 || !strings.Contains(values[0], `"media":"attach://attach_media_0_media_0"`) {
			t.Errorf("media field = %q", values)
		}
		files := form.File["attach_media_0_media_0"]
		if len(files) != 1 {
			t.Errorf("nested upload files = %d, want 1", len(files))
		} else {
			file, openErr := files[0].Open()
			if openErr != nil {
				return nil, openErr
			}
			contents, readErr := io.ReadAll(file)
			_ = file.Close()
			if readErr != nil {
				return nil, readErr
			}
			if string(contents) != "nested content" {
				t.Errorf("nested upload contents = %q", contents)
			}
		}
		return okTelegramResponse(), nil
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	err = bot.Call(context.Background(), "sendMediaGroup", &mediaGroupParams{
		ChatID: 7,
		Media: []inputMedia{{
			Type:  "document",
			Media: FileFromReader("nested.txt", strings.NewReader("nested content")),
		}},
	}, nil)
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}
}

func TestMultipartUploadCancellation(t *testing.T) {
	reader := &repeatingReader{started: make(chan struct{})}
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		go func() {
			<-request.Context().Done()
			_ = request.Body.Close()
		}()
		_, _ = io.Copy(io.Discard, request.Body)
		return nil, request.Context().Err()
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	callDone := make(chan error, 1)
	go func() {
		callDone <- bot.Call(ctx, "sendDocument", struct {
			Document InputFile `json:"document"`
		}{Document: FileFromReader("endless.bin", reader)}, nil)
	}()

	select {
	case <-reader.started:
	case <-time.After(time.Second):
		t.Fatal("upload reader was not started")
	}
	cancel()

	select {
	case err := <-callDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Call() error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled upload did not return")
	}

	time.Sleep(20 * time.Millisecond)
	reads := reader.reads.Load()
	time.Sleep(20 * time.Millisecond)
	if after := reader.reads.Load(); after != reads {
		t.Fatalf("upload reader continued after cancellation: reads %d -> %d", reads, after)
	}
}

func TestMultipartUploadDeadlineDoesNotWaitForBlockedReader(t *testing.T) {
	reader := newBlockingReader()
	defer reader.release()
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		go func() {
			_, _ = io.Copy(io.Discard, request.Body)
		}()
		<-request.Context().Done()
		return nil, request.Context().Err()
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	callDone := make(chan error, 1)
	go func() {
		callDone <- bot.Call(ctx, "sendDocument", struct {
			Document InputFile `json:"document"`
		}{Document: FileFromReader("blocked.bin", reader)}, nil)
	}()

	select {
	case <-reader.started:
	case <-time.After(time.Second):
		t.Fatal("upload reader was not started")
	}
	select {
	case err := <-callDone:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Call() error = %v, want context.DeadlineExceeded", err)
		}
	case <-time.After(time.Second):
		t.Fatal("request remained blocked after its deadline")
	}
}

func TestMultipartUploadCancellationClosesBlockedReadCloser(t *testing.T) {
	reader := newBlockingReadCloser()
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		go func() {
			_, _ = io.Copy(io.Discard, request.Body)
		}()
		<-request.Context().Done()
		return nil, request.Context().Err()
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	callDone := make(chan error, 1)
	go func() {
		callDone <- bot.Call(ctx, "sendDocument", struct {
			Document InputFile `json:"document"`
		}{Document: FileFromReader("blocked.bin", reader)}, nil)
	}()
	select {
	case <-reader.started:
	case <-time.After(time.Second):
		t.Fatal("upload reader was not started")
	}
	cancel()

	select {
	case err := <-callDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Call() error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled upload did not return")
	}
	select {
	case <-reader.closed:
	case <-time.After(time.Second):
		t.Fatal("canceled upload did not close its blocking ReadCloser")
	}
}

func TestMultipartUploadSuccessDoesNotCloseCallerReader(t *testing.T) {
	reader := &trackingReadCloser{Reader: strings.NewReader("content")}
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if _, err := io.Copy(io.Discard, request.Body); err != nil {
			return nil, err
		}
		return okTelegramResponse(), nil
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	err = bot.Call(context.Background(), "sendDocument", struct {
		Document InputFile `json:"document"`
	}{Document: FileFromReader("reader.bin", reader)}, nil)
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if reader.closed.Load() {
		t.Fatal("successful upload closed its caller-owned reader")
	}
}

func TestMultipartUploadPropagatesReaderError(t *testing.T) {
	wantErr := errors.New("reader failed")
	reader := &failingReader{err: wantErr}
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		_, err := io.Copy(io.Discard, request.Body)
		return nil, err
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	err = bot.Call(context.Background(), "sendDocument", struct {
		Document InputFile `json:"document"`
	}{Document: FileFromReader("broken.bin", reader)}, nil)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Call() error = %v, want reader error", err)
	}
}

func TestMultipartUploadPropagatesPathStatError(t *testing.T) {
	missingPath := filepath.Join(t.TempDir(), "missing.bin")
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		_, err := io.Copy(io.Discard, request.Body)
		return nil, err
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	err = bot.Call(context.Background(), "sendDocument", struct {
		Document InputFile `json:"document"`
	}{Document: FileFromPath(missingPath)}, nil)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Call() error = %v, want os.ErrNotExist", err)
	}
}

func TestMultipartUploadRejectsNonRegularPath(t *testing.T) {
	var transportCalled atomic.Bool
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		transportCalled.Store(true)
		return okTelegramResponse(), nil
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	err = bot.Call(context.Background(), "sendDocument", struct {
		Document InputFile `json:"document"`
	}{Document: FileFromPath(t.TempDir())}, nil)
	if err == nil || !strings.Contains(err.Error(), "is not a regular file") {
		t.Fatalf("Call() error = %v, want non-regular file error", err)
	}
	if transportCalled.Load() {
		t.Fatal("transport was called for a non-regular upload path")
	}
}

func TestMultipartUploadClosesOpenedFileOnTransportError(t *testing.T) {
	if _, err := os.Stat("/proc/self/fd"); err != nil {
		t.Skip("file descriptor inspection requires /proc/self/fd")
	}

	path := filepath.Join(t.TempDir(), "large.bin")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create test file: %v", err)
	}
	if err := file.Truncate(1 << 20); err != nil {
		_ = file.Close()
		t.Fatalf("truncate test file: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close test file: %v", err)
	}

	transportErr := errors.New("transport stopped")
	var sawOpenedFile atomic.Bool
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		buffer := make([]byte, 4096)
		if _, err := io.ReadFull(request.Body, buffer); err != nil {
			return nil, err
		}
		sawOpenedFile.Store(processHasOpenFile(t, path))
		_ = request.Body.Close()
		return nil, transportErr
	})}
	bot, err := NewBot("token", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	err = bot.Call(context.Background(), "sendDocument", struct {
		Document InputFile `json:"document"`
	}{Document: FileFromPath(path)}, nil)
	if !errors.Is(err, transportErr) {
		t.Fatalf("Call() error = %v, want transport error", err)
	}
	if !sawOpenedFile.Load() {
		t.Fatal("test did not observe the local upload file while streaming")
	}
	deadline := time.Now().Add(time.Second)
	for processHasOpenFile(t, path) && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if processHasOpenFile(t, path) {
		t.Fatal("local upload file is still open after transport cleanup")
	}
}

func callAndCaptureDeadline(t *testing.T, method string, params any) time.Time {
	t.Helper()
	deadlines := make(chan time.Time, 1)
	bot := newDefaultBotWithTransport(t, roundTripFunc(func(request *http.Request) (*http.Response, error) {
		deadline, ok := request.Context().Deadline()
		if !ok {
			t.Error("request context has no deadline")
		}
		deadlines <- deadline
		if request.Body != nil {
			if _, err := io.Copy(io.Discard, request.Body); err != nil {
				return nil, err
			}
		}
		return okTelegramResponse(), nil
	}))
	if err := bot.Call(context.Background(), method, params, nil); err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	return <-deadlines
}

func newDefaultBotWithTransport(t *testing.T, transport http.RoundTripper) *Bot {
	t.Helper()
	bot, err := NewBot("token")
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	bot.client.Transport = transport
	return bot
}

func assertRemainingTimeout(t *testing.T, deadline time.Time, want time.Duration) {
	t.Helper()
	remaining := time.Until(deadline)
	if remaining < want-time.Second || remaining > want+time.Second {
		t.Fatalf("remaining timeout = %v, want approximately %v", remaining, want)
	}
}

type gatedReader struct {
	data      []byte
	released  chan struct{}
	releaseFn sync.Once
	done      bool
}

func newGatedReader(data []byte) *gatedReader {
	return &gatedReader{data: data, released: make(chan struct{})}
}

func (reader *gatedReader) Read(buffer []byte) (int, error) {
	<-reader.released
	if reader.done {
		return 0, io.EOF
	}
	reader.done = true
	return copy(buffer, reader.data), nil
}

func (reader *gatedReader) release() {
	reader.releaseFn.Do(func() { close(reader.released) })
}

type repeatingReader struct {
	started chan struct{}
	once    sync.Once
	reads   atomic.Int64
}

type blockingReader struct {
	started  chan struct{}
	releaseC chan struct{}
	once     sync.Once
	releaseO sync.Once
}

func newBlockingReader() *blockingReader {
	return &blockingReader{started: make(chan struct{}), releaseC: make(chan struct{})}
}

func (reader *blockingReader) Read([]byte) (int, error) {
	reader.once.Do(func() { close(reader.started) })
	<-reader.releaseC
	return 0, io.EOF
}

func (reader *blockingReader) release() {
	reader.releaseO.Do(func() { close(reader.releaseC) })
}

type blockingReadCloser struct {
	started chan struct{}
	closed  chan struct{}
	once    sync.Once
}

func newBlockingReadCloser() *blockingReadCloser {
	return &blockingReadCloser{started: make(chan struct{}), closed: make(chan struct{})}
}

func (reader *blockingReadCloser) Read([]byte) (int, error) {
	reader.once.Do(func() { close(reader.started) })
	<-reader.closed
	return 0, io.ErrClosedPipe
}

func (reader *blockingReadCloser) Close() error {
	select {
	case <-reader.closed:
	default:
		close(reader.closed)
	}
	return nil
}

func (reader *repeatingReader) Read(buffer []byte) (int, error) {
	reader.once.Do(func() { close(reader.started) })
	reader.reads.Add(1)
	for i := range buffer {
		buffer[i] = 'x'
	}
	return len(buffer), nil
}

type failingReader struct {
	err  error
	done bool
}

type trackingReadCloser struct {
	io.Reader
	closed atomic.Bool
}

func (reader *trackingReadCloser) Close() error {
	reader.closed.Store(true)
	return nil
}

func (reader *failingReader) Read(buffer []byte) (int, error) {
	if reader.done {
		return 0, reader.err
	}
	reader.done = true
	return copy(buffer, "partial"), nil
}

func processHasOpenFile(t *testing.T, path string) bool {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatalf("read /proc/self/fd: %v", err)
	}
	want, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("resolve upload path: %v", err)
	}
	for _, entry := range entries {
		target, err := os.Readlink(filepath.Join("/proc/self/fd", entry.Name()))
		if err != nil {
			continue
		}
		if strings.TrimSuffix(target, " (deleted)") == want {
			return true
		}
	}
	return false
}
