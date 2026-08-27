// Telegram Bot API union decoding helpers aligned with the official docs.
// Source: https://core.telegram.org/bots/api (Bot API 10.3, August 24, 2026)

package tgbot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

func decodeIntoKnownUnionResult(target any, raw json.RawMessage) (bool, error) {
	switch result := target.(type) {
	case *BackgroundFill:
		value, err := decodeBackgroundFill(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]BackgroundFill:
		value, err := decodeBackgroundFillSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *BackgroundType:
		value, err := decodeBackgroundType(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]BackgroundType:
		value, err := decodeBackgroundTypeSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *ChatBoostSource:
		value, err := decodeChatBoostSource(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]ChatBoostSource:
		value, err := decodeChatBoostSourceSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *ChatMember:
		value, err := decodeChatMember(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]ChatMember:
		value, err := decodeChatMemberSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *InputMessageContent:
		value, err := decodeInputMessageContent(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]InputMessageContent:
		value, err := decodeInputMessageContentSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *InputPollOptionMedia:
		value, err := decodeInputPollOptionMedia(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]InputPollOptionMedia:
		value, err := decodeInputPollOptionMediaSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *InputRichBlock:
		value, err := decodeInputRichBlock(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]InputRichBlock:
		value, err := decodeInputRichBlockSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *MaybeInaccessibleMessage:
		value, err := decodeMaybeInaccessibleMessage(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]MaybeInaccessibleMessage:
		value, err := decodeMaybeInaccessibleMessageSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *MenuButton:
		value, err := decodeMenuButton(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]MenuButton:
		value, err := decodeMenuButtonSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *MessageOrigin:
		value, err := decodeMessageOrigin(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]MessageOrigin:
		value, err := decodeMessageOriginSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *OwnedGift:
		value, err := decodeOwnedGift(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]OwnedGift:
		value, err := decodeOwnedGiftSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *PaidMedia:
		value, err := decodePaidMedia(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]PaidMedia:
		value, err := decodePaidMediaSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *ReactionType:
		value, err := decodeReactionType(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]ReactionType:
		value, err := decodeReactionTypeSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *RevenueWithdrawalState:
		value, err := decodeRevenueWithdrawalState(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]RevenueWithdrawalState:
		value, err := decodeRevenueWithdrawalStateSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *RichBlock:
		value, err := decodeRichBlock(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]RichBlock:
		value, err := decodeRichBlockSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *RichText:
		value, err := decodeRichText(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]RichText:
		value, err := decodeRichTextSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *StoryAreaType:
		value, err := decodeStoryAreaType(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]StoryAreaType:
		value, err := decodeStoryAreaTypeSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *TransactionPartner:
		value, err := decodeTransactionPartner(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	case *[]TransactionPartner:
		value, err := decodeTransactionPartnerSlice(raw)
		if err != nil {
			return true, err
		}
		*result = value
		return true, nil
	default:
		return false, nil
	}
}

func splitUnionFields(data []byte, fields ...string) (map[string]json.RawMessage, []byte, error) {
	if len(data) == 0 {
		return nil, []byte("{}"), nil
	}

	allFields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &allFields); err != nil {
		return nil, nil, err
	}

	union := make(map[string]json.RawMessage, len(fields))
	for _, field := range fields {
		if raw, ok := allFields[field]; ok {
			union[field] = raw
			delete(allFields, field)
		}
	}

	base, err := json.Marshal(allFields)
	if err != nil {
		return nil, nil, err
	}
	if len(base) == 0 {
		base = []byte("{}")
	}
	return union, base, nil
}

func decodeStringTag(raw json.RawMessage, field string) (string, error) {
	probe := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return "", err
	}

	value, ok := probe[field]
	if !ok {
		return "", fmt.Errorf("missing discriminator %q", field)
	}

	var result string
	if err := json.Unmarshal(value, &result); err != nil {
		return "", err
	}
	return strings.TrimSpace(result), nil
}

func isJSONNull(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

func decodeRawSlice(raw json.RawMessage) ([]json.RawMessage, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	var values []json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	return values, nil
}

func decodeBackgroundFill(raw json.RawMessage) (BackgroundFill, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "solid":
		var value BackgroundFillSolid
		return &value, json.Unmarshal(raw, &value)
	case "gradient":
		var value BackgroundFillGradient
		return &value, json.Unmarshal(raw, &value)
	case "freeform_gradient":
		var value BackgroundFillFreeformGradient
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown BackgroundFill discriminator %q", typeTag)
	}
}

func decodeBackgroundFillSlice(raw json.RawMessage) ([]BackgroundFill, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]BackgroundFill, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeBackgroundFill(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeBackgroundType(raw json.RawMessage) (BackgroundType, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "fill":
		var value BackgroundTypeFill
		return &value, json.Unmarshal(raw, &value)
	case "wallpaper":
		var value BackgroundTypeWallpaper
		return &value, json.Unmarshal(raw, &value)
	case "pattern":
		var value BackgroundTypePattern
		return &value, json.Unmarshal(raw, &value)
	case "chat_theme":
		var value BackgroundTypeChatTheme
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown BackgroundType discriminator %q", typeTag)
	}
}

