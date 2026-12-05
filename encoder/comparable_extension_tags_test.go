package encoder

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// comparableTagsInputs carry an extension subtag under each structure whose
// type is comparable, held in an index-aligned holder on its owner (#1111):
// a name's TRAN, FONE and ROMN, a place's TRAN, FONE, ROMN, MAP and EXID, an
// inline note's and a shared note's TRAN, an ALIA, a media link's CROP, a
// file's TRAN, a source's DATA.EVEN and its DATE, a REPO link's CALN and its
// MEDI, and every record's REFN and EXID. Each repeated structure has a first
// element without one, so the holders keep their alignment. Each is in the
// order the entity writer writes it.
var comparableTagsInputs = []string{
	"0 HEAD\n1 GEDC\n2 VERS 7.0\n" +
		"0 @I1@ INDI\n1 NAME John /Doe/\n2 GIVN John\n2 SURN Doe\n2 TRAN Jean\n3 LANG fr\n2 TRAN Johann\n" +
		"3 LANG de\n3 _XTR t\n4 _SUB s\n1 BIRT\n2 PLAC Paris\n3 TRAN Parigi\n4 LANG it\n3 TRAN Parijs\n" +
		"4 LANG nl\n4 _XPT p\n3 MAP\n4 LATI N48.85\n4 LONG E2.35\n4 _XMP m\n3 EXID a\n" +
		"4 TYPE http://example.com/a\n3 EXID b\n4 TYPE http://example.com/b\n4 _XPE e\n2 NOTE Born\n" +
		"3 TRAN Ne\n4 LANG fr\n4 _XNT n\n1 ALIA @I2@\n1 ALIA @I3@\n2 _XAL a\n1 OBJE @O1@\n2 CROP\n" +
		"3 TOP 1\n3 _XCR c\n1 REFN 1\n1 REFN 2\n2 TYPE user\n2 _XRF r\n1 EXID x\n" +
		"2 TYPE http://example.com/x\n1 EXID y\n2 TYPE http://example.com/y\n2 _XEX e\n" +
		"0 @I2@ INDI\n" +
		"0 @I3@ INDI\n" +
		"0 @F1@ FAM\n1 REFN f\n2 _XRF f\n1 EXID z\n2 TYPE http://example.com/z\n2 _XEX z\n" +
		"0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n2 TRAN a.png\n3 FORM image/png\n3 _XMT m\n" +
		"1 REFN o\n2 _XRF o\n" +
		"0 @S1@ SOUR\n1 DATA\n2 EVEN BIRT\n3 DATE FROM 1900 TO 1910\n4 _XDD d\n3 _XDE e\n1 REPO @R1@\n" +
		"2 CALN 12\n3 MEDI BOOK\n4 _XME m\n3 _XCA c\n1 REFN s\n2 _XRF s\n" +
		"0 @R1@ REPO\n1 NAME Archive\n1 REFN r\n2 _XRF r\n" +
		"0 @U1@ SUBM\n1 NAME Sub\n1 REFN u\n2 _XRF u\n" +
		"0 @N1@ SNOTE Shared\n1 TRAN Partage\n2 LANG fr\n2 _XST t\n1 REFN n\n2 _XRF n\n1 EXID w\n" +
		"2 TYPE http://example.com/w\n2 _XEX w\n" +
		"0 TRLR\n",
	"0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
		"0 @I1@ INDI\n1 NAME Taro /Yamada/\n2 GIVN Taro\n2 SURN Yamada\n2 FONE Taro /Yamada/\n" +
		"3 TYPE kana\n2 FONE Taro /Yamada/\n3 TYPE hangul\n3 _XFO f\n2 ROMN Taro /Yamada/\n" +
		"3 TYPE romaji\n3 _XRO r\n1 BIRT\n2 PLAC Tokyo\n3 FONE Tokyo\n4 TYPE kana\n4 _XFO p\n" +
		"3 ROMN Tokyo\n4 TYPE romaji\n4 _XRO q\n3 MAP\n4 LATI N35.68\n4 LONG E139.69\n4 _XMP m\n" +
		"1 REFN 1\n1 REFN 2\n2 TYPE user\n2 _XRF r\n" +
		"0 @F1@ FAM\n1 REFN f\n2 _XRF f\n" +
		"0 @N1@ NOTE Shared\n1 REFN n\n2 _XRF n\n" +
		"0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM jpg\n1 REFN o\n2 _XRF o\n" +
		"0 @S1@ SOUR\n1 DATA\n2 EVEN BIRT\n3 DATE FROM 1900 TO 1910\n3 _XDE e\n1 REPO @R1@\n2 CALN 12\n" +
		"3 MEDI book\n3 _XCA c\n1 REFN s\n2 _XRF s\n" +
		"0 @R1@ REPO\n1 NAME Archive\n1 REFN r\n2 _XRF r\n" +
		"0 TRLR\n",
}

