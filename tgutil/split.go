package tgutil

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// SplitMessageText splits plain text into chunks of at most maxUTF16Units
// UTF-16 code units. A nonpositive limit defaults to 4096. It prefers paragraph
// breaks, then line breaks, then whitespace, keeping separators in the text.
// A rune that exceeds the limit occupies a chunk by itself.
// Empty text produces no chunks.
func SplitMessageText(text string, maxUTF16Units int) []string {
	if maxUTF16Units <= 0 {
		maxUTF16Units = 4096
	}

	var chunks []string
	for len(text) > 0 {
		end, units := 0, 0
		paragraph, line, space := 0, 0, 0
		for end < len(text) {
			r, size := utf8.DecodeRuneInString(text[end:])
			cost := 1
			if r > 0xffff {
				cost = 2
			}
			if cost > maxUTF16Units-units {
				// Even a one-unit budget must make progress on emoji.
				if end == 0 {
					end = size
				}
				break
			}
			end += size
			units += cost
			if r == '\n' {
				line = end
				if strings.HasSuffix(text[:end], "\n\n") || strings.HasSuffix(text[:end], "\r\n\r\n") {
					paragraph = end
				}
			} else if unicode.IsSpace(r) {
				space = end
			}
		}

		if end < len(text) {
			switch {
			case paragraph > 0:
				end = paragraph
			case line > 0:
				end = line
			case space > 0:
				end = space
			}
		}
		chunks = append(chunks, text[:end])
		text = text[end:]
	}
	return chunks
}
