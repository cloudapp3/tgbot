package tgutil

import (
	"io"
	"reflect"
	"testing"

	"github.com/cloudapp3/tgbot"
)

func TestNewMessage(t *testing.T) {
	params := NewMessage("@example", "hello")
	if params.ChatID != "@example" {
		t.Fatalf("ChatID = %#v, want @example", params.ChatID)
	}
	if params.Text != "hello" {
		t.Fatalf("Text = %q, want hello", params.Text)
	}
}

func TestFileFromBytes(t *testing.T) {
	original := []byte("payload")
	file := FileFromBytes(" report.txt ", original)
	original[0] = 'X'
	if file.FileName != "report.txt" {
		t.Fatalf("FileName = %q, want report.txt", file.FileName)
	}
	if file.Reader == nil {
		t.Fatal("Reader is nil")
	}
	data, err := io.ReadAll(file.Reader)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if string(data) != "payload" {
		t.Fatalf("file contents = %q, want payload", data)
	}
}

func TestInlineKeyboard(t *testing.T) {
	row := InlineKeyboardRow(
		CallbackButton("Confirm", "confirm"),
		URLButton("Docs", "https://example.com/docs"),
	)
	markup := InlineKeyboard(row)

	want := [][]tgbot.InlineKeyboardButton{{
		{Text: "Confirm", CallbackData: "confirm"},
		{Text: "Docs", URL: "https://example.com/docs"},
	}}
	if !reflect.DeepEqual(markup.InlineKeyboard, want) {
		t.Fatalf("InlineKeyboard = %#v, want %#v", markup.InlineKeyboard, want)
	}

	row[0].Text = "changed"
	if markup.InlineKeyboard[0][0].Text != "Confirm" {
		t.Fatal("InlineKeyboard retained the caller's row backing array")
	}
}

func TestInlineKeyboardCopiesNestedButtonValues(t *testing.T) {
	webApp := &tgbot.WebAppInfo{URL: "https://example.com/first"}
	row := InlineKeyboardRow(tgbot.InlineKeyboardButton{Text: "Open", WebApp: webApp})
	markup := InlineKeyboard(row)

	webApp.URL = "https://example.com/changed"
	row[0].WebApp.URL = "https://example.com/row-changed"
	if got := markup.InlineKeyboard[0][0].WebApp.URL; got != "https://example.com/first" {
		t.Fatalf("WebApp URL = %q, want original URL", got)
	}
}
