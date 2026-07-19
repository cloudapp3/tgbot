package main

import (
	"go/parser"
	"go/token"
	"reflect"
	"sort"
	"testing"
)

func TestFileEntriesCanonicalizePublicAPI(t *testing.T) {
	t.Parallel()

	const source = `package sample

import ctx "context"

const (
	PublicCode Code = iota
	NextCode
	privateCode
)

type Code int
type Callback func(value int) (result string, err error)
type Config struct {
	Name string ` + "`json:\"name\"`" + `
	hidden int
}
type Runner interface {
	Run(request ctx.Context) error
	sealed()
}

func Execute(request ctx.Context, value int) (result string, err error) { return "", nil }
func (Config) Apply(value string) error { return nil }
func privateFunction() {}
`
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "sample.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	got := fileEntries(fileSet, file)
	sort.Strings(got)
	want := []string{
		"const NextCode Code = iota [iota=1]",
		"const PublicCode Code = iota [iota=0]",
		"field Config.Name string `json:\"name\"`",
		"func Execute(context.Context, int) (string, error)",
		"layout Config struct {Name string `json:\"name\"`; _ int}",
		"method (Config) Apply(string) error",
		"type Callback func(int) (string, error)",
		"type Code int",
		"type Config struct",
		"type Runner interface {Run(context.Context) error; sealed()}",
	}
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("entries mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func TestStructLayoutEntryDetectsOrderAndUnexportedFields(t *testing.T) {
	t.Parallel()

	const source = `package sample

import syncpkg "sync"

type Public struct{}
type Config struct {
	First string
	hidden syncpkg.Mutex
	Second, Third int ` + "`json:\"value\"`" + `
	*Public
}
`
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "sample.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	entries := fileEntries(fileSet, file)
	want := "layout Config struct {First string; _ sync.Mutex; Second int `json:\"value\"`; Third int `json:\"value\"`; <embedded> *Public}"
	if !containsEntry(entries, want) {
		t.Fatalf("entries do not contain ordered struct layout %q\nentries: %#v", want, entries)
	}
}

func containsEntry(entries []string, want string) bool {
	for _, entry := range entries {
		if entry == want {
			return true
		}
	}
	return false
}

func TestChangedLines(t *testing.T) {
	t.Parallel()

	got := changedLines("same\nremoved\n", "same\nadded\n")
	want := []string{"- removed", "+ added"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("changed lines = %#v, want %#v", got, want)
	}
}
