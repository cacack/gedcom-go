package encoder

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestSourceCitationDataTagsRoundTrip checks that DATA's extension subtags
// are written from SourceCitationData.Tags after DATE and TEXT, re-levelled
// under DATA, so the issue's example round-trips line for line when written
// from the entity (Record.Tags cleared), at record and event level; and that
// a standard tag in Tags is not written from there.
// Ref: Issue #974
func TestSourceCitationDataTagsRoundTrip(t *testing.T) {
	in := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n" +
		"0 @I1@ INDI\n" +
		"1 BIRT\n2 SOUR @S1@\n3 DATA\n4 DATE 1 JAN 1900\n4 TEXT Born at home\n" +
		"4 _WWW https://example.com/record/123\n5 _TYPE index\n" +
		"1 SOUR @S1@\n2 DATA\n3 _WWW https://example.com/record/1\n" +
		"0 @S1@ SOUR\n1 TITL Census\n0 TRLR\n"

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

	// A standard tag, and a line before the first level-1 tag, are not
	// written from Tags.
	doc.GetIndividual("@I1@").SourceCitations[0].Data.Tags = []*gedcom.Tag{
		{Level: 2, Tag: "_STRAY", Value: "orphan"},
		{Level: 1, Tag: "DATE", Value: "ignored"},
		{Level: 1, Tag: "_WWW", Value: "kept"},
	}
	buf.Reset()
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out = buf.String()
	if !strings.Contains(out, "\n1 SOUR @S1@\n2 DATA\n3 _WWW kept\n") {
		t.Errorf("output lacks the edited _WWW\n%s", out)
	}
	for _, absent := range []string{"ignored", "orphan"} {
		if strings.Contains(out, absent) {
			t.Errorf("output writes %q from Data.Tags\n%s", absent, out)
		}
	}
}

// TestSyncTagsKeepsCitationDataExtension checks that editing a citation's
// typed DATA field and running SyncTags keeps DATA's extension subtag once,
// under DATA.
// Ref: Issue #974
func TestSyncTagsKeepsCitationDataExtension(t *testing.T) {
	in := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n0 @I1@ INDI\n1 BIRT\n2 SOUR @S1@\n3 DATA\n4 DATE 1900\n4 _WWW https://example.com/record/123\n0 @S1@ SOUR\n1 TITL Census\n0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	doc.GetIndividual("@I1@").Events[0].SourceCitations[0].Data.Date = "1901"
	if err := SyncTags(doc); err != nil {
		t.Fatalf("SyncTags() error = %v", err)
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "\n3 DATA\n4 DATE 1901\n4 _WWW https://example.com/record/123\n") {
		t.Errorf("DATA block not written with edit and extension\n%s", out)
	}
	if n := strings.Count(out, "_WWW"); n != 1 {
		t.Errorf("_WWW written %d times, want 1\n%s", n, out)
	}
}
