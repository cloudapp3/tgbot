package tgbot

// UpdateType is a discriminator for Telegram update payloads.
type UpdateType string

const (
	UpdateTypeUnknown                  UpdateType = ""
	UpdateTypeMessage                  UpdateType = "message"
	UpdateTypeEditedMessage            UpdateType = "edited_message"
	UpdateTypeChannelPost              UpdateType = "channel_post"
	UpdateTypeEditedChannelPost        UpdateType = "edited_channel_post"
	UpdateTypeBusinessConnection       UpdateType = "business_connection"
	UpdateTypeBusinessMessage          UpdateType = "business_message"
	UpdateTypeEditedBusinessMessage    UpdateType = "edited_business_message"
	UpdateTypeDeletedBusinessMessages  UpdateType = "deleted_business_messages"
	UpdateTypeGuestMessage             UpdateType = "guest_message"
	UpdateTypeMessageReaction          UpdateType = "message_reaction"
	UpdateTypeMessageReactionCount     UpdateType = "message_reaction_count"
	UpdateTypeInlineQuery              UpdateType = "inline_query"
	UpdateTypeChosenInlineResult       UpdateType = "chosen_inline_result"
	UpdateTypeCallbackQuery            UpdateType = "callback_query"
	UpdateTypeShippingQuery            UpdateType = "shipping_query"
	UpdateTypePreCheckoutQuery         UpdateType = "pre_checkout_query"
	UpdateTypePurchasedPaidMedia       UpdateType = "purchased_paid_media"
	UpdateTypePoll                     UpdateType = "poll"
	UpdateTypePollAnswer               UpdateType = "poll_answer"
	UpdateTypeMyChatMember             UpdateType = "my_chat_member"
	UpdateTypeChatMember               UpdateType = "chat_member"
	UpdateTypeChatJoinRequest          UpdateType = "chat_join_request"
	UpdateTypeChatBoost                UpdateType = "chat_boost"
	UpdateTypeRemovedChatBoost         UpdateType = "removed_chat_boost"
	UpdateTypeManagedBot               UpdateType = "managed_bot"
	UpdateTypeSubscription             UpdateType = "subscription"
	UpdateTypeStoppedMessageGeneration UpdateType = "stopped_message_generation"
)

// AllUpdateTypes lists every currently supported Telegram update type.
var AllUpdateTypes = []UpdateType{
	UpdateTypeMessage,
	UpdateTypeEditedMessage,
	UpdateTypeChannelPost,
	UpdateTypeEditedChannelPost,
	UpdateTypeBusinessConnection,
	UpdateTypeBusinessMessage,
	UpdateTypeEditedBusinessMessage,
	UpdateTypeDeletedBusinessMessages,
	UpdateTypeGuestMessage,
	UpdateTypeMessageReaction,
	UpdateTypeMessageReactionCount,
	UpdateTypeInlineQuery,
	UpdateTypeChosenInlineResult,
	UpdateTypeCallbackQuery,
	UpdateTypeShippingQuery,
	UpdateTypePreCheckoutQuery,
	UpdateTypePurchasedPaidMedia,
	UpdateTypePoll,
	UpdateTypePollAnswer,
	UpdateTypeMyChatMember,
	UpdateTypeChatMember,
	UpdateTypeChatJoinRequest,
	UpdateTypeChatBoost,
	UpdateTypeRemovedChatBoost,
	UpdateTypeManagedBot,
	UpdateTypeSubscription,
	UpdateTypeStoppedMessageGeneration,
}

