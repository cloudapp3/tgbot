package tgbot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// InputFile represents Telegram file inputs: file_id, URL, local file path, or in-memory reader.
type InputFile struct {
	FileID   string
	URL      string
	FilePath string
	Reader   io.Reader
	FileName string
}

// FileFromID creates an InputFile that references an existing Telegram file_id.
func FileFromID(fileID string) InputFile {
	return InputFile{FileID: strings.TrimSpace(fileID)}
}

// FileFromURL creates an InputFile that references a public URL.
func FileFromURL(url string) InputFile {
	return InputFile{URL: strings.TrimSpace(url)}
}

// FileFromPath creates an InputFile that uploads a local file path.
func FileFromPath(path string) InputFile {
	trimmed := strings.TrimSpace(path)
	return InputFile{FilePath: trimmed, FileName: filepath.Base(trimmed)}
}

// FileFromReader creates an InputFile that uploads from a reader. If the reader
// also implements io.Closer, an interrupted upload may close it to unblock Read.
func FileFromReader(name string, reader io.Reader) InputFile {
	return InputFile{FileName: strings.TrimSpace(name), Reader: reader}
}

func (file InputFile) normalizedFileName(defaultName string) string {
	name := strings.TrimSpace(file.FileName)
	if name != "" {
		return name
	}
	if strings.TrimSpace(file.FilePath) != "" {
		return filepath.Base(strings.TrimSpace(file.FilePath))
	}
	if strings.TrimSpace(defaultName) != "" {
		return defaultName
	}
	return "upload.bin"
}

func (file InputFile) sourceCount() int {
	count := 0
	if strings.TrimSpace(file.FileID) != "" {
		count++
	}
	if strings.TrimSpace(file.URL) != "" {
		count++
	}
	if strings.TrimSpace(file.FilePath) != "" {
		count++
	}
	if file.Reader != nil {
		count++
	}
	return count
}

func (file InputFile) isEmpty() bool {
	return file.sourceCount() == 0
}

// DownloadFile opens a streaming reader for a Telegram file path returned by
// Bot.GetFile (File.FilePath). The caller must close the returned ReadCloser.
//
// Download streams are not subject to WithResponseBodyLimit, follow the
// configured RetryPolicy before response headers are accepted, emit safe
// "downloadFile" RequestObserver/debug events, and redact the bot token from
// all returned and mid-stream errors.
func (bot *Bot) DownloadFile(ctx context.Context, filePath string) (io.ReadCloser, error) {
	if bot == nil {
		return nil, fmt.Errorf("telegram bot client is nil")
	}
	if strings.TrimSpace(bot.token) == "" {
		return nil, fmt.Errorf("telegram bot token is empty")
	}
	escapedPath, err := normalizeDownloadFilePath(filePath)
	if err != nil {
		return nil, redactBotError(err, bot.token)
	}
	if ctx == nil {
		ctx = context.Background()
	}

	streamCtx, cancel := bot.withDefaultDownloadTimeout(ctx)
	requestURL := fmt.Sprintf("%s/file/bot%s/%s", bot.apiURL, bot.token, escapedPath)

	for attempt := 1; ; attempt++ {
		started := time.Now()
		stream, outcome := bot.executeDownloadAttempt(streamCtx, requestURL, cancel)
		outcome.err = redactBotError(outcome.err, bot.token)
		safeErr := safeRequestError(outcome)
		event := RequestEvent{
			Method:       "downloadFile",
			Attempt:      attempt,
			Upload:       false,
			Replayable:   true,
			StatusCode:   outcome.statusCode,
			APIErrorCode: outcome.apiErrorCode,
			RetryAfter:   outcome.retryAfter,
			Duration:     time.Since(started),
			Err:          safeErr,
		}
		bot.reportRequestEvent(streamCtx, event)

		if outcome.err == nil {
			return stream, nil
		}
		if ctxErr := streamCtx.Err(); ctxErr != nil {
			cancel()
			return nil, ctxErr
		}
		if bot.request.retryPolicy == nil {
			cancel()
			return nil, outcome.err
		}

		retry, delay := bot.request.retryPolicy.ShouldRetry(RetryAttempt{
			Method:       event.Method,
			Attempt:      attempt,
			Upload:       false,
			Replayable:   true,
			StatusCode:   event.StatusCode,
			APIErrorCode: event.APIErrorCode,
			RetryAfter:   event.RetryAfter,
			NetworkError: outcome.networkError,
			Err:          safeErr,
		})
		if !retry {
			cancel()
			return nil, outcome.err
		}
		if !sleepWithContext(streamCtx, delay) {
			cancel()
			return nil, streamCtx.Err()
		}
	}
}

