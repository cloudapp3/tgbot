package ext

import (
	"context"
	"testing"

	tg "github.com/cloudapp3/tgbot"
	"github.com/cloudapp3/tgbot/tgbottest"
)

func TestCommandTextMatches(t *testing.T) {
	tests := []struct {
		name      string
		expected  string
		text      string
		username  string
		wantMatch bool
	}{
		{name: "plain command", expected: "start", text: "/start", username: "", wantMatch: true},
		{name: "command with args", expected: "start", text: "/start now", username: "", wantMatch: true},
		{name: "different command", expected: "start", text: "/help", username: "", wantMatch: false},
		{name: "case insensitive", expected: "start", text: "/START", username: "", wantMatch: true},
		{name: "mention to self matches", expected: "start", text: "/start@MyBot", username: "mybot", wantMatch: true},
		{name: "mention case insensitive", expected: "start", text: "/start@MYBOT extra", username: "MyBot", wantMatch: true},
		{name: "self mention cannot substitute command name", expected: "start", text: "/help@MyBot", username: "mybot", wantMatch: false},
		{name: "foreign mention wrong name rejected even unresolved", expected: "start", text: "/help@OtherBot", username: "", wantMatch: false},
		{name: "mention to other bot rejects", expected: "start", text: "/start@OtherBot", username: "mybot", wantMatch: false},
		{name: "unknown username keeps legacy behavior", expected: "start", text: "/start@OtherBot", username: "", wantMatch: true},
		{name: "empty mention treated as plain command", expected: "start", text: "/start@ now", username: "mybot", wantMatch: true},
		{name: "nbsp separator still resolves mention", expected: "start", text: "/start@MyBot\u00a0now", username: "mybot", wantMatch: true},
		{name: "nbsp separator still checks foreign mention", expected: "start", text: "/start@OtherBot\u00a0now", username: "mybot", wantMatch: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := commandTextMatches(test.expected, test.text, func() string { return test.username })
			if got != test.wantMatch {
				t.Fatalf("commandTextMatches(%q, %q) = %t, want %t", test.expected, test.text, got, test.wantMatch)
			}
		})
	}
}

func TestCommandMentionExtraction(t *testing.T) {
	tests := map[string]string{
		"/start":                "",
		"/start@MyBot":          "mybot",
		" /start@MyBot arg ":    "mybot",
		"/start@MyBot\targ":     "mybot",
		"/start@OtherBot\u00a0": "otherbot",
		"not a command":         "",
		"":                      "",
	}

	for text, want := range tests {
		if got := commandMention(text); got != want {
			t.Fatalf("commandMention(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestCommandHandlerIgnoresForeignMentions(t *testing.T) {
	server := tgbottest.NewServer()
	defer server.Close()

	bot, err := tg.NewBot("123:test-token", tg.WithAPIURL(server.URL()), tg.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}
	if err := server.Enqueue(200, tgbottest.Envelope{OK: true, Result: tg.User{ID: 42, IsBot: true, Username: "MyBot"}}); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}

	app, err := NewApplication(bot)
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}

	handled := 0
	app.AddHandler(NewCommandHandler("start", func(ctx context.Context, c *Context) error {
		handled++
		return nil
	}))

	texts := []string{
		"/start@OtherBot",
		"/start@MyBot",
		"/start",
		"/start@MyBot again",
	}
	for index, text := range texts {
		update := &tg.Update{UpdateID: int64(index) + 1, Message: &tg.Message{Text: text}}
		if err := app.ProcessUpdate(context.Background(), update); err != nil {
			t.Fatalf("ProcessUpdate(%q) error = %v", text, err)
		}
	}

	if handled != 3 {
		t.Fatalf("handler ran %d times for %+v, want 3 (foreign mention rejected)", handled, texts)
	}
	if requests := len(server.Requests()); requests != 1 {
		t.Fatalf("telegram request count = %d, want 1 cached getMe only", requests)
	}
}

func TestCommandHandlerFallsBackWhenUsernameUnavailable(t *testing.T) {
	server := tgbottest.NewServer()
	url := server.URL()
	client := server.Client()
	server.Close() // every getMe attempt now fails immediately

	bot, err := tg.NewBot("123:test-token", tg.WithAPIURL(url), tg.WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	app, err := NewApplication(bot)
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}

	handled := 0
	app.AddHandler(NewCommandHandler("start", func(ctx context.Context, c *Context) error {
		handled++
		return nil
	}))

	update := &tg.Update{Message: &tg.Message{Text: "/start@OtherBot"}}
	if err := app.ProcessUpdate(context.Background(), update); err != nil {
		t.Fatalf("ProcessUpdate() error = %v", err)
	}
	if handled != 1 {
		t.Fatalf("handler ran %d times with unresolvable username, want 1 (legacy behavior)", handled)
	}
}

func TestMessageTierHandlersIgnoreCallbackCarriedCommands(t *testing.T) {
	server := tgbottest.NewServer()
	defer server.Close()

	bot, err := tg.NewBot("123:test-token", tg.WithAPIURL(server.URL()), tg.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("NewBot() error = %v", err)
	}

	app, err := NewApplication(bot)
	if err != nil {
		t.Fatalf("NewApplication() error = %v", err)
	}

	commandHandled, messageHandled, callbackHandled := 0, 0, 0
	app.AddHandler(NewCommandHandler("menu", func(context.Context, *Context) error {
		commandHandled++
		return nil
	}))
	app.AddHandler(NewMessageHandler(CommandFilter(), func(context.Context, *Context) error {
		messageHandled++
		return nil
	}))
	app.AddHandler(NewCallbackQueryHandler(nil, func(context.Context, *Context) error {
		callbackHandled++
		return nil
	}))

	carrier := &tg.Message{MessageID: 5, Chat: &tg.Chat{ID: 2, Type: "private"}, Text: "/menu"}
	update := &tg.Update{
		UpdateID:      7,
		CallbackQuery: &tg.CallbackQuery{ID: "cb", Data: "/menu", Message: carrier},
	}
	if err := app.ProcessUpdate(context.Background(), update); err != nil {
		t.Fatalf("ProcessUpdate() error = %v", err)
	}

	if commandHandled != 0 || messageHandled != 0 {
		t.Fatalf("message-tier handlers ran on callback carrier (command=%d message=%d), want 0/0", commandHandled, messageHandled)
	}
	if callbackHandled != 1 {
		t.Fatalf("callback handler ran %d times, want 1", callbackHandled)
	}
	if requests := len(server.Requests()); requests != 0 {
		t.Fatalf("telegram request count = %d, want 0 (no getMe on guarded path)", requests)
	}
}
