package decoder

import (
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestVoidSharedNotePointer pins that the GEDCOM 7.0 null pointer under
// SNOTE (or NOTE) is a void note pointer, not an inline note reading
// "@VOID@" (#1019).
func TestVoidSharedNotePointer(t *testing.T) {
	tests := []struct {
		name    string
		version string
		lines   string
		get     func(*gedcom.Document) (xrefs, inline []string)
	}{
		{
			name:  "individual SNOTE",
			lines: "0 @I1@ INDI\n1 SNOTE @VOID@\n",
			get: func(d *gedcom.Document) ([]string, []string) {
				i := d.GetIndividual("@I1@")
				return i.NoteXRefs, i.InlineNotes
			},
		},
		{
			name:  "name SNOTE",
			lines: "0 @I1@ INDI\n1 NAME John /Doe/\n2 SNOTE @VOID@\n",
			get: func(d *gedcom.Document) ([]string, []string) {
				n := d.GetIndividual("@I1@").Names[0]
				return n.NoteXRefs, n.InlineNotes
			},
		},
		{
			name:  "family NOTE",
			lines: "0 @F1@ FAM\n1 NOTE @VOID@\n",
			get: func(d *gedcom.Document) ([]string, []string) {
				f := d.GetFamily("@F1@")
				return f.NoteXRefs, f.InlineNotes
			},
		},
		{
			name:  "media SNOTE",
			lines: "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n1 SNOTE @VOID@\n",
			get: func(d *gedcom.Document) ([]string, []string) {
				m := d.GetMediaObject("@O1@")
				return m.SharedNoteXRefs, m.InlineNotes
			},
		},
		{
			// 5.5.1 does not reserve @VOID@: it is an ordinary identifier,
			// so the payload is a pointer (to a record named @VOID@), not text.
			name:    "5.5.1 individual NOTE",
			version: "5.5.1",
			lines:   "0 @I1@ INDI\n1 NOTE @VOID@\n",
			get: func(d *gedcom.Document) ([]string, []string) {
				i := d.GetIndividual("@I1@")
				return i.NoteXRefs, i.InlineNotes
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version := tt.version
			if version == "" {
				version = "7.0"
			}
			input := "0 HEAD\n1 GEDC\n2 VERS " + version + "\n" + tt.lines + "0 TRLR\n"
			doc, err := Decode(strings.NewReader(input))
			if err != nil {
				t.Fatalf("Decode failed: %v", err)
			}
			xrefs, inline := tt.get(doc)
			if !slices.Equal(xrefs, []string{"@VOID@"}) || len(inline) != 0 {
				t.Errorf("pointers = %q, inline = %q; want [@VOID@] and none", xrefs, inline)
			}
		})
	}
}