func (bot *Bot) withDefaultDownloadTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, hasDeadline := ctx.Deadline(); hasDeadline || bot.customHTTPClient {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, defaultBotUploadTimeout)
}

func (bot *Bot) executeDownloadAttempt(
	ctx context.Context,
	requestURL string,
	cancel context.CancelFunc,
) (io.ReadCloser, requestAttemptOutcome) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, newRequestAttemptOutcome(0, false,
			fmt.Errorf("build telegram file request: %w", redactBotError(err, bot.token)))
	}

	response, requestErr := bot.client.Do(request)
	if requestErr != nil {
		return nil, newRequestAttemptOutcome(0, true,
			fmt.Errorf("send telegram file request: %w", redactBotError(requestErr, bot.token)))
	}
	if response == nil || response.Body == nil {
		return nil, newRequestAttemptOutcome(0, true, fmt.Errorf("send telegram file request: empty response"))
	}

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		defer response.Body.Close()
		responseBody, tooLarge, readErr := readBoundedResponseBody(response.Body, bot.effectiveResponseBodyLimit())
		if readErr != nil {
			return nil, newRequestAttemptOutcome(response.StatusCode, true,
				fmt.Errorf("read telegram file error response: %w", redactBotError(readErr, bot.token)))
		}
		var envelope APIResponse
		if !tooLarge && len(responseBody) > 0 {
			_ = json.Unmarshal(responseBody, &envelope)
		}
		return nil, newRequestAttemptOutcome(response.StatusCode, false,
			redactBotError(buildBotAPIError(response.StatusCode, envelope, responseBody), bot.token))
	}

	return &downloadReadCloser{
		body:   response.Body,
		cancel: cancel,
		token:  bot.token,
	}, requestAttemptOutcome{statusCode: response.StatusCode}
}

func normalizeDownloadFilePath(filePath string) (string, error) {
	trimmed := strings.TrimSpace(filePath)
	if trimmed == "" {
		return "", fmt.Errorf("telegram file path is empty")
	}
	if strings.ContainsAny(trimmed, "\\\x00") || strings.HasSuffix(trimmed, "/") {
		return "", fmt.Errorf("telegram file path is invalid")
	}
	trimmed = strings.TrimLeft(trimmed, "/")
	if trimmed == "" {
		return "", fmt.Errorf("telegram file path is empty")
	}

	segments := strings.Split(trimmed, "/")
	escaped := make([]string, 0, len(segments))
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return "", fmt.Errorf("telegram file path is invalid")
		}
		escaped = append(escaped, url.PathEscape(segment))
	}
	return strings.Join(escaped, "/"), nil
}

type downloadReadCloser struct {
	body      io.ReadCloser
	cancel    context.CancelFunc
	token     string
	closeOnce sync.Once
	closeErr  error
}

func (reader *downloadReadCloser) Read(buffer []byte) (int, error) {
	count, err := reader.body.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		err = redactBotError(err, reader.token)
	}
	return count, err
}

func (reader *downloadReadCloser) Close() error {
	reader.closeOnce.Do(func() {
		err := reader.body.Close()
		if reader.cancel != nil {
			reader.cancel()
		}
		reader.closeErr = redactBotError(err, reader.token)
	})
	return reader.closeErr
}
