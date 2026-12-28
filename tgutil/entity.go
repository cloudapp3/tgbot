package tgutil

import (
	"unicode/utf16"

	"github.com/cloudapp3/tgbot"
)

// EntityText returns the part of text covered by entity's UTF-16 offset and length.
// It returns "", false for negative or out-of-range values or if either boundary
// falls inside a surrogate pair.
func EntityText(text string, entity tgbot.MessageEntity) (string, bool) {
	start, ok := utf16ByteIndex(text, entity.Offset)
	if !ok {
		return "", false
	}
	rest := text[start:]
	end, ok := utf16ByteIndex(rest, entity.Length)
	if !ok {
		return "", false
	}
	return rest[:end], true
}

// UTF16Len counts the UTF-16 code units in text for Telegram entity offsets and lengths.
func UTF16Len(text string) int64 {
	var n int64
	for _, r := range text {
		n += utf16Width(r)
	}
	return n
}

func utf16ByteIndex(text string, units int64) (int, bool) {
	for i, r := range text {
		if units <= 0 {
			return i, units == 0
		}
		units -= utf16Width(r)
	}
	return len(text), units == 0
}

func utf16Width(r rune) int64 {
	// EncodeRune returns a surrogate pair only for supplementary characters.
	if high, _ := utf16.EncodeRune(r); utf16.IsSurrogate(high) {
		return 2
	}
	return 1
}
