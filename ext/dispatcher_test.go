package ext

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tg "github.com/cloudapp3/tgbot"
)

func TestDispatcherLimitsConcurrentHandlers(t *testing.T) {
	const updateCount = 4

	started := make(chan int64, updateCount)
	release := make(chan struct{})
	releaseAll := closeTestChannelOnce(release)
	defer releaseAll()
	var active atomic.Int64
	var maximum atomic.Int64
	dispatcher := newTestDispatcher(t, func(_ context.Context, routed *Context) error {
		current := active.Add(1)
		updateAtomicMaximum(&maximum, current)
		started <- routed.Update.UpdateID
		<-release
		active.Add(-1)
		return nil
	}, WithMaxConcurrentUpdates(2), WithUpdateQueueSize(updateCount))

	results := make(chan error, updateCount)
	for updateID := int64(1); updateID <= updateCount; updateID++ {
		updateID := updateID
		go func() {
			results <- dispatcher.Dispatch(context.Background(), &Update{UpdateID: updateID})
		}()
	}

	for index := 0; index < 2; index++ {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("two dispatcher workers did not start")
		}
	}
	select {
	case updateID := <-started:
		t.Fatalf("update %d started above the concurrency limit", updateID)
	case <-time.After(40 * time.Millisecond):
	}

	releaseAll()
	for index := 0; index < updateCount; index++ {
		select {
		case err := <-results:
			if err != nil {
				t.Fatalf("Dispatch() error = %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("Dispatch() did not finish")
		}
	}
	if got := maximum.Load(); got != 2 {
		t.Fatalf("maximum concurrent handlers = %d, want 2", got)
	}
}

func TestDispatcherQueueBackpressure(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	releaseAll := closeTestChannelOnce(release)
	defer releaseAll()
	dispatcher := newTestDispatcher(t, func(context.Context, *Context) error {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		return nil
	}, WithMaxConcurrentUpdates(1), WithUpdateQueueSize(1))

	if err := dispatcher.TryEnqueue(context.Background(), &Update{UpdateID: 1}); err != nil {
		t.Fatalf("first TryEnqueue() error = %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first update did not start")
	}
	if err := dispatcher.TryEnqueue(context.Background(), &Update{UpdateID: 2}); err != nil {
		t.Fatalf("second TryEnqueue() error = %v", err)
	}
	if err := dispatcher.TryEnqueue(context.Background(), &Update{UpdateID: 3}); !errors.Is(err, ErrUpdateQueueFull) {
		t.Fatalf("full TryEnqueue() error = %v, want %v", err, ErrUpdateQueueFull)
	}

	admissionCtx, cancelAdmission := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancelAdmission()
	if err := dispatcher.Enqueue(admissionCtx, &Update{UpdateID: 4}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("blocked Enqueue() error = %v, want deadline exceeded", err)
	}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := dispatcher.TryEnqueue(canceledCtx, &Update{UpdateID: 5}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled TryEnqueue() error = %v, want context canceled", err)
	}
	releaseAll()
}

func TestDispatcherGracefulShutdownDrainsAcceptedUpdates(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	releaseAll := closeTestChannelOnce(release)
	defer releaseAll()
	var handled atomic.Int64
	dispatcher := newTestDispatcher(t, func(_ context.Context, routed *Context) error {
		handled.Add(1)
		if routed.Update.UpdateID == 1 {
			close(started)
			<-release
		}
		return nil
	}, WithMaxConcurrentUpdates(1), WithUpdateQueueSize(2))

	if err := dispatcher.Enqueue(context.Background(), &Update{UpdateID: 1}); err != nil {
		t.Fatalf("Enqueue(1) error = %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first update did not start")
	}
	for updateID := int64(2); updateID <= 3; updateID++ {
		if err := dispatcher.Enqueue(context.Background(), &Update{UpdateID: updateID}); err != nil {
			t.Fatalf("Enqueue(%d) error = %v", updateID, err)
		}
	}

	shutdownResult := make(chan error, 1)
	go func() {
		shutdownResult <- dispatcher.Shutdown(context.Background())
	}()
	select {
	case <-dispatcher.closing:
	case <-time.After(time.Second):
		t.Fatal("Shutdown() did not stop admission")
	}
	if err := dispatcher.TryEnqueue(context.Background(), &Update{UpdateID: 4}); !errors.Is(err, ErrDispatcherClosed) {
		t.Fatalf("TryEnqueue() during shutdown error = %v, want %v", err, ErrDispatcherClosed)
	}

	releaseAll()
	select {
	case err := <-shutdownResult:
		if err != nil {
			t.Fatalf("Shutdown() error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Shutdown() did not drain accepted updates")
	}
	if got := handled.Load(); got != 3 {
		t.Fatalf("handled updates = %d, want 3", got)
	}
	select {
	case <-dispatcher.Done():
	default:
		t.Fatal("Done() is open after graceful shutdown")
	}
	if err := dispatcher.Dispatch(context.Background(), &Update{UpdateID: 5}); !errors.Is(err, ErrDispatcherClosed) {
		t.Fatalf("Dispatch() after shutdown error = %v, want %v", err, ErrDispatcherClosed)
	}
}

func TestDispatcherShutdownDeadlineCancelsActiveAndQueuedUpdates(t *testing.T) {
	started := make(chan struct{})
	finished := make(chan error, 1)
	var calls atomic.Int64
	dispatcher := newTestDispatcher(t, func(ctx context.Context, _ *Context) error {
		calls.Add(1)
		close(started)
		<-ctx.Done()
		finished <- ctx.Err()
		return nil
	}, WithMaxConcurrentUpdates(1), WithUpdateQueueSize(1))

	if err := dispatcher.Enqueue(context.Background(), &Update{UpdateID: 1}); err != nil {
		t.Fatalf("Enqueue(1) error = %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("active handler did not start")
	}
	if err := dispatcher.Enqueue(context.Background(), &Update{UpdateID: 2}); err != nil {
		t.Fatalf("Enqueue(2) error = %v", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := dispatcher.Shutdown(shutdownCtx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Shutdown() error = %v, want deadline exceeded", err)
	}
	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("active handler context error = %v, want context canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active handler was not canceled")
	}
	select {
	case <-dispatcher.Done():
	case <-time.After(time.Second):
		t.Fatal("dispatcher workers did not exit after forced shutdown")
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("handler calls = %d, want queued update canceled before handling", got)
	}
	if err := dispatcher.Shutdown(context.Background()); err != nil {
		t.Fatalf("repeated Shutdown() error = %v", err)
	}
}

func TestDispatcherEnqueueDetachesCancellationAfterAdmission(t *testing.T) {
	type contextKey struct{}
	started := make(chan struct{})
	release := make(chan struct{})
	releaseAll := closeTestChannelOnce(release)
	defer releaseAll()
	processed := make(chan struct {
		value any
		err   error
	}, 1)
	dispatcher := newTestDispatcher(t, func(ctx context.Context, routed *Context) error {
		switch routed.Update.UpdateID {
		case 1:
			close(started)
			<-release
		case 2:
			processed <- struct {
				value any
				err   error
			}{value: ctx.Value(contextKey{}), err: ctx.Err()}
		}
		return nil
	}, WithMaxConcurrentUpdates(1), WithUpdateQueueSize(1))

	if err := dispatcher.Enqueue(context.Background(), &Update{UpdateID: 1}); err != nil {
		t.Fatalf("Enqueue(1) error = %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first update did not start")
	}

	requestCtx := context.WithValue(context.Background(), contextKey{}, "request-value")
	requestCtx, cancel := context.WithCancel(requestCtx)
	if err := dispatcher.Enqueue(requestCtx, &Update{UpdateID: 2}); err != nil {
		t.Fatalf("Enqueue(2) error = %v", err)
	}
	cancel()
	releaseAll()

	select {
	case got := <-processed:
		if got.err != nil {
			t.Fatalf("detached handler context error = %v", got.err)
		}
		if got.value != "request-value" {
			t.Fatalf("detached handler context value = %v, want request-value", got.value)
		}
	case <-time.After(time.Second):
		t.Fatal("detached queued update was not processed")
	}
}

func TestDispatcherRecoversPanicsAndContainsPanicHook(t *testing.T) {
	panicCause := errors.New("handler panic")
	observed := make(chan *PanicError, 1)
	var successful atomic.Int64
	dispatcher := newTestDispatcher(t, func(_ context.Context, routed *Context) error {
		if routed.Update.UpdateID == 1 {
			panic(panicCause)
		}
		successful.Add(1)
		return nil
	}, WithPanicHandler(func(_ context.Context, routed *Context, panicErr *PanicError) {
		if routed == nil || routed.Update == nil || routed.Update.UpdateID != 1 {
			t.Errorf("panic hook update = %#v, want update 1", routed)
		}
		observed <- panicErr
		panic("panic hook failure")
	}))

	err := dispatcher.Dispatch(context.Background(), &Update{UpdateID: 1})
	var panicErr *PanicError
	if !errors.As(err, &panicErr) {
		t.Fatalf("Dispatch() error = %T %v, want *PanicError", err, err)
	}
	if !errors.Is(err, panicCause) {
		t.Fatalf("Dispatch() error = %v, want wrapped panic cause", err)
	}
	if len(panicErr.Stack) == 0 || !bytes.Contains(panicErr.Stack, []byte("dispatcher_test.go")) {
		t.Fatalf("panic stack is missing dispatcher test frame: %q", panicErr.Stack)
	}
	select {
	case got := <-observed:
		if got != panicErr {
			t.Fatal("panic hook received a different PanicError")
		}
	case <-time.After(time.Second):
		t.Fatal("panic hook was not called")
	}

	if err := dispatcher.Dispatch(context.Background(), &Update{UpdateID: 2}); err != nil {
		t.Fatalf("Dispatch() after panic error = %v", err)
	}
	if got := successful.Load(); got != 1 {
		t.Fatalf("successful handler calls = %d, want 1", got)
	}
}

func TestDispatcherReportsAsyncPanicsToErrorHandler(t *testing.T) {
	reported := make(chan error, 1)
	app, err := NewApplication(
		&tg.Bot{},
		WithErrorHandler(func(_ context.Context, _ *Context, err error) {
			reported <- err
		}),
	)
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	app.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
		panic("async handler panic")
	}))
	dispatcher, err := NewDispatcher(app)
	if err != nil {
		t.Fatalf("NewDispatcher() error = %v", err)
	}
	t.Cleanup(func() { shutdownTestDispatcher(t, dispatcher) })

	if err := dispatcher.Enqueue(context.Background(), &Update{UpdateID: 1}); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	select {
	case err := <-reported:
		var panicErr *PanicError
		if !errors.As(err, &panicErr) || panicErr.Value != "async handler panic" {
			t.Fatalf("reported error = %T %v, want async PanicError", err, err)
		}
	case <-time.After(time.Second):
		t.Fatal("async panic was not reported")
	}
}

func TestDispatcherHandlerTimeout(t *testing.T) {
	observed := make(chan error, 1)
	reported := make(chan error, 1)
	app, err := NewApplication(
		&tg.Bot{},
		WithHandlerTimeout(25*time.Millisecond),
		WithErrorHandler(func(_ context.Context, _ *Context, err error) {
			reported <- err
		}),
	)
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	app.AddHandler(NewAnyHandler(func(ctx context.Context, _ *Context) error {
		<-ctx.Done()
		observed <- ctx.Err()
		return nil
	}))
	dispatcher, err := NewDispatcher(app)
	if err != nil {
		t.Fatalf("NewDispatcher() error = %v", err)
	}
	t.Cleanup(func() { shutdownTestDispatcher(t, dispatcher) })

	if err := dispatcher.Dispatch(context.Background(), &Update{UpdateID: 1}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Dispatch() error = %v, want deadline exceeded", err)
	}
	select {
	case err := <-observed:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("handler context error = %v, want deadline exceeded", err)
		}
	case <-time.After(time.Second):
		t.Fatal("handler did not observe its timeout")
	}
	select {
	case err := <-reported:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("reported error = %v, want deadline exceeded", err)
		}
	case <-time.After(time.Second):
		t.Fatal("handler timeout was not reported")
	}
}

