package converter

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/validator"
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

// Tests for issue #1094: 7.0 -> 5.x output the spec-path sweep found failing
// the target grammar with no report entry.

// grammarErrors returns the grammar check's errors on doc but the 5.5
// output's CHAR UTF-8, which every conversion to 5.5 keeps and reports.
func grammarErrors(doc *gedcom.Document) []validator.Issue {
	var errs []validator.Issue
	for _, issue := range validator.NewWithOptions(&validator.ValidateOptions{CheckGrammar: true}).ValidateAll(doc) {
		if issue.Severity == validator.SeverityError && issue.Details["tag"] != "CHAR" {
			errs = append(errs, issue)
		}
	}
	return errs
}

// TestDowngradeCitedEventOutsideV5Set: a citation's EVEN value 5.x's
// EVENT_TYPE_CITED_FROM lacks (DSCR, IDNO, NCHI, NMR, SSN, and FACT in 5.5)
// is kept and reported as an unmapped enumeration; one 5.x defines is not.
func TestDowngradeCitedEventOutsideV5Set(t *testing.T) {
	for _, tc := range []struct {
		target gedcom.Version
		value  string
		lost   bool
	}{
		{gedcom.Version551, "DSCR", true},
		{gedcom.Version55, "SSN", true},
		{gedcom.Version55, "FACT", true},
		{gedcom.Version551, "FACT", false},
		{gedcom.Version55, "BIRT", false},
	} {
		_, report, out := convertText(t, v7Head+"0 @F1@ FAM\n1 SOUR @S1@\n2 EVEN "+tc.value+"\n0 @S1@ SOUR\n0 TRLR\n", tc.target)
		if !strings.Contains(out, "2 EVEN "+tc.value+"\n") {
			t.Errorf("%s EVEN %s not kept:\n%s", tc.target, tc.value, out)
		}
		reported := hasNoteAtPath(report.Preserved, "Family @F1@ > SOUR > EVEN", tc.value, tc.value)
		if reported != tc.lost || hasDataLoss(report, "Enumerated values", "@F1@") != tc.lost {
			t.Errorf("%s EVEN %s: reported %v, want %v: %+v", tc.target, tc.value, reported, tc.lost, report.Preserved)
		}
	}
	// A source record's DATA.EVEN is a list of events, not a cited event.
	_, report, _ := convertText(t, v7Head+"0 @S1@ SOUR\n1 DATA\n2 EVEN DSCR\n0 TRLR\n", gedcom.Version551)
	if hasNoteAtPath(report.Preserved, "Source @S1@ > DATA > EVEN", "DSCR", "DSCR") {
		t.Errorf("DATA.EVEN reported as a cited event: %+v", report.Preserved)
	}
}

// TestDowngradeExactDateDigits: a 7.0 exact date's day and year take any
// number of digits, 5.x's 1-2 and 3-4, so a padded or short one is
// rewritten in the digits 5.x allows and reported, in Tags and the typed
// header and CHAN, and one with a year past 4 digits is kept and reported.
func TestDowngradeExactDateDigits(t *testing.T) {
	for _, target := range []gedcom.Version{gedcom.Version55, gedcom.Version551} {
		converted, report, out := convertText(t, v7Head+"1 DATE 9 FEB 23\n0 @F1@ FAM\n1 CHAN\n2 DATE 001 JAN 02000\n"+
			"0 @I1@ INDI\n1 CHAN\n2 DATE 05 JAN 2000\n"+
			"0 @I2@ INDI\n1 CHAN\n2 DATE 1 JAN 12000\n0 TRLR\n", target)
		for _, want := range []string{"1 DATE 9 FEB 023\n", "2 DATE 1 JAN 2000\n", "2 DATE 05 JAN 2000\n", "2 DATE 1 JAN 12000\n"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: no %q in:\n%s", target, want, out)
			}
		}
		for _, want := range []gedcom.ConversionNote{
			{Path: "Header > DATE", Original: "9 FEB 23", Result: "9 FEB 023"},
			{Path: "Family @F1@ > CHAN > DATE", Original: "001 JAN 02000", Result: "1 JAN 2000"},
		} {
			if !hasNoteAtPath(report.Normalized, want.Path, want.Original, want.Result) {
				t.Errorf("%s: no Normalized note %+v", target, want)
			}
		}
		if hasNoteAtPath(report.Normalized, "Individual @I1@ > CHAN > DATE", "05 JAN 2000", "5 JAN 2000") {
			t.Errorf("%s: valid 5.x exact date rewritten", target)
		}
		if !hasNoteAtPath(report.Preserved, "Individual @I2@ > CHAN > DATE", "1 JAN 12000", "1 JAN 12000") {
			t.Errorf("%s: 5-digit year not reported: %+v", target, report.Preserved)
		}
		if !hasTransformation(report, "DATE_EXACT_DIGITS_CONVERTED") {
			t.Errorf("%s: no DATE_EXACT_DIGITS_CONVERTED transformation", target)
		}
		if converted.Header.Date != "9 FEB 023" {
			t.Errorf("%s: typed header Date = %q", target, converted.Header.Date)
		}
	}

	// 5.5.1 alone gives an ordinance's STAT a DATE, which is DATE_EXACT.
	_, report, out := convertText(t, v7Head+"0 @I1@ INDI\n1 BAPL\n2 STAT COMPLETED\n3 DATE 1 JAN 68\n0 TRLR\n", gedcom.Version551)
	if !strings.Contains(out, "3 DATE 1 JAN 068\n") || !hasNoteAtPath(report.Normalized, "Individual @I1@ > BAPL > STAT > DATE", "1 JAN 68", "1 JAN 068") {
		t.Errorf("STAT.DATE not rewritten or reported: %+v\n%s", report.Normalized, out)
	}

	// A record with no Tags is written from its entity.
	doc := &gedcom.Document{
		Header: &gedcom.Header{Version: gedcom.Version70},
		Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual,
			Entity: &gedcom.Individual{XRef: "@I1@", ChangeDate: &gedcom.ChangeDate{Date: "1 JAN 02000"}}}},
	}
	converted, report, err := Convert(doc, gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	indi, _ := converted.Records[0].GetIndividual()
	if indi.ChangeDate.Date != "1 JAN 2000" || !hasNoteAtPath(report.Normalized, "Individual @I1@ > CHAN > DATE", "1 JAN 02000", "1 JAN 2000") {
		t.Errorf("typed CHAN date = %q, Normalized = %+v", indi.ChangeDate.Date, report.Normalized)
	}
}

