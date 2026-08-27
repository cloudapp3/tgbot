package ext

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode"

	tg "github.com/cloudapp3/tgbot"
)

// Context holds routing state for handlers.
type Context struct {
	Bot    *tg.Bot
	Update *Update

	propagationStopped bool
}

// StopPropagation prevents later handler groups from processing this update.
// The currently running handler and its middleware are allowed to finish.
func (ctx *Context) StopPropagation() {
	if ctx == nil {
		return
	}
	ctx.propagationStopped = true
}

// PropagationStopped reports whether later handler groups should be skipped.
func (ctx *Context) PropagationStopped() bool {
	return ctx != nil && ctx.propagationStopped
}

// UpdateType returns the concrete update type.
func (ctx *Context) UpdateType() UpdateType {
	if ctx == nil || ctx.Update == nil {
		return UpdateTypeUnknown
	}
	return ctx.Update.Type()
}

// EffectiveMessage returns the first message-like payload.
func (ctx *Context) EffectiveMessage() *tg.Message {
	if ctx == nil || ctx.Update == nil {
		return nil
	}
	return ctx.Update.EffectiveMessage()
}

// Command extracts command and args from the effective message text.
func (ctx *Context) Command() (string, string, bool) {
	if ctx == nil || ctx.Update == nil {
		return "", "", false
	}
	return ctx.Update.Command()
}

// Handler is the routing contract used by Application.
type Handler interface {
	Match(*Context) bool
	Handle(context.Context, *Context) error
}

// HandlerFunc is an adapter for handler callbacks.
type HandlerFunc func(context.Context, *Context) error

// Middleware wraps a handler callback.
type Middleware func(HandlerFunc) HandlerFunc

type handlerAdapter struct {
	match func(*Context) bool
	call  HandlerFunc
}

func (handler *handlerAdapter) Match(ctx *Context) bool {
	if handler == nil || handler.match == nil {
		return false
	}
	return handler.match(ctx)
}

func (handler *handlerAdapter) Handle(ctx context.Context, tgctx *Context) error {
	if handler == nil || handler.call == nil {
		return nil
	}
	return handler.call(ctx, tgctx)
}

// NewAnyHandler registers a handler that receives all updates.
func NewAnyHandler(fn HandlerFunc) Handler {
	return &handlerAdapter{
		match: func(*Context) bool { return true },
		call:  fn,
	}
}

// NewTypeHandler registers a handler for a specific update type.
func NewTypeHandler(updateType UpdateType, fn HandlerFunc) Handler {
	return &handlerAdapter{
		match: func(ctx *Context) bool {
			return ctx != nil && ctx.UpdateType() == updateType
		},
		call: fn,
	}
}

// NewMessageHandler registers a handler for message-like updates. Updates
// that only carry a message behind a callback query do not match.
func NewMessageHandler(filter Filter, fn HandlerFunc) Handler {
	effectiveFilter := filter
	if effectiveFilter == nil {
		effectiveFilter = AnyFilter()
	}

	return &handlerAdapter{
		match: func(ctx *Context) bool {
			if ctx == nil || callbackCarried(ctx) || ctx.EffectiveMessage() == nil {
				return false
			}
			return effectiveFilter.Match(ctx)
		},
		call: fn,
	}
}

// NewCommandHandler registers a handler for a specific command name.
//
// Commands addressed with a mention (for example "/start@MyBot") match only
// when the command name equals this handler's command and the mention equals
// the bot's own username. The username is resolved with Bot.Me on demand and
// cached; when it cannot be resolved, matching falls back to ignoring mentions
// entirely.
func NewCommandHandler(command string, fn HandlerFunc) Handler {
	expected := normalizeCommand(command)
	return &handlerAdapter{
		match: func(ctx *Context) bool {
			if expected == "" || ctx == nil || callbackCarried(ctx) {
				return false
			}
			message := ctx.EffectiveMessage()
			if message == nil {
				return false
			}
			return commandTextMatches(expected, message.Text, func() string {
				return ownUsername(ctx.Bot)
			})
		},
		call: fn,
	}
}

// NewCallbackQueryHandler registers a callback query handler.
// If pattern is nil, every callback query will match.
func NewCallbackQueryHandler(pattern *regexp.Regexp, fn HandlerFunc) Handler {
	return &handlerAdapter{
		match: func(ctx *Context) bool {
			if ctx == nil || ctx.Update == nil || ctx.Update.CallbackQuery == nil {
				return false
			}
			if pattern == nil {
				return true
			}
			return pattern.MatchString(ctx.Update.CallbackQuery.Data)
		},
		call: fn,
	}
}

func normalizeCommand(command string) string {
	normalized := strings.TrimSpace(command)
	normalized = strings.TrimPrefix(normalized, "/")
	if mention := strings.Index(normalized, "@"); mention >= 0 {
		normalized = normalized[:mention]
	}
	return strings.ToLower(strings.TrimSpace(normalized))
}

// commandTextMatches reports whether a raw command text like "/start@MyBot"
// refers to the expected command. The command name must match regardless of
// mentions. A mentioned command additionally requires the mention to equal
// the bot's own username (resolved lazily through resolveOwn); while the
// username stays unresolvable, legacy behavior matches the command name
// regardless of who was addressed.
func commandTextMatches(expected, text string, resolveOwn func() string) bool {
	name, _, ok := tg.ParseCommand(text)
	if !ok || !strings.EqualFold(name, expected) {
		return false
	}
	mention := commandMention(text)
	if mention == "" {
		return true
	}
	ownUsername := resolveOwn()
	if ownUsername == "" {
		return true
	}
	return strings.EqualFold(mention, ownUsername)
}

// commandMention extracts the lowercased "@target" of the leading command
// token, or "" when the token carries no mention. The token boundary uses the
// same separator set as tg.ParseCommand, while the mention itself ends at any
// whitespace character because usernames never contain one.
func commandMention(text string) string {
	token := strings.TrimSpace(text)
	if index := strings.IndexAny(token, " \t\n\r"); index >= 0 {
		token = token[:index]
	}
	_, target, found := strings.Cut(token, "@")
	if !found {
		return ""
	}
	target = strings.TrimSpace(target)
	// Usernames never contain whitespace, so anything after one belongs to
	// the arguments even when tg.ParseCommand does not treat it as a token
	// separator (for example a non-breaking space).
	if index := strings.IndexFunc(target, unicode.IsSpace); index >= 0 {
		target = target[:index]
	}
	return strings.ToLower(target)
}

// ownUsernameTimeout bounds the network resolution behind mention matching so
// routing never stalls on an unresponsive API endpoint.
const ownUsernameTimeout = 3 * time.Second

// ownUsername resolves the bot's username via Bot.Me for mention checks.
// It returns "" when unavailable, including on resolution failure.
func ownUsername(bot *tg.Bot) string {
	if bot == nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), ownUsernameTimeout)
	defer cancel()
	user, err := bot.Me(ctx)
	if err != nil || user.Username == "" {
		return ""
	}
	return user.Username
}
