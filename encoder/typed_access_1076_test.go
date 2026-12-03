package encoder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1076: an inline note's MIME, LANG, TRAN and SOUR are typed under
// every owner whose grammar has them, not only an individual and a family.

// inlineNote1076Case is a document whose inline notes carry substructures
// under each owner the version's grammar gives them, the number of notes
// that carry some, and lines the entity encoder must write.
type inlineNote1076Case struct {
	name    string
	input   string
	details int
	want    []string
}

var inlineNote1076Cases = []inlineNote1076Case{
	{
		name: "7.0 MIME LANG TRAN SOUR",
		input: head1066v70 +
			"0 @I1@ INDI\n" +
			"1 NAME John /Doe/\n2 NOTE name\n3 LANG en\n" +
			"1 BIRT\n" +
			"2 PLAC Boston\n3 NOTE place\n4 LANG en\n" +
			"2 NOTE x\n3 MIME text/html\n3 LANG en\n3 TRAN t\n4 LANG fr\n3 SOUR @S1@\n4 PAGE 12\n" +
			"2 SOUR @S1@\n3 NOTE cite\n4 SOUR @S1@\n" +
			"1 OCCU Carpenter\n2 NOTE attribute\n3 LANG en\n" +
			"1 FAMS @F1@\n2 NOTE fams\n3 LANG en\n" +
			"1 ASSO @I2@\n2 ROLE FRIEND\n2 NOTE asso\n3 LANG en\n" +
			"1 BAPL\n2 NOTE ordinance\n3 LANG en\n" +
			"1 CHAN\n2 DATE 1 JAN 2020\n2 NOTE chan\n3 LANG en\n" +
			"0 @F1@ FAM\n1 HUSB @I1@\n" +
			"0 @I2@ INDI\n" +
			"0 @S1@ SOUR\n" +
			"1 DATA\n2 NOTE data\n3 LANG en\n" +
			"1 REPO @R1@\n2 NOTE repo link\n3 LANG en\n" +
			"1 NOTE source\n2 LANG en\n" +
			"0 @R1@ REPO\n1 NAME Library\n1 NOTE repository\n2 LANG en\n" +
			"0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n1 NOTE media\n2 LANG en\n" +
			"0 @U1@ SUBM\n1 NAME Jane\n1 NOTE submitter\n2 LANG en\n" +
			"0 TRLR\n",
		details: 15,
		want: []string{
			"2 NOTE x\n3 MIME text/html\n3 LANG en\n3 TRAN t\n4 LANG fr\n3 SOUR @S1@\n4 PAGE 12\n",
			"3 NOTE place\n4 LANG en\n",
			"3 NOTE cite\n4 SOUR @S1@\n",
			"1 NOTE submitter\n2 LANG en\n",
		},
	},
	{
		name: "5.5 SOUR",
		input: head1066v55 +
			"0 @I1@ INDI\n" +
			"1 NAME John /Doe/\n2 NOTE name\n3 SOUR @S1@\n" +
			"1 BIRT\n" +
			"2 PLAC Boston\n3 NOTE place\n4 SOUR @S1@\n" +
			"2 NOTE x\n3 SOUR @S1@\n4 PAGE 12\n" +
			"2 SOUR @S1@\n3 NOTE cite\n4 SOUR @S1@\n" +
			"2 OBJE\n3 FORM jpeg\n3 FILE a.jpg\n3 NOTE link\n4 SOUR @S1@\n" +
			"1 OCCU Carpenter\n2 NOTE attribute\n3 SOUR @S1@\n" +
			"1 FAMS @F1@\n2 NOTE fams\n3 SOUR @S1@\n" +
			"1 ASSO @I2@\n2 TYPE INDI\n2 RELA Friend\n2 NOTE asso\n3 SOUR @S1@\n" +
			"1 BAPL\n2 NOTE ordinance\n3 SOUR @S1@\n" +
			"1 CHAN\n2 DATE 1 JAN 2020\n2 NOTE chan\n3 SOUR @S1@\n" +
			"0 @F1@ FAM\n1 HUSB @I1@\n" +
			"0 @I2@ INDI\n" +
			"0 @S1@ SOUR\n" +
			"1 DATA\n2 NOTE data\n3 SOUR @S1@\n" +
			"1 REPO @R1@\n2 NOTE repo link\n3 SOUR @S1@\n" +
			"1 NOTE source\n2 SOUR @S1@\n" +
			"0 @R1@ REPO\n1 NAME Library\n1 NOTE repository\n2 SOUR @S1@\n" +
			"0 @O1@ OBJE\n1 FORM jpeg\n1 NOTE media\n2 SOUR @S1@\n1 BLOB\n2 CONT .\n" +
			"0 TRLR\n",
		details: 15,
		want: []string{
			"2 NOTE x\n3 SOUR @S1@\n4 PAGE 12\n",
			"3 NOTE link\n4 SOUR @S1@\n",
			"2 NOTE chan\n3 SOUR @S1@\n",
		},
	},
}

