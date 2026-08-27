package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleSchema() *schema {
	return &schema{
		Version:     "Bot API 10.3",
		VersionDate: "July 3, 2026",
		Types: map[string]typeSpec{
			"Message": {
				Name:        "Message",
				Anchor:      "message",
				Description: "This object represents a message.",
				Fields: []fieldSpec{
					{Name: "message_id", TypeExpr: "Integer", Required: true, Description: "Unique message identifier"},
					{Name: "text", TypeExpr: "String", Required: false, Description: "Optional. Message text"},
				},
			},
			"Chat": {
				Name:        "Chat",
				Anchor:      "chat",
				Description: "This object represents a chat.",
				Fields: []fieldSpec{
					{Name: "id", TypeExpr: "Integer or String", Required: true, Description: "Unique identifier"},
				},
			},
		},
		Methods: map[string]methodSpec{
			"sendMessage": {
				Name:        "sendMessage",
				Anchor:      "sendmessage",
				Description: "Use this method to send text messages.",
				ReturnsExpr: "Message",
				Params: []fieldSpec{
					{Name: "chat_id", TypeExpr: "Integer or String", Required: true, Description: "Unique identifier for the target chat"},
					{Name: "text", TypeExpr: "String", Required: true, Description: "Text of the message"},
				},
			},
			"logOut": {Name: "logOut", ReturnsExpr: "True"},
		},
		UnionRoots: map[string][]string{
			"ChatMember": {"Administrator", "Member"},
		},
	}
}

func TestBuildIRSchemaSortsDeterministically(t *testing.T) {
	t.Parallel()

	ir, err := buildIRSchema(sampleSchema())
	if err != nil {
		t.Fatalf("buildIRSchema() error = %v", err)
	}
	if ir.IRVersion != irVersion {
		t.Fatalf("IRVersion = %d, want %d", ir.IRVersion, irVersion)
	}
	if got := len(ir.Types); got != 2 {
		t.Fatalf("len(Types) = %d, want 2", got)
	}
	if ir.Types[0].Name != "Chat" || ir.Types[1].Name != "Message" {
		t.Fatalf("types not sorted by name: %s, %s", ir.Types[0].Name, ir.Types[1].Name)
	}
	if ir.Methods[0].Name != "logOut" || ir.Methods[1].Returns != "Message" {
		t.Fatalf("methods misordered or returns lost: %+v", ir.Methods)
	}
	if subtypes := ir.UnionRoots[0].Subtypes; len(subtypes) != 2 || subtypes[0] != "Administrator" {
		t.Fatalf("union subtype order not preserved: %v", subtypes)
	}
}

func TestWriteIRSchemaStableAndEmptyArraysAreJSONArrays(t *testing.T) {
	t.Parallel()

	source := sampleSchema()
	source.UnionRoots = map[string][]string{}
	logOut := source.Methods["logOut"]
	logOut.Params = nil
	source.Methods["logOut"] = logOut

	first := filepath.Join(t.TempDir(), "ir.json")
	second := filepath.Join(t.TempDir(), "ir.json")
	if err := writeIRSchema(source, first); err != nil {
		t.Fatalf("writeIRSchema() error = %v", err)
	}
	if err := writeIRSchema(source, second); err != nil {
		t.Fatalf("writeIRSchema() error = %v", err)
	}

	rawA, err := os.ReadFile(first)
	if err != nil {
		t.Fatalf("read first IR: %v", err)
	}
	rawB, err := os.ReadFile(second)
	if err != nil {
		t.Fatalf("read second IR: %v", err)
	}
	if string(rawA) != string(rawB) {
		t.Fatalf("IR output is not deterministic between runs")
	}
	text := string(rawA)
	if !strings.Contains(text, `"union_roots": []`) {
		t.Fatalf("empty union_roots should serialize as [], got:\n%s", text)
	}
	for _, snippet := range []string{`"api_version": "Bot API 10.3"`, `"returns": "True"`} {
		if !strings.Contains(text, snippet) {
			t.Fatalf("IR missing %q, got:\n%s", snippet, text)
		}
	}
	if strings.Contains(text, `&`) {
		t.Fatalf("HTML escaping should stay disabled, got:\n%s", text)
	}

	var decoded irSchema
	if err := json.Unmarshal(rawA, &decoded); err != nil {
		t.Fatalf("decode emitted IR: %v", err)
	}
	if decoded.APIVersionDate == "" {
		t.Fatalf("api_version_date lost on round-trip")
	}
}

func TestWriteIRSchemaCreatesParentDirs(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "nested", "deeper", "ir.json")
	if err := writeIRSchema(sampleSchema(), path); err != nil {
		t.Fatalf("writeIRSchema() error = %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
}
