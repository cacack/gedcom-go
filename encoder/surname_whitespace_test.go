package encoder

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issues #1024 and #1095: how a Tags-cleared round trip treats whitespace in
// PersonalName.Surname, following from how the decoder reads a surname,
// documented on gedcom.PersonalName.Surname.

// TestSurnameWhitespaceEntityRoundTrip writes each name from its entity
// (Tags cleared) and decodes it again. A Surname read from between the NAME
// slashes keeps its whitespace, and as a SURN line would be read trimmed
// (longsword.ged @I17307@), it is not written as one, so it reads back from
// the NAME value as written (#1095). An unclosed surname is read trimmed, so
// its SURN line reads back the same. A whitespace-only SURN is read as empty,
// and an empty Surname is not written, so the decoder seeds it from the NAME
// value again (mhftb8-export.ged @I5103@).
func TestSurnameWhitespaceEntityRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, record          string
		decoded, roundTripped string
		surnLine              bool
	}{
		{
			name:         "padded surname in NAME value",
			record:       "0 @I1@ INDI\n1 NAME Evan /van Langel /\n",
			decoded:      "van Langel ",
			roundTripped: "van Langel ",
			surnLine:     false,
		},
		{
			name:         "surname padded on both sides",
			record:       "0 @I1@ INDI\n1 NAME ''q*/ 4 / k\n",
			decoded:      " 4 ",
			roundTripped: " 4 ",
			surnLine:     false,
		},
		{
			name:         "padded unclosed surname",
			record:       "0 @I1@ INDI\n1 NAME John / Doe \n",
			decoded:      "Doe",
			roundTripped: "Doe",
			surnLine:     true,
		},
		{
			name:         "tab-only SURN",
			record:       "0 @I1@ INDI\n1 NAME Oswulf /\t/\n2 GIVN Oswulf\n2 SURN \t\n",
			decoded:      "",
			roundTripped: "\t",
			surnLine:     false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := decodeGEDCOM(t, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n"+
				tc.record+"0 TRLR\n")
			if got := surnameOf(doc); got != tc.decoded {
				t.Fatalf("decoded Surname = %q, want %q", got, tc.decoded)
			}
			clearRecordTags(doc)
			out := encodeToString(t, doc)
			if got := strings.Contains(out, "\n2 SURN "); got != tc.surnLine {
				t.Errorf("SURN line written = %v, want %v:\n%s", got, tc.surnLine, out)
			}
			if got := surnameOf(decodeGEDCOM(t, out)); got != tc.roundTripped {
				t.Errorf("Surname after an entity round trip = %q, want %q", got, tc.roundTripped)
			}
		})
	}
}

func surnameOf(doc *gedcom.Document) string {
	return doc.GetIndividual("@I1@").Names[0].Surname
}