func decodeBackgroundTypeSlice(raw json.RawMessage) ([]BackgroundType, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]BackgroundType, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeBackgroundType(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeChatBoostSource(raw json.RawMessage) (ChatBoostSource, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "source")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "premium":
		var value ChatBoostSourcePremium
		return &value, json.Unmarshal(raw, &value)
	case "gift_code":
		var value ChatBoostSourceGiftCode
		return &value, json.Unmarshal(raw, &value)
	case "giveaway":
		var value ChatBoostSourceGiveaway
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown ChatBoostSource discriminator %q", typeTag)
	}
}

func decodeChatBoostSourceSlice(raw json.RawMessage) ([]ChatBoostSource, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]ChatBoostSource, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeChatBoostSource(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeChatMember(raw json.RawMessage) (ChatMember, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "status")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "creator":
		var value ChatMemberOwner
		return &value, json.Unmarshal(raw, &value)
	case "administrator":
		var value ChatMemberAdministrator
		return &value, json.Unmarshal(raw, &value)
	case "member":
		var value ChatMemberMember
		return &value, json.Unmarshal(raw, &value)
	case "restricted":
		var value ChatMemberRestricted
		return &value, json.Unmarshal(raw, &value)
	case "left":
		var value ChatMemberLeft
		return &value, json.Unmarshal(raw, &value)
	case "kicked":
		var value ChatMemberBanned
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown ChatMember discriminator %q", typeTag)
	}
}

func decodeChatMemberSlice(raw json.RawMessage) ([]ChatMember, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]ChatMember, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeChatMember(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeInputMessageContent(raw json.RawMessage) (InputMessageContent, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	probe := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, err
	}
	if _, ok := probe["message_text"]; ok {
		var value InputTextMessageContent
		return &value, json.Unmarshal(raw, &value)
	}
	if _, ok := probe["phone_number"]; ok {
		var value InputContactMessageContent
		return &value, json.Unmarshal(raw, &value)
	}
	if _, ok := probe["payload"]; ok {
		var value InputInvoiceMessageContent
		return &value, json.Unmarshal(raw, &value)
	}
	if _, ok := probe["prices"]; ok {
		var value InputInvoiceMessageContent
		return &value, json.Unmarshal(raw, &value)
	}
	if _, hasLatitude := probe["latitude"]; hasLatitude {
		if _, hasLongitude := probe["longitude"]; hasLongitude {
			if _, hasAddress := probe["address"]; hasAddress {
				var value InputVenueMessageContent
				return &value, json.Unmarshal(raw, &value)
			}
			var value InputLocationMessageContent
			return &value, json.Unmarshal(raw, &value)
		}
	}
	return nil, fmt.Errorf("unknown input message content shape")
}

func decodeInputMessageContentSlice(raw json.RawMessage) ([]InputMessageContent, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]InputMessageContent, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeInputMessageContent(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeInputPollOptionMedia(raw json.RawMessage) (InputPollOptionMedia, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "animation":
		var value InputMediaAnimation
		return &value, json.Unmarshal(raw, &value)
	case "link":
		var value InputMediaLink
		return &value, json.Unmarshal(raw, &value)
	case "live_photo":
		var value InputMediaLivePhoto
		return &value, json.Unmarshal(raw, &value)
	case "location":
		var value InputMediaLocation
		return &value, json.Unmarshal(raw, &value)
	case "photo":
		var value InputMediaPhoto
		return &value, json.Unmarshal(raw, &value)
	case "sticker":
		var value InputMediaSticker
		return &value, json.Unmarshal(raw, &value)
	case "venue":
		var value InputMediaVenue
		return &value, json.Unmarshal(raw, &value)
	case "video":
		var value InputMediaVideo
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown InputPollOptionMedia discriminator %q", typeTag)
	}
}

func decodeInputPollOptionMediaSlice(raw json.RawMessage) ([]InputPollOptionMedia, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]InputPollOptionMedia, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeInputPollOptionMedia(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeInputRichBlock(raw json.RawMessage) (InputRichBlock, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "paragraph":
		var value InputRichBlockParagraph
		return &value, json.Unmarshal(raw, &value)
	case "heading":
		var value InputRichBlockSectionHeading
		return &value, json.Unmarshal(raw, &value)
	case "pre":
		var value InputRichBlockPreformatted
		return &value, json.Unmarshal(raw, &value)
	case "footer":
		var value InputRichBlockFooter
		return &value, json.Unmarshal(raw, &value)
	case "divider":
		var value InputRichBlockDivider
		return &value, json.Unmarshal(raw, &value)
	case "mathematical_expression":
		var value InputRichBlockMathematicalExpression
		return &value, json.Unmarshal(raw, &value)
	case "anchor":
		var value InputRichBlockAnchor
		return &value, json.Unmarshal(raw, &value)
	case "list":
		var value InputRichBlockList
		return &value, json.Unmarshal(raw, &value)
	case "blockquote":
		var value InputRichBlockBlockQuotation
		return &value, json.Unmarshal(raw, &value)
	case "expandable_blockquote":
		var value InputRichBlockExpandableBlockQuotation
		return &value, json.Unmarshal(raw, &value)
	case "pullquote":
		var value InputRichBlockPullQuotation
		return &value, json.Unmarshal(raw, &value)
	case "collage":
		var value InputRichBlockCollage
		return &value, json.Unmarshal(raw, &value)
	case "slideshow":
		var value InputRichBlockSlideshow
		return &value, json.Unmarshal(raw, &value)
	case "table":
		var value InputRichBlockTable
		return &value, json.Unmarshal(raw, &value)
	case "details":
		var value InputRichBlockDetails
		return &value, json.Unmarshal(raw, &value)
	case "map":
		var value InputRichBlockMap
		return &value, json.Unmarshal(raw, &value)
	case "buttons":
		var value InputRichBlockButtons
		return &value, json.Unmarshal(raw, &value)
	case "animation":
		var value InputRichBlockAnimation
		return &value, json.Unmarshal(raw, &value)
	case "audio":
		var value InputRichBlockAudio
		return &value, json.Unmarshal(raw, &value)
	case "document":
		var value InputRichBlockDocument
		return &value, json.Unmarshal(raw, &value)
	case "photo":
		var value InputRichBlockPhoto
		return &value, json.Unmarshal(raw, &value)
	case "video":
		var value InputRichBlockVideo
		return &value, json.Unmarshal(raw, &value)
	case "voice_note":
		var value InputRichBlockVoiceNote
		return &value, json.Unmarshal(raw, &value)
	case "thinking":
		var value InputRichBlockThinking
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown InputRichBlock discriminator %q", typeTag)
	}
}

