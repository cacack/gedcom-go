package converter

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/scalecheck"
)

// Tests for issue #1069: the AFN, RFN and RIN mapping applies to a record
// built in code, whose identifiers are typed ExternalIDs and which has no
// Tags.

// typedIdentifierDoc returns a document of version v holding one individual
// built in code with exids and no Tags.
func typedIdentifierDoc(v gedcom.Version, exids []*gedcom.ExternalID) (*gedcom.Document, *gedcom.Individual) {
	indi := &gedcom.Individual{
		XRef:        "@I1@",
		Names:       []*gedcom.PersonalName{{Full: "John /Doe/"}},
		ExternalIDs: exids,
	}
	rec := &gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: indi}
	return &gedcom.Document{
		Header:  &gedcom.Header{Version: v, SourceSystem: "MySystem"},
		Records: []*gedcom.Record{rec},
		XRefMap: map[string]*gedcom.Record{"@I1@": rec},
	}, indi
}

// TestTypedIdentifiersRoundTrip is the issue's two criteria: the downgrade of
// such a record writes AFN, RFN and RIN lines with no EXID data loss, and the
// upgrade of that result gives the same ExternalIDs back.
func TestTypedIdentifiersRoundTrip(t *testing.T) {
	exids := []*gedcom.ExternalID{
		{Value: "456", Type: exidTypeAFN},
		{Value: "5431", Type: exidTypeRFN + "#Resource"},
		{Value: "9", Type: exidTypeRIN + "#MySystem"},
	}
	for _, target := range []gedcom.Version{gedcom.Version55, gedcom.Version551} {
		t.Run(target.String(), func(t *testing.T) {
			doc, indi := typedIdentifierDoc(gedcom.Version70, slices.Clone(exids))
			down, report, err := Convert(doc, target)
			if err != nil {
				t.Fatalf("Convert: %v", err)
			}
			var buf bytes.Buffer
			if err := encoder.Encode(&buf, down); err != nil {
				t.Fatalf("encode: %v", err)
			}
			out := buf.String()
			for _, line := range []string{"1 NAME John /Doe/\n", "1 AFN 456\n", "1 RFN Resource:5431\n", "1 RIN 9\n"} {
				if !strings.Contains(out, line) {
					t.Errorf("output lacks %q:\n%s", line, out)
				}
			}
			if strings.Contains(out, "EXID") {
				t.Errorf("output keeps an EXID:\n%s", out)
			}
			if hasDataLoss(report, "EXID tags", "@I1@") {
				t.Errorf("EXID reported as data loss: %+v", report.DataLoss)
			}
			if len(indi.ExternalIDs) != 3 || len(doc.Records[0].Tags) != 0 {
				t.Error("Convert changed the source document")
			}

			up, _, err := Convert(down, gedcom.Version70)
			if err != nil {
				t.Fatalf("Convert back: %v", err)
			}
			got := up.GetIndividual("@I1@").ExternalIDs
			if !slices.EqualFunc(got, exids, func(a, b *gedcom.ExternalID) bool { return *a == *b }) {
				t.Errorf("ExternalIDs after the round trip = %s, want %s", exidString(got), exidString(exids))
			}
		})
	}
}

