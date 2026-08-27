package main

// Language-neutral intermediate representation (IR) written with `-ir`.
//
// Sibling emitters (see cloudapp3/tgbot-rs tools/codegen) consume this JSON
// instead of reparsing HTML. The IR is a deterministic, ordered serialization
// of the parsed schema: arrays are sorted where the source uses maps, and
// documentation order is preserved where it carries meaning (union members,
// parameter rows). It intentionally keeps the docs-style TypeExpr so mapping
// decisions stay with each language emitter.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// irVersion bumps whenever the IR shape changes incompatibly.
const irVersion = 1

type irField struct {
	Name        string `json:"name"`
	TypeExpr    string `json:"type_expr"`
	Required    bool   `json:"required"`
	Description string `json:"description,omitempty"`
}

type irType struct {
	Name        string    `json:"name"`
	Anchor      string    `json:"anchor,omitempty"`
	Description string    `json:"description,omitempty"`
	Fields      []irField `json:"fields"`
}

type irMethod struct {
	Name        string    `json:"name"`
	Anchor      string    `json:"anchor,omitempty"`
	Description string    `json:"description,omitempty"`
	Returns     string    `json:"returns"`
	Params      []irField `json:"params"`
}

type irUnion struct {
	Root     string   `json:"root"`
	Subtypes []string `json:"subtypes"`
}

type irSchema struct {
	IRVersion      int        `json:"ir_version"`
	APIVersion     string     `json:"api_version"`
	APIVersionDate string     `json:"api_version_date,omitempty"`
	Types          []irType   `json:"types"`
	Methods        []irMethod `json:"methods"`
	UnionRoots     []irUnion  `json:"union_roots"`
}

// buildIRSchema converts the parsed schema into its ordered IR form.
func buildIRSchema(source *schema) (*irSchema, error) {
	out := &irSchema{
		IRVersion:      irVersion,
		APIVersion:     source.Version,
		APIVersionDate: source.VersionDate,
		Types:          make([]irType, 0, len(source.Types)),
		Methods:        make([]irMethod, 0, len(source.Methods)),
		UnionRoots:     make([]irUnion, 0, len(source.UnionRoots)),
	}

	for _, name := range sortedMapKeys(source.Types) {
		spec := source.Types[name]
		fields := make([]irField, 0, len(spec.Fields))
		for _, field := range spec.Fields {
			fields = append(fields, irField(field))
		}
		out.Types = append(out.Types, irType{
			Name:        spec.Name,
			Anchor:      spec.Anchor,
			Description: spec.Description,
			Fields:      fields,
		})
	}

	for _, name := range sortedMapKeys(source.Methods) {
		spec := source.Methods[name]
		params := make([]irField, 0, len(spec.Params))
		for _, param := range spec.Params {
			params = append(params, irField(param))
		}
		out.Methods = append(out.Methods, irMethod{
			Name:        spec.Name,
			Anchor:      spec.Anchor,
			Description: spec.Description,
			Returns:     spec.ReturnsExpr,
			Params:      params,
		})
	}

	for _, root := range sortedMapKeys(source.UnionRoots) {
		subtypes := source.UnionRoots[root]
		out.UnionRoots = append(out.UnionRoots, irUnion{
			Root:     root,
			Subtypes: append([]string(nil), subtypes...),
		})
	}

	return out, nil
}

// sortedMapKeys returns a deterministically ordered copy of the map keys.
func sortedMapKeys[V any](source map[string]V) []string {
	names := make([]string, 0, len(source))
	for name := range source {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// writeIRSchema serializes the IR deterministically: stable key order comes
// from the struct layout, array order from buildIRSchema, and HTML escaping is
// disabled so descriptions survive as plain text.
func writeIRSchema(source *schema, path string) error {
	ir, err := buildIRSchema(source)
	if err != nil {
		return err
	}

	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(ir); err != nil {
		return fmt.Errorf("encode IR: %w", err)
	}

	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create IR output dir: %w", err)
		}
	}
	if err := os.WriteFile(path, buffer.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write IR: %w", err)
	}
	return nil
}
