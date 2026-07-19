package tgbot

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// MessageOrBool represents Telegram method results that return a Message for
// chat messages and a Boolean for inline messages.
type MessageOrBool struct {
	Message *Message
	Bool    bool
	IsBool  bool
}

// UnmarshalJSON decodes either a Telegram Message object or a Boolean result.
func (result *MessageOrBool) UnmarshalJSON(data []byte) error {
	if result == nil {
		return fmt.Errorf("telegram message-or-bool result is nil")
	}

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return fmt.Errorf("telegram message-or-bool result is empty")
	}
	*result = MessageOrBool{}

	switch trimmed[0] {
	case '{':
		var message Message
		if err := json.Unmarshal(trimmed, &message); err != nil {
			return fmt.Errorf("decode telegram message result: %w", err)
		}
		result.Message = &message
		return nil
	case 't', 'f':
		if err := json.Unmarshal(trimmed, &result.Bool); err != nil {
			return fmt.Errorf("decode telegram boolean result: %w", err)
		}
		result.IsBool = true
		return nil
	default:
		return fmt.Errorf("telegram result must be a message object or boolean")
	}
}

// MarshalJSON encodes the active Message or Boolean result value.
func (result MessageOrBool) MarshalJSON() ([]byte, error) {
	if result.Message != nil {
		return json.Marshal(result.Message)
	}
	if result.IsBool {
		return json.Marshal(result.Bool)
	}
	return nil, fmt.Errorf("telegram message-or-bool result is unset")
}

// AsMessage returns the message variant when present.
func (result MessageOrBool) AsMessage() (*Message, bool) {
	return result.Message, result.Message != nil
}

// AsBool returns the boolean variant when present.
func (result MessageOrBool) AsBool() (bool, bool) {
	return result.Bool, result.IsBool
}
