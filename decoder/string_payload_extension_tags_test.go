package decoder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestStringPayloadTags checks that the extension subtags of each
// substructure a typed structure holds as a string reach the Tags field
// beside it, with their subordinates at levels relative to that line, that
// the typed payloads decode as before, that the owner's own Tags stay empty,
// and that no unknown-tag diagnostic is raised.
// Ref: Issue #1110
func TestStringPayloadTags(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME Ann /Example/
2 TYPE OTHER
3 PHRASE Pen name
3 _XTY t
4 _SUB y
1 BIRT
2 DATE 1 JAN 2000
3 TIME 12:00
3 _XDT d
2 AGE 0y
3 _XAG a
2 SDATE 2000
3 _XSD s
2 ASSO @I2@
3 ROLE FRIEND
4 _XRO r
2 SOUR @S1@
3 DATA
4 DATE 1 JAN 1900
5 _XCD c
3 EVEN BIRT
4 ROLE CHIL
5 _XER e
1 ADOP
2 FAMC @F1@
3 ADOP BOTH
4 _XAB b
3 _XFC f
1 NCHI 2
2 DATE 2000
3 _XDT n
1 BAPL
2 DATE 1 JAN 2010
3 _XOD o
2 STAT COMPLETED
3 DATE 2 JAN 2010
4 _XSD d
3 _XST s
1 FAMC @F1@
2 PEDI BIRTH
3 _XPE p
2 STAT PROVEN
3 _XST s
1 CHAN
2 DATE 1 JAN 2020
3 _XCH h
0 @I2@ INDI
0 @F1@ FAM
1 MARR
2 HUSB
3 AGE 30y
4 _XHA a
3 _XHU h
2 WIFE
3 AGE 28y
4 _XWA a
3 _XWI w
1 NCHI 2
2 HUSB
3 AGE 40y
4 _XHA b
3 _XHU i
1 NO DIV
2 DATE FROM 2000 TO 2010
3 _XND n
0 @O1@ OBJE
1 FILE a.jpg
2 FORM image/jpeg
3 MEDI PHOTO
4 _XME m
0 @S1@ SOUR
1 TITL Census
2 _XTI t
1 AUTH Clerk
2 _XAU a
1 PUBL Office
2 _XPU p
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
	birth, adop, nchi := indi.Events[0], indi.Events[1], indi.Attributes[0]
	cite := birth.SourceCitations[0]
	ord := indi.LDSOrdinances[0]
	fam := doc.GetFamily("@F1@")
	marr, noDiv, famNchi := fam.Events[0], fam.Events[1], fam.Attributes[0]
	src := doc.GetSource("@S1@")
	for _, c := range []struct {
		name string
		got  []*gedcom.Tag
		want []gedcom.Tag
	}{
		{"PersonalName.TypeTags", indi.Names[0].TypeTags,
			[]gedcom.Tag{{Level: 1, Tag: "_XTY", Value: "t"}, {Level: 2, Tag: "_SUB", Value: "y"}}},
		{"Event.DateTags", birth.DateTags, one("_XDT", "d")},
		{"Event.AgeTags", birth.AgeTags, one("_XAG", "a")},
		{"Event.SortDateTags", birth.SortDateTags, one("_XSD", "s")},
		{"Association.RoleTags", birth.Associations[0].RoleTags, one("_XRO", "r")},
		{"SourceCitationData.DateTags", cite.Data.DateTags, one("_XCD", "c")},
		{"SourceCitation.EventRoleTags", cite.EventRoleTags, one("_XER", "e")},
		{"Event.FamilyXRefTags", adop.FamilyXRefTags, one("_XFC", "f")},
		{"Event.AdoptedByTags", adop.AdoptedByTags, one("_XAB", "b")},
		{"Attribute.DateTags", nchi.DateTags, one("_XDT", "n")},
		{"LDSOrdinance.DateTags", ord.DateTags, one("_XOD", "o")},
		{"LDSOrdinance.StatusTags", ord.StatusTags, one("_XST", "s")},
		{"LDSOrdinance.StatusDateTags", ord.StatusDateTags, one("_XSD", "d")},
		{"FamilyLink.PedigreeTags", indi.ChildInFamilies[0].PedigreeTags, one("_XPE", "p")},
		{"FamilyLink.StatusTags", indi.ChildInFamilies[0].StatusTags, one("_XST", "s")},
		{"ChangeDate.DateTags", indi.ChangeDate.DateTags, one("_XCH", "h")},
		{"Event.HusbandTags", marr.HusbandTags, one("_XHU", "h")},
		{"Event.HusbandAgeTags", marr.HusbandAgeTags, one("_XHA", "a")},
		{"Event.WifeTags", marr.WifeTags, one("_XWI", "w")},
		{"Event.WifeAgeTags", marr.WifeAgeTags, one("_XWA", "a")},
		{"Attribute.HusbandTags", famNchi.HusbandTags, one("_XHU", "i")},
		{"Attribute.HusbandAgeTags", famNchi.HusbandAgeTags, one("_XHA", "b")},
		{"NO Event.DateTags", noDiv.DateTags, one("_XND", "n")},
		{"MediaFile.MediaTypeTags", doc.GetMediaObject("@O1@").Files[0].MediaTypeTags, one("_XME", "m")},
		{"Source.TitleTags", src.TitleTags, one("_XTI", "t")},
		{"Source.AuthorTags", src.AuthorTags, one("_XAU", "a")},
		{"Source.PublicationTags", src.PublicationTags, one("_XPU", "p")},
	} {
		if got := strip(c.got); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %+v, want %+v", c.name, got, c.want)
		}
	}

	if birth.Date != "1 JAN 2000" || birth.DateTime != "12:00" || birth.Age != "0y" || birth.SortDate != "2000" {
		t.Errorf("birth Date, DateTime, Age, SortDate = %q, %q, %q, %q", birth.Date, birth.DateTime, birth.Age, birth.SortDate)
	}
	if adop.FamilyXRef != "@F1@" || adop.AdoptedBy != "BOTH" {
		t.Errorf("adoption FamilyXRef, AdoptedBy = %q, %q", adop.FamilyXRef, adop.AdoptedBy)
	}
	if marr.HusbandAge != "30y" || marr.WifeAge != "28y" {
		t.Errorf("marriage HusbandAge, WifeAge = %q, %q", marr.HusbandAge, marr.WifeAge)
	}
	for _, owner := range []struct {
		name string
		tags []*gedcom.Tag
	}{
		{"birth", birth.Tags}, {"adoption", adop.Tags}, {"marriage", marr.Tags}, {"name", indi.Names[0].Tags},
		{"FAMC", indi.ChildInFamilies[0].Tags}, {"ordinance", ord.Tags}, {"CHAN", indi.ChangeDate.Tags},
		{"citation", cite.Tags}, {"citation EVEN", cite.EventTags},
	} {
		if len(owner.tags) != 0 {
			t.Errorf("%s Tags = %+v, want none (the extension stays with its line)", owner.name, owner.tags)
		}
	}
}
