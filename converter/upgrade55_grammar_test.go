package converter

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/validator"
)

// Tests for issue #1091: 5.5 -> 5.5.1 and 5.5 -> 7.0 output failed the target
// grammar with nothing in the report to say so.

const v55Head = "0 HEAD\n1 SOUR Test\n1 GEDC\n2 VERS 5.5\n2 FORM LINEAGE-LINKED\n1 CHAR ASCII\n"

// grammarErrors returns the grammar errors doc has, as "CODE tag" strings.
func grammarErrors(doc *gedcom.Document) []string {
	v := validator.NewWithOptions(&validator.ValidateOptions{CheckGrammar: true})
	var errs []string
	for _, issue := range v.ValidateAll(doc) {
		if issue.Severity == validator.SeverityError {
			errs = append(errs, issue.Code+" "+issue.Details["tag"])
		}
	}
	return errs
}

// TestUpgrade55To551ReportsOrdinanceStatus: a STAT value 5.5 defines for its
// ordinance and 5.5.1 does not (CLEARED, QUALIFIED, CONL INFANT) is kept, a
// Preserved note and data loss; one 5.5 does not define either is a
// Preserved note only; a valid one is not reported.
func TestUpgrade55To551ReportsOrdinanceStatus(t *testing.T) {
	_, report, out := convertText(t, v55Head+`0 @I1@ INDI
1 BAPL
2 STAT CLEARED
1 CONL
2 STAT INFANT
1 ENDL
2 STAT QUALIFIED
1 SLGC
2 STAT COMPLETED
0 @F1@ FAM
1 SLGS
2 STAT BOGUS
0 TRLR
`, gedcom.Version551)
	for _, kept := range []string{"2 STAT CLEARED\n", "2 STAT INFANT\n", "2 STAT QUALIFIED\n", "2 STAT BOGUS\n"} {
		if !strings.Contains(out, kept) {
			t.Errorf("%q not kept:\n%s", kept, out)
		}
	}
	for _, want := range [][2]string{
		{"Individual @I1@ > BAPL > STAT", "CLEARED"},
		{"Individual @I1@ > CONL > STAT", "INFANT"},
		{"Individual @I1@ > ENDL > STAT", "QUALIFIED"},
		{"Family @F1@ > SLGS > STAT", "BOGUS"},
	} {
		if !hasNoteAtPath(report.Preserved, want[0], want[1], want[1]) {
			t.Errorf("no Preserved note at %s for %s: %+v", want[0], want[1], report.Preserved)
		}
	}
	if hasNoteAtPath(report.Preserved, "Individual @I1@ > SLGC > STAT", "COMPLETED", "COMPLETED") {
		t.Error("SLGC.STAT COMPLETED, valid 5.5.1, reported")
	}
	if !hasDataLoss(report, "Enumerated values", "@I1@") {
		t.Errorf("no Enumerated values data loss for @I1@: %+v", report.DataLoss)
	}
	if hasDataLoss(report, "Enumerated values", "@F1@") {
		t.Error("BOGUS, not valid 5.5 either, counted as data loss")
	}
}

// TestUpgrade55To551NestsMediaForms: a 5.5 inline link's FORM moves under its
// FILE, respelled in 5.5.1 (jpeg -> jpg), and a record's FORM and TITL under
// its FILE, each a Normalized note, so the output passes the 5.5.1 grammar.
func TestUpgrade55To551NestsMediaForms(t *testing.T) {
	converted, report, out := convertText(t, v55Head+`0 @I1@ INDI
1 BIRT
2 OBJE
3 FORM jpeg
3 TITL Portrait
3 FILE a.jpg
0 @O1@ OBJE
1 FORM tiff
1 TITL Scan
1 FILE b.tif
0 TRLR
`, gedcom.Version551)
	for _, want := range []string{
		"2 OBJE\n3 TITL Portrait\n3 FILE a.jpg\n4 FORM jpg\n",
		"0 @O1@ OBJE\n1 FILE b.tif\n2 FORM tif\n2 TITL Scan\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if !hasNoteAtPath(report.Normalized, "Individual @I1@ > BIRT > OBJE > FILE", "OBJE FORM beside FILE", "FORM under FILE") {
		t.Errorf("inline nesting not reported: %+v", report.Normalized)
	}
	if !hasNoteAtPath(report.Normalized, "MediaObject @O1@ > FILE", "OBJE record FORM/TITL beside FILE", "FORM/TITL under FILE") {
		t.Errorf("record nesting not reported: %+v", report.Normalized)
	}
	respelled := map[string]bool{}
	for _, n := range report.Normalized {
		respelled[n.Original+" -> "+n.Result] = true
	}
	if !respelled["jpeg -> jpg"] || !respelled["tiff -> tif"] {
		t.Errorf("respelling not reported: %+v", report.Normalized)
	}
	if errs := grammarErrors(converted); len(errs) > 0 {
		t.Errorf("5.5.1 grammar errors: %v", errs)
	}
}

