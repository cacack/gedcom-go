package converter

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Tests for issue #1044's mappings, one structure each.

const v7Head = "0 HEAD\n1 GEDC\n2 VERS 7.0\n"

// TestDowngradeStripsTimeZone: a TIME's trailing UTC "Z", which 5.x does not
// allow, is removed and reported, in the header's Tags and its typed Time.
func TestDowngradeStripsTimeZone(t *testing.T) {
	for _, target := range []gedcom.Version{gedcom.Version55, gedcom.Version551} {
		_, report, out := convertText(t, v7Head+"1 DATE 10 JUN 2022\n2 TIME 15:43:20.48Z\n0 @I1@ INDI\n1 CHAN\n2 DATE 1 JAN 2000\n3 TIME 12:00Z\n0 TRLR\n", target)
		if !strings.Contains(out, "2 TIME 15:43:20.48\n") || !strings.Contains(out, "3 TIME 12:00\n") {
			t.Errorf("%s: TIME kept its Z:\n%s", target, out)
		}
		for _, want := range []gedcom.ConversionNote{
			{Path: "Header > DATE > TIME", Original: "15:43:20.48Z", Result: "15:43:20.48"},
			{Path: "Individual @I1@ > CHAN > DATE > TIME", Original: "12:00Z", Result: "12:00"},
		} {
			if !hasNoteAtPath(report.Approximated, want.Path, want.Original, want.Result) {
				t.Errorf("%s: no Approximated note %+v", target, want)
			}
		}
	}

	doc := &gedcom.Document{Header: &gedcom.Header{Version: gedcom.Version70, Date: "10 JUN 2022", Time: "15:43Z"}}
	converted, report, err := Convert(doc, gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if converted.Header.Time != "15:43" || !hasNoteAtPath(report.Approximated, "Header > DATE > TIME", "15:43Z", "15:43") {
		t.Errorf("typed header Time = %q, Approximated = %+v", converted.Header.Time, report.Approximated)
	}
	if doc.Header.Time != "15:43Z" {
		t.Error("Convert changed the source header")
	}
}

// TestDowngradeOrdinanceStatusBySet: 5.x gives each ordinance its own
// statuses, so a 7.0 status valid for one ordinance and not another is kept
// and reported where the target lacks it.
func TestDowngradeOrdinanceStatusBySet(t *testing.T) {
	_, report, out := convertText(t, v7Head+"0 @I1@ INDI\n1 CONL\n2 STAT INFANT\n3 DATE 1 JAN 2000\n1 ENDL\n2 STAT INFANT\n3 DATE 1 JAN 2000\n0 TRLR\n", gedcom.Version551)
	if strings.Count(out, "2 STAT INFANT\n") != 2 {
		t.Errorf("STAT values not kept:\n%s", out)
	}
	if !hasNoteAtPath(report.Preserved, "Individual @I1@ > CONL > STAT", "INFANT", "INFANT") {
		t.Errorf("CONL.STAT INFANT not reported: %+v", report.Preserved)
	}
	if hasNoteAtPath(report.Preserved, "Individual @I1@ > ENDL > STAT", "INFANT", "INFANT") {
		t.Error("ENDL.STAT INFANT, valid 5.5.1, reported")
	}
	if !hasDataLoss(report, "Enumerated values", "@I1@") {
		t.Errorf("no Enumerated values data loss: %+v", report.DataLoss)
	}

	_, report, _ = convertText(t, v7Head+"0 @F1@ FAM\n1 SLGS\n2 STAT EXCLUDED\n3 DATE 1 JAN 2000\n0 TRLR\n", gedcom.Version55)
	if !hasNoteAtPath(report.Preserved, "Family @F1@ > SLGS > STAT", "EXCLUDED", "EXCLUDED") {
		t.Errorf("SLGS.STAT EXCLUDED to 5.5 not reported: %+v", report.Preserved)
	}
}

// TestDowngradeDropsPointerLinkTitle: 5.5.1 gives TITL only to an inline
// multimedia link, and every 7.0 link is a pointer, so its TITL is dropped
// and reported.
func TestDowngradeDropsPointerLinkTitle(t *testing.T) {
	_, report, out := convertText(t, v7Head+"0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n0 @I1@ INDI\n1 OBJE @O1@\n2 TITL Portrait\n0 TRLR\n", gedcom.Version551)
	if strings.Contains(out, "TITL Portrait") {
		t.Errorf("pointer link TITL kept:\n%s", out)
	}
	if !hasDropped(report, "Individual @I1@ > OBJE > TITL") || !hasDataLoss(report, "OBJE.TITL structures", "@I1@") {
		t.Errorf("TITL drop not reported: %+v / %+v", report.Dropped, report.DataLoss)
	}
}

// TestDowngradeReportsUnmappedMediaType: a media type with no legacy format
// is kept and reported.
func TestDowngradeReportsUnmappedMediaType(t *testing.T) {
	_, report, out := convertText(t, v7Head+"0 @O1@ OBJE\n1 FILE a.mp3\n2 FORM audio/mp3\n0 TRLR\n", gedcom.Version551)
	if !strings.Contains(out, "2 FORM audio/mp3\n") {
		t.Errorf("FORM not kept:\n%s", out)
	}
	if !hasNoteAtPath(report.Preserved, "MediaObject @O1@ > FILE[0] > FORM", "audio/mp3", "audio/mp3") {
		t.Errorf("no Preserved note: %+v", report.Preserved)
	}
}