func decodeInputRichBlockSlice(raw json.RawMessage) ([]InputRichBlock, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]InputRichBlock, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeInputRichBlock(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeMaybeInaccessibleMessage(raw json.RawMessage) (MaybeInaccessibleMessage, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	probe := struct {
		Date int64 `json:"date"`
	}{}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, err
	}
	if probe.Date == 0 {
		var value InaccessibleMessage
		return &value, json.Unmarshal(raw, &value)
	}
	var value Message
	return &value, json.Unmarshal(raw, &value)
}

func decodeMaybeInaccessibleMessageSlice(raw json.RawMessage) ([]MaybeInaccessibleMessage, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]MaybeInaccessibleMessage, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeMaybeInaccessibleMessage(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeMenuButton(raw json.RawMessage) (MenuButton, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "commands":
		var value MenuButtonCommands
		return &value, json.Unmarshal(raw, &value)
	case "web_app":
		var value MenuButtonWebApp
		return &value, json.Unmarshal(raw, &value)
	case "default":
		var value MenuButtonDefault
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown MenuButton discriminator %q", typeTag)
	}
}

func decodeMenuButtonSlice(raw json.RawMessage) ([]MenuButton, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]MenuButton, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeMenuButton(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeMessageOrigin(raw json.RawMessage) (MessageOrigin, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "user":
		var value MessageOriginUser
		return &value, json.Unmarshal(raw, &value)
	case "hidden_user":
		var value MessageOriginHiddenUser
		return &value, json.Unmarshal(raw, &value)
	case "chat":
		var value MessageOriginChat
		return &value, json.Unmarshal(raw, &value)
	case "channel":
		var value MessageOriginChannel
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown MessageOrigin discriminator %q", typeTag)
	}
}

func decodeMessageOriginSlice(raw json.RawMessage) ([]MessageOrigin, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]MessageOrigin, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeMessageOrigin(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeOwnedGift(raw json.RawMessage) (OwnedGift, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "regular":
		var value OwnedGiftRegular
		return &value, json.Unmarshal(raw, &value)
	case "unique":
		var value OwnedGiftUnique
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown OwnedGift discriminator %q", typeTag)
	}
}

func decodeOwnedGiftSlice(raw json.RawMessage) ([]OwnedGift, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]OwnedGift, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeOwnedGift(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodePaidMedia(raw json.RawMessage) (PaidMedia, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "live_photo":
		var value PaidMediaLivePhoto
		return &value, json.Unmarshal(raw, &value)
	case "photo":
		var value PaidMediaPhoto
		return &value, json.Unmarshal(raw, &value)
	case "preview":
		var value PaidMediaPreview
		return &value, json.Unmarshal(raw, &value)
	case "video":
		var value PaidMediaVideo
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown PaidMedia discriminator %q", typeTag)
	}
}

func decodePaidMediaSlice(raw json.RawMessage) ([]PaidMedia, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]PaidMedia, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodePaidMedia(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeReactionType(raw json.RawMessage) (ReactionType, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "emoji":
		var value ReactionTypeEmoji
		return &value, json.Unmarshal(raw, &value)
	case "custom_emoji":
		var value ReactionTypeCustomEmoji
		return &value, json.Unmarshal(raw, &value)
	case "paid":
		var value ReactionTypePaid
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown ReactionType discriminator %q", typeTag)
	}
}

func decodeReactionTypeSlice(raw json.RawMessage) ([]ReactionType, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]ReactionType, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeReactionType(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeRevenueWithdrawalState(raw json.RawMessage) (RevenueWithdrawalState, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "pending":
		var value RevenueWithdrawalStatePending
		return &value, json.Unmarshal(raw, &value)
	case "succeeded":
		var value RevenueWithdrawalStateSucceeded
		return &value, json.Unmarshal(raw, &value)
	case "failed":
		var value RevenueWithdrawalStateFailed
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown RevenueWithdrawalState discriminator %q", typeTag)
	}
}

