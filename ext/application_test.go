package ext

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	tg "github.com/cloudapp3/tgbot"
)

func TestNewApplicationValidationAndOptions(t *testing.T) {
	if _, err := NewApplication(nil); err == nil {
		t.Fatal("NewApplication(nil) error = nil")
	}

	bot := &tg.Bot{}
	app, err := NewApplication(bot, WithWebhookBodyLimit(32), WithContinueOnError(false))
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	if app.Bot() != bot {
		t.Fatal("Bot() did not return the configured bot")
	}
	if got := app.effectiveBodyLimit(); got != 32 {
		t.Fatalf("effectiveBodyLimit() = %d, want 32", got)
	}
	if app.shouldContinueOnError() {
		t.Fatal("shouldContinueOnError() = true, want false")
	}
	if (*Application)(nil).Bot() != nil {
		t.Fatal("nil Application.Bot() returned a bot")
	}
}

func TestProcessUpdateErrorPolicies(t *testing.T) {
	handlerErr := errors.New("handler failed")

	t.Run("continue and return first error", func(t *testing.T) {
		var handled atomic.Int64
		var reported atomic.Int64
		app, err := NewApplication(&tg.Bot{}, WithErrorHandler(func(_ context.Context, routed *Context, err error) {
			if routed == nil || routed.Update == nil || !errors.Is(err, handlerErr) {
				t.Errorf("error handler received context=%#v error=%v", routed, err)
			}
			reported.Add(1)
		}))
		if err != nil {
			t.Fatalf("NewApplication() error = %v", err)
		}
		app.AddHandler(NewAnyHandler(func(context.Context, *Context) error { return handlerErr }))
		app.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
			handled.Add(1)
			return nil
		}))

		err = app.ProcessUpdate(nil, &Update{UpdateID: 1})
		if !errors.Is(err, handlerErr) {
			t.Fatalf("ProcessUpdate() error = %v, want %v", err, handlerErr)
		}
		if got := handled.Load(); got != 1 {
			t.Fatalf("second handler calls = %d, want 1", got)
		}
		if got := reported.Load(); got != 1 {
			t.Fatalf("error handler calls = %d, want 1", got)
		}
	})

	t.Run("stop on first error", func(t *testing.T) {
		var handled atomic.Int64
		app, err := NewApplication(&tg.Bot{}, WithContinueOnError(false))
		if err != nil {
			t.Fatalf("NewApplication() error = %v", err)
		}
		app.AddHandler(NewAnyHandler(func(context.Context, *Context) error { return handlerErr }))
		app.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
			handled.Add(1)
			return nil
		}))

		if err := app.ProcessUpdate(context.Background(), &Update{UpdateID: 1}); !errors.Is(err, handlerErr) {
			t.Fatalf("ProcessUpdate() error = %v, want %v", err, handlerErr)
		}
		if got := handled.Load(); got != 0 {
			t.Fatalf("second handler calls = %d, want 0", got)
		}
	})

	var nilApp *Application
	if err := nilApp.ProcessUpdate(context.Background(), &Update{}); err == nil {
		t.Fatal("nil Application.ProcessUpdate() error = nil")
	}
	app, err := NewApplication(&tg.Bot{})
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	if err := app.ProcessUpdate(context.Background(), nil); err == nil {
		t.Fatal("ProcessUpdate(nil) error = nil")
	}
}

func TestWebhookHandlerContract(t *testing.T) {
	handlerErr := errors.New("webhook handler failed")

	tests := []struct {
		name        string
		method      string
		secret      string
		header      string
		body        string
		bodyLimit   int64
		handlerErr  error
		wantStatus  int
		wantHandled int64
		wantAllow   string
	}{
		{name: "method", method: http.MethodGet, body: `{}`, wantStatus: http.StatusMethodNotAllowed, wantAllow: http.MethodPost},
		{name: "secret", method: http.MethodPost, secret: "expected", header: "wrong", body: `{}`, wantStatus: http.StatusUnauthorized},
		{name: "malformed", method: http.MethodPost, body: `{`, wantStatus: http.StatusBadRequest},
		{name: "body limit", method: http.MethodPost, body: `{"update_id":1}`, bodyLimit: 4, wantStatus: http.StatusBadRequest},
		{name: "handler error", method: http.MethodPost, body: `{"update_id":1}`, handlerErr: handlerErr, wantStatus: http.StatusInternalServerError, wantHandled: 1},
		{name: "success", method: http.MethodPost, secret: "expected", header: " expected ", body: `{"update_id":1}`, wantStatus: http.StatusOK, wantHandled: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			options := []Option{}
			if test.bodyLimit > 0 {
				options = append(options, WithWebhookBodyLimit(test.bodyLimit))
			}
			app, err := NewApplication(&tg.Bot{}, options...)
			if err != nil {
				t.Fatalf("NewApplication() error = %v", err)
			}
			var handled atomic.Int64
			app.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
				handled.Add(1)
				return test.handlerErr
			}))

			request := httptest.NewRequest(test.method, "/telegram", strings.NewReader(test.body))
			if test.header != "" {
				request.Header.Set(webhookSecretHeader, test.header)
			}
			recorder := httptest.NewRecorder()
			app.WebhookHandler(test.secret).ServeHTTP(recorder, request)

			if got := recorder.Code; got != test.wantStatus {
				t.Fatalf("status = %d, want %d; body=%q", got, test.wantStatus, recorder.Body.String())
			}
			if got := handled.Load(); got != test.wantHandled {
				t.Fatalf("handler calls = %d, want %d", got, test.wantHandled)
			}
			if got := recorder.Header().Get("Allow"); got != test.wantAllow {
				t.Fatalf("Allow = %q, want %q", got, test.wantAllow)
			}
		})
	}
}

func TestDecodeUpdateFromRequestRejectsMissingBody(t *testing.T) {
	request := &http.Request{Method: http.MethodPost}
	if _, err := decodeUpdateFromRequest(request, defaultWebhookBodyLimit); err == nil {
		t.Fatal("decodeUpdateFromRequest() error = nil")
	}
}
