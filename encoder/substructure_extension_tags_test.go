package encoder

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// substructureExtensionInput carries an extension subtag, with a subordinate,
// under a citation's EVEN, under the second of two DATA.TEXT passages, under
// a source record's TEXT, and under ADDR on an event, an attribute, a
// repository and a submitter.
const substructureExtensionInput = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n" +
	"0 @I1@ INDI\n" +
	"1 BIRT\n2 ADDR Main St\n3 CITY Town\n3 _XAD x\n4 _SUB y\n" +
	"2 SOUR @S1@\n3 DATA\n4 TEXT First\n4 TEXT Second\n5 _XTX x\n" +
	"3 EVEN BIRT\n4 ROLE CHIL\n4 _XEV x\n5 _SUB y\n" +
	"1 OCCU Clerk\n2 ADDR Elm St\n3 _XAD z\n" +
	"0 @S1@ SOUR\n1 TITL Census\n1 TEXT Abstract\n2 _XTX x\n" +
	"0 @R1@ REPO\n1 NAME Archive\n1 ADDR Archive Rd\n2 _XAD r\n" +
	"0 @U1@ SUBM\n1 NAME Me\n1 ADDR Home\n2 _XAD u\n" +
	"0 TRLR\n"

// TestSubstructureExtensionTagsRoundTrip checks that extension subtags under
// a citation's EVEN, a TEXT and an ADDR survive decode, typed encode (every
// Record.Tags cleared) and decode, line for line.
// Ref: Issue #1081
func TestSubstructureExtensionTagsRoundTrip(t *testing.T) {
	in := substructureExtensionInput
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

// TestSubstructureExtensionTagsWrittenOnlyAsExtensions checks that a standard
// tag in EventTags, TextTags or AddressTags is not written, nor are they when
// their owner (Event, the passage, Address) is absent.
// Ref: Issue #1081
func TestSubstructureExtensionTagsWrittenOnlyAsExtensions(t *testing.T) {
	stray := []*gedcom.Tag{{Level: 1, Tag: "DATE", Value: "ignored"}, {Level: 1, Tag: "_KEEP", Value: "kept"}}
	indi := &gedcom.Individual{XRef: "@I1@", Events: []*gedcom.Event{{
		Type:        gedcom.EventBirth,
		AddressTags: []*gedcom.Tag{{Level: 1, Tag: "_ORPHAN", Value: "no address"}},
		SourceCitations: []*gedcom.SourceCitation{
			{SourceXRef: "@S1@", Event: &gedcom.SourceCitationEvent{Type: "BIRT"}, EventTags: stray,
				Data: &gedcom.SourceCitationData{Text: []*gedcom.SourceText{{Value: "T"}},
					TextTags: [][]*gedcom.Tag{stray, {{Level: 1, Tag: "_PAST", Value: "past the end"}}}}},
			{SourceXRef: "@S1@", EventTags: []*gedcom.Tag{{Level: 1, Tag: "_ORPHAN", Value: "no event"}}},
		},
	}}}
	doc := &gedcom.Document{
		Header:  &gedcom.Header{Version: gedcom.Version551},
		Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: indi}},
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{"\n3 EVEN BIRT\n4 _KEEP kept\n", "\n4 TEXT T\n5 _KEEP kept\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	for _, absent := range []string{"ignored", "no address", "no event", "past the end"} {
		if strings.Contains(out, absent) {
			t.Errorf("output writes %q\n%s", absent, out)
		}
	}
}

// TestSyncTagsKeepsSubstructureExtensions checks that editing a typed field
// beside each extension and running SyncTags keeps every extension once.
// Ref: Issue #1081
func TestSyncTagsKeepsSubstructureExtensions(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader(substructureExtensionInput))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	birth := doc.GetIndividual("@I1@").Events[0]
	birth.Address.City = "City"
	birth.SourceCitations[0].Event.Role = "FATH"
	birth.SourceCitations[0].Data.Text[1].Value = "Edited"
	doc.GetSource("@S1@").Text = "Abstract2"
	doc.GetRepository("@R1@").Address.Full = "Archive Way"
	if err := SyncTags(doc); err != nil {
		t.Fatalf("SyncTags() error = %v", err)
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"\n2 ADDR Main St\n3 CITY City\n3 _XAD x\n4 _SUB y\n",
		"\n4 TEXT Edited\n5 _XTX x\n",
		"\n3 EVEN BIRT\n4 ROLE FATH\n4 _XEV x\n5 _SUB y\n",
		"\n1 TEXT Abstract2\n2 _XTX x\n",
		"\n1 ADDR Archive Way\n2 _XAD r\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	for tag, n := range map[string]int{"_XAD": 4, "_XTX": 2, "_XEV": 1} {
		if got := strings.Count(out, tag); got != n {
			t.Errorf("%s written %d times, want %d\n%s", tag, got, n, out)
		}
	}
}