func decodeRevenueWithdrawalStateSlice(raw json.RawMessage) ([]RevenueWithdrawalState, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]RevenueWithdrawalState, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeRevenueWithdrawalState(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeRichBlock(raw json.RawMessage) (RichBlock, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "paragraph":
		var value RichBlockParagraph
		return &value, json.Unmarshal(raw, &value)
	case "heading":
		var value RichBlockSectionHeading
		return &value, json.Unmarshal(raw, &value)
	case "pre":
		var value RichBlockPreformatted
		return &value, json.Unmarshal(raw, &value)
	case "footer":
		var value RichBlockFooter
		return &value, json.Unmarshal(raw, &value)
	case "divider":
		var value RichBlockDivider
		return &value, json.Unmarshal(raw, &value)
	case "mathematical_expression":
		var value RichBlockMathematicalExpression
		return &value, json.Unmarshal(raw, &value)
	case "anchor":
		var value RichBlockAnchor
		return &value, json.Unmarshal(raw, &value)
	case "list":
		var value RichBlockList
		return &value, json.Unmarshal(raw, &value)
	case "blockquote":
		var value RichBlockBlockQuotation
		return &value, json.Unmarshal(raw, &value)
	case "expandable_blockquote":
		var value RichBlockExpandableBlockQuotation
		return &value, json.Unmarshal(raw, &value)
	case "pullquote":
		var value RichBlockPullQuotation
		return &value, json.Unmarshal(raw, &value)
	case "collage":
		var value RichBlockCollage
		return &value, json.Unmarshal(raw, &value)
	case "slideshow":
		var value RichBlockSlideshow
		return &value, json.Unmarshal(raw, &value)
	case "table":
		var value RichBlockTable
		return &value, json.Unmarshal(raw, &value)
	case "details":
		var value RichBlockDetails
		return &value, json.Unmarshal(raw, &value)
	case "map":
		var value RichBlockMap
		return &value, json.Unmarshal(raw, &value)
	case "buttons":
		var value RichBlockButtons
		return &value, json.Unmarshal(raw, &value)
	case "animation":
		var value RichBlockAnimation
		return &value, json.Unmarshal(raw, &value)
	case "audio":
		var value RichBlockAudio
		return &value, json.Unmarshal(raw, &value)
	case "document":
		var value RichBlockDocument
		return &value, json.Unmarshal(raw, &value)
	case "photo":
		var value RichBlockPhoto
		return &value, json.Unmarshal(raw, &value)
	case "video":
		var value RichBlockVideo
		return &value, json.Unmarshal(raw, &value)
	case "voice_note":
		var value RichBlockVoiceNote
		return &value, json.Unmarshal(raw, &value)
	case "thinking":
		var value RichBlockThinking
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown RichBlock discriminator %q", typeTag)
	}
}

func decodeRichBlockSlice(raw json.RawMessage) ([]RichBlock, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]RichBlock, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeRichBlock(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeRichText(raw json.RawMessage) (RichText, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("RichText JSON is empty")
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	switch trimmed[0] {
	case '"':
		var value RichTextString
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, err
		}
		return value, nil
	case '[':
		rawItems, err := decodeRawSlice(raw)
		if err != nil {
			return nil, err
		}
		value := make(RichTextArray, 0, len(rawItems))
		for _, item := range rawItems {
			decoded, err := decodeRichText(item)
			if err != nil {
				return nil, err
			}
			value = append(value, decoded)
		}
		return value, nil
	case '{':
		typeTag, err := decodeStringTag(raw, "type")
		if err != nil {
			return nil, err
		}
		switch typeTag {
		case "bold":
			var value RichTextBold
			return &value, json.Unmarshal(raw, &value)
		case "italic":
			var value RichTextItalic
			return &value, json.Unmarshal(raw, &value)
		case "underline":
			var value RichTextUnderline
			return &value, json.Unmarshal(raw, &value)
		case "strikethrough":
			var value RichTextStrikethrough
			return &value, json.Unmarshal(raw, &value)
		case "spoiler":
			var value RichTextSpoiler
			return &value, json.Unmarshal(raw, &value)
		case "date_time":
			var value RichTextDateTime
			return &value, json.Unmarshal(raw, &value)
		case "text_mention":
			var value RichTextTextMention
			return &value, json.Unmarshal(raw, &value)
		case "subscript":
			var value RichTextSubscript
			return &value, json.Unmarshal(raw, &value)
		case "superscript":
			var value RichTextSuperscript
			return &value, json.Unmarshal(raw, &value)
		case "marked":
			var value RichTextMarked
			return &value, json.Unmarshal(raw, &value)
		case "code":
			var value RichTextCode
			return &value, json.Unmarshal(raw, &value)
		case "custom_emoji":
			var value RichTextCustomEmoji
			return &value, json.Unmarshal(raw, &value)
		case "mathematical_expression":
			var value RichTextMathematicalExpression
			return &value, json.Unmarshal(raw, &value)
		case "url":
			var value RichTextUrl
			return &value, json.Unmarshal(raw, &value)
		case "email_address":
			var value RichTextEmailAddress
			return &value, json.Unmarshal(raw, &value)
		case "phone_number":
			var value RichTextPhoneNumber
			return &value, json.Unmarshal(raw, &value)
		case "bank_card_number":
			var value RichTextBankCardNumber
			return &value, json.Unmarshal(raw, &value)
		case "mention":
			var value RichTextMention
			return &value, json.Unmarshal(raw, &value)
		case "hashtag":
			var value RichTextHashtag
			return &value, json.Unmarshal(raw, &value)
		case "cashtag":
			var value RichTextCashtag
			return &value, json.Unmarshal(raw, &value)
		case "bot_command":
			var value RichTextBotCommand
			return &value, json.Unmarshal(raw, &value)
		case "button":
			var value RichTextButton
			return &value, json.Unmarshal(raw, &value)
		case "anchor":
			var value RichTextAnchor
			return &value, json.Unmarshal(raw, &value)
		case "anchor_link":
			var value RichTextAnchorLink
			return &value, json.Unmarshal(raw, &value)
		case "reference":
			var value RichTextReference
			return &value, json.Unmarshal(raw, &value)
		case "reference_link":
			var value RichTextReferenceLink
			return &value, json.Unmarshal(raw, &value)
		default:
			return nil, fmt.Errorf("unknown RichText discriminator %q", typeTag)
		}
	default:
		return nil, fmt.Errorf("unknown RichText JSON shape")
	}
}

