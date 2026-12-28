package tgutil

import "testing"

func TestEscapePlainText(t *testing.T) {
	tests := []struct {
		name, text, markdownV2, html string
	}{
		{"empty", "", "", ""},
		{"MarkdownV2 punctuation", "_*[]()~`>#+-=|{}.!", "\\_\\*\\[\\]\\(\\)\\~\\`\\>\\#\\+\\-\\=\\|\\{\\}\\.\\!", "_*[]()~`&gt;#+-=|{}.!"},
		{"backslashes", "\\*path\\", "\\\\\\*path\\\\", "\\*path\\"},
		{"HTML entities", "<a \"x\">&amp; '", "<a \"x\"\\>&amp; '", "&lt;a &quot;x&quot;&gt;&amp;amp; '"},
		{"other punctuation", "$%,/:;?@^", "$%,/:;?@^", "$%,/:;?@^"},
		{"multiline Unicode", "你好_世界\n東京 & 🙂!", "你好\\_世界\n東京 & 🙂\\!", "你好_世界\n東京 &amp; 🙂!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeMarkdownV2(tt.text); got != tt.markdownV2 {
				t.Errorf("EscapeMarkdownV2(%q) = %q, want %q", tt.text, got, tt.markdownV2)
			}
			if got := EscapeHTML(tt.text); got != tt.html {
				t.Errorf("EscapeHTML(%q) = %q, want %q", tt.text, got, tt.html)
			}
		})
	}
}
