package decoder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// stripTags drops what decoding adds beyond level, tag and value (line
// numbers), so tests can compare Tags by content.
func stripTags(tags []*gedcom.Tag) []gedcom.Tag {
	out := make([]gedcom.Tag, len(tags))
	for i, tag := range tags {
		out[i] = gedcom.Tag{Level: tag.Level, Tag: tag.Tag, Value: tag.Value}
	}
	return out
}

// TestEventAttributeChildExtensionTags checks, in 5.5.1 and 7.0, that the
// extension subtags under an individual's event and attribute, a family's
// event, and a family CHIL reach Event.Tags, Attribute.Tags and
// Family.ChildExtensions with their subordinates, at levels relative to the
// owning line; that typed extensions (_UID, _FREL, _MREL) stay out; and that
// no unknown-tag diagnostic is raised.
// Ref: Issue #1009
func TestEventAttributeChildExtensionTags(t *testing.T) {
	for _, vers := range []string{"5.5.1", "7.0"} {
		t.Run(vers, func(t *testing.T) {
			input := "0 HEAD\n1 GEDC\n2 VERS " + vers + "\n" +
				"0 @I1@ INDI\n" +
				"1 BIRT\n2 DATE 1850\n2 _XYZ value\n3 _SUB x\n2 _UID 1234\n" +
				"1 OCCU Farmer\n2 _XYZ attr\n2 PLAC Here\n" +
				"0 @I2@ INDI\n0 @I3@ INDI\n" +
				"0 @F1@ FAM\n" +
				"1 CHIL @I2@\n2 _FREL Natural\n2 _XYZ child\n3 _SUB y\n2 _MREL Adopted\n" +
				"1 CHIL @I3@\n2 _FREL Natural\n" +
				"1 MARR\n2 _XYZ fam\n" +
				"0 TRLR\n"
			result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
			if err != nil {
				t.Fatalf("DecodeWithDiagnostics() error = %v", err)
			}
			for _, d := range result.Diagnostics {
				if d.Code == CodeUnknownTag {
					t.Errorf("unexpected diagnostic on line %d: %s", d.Line, d.Message)
				}
			}
			doc := result.Document

			indi := doc.GetIndividual("@I1@")
			if indi == nil || len(indi.Events) != 1 || len(indi.Attributes) != 1 {
				t.Fatalf("unexpected individual: %+v", indi)
			}
			birth := indi.Events[0]
			want := []gedcom.Tag{{Level: 1, Tag: "_XYZ", Value: "value"}, {Level: 2, Tag: "_SUB", Value: "x"}}
			if got := stripTags(birth.Tags); !reflect.DeepEqual(got, want) {
				t.Errorf("BIRT Tags = %+v, want %+v", got, want)
			}
			if birth.Date != "1850" || !reflect.DeepEqual(birth.UIDs, []string{"1234"}) {
				t.Errorf("BIRT Date = %q, UIDs = %v", birth.Date, birth.UIDs)
			}
			occu := indi.Attributes[0]
			if got, want := stripTags(occu.Tags), []gedcom.Tag{{Level: 1, Tag: "_XYZ", Value: "attr"}}; !reflect.DeepEqual(got, want) {
				t.Errorf("OCCU Tags = %+v, want %+v", got, want)
			}
			if occu.PlaceName() != "Here" {
				t.Errorf("OCCU place = %q, want Here", occu.PlaceName())
			}

			fam := doc.GetFamily("@F1@")
			if fam == nil || len(fam.Events) != 1 {
				t.Fatalf("unexpected family: %+v", fam)
			}
			if got, want := stripTags(fam.Events[0].Tags), []gedcom.Tag{{Level: 1, Tag: "_XYZ", Value: "fam"}}; !reflect.DeepEqual(got, want) {
				t.Errorf("MARR Tags = %+v, want %+v", got, want)
			}
			if len(fam.ChildLinks) != 2 {
				t.Errorf("ChildLinks = %+v, want 2", fam.ChildLinks)
			}
			if len(fam.ChildExtensions) != 1 || fam.ChildExtensions[0].XRef != "@I2@" {
				t.Fatalf("ChildExtensions = %+v, want one for @I2@", fam.ChildExtensions)
			}
			want = []gedcom.Tag{{Level: 1, Tag: "_XYZ", Value: "child"}, {Level: 2, Tag: "_SUB", Value: "y"}}
			if got := stripTags(fam.ChildExtensions[0].Tags); !reflect.DeepEqual(got, want) {
				t.Errorf("ChildExtensions[0].Tags = %+v, want %+v", got, want)
			}
		})
	}
}

// TestEventExtensionTagsAreCopies checks that Event.Tags holds copies, so
// editing one leaves Record.Tags as decoded.
// Ref: Issue #1009
func TestEventExtensionTagsAreCopies(t *testing.T) {
	input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n1 BIRT\n2 _XYZ value\n0 TRLR\n"
	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	doc.GetIndividual("@I1@").Events[0].Tags[0].Value = "edited"
	for _, rec := range doc.Records {
		for _, tag := range rec.Tags {
			if tag.Tag == "_XYZ" && tag.Value != "value" {
				t.Errorf("Record.Tags _XYZ = %q, want value", tag.Value)
			}
		}
	}
}
