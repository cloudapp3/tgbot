package main

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadHTMLGzip(t *testing.T) {
	t.Parallel()

	want := []byte("<html><body>Bot API fixture</body></html>")
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(want); err != nil {
		t.Fatalf("write gzip fixture: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close gzip fixture: %v", err)
	}

	path := filepath.Join(t.TempDir(), "telegram_bot_api.html.gz")
	if err := os.WriteFile(path, compressed.Bytes(), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	got, err := loadHTML(path, "")
	if err != nil {
		t.Fatalf("loadHTML() error = %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("loadHTML() = %q, want %q", got, want)
	}
}
