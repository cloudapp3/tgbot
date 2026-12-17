package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cloudapp3/tgbot"
	"github.com/cloudapp3/tgbot/tgbottest"
)

func TestStopOnlyMatchingDraft(t *testing.T) {
	d := drafts{active: make(map[draftKey]context.CancelFunc)}
	key := draftKey{1, 2}
	job, _ := d.start(context.Background(), key)
	defer d.finish(key)
	d.stop(draftKey{1, 3})
	d.stop(draftKey{2, 2})
	if job.Err() != nil {
		t.Fatal("unrelated stop cancelled draft")
	}
	d.stop(key)
	if !errors.Is(job.Err(), context.Canceled) {
		t.Fatal("matching stop ignored")
	}
}

func TestStream(t *testing.T) {
	for _, stop := range []bool{false, true} {
		name := "complete"
		if stop {
			name = "cancel"
		}
		t.Run(name, func(t *testing.T) {
			server := tgbottest.NewServer()
			defer server.Close()
			bot, err := tgbot.NewBot("test-token", tgbot.WithAPIURL(server.URL()), tgbot.WithHTTPClient(server.Client()))
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i <= len(chunks); i++ {
				if err := server.Enqueue(200, tgbottest.Envelope{OK: true, Result: true}); err != nil {
					t.Fatal(err)
				}
			}
			if err := server.Enqueue(200, tgbottest.Envelope{OK: true, Result: map[string]int{"message_id": 9}}); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			interval := time.Millisecond
			if stop {
				interval = time.Minute
			}
			done := make(chan error, 1)
			go func() { done <- stream(ctx, bot, draftKey{42, 7}, interval) }()
			if stop {
				for len(server.Requests()) == 0 && ctx.Err() == nil {
					time.Sleep(time.Millisecond)
				}
				cancel()
			}
			err = <-done
			requests := server.Requests()
			if len(requests) == 0 || requests[0].Method != "sendMessageDraft" || requests[0].JSON["can_stop"] != true {
				t.Fatalf("expected stoppable placeholder, got %v", requests)
			}
			if stop {
				if !errors.Is(err, context.Canceled) || len(requests) != 1 {
					t.Fatalf("after stop: %v, requests %d", err, len(requests))
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			last := requests[len(requests)-1]
			if len(requests) != len(chunks)+2 || last.Method != "sendMessage" || last.JSON["text"] != requests[len(requests)-2].JSON["text"] {
				t.Fatalf("final reply did not match the draft: %v", requests)
			}
		})
	}
}
