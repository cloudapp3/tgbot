package tgbottest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cloudapp3/tgbot"
	"github.com/cloudapp3/tgbot/tgbottest"
)

func TestServerCapturesJSONRequest(t *testing.T) {
	server := tgbottest.NewServer()
	defer server.Close()
	if err := server.Enqueue(http.StatusOK, tgbottest.Envelope{
		OK:     true,
		Result: map[string]any{"message_id": 7},
	}); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}

	bot, err := tgbot.NewBot("test-token", tgbot.WithAPIURL(server.URL()), tgbot.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	message, err := bot.SendMessage(context.Background(), &tgbot.SendMessageParams{ChatID: int64(42), Text: "hello"})
	if err != nil {
		t.Fatalf("SendMessage() error = %v", err)
	}
	if message.MessageID != 7 {
		t.Fatalf("MessageID = %d, want 7", message.MessageID)
	}

	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("request count = %d, want 1", len(requests))
	}
	request := requests[0]
	if request.Method != "sendMessage" || request.HTTPMethod != http.MethodPost {
		t.Fatalf("request method = %s %s, want POST sendMessage", request.HTTPMethod, request.Method)
	}
	if request.ContentType != "application/json" {
		t.Fatalf("ContentType = %q, want application/json", request.ContentType)
	}
	if request.DecodeError != "" {
		t.Fatalf("DecodeError = %q", request.DecodeError)
	}
	if request.JSON["chat_id"] != json.Number("42") {
		t.Fatalf("chat_id = %#v, want json.Number(42)", request.JSON["chat_id"])
	}
	if request.JSON["text"] != "hello" {
		t.Fatalf("text = %#v, want hello", request.JSON["text"])
	}

	request.JSON["text"] = "mutated"
	if server.Requests()[0].JSON["text"] != "hello" {
		t.Fatal("Requests returned mutable internal state")
	}
}

func TestServerRejectsMalformedAndOversizedJSONCapture(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		limit int64
	}{
		{name: "empty", body: "", limit: 64},
		{name: "null", body: "null", limit: 64},
		{name: "trailing value", body: `{"first":1}{"second":2}`, limit: 64},
		{name: "oversized", body: `{"message":"too large"}`, limit: 8},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := tgbottest.NewServer(tgbottest.WithRequestBodyLimit(test.limit))
			defer server.Close()
			if err := server.Enqueue(http.StatusOK, tgbottest.Envelope{OK: true, Result: true}); err != nil {
				t.Fatalf("Enqueue() error = %v", err)
			}

			request, err := http.NewRequest(http.MethodPost, server.URL()+"/bottest-token/sendMessage", strings.NewReader(test.body))
			if err != nil {
				t.Fatalf("NewRequest() error = %v", err)
			}
			request.Header.Set("Content-Type", "application/json")
			response, err := server.Client().Do(request)
			if err != nil {
				t.Fatalf("Do() error = %v", err)
			}
			_, _ = io.Copy(io.Discard, response.Body)
			_ = response.Body.Close()

			requests := server.Requests()
			if len(requests) != 1 || requests[0].DecodeError == "" {
				t.Fatalf("captured requests = %#v, want one decode error", requests)
			}
		})
	}
}

func TestServerRejectsOversizedMultipartCapture(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("caption", strings.Repeat("x", 128)); err != nil {
		t.Fatalf("WriteField() error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("multipart Close() error = %v", err)
	}

	server := tgbottest.NewServer(tgbottest.WithRequestBodyLimit(64))
	defer server.Close()
	if err := server.Enqueue(http.StatusOK, tgbottest.Envelope{OK: true, Result: true}); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	request, err := http.NewRequest(http.MethodPost, server.URL()+"/bottest-token/sendMessage", bytes.NewReader(body.Bytes()))
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	_, _ = io.Copy(io.Discard, response.Body)
	_ = response.Body.Close()

	requests := server.Requests()
	if len(requests) != 1 || requests[0].DecodeError == "" {
		t.Fatalf("captured requests = %#v, want one decode error", requests)
	}
}

func TestServerCloseInterruptsStalledRequestBody(t *testing.T) {
	server := tgbottest.NewServer(tgbottest.WithRequestBodyLimit(64))
	if err := server.Enqueue(http.StatusOK, tgbottest.Envelope{OK: true, Result: true}); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}

	bodyReader, bodyWriter := io.Pipe()
	request, err := http.NewRequest(http.MethodPost, server.URL()+"/bottest-token/sendMessage", bodyReader)
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	requestResult := make(chan error, 1)
	go func() {
		response, err := server.Client().Do(request)
		if response != nil {
			_ = response.Body.Close()
		}
		requestResult <- err
	}()
	if _, err := bodyWriter.Write([]byte(`{"message":"`)); err != nil {
		_ = bodyWriter.Close()
		server.Close()
		t.Fatalf("write request prefix: %v", err)
	}

	closed := make(chan struct{})
	go func() {
		server.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(time.Second):
		_ = bodyWriter.Close()
		<-closed
		t.Fatal("Server.Close() blocked on a stalled request body")
	}
	_ = bodyWriter.Close()
	select {
	case <-requestResult:
	case <-time.After(time.Second):
		t.Fatal("stalled client request did not stop after Server.Close()")
	}
}

