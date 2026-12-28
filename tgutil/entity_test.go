package tgutil

import (
	"math"
	"testing"

	"github.com/cloudapp3/tgbot"
)

func TestEntityText(t *testing.T) {
	tests := []struct {
		name, text     string
		offset, length int64
		want           string
		ok             bool
	}{
		{"ASCII", "hello world", 6, 5, "world", true},
		{"CJK", "你好世界", 1, 2, "好世", true},
		{"after emoji", "🙂#Go!", 2, 3, "#Go", true},
		{"joined emoji", "a👩‍💻b", 1, 5, "👩‍💻", true},
		{"between emoji", "🙂🚀", 2, 2, "🚀", true},
		{"empty", "", 0, 0, "", true},
		{"zero at start", "abc", 0, 0, "", true},
		{"zero at end", "🙂", 2, 0, "", true},
		{"negative offset", "abc", -1, 1, "", false},
		{"negative length", "abc", 1, -1, "", false},
		{"past end", "abc", 4, 0, "", false},
		{"too long", "abc", 2, 2, "", false},
		{"overflow", "abc", 1, math.MaxInt64, "", false},
		{"split start", "🙂!", 1, 2, "", false},
		{"split end", "!🙂", 0, 2, "", false},
		{"zero within pair", "🙂", 1, 0, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entity := tgbot.MessageEntity{Offset: tt.offset, Length: tt.length}
			got, ok := EntityText(tt.text, entity)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("EntityText = (%q, %t), want (%q, %t)", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestUTF16Len(t *testing.T) {
	for text, want := range map[string]int64{
		"":      0,
		"hello": 5,
		"你好":    2,
		"🙂":     2,
		"👩‍💻":   5,
		"👍🏽Go":  6,
	} {
		if got := UTF16Len(text); got != want {
			t.Errorf("UTF16Len(%q) = %d, want %d", text, got, want)
		}
	}
}
