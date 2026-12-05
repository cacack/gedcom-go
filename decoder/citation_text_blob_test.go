package decoder

import (
	"strconv"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestDecodeCitationTextAndBlob checks that a 5.x inline citation's own TEXT
// lines fill SourceCitation.Text, continuations folded, with each TEXT's
// extension subtags in the TextTags entry at its index, and that a 5.5 BLOB
// fills MediaObject.Blob, its CONT lines joined by "\n", with its extension
// subtags in BlobTags, at levels relative to their line. A pointer
// citation's stray TEXT fills Text as well.
// Ref: Issue #1112
func TestDecodeCitationTextAndBlob(t *testing.T) {
	in := "0 HEAD\n1 GEDC\n2 VERS 5.5\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
		"0 @I1@ INDI\n1 NAME John /Doe/\n1 SOUR Family bible\n2 TEXT Born 1850\n3 CONT in Ohio\n" +
		"2 TEXT Bapt\n3 CONC ized\n3 _XTX t\n4 _SUB s\n2 QUAY 1\n1 SOUR @S1@\n2 TEXT Stray\n" +
		"0 @S1@ SOUR\n1 TITL Bible\n" +
		"0 @O1@ OBJE\n1 FORM bmp\n1 BLOB\n2 CONT .HM.......k.1\n2 CONT .......A..k\n2 _XBL b\n" +
		"0 TRLR\n"
	doc, err := Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	cite := doc.GetIndividual("@I1@").SourceCitations[0]
	if cite.InlineText != "Family bible" {
		t.Errorf("InlineText = %q", cite.InlineText)
	}
	if want := []string{"Born 1850\nin Ohio", "Baptized"}; strings.Join(cite.Text, "|") != strings.Join(want, "|") {
		t.Errorf("Text = %q, want %q", cite.Text, want)
	}
	if len(cite.TextTags) != 2 || cite.TextTags[0] != nil {
		t.Fatalf("TextTags = %v, want a nil entry then the second TEXT's subtags", cite.TextTags)
	}
	assertTagLines(t, "TextTags[1]", cite.TextTags[1], "1 _XTX t", "2 _SUB s")

	// A citation-level TEXT under a pointer citation does not conform, but is
	// held in Text all the same, so it round-trips.
	if ptr := doc.GetIndividual("@I1@").SourceCitations[1]; ptr.SourceXRef != "@S1@" || len(ptr.Text) != 1 || ptr.Text[0] != "Stray" {
		t.Errorf("pointer citation = %+v, want SourceXRef @S1@ and Text [Stray]", ptr)
	}

	media := doc.GetMediaObject("@O1@")
	if media.Blob != "\n.HM.......k.1\n.......A..k" {
		t.Errorf("Blob = %q", media.Blob)
	}
	assertTagLines(t, "BlobTags", media.BlobTags, "1 _XBL b")
}

// assertTagLines checks that tags render, one "level tag value" each, as want.
func assertTagLines(t *testing.T, name string, tags []*gedcom.Tag, want ...string) {
	t.Helper()
	got := make([]string, len(tags))
	for i, tag := range tags {
		got[i] = strings.TrimSpace(strings.Join([]string{strconv.Itoa(tag.Level), tag.Tag, tag.Value}, " "))
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}
