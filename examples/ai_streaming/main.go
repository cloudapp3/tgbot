// Run with BOT_TOKEN set, then send /ask in a private chat. The text is
// simulated locally so no model account or additional API key is needed.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/cloudapp3/tgbot"
	"github.com/cloudapp3/tgbot/ext"
)

type draftKey struct{ chat, id int64 }

type drafts struct {
	mu     sync.Mutex
	active map[draftKey]context.CancelFunc
}

func (d *drafts) start(parent context.Context, key draftKey) (context.Context, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, exists := d.active[key]; exists {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	d.active[key] = cancel
	return ctx, true
}

func (d *drafts) stop(key draftKey) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if cancel := d.active[key]; cancel != nil {
		cancel()
	}
}

func (d *drafts) finish(key draftKey) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.active[key]()
	delete(d.active, key)
}

func main() {
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		log.Fatal("BOT_TOKEN is required")
	}
	bot, err := tgbot.NewBot(token)
	if err != nil {
		log.Fatal(err)
	}
	app, err := ext.NewApplication(bot)
	if err != nil {
		log.Fatal(err)
	}
	ctx, shutdown := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer shutdown()
	pending := drafts{active: make(map[draftKey]context.CancelFunc)}
	var workers sync.WaitGroup

	app.AddHandler(ext.NewCommandHandler("ask", func(_ context.Context, c *ext.Context) error {
		m := c.EffectiveMessage()
		if m == nil || m.Chat == nil || m.Chat.Type != "private" || m.MessageID == 0 {
			return nil
		}
		// Message IDs are unique within a chat. The worker must outlive the handler.
		key := draftKey{m.Chat.ID, m.MessageID}
		job, ok := pending.start(ctx, key)
		if !ok {
			return nil
		}
		workers.Add(1)
		go func() {
			defer workers.Done()
			defer pending.finish(key)
			if err := stream(job, bot, key, 800*time.Millisecond); err != nil && job.Err() == nil {
				log.Print("could not send reply")
			}
		}()
		return nil
	}))
	app.AddHandler(ext.NewTypeHandler(ext.UpdateTypeStoppedMessageGeneration, func(_ context.Context, c *ext.Context) error {
		stop := c.Update.StoppedMessageGeneration
		if stop != nil && stop.Chat != nil {
			pending.stop(draftKey{stop.Chat.ID, stop.DraftID})
		}
		return nil
	}))

	err = app.RunPolling(ctx, ext.WithPollingAllowedUpdates(ext.UpdateTypeMessage, ext.UpdateTypeStoppedMessageGeneration))
	shutdown()
	workers.Wait()
	if err != nil {
		log.Print("polling stopped with an error")
	}
}

var chunks = []string{"Here is", " a simulated", " answer.", " Each update", " replaces the draft", " until this final message."}

func stream(ctx context.Context, bot *tgbot.Bot, key draftKey, interval time.Duration) error {
	// Empty text displays the thinking placeholder. Each update replaces the whole draft.
	draft := &tgbot.SendMessageDraftParams{ChatID: key.chat, DraftID: key.id, CanStop: true}
	if _, err := bot.SendMessageDraft(ctx, draft); err != nil {
		return err
	}
	for _, chunk := range chunks {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
		draft.Text += chunk
		if _, err := bot.SendMessageDraft(ctx, draft); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := bot.SendMessage(ctx, &tgbot.SendMessageParams{ChatID: key.chat, Text: draft.Text})
	return err
}