// substructureTagsInputs carry an extension subtag under a name, a place, an
// association, a family link of each kind, an inline note, a media link and
// a media record's FILE, an ordinance, CHAN and CREA, and a source record's
// DATA and REPO (7.0), and under a 5.5.1 inline media link and its FILE
// beside a typed _MARNM, a family's HUSB and WIFE (Legacy's _PREF) and a
// media record's FORM (Ancestry's _MTYPE and _SIZE), and under a 5.5 inline
// link's FORM and FILE. Each is in the order the entity writer writes it.
var substructureTagsInputs = []string{
	"0 HEAD\n1 GEDC\n2 VERS 7.0\n" +
		"0 @I1@ INDI\n" +
		"1 NAME Ann /Example/\n2 GIVN Ann\n2 SURN Example\n2 _XNM n\n3 _SUB y\n" +
		"1 BIRT\n2 PLAC Town\n3 _XPL p\n2 ASSO @I2@\n3 ROLE FRIEND\n3 _XAS a\n" +
		"1 BAPL\n2 TEMP LOGAN\n2 _XOR r\n" +
		"1 FAMC @F1@\n2 PEDI BIRTH\n2 _XFC c\n" +
		"1 FAMS @F1@\n2 _XFS s\n" +
		"1 NOTE Inline\n2 LANG en\n2 _XNT t\n" +
		"1 OBJE @O1@\n2 TITL Portrait\n2 _XOB o\n" +
		"1 CHAN\n2 DATE 1 JAN 2020\n2 _XCH h\n" +
		"1 CREA\n2 DATE 1 JAN 2019\n2 _XCR c\n" +
		"0 @I2@ INDI\n" +
		"0 @F1@ FAM\n1 CHIL @I1@\n" +
		"0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n2 _XFI f\n" +
		"0 @S1@ SOUR\n1 DATA\n2 AGNC Agency\n2 _XDA d\n1 REPO @R1@\n2 CALN 123\n2 _XRP r\n" +
		"0 @R1@ REPO\n1 NAME Archive\n" +
		"0 TRLR\n",
	"0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
		"0 @I1@ INDI\n" +
		"1 NAME Ann /Example/\n2 GIVN Ann\n2 SURN Example\n2 _MARNM Smith\n2 _XNM n\n" +
		"1 OBJE\n2 FILE a.jpg\n3 FORM jpg\n3 _XFI f\n2 _XOB o\n" +
		"0 @I2@ INDI\n" +
		"0 @F1@ FAM\n1 HUSB @I1@\n2 _PREF Y\n1 WIFE @I2@\n2 _PREF N\n" +
		"0 @O1@ OBJE\n1 FILE b.png\n2 FORM png\n3 TYPE photo\n3 _MTYPE portrait\n3 _SIZE 423904\n2 TITL B\n" +
		"0 TRLR\n",
	"0 HEAD\n1 GEDC\n2 VERS 5.5\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
		"0 @I1@ INDI\n1 OBJE\n2 FORM jpg\n3 _SIZE 1\n2 FILE a.jpg\n3 _XFI f\n" +
		"0 TRLR\n",
}

// TestSubstructureTagsRoundTrip checks that extension subtags under the
// substructures that hold them survive decode, typed encode (every
// Record.Tags cleared) and decode, line for line.
// Ref: Issue #1105
func TestSubstructureTagsRoundTrip(t *testing.T) {
	for _, in := range substructureTagsInputs {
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

// TestSubstructureTagsWrittenOnlyAsExtensions checks that a substructure's
// Tags write only their level-1 extension blocks, not a standard tag or a
// typed extension (a name's _MARNM, written from MarriedName).
// Ref: Issue #1105
func TestSubstructureTagsWrittenOnlyAsExtensions(t *testing.T) {
	stray := func(keep string) []*gedcom.Tag {
		return []*gedcom.Tag{{Level: 1, Tag: "DATE", Value: "ignored"}, {Level: 1, Tag: "_KEEP", Value: keep}}
	}
	indi := &gedcom.Individual{
		XRef: "@I1@",
		Names: []*gedcom.PersonalName{{Full: "Ann /Example/", MarriedName: "Smith",
			Tags: append(stray("name"), &gedcom.Tag{Level: 1, Tag: "_MARNM", Value: "duplicate"})}},
		ChildInFamilies:   []gedcom.FamilyLink{{FamilyXRef: "@F1@", Tags: stray("famc")}},
		ChangeDate:        &gedcom.ChangeDate{Date: "1 JAN 2020", Tags: stray("chan")},
		InlineNotes:       []string{"Inline"},
		InlineNoteDetails: []*gedcom.InlineNoteDetail{{Tags: stray("note")}},
	}
	doc := &gedcom.Document{
		Header:  &gedcom.Header{Version: gedcom.Version70},
		Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: indi}},
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"\n1 NAME Ann /Example/\n2 _MARNM Smith\n2 _KEEP name\n",
		"\n1 FAMC @F1@\n2 _KEEP famc\n",
		"\n1 CHAN\n2 DATE 1 JAN 2020\n2 _KEEP chan\n",
		"\n1 NOTE Inline\n2 _KEEP note\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	for _, absent := range []string{"ignored", "duplicate"} {
		if strings.Contains(out, absent) {
			t.Errorf("output writes %q\n%s", absent, out)
		}
	}
}

