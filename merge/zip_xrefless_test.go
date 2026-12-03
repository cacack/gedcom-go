package merge_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/merge"
)

// TestZip_XRefLessRecordsOnce pins that a record without an XRef that both
// documents hold is held once: each doc2 record without an XRef is matched
// with a doc1 record that writes the same lines and is not yet matched, and
// only the unmatched ones are appended.
func TestZip_XRefLessRecordsOnce(t *testing.T) {
	const base = `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 _EVDEF Birth
1 TYPE event
0 _EVDEF Birth
1 TYPE event
0 _EVDEF Death
1 TYPE event
`
	doc1 := decodeZip(t, base+"0 TRLR\n")
	doc2 := decodeZip(t, base+"0 _EVDEF Birth\n1 TYPE event\n0 _EVDEF Burial\n0 _EVDEF Death\n1 TYPE other\n0 TRLR\n")
	out := zip(t, doc1, doc2)
	var got []string
	for _, r := range out.Records {
		got = append(got, string(r.Type)+" "+r.Value+" "+strings.Join(lines(r), "|"))
	}
	want := []string{
		"_EVDEF Birth 1  TYPE event",
		"_EVDEF Birth 1  TYPE event",
		"_EVDEF Death 1  TYPE event",
		"_EVDEF Birth 1  TYPE event", // doc2's third Birth: doc1 holds two
		"_EVDEF Burial ",
		"_EVDEF Death 1  TYPE other",
	}
	if !slices.Equal(got, want) {
		t.Errorf("records =\n%q\nwant\n%q", got, want)
	}
}

// TestZip_TestdataSelfZip pins that zipping any testdata file with itself
// gives back its records: one with an XRef is collapsed into itself, and one
// without is matched with its copy rather than appended again.
func TestZip_TestdataSelfZip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping corpus walk in -short mode")
	}
	const maxSize = 2 << 20 // as TestZip_TestdataFiles; the two larger files pass too, slowly
	zipped := 0
	err := filepath.Walk("../testdata", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".ged") || info.Size() > maxSize ||
			strings.Contains(filepath.ToSlash(path), "/malformed/") {
			return nil
		}
		f, err := os.Open(path) // #nosec G304 -- path comes from walking the repo's own testdata
		if err != nil {
			return err
		}
		doc, err := decoder.Decode(f)
		_ = f.Close()
		if err != nil {
			return nil // a fixture the decoder rejects exercises it, not this
		}
		out, _, err := merge.Combine(doc, doc, merge.CombineOptions{CollisionStrategy: merge.ZipSharedXRefs, KeepFirstOnConflict: true})
		if err != nil {
			t.Errorf("%s: Combine: %v", path, err)
			return nil
		}
		zipped++
		if got, want := len(out.Records), len(doc.Records); got != want {
			t.Errorf("%s: %d records after zipping with itself, want %d", path, got, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking testdata: %v", err)
	}
	if zipped == 0 {
		t.Fatal("no testdata file was zipped")
	}
}
