package tgbot

import "testing"

func TestUpdateHelpersBotAPI102Types(t *testing.T) {
	guestMessage := &Message{MessageID: 11, Text: "/start hello"}
	managedBot := &ManagedBotUpdated{}
	subscription := &BotSubscriptionUpdated{}

	tests := []struct {
		name    string
		update  Update
		want    UpdateType
		payload any
	}{
		{name: "guest message", update: Update{GuestMessage: guestMessage}, want: UpdateTypeGuestMessage, payload: guestMessage},
		{name: "managed bot", update: Update{ManagedBot: managedBot}, want: UpdateTypeManagedBot, payload: managedBot},
		{name: "subscription", update: Update{Subscription: subscription}, want: UpdateTypeSubscription, payload: subscription},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.update.Type(); got != test.want {
				t.Fatalf("Type() = %q, want %q", got, test.want)
			}
			if got := test.update.Payload(); got != test.payload {
				t.Fatalf("Payload() = %#v, want %#v", got, test.payload)
			}
		})
	}

	guestUpdate := Update{GuestMessage: guestMessage}
	if got := guestUpdate.EffectiveMessage(); got != guestMessage {
		t.Fatalf("EffectiveMessage() = %#v, want guest message", got)
	}
	command, args, ok := guestUpdate.Command()
	if !ok || command != "start" || args != "hello" {
		t.Fatalf("Command() = %q, %q, %t; want start, hello, true", command, args, ok)
	}
}

func TestAllUpdateTypesIncludesBotAPI102Types(t *testing.T) {
	types := make(map[UpdateType]bool, len(AllUpdateTypes))
	for _, updateType := range AllUpdateTypes {
		types[updateType] = true
	}
	for _, updateType := range []UpdateType{
		UpdateTypeGuestMessage,
		UpdateTypeManagedBot,
		UpdateTypeSubscription,
		UpdateTypeStoppedMessageGeneration,
	} {
		if !types[updateType] {
			t.Errorf("AllUpdateTypes does not include %q", updateType)
		}
	}
}

func TestStoppedMessageGenerationUpdateHelpers(t *testing.T) {
	stopped := &MessageGenerationStopped{Chat: &Chat{ID: 3, Type: "private"}, DraftID: 9}
	update := Update{StoppedMessageGeneration: stopped}

	if got := update.Type(); got != UpdateTypeStoppedMessageGeneration {
		t.Fatalf("Type() = %q, want %q", got, UpdateTypeStoppedMessageGeneration)
	}
	if got := update.Payload(); got != any(stopped) {
		t.Fatalf("Payload() = %#v, want %#v", got, stopped)
	}
	if got := update.EffectiveMessage(); got != nil {
		t.Fatalf("EffectiveMessage() = %#v, want nil for non-message payload", got)
	}
}

func TestEffectiveMessageResolvesCallbackQueryMessage(t *testing.T) {
	message := &Message{MessageID: 7, Text: "hello"}
	callback := &CallbackQuery{ID: "cb", Message: message}

	if got := (&Update{CallbackQuery: callback}).EffectiveMessage(); got != message {
		t.Fatalf("EffectiveMessage() = %#v, want the callback message", got)
	}
	if _, _, ok := (&Update{CallbackQuery: callback}).Command(); ok {
		t.Fatalf("Command() ok for non-command message, want false")
	}

	inaccessible := &InaccessibleMessage{MessageID: 8, Chat: &Chat{ID: 1, Type: "private"}}
	callback.Message = inaccessible
	if got := (&Update{CallbackQuery: callback}).EffectiveMessage(); got != nil {
		t.Fatalf("EffectiveMessage() = %#v, want nil for inaccessible message", got)
	}

	inline := &Update{CallbackQuery: &CallbackQuery{ID: "cb2"}}
	if got := inline.EffectiveMessage(); got != nil {
		t.Fatalf("EffectiveMessage() = %#v, want nil for inline callback", got)
	}
}
