package ext

import (
	"strings"
	"testing"

	tg "github.com/cloudapp3/tgbot"
)

func TestUpdateAliasesRootSDK(t *testing.T) {
	root := tg.Update{
		UpdateID:     42,
		GuestMessage: &tg.Message{MessageID: 7},
	}
	wrapped := WrapUpdate(root)
	if wrapped.UpdateID != root.UpdateID {
		t.Fatalf("WrapUpdate().UpdateID = %d, want %d", wrapped.UpdateID, root.UpdateID)
	}
	if got := wrapped.Type(); got != UpdateTypeGuestMessage {
		t.Fatalf("WrapUpdate().Type() = %q, want %q", got, UpdateTypeGuestMessage)
	}
	if wrapped.EffectiveMessage() != wrapped.GuestMessage {
		t.Fatal("guest_message is not exposed as the effective message")
	}
}

func TestDecodeUpdateSupportsBotAPI102Fields(t *testing.T) {
	update, err := DecodeUpdateFromReader(strings.NewReader(`{
		"update_id": 99,
		"subscription": {
			"bot": {"id": 1, "is_bot": true, "first_name": "bot"},
			"user": {"id": 2, "is_bot": false, "first_name": "user"},
			"date": 123,
			"is_paid": true
		}
	}`))
	if err != nil {
		t.Fatalf("DecodeUpdateFromReader() error = %v", err)
	}
	if got := update.Type(); got != UpdateTypeSubscription {
		t.Fatalf("Type() = %q, want %q", got, UpdateTypeSubscription)
	}
	if update.Subscription == nil {
		t.Fatal("subscription payload is nil")
	}
}

func TestAllUpdateTypesDoesNotShareRootStorage(t *testing.T) {
	if len(AllUpdateTypes) == 0 || len(tg.AllUpdateTypes) == 0 {
		t.Fatal("update type lists are empty")
	}
	originalRoot := tg.AllUpdateTypes[0]
	originalExt := AllUpdateTypes[0]
	AllUpdateTypes[0] = UpdateTypeUnknown
	t.Cleanup(func() { AllUpdateTypes[0] = originalExt })
	if tg.AllUpdateTypes[0] != originalRoot {
		t.Fatal("mutating ext.AllUpdateTypes changed tgbot.AllUpdateTypes")
	}
}
