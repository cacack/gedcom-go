package encoder

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
)

// TestRepeatedCitationAPIDRoundTrip checks that every _APID on a citation
// survives decode, the first in AncestryAPID and the rest in
// AdditionalAncestryAPIDs, and is written back in source order when the
// record is written from its entity; and that a citation with one _APID
// encodes as before.
// Ref: Issue #1101
func TestRepeatedCitationAPIDRoundTrip(t *testing.T) {
	const head = "0 HEAD\n1 GEDC\n2 VERS 7.0\n1 SCHMA\n2 TAG _APID https://example.com/_APID\n"
	const tail = "0 @S1@ SOUR\n1 TITL Example Register\n0 TRLR\n"
	tests := []struct {
		name  string
		apids []string
	}{
		{"one", []string{"1,100::1"}},
		{"two", []string{"1,100::1", "1,100::2"}},
		{"three", []string{"1,100::1", "1,100::2", "1,200::3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			citation := "2 SOUR @S1@\n3 PAGE p. 1\n"
			for _, apid := range tt.apids {
				citation += "3 _APID " + apid + "\n"
			}
			input := head + "0 @I1@ INDI\n1 NAME John /Example/\n" + citation + tail

			doc, err := decoder.Decode(strings.NewReader(input))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			cite := doc.GetIndividual("@I1@").Names[0].SourceCitations[0]
			var got []string
			if cite.AncestryAPID != nil {
				got = append(got, cite.AncestryAPID.Raw)
			}
			for _, apid := range cite.AdditionalAncestryAPIDs {
				got = append(got, apid.Raw)
			}
			if strings.Join(got, "|") != strings.Join(tt.apids, "|") {
				t.Errorf("decoded APIDs = %q, want %q", got, tt.apids)
			}
			if len(cite.Tags) != 0 {
				t.Errorf("citation Tags = %+v, want none", cite.Tags)
			}

			for _, rec := range doc.Records {
				rec.Tags = nil
			}
			var buf bytes.Buffer
			if err := Encode(&buf, doc); err != nil {
				t.Fatalf("Encode() error = %v", err)
			}
			if !strings.Contains(buf.String(), "\n"+citation+"0 ") {
				t.Errorf("output lacks citation block %q\n%s", citation, buf.String())
			}
		})
	}
}
