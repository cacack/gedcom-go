package encoder

import (
	"reflect"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestPaddedPointerShapedTextRoundTrip covers text that is a pointer once
// trimmed, which the decoder does before its pointer test (#426): written
// for 5.5.1 it reads back as the same inline note, whitespace and all
// (#1022). The 7.0 rule doubles only a leading "@", so it has no escape for
// " @I1@ "; TestPaddedPointerShapedText70 pins that open half.
func TestPaddedPointerShapedTextRoundTrip(t *testing.T) {
	for _, note := range []string{" @I1@ ", "@#DJULIAN@\t", "@I1@\t"} {
		t.Run(note, func(t *testing.T) {
			doc := &gedcom.Document{Records: []*gedcom.Record{{
				XRef:   "@I1@",
				Type:   gedcom.RecordTypeIndividual,
				Entity: &gedcom.Individual{XRef: "@I1@", InlineNotes: []string{note}},
			}}}
			out, got := encodeDecode(t, doc, gedcom.Version551)
			indi := got.GetIndividual("@I1@")
			if !reflect.DeepEqual(indi.InlineNotes, []string{note}) || len(indi.NoteXRefs) != 0 {
				t.Errorf("InlineNotes = %q, NoteXRefs = %q, want [%q] and none\n%s",
					indi.InlineNotes, indi.NoteXRefs, note, out)
			}
		})
	}
}

// TestPaddedPointerShapedText70 pins the open half of #1022, listed under
// Known Limitations in docs/governance/policies/compatibility.md: written for
// 7.0, inline note text " @I1@ " has no escape, so it reads back as a link to
// @I1@. Fixing it means narrowing the decoder's padded-pointer reading
// (#426), which changes how such input decodes; when that lands this test
// should flip to the round trip above.
func TestPaddedPointerShapedText70(t *testing.T) {
	doc := &gedcom.Document{Records: []*gedcom.Record{{
		XRef:   "@I1@",
		Type:   gedcom.RecordTypeIndividual,
		Entity: &gedcom.Individual{XRef: "@I1@", InlineNotes: []string{" @I1@ "}},
	}}}
	out, got := encodeDecode(t, doc, gedcom.Version70)
	indi := got.GetIndividual("@I1@")
	if len(indi.InlineNotes) != 0 || !reflect.DeepEqual(indi.NoteXRefs, []string{"@I1@"}) {
		t.Errorf("InlineNotes = %q, NoteXRefs = %q, want none and [\"@I1@\"] (known limitation)\n%s",
			indi.InlineNotes, indi.NoteXRefs, out)
	}
}
