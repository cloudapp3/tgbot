package ext

import (
	"context"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tg "github.com/cloudapp3/tgbot"
)

func TestHandlerGroupFirstMatchAndMiddlewareOrder(t *testing.T) {
	app := newRouterTestApplication(t)
	var events []string

	app.Use(
		recordingMiddleware(&events, "global-1"),
		recordingMiddleware(&events, "global-2"),
	)

	group := app.Group(AnyFilter())
	group.Use(recordingMiddleware(&events, "group"))
	group.AddHandler(&handlerAdapter{
		match: func(*Context) bool { return false },
		call: func(context.Context, *Context) error {
			events = append(events, "unmatched")
			return nil
		},
	})
	group.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
		events = append(events, "first")
		return nil
	}))
	group.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
		events = append(events, "second")
		return nil
	}))

	if err := app.ProcessUpdate(context.Background(), routerTestUpdate()); err != nil {
		t.Fatalf("ProcessUpdate() error = %v", err)
	}

	want := []string{
		"global-1:before",
		"global-2:before",
		"group:before",
		"first",
		"group:after",
		"global-2:after",
		"global-1:after",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %#v, want %#v", events, want)
	}
}

func TestHandlerGroupsUsePriorityThenRegistrationOrder(t *testing.T) {
	app := newRouterTestApplication(t)
	var order []string

	add := func(group *HandlerGroup, name string) {
		t.Helper()
		if handle := group.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
			order = append(order, name)
			return nil
		})); handle == nil {
			t.Fatalf("AddHandler(%q) returned nil", name)
		}
	}

	defaultFirst := app.Group()
	late := app.GroupWithPriority(20)
	earlyFirst := app.GroupWithPriority(-10)
	earlySecond := app.GroupWithPriority(-10)
	defaultSecond := app.Group()

	add(defaultFirst, "default-first")
	add(late, "late")
	add(earlyFirst, "early-first")
	add(earlySecond, "early-second")
	add(defaultSecond, "default-second")

	if err := app.ProcessUpdate(context.Background(), routerTestUpdate()); err != nil {
		t.Fatalf("ProcessUpdate() error = %v", err)
	}

	want := []string{"early-first", "early-second", "default-first", "default-second", "late"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("order = %#v, want %#v", order, want)
	}
}

func TestNestedGroupsDynamicallyInheritFiltersAndMiddleware(t *testing.T) {
	app := newRouterTestApplication(t)
	var events []string

	parent := app.Group(FilterFunc(func(*Context) bool {
		events = append(events, "parent-filter")
		return true
	}))
	child := parent.Group(FilterFunc(func(*Context) bool {
		events = append(events, "child-filter")
		return true
	}))
	grandchild := child.Group(FilterFunc(func(*Context) bool {
		events = append(events, "grandchild-filter")
		return true
	}))
	grandchild.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
		events = append(events, "handler")
		return nil
	}))

	// These are intentionally registered after the child and its handler.
	parent.Use(recordingMiddleware(&events, "parent"))
	child.Use(recordingMiddleware(&events, "child"))
	app.Use(recordingMiddleware(&events, "global"))

	if err := app.ProcessUpdate(context.Background(), routerTestUpdate()); err != nil {
		t.Fatalf("ProcessUpdate() error = %v", err)
	}

	want := []string{
		"parent-filter",
		"child-filter",
		"grandchild-filter",
		"global:before",
		"parent:before",
		"child:before",
		"handler",
		"child:after",
		"parent:after",
		"global:after",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %#v, want %#v", events, want)
	}
}

func TestNestedGroupsKeepStableRegistrationOrder(t *testing.T) {
	app := newRouterTestApplication(t)
	var order []string
	parent := app.Group()
	firstChild := parent.Group()
	secondChild := parent.Group()

	parent.AddHandler(namedRecordingHandler(&order, "parent"))
	firstChild.AddHandler(namedRecordingHandler(&order, "first-child"))
	secondChild.AddHandler(namedRecordingHandler(&order, "second-child"))

	if err := app.ProcessUpdate(context.Background(), routerTestUpdate()); err != nil {
		t.Fatalf("ProcessUpdate() error = %v", err)
	}

	want := []string{"parent", "first-child", "second-child"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("order = %#v, want %#v", order, want)
	}
}

func TestEmptyGroupAndNilMiddlewareResultAreSafe(t *testing.T) {
	app := newRouterTestApplication(t)
	var emptyMiddlewareCalls atomic.Int64
	var suppressedHandlerCalls atomic.Int64
	var laterHandlerCalls atomic.Int64

	empty := app.Group()
	empty.Use(func(next HandlerFunc) HandlerFunc {
		emptyMiddlewareCalls.Add(1)
		return next
	})

	suppressed := app.Group()
	suppressed.Use(func(HandlerFunc) HandlerFunc { return nil })
	suppressed.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
		suppressedHandlerCalls.Add(1)
		return nil
	}))
	app.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
		laterHandlerCalls.Add(1)
		return nil
	}))

	if err := app.ProcessUpdate(context.Background(), routerTestUpdate()); err != nil {
		t.Fatalf("ProcessUpdate() error = %v", err)
	}
	if got := emptyMiddlewareCalls.Load(); got != 0 {
		t.Fatalf("empty group middleware calls = %d, want 0", got)
	}
	if got := suppressedHandlerCalls.Load(); got != 0 {
		t.Fatalf("suppressed handler calls = %d, want 0", got)
	}
	if got := laterHandlerCalls.Load(); got != 1 {
		t.Fatalf("later handler calls = %d, want 1", got)
	}
}

