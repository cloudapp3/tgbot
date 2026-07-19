package tgbot

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestRichTextJSONForms(t *testing.T) {
	t.Parallel()

	stringValue := unmarshalRichText(t, `"plain"`)
	if got, ok := stringValue.(RichTextString); !ok || got != "plain" {
		t.Fatalf("string RichText = %#v", stringValue)
	}
	assertJSONEqual(t, stringValue, `"plain"`)

	const arrayJSON = `["plain",{"type":"bold","text":"strong"}]`
	arrayValue := unmarshalRichText(t, arrayJSON)
	items, ok := arrayValue.(RichTextArray)
	if !ok || len(items) != 2 {
		t.Fatalf("array RichText = %#v", arrayValue)
	}
	if got, ok := items[0].(RichTextString); !ok || got != "plain" {
		t.Fatalf("first RichText item = %#v", items[0])
	}
	bold, ok := items[1].(*RichTextBold)
	if !ok || bold.Type != "bold" {
		t.Fatalf("second RichText item = %#v", items[1])
	}
	if got, ok := bold.Text.(RichTextString); !ok || got != "strong" {
		t.Fatalf("bold RichText content = %#v", bold.Text)
	}
	assertJSONEqual(t, arrayValue, arrayJSON)

	const objectJSON = `{"type":"italic","text":["one","two"]}`
	objectValue := unmarshalRichText(t, objectJSON)
	italic, ok := objectValue.(*RichTextItalic)
	if !ok || italic.Type != "italic" {
		t.Fatalf("object RichText = %#v", objectValue)
	}
	if nested, ok := italic.Text.(RichTextArray); !ok || len(nested) != 2 {
		t.Fatalf("italic RichText content = %#v", italic.Text)
	}
	assertJSONEqual(t, objectValue, objectJSON)
}

func TestRichBlockJSONUnions(t *testing.T) {
	t.Parallel()

	const blockJSON = `{"type":"paragraph","text":["hello",{"type":"bold","text":"world"}]}`
	blockValue, err := decodeRichBlock(json.RawMessage(blockJSON))
	if err != nil {
		t.Fatalf("decode RichBlock: %v", err)
	}
	paragraph, ok := blockValue.(*RichBlockParagraph)
	if !ok {
		t.Fatalf("RichBlock = %#v", blockValue)
	}
	if text, ok := paragraph.Text.(RichTextArray); !ok || len(text) != 2 {
		t.Fatalf("RichBlock text = %#v", paragraph.Text)
	}
	assertJSONEqual(t, blockValue, blockJSON)

	const inputJSON = `{"type":"paragraph","text":"hello"}`
	inputValue, err := decodeInputRichBlock(json.RawMessage(inputJSON))
	if err != nil {
		t.Fatalf("decode InputRichBlock: %v", err)
	}
	inputParagraph, ok := inputValue.(*InputRichBlockParagraph)
	if !ok {
		t.Fatalf("InputRichBlock = %#v", inputValue)
	}
	if text, ok := inputParagraph.Text.(RichTextString); !ok || text != "hello" {
		t.Fatalf("InputRichBlock text = %#v", inputParagraph.Text)
	}
	assertJSONEqual(t, inputValue, inputJSON)
}

func TestRichTextRejectsUnknownShapes(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"", "   ", `42`, `{"type":"unknown"}`} {
		if _, err := decodeRichText(json.RawMessage(raw)); err == nil {
			t.Errorf("decodeRichText(%s) unexpectedly succeeded", raw)
		}
	}
}

func assertJSONEqual(t *testing.T, value any, want string) {
	t.Helper()
	gotData, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal value: %v", err)
	}
	var gotValue any
	if err := json.Unmarshal(gotData, &gotValue); err != nil {
		t.Fatalf("decode marshaled value: %v", err)
	}
	var wantValue any
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("decode expected JSON: %v", err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Fatalf("marshaled JSON = %s, want %s", gotData, want)
	}
}

func unmarshalRichText(t *testing.T, raw string) RichText {
	t.Helper()
	var caption RichBlockCaption
	if err := json.Unmarshal([]byte(`{"text":`+raw+`}`), &caption); err != nil {
		t.Fatalf("unmarshal RichText through public container: %v", err)
	}
	return caption.Text
}