// TestComparableTagsRoundTrip checks that extension subtags under the
// comparable structures survive decode, typed encode (every Record.Tags
// cleared) and decode, line for line.
// Ref: Issue #1111
func TestComparableTagsRoundTrip(t *testing.T) {
	for _, in := range comparableTagsInputs {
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

// TestComparableTagsWrittenOnlyBeneathTheirElement checks that a holder entry
// is written beneath the element at its index and nowhere else: not for a nil
// element, not past the end of its slice, not beneath an element the output
// version does not write (a TRAN in 5.5.1 output), and only its level-1
// extension blocks.
// Ref: Issue #1111
func TestComparableTagsWrittenOnlyBeneathTheirElement(t *testing.T) {
	keep := func(name string) []*gedcom.Tag {
		return []*gedcom.Tag{{Level: 1, Tag: "TYPE", Value: "ignored"}, {Level: 1, Tag: "_KEEP", Value: name}}
	}
	orphan := func(name string) []*gedcom.Tag { return []*gedcom.Tag{{Level: 1, Tag: "_ORPHAN", Value: name}} }
	indi := &gedcom.Individual{
		XRef: "@I1@",
		Names: []*gedcom.PersonalName{{Full: "Ann /Example/",
			Transliterations:    []*gedcom.Transliteration{{Value: "Anne"}},
			TransliterationTags: [][]*gedcom.Tag{orphan("5.5.1 tran")},
			Phonetic:            []*gedcom.NameVariation{{Value: "An", Type: "kana"}},
			PhoneticTags:        [][]*gedcom.Tag{keep("fone"), orphan("past fone")}}},
		RefNumbers:     []gedcom.RefNumber{{Value: "1"}, {Value: "2"}},
		RefNumberTags:  [][]*gedcom.Tag{nil, keep("refn 2"), orphan("past refn")},
		ExternalIDs:    []*gedcom.ExternalID{nil, {Value: "x", Type: "http://example.com"}},
		ExternalIDTags: [][]*gedcom.Tag{orphan("nil exid"), keep("exid")},
	}
	doc := &gedcom.Document{
		Header:  &gedcom.Header{Version: gedcom.Version551},
		Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: indi}},
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"\n2 FONE An\n3 TYPE kana\n3 _KEEP fone\n",
		"\n1 REFN 1\n1 REFN 2\n2 _KEEP refn 2\n",
		"\n1 EXID x\n2 TYPE http://example.com\n2 _KEEP exid\n",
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

// TestSyncTagsKeepsComparableTags checks that editing a comparable element
// and running SyncTags keeps its extension subtags once, beneath it.
// Ref: Issue #1111
func TestSyncTagsKeepsComparableTags(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader(comparableTagsInputs[0]))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	indi := doc.GetIndividual("@I1@")
	indi.RefNumbers[1].Value = "22"
	indi.Names[0].Transliterations[1].Value = "Johannes"
	if err := SyncTags(doc); err != nil {
		t.Fatalf("SyncTags() error = %v", err)
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"\n1 REFN 22\n2 TYPE user\n2 _XRF r\n",
		"\n2 TRAN Johannes\n3 LANG de\n3 _XTR t\n4 _SUB s\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	for tag, n := range map[string]int{"_XRF": 7, "_XTR": 1} {
		if got := strings.Count(out, tag); got != n {
			t.Errorf("%s written %d times, want %d\n%s", tag, got, n, out)
		}
	}
}
