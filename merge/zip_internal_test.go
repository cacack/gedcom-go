package merge

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestTypedOnly_BareRecords checks that a record of every typed record type
// holding no lines, as decoded and with its raw Tags cleared, is not read as
// one built in code, so it zips as a record with no lines; and that the same
// record with a typed field set is.
func TestTypedOnly_BareRecords(t *testing.T) {
	for _, version := range []string{"5.5.1", "7.0"} {
		types := []string{"INDI", "FAM", "SOUR", "OBJE", "REPO", "SUBM"}
		if version == "7.0" {
			types = append(types, "SNOTE")
		} else {
			types = append(types, "NOTE", "SUBN")
		}
		text := "0 HEAD\n1 GEDC\n2 VERS " + version + "\n"
		for i, typ := range types {
			text += "0 @X" + string(rune('A'+i)) + "@ " + typ + "\n"
		}
		doc, err := decoder.Decode(strings.NewReader(text + "0 TRLR\n"))
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range doc.Records {
			if r.Entity == nil {
				t.Errorf("%s %s: no Entity", version, r.Type)
				continue
			}
			r.Tags = nil
			if typedOnly(r) {
				t.Errorf("%s %s: typedOnly = true for a record with no lines", version, r.Type)
			}
		}
		indi := doc.Records[0]
		indi.Entity.(*gedcom.Individual).Sex = "F"
		if !typedOnly(indi) {
			t.Errorf("%s INDI with Sex: typedOnly = false, want true", version)
		}
	}
}
