package ext

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

var (
	// ErrUpdateQueueFull indicates that TryEnqueue could not admit an update.
	ErrUpdateQueueFull = errors.New("telegram update queue is full")
	// ErrDispatcherClosed indicates that a dispatcher no longer accepts updates.
	ErrDispatcherClosed = errors.New("telegram update dispatcher is closed")
)

// PanicHandler observes a panic recovered while processing an update.
type PanicHandler func(context.Context, *Context, *PanicError)

// PanicError describes a panic recovered by Dispatcher.
type PanicError struct {
	Value any
	Stack []byte
}

// Error implements error.
func (err *PanicError) Error() string {
	if err == nil {
		return "panic while processing telegram update"
	}
	return fmt.Sprintf("panic while processing telegram update: %v", err.Value)
}

// Unwrap exposes a recovered error value when possible.
func (err *PanicError) Unwrap() error {
	if err == nil {
		return nil
	}
	recovered, _ := err.Value.(error)
	return recovered
}

// Dispatcher owns a bounded update queue and a fixed worker pool.
type Dispatcher struct {
	app            *Application
	queue          chan dispatchJob
	handlerTimeout time.Duration
	panicHandler   PanicHandler

	acceptMu  sync.RWMutex
	accepting atomic.Bool
	closing   chan struct{}
	done      chan struct{}

	shutdownOnce sync.Once
	forceOnce    sync.Once
	workers      sync.WaitGroup

	activeMu      sync.Mutex
	activeCancels map[uint64]context.CancelFunc
	nextActiveID  uint64
	forced        bool
}

type dispatchJob struct {
	ctx    context.Context
	update *Update
	result chan<- error
}

// NewDispatcher creates a dispatcher and starts its fixed worker pool.
func NewDispatcher(app *Application) (*Dispatcher, error) {
	if app == nil {
		return nil, fmt.Errorf("application is nil")
	}

	app.mu.RLock()
	workerCount := app.maxConcurrentUpdates
	queueSize := app.updateQueueSize
	handlerTimeout := app.handlerTimeout
	panicHandler := app.panicHandle
	app.mu.RUnlock()
	if workerCount <= 0 {
		workerCount = defaultMaxConcurrentUpdates
	}
	if queueSize < 0 {
		queueSize = defaultUpdateQueueSize
	}

	dispatcher := &Dispatcher{
		app:            app,
		queue:          make(chan dispatchJob, queueSize),
		handlerTimeout: handlerTimeout,
		panicHandler:   panicHandler,
		closing:        make(chan struct{}),
		done:           make(chan struct{}),
		activeCancels:  make(map[uint64]context.CancelFunc, workerCount),
	}
	dispatcher.accepting.Store(true)
	dispatcher.workers.Add(workerCount)
	for worker := 0; worker < workerCount; worker++ {
		go dispatcher.worker()
	}
	go func() {
		dispatcher.workers.Wait()
		close(dispatcher.done)
	}()
	return dispatcher, nil
}

