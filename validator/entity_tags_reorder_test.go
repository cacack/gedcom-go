package validator

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1058: a record whose typed structures of different tags were
// reordered, which encoder.SyncTags cannot carry, is reported on that record,
// and the document's other records are still compared.
func TestEntityTagsDivergedReorderPerRecord(t *testing.T) {
	const in = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
		"0 @A@ INDI\n1 NAME A /A/\n1 BIRT\n2 DATE 1900\n1 DEAT\n2 DATE 1950\n" +
		"0 @B@ INDI\n1 NAME B /B/\n" +
		"0 @C@ INDI\n1 NAME C /C/\n1 BIRT\n2 DATE 1901\n1 DEAT\n2 DATE 1951\n" +
		"0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	for _, xref := range []string{"@A@", "@C@"} {
		events := doc.GetIndividual(xref).Events
		events[0], events[1] = events[1], events[0]
	}
	doc.GetIndividual("@B@").Names[0].Full = "B /Edited/"

	got := map[string]Issue{}
	for _, issue := range divergedIssues(doc) {
		if issue.RecordXRef == "" {
			t.Errorf("issue without a record: %+v", issue)
		}
		got[issue.RecordXRef] = issue
	}
	if len(got) != 3 {
		t.Fatalf("got issues on %v, want @A@, @B@ and @C@", got)
	}
	for _, xref := range []string{"@A@", "@B@", "@C@"} {
		issue := got[xref]
		if issue.Severity != SeverityWarning || issue.LineNumber != doc.XRefMap[xref].LineNumber {
			t.Errorf("issue on %s = %+v, want a warning at line %d", xref, issue, doc.XRefMap[xref].LineNumber)
		}
	}
	for _, xref := range []string{"@A@", "@C@"} {
		if got[xref].Details["error"] == "" || !strings.Contains(got[xref].Message, "reorder") {
			t.Errorf("reorder issue on %s = %+v, want the reorder named and its error", xref, got[xref])
		}
	}
	if doc.GetIndividual("@A@").Events[0].Type != gedcom.EventDeath {
		t.Error("validation changed the typed fields")
	}
}
