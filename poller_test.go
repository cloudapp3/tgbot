package tgbot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestUpdatePollerWaitsForUpdatesSink(t *testing.T) {
	bot, requests := newPollerTestBot(t)
	poller, err := NewUpdatePoller(bot, WithPollerBuffer(0))
	if err != nil {
		t.Fatalf("NewUpdatePoller() error = %v", err)
	}
	poller.Start(context.Background())
	defer poller.Stop()

	assertNoPollRequest(t, requests)

	updates := poller.Updates()
	select {
	case update := <-updates:
		if update.UpdateID != 1 {
			t.Fatalf("first update ID = %d, want 1", update.UpdateID)
		}
	case <-time.After(time.Second):
		t.Fatal("poller did not start after Updates was requested")
	}
}

func TestUpdatePollerSubscriptionDoesNotRequireUpdatesDrain(t *testing.T) {
	bot, requests := newPollerTestBot(t)
	poller, err := NewUpdatePoller(bot, WithPollerBuffer(0))
	if err != nil {
		t.Fatalf("NewUpdatePoller() error = %v", err)
	}
	poller.Start(context.Background())
	defer poller.Stop()

	assertNoPollRequest(t, requests)

	subscription := poller.SubscribeHandle(0, nil)
	defer subscription.Unsubscribe()
	for want := int64(1); want <= 100; want++ {
		select {
		case update, ok := <-subscription.Updates():
			if !ok {
				t.Fatalf("subscription closed before update %d", want)
			}
			if update.UpdateID != want {
				t.Fatalf("update ID = %d, want %d", update.UpdateID, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for subscription update %d", want)
		}
	}
}

func TestUpdateSubscriptionUnsubscribeUnblocksSend(t *testing.T) {
	bot, err := NewBot("test-token")
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	poller, err := NewUpdatePoller(bot)
	if err != nil {
		t.Fatalf("NewUpdatePoller() error = %v", err)
	}
	subscription := poller.SubscribeHandle(0, nil)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dispatched := make(chan bool, 1)
	go func() {
		dispatched <- poller.dispatch(ctx, Update{UpdateID: 1})
	}()

	select {
	case result := <-dispatched:
		t.Fatalf("dispatch returned %v before the unbuffered subscription was read", result)
	case <-time.After(50 * time.Millisecond):
	}

	unsubscribed := make(chan struct{})
	go func() {
		subscription.Unsubscribe()
		close(unsubscribed)
	}()

	select {
	case <-unsubscribed:
	case <-time.After(time.Second):
		t.Fatal("Unsubscribe did not unblock the pending send")
	}

	select {
	case result := <-dispatched:
		if !result {
			t.Fatal("unsubscribing one sink stopped the poller dispatch")
		}
	case <-time.After(time.Second):
		t.Fatal("dispatch remained blocked after Unsubscribe")
	}

	if _, ok := <-subscription.Updates(); ok {
		t.Fatal("subscription channel remains open after Unsubscribe returns")
	}
}

func TestUpdatePollerFilterCanUnsubscribeItself(t *testing.T) {
	bot, err := NewBot("test-token")
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	poller, err := NewUpdatePoller(bot)
	if err != nil {
		t.Fatalf("NewUpdatePoller() error = %v", err)
	}

	var subscription *UpdateSubscription
	subscription = poller.SubscribeHandle(0, func(Update) bool {
		subscription.Unsubscribe()
		return true
	})

	dispatched := make(chan bool, 1)
	go func() {
		dispatched <- poller.dispatch(context.Background(), Update{UpdateID: 1})
	}()

	select {
	case result := <-dispatched:
		if !result {
			t.Fatal("self-unsubscribing filter stopped dispatch")
		}
	case <-time.After(time.Second):
		t.Fatal("filter deadlocked while reentering the poller")
	}

	if _, ok := <-subscription.Updates(); ok {
		t.Fatal("self-unsubscribed channel remains open")
	}
}

func TestUpdatePollerRetainsInFlightUpdateWithoutSink(t *testing.T) {
	firstRequestStarted := make(chan struct{})
	releaseFirstResponse := make(chan struct{})
	requestedOffsets := make(chan int64, 2)
	var requestCount atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var params GetUpdatesParams
		if err := json.NewDecoder(request.Body).Decode(&params); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		requestNumber := requestCount.Add(1)
		if requestNumber == 1 {
			close(firstRequestStarted)
			select {
			case <-releaseFirstResponse:
			case <-request.Context().Done():
				return
			}
			writer.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(writer, `{"ok":true,"result":[{"update_id":1}]}`)
			return
		}

		requestedOffsets <- params.Offset
		<-request.Context().Done()
	}))
	defer server.Close()

	bot, err := NewBot("test-token", WithAPIURL(server.URL), WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	poller, err := NewUpdatePoller(bot)
	if err != nil {
		t.Fatalf("NewUpdatePoller() error = %v", err)
	}
	firstSubscription := poller.SubscribeHandle(1, nil)
	poller.Start(context.Background())
	defer poller.Stop()

	select {
	case <-firstRequestStarted:
	case <-time.After(time.Second):
		t.Fatal("first getUpdates request did not start")
	}
	firstSubscription.Unsubscribe()
	close(releaseFirstResponse)

	select {
	case offset := <-requestedOffsets:
		t.Fatalf("poller requested offset %d while it had no sink", offset)
	case <-time.After(100 * time.Millisecond):
	}

	replacement := poller.SubscribeHandle(1, nil)
	defer replacement.Unsubscribe()
	select {
	case update := <-replacement.Updates():
		if update.UpdateID != 1 {
			t.Fatalf("retained update ID = %d, want 1", update.UpdateID)
		}
	case <-time.After(time.Second):
		t.Fatal("replacement subscription did not receive retained update")
	}
	select {
	case offset := <-requestedOffsets:
		if offset != 2 {
			t.Fatalf("next getUpdates offset = %d, want 2", offset)
		}
	case <-time.After(time.Second):
		t.Fatal("poller did not request the next batch")
	}
}

