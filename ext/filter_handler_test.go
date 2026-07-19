package ext

import (
	"context"
	"regexp"
	"testing"

	tg "github.com/cloudapp3/tgbot"
)

func TestBuiltInFilters(t *testing.T) {
	messageContext := &Context{Update: &Update{
		Message: &tg.Message{Text: " /Start@ExampleBot one two "},
	}}
	emptyContext := &Context{Update: &Update{Message: &tg.Message{Text: " \t "}}}
	callbackContext := &Context{Update: &Update{CallbackQuery: &tg.CallbackQuery{Data: "item:42"}}}

	assertFilterMatch(t, AnyFilter(), messageContext, true)
	assertFilterMatch(t, TextFilter(), messageContext, true)
	assertFilterMatch(t, TextFilter(), emptyContext, false)
	assertFilterMatch(t, CommandFilter(), messageContext, true)
	assertFilterMatch(t, CommandFilter(), callbackContext, false)
	assertFilterMatch(t, RegexFilter(regexp.MustCompile(`(?i)start`)), messageContext, true)
	assertFilterMatch(t, RegexFilter(nil), messageContext, false)
	assertFilterMatch(t, UpdateTypeFilter(UpdateTypeMessage), messageContext, true)
	assertFilterMatch(t, UpdateTypeFilter(UpdateTypeCallbackQuery), messageContext, false)
	assertFilterMatch(t, UpdateTypeFilter(UpdateTypeUnknown), messageContext, false)
	assertFilterMatch(t, And(TextFilter(), CommandFilter()), messageContext, true)
	assertFilterMatch(t, And(), messageContext, false)
	assertFilterMatch(t, Or(nil, CommandFilter()), messageContext, true)
	assertFilterMatch(t, Or(), messageContext, false)
	assertFilterMatch(t, Not(CommandFilter()), messageContext, false)
	assertFilterMatch(t, Not(nil), messageContext, true)

	var nilFilter FilterFunc
	if nilFilter.Match(messageContext) {
		t.Fatal("nil FilterFunc matched")
	}
}

func TestBuiltInHandlers(t *testing.T) {
	messageContext := &Context{Update: &Update{
		Message: &tg.Message{Text: "/Start@ExampleBot one two"},
	}}
	callbackContext := &Context{Update: &Update{
		CallbackQuery: &tg.CallbackQuery{Data: "item:42"},
	}}

	tests := []struct {
		name    string
		handler Handler
		ctx     *Context
		match   bool
	}{
		{name: "any", handler: NewAnyHandler(nil), ctx: messageContext, match: true},
		{name: "type", handler: NewTypeHandler(UpdateTypeMessage, nil), ctx: messageContext, match: true},
		{name: "wrong type", handler: NewTypeHandler(UpdateTypeCallbackQuery, nil), ctx: messageContext, match: false},
		{name: "message", handler: NewMessageHandler(CommandFilter(), nil), ctx: messageContext, match: true},
		{name: "message missing", handler: NewMessageHandler(nil, nil), ctx: callbackContext, match: false},
		{name: "command normalized", handler: NewCommandHandler(" /START@OtherBot ", nil), ctx: messageContext, match: true},
		{name: "command empty", handler: NewCommandHandler(" ", nil), ctx: messageContext, match: false},
		{name: "callback all", handler: NewCallbackQueryHandler(nil, nil), ctx: callbackContext, match: true},
		{name: "callback regexp", handler: NewCallbackQueryHandler(regexp.MustCompile(`^item:\d+$`), nil), ctx: callbackContext, match: true},
		{name: "callback mismatch", handler: NewCallbackQueryHandler(regexp.MustCompile(`^other`), nil), ctx: callbackContext, match: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.handler.Match(test.ctx); got != test.match {
				t.Fatalf("Match() = %t, want %t", got, test.match)
			}
			if err := test.handler.Handle(context.Background(), test.ctx); err != nil {
				t.Fatalf("Handle() error = %v", err)
			}
		})
	}

	if got := (*Context)(nil).UpdateType(); got != UpdateTypeUnknown {
		t.Fatalf("nil Context.UpdateType() = %q", got)
	}
	if (*Context)(nil).EffectiveMessage() != nil {
		t.Fatal("nil Context.EffectiveMessage() != nil")
	}
	if command, args, ok := messageContext.Command(); command != "start" || args != "one two" || !ok {
		t.Fatalf("Command() = %q, %q, %t", command, args, ok)
	}
	if command, args, ok := (*Context)(nil).Command(); command != "" || args != "" || ok {
		t.Fatalf("nil Context.Command() = %q, %q, %t", command, args, ok)
	}
}

func assertFilterMatch(t *testing.T, filter Filter, ctx *Context, want bool) {
	t.Helper()
	if got := filter.Match(ctx); got != want {
		t.Fatalf("%T.Match() = %t, want %t", filter, got, want)
	}
}