// TestSyncTagsKeepsSubstructureTags checks that editing a typed field beside
// each extension and running SyncTags keeps every extension once.
// Ref: Issue #1105
func TestSyncTagsKeepsSubstructureTags(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader(substructureTagsInputs[0]))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	indi := doc.GetIndividual("@I1@")
	indi.Names[0].Given = "Anne"
	indi.Events[0].PlaceDetail.Name = "City"
	indi.ChildInFamilies[0].Pedigree = "ADOPTED"
	indi.ChangeDate.Date = "2 JAN 2020"
	indi.Media[0].Title = "Likeness"
	doc.GetSource("@S1@").Data.Agency = "Office"
	if err := SyncTags(doc); err != nil {
		t.Fatalf("SyncTags() error = %v", err)
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"\n2 GIVN Anne\n2 SURN Example\n2 _XNM n\n3 _SUB y\n",
		"\n2 PLAC City\n3 _XPL p\n",
		"\n2 PEDI ADOPTED\n2 _XFC c\n",
		"\n2 DATE 2 JAN 2020\n2 _XCH h\n",
		"\n2 TITL Likeness\n2 _XOB o\n",
		"\n2 AGNC Office\n2 _XDA d\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	for _, tag := range []string{"_XNM", "_XPL", "_XFC", "_XCH", "_XOB", "_XDA", "_XAS", "_XRP", "_XFI"} {
		if got := strings.Count(out, tag); got != 1 {
			t.Errorf("%s written %d times, want 1\n%s", tag, got, out)
		}
	}
}

// TestAddressExtensionTagsRoundTrip70 checks that a documented extension
// under ADDR on an event, a repository and a submitter in a GEDCOM 7.0 file
// is decoded into AddressTags and written back under ADDR, after the typed
// lines, from the entity and after SyncTags, while an ADDR with no extension
// is written byte for byte as read.
// Ref: Issue #1102
func TestAddressExtensionTagsRoundTrip70(t *testing.T) {
	const in = "0 HEAD\n1 GEDC\n2 VERS 7.0\n1 SCHMA\n2 TAG _NAME https://example.com/_NAME\n" +
		"0 @I1@ INDI\n1 NAME John /Example/\n2 GIVN John\n2 SURN Example\n" +
		"1 RESI\n2 ADDR 1 Main St\n3 _NAME Example House\n4 _NOTE wing\n" +
		"1 BIRT\n2 ADDR 2 Elm St\n3 CITY Town\n" +
		"0 @R1@ REPO\n1 NAME Archive\n1 ADDR Archive Rd\n2 CITY Town\n2 _NAME Archive House\n" +
		"0 @U1@ SUBM\n1 NAME Me\n1 ADDR Home\n2 _NAME My House\n" +
		"0 TRLR\n"
	decode := func() *gedcom.Document {
		t.Helper()
		doc, err := decoder.Decode(strings.NewReader(in))
		if err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		return doc
	}
	encode := func(doc *gedcom.Document) string {
		t.Helper()
		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode() error = %v", err)
		}
		return buf.String()
	}

	doc := decode()
	resi := doc.GetIndividual("@I1@").Events[0]
	if tags := resi.AddressTags; len(tags) != 2 || tags[0].Level != 1 || tags[0].Tag != "_NAME" ||
		tags[0].Value != "Example House" || tags[1].Level != 2 || tags[1].Tag != "_NOTE" {
		t.Fatalf("RESI AddressTags = %+v, want _NAME Example House with its _NOTE", resi.AddressTags)
	}
	if tags := doc.GetRepository("@R1@").AddressTags; len(tags) != 1 || tags[0].Value != "Archive House" {
		t.Errorf("REPO AddressTags = %+v, want _NAME Archive House", tags)
	}
	if tags := doc.GetSubmitter("@U1@").AddressTags; len(tags) != 1 || tags[0].Value != "My House" {
		t.Errorf("SUBM AddressTags = %+v, want _NAME My House", tags)
	}

	for _, rec := range doc.Records {
		rec.Tags = nil
	}
	start := strings.Index(in, "0 @I1@ INDI\n")
	if out := encode(doc); !strings.HasSuffix(out, in[start:]) {
		t.Errorf("typed encode not line for line\ngot:\n%s\nwant suffix:\n%s", out, in[start:])
	}

	synced := decode()
	synced.GetIndividual("@I1@").Events[0].Address.City = "City"
	if err := SyncTags(synced); err != nil {
		t.Fatalf("SyncTags() error = %v", err)
	}
	out := encode(synced)
	for _, want := range []string{
		"\n2 ADDR 1 Main St\n3 CITY City\n3 _NAME Example House\n4 _NOTE wing\n",
		"\n2 ADDR 2 Elm St\n3 CITY Town\n0 ",
		"\n1 ADDR Archive Rd\n2 CITY Town\n2 _NAME Archive House\n",
		"\n1 ADDR Home\n2 _NAME My House\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("SyncTags output lacks %q\n%s", want, out)
		}
	}
}