func TestDispatcherHandlerTimeoutStopsLaterGroups(t *testing.T) {
	var laterCalls atomic.Int64
	app, err := NewApplication(&tg.Bot{}, WithHandlerTimeout(25*time.Millisecond))
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	app.AddHandler(NewAnyHandler(func(ctx context.Context, _ *Context) error {
		<-ctx.Done()
		return nil
	}))
	app.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
		laterCalls.Add(1)
		return nil
	}))
	dispatcher, err := NewDispatcher(app)
	if err != nil {
		t.Fatalf("NewDispatcher() error = %v", err)
	}
	t.Cleanup(func() { shutdownTestDispatcher(t, dispatcher) })

	if err := dispatcher.Dispatch(context.Background(), &Update{UpdateID: 1}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Dispatch() error = %v, want deadline exceeded", err)
	}
	if got := laterCalls.Load(); got != 0 {
		t.Fatalf("later handler calls = %d, want 0", got)
	}
}

func TestDispatcherNilAndInvalidInputs(t *testing.T) {
	if _, err := NewDispatcher(nil); err == nil {
		t.Fatal("NewDispatcher(nil) error = nil")
	}
	var dispatcher *Dispatcher
	if err := dispatcher.Dispatch(context.Background(), &Update{}); !errors.Is(err, ErrDispatcherClosed) {
		t.Fatalf("nil Dispatcher.Dispatch() error = %v, want %v", err, ErrDispatcherClosed)
	}
	if err := dispatcher.Enqueue(context.Background(), &Update{}); !errors.Is(err, ErrDispatcherClosed) {
		t.Fatalf("nil Dispatcher.Enqueue() error = %v, want %v", err, ErrDispatcherClosed)
	}
	if err := dispatcher.TryEnqueue(context.Background(), &Update{}); !errors.Is(err, ErrDispatcherClosed) {
		t.Fatalf("nil Dispatcher.TryEnqueue() error = %v, want %v", err, ErrDispatcherClosed)
	}
	if err := dispatcher.Shutdown(context.Background()); err != nil {
		t.Fatalf("nil Dispatcher.Shutdown() error = %v", err)
	}
	select {
	case <-dispatcher.Done():
	default:
		t.Fatal("nil Dispatcher.Done() is not closed")
	}

	app, err := NewApplication(&tg.Bot{})
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	valid, err := NewDispatcher(app)
	if err != nil {
		t.Fatalf("NewDispatcher() error = %v", err)
	}
	t.Cleanup(func() { shutdownTestDispatcher(t, valid) })
	if err := valid.Dispatch(context.Background(), nil); err == nil {
		t.Fatal("Dispatch(nil) error = nil")
	}
	if err := valid.Enqueue(context.Background(), nil); err == nil {
		t.Fatal("Enqueue(nil) error = nil")
	}
	if err := valid.TryEnqueue(context.Background(), nil); err == nil {
		t.Fatal("TryEnqueue(nil) error = nil")
	}
}

func newTestDispatcher(t *testing.T, handler HandlerFunc, options ...Option) *Dispatcher {
	t.Helper()
	app, err := NewApplication(&tg.Bot{}, options...)
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	app.AddHandler(NewAnyHandler(handler))
	dispatcher, err := NewDispatcher(app)
	if err != nil {
		t.Fatalf("NewDispatcher() error = %v", err)
	}
	t.Cleanup(func() { shutdownTestDispatcher(t, dispatcher) })
	return dispatcher
}

func shutdownTestDispatcher(t *testing.T, dispatcher *Dispatcher) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := dispatcher.Shutdown(ctx); err != nil {
		t.Errorf("dispatcher cleanup Shutdown() error = %v", err)
	}
}

func updateAtomicMaximum(maximum *atomic.Int64, candidate int64) {
	for {
		current := maximum.Load()
		if candidate <= current || maximum.CompareAndSwap(current, candidate) {
			return
		}
	}
}

func closeTestChannelOnce(channel chan struct{}) func() {
	var once sync.Once
	return func() {
		once.Do(func() { close(channel) })
	}
}
