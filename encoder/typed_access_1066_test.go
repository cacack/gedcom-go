package encoder

import (
	"reflect"
	"strings"
	"testing"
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
