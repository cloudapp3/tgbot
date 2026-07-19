package ext

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	tg "github.com/cloudapp3/tgbot"
)

const (
	defaultWebhookBodyLimit     = int64(4 << 20)
	defaultMaxConcurrentUpdates = 1
	defaultUpdateQueueSize      = 64
)

// ErrorHandler handles errors produced by routed handlers.
type ErrorHandler func(context.Context, *Context, error)

// Option configures Application.
type Option func(*Application)

// Application provides PTB-like update routing on top of tg.Bot.
type Application struct {
	bot                  *tg.Bot
	bodyLimit            int64
	continueOnError      bool
	maxConcurrentUpdates int
	updateQueueSize      int
	handlerTimeout       time.Duration
	panicHandle          PanicHandler

	mu          sync.RWMutex
	router      routerState
	errorHandle ErrorHandler
}

// NewApplication creates an update dispatcher bound to a bot instance.
func NewApplication(bot *tg.Bot, opts ...Option) (*Application, error) {
	if bot == nil {
		return nil, fmt.Errorf("telegram bot is nil")
	}

	app := &Application{
		bot:                  bot,
		bodyLimit:            defaultWebhookBodyLimit,
		continueOnError:      true,
		maxConcurrentUpdates: defaultMaxConcurrentUpdates,
		updateQueueSize:      defaultUpdateQueueSize,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(app)
		}
	}
	if app.bodyLimit <= 0 {
		app.bodyLimit = defaultWebhookBodyLimit
	}
	if app.maxConcurrentUpdates <= 0 {
		app.maxConcurrentUpdates = defaultMaxConcurrentUpdates
	}
	if app.updateQueueSize < 0 {
		app.updateQueueSize = defaultUpdateQueueSize
	}
	return app, nil
}

// WithWebhookBodyLimit overrides max webhook body size.
func WithWebhookBodyLimit(limit int64) Option {
	return func(app *Application) {
		if app != nil && limit > 0 {
			app.bodyLimit = limit
		}
	}
}

// WithErrorHandler sets a global error callback.
func WithErrorHandler(handler ErrorHandler) Option {
	return func(app *Application) {
		if app != nil {
			app.errorHandle = handler
		}
	}
}

// WithContinueOnError controls whether dispatcher continues after a handler error.
func WithContinueOnError(enabled bool) Option {
	return func(app *Application) {
		if app != nil {
			app.continueOnError = enabled
		}
	}
}

// WithMaxConcurrentUpdates sets the fixed number of dispatcher workers.
func WithMaxConcurrentUpdates(count int) Option {
	return func(app *Application) {
		if app != nil && count > 0 {
			app.maxConcurrentUpdates = count
		}
	}
}

// WithUpdateQueueSize sets the bounded dispatcher queue capacity.
// A size of zero creates an unbuffered queue.
func WithUpdateQueueSize(size int) Option {
	return func(app *Application) {
		if app != nil && size >= 0 {
			app.updateQueueSize = size
		}
	}
}

// WithHandlerTimeout limits each update's handler execution time.
// Handlers must observe context cancellation for timely shutdown.
func WithHandlerTimeout(timeout time.Duration) Option {
	return func(app *Application) {
		if app != nil && timeout > 0 {
			app.handlerTimeout = timeout
		}
	}
}

// WithPanicHandler sets the callback for recovered dispatcher panics.
func WithPanicHandler(handler PanicHandler) Option {
	return func(app *Application) {
		if app != nil {
			app.panicHandle = handler
		}
	}
}

// Bot returns the bound bot instance.
func (app *Application) Bot() *tg.Bot {
	if app == nil {
		return nil
	}
	return app.bot
}

// SetErrorHandler updates the global handler error callback.
func (app *Application) SetErrorHandler(handler ErrorHandler) {
	if app == nil {
		return
	}
	app.mu.Lock()
	defer app.mu.Unlock()
	app.errorHandle = handler
}

// ProcessUpdate routes an update through all matching handlers.
func (app *Application) ProcessUpdate(ctx context.Context, update *Update) error {
	if app == nil {
		return fmt.Errorf("application is nil")
	}
	if update == nil {
		return fmt.Errorf("update is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	contextValue := &Context{
		Bot:    app.bot,
		Update: update,
	}
	routing, errorHandler, continueOnError := app.snapshotRouting()

	var firstErr error
	for _, group := range routing.groups {
		if ctxErr := ctx.Err(); ctxErr != nil {
			if errorHandler != nil && !errors.Is(firstErr, ctxErr) {
				errorHandler(ctx, contextValue, ctxErr)
			}
			return ctxErr
		}
		if contextValue.PropagationStopped() {
			break
		}
		if len(group.handlers) == 0 {
			continue
		}
		if !group.matches(contextValue) {
			continue
		}

		var matched Handler
		for _, registered := range group.handlers {
			if registered.handler != nil && registered.handler.Match(contextValue) {
				matched = registered.handler
				break
			}
		}
		if matched == nil {
			continue
		}

		call := HandlerFunc(func(ctx context.Context, tgctx *Context) error {
			return matched.Handle(ctx, tgctx)
		})
		call = wrapHandler(call, group.middleware)
		call = wrapHandler(call, routing.globalMiddleware)

		var err error
		if call != nil {
			err = call(ctx, contextValue)
		}
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			if errorHandler != nil {
				errorHandler(ctx, contextValue, err)
			}
			if !continueOnError {
				return err
			}
		}
	}
	return firstErr
}

func (app *Application) effectiveBodyLimit() int64 {
	if app == nil || app.bodyLimit <= 0 {
		return defaultWebhookBodyLimit
	}
	return app.bodyLimit
}