func TestServerRequestsDeepCloneNestedJSON(t *testing.T) {
	server := tgbottest.NewServer()
	defer server.Close()
	if err := server.Enqueue(http.StatusOK, tgbottest.Envelope{OK: true, Result: true}); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}

	request, err := http.NewRequest(http.MethodPost, server.URL()+"/bottest-token/sendMessage",
		strings.NewReader(`{"nested":{"items":[{"value":"original"}]}}`))
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	_ = response.Body.Close()

	snapshot := server.Requests()
	nested := snapshot[0].JSON["nested"].(map[string]any)
	items := nested["items"].([]any)
	items[0].(map[string]any)["value"] = "changed"

	got := server.Requests()[0].JSON["nested"].(map[string]any)["items"].([]any)[0].(map[string]any)["value"]
	if got != "original" {
		t.Fatalf("nested snapshot mutation changed internal value to %#v", got)
	}
}

func TestServerCapturesMultipartRequest(t *testing.T) {
	server := tgbottest.NewServer()
	defer server.Close()
	if err := server.Enqueue(http.StatusOK, tgbottest.Envelope{
		OK:     true,
		Result: map[string]any{"message_id": 8},
	}); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}

	bot, err := tgbot.NewBot("test-token", tgbot.WithAPIURL(server.URL()), tgbot.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	_, err = bot.SendDocument(context.Background(), &tgbot.SendDocumentParams{
		ChatID:   int64(42),
		Document: tgbot.FileFromReader("report.txt", strings.NewReader("payload")),
		Caption:  "monthly report",
	})
	if err != nil {
		t.Fatalf("SendDocument() error = %v", err)
	}

	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("request count = %d, want 1", len(requests))
	}
	request := requests[0]
	if request.Method != "sendDocument" || request.HTTPMethod != http.MethodPost {
		t.Fatalf("request method = %s %s, want POST sendDocument", request.HTTPMethod, request.Method)
	}
	if !strings.HasPrefix(request.ContentType, "multipart/form-data; boundary=") {
		t.Fatalf("ContentType = %q, want multipart/form-data", request.ContentType)
	}
	if request.DecodeError != "" {
		t.Fatalf("DecodeError = %q", request.DecodeError)
	}
	if request.Fields["chat_id"] != "42" || request.Fields["caption"] != "monthly report" {
		t.Fatalf("multipart fields = %#v", request.Fields)
	}
	attachValue := request.Fields["document"]
	if !strings.HasPrefix(attachValue, "attach://") {
		t.Fatalf("document field = %q, want attach reference", attachValue)
	}
	file := request.Files[strings.TrimPrefix(attachValue, "attach://")]
	if file.FileName != "report.txt" || file.ContentType != "application/octet-stream" || file.Size != int64(len("payload")) {
		t.Fatalf("file metadata = %#v", file)
	}
}

