package encoder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1066: the standard structures #1021 left reachable only through
// Record.Tags, typed and written by the entity encoder.

const (
	head1066v55  = "0 HEAD\n1 GEDC\n2 VERS 5.5\n2 FORM LINEAGE-LINKED\n1 CHAR ASCII\n"
	head1066v551 = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n"
	head1066v70  = "0 HEAD\n1 GEDC\n2 VERS 7.0\n"
)

// typedAccess1066Case is a document carrying some of the new structures in a
// version whose grammar has them, and the lines the entity encoder must
// write for them.
type typedAccess1066Case struct {
	name  string
	input string
	want  []string
}

var typedAccess1066Cases = []typedAccess1066Case{
	{
		name: "ALIA ANCI DESI 5.5",
		input: head1066v55 + "0 @I1@ INDI\n1 ALIA @I2@\n1 ANCI @U1@\n1 DESI @U1@\n" +
			"0 @I2@ INDI\n0 @U1@ SUBM\n1 NAME A\n0 TRLR\n",
		want: []string{"1 ALIA @I2@\n1 ANCI @U1@\n1 DESI @U1@\n"},
	},
	{
		name: "ALIA ANCI DESI 5.5.1",
		input: head1066v551 + "0 @I1@ INDI\n1 ALIA @I2@\n1 ALIA Bob Andrews\n1 ANCI @U1@\n1 DESI @U1@\n" +
			"0 @I2@ INDI\n0 @U1@ SUBM\n1 NAME A\n0 TRLR\n",
		want: []string{"1 ALIA @I2@\n1 ALIA Bob Andrews\n1 ANCI @U1@\n1 DESI @U1@\n"},
	},
	{
		name: "ALIA ANCI DESI 7.0",
		input: head1066v70 + "0 @I1@ INDI\n1 ALIA @I2@\n2 PHRASE Same person?\n1 ANCI @U1@\n1 DESI @VOID@\n" +
			"0 @I2@ INDI\n0 @U1@ SUBM\n1 NAME A\n0 TRLR\n",
		want: []string{"1 ALIA @I2@\n2 PHRASE Same person?\n1 ANCI @U1@\n1 DESI @VOID@\n"},
	},
	{
		name:  "FAMC STAT 5.5.1",
		input: head1066v551 + "0 @I1@ INDI\n1 FAMC @F1@\n2 PEDI birth\n2 STAT challenged\n0 @F1@ FAM\n1 CHIL @I1@\n0 TRLR\n",
		want:  []string{"1 FAMC @F1@\n2 PEDI birth\n2 STAT challenged\n"},
	},
	{
		name: "FAMC STAT 7.0",
		input: head1066v70 + "0 @I1@ INDI\n1 FAMC @F1@\n2 PEDI BIRTH\n2 STAT CHALLENGED\n3 PHRASE Disputed by cousin\n" +
			"0 @F1@ FAM\n1 CHIL @I1@\n0 TRLR\n",
		want: []string{"1 FAMC @F1@\n2 PEDI BIRTH\n2 STAT CHALLENGED\n3 PHRASE Disputed by cousin\n"},
	},
	{
		name: "ordinance SOUR 5.5",
		input: head1066v55 + "0 @I1@ INDI\n1 BAPL\n2 DATE 1 JAN 1950\n2 SOUR @S1@\n3 PAGE p. 4\n" +
			"0 @F1@ FAM\n1 SLGS\n2 SOUR @S1@\n0 @S1@ SOUR\n0 TRLR\n",
		want: []string{"1 BAPL\n2 DATE 1 JAN 1950\n2 SOUR @S1@\n3 PAGE p. 4\n", "1 SLGS\n2 SOUR @S1@\n"},
	},
	{
		name: "ordinance SOUR 5.5.1",
		input: head1066v551 + "0 @I1@ INDI\n1 SLGC\n2 FAMC @F1@\n2 NOTE n\n2 SOUR @S1@\n" +
			"0 @F1@ FAM\n1 SLGS\n2 SOUR @S1@\n3 QUAY 3\n0 @S1@ SOUR\n0 TRLR\n",
		want: []string{"1 SLGC\n2 FAMC @F1@\n2 NOTE n\n2 SOUR @S1@\n", "1 SLGS\n2 SOUR @S1@\n3 QUAY 3\n"},
	},
	{
		name: "INIL and ordinance SOUR 7.0",
		input: head1066v70 + "0 @I1@ INDI\n1 INIL\n2 DATE 1 JAN 1950\n2 TEMP SLAKE\n2 STAT COMPLETED\n3 DATE 2 JAN 1950\n" +
			"2 SOUR @S1@\n3 PAGE p. 4\n1 CONL\n2 SOUR @S1@\n0 @S1@ SOUR\n0 TRLR\n",
		want: []string{"1 INIL\n2 DATE 1 JAN 1950\n2 TEMP SLAKE\n2 STAT COMPLETED\n3 DATE 2 JAN 1950\n2 SOUR @S1@\n3 PAGE p. 4\n",
			"1 CONL\n2 SOUR @S1@\n"},
	},
	{
		name: "FAM ASSO 7.0",
		input: head1066v70 + "0 @F1@ FAM\n1 HUSB @I1@\n1 ASSO @I2@\n2 PHRASE The officiant\n2 ROLE OFFICIATOR\n3 PHRASE Rev.\n" +
			"2 NOTE Signed the register\n2 SOUR @S1@\n0 @I1@ INDI\n0 @I2@ INDI\n0 @S1@ SOUR\n0 TRLR\n",
		want: []string{"1 ASSO @I2@\n2 PHRASE The officiant\n2 ROLE OFFICIATOR\n3 PHRASE Rev.\n2 SOUR @S1@\n2 NOTE Signed the register\n"},
	},
	{
		name:  "SUBM OBJE 5.5",
		input: head1066v55 + "0 @U1@ SUBM\n1 NAME A\n1 OBJE @O1@\n1 LANG English\n0 @O1@ OBJE\n1 FORM jpeg\n1 FILE a.jpg\n0 TRLR\n",
		want:  []string{"1 NAME A\n1 OBJE @O1@\n1 LANG English\n"},
	},
	{
		name: "SUBM FAX WWW OBJE 5.5.1",
		input: head1066v551 + "0 @U1@ SUBM\n1 NAME A\n1 PHON 555\n1 EMAIL a@@example.invalid\n1 FAX 556\n" +
			"1 WWW https://example.invalid\n1 OBJE @O1@\n1 LANG English\n0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM jpg\n0 TRLR\n",
		want: []string{"1 PHON 555\n1 EMAIL a@@example.invalid\n1 FAX 556\n1 WWW https://example.invalid\n1 OBJE @O1@\n1 LANG English\n"},
	},
	{
		name: "SUBM FAX WWW OBJE 7.0",
		input: head1066v70 + "0 @U1@ SUBM\n1 NAME A\n1 FAX 556\n1 WWW https://example.invalid\n1 OBJE @O1@\n2 TITL Portrait\n" +
			"0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n0 TRLR\n",
		want: []string{"1 FAX 556\n1 WWW https://example.invalid\n1 OBJE @O1@\n2 TITL Portrait\n"},
	},
	{
		name: "inline NOTE SOUR 5.5",
		input: head1066v55 + "0 @I1@ INDI\n1 NOTE Cited\n2 SOUR @S1@\n3 PAGE 12\n" +
			"0 @F1@ FAM\n1 NOTE Plain\n1 NOTE Cited\n2 CONT second line\n2 SOUR @S1@\n0 @S1@ SOUR\n0 TRLR\n",
		want: []string{"1 NOTE Cited\n2 SOUR @S1@\n3 PAGE 12\n", "1 NOTE Plain\n1 NOTE Cited\n2 CONT second line\n2 SOUR @S1@\n"},
	},
	{
		name: "family inline NOTE MIME LANG TRAN SOUR 7.0",
		input: head1066v70 + "0 @F1@ FAM\n1 NOTE Plain\n1 NOTE <b>Bold</b>\n2 MIME text/html\n2 LANG en\n2 TRAN Gras\n3 LANG fr\n" +
			"2 SOUR @S1@\n3 PAGE 12\n0 @S1@ SOUR\n0 TRLR\n",
		want: []string{"1 NOTE Plain\n1 NOTE <b>Bold</b>\n2 MIME text/html\n2 LANG en\n2 TRAN Gras\n3 LANG fr\n2 SOUR @S1@\n3 PAGE 12\n"},
	},
}

