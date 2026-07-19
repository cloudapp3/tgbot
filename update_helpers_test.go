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
	} {
		if !types[updateType] {
			t.Errorf("AllUpdateTypes does not include %q", updateType)
		}
	}
}
