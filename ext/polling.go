package ext

import (
	"context"
	"fmt"
	"time"

	tg "github.com/cloudapp3/tgbot"
)

const defaultPollingShutdownTimeout = 5 * time.Second

// PollingOption configures Application.RunPolling.
type PollingOption = tg.UpdatePollerOption

// WithPollingAllowedUpdates converts ext update types into poller allowed_updates values.
func WithPollingAllowedUpdates(updateTypes ...UpdateType) PollingOption {
	rootTypes := make([]tg.UpdateType, 0, len(updateTypes))
	for _, updateType := range updateTypes {
		if updateType == UpdateTypeUnknown {
			continue
		}
		rootTypes = append(rootTypes, tg.UpdateType(updateType))
	}
	return tg.WithPollerAllowedUpdates(rootTypes...)
}

// WithPollingNonBlockingDispatch allows the root poller to drop local updates
// instead of waiting when its downstream channel is full.
func WithPollingNonBlockingDispatch() PollingOption {
	return tg.WithPollerNonBlockingDispatch()
}

// RunPolling starts long polling in the background and routes updates through the application.
func (app *Application) RunPolling(ctx context.Context, opts ...PollingOption) error {
	if app == nil {
		return fmt.Errorf("application is nil")
	}
	if app.bot == nil {
		return fmt.Errorf("telegram bot is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	poller, err := app.bot.StartUpdatePoller(ctx, opts...)
	if err != nil {
		return err
	}
	dispatcher, err := NewDispatcher(app)
	if err != nil {
		poller.Stop()
		return err
	}
	defer func() {
		poller.Stop()
		// The run context may already be canceled; give workers a bounded drain window.
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultPollingShutdownTimeout)
		defer cancel()
		_ = dispatcher.Shutdown(shutdownCtx)
	}()

	updatesCh := poller.Updates()
	errorsCh := poller.Errors()
	continueOnError := app.shouldContinueOnError()
	for updatesCh != nil || errorsCh != nil {
		select {
		case <-ctx.Done():
			return nil
		case err, ok := <-errorsCh:
			if !ok {
				errorsCh = nil
				continue
			}
			if err == nil {
				continue
			}
			app.reportError(ctx, nil, err)
			if !continueOnError {
				return err
			}
		case update, ok := <-updatesCh:
			if !ok {
				updatesCh = nil
				continue
			}
			wrapped := WrapUpdate(update)
			if continueOnError {
				if err := dispatcher.enqueueAttached(ctx, wrapped); err != nil {
					if ctx.Err() != nil {
						return nil
					}
					return err
				}
				continue
			}
			if err := dispatcher.Dispatch(ctx, wrapped); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return err
			}
		}
	}
	return nil
}

func (app *Application) shouldContinueOnError() bool {
	if app == nil {
		return false
	}
	_, _, continueOnError := app.snapshotRouting()
	return continueOnError
}

func (app *Application) reportError(ctx context.Context, update *Update, err error) {
	if app == nil || err == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	_, errorHandler, _ := app.snapshotRouting()
	if errorHandler == nil {
		return
	}
	errorHandler(ctx, &Context{Bot: app.bot, Update: update}, err)
}
