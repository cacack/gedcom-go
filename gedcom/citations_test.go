package gedcom_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// citationRow is what a CitationRef says, without its Tag pointer.
type citationRow struct {
	XRef, Path, Page string
	Media            []string
}

func citationRows(t *testing.T, cites []gedcom.CitationRef) []citationRow {
	t.Helper()
	var rows []citationRow
	for _, c := range cites {
		if c.Tag == nil || c.Tag.Tag != "SOUR" {
			t.Errorf("citation %v: Tag = %+v, want its SOUR line", c.Path, c.Tag)
		}
		rows = append(rows, citationRow{c.XRef, strings.Join(c.Path, "."), c.Page, c.MediaXRefs})
	}
	return rows
}

func decodeCitations(t *testing.T, src string, strict bool) *gedcom.Document {
	t.Helper()
	doc, err := decoder.DecodeWithOptions(strings.NewReader(src), &decoder.DecodeOptions{StrictMode: strict})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return doc
}

// The example of issue #984: a citation on an event and one on the record,
// each with a media link, and the PAGE of the first.
func TestDocument_Citations(t *testing.T) {
	doc := decodeCitations(t, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n"+
		"0 @I1@ INDI\n1 DEAT\n2 SOUR @S1@\n3 PAGE p. 4\n3 OBJE @O1@\n"+
		"1 SOUR @S1@\n2 OBJE @O2@\n"+
		"0 @S1@ SOUR\n1 TITL Register\n0 @O1@ OBJE\n1 FILE a.jpg\n0 @O2@ OBJE\n1 FILE b.jpg\n0 TRLR\n", false)
	got := citationRows(t, doc.Citations("@S1@"))
	want := []citationRow{
		{"@I1@", "INDI.DEAT.SOUR", "p. 4", []string{"@O1@"}},
		{"@I1@", "INDI.SOUR", "", []string{"@O2@"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Citations(@S1@) = %+v, want %+v", got, want)
	}
}

// A citation in the header and one in a level-0 record with no xref are
// reported with their holder and path, and the citations after them still
// match.
func TestDocument_Citations_HeaderAndXRefLessRecord(t *testing.T) {
	doc := decodeCitations(t, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n1 NOTE n\n2 SOUR @S1@\n3 PAGE head\n"+
		"0 _LOG\n1 SOUR @S1@\n2 PAGE log\n2 OBJE @O1@\n"+
		"0 @I1@ INDI\n1 SOUR @S2@\n1 BIRT\n2 SOUR @S1@\n3 PAGE birth\n4 CONT continued\n"+
		"0 @S1@ SOUR\n0 @S2@ SOUR\n0 @O1@ OBJE\n1 FILE a.jpg\n0 TRLR\n", false)
	got := citationRows(t, doc.Citations("@S1@"))
	want := []citationRow{
		{"", "HEAD.NOTE.SOUR", "head", nil},
		{"", "_LOG.SOUR", "log", []string{"@O1@"}},
		{"@I1@", "INDI.BIRT.SOUR", "birth\ncontinued", nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Citations(@S1@) = %+v, want %+v", got, want)
	}
}

// A line whose level skips past the citation's child level is the citation's
// child (SI-023), and a line after the citation's subtree is not.
func TestDocument_Citations_LevelJump(t *testing.T) {
	doc := decodeCitations(t, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n"+
		"0 @I1@ INDI\n1 BIRT\n2 SOUR @S1@\n4 OBJE @O1@\n4 PAGE p. 9\n2 OBJE @O2@\n"+
		"0 @S1@ SOUR\n0 @O1@ OBJE\n1 FILE a.jpg\n0 @O2@ OBJE\n1 FILE b.jpg\n0 TRLR\n", true)
	if l := doc.GetRecord("@I1@").Tags[3].Level; l != 4 {
		t.Fatalf("strict decode kept OBJE at level %d, want 4", l)
	}
	got := citationRows(t, doc.Citations("@S1@"))
	want := []citationRow{{"@I1@", "INDI.BIRT.SOUR", "p. 9", []string{"@O1@"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Citations(@S1@) = %+v, want %+v", got, want)
	}
}

// A source cited with no OBJE under any citation returns its citations with
// no media; an inline OBJE and a null pointer are not media pointers.
func TestDocument_Citations_NoMedia(t *testing.T) {
	doc := decodeCitations(t, "0 HEAD\n1 GEDC\n2 VERS 7.0\n"+
		"0 @I1@ INDI\n1 SOUR @S1@\n2 PAGE p. 1\n1 BIRT\n2 SOUR @S1@\n3 OBJE @VOID@\n"+
		"0 @S1@ SOUR\n0 TRLR\n", false)
	got := citationRows(t, doc.Citations("@S1@"))
	want := []citationRow{
		{"@I1@", "INDI.SOUR", "p. 1", nil},
		{"@I1@", "INDI.BIRT.SOUR", "", nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Citations(@S1@) = %+v, want %+v", got, want)
	}
}

func TestDocument_Citations_NoneMatched(t *testing.T) {
	doc := decodeCitations(t, "0 HEAD\n1 GEDC\n2 VERS 7.0\n"+
		"0 @I1@ INDI\n1 SOUR @VOID@\n1 NOTE @S1@\n0 @S1@ SOUR\n0 TRLR\n", false)
	for _, xref := range []string{"@S1@", "@VOID@", "", "S1"} {
		if got := doc.Citations(xref); got != nil {
			t.Errorf("Citations(%q) = %+v, want nil", xref, got)
		}
	}
	var nilDoc *gedcom.Document
	if got := nilDoc.Citations("@S1@"); got != nil {
		t.Errorf("nil document: Citations = %+v, want nil", got)
	}
}

// The returned Tag is the record's own SOUR line.
func TestDocument_Citations_TagIsRecordLine(t *testing.T) {
	doc := decodeCitations(t, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n"+
		"0 @I1@ INDI\n1 SOUR @S1@\n0 @S1@ SOUR\n0 TRLR\n", false)
	cites := doc.Citations("@S1@")
	if len(cites) != 1 || cites[0].Tag != doc.GetRecord("@I1@").Tags[0] {
		t.Errorf("Citations(@S1@) = %+v, want the record's own SOUR line", cites)
	}
}
