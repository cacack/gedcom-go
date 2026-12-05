package encoder

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
)

// cropInput is the issue #1100 repro with the given lines under CROP, after
// its four typed lines.
func cropInput(extra string) string {
	return "0 HEAD\n1 GEDC\n2 VERS 7.0\n1 SCHMA\n2 TAG _TYPE https://example.com/_TYPE\n" +
		"0 @I1@ INDI\n1 NAME John /Example/\n1 OBJE @O1@\n2 CROP\n3 TOP 10\n3 LEFT 20\n" +
		"3 HEIGHT 30\n3 WIDTH 40\n" + extra +
		"0 @O1@ OBJE\n1 FILE photos/portrait.jpg\n2 FORM image/jpeg\n0 TRLR\n"
}

// encodeCrop decodes in and encodes it from its entities when typed is true
// (every Record.Tags cleared), else from its untouched Record.Tags.
func encodeCrop(t *testing.T, in string, typed bool) (res *decoder.DecodeResult, out string) {
	t.Helper()
	res, err := decoder.DecodeWithDiagnostics(strings.NewReader(in), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}
	if typed {
		for _, rec := range res.Document.Records {
			rec.Tags = nil
		}
	}
	var buf bytes.Buffer
	if err := Encode(&buf, res.Document); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	return res, buf.String()
}

// TestCropExtensionTags checks that an extension subtag under a media link's
// CROP is decoded into MediaLink.CropTags and written back under CROP, after
// its typed lines, from the entity; that a CROP without one encodes as it does
// from Record.Tags; and that a non-underscore tag there is still unknown.
// Ref: Issue #1100
func TestCropExtensionTags(t *testing.T) {
	t.Run("kept and written", func(t *testing.T) {
		in := cropInput("3 _TYPE face\n4 _SUB s\n")
		res, out := encodeCrop(t, in, true)

		link := res.Document.GetIndividual("@I1@").Media[0]
		if len(link.CropTags) != 2 ||
			link.CropTags[0].Level != 1 || link.CropTags[0].Tag != "_TYPE" || link.CropTags[0].Value != "face" ||
			link.CropTags[1].Level != 2 || link.CropTags[1].Tag != "_SUB" {
			t.Errorf("CropTags = %+v, want _TYPE face at level 1 with _SUB at level 2", link.CropTags)
		}
		if want := "1 OBJE @O1@\n2 CROP\n3 TOP 10\n3 LEFT 20\n3 HEIGHT 30\n3 WIDTH 40\n3 _TYPE face\n4 _SUB s\n"; !strings.Contains(out, want) {
			t.Errorf("typed output lacks %q:\n%s", want, out)
		}
	})

	t.Run("no extension unchanged", func(t *testing.T) {
		in := cropInput("")
		_, typed := encodeCrop(t, in, true)
		block := "1 OBJE @O1@\n2 CROP\n3 TOP 10\n3 LEFT 20\n3 HEIGHT 30\n3 WIDTH 40\n0 @O1@ OBJE\n"
		if !strings.Contains(in, block) || !strings.Contains(typed, block) {
			t.Errorf("typed output lacks the input's link block %q:\n%s", block, typed)
		}
	})

	t.Run("non-underscore still unknown", func(t *testing.T) {
		res, _ := encodeCrop(t, cropInput("3 XYZ q\n"), false)
		var found bool
		for _, d := range res.Diagnostics {
			if d.Code == decoder.CodeUnknownTag && d.Line == 14 {
				found = true
			}
		}
		if !found {
			t.Errorf("no %s diagnostic at line 14: %+v", decoder.CodeUnknownTag, res.Diagnostics)
		}
		if tags := res.Document.GetIndividual("@I1@").Media[0].CropTags; len(tags) != 0 {
			t.Errorf("CropTags = %+v, want none for a non-underscore tag", tags)
		}
	})
}
