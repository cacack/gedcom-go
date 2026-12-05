package encoder

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// stringPayloadTagsInputs carry an extension subtag under each substructure
// a typed structure holds as a string: a name's TYPE, a family link's PEDI
// and STAT, an association's ROLE (RELA in 5.5.1), an event's and an
// attribute's DATE, AGE and SDATE, an ADOP event's FAMC and its ADOP, a family
// event's and attribute's HUSB and WIFE and their AGE, an ordinance's DATE,
// STAT and STAT.DATE, a citation's DATA.DATE and EVEN.ROLE, CHAN.DATE, a
// file's MEDI (FORM.TYPE in a 5.5.1 media record) and a source's TITL, AUTH
// and PUBL. Each is in the order the entity writer writes it.
var stringPayloadTagsInputs = []string{
	"0 HEAD\n1 GEDC\n2 VERS 7.0\n" +
		"0 @I1@ INDI\n" +
		"1 NAME Ann /Example/\n2 GIVN Ann\n2 SURN Example\n2 TYPE OTHER\n3 PHRASE Pen name\n3 _XTY t\n4 _SUB y\n" +
		"1 BIRT\n2 DATE 1 JAN 2000\n3 TIME 12:00\n3 _XDT d\n2 AGE 0y\n3 _XAG a\n2 SDATE 2000\n3 _XSD s\n" +
		"2 ASSO @I2@\n3 ROLE FRIEND\n4 _XRO r\n" +
		"2 SOUR @S1@\n3 DATA\n4 DATE 1 JAN 1900\n5 _XCD c\n3 EVEN BIRT\n4 ROLE CHIL\n5 _XER e\n" +
		"1 ADOP\n2 FAMC @F1@\n3 ADOP BOTH\n4 _XAB b\n3 _XFC f\n" +
		"1 NCHI 2\n2 DATE 2000\n3 _XDT n\n" +
		"1 BAPL\n2 DATE 1 JAN 2010\n3 _XOD o\n2 STAT COMPLETED\n3 DATE 2 JAN 2010\n4 _XSD d\n3 _XST s\n" +
		"1 FAMC @F1@\n2 PEDI BIRTH\n3 _XPE p\n2 STAT PROVEN\n3 _XST s\n" +
		"1 CHAN\n2 DATE 1 JAN 2020\n3 _XCH h\n" +
		"0 @I2@ INDI\n" +
		"0 @F1@ FAM\n" +
		"1 MARR\n2 HUSB\n3 AGE 30y\n4 _XHA a\n3 _XHU h\n2 WIFE\n3 AGE 28y\n4 _XWA a\n3 _XWI w\n" +
		"1 NCHI 2\n2 HUSB\n3 AGE 40y\n4 _XHA b\n3 _XHU i\n" +
		"0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n3 MEDI PHOTO\n4 _XME m\n" +
		"0 @S1@ SOUR\n1 TITL Census\n2 _XTI t\n1 AUTH Clerk\n2 _XAU a\n1 PUBL Office\n2 _XPU p\n" +
		"0 TRLR\n",
	"0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
		"0 @I1@ INDI\n" +
		"1 BIRT\n2 DATE 1 JAN 2000\n3 _XDT d\n2 ASSO @I2@\n3 RELA Friend\n4 _XRO r\n" +
		"1 ADOP\n2 FAMC @F1@\n3 ADOP BOTH\n4 _XAB b\n3 _XFC f\n" +
		"1 SLGC\n2 STAT COMPLETED\n3 DATE 2 JAN 2010\n4 _XSD d\n3 _XST s\n2 FAMC @F1@\n" +
		"0 @I2@ INDI\n" +
		"0 @F1@ FAM\n1 MARR\n2 HUSB\n3 AGE 30y\n4 _XHA a\n3 _XHU h\n" +
		"0 @O1@ OBJE\n1 FILE b.png\n2 FORM png\n3 TYPE photo\n4 _XME m\n2 TITL B\n" +
		"0 @S1@ SOUR\n1 TITL Census\n2 CONT of 1900\n2 _XTI t\n1 AUTH Clerk\n2 _XAU a\n1 PUBL Office\n2 _XPU p\n" +
		"0 TRLR\n",
}

// TestStringPayloadTagsRoundTrip checks that extension subtags under the
// substructures held as strings survive decode, typed encode (every
// Record.Tags cleared) and decode, line for line.
// Ref: Issue #1110
func TestStringPayloadTagsRoundTrip(t *testing.T) {
	for _, in := range stringPayloadTagsInputs {
		doc, err := decoder.Decode(strings.NewReader(in))
		if err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		for _, rec := range doc.Records {
			rec.Tags = nil
		}
		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode() error = %v", err)
		}
		out := buf.String()
		if start := strings.Index(in, "0 @I1@ INDI\n"); !strings.HasSuffix(out, in[start:]) {
			t.Errorf("records not written line for line from the entity\ngot:\n%s\nwant suffix:\n%s", out, in[start:])
		}
	}
}

