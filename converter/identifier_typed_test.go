package converter

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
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