// TestUpgrade55To551DropsForeignStructures: what 5.5 defines and 5.5.1 does
// not (a family event's AGE, ASSO.TYPE, a note's or place's citation, an
// inline link's NOTE, a record's BLOB and chained OBJE) is dropped as on an
// upgrade to 7.0, each a Dropped note and data loss.
func TestUpgrade55To551DropsForeignStructures(t *testing.T) {
	converted, report, out := convertText(t, v55Head+`0 @I1@ INDI
1 ASSO @I2@
2 TYPE INDI
2 RELA friend
1 BIRT
2 OBJE
3 FORM jpg
3 FILE a.jpg
3 NOTE Seen
0 @I2@ INDI
0 @F1@ FAM
1 MARR
2 AGE 30y
2 PLAC Here
3 SOUR @S1@
2 NOTE Said
3 SOUR @S1@
2 NOTE @N1@
3 SOUR @S1@
0 @S1@ SOUR
0 @N1@ NOTE Shared
0 @O1@ OBJE
1 FORM wav
1 BLOB
2 CONT abc
1 OBJE @O2@
0 @O2@ OBJE
1 FILE c.wav
2 FORM wav
0 TRLR
`, gedcom.Version551)
	for _, gone := range []string{"2 TYPE INDI", "2 AGE 30y", "3 SOUR @S1@", "3 NOTE Seen", "1 BLOB", "1 OBJE @O2@", "1 FORM wav\n1"} {
		if strings.Contains(out, gone) {
			t.Errorf("%q kept:\n%s", gone, out)
		}
	}
	for _, path := range []string{
		"Individual @I1@ > ASSO > TYPE",
		"Individual @I1@ > BIRT > OBJE > NOTE",
		"Family @F1@ > MARR > AGE",
		"Family @F1@ > MARR > PLAC > SOUR",
		"Family @F1@ > MARR > NOTE > SOUR",
		"MediaObject @O1@ > FORM",
		"MediaObject @O1@ > BLOB",
		"MediaObject @O1@ > OBJE",
	} {
		found := false
		for _, n := range report.Dropped {
			found = found || n.Path == path
		}
		if !found {
			t.Errorf("no Dropped note at %s: %+v", path, report.Dropped)
		}
	}
	for _, d := range [][2]string{{"ASSO.TYPE structures", "@I1@"}, {"MARR.AGE structures", "@F1@"}, {"OBJE.BLOB structures", "@O1@"}} {
		if !hasDataLoss(report, d[0], d[1]) {
			t.Errorf("no data loss %s for %s: %+v", d[0], d[1], report.DataLoss)
		}
	}
	// @O1@ is left with no FILE, which is reported (TestUpgradeReportsMissingRequired).
	if errs := grammarErrors(converted); strings.Join(errs, ",") != "MISSING_REQUIRED_SUBSTRUCTURE FILE" {
		t.Errorf("5.5.1 grammar errors: %v", errs)
	}
}

// TestUpgrade55To70DropsSourceUnderSharedNotePointer: a 5.5 NOTE pointer
// becomes a 7.0 SNOTE, which has no substructures, so its SOUR is dropped and
// reported; an inline NOTE's SOUR, which 7.0 defines, is kept.
func TestUpgrade55To70DropsSourceUnderSharedNotePointer(t *testing.T) {
	converted, report, out := convertText(t, v55Head+`0 @F1@ FAM
1 MARR
2 NOTE @N1@
3 SOUR @S1@
2 NOTE Said
3 SOUR @S1@
0 @S1@ SOUR
0 @N1@ NOTE Shared
0 TRLR
`, gedcom.Version70)
	if !strings.Contains(out, "2 SNOTE @N1@\n2 NOTE Said\n3 SOUR @S1@\n") {
		t.Errorf("SNOTE's SOUR kept or inline NOTE's SOUR lost:\n%s", out)
	}
	found := false
	for _, n := range report.Dropped {
		found = found || n.Path == "Family @F1@ > MARR > SNOTE > SOUR"
	}
	if !found {
		t.Errorf("no Dropped note for the SNOTE's SOUR: %+v", report.Dropped)
	}
	if !hasDataLoss(report, "SNOTE.SOUR structures", "@F1@") {
		t.Errorf("no SNOTE.SOUR data loss: %+v", report.DataLoss)
	}
	if errs := grammarErrors(converted); len(errs) > 0 {
		t.Errorf("7.0 grammar errors: %v", errs)
	}
}