func decodeRichTextSlice(raw json.RawMessage) ([]RichText, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]RichText, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeRichText(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeStoryAreaType(raw json.RawMessage) (StoryAreaType, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "location":
		var value StoryAreaTypeLocation
		return &value, json.Unmarshal(raw, &value)
	case "suggested_reaction":
		var value StoryAreaTypeSuggestedReaction
		return &value, json.Unmarshal(raw, &value)
	case "link":
		var value StoryAreaTypeLink
		return &value, json.Unmarshal(raw, &value)
	case "weather":
		var value StoryAreaTypeWeather
		return &value, json.Unmarshal(raw, &value)
	case "unique_gift":
		var value StoryAreaTypeUniqueGift
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown StoryAreaType discriminator %q", typeTag)
	}
}

func decodeStoryAreaTypeSlice(raw json.RawMessage) ([]StoryAreaType, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]StoryAreaType, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeStoryAreaType(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func decodeTransactionPartner(raw json.RawMessage) (TransactionPartner, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	typeTag, err := decodeStringTag(raw, "type")
	if err != nil {
		return nil, err
	}
	switch typeTag {
	case "user":
		var value TransactionPartnerUser
		return &value, json.Unmarshal(raw, &value)
	case "chat":
		var value TransactionPartnerChat
		return &value, json.Unmarshal(raw, &value)
	case "affiliate_program":
		var value TransactionPartnerAffiliateProgram
		return &value, json.Unmarshal(raw, &value)
	case "fragment":
		var value TransactionPartnerFragment
		return &value, json.Unmarshal(raw, &value)
	case "telegram_ads":
		var value TransactionPartnerTelegramAds
		return &value, json.Unmarshal(raw, &value)
	case "telegram_api":
		var value TransactionPartnerTelegramApi
		return &value, json.Unmarshal(raw, &value)
	case "other":
		var value TransactionPartnerOther
		return &value, json.Unmarshal(raw, &value)
	default:
		return nil, fmt.Errorf("unknown TransactionPartner discriminator %q", typeTag)
	}
}

func decodeTransactionPartnerSlice(raw json.RawMessage) ([]TransactionPartner, error) {
	rawItems, err := decodeRawSlice(raw)
	if err != nil {
		return nil, err
	}
	result := make([]TransactionPartner, 0, len(rawItems))
	for _, item := range rawItems {
		value, err := decodeTransactionPartner(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func (value *BackgroundTypeFill) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "fill")
	if err != nil {
		return err
	}
	type alias BackgroundTypeFill
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = BackgroundTypeFill(temp)
	if raw, ok := union["fill"]; ok {
		decoded, err := decodeBackgroundFill(raw)
		if err != nil {
			return err
		}
		value.Fill = decoded
	}
	return nil
}

func (value *BackgroundTypePattern) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "fill")
	if err != nil {
		return err
	}
	type alias BackgroundTypePattern
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = BackgroundTypePattern(temp)
	if raw, ok := union["fill"]; ok {
		decoded, err := decodeBackgroundFill(raw)
		if err != nil {
			return err
		}
		value.Fill = decoded
	}
	return nil
}

func (value *CallbackQuery) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "message")
	if err != nil {
		return err
	}
	type alias CallbackQuery
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = CallbackQuery(temp)
	if raw, ok := union["message"]; ok {
		decoded, err := decodeMaybeInaccessibleMessage(raw)
		if err != nil {
			return err
		}
		value.Message = decoded
	}
	return nil
}

func (value *ChatBackground) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "type")
	if err != nil {
		return err
	}
	type alias ChatBackground
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = ChatBackground(temp)
	if raw, ok := union["type"]; ok {
		decoded, err := decodeBackgroundType(raw)
		if err != nil {
			return err
		}
		value.Type = decoded
	}
	return nil
}

func (value *ChatBoost) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "source")
	if err != nil {
		return err
	}
	type alias ChatBoost
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = ChatBoost(temp)
	if raw, ok := union["source"]; ok {
		decoded, err := decodeChatBoostSource(raw)
		if err != nil {
			return err
		}
		value.Source = decoded
	}
	return nil
}

