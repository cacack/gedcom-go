package decoder_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
)

// TestDecodeRoundTripTabXRef is the #979 fuzz failure: an identifier holding a
// tab decoded as a record of type "@0" with value "\t0@", which the encoder
// wrote as "0 @0 \t0@" and the decoder read back as a spaced identifier. Each
// shape must read back as it was decoded and re-encode byte for byte.
func TestDecodeRoundTripTabXRef(t *testing.T) {
	for _, body := range []string{
		"0 @0\t0@\n",
		"0 @I\t1@ INDI\n1 NAME A /B/\n",
		"0 @I1@ INDI\n1 @X\t1@ _X y\n",
	} {
		t.Run(body, func(t *testing.T) {
			in := "0 HEAD\n1 GEDC\n2 VERS 5.5\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" + body + "0 TRLR\n"
			first, err := decoder.Decode(strings.NewReader(in))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			var out bytes.Buffer
			if err := encoder.Encode(&out, first); err != nil {
				t.Fatalf("Encode() error = %v", err)
			}
			if !strings.Contains(out.String(), body) {
				t.Errorf("output does not contain %q:\n%q", body, out.String())
			}
			second, err := decoder.Decode(bytes.NewReader(out.Bytes()))
			if err != nil {
				t.Fatalf("Decode() of encoder output error = %v", err)
			}
			if len(second.Records) != len(first.Records) {
				t.Fatalf("read back %d records, want %d", len(second.Records), len(first.Records))
			}
			for i, rec := range first.Records {
				if got := second.Records[i]; got.XRef != rec.XRef || got.Type != rec.Type {
					t.Errorf("record %d read back as %q %q, want %q %q", i, got.XRef, got.Type, rec.XRef, rec.Type)
				}
			}
		})
	}
}
