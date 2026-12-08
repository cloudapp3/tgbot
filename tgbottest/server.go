// Package tgbottest provides a local fake Telegram Bot API server for tests.
package tgbottest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
)

// ErrClosed is returned when a response is queued after the server is closed.
var ErrClosed = errors.New("fake Telegram API server is closed")

const defaultRequestBodyLimit = int64(16 << 20)

// Option configures a fake Telegram API server.
type Option func(*Server)

// WithRequestBodyLimit sets the maximum captured request body size.
func WithRequestBodyLimit(limit int64) Option {
	return func(server *Server) {
		if server != nil && limit > 0 {
			server.bodyLimit = limit
		}
	}
}

// Envelope represents a Telegram Bot API response envelope.
type Envelope struct {
	OK          bool   `json:"ok"`
	Result      any    `json:"result,omitempty"`
	ErrorCode   int    `json:"error_code,omitempty"`
	Description string `json:"description,omitempty"`
	Parameters  any    `json:"parameters,omitempty"`
}

// File describes one file part captured from a multipart request.
type File struct {
	FileName    string
	ContentType string
	Size        int64
}

// Request is a captured Telegram Bot API request.
type Request struct {
	Method      string
	HTTPMethod  string
	ContentType string
	JSON        map[string]any
	Fields      map[string]string
	Files       map[string]File
	DecodeError string
}

type queuedResponse struct {
	statusCode  int
	contentType string
	body        []byte
}

// Server is a closeable, concurrency-safe fake Telegram Bot API server.
type Server struct {
	httpServer *httptest.Server
	url        string
	client     *http.Client
	bodyLimit  int64

	mu        sync.Mutex
	closed    bool
	responses []queuedResponse
	requests  []Request
	closeOnce sync.Once
}

// NewServer starts a fake Telegram Bot API server.
func NewServer(opts ...Option) *Server {
	server := &Server{bodyLimit: defaultRequestBodyLimit}
	for _, opt := range opts {
		if opt != nil {
			opt(server)
		}
	}
	httpServer := httptest.NewServer(http.HandlerFunc(server.serveHTTP))
	server.httpServer = httpServer
	server.url = httpServer.URL
	server.client = httpServer.Client()
	return server
}

// URL returns the base URL accepted by tgbot.WithAPIURL.
func (server *Server) URL() string {
	if server == nil {
		return ""
	}
	return server.url
}

// Client returns an HTTP client configured for this server.
func (server *Server) Client() *http.Client {
	if server == nil {
		return nil
	}
	return server.client
}

// Enqueue appends a JSON response envelope to the FIFO response queue.
func (server *Server) Enqueue(statusCode int, envelope Envelope) error {
	if server == nil {
		return ErrClosed
	}
	if statusCode < 200 || statusCode > 599 {
		return fmt.Errorf("invalid HTTP status code %d", statusCode)
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("encode Telegram response envelope: %w", err)
	}
	return server.enqueueRaw(statusCode, "application/json", body)
}

// EnqueueBytes appends a raw binary or text response (such as a file download
// served from /file/bot<token>/<file_path>) to the FIFO response queue.
func (server *Server) EnqueueBytes(statusCode int, contentType string, body []byte) error {
	if server == nil {
		return ErrClosed
	}
	if statusCode < 200 || statusCode > 599 {
		return fmt.Errorf("invalid HTTP status code %d", statusCode)
	}
	trimmedType := strings.TrimSpace(contentType)
	if trimmedType == "" {
		trimmedType = "application/octet-stream"
	}
	return server.enqueueRaw(statusCode, trimmedType, bytes.Clone(body))
}

func (server *Server) enqueueRaw(statusCode int, contentType string, body []byte) error {
	server.mu.Lock()
	defer server.mu.Unlock()
	if server.closed {
		return ErrClosed
	}
	server.responses = append(server.responses, queuedResponse{
		statusCode:  statusCode,
		contentType: contentType,
		body:        body,
	})
	return nil
}

// Requests returns an isolated snapshot of all captured requests.
func (server *Server) Requests() []Request {
	if server == nil {
		return nil
	}
	server.mu.Lock()
	defer server.mu.Unlock()

	requests := make([]Request, len(server.requests))
	for index, request := range server.requests {
		requests[index] = cloneRequest(request)
	}
	return requests
}

// Close stops the server. It is safe to call Close more than once.
func (server *Server) Close() {
	if server == nil {
		return
	}
	server.closeOnce.Do(func() {
		server.mu.Lock()
		server.closed = true
		httpServer := server.httpServer
		server.mu.Unlock()
		if httpServer != nil {
			// Interrupt active body reads and prevent late connections from
			// becoming active before httptest.Server waits for them.
			_ = httpServer.Config.Close()
			httpServer.Close()
		}
	})
}

func (server *Server) serveHTTP(writer http.ResponseWriter, request *http.Request) {
	server.mu.Lock()
	closed := server.closed
	server.mu.Unlock()
	if closed {
		http.Error(writer, "fake Telegram API server is closed", http.StatusServiceUnavailable)
		return
	}

	request.Body = http.MaxBytesReader(writer, request.Body, server.bodyLimit)
	captured := captureRequest(request)
	response := server.recordAndDequeue(captured)

	contentType := response.contentType
	if contentType == "" {
		contentType = "application/json"
	}
	writer.Header().Set("Content-Type", contentType)
	writer.WriteHeader(response.statusCode)
	_, _ = writer.Write(response.body)
}

