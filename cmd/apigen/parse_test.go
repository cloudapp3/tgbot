package main

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestExtractReturnsExpr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		description string
		want        string
	}{
		{
			name:        "copy and forward messages",
			description: `On success, an Array of <a href="#messageid">MessageId</a> of the sent messages is returned.`,
			want:        "Array of MessageId",
		},
		{
			name:        "media group",
			description: `On success, an Array of <a href="#message">Message</a> objects that were sent is returned.`,
			want:        "Array of Message",
		},
		{
			name:        "personal chat messages",
			description: `On success, an Array of <a href="#message">Message</a> objects is returned.`,
			want:        "Array of Message",
		},
		{
			name:        "single object",
			description: `On success, the sent <a href="#message">Message</a> is returned.`,
			want:        "Message",
		},
		{
			name:        "message or true",
			description: `On success, if the edited message is not an inline message, the edited <a href="#message">Message</a> is returned, otherwise <em>True</em> is returned.`,
			want:        "MessageOrBool",
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			body := "<p>" + test.description + "</p>"
			got, err := extractReturnsExpr(body, cleanText(body))
			if err != nil {
				t.Fatalf("extractReturnsExpr() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("extractReturnsExpr() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestOptionalAndUploadFieldsFromHTML(t *testing.T) {
	t.Parallel()

	const fixture = `<h4><a class="anchor" name="inputasset" href="#inputasset"><i class="anchor-icon"></i></a>InputAsset</h4>
<p>An asset to send.</p>
<table class="table"><thead><tr><th>Field</th><th>Type</th><th>Description</th></tr></thead><tbody>
<tr><td>media</td><td>String</td><td>Pass "attach://&lt;name&gt;" to upload a new file.</td></tr>
<tr><td>caption</td><td>String</td><td><em>Optional</em>. Asset caption.</td></tr>
</tbody></table>
<h4><a class="anchor" name="uploadedasset" href="#uploadedasset"><i class="anchor-icon"></i></a>UploadedAsset</h4>
<p>An asset returned by the API.</p>
<table class="table"><thead><tr><th>Field</th><th>Type</th><th>Description</th></tr></thead><tbody>
<tr><td>media</td><td>String</td><td>The original value may contain attach://name.</td></tr>
</tbody></table>
<h4><a class="anchor" name="getasset" href="#getasset"><i class="anchor-icon"></i></a>getAsset</h4>
<p>Returns True on success.</p>`

	parsed, err := parseSchema([]byte(fixture))
	if err != nil {
		t.Fatalf("parseSchema() error = %v", err)
	}
	inputAsset := parsed.Types["InputAsset"]
	if len(inputAsset.Fields) != 2 {
		t.Fatalf("InputAsset fields = %d, want 2", len(inputAsset.Fields))
	}
	if inputAsset.Fields[1].Required {
		t.Fatal("InputAsset.caption was parsed as required")
	}

	generated, err := newGenerator(parsed, "tgbot").generateTypesFile()
	if err != nil {
		t.Fatalf("generateTypesFile() error = %v", err)
	}
	output := string(generated)
	for _, want := range []string{
		"Media   InputFile `json:\"media\"`",
		"Caption string    `json:\"caption,omitempty\"`",
		"Media string `json:\"media\"`",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("generated types missing %q:\n%s", want, output)
		}
	}
}

func TestIsOptionalDescription(t *testing.T) {
	t.Parallel()

	for _, description := range []string{"Optional.", "Optional .", " optional   . Value"} {
		if !isOptionalDescription(description) {
			t.Errorf("isOptionalDescription(%q) = false", description)
		}
	}
	if isOptionalDescription("Required value") {
		t.Fatal("required description was classified as optional")
	}
}

func TestOfficialSnapshotEmptyTypesAndRichUnions(t *testing.T) {
	t.Parallel()

	htmlData, err := loadHTMLFile("testdata/telegram_bot_api_10.2.html.gz")
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	parsed, err := parseSchema(htmlData)
	if err != nil {
		t.Fatalf("parseSchema() error = %v", err)
	}

	wantUnionSizes := map[string]int{
		"RichText":       25,
		"RichBlock":      21,
		"InputRichBlock": 21,
	}
	for name, want := range wantUnionSizes {
		if got := len(parsed.UnionRoots[name]); got != want {
			t.Errorf("%s union members = %d, want %d", name, got, want)
		}
	}

	emptyTypes := make([]string, 0)
	for name, spec := range parsed.Types {
		if len(spec.Fields) != 0 || len(parsed.UnionRoots[name]) != 0 || name == "InputFile" {
			continue
		}
		emptyTypes = append(emptyTypes, name)
	}
	sort.Strings(emptyTypes)
	wantEmptyTypes := []string{
		"CallbackGame",
		"CommunityChatRemoved",
		"ForumTopicClosed",
		"ForumTopicReopened",
		"GeneralForumTopicHidden",
		"GeneralForumTopicUnhidden",
		"VideoChatStarted",
	}
	if !reflect.DeepEqual(emptyTypes, wantEmptyTypes) {
		t.Fatalf("non-union empty types = %v, want %v", emptyTypes, wantEmptyTypes)
	}
}