// countInlineNoteDetails counts the non-nil InlineNoteDetail values
// reachable from v.
func countInlineNoteDetails(v reflect.Value) int {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return 0
		}
		n := 0
		if _, ok := v.Interface().(*gedcom.InlineNoteDetail); ok {
			n = 1
		}
		return n + countInlineNoteDetails(v.Elem())
	case reflect.Slice:
		n := 0
		for i := 0; i < v.Len(); i++ {
			n += countInlineNoteDetails(v.Index(i))
		}
		return n
	case reflect.Struct:
		n := 0
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				n += countInlineNoteDetails(v.Field(i))
			}
		}
		return n
	}
	return 0
}

// TestInlineNote1076EntityRoundTrip: decode -> entity-encode -> decode
// types each inline note's substructures, writes them, and keeps every typed
// field, in each version whose grammar has them.
func TestInlineNote1076EntityRoundTrip(t *testing.T) {
	for _, tt := range inlineNote1076Cases {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeEntityOnly(t, tt.input)
			n := 0
			for _, rec := range doc.Records {
				n += countInlineNoteDetails(reflect.ValueOf(rec.Entity))
			}
			if n != tt.details {
				t.Errorf("decoded %d inline-note details, want %d", n, tt.details)
			}
			want := doc.Clone()
			out := encodeToString(t, doc)
			for _, frag := range tt.want {
				if !strings.Contains(out, frag) {
					t.Errorf("output missing %q:\n%s", frag, out)
				}
			}
			got := decodeGEDCOM(t, out)
			if len(got.Records) != len(want.Records) {
				t.Fatalf("records = %d, want %d:\n%s", len(got.Records), len(want.Records), out)
			}
			for i, rec := range want.Records {
				if diffs := typedDiffs(reflect.ValueOf(rec.Entity), reflect.ValueOf(got.Records[i].Entity), rec.XRef); len(diffs) > 0 {
					t.Errorf("typed fields differ after the round trip: %v\n%s", diffs, out)
				}
			}
		})
	}
}

// TestInlineNote1076SourDroppedFor551: 5.5.1 defines no SOUR beneath a NOTE,
// so its output drops an event note's citation.
func TestInlineNote1076SourDroppedFor551(t *testing.T) {
	indi := &gedcom.Individual{Events: []*gedcom.Event{{
		Type:        gedcom.EventBirth,
		InlineNotes: []string{"Cited"},
		InlineNoteDetails: []*gedcom.InlineNoteDetail{{
			SourceCitations: []*gedcom.SourceCitation{{SourceXRef: "@S1@"}},
		}},
	}}}
	doc := &gedcom.Document{Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: indi}}}
	for _, v := range []gedcom.Version{gedcom.Version55, gedcom.Version551, gedcom.Version70} {
		out, _ := encodeDecode(t, doc, v)
		if got, want := hasTagLine(out, "SOUR"), v != gedcom.Version551; got != want {
			t.Errorf("%s output writes SOUR = %v, want %v:\n%s", v, got, want, out)
		}
	}
}
