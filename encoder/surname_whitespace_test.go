package encoder

import (
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1024: the two typed-model differences a Tags-cleared round trip of
// the corpus shows in PersonalName.Surname. Neither is a writer defect; both
// follow from how the decoder reads a surname, documented on
// gedcom.PersonalName.Surname, and these tests pin that normalization.

// TestSurnameWhitespaceEntityRoundTrip writes each name from its entity
// (Tags cleared) and decodes it again. A Surname read from between the NAME
// slashes keeps its whitespace, but the SURN line it is written as is read
// trimmed (longsword.ged @I17307@). A whitespace-only SURN is read as empty,
// and an empty Surname is not written, so the decoder seeds it from the NAME
// value again (mhftb8-export.ged @I5103@).
func TestSurnameWhitespaceEntityRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, record          string
		decoded, roundTripped string
	}{
		{
			name:         "padded surname in NAME value",
			record:       "0 @I1@ INDI\n1 NAME Evan /van Langel /\n",
			decoded:      "van Langel ",
			roundTripped: "van Langel",
		},
		{
			name:         "tab-only SURN",
			record:       "0 @I1@ INDI\n1 NAME Oswulf /\t/\n2 GIVN Oswulf\n2 SURN \t\n",
			decoded:      "",
			roundTripped: "\t",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := decodeGEDCOM(t, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n"+
				tc.record+"0 TRLR\n")
			if got := surnameOf(doc); got != tc.decoded {
				t.Fatalf("decoded Surname = %q, want %q", got, tc.decoded)
			}
			clearRecordTags(doc)
			if got := surnameOf(decodeGEDCOM(t, encodeToString(t, doc))); got != tc.roundTripped {
				t.Errorf("Surname after an entity round trip = %q, want %q", got, tc.roundTripped)
			}
		})
	}
}

func surnameOf(doc *gedcom.Document) string {
	return doc.GetIndividual("@I1@").Names[0].Surname
}