// TestStringPayloadTagsWrittenOnlyBeneathTheirLine checks that the holders
// write only their level-1 extension blocks, and nothing when the line they
// belong beneath is not written: an empty payload, a spouse age on an
// individual's event, a FAMC on an event that takes none, a STAT.DATE in 5.5
// output.
// Ref: Issue #1110
func TestStringPayloadTagsWrittenOnlyBeneathTheirLine(t *testing.T) {
	keep := func(name string) []*gedcom.Tag {
		return []*gedcom.Tag{{Level: 1, Tag: "DATE", Value: "ignored"}, {Level: 1, Tag: "_KEEP", Value: name}}
	}
	orphan := func(name string) []*gedcom.Tag { return []*gedcom.Tag{{Level: 1, Tag: "_ORPHAN", Value: name}} }
	indi := &gedcom.Individual{
		XRef:  "@I1@",
		Names: []*gedcom.PersonalName{{Full: "Ann /Example/", Type: "BIRTH", TypeTags: keep("type")}},
		Events: []*gedcom.Event{
			{Type: gedcom.EventBirth, Date: "2000", DateTags: keep("date"), AgeTags: orphan("age"),
				SortDateTags: orphan("sdate"), HusbandTags: orphan("husb"), HusbandAge: "30y",
				FamilyXRefTags: orphan("famc")},
			{Type: gedcom.EventDeath, FamilyXRef: "@F1@", FamilyXRefTags: orphan("death famc")},
			{Type: gedcom.EventAdoption, FamilyXRef: "@F1@", FamilyXRefTags: keep("famc"),
				AdoptedByTags: orphan("adop")},
		},
		ChildInFamilies: []gedcom.FamilyLink{{FamilyXRef: "@F1@", PedigreeTags: orphan("pedi"),
			Status: "PROVEN", StatusTags: keep("stat")}},
		LDSOrdinances: []*gedcom.LDSOrdinance{{Type: gedcom.LDSBaptism, DateTags: orphan("ord date"),
			Status: "COMPLETED", StatusDate: "1 JAN 2010", StatusTags: keep("ord stat"),
			StatusDateTags: orphan("5.5 stat date")}},
		ChangeDate: &gedcom.ChangeDate{DateTags: orphan("chan date")},
	}
	doc := &gedcom.Document{
		Header:  &gedcom.Header{Version: gedcom.Version55},
		Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: indi}},
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"\n2 TYPE BIRTH\n3 _KEEP type\n",
		"\n2 DATE 2000\n3 _KEEP date\n",
		"\n2 FAMC @F1@\n3 _KEEP famc\n",
		"\n2 STAT COMPLETED\n3 _KEEP ord stat\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	for _, absent := range []string{"ignored", "_ORPHAN"} {
		if strings.Contains(out, absent) {
			t.Errorf("output writes %q\n%s", absent, out)
		}
	}
}

// TestSyncTagsKeepsStringPayloadTags checks that editing the payload beside
// each extension and running SyncTags keeps every extension once.
// Ref: Issue #1110
func TestSyncTagsKeepsStringPayloadTags(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader(stringPayloadTagsInputs[0]))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	indi := doc.GetIndividual("@I1@")
	indi.Events[0].Date = "2 JAN 2000"
	indi.ChildInFamilies[0].Pedigree = "ADOPTED"
	indi.ChangeDate.Date = "2 JAN 2020"
	doc.GetFamily("@F1@").Events[0].HusbandAge = "31y"
	doc.GetSource("@S1@").Title = "Census 1900"
	if err := SyncTags(doc); err != nil {
		t.Fatalf("SyncTags() error = %v", err)
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"\n2 DATE 2 JAN 2000\n3 TIME 12:00\n3 _XDT d\n",
		"\n2 PEDI ADOPTED\n3 _XPE p\n",
		"\n2 DATE 2 JAN 2020\n3 _XCH h\n",
		"\n2 HUSB\n3 AGE 31y\n4 _XHA a\n3 _XHU h\n",
		"\n1 TITL Census 1900\n2 _XTI t\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	for tag, n := range map[string]int{"_XDT": 2, "_XPE": 1, "_XCH": 1, "_XHA": 2, "_XHU": 2, "_XTI": 1} {
		if got := strings.Count(out, tag); got != n {
			t.Errorf("%s written %d times, want %d\n%s", tag, got, n, out)
		}
	}
}