func (server *Server) recordAndDequeue(request Request) queuedResponse {
	server.mu.Lock()
	defer server.mu.Unlock()

	server.requests = append(server.requests, request)
	if len(server.responses) == 0 {
		body, _ := json.Marshal(Envelope{
			OK:          false,
			ErrorCode:   http.StatusInternalServerError,
			Description: "no response queued in fake Telegram API server",
		})
		return queuedResponse{
			statusCode:  http.StatusInternalServerError,
			contentType: "application/json",
			body:        body,
		}
	}
	response := server.responses[0]
	server.responses = server.responses[1:]
	return response
}

func captureRequest(request *http.Request) Request {
	rawPath := request.URL.EscapedPath()
	if rawPath == "" {
		rawPath = request.URL.Path
	}
	captured := Request{
		HTTPMethod:  request.Method,
		ContentType: request.Header.Get("Content-Type"),
		Method:      telegramMethod(rawPath),
	}

	mediaType, parameters, err := mime.ParseMediaType(captured.ContentType)
	if err != nil && captured.ContentType != "" {
		captured.DecodeError = err.Error()
		return captured
	}

	switch mediaType {
	case "application/json":
		captured.JSON, err = decodeJSONFields(request.Body)
	case "multipart/form-data":
		captured.Fields, captured.Files, err = decodeMultipart(request.Body, parameters["boundary"])
	}
	if err != nil {
		captured.DecodeError = err.Error()
	}
	return captured
}

func decodeJSONFields(reader io.Reader) (map[string]any, error) {
	decoder := json.NewDecoder(reader)
	decoder.UseNumber()
	fields := make(map[string]any)
	if err := decoder.Decode(&fields); err != nil {
		return fields, err
	}
	if fields == nil {
		return nil, errors.New("JSON request must be an object")
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return fields, errors.New("JSON request contains multiple values")
		}
		return fields, err
	}
	return fields, nil
}

func decodeMultipart(reader io.Reader, boundary string) (map[string]string, map[string]File, error) {
	fields := make(map[string]string)
	files := make(map[string]File)
	if strings.TrimSpace(boundary) == "" {
		return fields, files, errors.New("multipart boundary is empty")
	}

	multipartReader := multipart.NewReader(reader, boundary)
	for {
		part, err := multipartReader.NextPart()
		if errors.Is(err, io.EOF) {
			return fields, files, nil
		}
		if err != nil {
			return fields, files, err
		}

		fieldName := part.FormName()
		if part.FileName() == "" {
			value, readErr := io.ReadAll(part)
			_ = part.Close()
			if readErr != nil {
				return fields, files, readErr
			}
			fields[fieldName] = string(value)
			continue
		}

		fileName := part.FileName()
		contentType := part.Header.Get("Content-Type")
		size, readErr := io.Copy(io.Discard, part)
		_ = part.Close()
		if readErr != nil {
			return fields, files, readErr
		}
		files[fieldName] = File{
			FileName:    fileName,
			ContentType: contentType,
			Size:        size,
		}
	}
}

func telegramMethod(requestPath string) string {
	trimmed := strings.Trim(requestPath, "/")
	if trimmed == "" {
		return ""
	}
	segments := strings.Split(trimmed, "/")
	if len(segments) >= 3 && segments[0] == "file" && strings.HasPrefix(segments[1], "bot") {
		decoded := make([]string, 0, len(segments)-2)
		for _, segment := range segments[2:] {
			unescaped, err := url.PathUnescape(segment)
			if err != nil {
				decoded = append(decoded, segment)
			} else {
				decoded = append(decoded, unescaped)
			}
		}
		return "file/" + strings.Join(decoded, "/")
	}
	method, err := url.PathUnescape(segments[len(segments)-1])
	if err != nil {
		return segments[len(segments)-1]
	}
	return method
}

func cloneRequest(request Request) Request {
	cloned := request
	if request.JSON != nil {
		cloned.JSON = cloneJSONMap(request.JSON)
	}
	if request.Fields != nil {
		cloned.Fields = make(map[string]string, len(request.Fields))
		for key, value := range request.Fields {
			cloned.Fields[key] = value
		}
	}
	if request.Files != nil {
		cloned.Files = make(map[string]File, len(request.Files))
		for key, value := range request.Files {
			cloned.Files[key] = value
		}
	}
	return cloned
}

func cloneJSONMap(source map[string]any) map[string]any {
	cloned := make(map[string]any, len(source))
	for key, value := range source {
		cloned[key] = cloneJSONValue(value)
	}
	return cloned
}

func cloneJSONValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return cloneJSONMap(typed)
	case []any:
		cloned := make([]any, len(typed))
		for index, item := range typed {
			cloned[index] = cloneJSONValue(item)
		}
		return cloned
	default:
		return value
	}
}