// TestTypedAccess1066DroppedForVersion: a structure written from a typed
// field is dropped for an output version whose grammar lacks it.
func TestTypedAccess1066DroppedForVersion(t *testing.T) {
	tests := []struct {
		name    string
		version gedcom.Version
		recType gedcom.RecordType
		entity  any
		absent  string
	}{
		{"FAMC STAT in 5.5", gedcom.Version55, gedcom.RecordTypeIndividual,
			&gedcom.Individual{ChildInFamilies: []gedcom.FamilyLink{{FamilyXRef: "@F1@", Status: "proven"}}}, "STAT"},
		{"INIL in 5.5.1", gedcom.Version551, gedcom.RecordTypeIndividual,
			&gedcom.Individual{LDSOrdinances: []*gedcom.LDSOrdinance{{Type: gedcom.LDSInitiatory, Temple: "SLAKE"}}}, "INIL"},
		{"FAM ASSO in 5.5.1", gedcom.Version551, gedcom.RecordTypeFamily,
			&gedcom.Family{Associations: []*gedcom.Association{{IndividualXRef: "@I1@", Role: "WITN"}}}, "ASSO"},
		{"inline NOTE SOUR in 5.5.1", gedcom.Version551, gedcom.RecordTypeFamily,
			&gedcom.Family{InlineNotes: []string{"Cited"}, InlineNoteDetails: []*gedcom.InlineNoteDetail{{
				SourceCitations: []*gedcom.SourceCitation{{SourceXRef: "@S1@"}}}}}, "SOUR"},
		{"INIL in 5.5", gedcom.Version55, gedcom.RecordTypeIndividual,
			&gedcom.Individual{LDSOrdinances: []*gedcom.LDSOrdinance{{Type: gedcom.LDSInitiatory, Temple: "SLAKE"}}}, "INIL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := &gedcom.Document{Records: []*gedcom.Record{{XRef: "@R1@", Type: tt.recType, Entity: tt.entity}}}
			out, _ := encodeDecode(t, doc, tt.version)
			if hasTagLine(out, tt.absent) {
				t.Errorf("%s output writes %s:\n%s", tt.version, tt.absent, out)
			}
		})
	}
}

// TestTypedAccess1066EntityRoundTrip: decode -> entity-encode -> decode
// writes each new structure and keeps every typed field, in each version
// whose grammar has it.
func TestTypedAccess1066EntityRoundTrip(t *testing.T) {
	for _, tt := range typedAccess1066Cases {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeEntityOnly(t, tt.input)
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