// TestTypedIdentifiersLeftAlone pins that a record built in code whose
// ExternalIDs hold no identifier the target defines is still written from its
// entity, its EXIDs dropped as before.
func TestTypedIdentifiersLeftAlone(t *testing.T) {
	doc, _ := typedIdentifierDoc(gedcom.Version70, []*gedcom.ExternalID{{Value: "x", Type: "https://example.com/id"}})
	down, report, err := Convert(doc, gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if len(down.Records[0].Tags) != 0 {
		t.Errorf("Tags = %v, want none", down.Records[0].Tags)
	}
	if !hasDataLoss(report, "EXID tags", "@I1@") {
		t.Errorf("EXID not reported as data loss: %+v", report.DataLoss)
	}
}

// TestTypedIdentifiersOnUpgrade covers the upgrade direction: a 5.5.1 record
// built in code with identifier ExternalIDs keeps them on 7.0.
func TestTypedIdentifiersOnUpgrade(t *testing.T) {
	exids := []*gedcom.ExternalID{{Value: "456", Type: exidTypeAFN}}
	doc, _ := typedIdentifierDoc(gedcom.Version551, exids)
	up, report, err := Convert(doc, gedcom.Version70)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if got := up.GetIndividual("@I1@").ExternalIDs; len(got) != 1 || *got[0] != *exids[0] {
		t.Errorf("ExternalIDs = %v, want %v", got, exids)
	}
	if report.HasDataLoss() {
		t.Errorf("DataLoss = %+v, want none", report.DataLoss)
	}
}

// TestTypedIdentifiersUnencodable pins that a record the encoder refuses (invalid UTF-8) is
// left as it is, written from its entity, its EXIDs dropped as before.
func TestTypedIdentifiersUnencodable(t *testing.T) {
	doc, indi := typedIdentifierDoc(gedcom.Version70, []*gedcom.ExternalID{{Value: "456", Type: exidTypeAFN}})
	indi.Names[0].Full = "John \xff/Doe/"
	down, report, err := Convert(doc, gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if len(down.Records[0].Tags) != 0 {
		t.Errorf("Tags = %v, want none", down.Records[0].Tags)
	}
	if !hasDataLoss(report, "EXID tags", "@I1@") {
		t.Errorf("EXID not reported as data loss: %+v", report.DataLoss)
	}
}

func exidString(exids []*gedcom.ExternalID) string {
	var parts []string
	for _, e := range exids {
		parts = append(parts, e.Value+" "+e.Type)
	}
	return strings.Join(parts, "; ")
}

// typedIdentifierNotesDoc returns a 7.0 document of n individuals built in
// code, each with an AFN ExternalID and a pointer to its own SNOTE record.
func typedIdentifierNotesDoc(n int) *gedcom.Document {
	doc := &gedcom.Document{Header: &gedcom.Header{Version: gedcom.Version70}, XRefMap: map[string]*gedcom.Record{}}
	for i := range n {
		ix, nx := fmt.Sprintf("@I%d@", i), fmt.Sprintf("@N%d@", i)
		indi := &gedcom.Individual{
			XRef:        ix,
			NoteXRefs:   []string{nx},
			ExternalIDs: []*gedcom.ExternalID{{Value: fmt.Sprint(i), Type: exidTypeAFN}},
		}
		for _, r := range []*gedcom.Record{
			{XRef: ix, Type: gedcom.RecordTypeIndividual, Entity: indi},
			{XRef: nx, Type: gedcom.RecordTypeSharedNote, Entity: &gedcom.SharedNote{XRef: nx, Text: "Note"}},
		} {
			doc.Records = append(doc.Records, r)
			doc.XRefMap[r.XRef] = r
		}
	}
	return doc
}

// TestTypedIdentifiersKeepSharedNotePointers pins that such a record's
// pointer to an SNOTE record is written as EncodeRecord writes it in the
// whole document, and so comes through the downgrade as a note pointer.
func TestTypedIdentifiersKeepSharedNotePointers(t *testing.T) {
	doc := typedIdentifierNotesDoc(2)
	indi := doc.Records[0].Entity.(*gedcom.Individual)
	indi.Names = []*gedcom.PersonalName{{Full: "John /Doe/"}}
	indi.NoteXRefs = append(indi.NoteXRefs, "@N1@", "@N0@", "@X1@")

	var want bytes.Buffer
	if err := encoder.EncodeRecord(&want, doc, doc.Records[0], nil); err != nil {
		t.Fatalf("EncodeRecord: %v", err)
	}
	got, err := encodeRecordAlone(doc.Header, doc.Records[0], sharedNoteRecords(doc))
	if err != nil {
		t.Fatalf("encodeRecordAlone: %v", err)
	}
	if got.String() != want.String() {
		t.Errorf("encodeRecordAlone =\n%s\nwant\n%s", got, &want)
	}

	down, _, err := Convert(doc, gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if got := down.GetIndividual("@I0@").NoteXRefs; !slices.Equal(got, []string{"@N0@", "@N1@", "@N0@", "@X1@"}) {
		t.Errorf("NoteXRefs = %v, want the four pointers", got)
	}
}

// TestTypedIdentifiersLinearInRecords guards that the downgrade of a document
// whose records are all built in code with identifiers stays linear in its
// records (#1069): each was once encoded in the whole document, a scan of
// every record for SNOTE records.
func TestTypedIdentifiersLinearInRecords(t *testing.T) {
	scalecheck.Linear(t, "Convert", 500, 8000, func(n int) func() {
		doc := typedIdentifierNotesDoc(n)
		return func() {
			if _, _, err := Convert(doc, gedcom.Version551); err != nil {
				t.Fatalf("Convert: %v", err)
			}
		}
	})
}
