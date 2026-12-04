package decoder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestSubstructureExtensionTags checks that extension subtags under a
// citation's EVEN, a TEXT and an ADDR reach the field that holds them, with
// their subordinates at levels relative to their parent, that the typed
// fields beside them decode as before, and that no unknown-tag diagnostic is
// raised.
// Ref: Issue #1081
func TestSubstructureExtensionTags(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @I1@ INDI
1 BIRT
2 ADDR Main St
3 CITY Town
3 _XAD x
4 _SUB y
2 SOUR @S1@
3 DATA
4 TEXT First
4 TEXT Second
5 _XTX x
3 EVEN BIRT
4 ROLE CHIL
4 _XEV x
5 _SUB y
1 OCCU Clerk
2 ADDR Elm St
3 _XAD z
0 @S1@ SOUR
1 TEXT Abstract
2 _XTX s
0 @R1@ REPO
1 NAME Archive
1 ADDR Archive Rd
2 _XAD r
0 @U1@ SUBM
1 NAME Me
1 ADDR Home
2 _XAD u
0 TRLR
`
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

	strip := func(tags []*gedcom.Tag) []gedcom.Tag {
		out := make([]gedcom.Tag, len(tags))
		for i, tag := range tags {
			out[i] = gedcom.Tag{Level: tag.Level, Tag: tag.Tag, Value: tag.Value}
		}
		return out
	}
	one := func(tag, value string) []gedcom.Tag { return []gedcom.Tag{{Level: 1, Tag: tag, Value: value}} }
	withSub := func(tag string) []gedcom.Tag {
		return []gedcom.Tag{{Level: 1, Tag: tag, Value: "x"}, {Level: 2, Tag: "_SUB", Value: "y"}}
	}

	indi := doc.GetIndividual("@I1@")
	birth, occu := indi.Events[0], indi.Attributes[0]
	cite := birth.SourceCitations[0]
	for _, c := range []struct {
		name string
		got  []*gedcom.Tag
		want []gedcom.Tag
	}{
		{"Event.AddressTags", birth.AddressTags, withSub("_XAD")},
		{"Attribute.AddressTags", occu.AddressTags, one("_XAD", "z")},
		{"SourceCitation.EventTags", cite.EventTags, withSub("_XEV")},
		{"Source.TextTags", doc.GetSource("@S1@").TextTags, one("_XTX", "s")},
		{"Repository.AddressTags", doc.GetRepository("@R1@").AddressTags, one("_XAD", "r")},
		{"Submitter.AddressTags", doc.GetSubmitter("@U1@").AddressTags, one("_XAD", "u")},
	} {
		if got := strip(c.got); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %+v, want %+v", c.name, got, c.want)
		}
	}

	if birth.Address == nil || birth.Address.City != "Town" || birth.Address.Full != "Main St" {
		t.Errorf("Event.Address = %+v", birth.Address)
	}
	if cite.Event == nil || *cite.Event != (gedcom.SourceCitationEvent{Type: "BIRT", Role: "CHIL"}) {
		t.Errorf("SourceCitation.Event = %+v", cite.Event)
	}
	if len(cite.Tags) != 0 {
		t.Errorf("SourceCitation.Tags = %+v, want none (EVEN's lines stay under EVEN)", cite.Tags)
	}
	data := cite.Data
	if len(data.Text) != 2 || len(data.TextTags) != 2 || data.TextTags[0] != nil {
		t.Fatalf("Data.Text = %+v, TextTags = %+v; want two passages, the first with no tags", data.Text, data.TextTags)
	}
	if got := strip(data.TextTags[1]); !reflect.DeepEqual(got, one("_XTX", "x")) {
		t.Errorf("Data.TextTags[1] = %+v", got)
	}
	if len(data.Tags) != 0 {
		t.Errorf("Data.Tags = %+v, want none (TEXT's lines stay under TEXT)", data.Tags)
	}
}
