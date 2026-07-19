package main

import (
	"strings"
	"testing"
)

func TestGenerateMessageOrBoolResult(t *testing.T) {
	t.Parallel()

	parsed := &schema{
		Types: map[string]typeSpec{},
		Methods: map[string]methodSpec{
			"editMessageText": {
				Name:        "editMessageText",
				Anchor:      "editmessagetext",
				ReturnsExpr: "MessageOrBool",
			},
		},
		UnionRoots: map[string][]string{},
	}

	generated, err := newGenerator(parsed, "tgbot").generateMethodsFile()
	if err != nil {
		t.Fatalf("generateMethodsFile() error = %v", err)
	}
	output := string(generated)
	for _, want := range []string{
		"func (bot *Bot) EditMessageText(ctx context.Context, params *EditMessageTextParams) (MessageOrBool, error)",
		"var result MessageOrBool",
		"return MessageOrBool{}, err",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("generated methods missing %q:\n%s", want, output)
		}
	}
}

func TestCommonUnionRootChoosesNarrowest(t *testing.T) {
	t.Parallel()

	parsed := &schema{
		Types: map[string]typeSpec{
			"InputMediaAudio":     {},
			"InputMediaDocument":  {},
			"InputMediaLivePhoto": {},
			"InputMediaPhoto":     {},
			"InputMediaVideo":     {},
			"InputPollExtra":      {},
		},
		Methods: map[string]methodSpec{},
		UnionRoots: map[string][]string{
			"InputPollMedia": {"InputMediaAudio", "InputMediaDocument", "InputMediaLivePhoto", "InputMediaPhoto", "InputMediaVideo", "InputPollExtra"},
			"InputMedia":     {"InputMediaAudio", "InputMediaDocument", "InputMediaLivePhoto", "InputMediaPhoto", "InputMediaVideo"},
		},
	}

	generator := newGenerator(parsed, "tgbot")
	got := generator.commonUnionRoot([]string{
		"InputMediaAudio",
		"InputMediaDocument",
		"InputMediaLivePhoto",
		"InputMediaPhoto",
		"InputMediaVideo",
	})
	if got != "InputMedia" {
		t.Fatalf("commonUnionRoot() = %q, want InputMedia", got)
	}
}

func TestGenerateRichTextUnion(t *testing.T) {
	t.Parallel()

	parsed := &schema{
		Types: map[string]typeSpec{
			"Envelope": {
				Fields: []fieldSpec{{Name: "text", TypeExpr: "RichText", Required: true}},
			},
			"RichText": {},
			"RichTextBold": {
				Fields: []fieldSpec{
					{Name: "type", TypeExpr: "String", Required: true, Description: `Type, always "bold"`},
					{Name: "text", TypeExpr: "RichText", Required: true},
				},
			},
			"RichTextItalic": {
				Fields: []fieldSpec{
					{Name: "type", TypeExpr: "String", Required: true, Description: `Type, always "italic"`},
					{Name: "text", TypeExpr: "RichText", Required: true},
				},
			},
		},
		Methods: map[string]methodSpec{},
		UnionRoots: map[string][]string{
			"RichText": {"RichTextBold", "RichTextItalic"},
		},
	}

	generator := newGenerator(parsed, "tgbot")
	typesFile, err := generator.generateTypesFile()
	if err != nil {
		t.Fatalf("generateTypesFile() error = %v", err)
	}
	for _, want := range []string{
		"type RichText interface",
		"type RichTextString string",
		"type RichTextArray []RichText",
		"Text RichText `json:\"text\"`",
		"func (*RichTextBold) isRichText()",
	} {
		if !strings.Contains(string(typesFile), want) {
			t.Errorf("generated types missing %q:\n%s", want, typesFile)
		}
	}

	unionFile, err := generator.generateUnionFile()
	if err != nil {
		t.Fatalf("generateUnionFile() error = %v", err)
	}
	for _, want := range []string{
		"func decodeRichText(raw json.RawMessage) (RichText, error)",
		"case '\"':",
		"case '[':",
		"case '{':",
		`case "bold":`,
		"if len(trimmed) == 0",
		"decoded, err := decodeRichText(item)",
	} {
		if !strings.Contains(string(unionFile), want) {
			t.Errorf("generated unions missing %q:\n%s", want, unionFile)
		}
	}
}