func (value *ChatBoostRemoved) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "source")
	if err != nil {
		return err
	}
	type alias ChatBoostRemoved
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = ChatBoostRemoved(temp)
	if raw, ok := union["source"]; ok {
		decoded, err := decodeChatBoostSource(raw)
		if err != nil {
			return err
		}
		value.Source = decoded
	}
	return nil
}

func (value *ChatFullInfo) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "available_reactions")
	if err != nil {
		return err
	}
	type alias ChatFullInfo
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = ChatFullInfo(temp)
	if raw, ok := union["available_reactions"]; ok {
		decoded, err := decodeReactionTypeSlice(raw)
		if err != nil {
			return err
		}
		value.AvailableReactions = decoded
	}
	return nil
}

func (value *ChatMemberUpdated) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "old_chat_member", "new_chat_member")
	if err != nil {
		return err
	}
	type alias ChatMemberUpdated
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = ChatMemberUpdated(temp)
	if raw, ok := union["old_chat_member"]; ok {
		decoded, err := decodeChatMember(raw)
		if err != nil {
			return err
		}
		value.OldChatMember = decoded
	}
	if raw, ok := union["new_chat_member"]; ok {
		decoded, err := decodeChatMember(raw)
		if err != nil {
			return err
		}
		value.NewChatMember = decoded
	}
	return nil
}

func (value *ExternalReplyInfo) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "origin")
	if err != nil {
		return err
	}
	type alias ExternalReplyInfo
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = ExternalReplyInfo(temp)
	if raw, ok := union["origin"]; ok {
		decoded, err := decodeMessageOrigin(raw)
		if err != nil {
			return err
		}
		value.Origin = decoded
	}
	return nil
}

func (value *InlineQueryResultArticle) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultArticle
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultArticle(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultAudio) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultAudio
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultAudio(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultCachedAudio) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultCachedAudio
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultCachedAudio(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultCachedDocument) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultCachedDocument
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultCachedDocument(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultCachedGif) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultCachedGif
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultCachedGif(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultCachedMpeg4Gif) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultCachedMpeg4Gif
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultCachedMpeg4Gif(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultCachedPhoto) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultCachedPhoto
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultCachedPhoto(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultCachedSticker) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultCachedSticker
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultCachedSticker(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultCachedVideo) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultCachedVideo
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultCachedVideo(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultCachedVoice) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultCachedVoice
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultCachedVoice(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultContact) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultContact
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultContact(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultDocument) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultDocument
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultDocument(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultGif) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultGif
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultGif(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultLocation) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultLocation
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultLocation(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultMpeg4Gif) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultMpeg4Gif
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultMpeg4Gif(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultPhoto) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultPhoto
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultPhoto(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultVenue) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultVenue
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultVenue(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultVideo) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultVideo
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultVideo(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InlineQueryResultVoice) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "input_message_content")
	if err != nil {
		return err
	}
	type alias InlineQueryResultVoice
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InlineQueryResultVoice(temp)
	if raw, ok := union["input_message_content"]; ok {
		decoded, err := decodeInputMessageContent(raw)
		if err != nil {
			return err
		}
		value.InputMessageContent = decoded
	}
	return nil
}

func (value *InputPollOption) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "media")
	if err != nil {
		return err
	}
	type alias InputPollOption
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputPollOption(temp)
	if raw, ok := union["media"]; ok {
		decoded, err := decodeInputPollOptionMedia(raw)
		if err != nil {
			return err
		}
		value.Media = decoded
	}
	return nil
}

func (value *InputRichBlockBlockQuotation) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "blocks", "credit")
	if err != nil {
		return err
	}
	type alias InputRichBlockBlockQuotation
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockBlockQuotation(temp)
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeInputRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	if raw, ok := union["credit"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Credit = decoded
	}
	return nil
}

func (value *InputRichBlockCollage) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "blocks")
	if err != nil {
		return err
	}
	type alias InputRichBlockCollage
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockCollage(temp)
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeInputRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	return nil
}

func (value *InputRichBlockDetails) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "summary", "blocks")
	if err != nil {
		return err
	}
	type alias InputRichBlockDetails
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockDetails(temp)
	if raw, ok := union["summary"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Summary = decoded
	}
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeInputRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	return nil
}

func (value *InputRichBlockExpandableBlockQuotation) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text", "credit")
	if err != nil {
		return err
	}
	type alias InputRichBlockExpandableBlockQuotation
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockExpandableBlockQuotation(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	if raw, ok := union["credit"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Credit = decoded
	}
	return nil
}

func (value *InputRichBlockFooter) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias InputRichBlockFooter
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockFooter(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *InputRichBlockListItem) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "blocks")
	if err != nil {
		return err
	}
	type alias InputRichBlockListItem
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockListItem(temp)
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeInputRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	return nil
}

func (value *InputRichBlockParagraph) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias InputRichBlockParagraph
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockParagraph(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *InputRichBlockPreformatted) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias InputRichBlockPreformatted
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockPreformatted(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *InputRichBlockPullQuotation) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text", "credit")
	if err != nil {
		return err
	}
	type alias InputRichBlockPullQuotation
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockPullQuotation(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	if raw, ok := union["credit"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Credit = decoded
	}
	return nil
}