func TestServerDequeuesResponsesInOrder(t *testing.T) {
	server := tgbottest.NewServer()
	defer server.Close()
	if err := server.Enqueue(http.StatusTooManyRequests, tgbottest.Envelope{
		OK:          false,
		ErrorCode:   http.StatusTooManyRequests,
		Description: "retry later",
	}); err != nil {
		t.Fatalf("Enqueue(first) error = %v", err)
	}
	if err := server.Enqueue(http.StatusOK, tgbottest.Envelope{OK: true, Result: true}); err != nil {
		t.Fatalf("Enqueue(second) error = %v", err)
	}

	bot, err := tgbot.NewBot("test-token", tgbot.WithAPIURL(server.URL()), tgbot.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	if _, err := bot.Do(context.Background(), "first", nil); err == nil {
		t.Fatal("first response error = nil, want Telegram error")
	} else {
		var apiError *tgbot.APIError
		if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusTooManyRequests {
			t.Fatalf("first response error = %v", err)
		}
	}
	result, err := bot.Do(context.Background(), "second", nil)
	if err != nil {
		t.Fatalf("second response error = %v", err)
	}
	if string(result) != "true" {
		t.Fatalf("second response result = %s, want true", result)
	}

	requests := server.Requests()
	if len(requests) != 2 || requests[0].Method != "first" || requests[1].Method != "second" {
		t.Fatalf("request order = %#v", requests)
	}

	server.Close()
	if err := server.Enqueue(http.StatusOK, tgbottest.Envelope{OK: true}); !errors.Is(err, tgbottest.ErrClosed) {
		t.Fatalf("Enqueue() after Close error = %v, want ErrClosed", err)
	}
}

func TestServerRequestsSnapshotDuringConcurrentTraffic(t *testing.T) {
	server := tgbottest.NewServer()
	defer server.Close()

	const requestCount = 32
	for index := 0; index < requestCount; index++ {
		if err := server.Enqueue(http.StatusOK, tgbottest.Envelope{OK: true, Result: true}); err != nil {
			t.Fatalf("Enqueue(%d) error = %v", index, err)
		}
	}

	var waitGroup sync.WaitGroup
	errorsCh := make(chan error, requestCount)
	for index := 0; index < requestCount; index++ {
		waitGroup.Add(1)
		go func(index int) {
			defer waitGroup.Done()
			response, err := server.Client().Get(fmt.Sprintf("%s/bottest-token/method%d", server.URL(), index))
			if err != nil {
				errorsCh <- err
				return
			}
			_, readErr := io.Copy(io.Discard, response.Body)
			closeErr := response.Body.Close()
			if readErr != nil {
				errorsCh <- readErr
				return
			}
			if closeErr != nil {
				errorsCh <- closeErr
				return
			}
			if response.StatusCode != http.StatusOK {
				errorsCh <- fmt.Errorf("status = %d", response.StatusCode)
			}
		}(index)
	}

	done := make(chan struct{})
	go func() {
		waitGroup.Wait()
		close(errorsCh)
		close(done)
	}()

	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			_ = server.Requests()
		case <-done:
			for err := range errorsCh {
				t.Errorf("request error: %v", err)
			}
			if requests := server.Requests(); len(requests) != requestCount {
				t.Fatalf("request count = %d, want %d", len(requests), requestCount)
			}
			return
		}
	}
}

func TestServerEnqueueBytesSupportsDownloadFile(t *testing.T) {
	server := tgbottest.NewServer()
	defer server.Close()

	wantBytes := []byte("\x89PNG\r\n\x1a\nbench-share-card")
	if err := server.Enqueue(http.StatusOK, tgbottest.Envelope{
		OK: true,
		Result: map[string]any{
			"file_id":        "AgACAgIAAxkBAAI",
			"file_unique_id": "AQAD",
			"file_size":      len(wantBytes),
			"file_path":      "documents/bench card.png",
		},
	}); err != nil {
		t.Fatalf("Enqueue(getFile) error = %v", err)
	}
	if err := server.EnqueueBytes(http.StatusOK, "image/png", wantBytes); err != nil {
		t.Fatalf("EnqueueBytes() error = %v", err)
	}

	bot, err := tgbot.NewBot("123:test-token", tgbot.WithAPIURL(server.URL()), tgbot.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	file, err := bot.GetFile(context.Background(), &tgbot.GetFileParams{FileID: "AgACAgIAAxkBAAI"})
	if err != nil {
		t.Fatalf("GetFile() error = %v", err)
	}
	stream, err := bot.DownloadFile(context.Background(), file.FilePath)
	if err != nil {
		t.Fatalf("DownloadFile() error = %v", err)
	}
	gotBytes, err := io.ReadAll(stream)
	_ = stream.Close()
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if !bytes.Equal(gotBytes, wantBytes) {
		t.Fatalf("downloaded bytes = %q, want %q", gotBytes, wantBytes)
	}

	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests = %d, want 2", len(requests))
	}
	if requests[0].Method != "getFile" || requests[0].HTTPMethod != http.MethodPost {
		t.Fatalf("requests[0] = %+v", requests[0])
	}
	if requests[1].Method != "file/documents/bench card.png" || requests[1].HTTPMethod != http.MethodGet {
		t.Fatalf("requests[1] = %+v", requests[1])
	}
}