// Type returns the concrete update type.
func (update *Update) Type() UpdateType {
	if update == nil {
		return UpdateTypeUnknown
	}
	switch {
	case update.Message != nil:
		return UpdateTypeMessage
	case update.EditedMessage != nil:
		return UpdateTypeEditedMessage
	case update.ChannelPost != nil:
		return UpdateTypeChannelPost
	case update.EditedChannelPost != nil:
		return UpdateTypeEditedChannelPost
	case update.BusinessConnection != nil:
		return UpdateTypeBusinessConnection
	case update.BusinessMessage != nil:
		return UpdateTypeBusinessMessage
	case update.EditedBusinessMessage != nil:
		return UpdateTypeEditedBusinessMessage
	case update.DeletedBusinessMessages != nil:
		return UpdateTypeDeletedBusinessMessages
	case update.GuestMessage != nil:
		return UpdateTypeGuestMessage
	case update.MessageReaction != nil:
		return UpdateTypeMessageReaction
	case update.MessageReactionCount != nil:
		return UpdateTypeMessageReactionCount
	case update.InlineQuery != nil:
		return UpdateTypeInlineQuery
	case update.ChosenInlineResult != nil:
		return UpdateTypeChosenInlineResult
	case update.CallbackQuery != nil:
		return UpdateTypeCallbackQuery
	case update.ShippingQuery != nil:
		return UpdateTypeShippingQuery
	case update.PreCheckoutQuery != nil:
		return UpdateTypePreCheckoutQuery
	case update.PurchasedPaidMedia != nil:
		return UpdateTypePurchasedPaidMedia
	case update.Poll != nil:
		return UpdateTypePoll
	case update.PollAnswer != nil:
		return UpdateTypePollAnswer
	case update.MyChatMember != nil:
		return UpdateTypeMyChatMember
	case update.ChatMember != nil:
		return UpdateTypeChatMember
	case update.ChatJoinRequest != nil:
		return UpdateTypeChatJoinRequest
	case update.ChatBoost != nil:
		return UpdateTypeChatBoost
	case update.RemovedChatBoost != nil:
		return UpdateTypeRemovedChatBoost
	case update.ManagedBot != nil:
		return UpdateTypeManagedBot
	case update.Subscription != nil:
		return UpdateTypeSubscription
	case update.StoppedMessageGeneration != nil:
		return UpdateTypeStoppedMessageGeneration
	default:
		return UpdateTypeUnknown
	}
}

// Payload returns the typed payload matching the update type.
func (update *Update) Payload() any {
	if update == nil {
		return nil
	}
	switch update.Type() {
	case UpdateTypeMessage:
		return update.Message
	case UpdateTypeEditedMessage:
		return update.EditedMessage
	case UpdateTypeChannelPost:
		return update.ChannelPost
	case UpdateTypeEditedChannelPost:
		return update.EditedChannelPost
	case UpdateTypeBusinessConnection:
		return update.BusinessConnection
	case UpdateTypeBusinessMessage:
		return update.BusinessMessage
	case UpdateTypeEditedBusinessMessage:
		return update.EditedBusinessMessage
	case UpdateTypeDeletedBusinessMessages:
		return update.DeletedBusinessMessages
	case UpdateTypeGuestMessage:
		return update.GuestMessage
	case UpdateTypeMessageReaction:
		return update.MessageReaction
	case UpdateTypeMessageReactionCount:
		return update.MessageReactionCount
	case UpdateTypeInlineQuery:
		return update.InlineQuery
	case UpdateTypeChosenInlineResult:
		return update.ChosenInlineResult
	case UpdateTypeCallbackQuery:
		return update.CallbackQuery
	case UpdateTypeShippingQuery:
		return update.ShippingQuery
	case UpdateTypePreCheckoutQuery:
		return update.PreCheckoutQuery
	case UpdateTypePurchasedPaidMedia:
		return update.PurchasedPaidMedia
	case UpdateTypePoll:
		return update.Poll
	case UpdateTypePollAnswer:
		return update.PollAnswer
	case UpdateTypeMyChatMember:
		return update.MyChatMember
	case UpdateTypeChatMember:
		return update.ChatMember
	case UpdateTypeChatJoinRequest:
		return update.ChatJoinRequest
	case UpdateTypeChatBoost:
		return update.ChatBoost
	case UpdateTypeRemovedChatBoost:
		return update.RemovedChatBoost
	case UpdateTypeManagedBot:
		return update.ManagedBot
	case UpdateTypeSubscription:
		return update.Subscription
	case UpdateTypeStoppedMessageGeneration:
		return update.StoppedMessageGeneration
	default:
		return nil
	}
}

// EffectiveMessage returns the first message-like payload for convenience
// helpers. Callback query updates resolve to the message that carried the
// inline keyboard when Telegram still exposes it; inaccessible messages yield
// no effective message.
func (update *Update) EffectiveMessage() *Message {
	if update == nil {
		return nil
	}
	switch {
	case update.Message != nil:
		return update.Message
	case update.EditedMessage != nil:
		return update.EditedMessage
	case update.ChannelPost != nil:
		return update.ChannelPost
	case update.EditedChannelPost != nil:
		return update.EditedChannelPost
	case update.BusinessMessage != nil:
		return update.BusinessMessage
	case update.EditedBusinessMessage != nil:
		return update.EditedBusinessMessage
	case update.GuestMessage != nil:
		return update.GuestMessage
	case update.CallbackQuery != nil && update.CallbackQuery.Message != nil:
		if message, ok := update.CallbackQuery.Message.(*Message); ok {
			return message
		}
		return nil
	default:
		return nil
	}
}

// Command extracts command and args from the effective message text.
func (update *Update) Command() (string, string, bool) {
	message := update.EffectiveMessage()
	if message == nil {
		return "", "", false
	}
	return ParseCommand(message.Text)
}
