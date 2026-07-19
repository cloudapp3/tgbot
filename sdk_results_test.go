package tgbot

import (
	"encoding/json"
	"testing"
)

func TestMessageOrBoolUnmarshalMessage(t *testing.T) {
	var result MessageOrBool
	if err := json.Unmarshal([]byte(`{"message_id":42,"date":1,"chat":{"id":7,"type":"private"}}`), &result); err != nil {
		t.Fatal(err)
	}
	message, ok := result.AsMessage()
	if !ok || message.MessageID != 42 || result.IsBool {
		t.Fatalf("unexpected message result: %#v", result)
	}
}

func TestMessageOrBoolUnmarshalBool(t *testing.T) {
	var result MessageOrBool
	if err := json.Unmarshal([]byte(`true`), &result); err != nil {
		t.Fatal(err)
	}
	value, ok := result.AsBool()
	if !ok || !value || result.Message != nil {
		t.Fatalf("unexpected boolean result: %#v", result)
	}
}

func TestMessageOrBoolRejectsOtherJSON(t *testing.T) {
	var result MessageOrBool
	if err := json.Unmarshal([]byte(`[]`), &result); err == nil {
		t.Fatal("expected unsupported result shape to fail")
	}
}
