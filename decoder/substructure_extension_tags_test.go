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

// TestSubstructureTags checks that the extension subtags of a name, a family
// link, an association, a place, an inline note, a media link and its file,
// an ordinance, CHAN and CREA, a media record's FILE, a source record's DATA
// and REPO reach the substructure's Tags, and those of a family's HUSB and
// WIFE and a FILE's FORM reach HusbandTags, WifeTags and FormTags, with their subordinates at levels
// relative to it, that a typed extension (_MARNM) stays out of them, and that
// no unknown-tag diagnostic is raised.
// Ref: Issue #1105
func TestSubstructureTags(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @I1@ INDI
1 NAME Ann /Example/
2 _MARNM Smith
2 _XNM n
3 _SUB y
1 BIRT
2 PLAC Town
3 _XPL p
2 ASSO @I2@
3 RELA Friend
3 _XAS a
1 FAMC @F1@
2 _XFC c
1 FAMS @F1@
2 _XFS s
1 NOTE Inline
2 _XNT t
1 OBJE
2 FILE a.jpg
3 FORM jpg
3 _XFI f
2 _XOB o
1 BAPL
2 TEMP LOGAN
2 _XOR r
1 CHAN
2 DATE 1 JAN 2020
2 _XCH h
0 @I2@ INDI
0 @F1@ FAM
1 HUSB @I1@
2 _PREF Y
1 WIFE @I2@
2 _PREF N
1 CHIL @I1@
0 @O1@ OBJE
1 FILE b.jpg
2 FORM jpg
3 TYPE photo
3 _MTYPE portrait
3 _SIZE 423904
2 _XFI g
0 @S1@ SOUR
1 DATA
2 AGNC Agency
2 _XDA d
1 REPO @R1@
2 CALN 123
2 _XRP r
0 @R1@ REPO
1 NAME Archive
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

	indi := doc.GetIndividual("@I1@")
	if len(indi.InlineNoteDetails) != 1 || indi.InlineNoteDetails[0] == nil {
		t.Fatalf("InlineNoteDetails = %+v, want one detail holding the NOTE's extension", indi.InlineNoteDetails)
	}
	birth := indi.Events[0]
	src := doc.GetSource("@S1@")
	for _, c := range []struct {
		name string
		got  []*gedcom.Tag
		want []gedcom.Tag
	}{
		{"PersonalName.Tags", indi.Names[0].Tags,
			[]gedcom.Tag{{Level: 1, Tag: "_XNM", Value: "n"}, {Level: 2, Tag: "_SUB", Value: "y"}}},
		{"PlaceDetail.Tags", birth.PlaceDetail.Tags, one("_XPL", "p")},
		{"Association.Tags", birth.Associations[0].Tags, one("_XAS", "a")},
		{"ChildInFamilies[0].Tags", indi.ChildInFamilies[0].Tags, one("_XFC", "c")},
		{"SpouseInFamilies[0].Tags", indi.SpouseInFamilies[0].Tags, one("_XFS", "s")},
		{"InlineNoteDetail.Tags", indi.InlineNoteDetails[0].Tags, one("_XNT", "t")},
		{"MediaLink.Tags", indi.Media[0].Tags, one("_XOB", "o")},
		{"MediaLink.Files[0].Tags", indi.Media[0].Files[0].Tags, one("_XFI", "f")},
		{"LDSOrdinance.Tags", indi.LDSOrdinances[0].Tags, one("_XOR", "r")},
		{"ChangeDate.Tags", indi.ChangeDate.Tags, one("_XCH", "h")},
		{"MediaObject.Files[0].Tags", doc.GetMediaObject("@O1@").Files[0].Tags, one("_XFI", "g")},
		{"MediaFile.FormTags", doc.GetMediaObject("@O1@").Files[0].FormTags,
			[]gedcom.Tag{{Level: 1, Tag: "_MTYPE", Value: "portrait"}, {Level: 1, Tag: "_SIZE", Value: "423904"}}},
		{"Family.HusbandTags", doc.GetFamily("@F1@").HusbandTags, one("_PREF", "Y")},
		{"Family.WifeTags", doc.GetFamily("@F1@").WifeTags, one("_PREF", "N")},
		{"SourceData.Tags", src.Data.Tags, one("_XDA", "d")},
		{"SourceRepositoryLink.Tags", src.RepositoryLinks[0].Tags, one("_XRP", "r")},
	} {
		if got := strip(c.got); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %+v, want %+v", c.name, got, c.want)
		}
	}
	if name := indi.Names[0]; name.MarriedName != "Smith" {
		t.Errorf("MarriedName = %q, want Smith", name.MarriedName)
	}
	if len(birth.Tags) != 0 {
		t.Errorf("Event.Tags = %+v, want none (PLAC's and ASSO's lines stay with them)", birth.Tags)
	}
}
