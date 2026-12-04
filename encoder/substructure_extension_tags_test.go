package encoder

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// substructureExtensionInput carries an extension subtag, with a subordinate,
// under a citation's EVEN, under the second of two DATA.TEXT passages, under
// a source record's TEXT, and under ADDR on an event, an attribute, a
// repository and a submitter.
const substructureExtensionInput = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n" +
	"0 @I1@ INDI\n" +
	"1 BIRT\n2 ADDR Main St\n3 CITY Town\n3 _XAD x\n4 _SUB y\n" +
	"2 SOUR @S1@\n3 DATA\n4 TEXT First\n4 TEXT Second\n5 _XTX x\n" +
	"3 EVEN BIRT\n4 ROLE CHIL\n4 _XEV x\n5 _SUB y\n" +
	"1 OCCU Clerk\n2 ADDR Elm St\n3 _XAD z\n" +
	"0 @S1@ SOUR\n1 TITL Census\n1 TEXT Abstract\n2 _XTX x\n" +
	"0 @R1@ REPO\n1 NAME Archive\n1 ADDR Archive Rd\n2 _XAD r\n" +
	"0 @U1@ SUBM\n1 NAME Me\n1 ADDR Home\n2 _XAD u\n" +
	"0 TRLR\n"

// TestSubstructureExtensionTagsRoundTrip checks that extension subtags under
// a citation's EVEN, a TEXT and an ADDR survive decode, typed encode (every
// Record.Tags cleared) and decode, line for line.
// Ref: Issue #1081
func TestSubstructureExtensionTagsRoundTrip(t *testing.T) {
	in := substructureExtensionInput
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

// TestSubstructureExtensionTagsWrittenOnlyAsExtensions checks that a standard
// tag in EventTags, TextTags or AddressTags is not written, nor are they when
// their owner (Event, the passage, Address) is absent.
// Ref: Issue #1081
func TestSubstructureExtensionTagsWrittenOnlyAsExtensions(t *testing.T) {
	stray := []*gedcom.Tag{{Level: 1, Tag: "DATE", Value: "ignored"}, {Level: 1, Tag: "_KEEP", Value: "kept"}}
	indi := &gedcom.Individual{XRef: "@I1@", Events: []*gedcom.Event{{
		Type:        gedcom.EventBirth,
		AddressTags: []*gedcom.Tag{{Level: 1, Tag: "_ORPHAN", Value: "no address"}},
		SourceCitations: []*gedcom.SourceCitation{
			{SourceXRef: "@S1@", Event: &gedcom.SourceCitationEvent{Type: "BIRT"}, EventTags: stray,
				Data: &gedcom.SourceCitationData{Text: []*gedcom.SourceText{{Value: "T"}},
					TextTags: [][]*gedcom.Tag{stray, {{Level: 1, Tag: "_PAST", Value: "past the end"}}}}},
			{SourceXRef: "@S1@", EventTags: []*gedcom.Tag{{Level: 1, Tag: "_ORPHAN", Value: "no event"}}},
		},
	}}}
	doc := &gedcom.Document{
		Header:  &gedcom.Header{Version: gedcom.Version551},
		Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: indi}},
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{"\n3 EVEN BIRT\n4 _KEEP kept\n", "\n4 TEXT T\n5 _KEEP kept\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	for _, absent := range []string{"ignored", "no address", "no event", "past the end"} {
		if strings.Contains(out, absent) {
			t.Errorf("output writes %q\n%s", absent, out)
		}
	}
}

// TestSyncTagsKeepsSubstructureExtensions checks that editing a typed field
// beside each extension and running SyncTags keeps every extension once.
// Ref: Issue #1081
func TestSyncTagsKeepsSubstructureExtensions(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader(substructureExtensionInput))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	birth := doc.GetIndividual("@I1@").Events[0]
	birth.Address.City = "City"
	birth.SourceCitations[0].Event.Role = "FATH"
	birth.SourceCitations[0].Data.Text[1].Value = "Edited"
	doc.GetSource("@S1@").Text = "Abstract2"
	doc.GetRepository("@R1@").Address.Full = "Archive Way"
	if err := SyncTags(doc); err != nil {
		t.Fatalf("SyncTags() error = %v", err)
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"\n2 ADDR Main St\n3 CITY City\n3 _XAD x\n4 _SUB y\n",
		"\n4 TEXT Edited\n5 _XTX x\n",
		"\n3 EVEN BIRT\n4 ROLE FATH\n4 _XEV x\n5 _SUB y\n",
		"\n1 TEXT Abstract2\n2 _XTX x\n",
		"\n1 ADDR Archive Way\n2 _XAD r\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	for tag, n := range map[string]int{"_XAD": 4, "_XTX": 2, "_XEV": 1} {
		if got := strings.Count(out, tag); got != n {
			t.Errorf("%s written %d times, want %d\n%s", tag, got, n, out)
		}
	}
}