func TestDispatchDoesNotProcessUpdateForClosedMatchingSink(t *testing.T) {
	bot, err := NewBot("test-token")
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	poller, err := NewUpdatePoller(bot)
	if err != nil {
		t.Fatalf("NewUpdatePoller() error = %v", err)
	}

	filterStarted := make(chan struct{})
	releaseFilter := make(chan struct{})
	subscription := poller.SubscribeHandle(0, func(Update) bool {
		close(filterStarted)
		<-releaseFilter
		return true
	})
	result := make(chan struct {
		processed   bool
		keepRunning bool
	}, 1)
	go func() {
		processed, keepRunning := poller.dispatchToSinks(context.Background(), Update{UpdateID: 1})
		result <- struct {
			processed   bool
			keepRunning bool
		}{processed: processed, keepRunning: keepRunning}
	}()

	select {
	case <-filterStarted:
	case <-time.After(time.Second):
		t.Fatal("subscription filter did not start")
	}
	subscription.Unsubscribe()
	close(releaseFilter)

	select {
	case got := <-result:
		if got.processed {
			t.Fatal("update was marked processed after its only matching sink closed")
		}
		if !got.keepRunning {
			t.Fatal("closed sink stopped the poller")
		}
	case <-time.After(time.Second):
		t.Fatal("dispatch did not finish after the filter was released")
	}
}

func newPollerTestBot(t *testing.T) (*Bot, <-chan struct{}) {
	t.Helper()

	requests := make(chan struct{}, 256)
	var nextUpdateID atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		select {
		case requests <- struct{}{}:
		default:
		}
		updateID := nextUpdateID.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"ok":true,"result":[{"update_id":%d}]}`, updateID)
	}))
	t.Cleanup(server.Close)

	bot, err := NewBot("test-token", WithAPIURL(server.URL), WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	return bot, requests
}

func assertNoPollRequest(t *testing.T, requests <-chan struct{}) {
	t.Helper()
	select {
	case <-requests:
		t.Fatal("poller requested updates before a sink was registered")
	case <-time.After(100 * time.Millisecond):
	}
}