// TestDowngradeAssociationType: 5.5 requires TYPE beneath ASSO, which 7.0
// does not have, so TYPE INDI is added on a conversion to 5.5 alone.
func TestDowngradeAssociationType(t *testing.T) {
	converted, report, out := convertText(t, v7Head+"0 @I1@ INDI\n1 ASSO @I2@\n2 ROLE WITN\n0 @I2@ INDI\n0 TRLR\n", gedcom.Version55)
	if !strings.Contains(out, "1 ASSO @I2@\n2 TYPE INDI\n2 RELA witness\n") || !hasTransformation(report, "ASSO_TYPE_ADDED") {
		t.Errorf("no TYPE INDI added:\n%s", out)
	}
	if errs := grammarErrors(converted); len(errs) > 0 {
		t.Errorf("grammar errors: %v", errs)
	}
	_, report, out = convertText(t, v7Head+"0 @I1@ INDI\n1 ASSO @I2@\n2 ROLE WITN\n0 @I2@ INDI\n0 TRLR\n", gedcom.Version551)
	if strings.Contains(out, "TYPE") || hasTransformation(report, "ASSO_TYPE_ADDED") {
		t.Errorf("TYPE added for 5.5.1:\n%s", out)
	}
}

// TestDowngradeEmptiedRecordNotWrittenFromEntity: a record every tag of
// which is removed is written from its entity, which must not write back
// what was removed (an INDI.FACT for 5.5, a NO, a FAM.ASSO) nor keep the OBJE
// record it pointed to as still pointed to.
func TestDowngradeEmptiedRecordNotWrittenFromEntity(t *testing.T) {
	const media = "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n"
	for _, records := range []string{
		"0 @I1@ INDI\n1 FACT x\n2 TYPE t\n2 OBJE @O1@\n",
		"0 @I1@ INDI\n1 NO BIRT\n2 SOUR @S1@\n3 OBJE @O1@\n0 @S1@ SOUR\n",
		"0 @F1@ FAM\n1 ASSO @I2@\n2 ROLE WITN\n2 SOUR @S1@\n3 OBJE @O1@\n0 @I2@ INDI\n0 @S1@ SOUR\n",
	} {
		converted, report, out := convertText(t, v7Head+records+media+"0 TRLR\n", gedcom.Version55)
		for _, gone := range []string{"FACT", "NO BIRT", "ASSO", "@O1@"} {
			if strings.Contains(out, gone) {
				t.Errorf("%q written:\n%s", gone, out)
			}
		}
		if !hasDropped(report, "MediaObject @O1@") {
			t.Errorf("OBJE record drop not reported: %+v", report.Dropped)
		}
		if errs := grammarErrors(converted); len(errs) > 0 {
			t.Errorf("grammar errors: %v\n%s", errs, out)
		}
	}
}