func (value *InputRichBlockSectionHeading) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias InputRichBlockSectionHeading
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockSectionHeading(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *InputRichBlockSlideshow) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "blocks")
	if err != nil {
		return err
	}
	type alias InputRichBlockSlideshow
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockSlideshow(temp)
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeInputRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	return nil
}

func (value *InputRichBlockTable) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "caption")
	if err != nil {
		return err
	}
	type alias InputRichBlockTable
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockTable(temp)
	if raw, ok := union["caption"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Caption = decoded
	}
	return nil
}

func (value *InputRichBlockThinking) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias InputRichBlockThinking
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichBlockThinking(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *InputRichMessage) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "blocks")
	if err != nil {
		return err
	}
	type alias InputRichMessage
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = InputRichMessage(temp)
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeInputRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	return nil
}

func (value *Message) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "forward_origin", "pinned_message")
	if err != nil {
		return err
	}
	type alias Message
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = Message(temp)
	if raw, ok := union["forward_origin"]; ok {
		decoded, err := decodeMessageOrigin(raw)
		if err != nil {
			return err
		}
		value.ForwardOrigin = decoded
	}
	if raw, ok := union["pinned_message"]; ok {
		decoded, err := decodeMaybeInaccessibleMessage(raw)
		if err != nil {
			return err
		}
		value.PinnedMessage = decoded
	}
	return nil
}

func (value *MessageReactionUpdated) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "old_reaction", "new_reaction")
	if err != nil {
		return err
	}
	type alias MessageReactionUpdated
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = MessageReactionUpdated(temp)
	if raw, ok := union["old_reaction"]; ok {
		decoded, err := decodeReactionTypeSlice(raw)
		if err != nil {
			return err
		}
		value.OldReaction = decoded
	}
	if raw, ok := union["new_reaction"]; ok {
		decoded, err := decodeReactionTypeSlice(raw)
		if err != nil {
			return err
		}
		value.NewReaction = decoded
	}
	return nil
}

func (value *OwnedGifts) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "gifts")
	if err != nil {
		return err
	}
	type alias OwnedGifts
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = OwnedGifts(temp)
	if raw, ok := union["gifts"]; ok {
		decoded, err := decodeOwnedGiftSlice(raw)
		if err != nil {
			return err
		}
		value.Gifts = decoded
	}
	return nil
}

func (value *PaidMediaInfo) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "paid_media")
	if err != nil {
		return err
	}
	type alias PaidMediaInfo
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = PaidMediaInfo(temp)
	if raw, ok := union["paid_media"]; ok {
		decoded, err := decodePaidMediaSlice(raw)
		if err != nil {
			return err
		}
		value.PaidMedia = decoded
	}
	return nil
}

func (value *PollOptionAdded) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "poll_message")
	if err != nil {
		return err
	}
	type alias PollOptionAdded
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = PollOptionAdded(temp)
	if raw, ok := union["poll_message"]; ok {
		decoded, err := decodeMaybeInaccessibleMessage(raw)
		if err != nil {
			return err
		}
		value.PollMessage = decoded
	}
	return nil
}

func (value *PollOptionDeleted) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "poll_message")
	if err != nil {
		return err
	}
	type alias PollOptionDeleted
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = PollOptionDeleted(temp)
	if raw, ok := union["poll_message"]; ok {
		decoded, err := decodeMaybeInaccessibleMessage(raw)
		if err != nil {
			return err
		}
		value.PollMessage = decoded
	}
	return nil
}

func (value *ReactionCount) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "type")
	if err != nil {
		return err
	}
	type alias ReactionCount
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = ReactionCount(temp)
	if raw, ok := union["type"]; ok {
		decoded, err := decodeReactionType(raw)
		if err != nil {
			return err
		}
		value.Type = decoded
	}
	return nil
}

func (value *RichBlockBlockQuotation) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "blocks", "credit")
	if err != nil {
		return err
	}
	type alias RichBlockBlockQuotation
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockBlockQuotation(temp)
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	if raw, ok := union["credit"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Credit = decoded
	}
	return nil
}

func (value *RichBlockCaption) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text", "credit")
	if err != nil {
		return err
	}
	type alias RichBlockCaption
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockCaption(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	if raw, ok := union["credit"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Credit = decoded
	}
	return nil
}

func (value *RichBlockCollage) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "blocks")
	if err != nil {
		return err
	}
	type alias RichBlockCollage
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockCollage(temp)
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	return nil
}

func (value *RichBlockDetails) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "summary", "blocks")
	if err != nil {
		return err
	}
	type alias RichBlockDetails
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockDetails(temp)
	if raw, ok := union["summary"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Summary = decoded
	}
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	return nil
}

func (value *RichBlockExpandableBlockQuotation) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text", "credit")
	if err != nil {
		return err
	}
	type alias RichBlockExpandableBlockQuotation
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockExpandableBlockQuotation(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	if raw, ok := union["credit"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Credit = decoded
	}
	return nil
}

func (value *RichBlockFooter) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichBlockFooter
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockFooter(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichBlockListItem) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "blocks")
	if err != nil {
		return err
	}
	type alias RichBlockListItem
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockListItem(temp)
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	return nil
}

