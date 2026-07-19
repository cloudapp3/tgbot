// Package tgutil provides small constructors for common Telegram Bot API values.
package tgutil

import (
	"bytes"

	"github.com/cloudapp3/tgbot"
)

// NewMessage creates the parameters for a plain text message.
func NewMessage(chatID any, text string) *tgbot.SendMessageParams {
	return &tgbot.SendMessageParams{
		ChatID: chatID,
		Text:   text,
	}
}

// FileFromBytes creates an upload backed by data.
func FileFromBytes(name string, data []byte) tgbot.InputFile {
	return tgbot.FileFromReader(name, bytes.NewReader(bytes.Clone(data)))
}

// InlineKeyboard creates an inline keyboard from rows of buttons.
func InlineKeyboard(rows ...[]tgbot.InlineKeyboardButton) *tgbot.InlineKeyboardMarkup {
	keyboard := make([][]tgbot.InlineKeyboardButton, len(rows))
	for index, row := range rows {
		keyboard[index] = make([]tgbot.InlineKeyboardButton, len(row))
		for buttonIndex, button := range row {
			keyboard[index][buttonIndex] = cloneInlineKeyboardButton(button)
		}
	}
	return &tgbot.InlineKeyboardMarkup{InlineKeyboard: keyboard}
}

// InlineKeyboardRow creates one row of inline keyboard buttons.
func InlineKeyboardRow(buttons ...tgbot.InlineKeyboardButton) []tgbot.InlineKeyboardButton {
	return append([]tgbot.InlineKeyboardButton(nil), buttons...)
}

// CallbackButton creates an inline keyboard button containing callback data.
func CallbackButton(text, callbackData string) tgbot.InlineKeyboardButton {
	return tgbot.InlineKeyboardButton{Text: text, CallbackData: callbackData}
}

// URLButton creates an inline keyboard button that opens a URL.
func URLButton(text, url string) tgbot.InlineKeyboardButton {
	return tgbot.InlineKeyboardButton{Text: text, URL: url}
}

func cloneInlineKeyboardButton(button tgbot.InlineKeyboardButton) tgbot.InlineKeyboardButton {
	cloned := button
	if button.WebApp != nil {
		value := *button.WebApp
		cloned.WebApp = &value
	}
	if button.LoginURL != nil {
		value := *button.LoginURL
		cloned.LoginURL = &value
	}
	if button.SwitchInlineQueryChosenChat != nil {
		value := *button.SwitchInlineQueryChosenChat
		cloned.SwitchInlineQueryChosenChat = &value
	}
	if button.CopyText != nil {
		value := *button.CopyText
		cloned.CopyText = &value
	}
	if button.CallbackGame != nil {
		value := *button.CallbackGame
		cloned.CallbackGame = &value
	}
	return cloned
}
