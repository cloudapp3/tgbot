package tgutil

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

func TestSplitMessageText(t *testing.T) {
	full := strings.Repeat("a", 4096)
	for _, tc := range []struct {
		name  string
		text  string
		limit int
		want  []string
	}{
		{"empty", "", 10, nil},
		{"short", "hello world", 20, []string{"hello world"}},
		{"exact", "a😀b", 4, []string{"a😀b"}},
		{"default", full + "!", 0, []string{full, "!"}},
		{"negative", full + "!", -3, []string{full, "!"}},
		{"long token", "abcdefg", 3, []string{"abc", "def", "g"}},
		{"paragraph before line", "甲乙\n\n丙\n丁 戊己", 8, []string{"甲乙\n\n", "丙\n丁 戊己"}},
		{"CRLF paragraph", "a\r\n\r\nb\r\ncd", 8, []string{"a\r\n\r\n", "b\r\ncd"}},
		{"line before space", "a\nb cde", 5, []string{"a\n", "b cde"}},
		{"last whitespace", "a b\u2003cde", 5, []string{"a b\u2003", "cde"}},
		{"emoji", "😀🥑🚀🌙", 5, []string{"😀🥑", "🚀🌙"}},
		{"one unit", "a😀界", 1, []string{"a", "😀", "界"}},
		{"no room for emoji", "ab😀c", 3, []string{"ab", "😀c"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := SplitMessageText(tc.text, tc.limit)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSplitMessageTextPreservesText(t *testing.T) {
	text := strings.Repeat(" 甲😀ab\n💡\r\n\r\n\tβe\u0301\n\n", 7)
	for limit := 1; limit <= 32; limit++ {
		chunks := SplitMessageText(text, limit)
		if strings.Join(chunks, "") != text {
			t.Fatalf("limit %d: text did not round trip", limit)
		}
		for _, chunk := range chunks {
			if chunk == "" || !utf8.ValidString(chunk) {
				t.Fatalf("limit %d: invalid chunk %q", limit, chunk)
			}
			units := len(utf16.Encode([]rune(chunk)))
			if units > limit && !(limit == 1 && utf8.RuneCountInString(chunk) == 1) {
				t.Fatalf("limit %d: %q contains %d UTF-16 units", limit, chunk, units)
			}
		}
	}
}