func (value *RichBlockParagraph) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichBlockParagraph
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockParagraph(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichBlockPreformatted) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichBlockPreformatted
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockPreformatted(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichBlockPullQuotation) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text", "credit")
	if err != nil {
		return err
	}
	type alias RichBlockPullQuotation
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockPullQuotation(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	if raw, ok := union["credit"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Credit = decoded
	}
	return nil
}

func (value *RichBlockSectionHeading) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichBlockSectionHeading
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockSectionHeading(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichBlockSlideshow) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "blocks")
	if err != nil {
		return err
	}
	type alias RichBlockSlideshow
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockSlideshow(temp)
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	return nil
}

func (value *RichBlockTable) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "caption")
	if err != nil {
		return err
	}
	type alias RichBlockTable
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockTable(temp)
	if raw, ok := union["caption"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Caption = decoded
	}
	return nil
}

func (value *RichBlockTableCell) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichBlockTableCell
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockTableCell(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichBlockThinking) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichBlockThinking
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichBlockThinking(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichMessage) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "blocks")
	if err != nil {
		return err
	}
	type alias RichMessage
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichMessage(temp)
	if raw, ok := union["blocks"]; ok {
		decoded, err := decodeRichBlockSlice(raw)
		if err != nil {
			return err
		}
		value.Blocks = decoded
	}
	return nil
}

func (value *RichMessageButton) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichMessageButton
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichMessageButton(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextAnchorLink) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextAnchorLink
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextAnchorLink(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextBankCardNumber) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextBankCardNumber
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextBankCardNumber(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextBold) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextBold
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextBold(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextBotCommand) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextBotCommand
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextBotCommand(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextCashtag) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextCashtag
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextCashtag(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextCode) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextCode
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextCode(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextDateTime) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextDateTime
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextDateTime(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextEmailAddress) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextEmailAddress
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextEmailAddress(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextHashtag) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextHashtag
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextHashtag(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextItalic) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextItalic
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextItalic(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextMarked) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextMarked
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextMarked(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextMention) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextMention
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextMention(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextPhoneNumber) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextPhoneNumber
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextPhoneNumber(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextReference) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextReference
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextReference(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextReferenceLink) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextReferenceLink
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextReferenceLink(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextSpoiler) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextSpoiler
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextSpoiler(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextStrikethrough) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextStrikethrough
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextStrikethrough(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextSubscript) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextSubscript
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextSubscript(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextSuperscript) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextSuperscript
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextSuperscript(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextTextMention) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextTextMention
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextTextMention(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextUnderline) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextUnderline
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextUnderline(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *RichTextUrl) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "text")
	if err != nil {
		return err
	}
	type alias RichTextUrl
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = RichTextUrl(temp)
	if raw, ok := union["text"]; ok {
		decoded, err := decodeRichText(raw)
		if err != nil {
			return err
		}
		value.Text = decoded
	}
	return nil
}

func (value *StarTransaction) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "source", "receiver")
	if err != nil {
		return err
	}
	type alias StarTransaction
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = StarTransaction(temp)
	if raw, ok := union["source"]; ok {
		decoded, err := decodeTransactionPartner(raw)
		if err != nil {
			return err
		}
		value.Source = decoded
	}
	if raw, ok := union["receiver"]; ok {
		decoded, err := decodeTransactionPartner(raw)
		if err != nil {
			return err
		}
		value.Receiver = decoded
	}
	return nil
}

func (value *StoryArea) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "type")
	if err != nil {
		return err
	}
	type alias StoryArea
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = StoryArea(temp)
	if raw, ok := union["type"]; ok {
		decoded, err := decodeStoryAreaType(raw)
		if err != nil {
			return err
		}
		value.Type = decoded
	}
	return nil
}

func (value *StoryAreaTypeSuggestedReaction) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "reaction_type")
	if err != nil {
		return err
	}
	type alias StoryAreaTypeSuggestedReaction
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = StoryAreaTypeSuggestedReaction(temp)
	if raw, ok := union["reaction_type"]; ok {
		decoded, err := decodeReactionType(raw)
		if err != nil {
			return err
		}
		value.ReactionType = decoded
	}
	return nil
}

func (value *TransactionPartnerFragment) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "withdrawal_state")
	if err != nil {
		return err
	}
	type alias TransactionPartnerFragment
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = TransactionPartnerFragment(temp)
	if raw, ok := union["withdrawal_state"]; ok {
		decoded, err := decodeRevenueWithdrawalState(raw)
		if err != nil {
			return err
		}
		value.WithdrawalState = decoded
	}
	return nil
}

func (value *TransactionPartnerUser) UnmarshalJSON(data []byte) error {
	union, base, err := splitUnionFields(data, "paid_media")
	if err != nil {
		return err
	}
	type alias TransactionPartnerUser
	var temp alias
	if err := json.Unmarshal(base, &temp); err != nil {
		return err
	}
	*value = TransactionPartnerUser(temp)
	if raw, ok := union["paid_media"]; ok {
		decoded, err := decodePaidMediaSlice(raw)
		if err != nil {
			return err
		}
		value.PaidMedia = decoded
	}
	return nil
}
