package ext

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	tg "github.com/cloudapp3/tgbot"
)

func TestRunPollingStopsOnHandlerError(t *testing.T) {
	handlerErr := errors.New("polling handler failed")
	bot := newExtPollingTestBot(t, `[{"update_id":1},{"update_id":2}]`)
	reported := make(chan error, 1)
	app, err := NewApplication(
		bot,
		WithContinueOnError(false),
		WithErrorHandler(func(_ context.Context, _ *Context, err error) {
			reported <- err
		}),
	)
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	var handled []int64
	app.AddHandler(NewAnyHandler(func(_ context.Context, routed *Context) error {
		handled = append(handled, routed.Update.UpdateID)
		return handlerErr
	}))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- app.RunPolling(ctx)
	}()

	select {
	case err := <-result:
		if !errors.Is(err, handlerErr) {
			t.Fatalf("RunPolling() error = %v, want %v", err, handlerErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RunPolling() did not stop after handler error")
	}
	if want := []int64{1}; !reflect.DeepEqual(handled, want) {
		t.Fatalf("handled update IDs = %v, want %v", handled, want)
	}
	select {
	case err := <-reported:
		if !errors.Is(err, handlerErr) {
			t.Fatalf("reported error = %v, want %v", err, handlerErr)
		}
	default:
		t.Fatal("handler error was not reported")
	}
}

func TestRunPollingContinuesAfterHandlerError(t *testing.T) {
	handlerErr := errors.New("first update failed")
	bot := newExtPollingTestBot(t, `[{"update_id":1},{"update_id":2}]`)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var handled []int64
	var reportedHandlerError bool
	app, err := NewApplication(bot, WithErrorHandler(func(_ context.Context, _ *Context, err error) {
		if errors.Is(err, handlerErr) {
			reportedHandlerError = true
		}
	}))
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	app.AddHandler(NewAnyHandler(func(_ context.Context, routed *Context) error {
		handled = append(handled, routed.Update.UpdateID)
		if routed.Update.UpdateID == 1 {
			return handlerErr
		}
		cancel()
		return nil
	}))

	result := make(chan error, 1)
	go func() {
		result <- app.RunPolling(ctx)
	}()
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("RunPolling() error = %v, want nil after cancellation", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RunPolling() did not process the second update")
	}
	if want := []int64{1, 2}; !reflect.DeepEqual(handled, want) {
		t.Fatalf("handled update IDs = %v, want %v", handled, want)
	}
	if !reportedHandlerError {
		t.Fatal("first handler error was not reported")
	}
}

func TestRunPollingUsesBoundedConcurrentDispatcher(t *testing.T) {
	bot := newExtPollingTestBot(t, `[{"update_id":1},{"update_id":2},{"update_id":3}]`)
	app, err := NewApplication(bot, WithMaxConcurrentUpdates(2), WithUpdateQueueSize(2))
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}

	started := make(chan int64, 3)
	finished := make(chan int64, 3)
	release := make(chan struct{})
	var active atomic.Int64
	var maximum atomic.Int64
	app.AddHandler(NewAnyHandler(func(_ context.Context, routed *Context) error {
		current := active.Add(1)
		updateAtomicMaximum(&maximum, current)
		started <- routed.Update.UpdateID
		<-release
		active.Add(-1)
		finished <- routed.Update.UpdateID
		return nil
	}))

	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		result <- app.RunPolling(ctx)
	}()

	for index := 0; index < 2; index++ {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			close(release)
			cancel()
			t.Fatal("two polling handlers did not start concurrently")
		}
	}
	select {
	case updateID := <-started:
		close(release)
		cancel()
		t.Fatalf("update %d started above the concurrency limit", updateID)
	case <-time.After(40 * time.Millisecond):
	}

	close(release)
	for index := 0; index < 3; index++ {
		select {
		case <-finished:
		case <-time.After(2 * time.Second):
			cancel()
			t.Fatal("polling dispatcher did not drain all updates")
		}
	}
	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("RunPolling() error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RunPolling() did not stop after cancellation")
	}
	if got := maximum.Load(); got != 2 {
		t.Fatalf("maximum concurrent handlers = %d, want 2", got)
	}
}

func TestRunPollingCancellationReachesActiveHandler(t *testing.T) {
	bot := newExtPollingTestBot(t, `[{"update_id":1}]`)
	app, err := NewApplication(bot)
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	started := make(chan struct{})
	finished := make(chan error, 1)
	app.AddHandler(NewAnyHandler(func(ctx context.Context, _ *Context) error {
		close(started)
		<-ctx.Done()
		finished <- ctx.Err()
		return nil
	}))

	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		result <- app.RunPolling(ctx)
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("polling handler did not start")
	}
	cancel()

	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("handler context error = %v, want context canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active polling handler was not canceled")
	}
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("RunPolling() error = %v, want nil on context cancellation", err)
		}
	case <-time.After(time.Second):
		t.Fatal("RunPolling() did not exit after cancellation")
	}
}

func TestRunPollingFailFastCancellationReturnsNil(t *testing.T) {
	bot := newExtPollingTestBot(t, `[{"update_id":1}]`)
	app, err := NewApplication(bot, WithContinueOnError(false))
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	started := make(chan struct{})
	finished := make(chan error, 1)
	app.AddHandler(NewAnyHandler(func(ctx context.Context, _ *Context) error {
		close(started)
		<-ctx.Done()
		finished <- ctx.Err()
		return nil
	}))

	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		result <- app.RunPolling(ctx)
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("polling handler did not start")
	}
	cancel()

	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("handler context error = %v, want context canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active polling handler was not canceled")
	}
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("RunPolling() error = %v, want nil", err)
		}
	case <-time.After(time.Second):
		t.Fatal("RunPolling() did not return after cancellation")
	}
}

func TestRunPollingWaitsForDispatcherShutdownAfterCancellation(t *testing.T) {
	bot := newExtPollingTestBot(t, `[{"update_id":1}]`)
	app, err := NewApplication(bot)
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}

	started := make(chan struct{})
	canceled := make(chan struct{})
	release := make(chan struct{})
	releaseAll := closeTestChannelOnce(release)
	defer releaseAll()
	app.AddHandler(NewAnyHandler(func(ctx context.Context, _ *Context) error {
		close(started)
		<-ctx.Done()
		close(canceled)
		<-release
		return nil
	}))

	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		result <- app.RunPolling(ctx)
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("polling handler did not start")
	}
	cancel()
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("polling handler did not observe cancellation")
	}

	select {
	case err := <-result:
		t.Fatalf("RunPolling() returned before its dispatcher stopped: %v", err)
	case <-time.After(40 * time.Millisecond):
	}

	releaseAll()
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("RunPolling() error = %v, want nil", err)
		}
	case <-time.After(time.Second):
		t.Fatal("RunPolling() did not return after its dispatcher stopped")
	}
}

func newExtPollingTestBot(t *testing.T, firstResult string) *tg.Bot {
	t.Helper()
	firstRequest := make(chan struct{}, 1)
	stopServer := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		select {
		case firstRequest <- struct{}{}:
			writer.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(writer, `{"ok":true,"result":%s}`, firstResult)
		default:
			select {
			case <-request.Context().Done():
			case <-stopServer:
			}
		}
	}))
	t.Cleanup(func() {
		close(stopServer)
		server.CloseClientConnections()
		server.Close()
	})

	bot, err := tg.NewBot("test-token", tg.WithAPIURL(server.URL), tg.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	return bot
}