func TestLegacyAddHandlerPreservesMultipleMatchesAndRemoveIsIdempotent(t *testing.T) {
	app := newRouterTestApplication(t)
	var firstCalls atomic.Int64
	var secondCalls atomic.Int64

	first := app.AddHandlerHandle(NewAnyHandler(func(context.Context, *Context) error {
		firstCalls.Add(1)
		return nil
	}))
	second := app.AddHandlerHandle(NewAnyHandler(func(context.Context, *Context) error {
		secondCalls.Add(1)
		return nil
	}))
	if first == nil || second == nil {
		t.Fatal("AddHandler() returned nil")
	}

	if err := app.ProcessUpdate(context.Background(), routerTestUpdate()); err != nil {
		t.Fatalf("first ProcessUpdate() error = %v", err)
	}
	if got := firstCalls.Load(); got != 1 {
		t.Fatalf("first handler calls = %d, want 1", got)
	}
	if got := secondCalls.Load(); got != 1 {
		t.Fatalf("second handler calls = %d, want 1", got)
	}

	if !first.Remove() {
		t.Fatal("first Remove() = false, want true")
	}
	if first.Remove() {
		t.Fatal("second Remove() = true, want false")
	}

	if err := app.ProcessUpdate(context.Background(), routerTestUpdate()); err != nil {
		t.Fatalf("second ProcessUpdate() error = %v", err)
	}
	if got := firstCalls.Load(); got != 1 {
		t.Fatalf("removed handler calls = %d, want 1", got)
	}
	if got := secondCalls.Load(); got != 2 {
		t.Fatalf("remaining handler calls = %d, want 2", got)
	}
}

func TestContextStopPropagationStopsLaterGroups(t *testing.T) {
	app := newRouterTestApplication(t)
	var laterCalls atomic.Int64
	var routedContext *Context

	app.GroupWithPriority(-1).AddHandler(NewAnyHandler(func(_ context.Context, ctx *Context) error {
		routedContext = ctx
		ctx.StopPropagation()
		return nil
	}))
	app.AddHandler(NewAnyHandler(func(context.Context, *Context) error {
		laterCalls.Add(1)
		return nil
	}))

	if err := app.ProcessUpdate(context.Background(), routerTestUpdate()); err != nil {
		t.Fatalf("ProcessUpdate() error = %v", err)
	}
	if got := laterCalls.Load(); got != 0 {
		t.Fatalf("later handler calls = %d, want 0", got)
	}
	if routedContext == nil || !routedContext.PropagationStopped() {
		t.Fatal("routed context did not record stopped propagation")
	}
}

func TestMiddlewareAndHandlersRunOutsideRouterLock(t *testing.T) {
	app := newRouterTestApplication(t)
	var handle *HandlerHandle
	var calls atomic.Int64

	app.Use(func(next HandlerFunc) HandlerFunc {
		// Middleware construction may itself update the router.
		app.Use(Middleware(func(next HandlerFunc) HandlerFunc { return next }))
		return func(ctx context.Context, tgctx *Context) error {
			handle.Remove()
			return next(ctx, tgctx)
		}
	})
	handle = app.AddHandlerHandle(NewAnyHandler(func(context.Context, *Context) error {
		calls.Add(1)
		return nil
	}))

	done := make(chan error, 1)
	go func() {
		done <- app.ProcessUpdate(context.Background(), routerTestUpdate())
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("ProcessUpdate() error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ProcessUpdate() deadlocked while middleware changed routing")
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("handler calls = %d, want 1", got)
	}
	if err := app.ProcessUpdate(context.Background(), routerTestUpdate()); err != nil {
		t.Fatalf("ProcessUpdate() after removal error = %v", err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("removed handler calls = %d, want 1", got)
	}
}

func TestRouterConcurrentRegisterRemoveAndProcess(t *testing.T) {
	app := newRouterTestApplication(t)
	group := app.Group()
	group.AddHandler(NewAnyHandler(func(context.Context, *Context) error { return nil }))

	const workers = 6
	const iterations = 250
	start := make(chan struct{})
	var wait sync.WaitGroup
	var processErrors atomic.Int64

	for worker := 0; worker < workers; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			for iteration := 0; iteration < iterations; iteration++ {
				if err := app.ProcessUpdate(context.Background(), routerTestUpdate()); err != nil {
					processErrors.Add(1)
				}
			}
		}()
	}

	for worker := 0; worker < workers; worker++ {
		wait.Add(1)
		go func(worker int) {
			defer wait.Done()
			<-start
			for iteration := 0; iteration < iterations; iteration++ {
				handle := app.AddHandlerHandle(NewAnyHandler(func(context.Context, *Context) error { return nil }))
				if handle == nil || !handle.Remove() {
					processErrors.Add(1)
				}
				group.SetPriority((worker + iteration) % 3)
			}
		}(worker)
	}

	close(start)
	wait.Wait()
	if got := processErrors.Load(); got != 0 {
		t.Fatalf("concurrent routing errors = %d, want 0", got)
	}
}

func newRouterTestApplication(t *testing.T) *Application {
	t.Helper()
	app, err := NewApplication(&tg.Bot{})
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}
	return app
}

func routerTestUpdate() *Update {
	return &Update{UpdateID: 1, Message: &tg.Message{MessageID: 1}}
}

func recordingMiddleware(events *[]string, name string) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, tgctx *Context) error {
			*events = append(*events, name+":before")
			err := next(ctx, tgctx)
			*events = append(*events, name+":after")
			return err
		}
	}
}

func namedRecordingHandler(order *[]string, name string) Handler {
	return NewAnyHandler(func(context.Context, *Context) error {
		*order = append(*order, name)
		return nil
	})
}
