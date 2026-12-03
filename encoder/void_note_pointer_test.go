package encoder

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
)

// TestVoidSharedNotePointerRoundTrip pins that the GEDCOM 7.0 null pointer
// "SNOTE @VOID@" survives a typed rewrite (tags cleared) as SNOTE @VOID@,
// not as the escaped note text "NOTE @@VOID@" (#1019).
func TestVoidSharedNotePointerRoundTrip(t *testing.T) {
	src, err := os.ReadFile("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatal(err)
	}
	want := voidSharedNoteLines(string(src))
	if len(want) == 0 {
		t.Fatal("maximal70.ged has no SNOTE @VOID@ line")
	}

	doc, err := decoder.Decode(bytes.NewReader(src))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	for _, rec := range doc.Records {
		rec.Tags = nil // force the entity path
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "@@VOID@") {
		t.Errorf("output writes @VOID@ as note text:\n%s", out)
	}
	if got := voidSharedNoteLines(out); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("SNOTE @VOID@ lines = %q, want %q", got, want)
	}

	again, err := decoder.Decode(strings.NewReader(out))
	if err != nil {
		t.Fatalf("re-Decode() error = %v", err)
	}
	for _, ind := range again.Individuals() {
		for _, name := range ind.Names {
			for _, note := range name.InlineNotes {
				if strings.Contains(note, "VOID") {
					t.Errorf("%s: name has inline note %q", ind.XRef, note)
				}
			}
		}
	}
}

// voidSharedNoteLines returns each "SNOTE @VOID@" line of s, level included.
func voidSharedNoteLines(s string) []string {
	var lines []string
	for line := range strings.SplitSeq(s, "\n") {
		if strings.HasSuffix(strings.TrimRight(line, "\r"), " SNOTE @VOID@") {
			lines = append(lines, strings.TrimRight(line, "\r"))
		}
	}
	return lines
}
