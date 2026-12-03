package encoder

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestConcWhitespaceRoundTrips checks that a 5.5.1 value whose text past the
// CONC cut is only whitespace reads back byte for byte: the cut moves back
// so no CONC line holds whitespace alone, which a reader sees as no value
// at all (#1023).
func TestConcWhitespaceRoundTrips(t *testing.T) {
	for _, tail := range []string{"\t", "\t ", " \t", " "} {
		t.Run(strings.ReplaceAll(tail, "\t", `\t`), func(t *testing.T) {
			note := strings.Repeat("a", 248) + tail
			doc := &gedcom.Document{
				Header: &gedcom.Header{Version: gedcom.Version551},
				Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual,
					Entity: &gedcom.Individual{XRef: "@I1@", InlineNotes: []string{note}}}},
			}
			out := encodeToString(t, doc)
			if !strings.Contains(out, "2 CONC ") {
				t.Fatalf("value was not split:\n%q", out)
			}
			got := decodeGEDCOM(t, out).GetIndividual("@I1@").InlineNotes
			if len(got) != 1 || got[0] != note {
				t.Errorf("InlineNotes after a round trip = %q, want [%q]\n%q", got, note, out)
			}
		})
	}
}
