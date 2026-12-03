package encoder

import (
	"reflect"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestPaddedPointerShapedTextRoundTrip covers text that is a pointer once
// trimmed, which the decoder does before its pointer test (#426): written
// for 5.5.1 or 7.0 it reads back as the same inline note, whitespace and all
// (#1022). 5.5.1 escapes it; 7.0, whose rule doubles only a leading "@",
// relies on the decoder reading a 7.0 NOTE with leading padding as text.
func TestPaddedPointerShapedTextRoundTrip(t *testing.T) {
	cases := []struct {
		version gedcom.Version
		note    string
	}{
		{gedcom.Version551, " @I1@ "},
		{gedcom.Version551, "@#DJULIAN@\t"},
		{gedcom.Version551, "@I1@\t"},
		{gedcom.Version70, " @I1@ "},
		{gedcom.Version70, "\t@I1@"},
		{gedcom.Version70, "@I1@\t"},
	}
	for _, tc := range cases {
		t.Run(string(tc.version)+"/"+tc.note, func(t *testing.T) {
			doc := &gedcom.Document{Records: []*gedcom.Record{{
				XRef:   "@I1@",
				Type:   gedcom.RecordTypeIndividual,
				Entity: &gedcom.Individual{XRef: "@I1@", InlineNotes: []string{tc.note}},
			}}}
			out, got := encodeDecode(t, doc, tc.version)
			indi := got.GetIndividual("@I1@")
			if !reflect.DeepEqual(indi.InlineNotes, []string{tc.note}) || len(indi.NoteXRefs) != 0 {
				t.Errorf("InlineNotes = %q, NoteXRefs = %q, want [%q] and none\n%s",
					indi.InlineNotes, indi.NoteXRefs, tc.note, out)
			}
		})
	}
}
