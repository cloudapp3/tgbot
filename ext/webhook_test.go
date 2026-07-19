package ext

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestWebhookAckAfterProcessWaitsForDispatcher(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan struct{})
		releaseAll := closeTestChannelOnce(release)
		defer releaseAll()
		dispatcher := newTestDispatcher(t, func(context.Context, *Context) error {
			close(started)
			<-release
			return nil
		})
		handler := dispatcher.app.WebhookHandlerWithOptions("", AckAfterProcess, WithWebhookDispatcher(dispatcher))

		response := make(chan *httptest.ResponseRecorder, 1)
		go func() {
			response <- serveWebhookRequest(handler, `{"update_id":1}`)
		}()
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("dispatcher handler did not start")
		}
		select {
		case recorder := <-response:
			t.Fatalf("webhook acknowledged before processing: status=%d", recorder.Code)
		case <-time.After(40 * time.Millisecond):
		}

		releaseAll()
		select {
		case recorder := <-response:
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body=%q", recorder.Code, http.StatusOK, recorder.Body.String())
			}
		case <-time.After(time.Second):
			t.Fatal("webhook did not acknowledge completed processing")
		}
	})

	t.Run("handler error", func(t *testing.T) {
		handlerErr := errors.New("dispatcher handler failed")
		dispatcher := newTestDispatcher(t, func(context.Context, *Context) error {
			return handlerErr
		})
		handler := dispatcher.app.WebhookHandlerWithOptions("", AckAfterProcess, WithWebhookDispatcher(dispatcher))

		recorder := serveWebhookRequest(handler, `{"update_id":1}`)
		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d; body=%q", recorder.Code, http.StatusInternalServerError, recorder.Body.String())
		}
	})
}

func TestWebhookAckAfterEnqueueUsesBoundedBackpressure(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	releaseAll := closeTestChannelOnce(release)
	defer releaseAll()
	var handled atomic.Int64
	dispatcher := newTestDispatcher(t, func(context.Context, *Context) error {
		if handled.Add(1) == 1 {
			close(started)
		}
		<-release
		return nil
	}, WithMaxConcurrentUpdates(1), WithUpdateQueueSize(1))

	if err := dispatcher.TryEnqueue(context.Background(), &Update{UpdateID: 1}); err != nil {
		t.Fatalf("initial TryEnqueue() error = %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("initial update did not start")
	}

	handler := dispatcher.app.WebhookHandlerWithOptions("", AckAfterEnqueue, WithWebhookDispatcher(dispatcher))
	accepted := serveWebhookRequest(handler, `{"update_id":2}`)
	if accepted.Code != http.StatusOK {
		t.Fatalf("accepted status = %d, want %d; body=%q", accepted.Code, http.StatusOK, accepted.Body.String())
	}
	if got := handled.Load(); got != 1 {
		t.Fatalf("handled updates at ACK = %d, want only active update", got)
	}

	full := serveWebhookRequest(handler, `{"update_id":3}`)
	if full.Code != http.StatusServiceUnavailable {
		t.Fatalf("full queue status = %d, want %d; body=%q", full.Code, http.StatusServiceUnavailable, full.Body.String())
	}
	withoutDispatcher := serveWebhookRequest(dispatcher.app.WebhookHandlerWithOptions("", AckAfterEnqueue), `{"update_id":4}`)
	if withoutDispatcher.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing dispatcher status = %d, want %d", withoutDispatcher.Code, http.StatusServiceUnavailable)
	}

	releaseAll()
	if err := dispatcher.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	if got := handled.Load(); got != 2 {
		t.Fatalf("handled updates after drain = %d, want 2", got)
	}
}

func TestWebhookDispatcherClosedReturnsServiceUnavailable(t *testing.T) {
	dispatcher := newTestDispatcher(t, func(context.Context, *Context) error { return nil })
	if err := dispatcher.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	for _, ackMode := range []WebhookAckMode{AckAfterProcess, AckAfterEnqueue} {
		t.Run(fmt.Sprintf("ack mode %d", ackMode), func(t *testing.T) {
			handler := dispatcher.app.WebhookHandlerWithOptions("", ackMode, WithWebhookDispatcher(dispatcher))
			recorder := serveWebhookRequest(handler, `{"update_id":1}`)
			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want %d; body=%q", recorder.Code, http.StatusServiceUnavailable, recorder.Body.String())
			}
		})
	}
}

func TestWebhookRejectsDispatcherFromAnotherApplication(t *testing.T) {
	dispatcherCalls := atomic.Int64{}
	dispatcher := newTestDispatcher(t, func(context.Context, *Context) error {
		dispatcherCalls.Add(1)
		return nil
	})

	appCalls := atomic.Int64{}
	app, err := NewApplication(dispatcher.app.bot)
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	app.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
		appCalls.Add(1)
		return nil
	}))

	for _, ackMode := range []WebhookAckMode{AckAfterProcess, AckAfterEnqueue} {
		t.Run(fmt.Sprintf("ack mode %d", ackMode), func(t *testing.T) {
			handler := app.WebhookHandlerWithOptions("", ackMode, WithWebhookDispatcher(dispatcher))
			recorder := serveWebhookRequest(handler, `{"update_id":1}`)
			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want %d; body=%q", recorder.Code, http.StatusServiceUnavailable, recorder.Body.String())
			}
		})
	}

	if got := dispatcherCalls.Load(); got != 0 {
		t.Fatalf("foreign dispatcher handled %d updates, want 0", got)
	}
	if got := appCalls.Load(); got != 0 {
		t.Fatalf("webhook application handled %d updates, want 0", got)
	}
}

func serveWebhookRequest(handler http.Handler, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/telegram", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}
