package integration

import (
	"bytes"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	gedcomgo "github.com/cacack/gedcom-go/v3"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/validator"
)

// Issue #1017: the first typed edit an adopter makes was dropped on encode
// because SyncTags was reachable only from the encoder package and named only
// deep in USAGE.md. The README's edit example and the facade carry it now.

const syncTagsInput = `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @I1@ INDI
1 NAME Ada /Lovelace/
1 SEX M
1 _CUSTOM kept
0 TRLR
`

// TestReadmeEditExampleSyncsBeforeEncode checks that the README's edit
// example calls gedcomgo.SyncTags between the edit and gedcomgo.Encode, and
// runs the same steps: TestDocSnippetsCompile type-checks the block itself.
func TestReadmeEditExampleSyncsBeforeEncode(t *testing.T) {
	readme := readFile(t, "README.md")
	_, section, ok := strings.Cut(readme, "### Edit and Write a Document\n")
	if !ok {
		t.Fatal(`README.md has no "### Edit and Write a Document" section; update this test if it moved`)
	}
	block := regexp.MustCompile("(?s)```go\r?\n(.*?)```").FindStringSubmatch(section)
	if block == nil {
		t.Fatal("the README edit section has no Go block")
	}
	src := block[1]
	edit := strings.Index(src, `person.Sex = "F"`)
	sync := strings.Index(src, "gedcomgo.SyncTags(doc)")
	encode := strings.Index(src, "gedcomgo.Encode(w, doc)")
	if edit < 0 || sync < edit || encode < sync {
		t.Fatalf("README edit example does not edit, then SyncTags, then Encode:\n%s", src)
	}

	for _, synced := range []bool{false, true} {
		doc, err := gedcomgo.Decode(strings.NewReader(syncTagsInput))
		if err != nil {
			t.Fatal(err)
		}
		person := doc.GetIndividual("@I1@")
		person.Sex = "F"
		if synced {
			if err := gedcomgo.SyncTags(doc); err != nil {
				t.Fatalf("SyncTags: %v", err)
			}
		}
		var w bytes.Buffer
		if err := gedcomgo.Encode(&w, doc); err != nil {
			t.Fatalf("Encode: %v", err)
		}
		out := w.String()
		if got := strings.Contains(out, "1 SEX F\n"); got != synced {
			t.Errorf("synced=%v: output has SEX F = %v:\n%s", synced, got, out)
		}
		if !strings.Contains(out, "1 _CUSTOM kept\n") {
			t.Errorf("synced=%v: untyped line lost:\n%s", synced, out)
		}
	}
}

func TestFacadeCheckEntityTags(t *testing.T) {
	doc, err := gedcomgo.Decode(strings.NewReader(syncTagsInput))
	if err != nil {
		t.Fatal(err)
	}
	if got := gedcomgo.CheckEntityTags(doc); len(got) != 0 {
		t.Fatalf("unedited document reported %v", got)
	}
	doc.GetIndividual("@I1@").Sex = "F"
	got := gedcomgo.CheckEntityTags(doc)
	if len(got) != 1 || got[0].RecordXRef != "@I1@" {
		t.Fatalf("edited record reported %v, want one issue on @I1@", got)
	}
	if err := gedcomgo.SyncTags(doc); err != nil {
		t.Fatal(err)
	}
	if got := gedcomgo.CheckEntityTags(doc); len(got) != 0 {
		t.Errorf("after SyncTags reported %v", got)
	}
}

func TestFacadeSyncTagsErrors(t *testing.T) {
	doc, err := gedcomgo.Decode(strings.NewReader(`0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 BIRT
2 DATE 1815
1 DEAT
2 DATE 1852
0 TRLR
`))
	if err != nil {
		t.Fatal(err)
	}
	events := doc.GetIndividual("@I1@").Events
	events[0], events[1] = events[1], events[0]
	if err := gedcomgo.SyncTags(doc); !errors.Is(err, gedcomgo.ErrSyncReorder) {
		t.Errorf("SyncTags after a cross-tag reorder = %v, want ErrSyncReorder", err)
	}
	// Since #1058 the reorder is reported on its record.
	if got := gedcomgo.CheckEntityTags(doc); len(got) != 1 || got[0].Severity != validator.SeverityWarning ||
		got[0].RecordXRef != "@I1@" || got[0].Details["error"] == "" {
		t.Errorf("CheckEntityTags = %v, want a warning on @I1@ carrying the SyncTags error", got)
	}
	if gedcomgo.ErrSyncBaseline != encoder.ErrSyncBaseline || gedcomgo.ErrSyncReorder != encoder.ErrSyncReorder {
		t.Error("ErrSyncBaseline and ErrSyncReorder must be the encoder sentinels")
	}
}

// readFile reads a repository file, failing the test if it cannot, and
// normalizes CRLF line endings.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}
