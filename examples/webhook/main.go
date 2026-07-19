package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/cloudapp3/tgbot"
	"github.com/cloudapp3/tgbot/ext"
)

func main() {
	token := os.Getenv("BOT_TOKEN")
	secret := os.Getenv("WEBHOOK_SECRET")
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	if token == "" {
		log.Fatal("BOT_TOKEN is required")
	}
	if secret == "" {
		log.Fatal("WEBHOOK_SECRET is required")
	}

	bot, err := tgbot.NewBot(token)
	if err != nil {
		log.Fatal(err)
	}

	app, err := ext.NewApplication(bot)
	if err != nil {
		log.Fatal(err)
	}

	app.AddHandler(ext.NewCommandHandler("start", func(ctx context.Context, c *ext.Context) error {
		msg := c.EffectiveMessage()
		if msg == nil || msg.Chat == nil {
			return nil
		}
		_, err := c.Bot.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID: msg.Chat.ID,
			Text:   "welcome",
		})
		return err
	}))

	mux := http.NewServeMux()
	mux.Handle("/telegram/webhook", app.WebhookHandler(secret))

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      45 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}