// Dispatch admits an update with backpressure and waits for its result.
func (dispatcher *Dispatcher) Dispatch(ctx context.Context, update *Update) error {
	ctx = nonNilContext(ctx)
	if update == nil {
		return fmt.Errorf("update is nil")
	}

	result := make(chan error, 1)
	job := dispatchJob{ctx: ctx, update: update, result: result}
	if err := dispatcher.submit(ctx, job, false); err != nil {
		return err
	}

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Enqueue admits an update with backpressure and returns before processing.
// Request cancellation is detached after the update has been admitted.
func (dispatcher *Dispatcher) Enqueue(ctx context.Context, update *Update) error {
	ctx = nonNilContext(ctx)
	if update == nil {
		return fmt.Errorf("update is nil")
	}
	job := dispatchJob{ctx: context.WithoutCancel(ctx), update: update}
	return dispatcher.submit(ctx, job, false)
}

func (dispatcher *Dispatcher) enqueueAttached(ctx context.Context, update *Update) error {
	ctx = nonNilContext(ctx)
	if update == nil {
		return fmt.Errorf("update is nil")
	}
	return dispatcher.submit(ctx, dispatchJob{ctx: ctx, update: update}, false)
}

// TryEnqueue admits an update without waiting for queue capacity.
// Request cancellation is detached after the update has been admitted.
func (dispatcher *Dispatcher) TryEnqueue(ctx context.Context, update *Update) error {
	ctx = nonNilContext(ctx)
	if update == nil {
		return fmt.Errorf("update is nil")
	}
	job := dispatchJob{ctx: context.WithoutCancel(ctx), update: update}
	return dispatcher.submit(ctx, job, true)
}

// Shutdown stops admission, drains accepted updates, and waits for workers.
// If ctx expires, active and queued handler contexts are canceled before returning.
func (dispatcher *Dispatcher) Shutdown(ctx context.Context) error {
	if dispatcher == nil {
		return nil
	}
	ctx = nonNilContext(ctx)
	dispatcher.shutdownOnce.Do(dispatcher.stopAccepting)

	select {
	case <-dispatcher.done:
		return nil
	default:
	}

	select {
	case <-dispatcher.done:
		return nil
	case <-ctx.Done():
		dispatcher.forceOnce.Do(dispatcher.cancelHandlers)
		return ctx.Err()
	}
}

// Done is closed after Shutdown has drained the queue and all workers exit.
func (dispatcher *Dispatcher) Done() <-chan struct{} {
	if dispatcher == nil {
		done := make(chan struct{})
		close(done)
		return done
	}
	return dispatcher.done
}

func (dispatcher *Dispatcher) submit(ctx context.Context, job dispatchJob, nonBlocking bool) error {
	if dispatcher == nil {
		return ErrDispatcherClosed
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	dispatcher.acceptMu.RLock()
	defer dispatcher.acceptMu.RUnlock()
	if !dispatcher.accepting.Load() {
		return ErrDispatcherClosed
	}

	if nonBlocking {
		select {
		case dispatcher.queue <- job:
			return nil
		case <-dispatcher.closing:
			return ErrDispatcherClosed
		default:
			return ErrUpdateQueueFull
		}
	}

	select {
	case dispatcher.queue <- job:
		return nil
	case <-dispatcher.closing:
		return ErrDispatcherClosed
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (dispatcher *Dispatcher) stopAccepting() {
	dispatcher.accepting.Store(false)
	close(dispatcher.closing)

	// A writer lock waits for any admission already selecting on queue to finish,
	// making it safe to close the jobs channel without racing a sender.
	dispatcher.acceptMu.Lock()
	close(dispatcher.queue)
	dispatcher.acceptMu.Unlock()
}

func (dispatcher *Dispatcher) worker() {
	defer dispatcher.workers.Done()
	for job := range dispatcher.queue {
		err := dispatcher.process(job)
		if job.result != nil {
			job.result <- err
		}
	}
}

func (dispatcher *Dispatcher) process(job dispatchJob) (err error) {
	processCtx, cancel := context.WithCancel(nonNilContext(job.ctx))
	activeID, forced := dispatcher.registerHandler(cancel)
	if forced {
		cancel()
	}
	defer func() {
		dispatcher.unregisterHandler(activeID)
		cancel()
	}()

	if dispatcher.handlerTimeout > 0 {
		var timeoutCancel context.CancelFunc
		processCtx, timeoutCancel = context.WithTimeout(processCtx, dispatcher.handlerTimeout)
		defer timeoutCancel()
	}

	panicContext := &Context{Bot: dispatcher.app.bot, Update: job.update}
	defer func() {
		if recovered := recover(); recovered != nil {
			panicErr := &PanicError{Value: recovered, Stack: debug.Stack()}
			dispatcher.callPanicHandler(processCtx, panicContext, panicErr)
			dispatcher.reportPanic(processCtx, job.update, panicErr)
			err = panicErr
		}
	}()

	if err := processCtx.Err(); err != nil {
		return err
	}
	err = dispatcher.app.ProcessUpdate(processCtx, job.update)
	if err == nil && processCtx.Err() != nil {
		err = processCtx.Err()
		dispatcher.app.reportError(processCtx, job.update, err)
	}
	return err
}

func (dispatcher *Dispatcher) registerHandler(cancel context.CancelFunc) (uint64, bool) {
	dispatcher.activeMu.Lock()
	defer dispatcher.activeMu.Unlock()
	dispatcher.nextActiveID++
	activeID := dispatcher.nextActiveID
	dispatcher.activeCancels[activeID] = cancel
	return activeID, dispatcher.forced
}

func (dispatcher *Dispatcher) unregisterHandler(activeID uint64) {
	dispatcher.activeMu.Lock()
	delete(dispatcher.activeCancels, activeID)
	dispatcher.activeMu.Unlock()
}

func (dispatcher *Dispatcher) cancelHandlers() {
	dispatcher.activeMu.Lock()
	dispatcher.forced = true
	cancels := make([]context.CancelFunc, 0, len(dispatcher.activeCancels))
	for _, cancel := range dispatcher.activeCancels {
		cancels = append(cancels, cancel)
	}
	dispatcher.activeMu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}

func (dispatcher *Dispatcher) callPanicHandler(ctx context.Context, routed *Context, panicErr *PanicError) {
	if dispatcher.panicHandler == nil {
		return
	}
	defer func() {
		_ = recover()
	}()
	dispatcher.panicHandler(ctx, routed, panicErr)
}

func (dispatcher *Dispatcher) reportPanic(ctx context.Context, update *Update, panicErr *PanicError) {
	defer func() {
		_ = recover()
	}()
	dispatcher.app.reportError(ctx, update, panicErr)
}

func nonNilContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
