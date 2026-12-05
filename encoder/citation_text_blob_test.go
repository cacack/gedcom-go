package encoder

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// citationTextBlobInputs carry a 5.x inline citation's own TEXT lines, the
// first continued and without extension subtags, the second with one, and,
// in 5.5, a media record's BLOB with an extension subtag. Each is in the
// order the entity writer writes it.
var citationTextBlobInputs = []string{
	"0 HEAD\n1 GEDC\n2 VERS 5.5\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
		"0 @I1@ INDI\n1 NAME John /Doe/\n2 GIVN John\n2 SURN Doe\n1 SOUR Family bible\n2 TEXT Born 1850\n3 CONT in Ohio\n" +
		"2 TEXT Baptized\n3 _XTX t\n4 _SUB s\n2 QUAY 1\n" +
		"0 @O1@ OBJE\n1 FORM bmp\n1 TITL Photo\n1 BLOB\n2 CONT .HM.......k.1..F.jwA.Dzzzzw\n" +
		"2 CONT .......A..k.a6.A.......\n2 _XBL b\n" +
		"0 TRLR\n",
	"0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
		"0 @I1@ INDI\n1 NAME John /Doe/\n2 GIVN John\n2 SURN Doe\n" +
		"0 @F1@ FAM\n1 HUSB @I1@\n1 SOUR Parish register\n2 TEXT Married 1872\n2 TEXT Witnessed\n" +
		"3 _XTX w\n2 QUAY 2\n" +
		"0 TRLR\n",
}

// TestCitationTextBlobRoundTrip checks that a 5.x inline citation's TEXT and
// a 5.5 BLOB, with their extension subtags, survive decode, typed encode
// (every Record.Tags cleared) and decode, line for line.
// Ref: Issue #1112
func TestCitationTextBlobRoundTrip(t *testing.T) {
	for _, in := range citationTextBlobInputs {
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
}

// TestCitationTextBlobOutputVersions checks that a citation's own TEXT is
// written for 5.x output and an unknown version but not for 7.0, which
// quotes a source only under DATA, that BLOB is written only for 5.5 output
// and an unknown version, and that a TextTags entry past the end of Text is
// not written.
// Ref: Issue #1112
func TestCitationTextBlobOutputVersions(t *testing.T) {
	cite := &gedcom.SourceCitation{
		InlineText: "Family bible",
		Text:       []string{"Born 1850"},
		TextTags: [][]*gedcom.Tag{{{Level: 1, Tag: "_KEEP", Value: "text"}},
			{{Level: 1, Tag: "_ORPHAN", Value: "past text"}}},
	}
	media := &gedcom.MediaObject{
		XRef:     "@O1@",
		Form:     "bmp",
		Blob:     "\nABC\nDEF",
		BlobTags: []*gedcom.Tag{{Level: 1, Tag: "_KEEP", Value: "blob"}},
	}
	const text = "\n1 SOUR Family bible\n2 TEXT Born 1850\n3 _KEEP text\n"
	const blob = "\n1 BLOB\n2 CONT ABC\n2 CONT DEF\n2 _KEEP blob\n"
	tests := []struct {
		version          gedcom.Version
		hasText, hasBlob bool
	}{
		{gedcom.Version55, true, true},
		{gedcom.Version551, true, false},
		{gedcom.Version70, false, false},
		{"", true, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.version), func(t *testing.T) {
			doc := &gedcom.Document{
				Header: &gedcom.Header{Version: tt.version},
				Records: []*gedcom.Record{
					{XRef: "@I1@", Type: gedcom.RecordTypeIndividual,
						Entity: &gedcom.Individual{XRef: "@I1@", SourceCitations: []*gedcom.SourceCitation{cite}}},
					{XRef: "@O1@", Type: gedcom.RecordTypeMedia, Entity: media},
				},
			}
			var buf bytes.Buffer
			if err := Encode(&buf, doc); err != nil {
				t.Fatalf("Encode() error = %v", err)
			}
			out := buf.String()
			if got := strings.Contains(out, text); got != tt.hasText {
				t.Errorf("writes citation TEXT = %v, want %v\n%s", got, tt.hasText, out)
			}
			if got := strings.Contains(out, blob); got != tt.hasBlob {
				t.Errorf("writes BLOB = %v, want %v\n%s", got, tt.hasBlob, out)
			}
			if strings.Contains(out, "_ORPHAN") {
				t.Errorf("output writes a TextTags entry past the end of Text\n%s", out)
			}
			if !tt.hasText && strings.Contains(out, "TEXT") {
				t.Errorf("output writes a TEXT\n%s", out)
			}
			if !tt.hasBlob && strings.Contains(out, "BLOB") {
				t.Errorf("output writes a BLOB\n%s", out)
			}
		})
	}
}
