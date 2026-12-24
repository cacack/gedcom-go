package integration

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	gedcomgo "github.com/cacack/gedcom-go/v3"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// familyOnlyEventTags are the family event tags no version allows on an INDI.
// parseIndividual and parseFamily each list them; every one is exercised on
// both below, so a tag added to one list and not the other fails here.
var familyOnlyEventTags = []string{"MARR", "DIV", "ENGA", "ANUL", "MARB", "MARC", "MARL", "MARS", "DIVF"}

// Issue #1020: a family event written on an INDI (Ancestry's "1 MARR") is
// reported as MISPLACED_TAG, but typed into Individual.Events, so its date
// and place survive a typed rewrite.
func TestMisplacedFamilyEventOnIndividual(t *testing.T) {
	type testCase struct {
		version string
		tag     string
	}
	var tests []testCase
	for _, v := range []string{"5.5", "5.5.1", "7.0"} {
		for _, tag := range familyOnlyEventTags {
			tests = append(tests, testCase{v, tag})
		}
	}
	for _, tt := range tests {
		t.Run(tt.version+"/"+tt.tag, func(t *testing.T) {
			input := fmt.Sprintf("0 HEAD\n1 GEDC\n2 VERS %s\n0 @I1@ INDI\n1 %s\n2 DATE 1900\n2 PLAC Boston\n0 TRLR\n",
				tt.version, tt.tag)

			res, err := gedcomgo.DecodeWithDiagnostics(strings.NewReader(input))
			if err != nil {
				t.Fatalf("DecodeWithDiagnostics: %v", err)
			}
			var misplaced []string
			for _, d := range res.Diagnostics {
				switch d.Code {
				case decoder.CodeMisplacedTag:
					misplaced = append(misplaced, fmt.Sprintf("%d %s", d.Line, d.Message))
				case decoder.CodeUnknownTag:
					t.Errorf("unexpected UNKNOWN_TAG at line %d: %s", d.Line, d.Message)
				}
			}
			// The family event is line 5 of input: HEAD, GEDC, VERS, INDI, then it.
			want := fmt.Sprintf("5 %s is not allowed under INDI", tt.tag)
			if len(misplaced) != 1 || misplaced[0] != want {
				t.Errorf("MISPLACED_TAG = %q, want [%q]", misplaced, want)
			}
			checkEvent(t, "decoded", res.Document, tt.tag)

			for _, rec := range res.Document.Records {
				rec.Tags = nil
			}
			var buf bytes.Buffer
			if err := gedcomgo.Encode(&buf, res.Document); err != nil {
				t.Fatalf("Encode: %v", err)
			}
			again, err := gedcomgo.Decode(&buf)
			if err != nil {
				t.Fatalf("Decode of typed rewrite: %v", err)
			}
			checkEvent(t, "after typed rewrite", again, tt.tag)
		})
	}
}

// TestFamilyOnlyEventTagsTypeOnFamily pins the other half of the parity:
// each tag familyOnlyEventTags lists is also typed into Family.Events.
func TestFamilyOnlyEventTagsTypeOnFamily(t *testing.T) {
	for _, tag := range familyOnlyEventTags {
		input := fmt.Sprintf("0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @F1@ FAM\n1 %s\n2 DATE 1900\n0 TRLR\n", tag)
		doc, err := gedcomgo.Decode(strings.NewReader(input))
		if err != nil {
			t.Fatalf("%s: Decode: %v", tag, err)
		}
		fam := doc.GetFamily("@F1@")
		if fam == nil || len(fam.Events) != 1 || string(fam.Events[0].Type) != tag {
			t.Errorf("%s: family events = %+v, want one %s", tag, fam, tag)
		}
	}
}

// checkEvent requires @I1@ to hold exactly one event, of type tag, dated 1900
// at Boston.
func checkEvent(t *testing.T, stage string, doc *gedcom.Document, tag string) {
	t.Helper()
	ind := doc.GetIndividual("@I1@")
	if ind == nil {
		t.Fatalf("%s: @I1@ missing", stage)
	}
	if len(ind.Events) != 1 {
		t.Fatalf("%s: Events = %d, want 1", stage, len(ind.Events))
	}
	e := ind.Events[0]
	if string(e.Type) != tag || e.Date != "1900" || e.PlaceDetail == nil || e.PlaceDetail.Name != "Boston" {
		t.Errorf("%s: event = %s %q at %+v, want %s 1900 at Boston", stage, e.Type, e.Date, e.PlaceDetail, tag)
	}
}