// TestUpgradeReportsMissingRequired: a REPO record with no NAME, an OBJE
// record with no FILE (a 5.5 BLOB record) and an ordinance STAT with no DATE
// are kept and are each a Preserved note at the missing structure's path, on
// an upgrade from 5.5 to 5.5.1 and to 7.0, from Tags and from entities.
func TestUpgradeReportsMissingRequired(t *testing.T) {
	want := []string{
		"Family @F1@ > SLGS > STAT > DATE",
		"Repository @R1@ > NAME",
		"MediaObject @O1@ > FILE",
	}
	check := func(t *testing.T, report *gedcom.ConversionReport) {
		t.Helper()
		var got []string
		for _, n := range report.Preserved {
			if strings.Contains(n.Reason, "requires") {
				got = append(got, n.Path)
			}
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("Preserved notes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	for _, target := range []gedcom.Version{gedcom.Version551, gedcom.Version70} {
		t.Run(target.String(), func(t *testing.T) {
			converted, report, _ := convertText(t, v55Head+`0 @F1@ FAM
1 SLGS
2 STAT SUBMITTED
1 SLGS
2 STAT SUBMITTED
3 DATE 1 JAN 2000
0 @R1@ REPO
0 @R2@ REPO
1 NAME Archive
0 @O1@ OBJE
1 BLOB
2 CONT abc
0 TRLR
`, target)
			check(t, report)
			var missing []string
			for _, e := range grammarErrors(converted) {
				if strings.HasPrefix(e, validator.CodeMissingRequiredSubstructure) {
					missing = append(missing, e)
				}
			}
			if len(missing) != len(want) {
				t.Errorf("missing-structure errors %v, want one per note", missing)
			}
		})
		t.Run(target.String()+"/entity", func(t *testing.T) {
			doc := &gedcom.Document{
				Header: &gedcom.Header{Version: gedcom.Version55},
				Records: []*gedcom.Record{
					{Type: gedcom.RecordTypeFamily, XRef: "@F1@", Entity: &gedcom.Family{XRef: "@F1@", LDSOrdinances: []*gedcom.LDSOrdinance{
						{Type: gedcom.LDSSealingSpouse, Status: "SUBMITTED"},
						{Type: gedcom.LDSSealingSpouse, Status: "SUBMITTED", StatusDate: "1 JAN 2000"},
					}}},
					{Type: gedcom.RecordTypeRepository, XRef: "@R1@", Entity: &gedcom.Repository{XRef: "@R1@"}},
					{Type: gedcom.RecordTypeRepository, XRef: "@R2@", Entity: &gedcom.Repository{XRef: "@R2@", Name: "Archive"}},
					{Type: gedcom.RecordTypeMedia, XRef: "@O1@", Entity: &gedcom.MediaObject{XRef: "@O1@"}},
				},
			}
			_, report, err := Convert(doc, target)
			if err != nil {
				t.Fatalf("Convert: %v", err)
			}
			check(t, report)
		})
	}
}

// TestUpgrade55To551ReportsOrdinanceStatusOnEntity: a record with no Tags has
// its typed ordinance statuses read.
func TestUpgrade55To551ReportsOrdinanceStatusOnEntity(t *testing.T) {
	doc := &gedcom.Document{
		Header: &gedcom.Header{Version: gedcom.Version55},
		Records: []*gedcom.Record{{Type: gedcom.RecordTypeIndividual, XRef: "@I1@", Entity: &gedcom.Individual{
			XRef:          "@I1@",
			LDSOrdinances: []*gedcom.LDSOrdinance{{Type: gedcom.LDSBaptism, Status: "CLEARED", StatusDate: "1 JAN 2000"}},
		}}},
	}
	_, report, err := Convert(doc, gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if !hasNoteAtPath(report.Preserved, "Individual @I1@ > BAPL > STAT", "CLEARED", "CLEARED") || !hasDataLoss(report, "Enumerated values", "@I1@") {
		t.Errorf("typed CLEARED not reported: %+v %+v", report.Preserved, report.DataLoss)
	}
}
