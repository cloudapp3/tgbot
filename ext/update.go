package ext

import (
	"encoding/json"
	"fmt"
	"io"

	tg "github.com/cloudapp3/tgbot"
)

// UpdateType is Telegram's update discriminator used by the application dispatcher.
type UpdateType = tg.UpdateType

const (
	UpdateTypeUnknown                  = tg.UpdateTypeUnknown
	UpdateTypeMessage                  = tg.UpdateTypeMessage
	UpdateTypeEditedMessage            = tg.UpdateTypeEditedMessage
	UpdateTypeChannelPost              = tg.UpdateTypeChannelPost
	UpdateTypeEditedChannelPost        = tg.UpdateTypeEditedChannelPost
	UpdateTypeBusinessConnection       = tg.UpdateTypeBusinessConnection
	UpdateTypeBusinessMessage          = tg.UpdateTypeBusinessMessage
	UpdateTypeEditedBusinessMessage    = tg.UpdateTypeEditedBusinessMessage
	UpdateTypeDeletedBusinessMessages  = tg.UpdateTypeDeletedBusinessMessages
	UpdateTypeGuestMessage             = tg.UpdateTypeGuestMessage
	UpdateTypeMessageReaction          = tg.UpdateTypeMessageReaction
	UpdateTypeMessageReactionCount     = tg.UpdateTypeMessageReactionCount
	UpdateTypeInlineQuery              = tg.UpdateTypeInlineQuery
	UpdateTypeChosenInlineResult       = tg.UpdateTypeChosenInlineResult
	UpdateTypeCallbackQuery            = tg.UpdateTypeCallbackQuery
	UpdateTypeShippingQuery            = tg.UpdateTypeShippingQuery
	UpdateTypePreCheckoutQuery         = tg.UpdateTypePreCheckoutQuery
	UpdateTypePurchasedPaidMedia       = tg.UpdateTypePurchasedPaidMedia
	UpdateTypePoll                     = tg.UpdateTypePoll
	UpdateTypePollAnswer               = tg.UpdateTypePollAnswer
	UpdateTypeMyChatMember             = tg.UpdateTypeMyChatMember
	UpdateTypeChatMember               = tg.UpdateTypeChatMember
	UpdateTypeChatJoinRequest          = tg.UpdateTypeChatJoinRequest
	UpdateTypeChatBoost                = tg.UpdateTypeChatBoost
	UpdateTypeRemovedChatBoost         = tg.UpdateTypeRemovedChatBoost
	UpdateTypeManagedBot               = tg.UpdateTypeManagedBot
	UpdateTypeSubscription             = tg.UpdateTypeSubscription
	UpdateTypeStoppedMessageGeneration = tg.UpdateTypeStoppedMessageGeneration
)

// AllUpdateTypes lists every update type supported by the root SDK.
var AllUpdateTypes = append([]UpdateType(nil), tg.AllUpdateTypes...)

// Update aliases the root SDK envelope so ext cannot drift from generated fields.
type Update = tg.Update

// WrapUpdate preserves the compatibility entry point for callers using ext.
func WrapUpdate(update tg.Update) *Update {
	return &update
}

// DecodeUpdate parses a Telegram update payload.
func DecodeUpdate(data []byte) (*Update, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("telegram update payload is empty")
	}

	var update Update
	if err := json.Unmarshal(data, &update); err != nil {
		return nil, fmt.Errorf("decode telegram update: %w", err)
	}
	return &update, nil
}

// DecodeUpdateFromReader parses a Telegram update payload from a reader.
func DecodeUpdateFromReader(reader io.Reader) (*Update, error) {
	if reader == nil {
		return nil, fmt.Errorf("telegram update reader is nil")
	}

	var update Update
	if err := json.NewDecoder(reader).Decode(&update); err != nil {
		return nil, fmt.Errorf("decode telegram update: %w", err)
	}
	return &update, nil
}
