package ext

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

const webhookSecretHeader = "X-Telegram-Bot-Api-Secret-Token"

// WebhookAckMode controls when a webhook request is acknowledged.
type WebhookAckMode uint8

const (
	// AckAfterProcess acknowledges only after update processing completes.
	AckAfterProcess WebhookAckMode = iota
	// AckAfterEnqueue acknowledges after a dispatcher accepts the update.
	AckAfterEnqueue
)

// WebhookOption configures Application.WebhookHandler.
type WebhookOption interface {
	applyWebhook(*webhookConfig)
}

type webhookConfig struct {
	ackMode    WebhookAckMode
	dispatcher *Dispatcher
}

type webhookOptionFunc func(*webhookConfig)

func (option webhookOptionFunc) applyWebhook(config *webhookConfig) {
	if option != nil {
		option(config)
	}
}

func (mode WebhookAckMode) applyWebhook(config *webhookConfig) {
	if config != nil && (mode == AckAfterProcess || mode == AckAfterEnqueue) {
		config.ackMode = mode
	}
}

// WithWebhookDispatcher routes webhook updates through dispatcher.
// The dispatcher must belong to the Application serving the webhook.
func WithWebhookDispatcher(dispatcher *Dispatcher) WebhookOption {
	return webhookOptionFunc(func(config *webhookConfig) {
		config.dispatcher = dispatcher
	})
}

// WebhookHandler returns a synchronous http.Handler for Telegram webhook callbacks.
// If secretToken is non-empty, requests must pass X-Telegram-Bot-Api-Secret-Token.
func (app *Application) WebhookHandler(secretToken string) http.Handler {
	return app.WebhookHandlerWithOptions(secretToken)
}

// WebhookHandlerWithOptions returns a configurable http.Handler for Telegram
// webhook callbacks. Processing is synchronous and completes before ACK unless
// AckAfterEnqueue is selected with a dispatcher.
//
// An empty secretToken disables the X-Telegram-Bot-Api-Secret-Token check and
// leaves the endpoint unauthenticated; a warning is logged at construction.
func (app *Application) WebhookHandlerWithOptions(secretToken string, opts ...WebhookOption) http.Handler {
	expectedSecret := strings.TrimSpace(secretToken)
	if expectedSecret == "" {
		slog.Warn("tgbot.ext: webhook secret token is empty; incoming requests are not authenticated")
	}
	config := webhookConfig{ackMode: AckAfterProcess}
	for _, option := range opts {
		if option != nil {
			option.applyWebhook(&config)
		}
	}

	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			writer.Header().Set("Allow", http.MethodPost)
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if expectedSecret != "" {
			actual := strings.TrimSpace(request.Header.Get(webhookSecretHeader))
			if subtle.ConstantTimeCompare([]byte(actual), []byte(expectedSecret)) != 1 {
				http.Error(writer, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		if config.dispatcher != nil && config.dispatcher.app != app {
			http.Error(writer, "dispatcher unavailable", http.StatusServiceUnavailable)
			return
		}

		update, err := decodeUpdateFromRequest(request, app.effectiveBodyLimit())
		if err != nil {
			http.Error(writer, "bad request", http.StatusBadRequest)
			return
		}

		switch config.ackMode {
		case AckAfterEnqueue:
			if config.dispatcher == nil {
				http.Error(writer, "dispatcher unavailable", http.StatusServiceUnavailable)
				return
			}
			if err := config.dispatcher.TryEnqueue(request.Context(), update); err != nil {
				http.Error(writer, "dispatcher unavailable", http.StatusServiceUnavailable)
				return
			}
		case AckAfterProcess:
			if config.dispatcher != nil {
				err = config.dispatcher.Dispatch(request.Context(), update)
			} else {
				err = app.ProcessUpdate(request.Context(), update)
			}
			if err != nil {
				if errors.Is(err, ErrDispatcherClosed) || errors.Is(err, ErrUpdateQueueFull) {
					http.Error(writer, "dispatcher unavailable", http.StatusServiceUnavailable)
					return
				}
				http.Error(writer, "handler error", http.StatusInternalServerError)
				return
			}
		}

		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte("ok"))
	})
}

func decodeUpdateFromRequest(request *http.Request, limit int64) (*Update, error) {
	if request == nil || request.Body == nil {
		return nil, fmt.Errorf("request body is nil")
	}
	defer request.Body.Close()

	body, err := io.ReadAll(io.LimitReader(request.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read webhook body: %w", err)
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("webhook body exceeds limit")
	}
	return DecodeUpdate(body)
}
