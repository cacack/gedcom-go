package converter

import (
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/validator"
)

// TestMaximal70To551Grammar is issue #1044's criterion: the grammar check of
// the spec's maximal70.ged downgraded to 5.5.1 reports no error that lacks a
// matching report entry. Each error left is listed with the note that
// reports it; an error not listed, or a listed one gone, fails the test, so
// the list is kept exact.
func TestMaximal70To551Grammar(t *testing.T) {
	converted, report, err := Convert(decodeCorpus(t, "../testdata/gedcom-7.0/maximal70.ged"), gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	notes := map[string][]gedcom.ConversionNote{
		"Dropped":      report.Dropped,
		"Normalized":   report.Normalized,
		"Approximated": report.Approximated,
		"Preserved":    report.Preserved,
	}
	// Each remaining error (its message's start and record) and the report
	// note that matches it (channel, path, original).
	remaining := []struct {
		message, xref           string
		channel, path, original string
	}{
		{`STAT value "INFANT"`, "@I1@", "Preserved", "Individual @I1@ > CONL > STAT", "INFANT"},
		{"SLGC requires a FAMC", "@I1@", "Dropped", "Individual @I1@ > SLGC > FAMC", "FAMC @VOID@"},
		{"SLGC requires a FAMC", "@I1@", "Dropped", "Individual @I1@ > SLGC > FAMC", "FAMC @VOID@"},
		{`SEX value "X"`, "@I3@", "Preserved", "Individual @I3@ > SEX", "X"},
		{`FORM value "TXT"`, "@O1@", "Approximated", "MediaObject @O1@ > FILE[1] > FORM", "text/plain"},
		{`FORM value "audio/mp3"`, "@O1@", "Preserved", "MediaObject @O1@ > FILE[2] > FORM", "audio/mp3"},
		{`FORM value "TXT"`, "@O2@", "Approximated", "MediaObject @O2@ > FILE[0] > FORM", "text/plain"},
	}

	v := validator.NewWithOptions(&validator.ValidateOptions{CheckGrammar: true})
	var errs []validator.Issue
	for _, issue := range v.ValidateAll(converted) {
		if issue.Severity == validator.SeverityError {
			errs = append(errs, issue)
		}
	}
	for _, want := range remaining {
		i := slices.IndexFunc(errs, func(e validator.Issue) bool {
			return e.RecordXRef == want.xref && strings.Contains(e.Message, want.message)
		})
		if i < 0 {
			t.Errorf("no grammar error %q on %s; drop it from the list", want.message, want.xref)
			continue
		}
		errs = slices.Delete(errs, i, i+1)
		if !slices.ContainsFunc(notes[want.channel], func(n gedcom.ConversionNote) bool {
			return strings.HasSuffix(n.Path, want.path) && n.Original == want.original
		}) {
			t.Errorf("grammar error %q on %s has no %s note at %s for %q", want.message, want.xref, want.channel, want.path, want.original)
		}
	}
	for _, e := range errs {
		t.Errorf("grammar error with no report entry: %v", e)
	}
}

// TestMaximal70To55Grammar is issue #1075's criterion, #1044's for 5.5: the
// grammar check of the spec's maximal70.ged downgraded to 5.5 reports no
// error that lacks a matching report entry. As for 5.5.1, the list of errors
// left is kept exact.
func TestMaximal70To55Grammar(t *testing.T) {
	converted, report, err := Convert(decodeCorpus(t, "../testdata/gedcom-7.0/maximal70.ged"), gedcom.Version55)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	type entry struct{ message, xref, channel, path, original string }
	// The OBJE records become inline links in every structure that points
	// to them (demoteMediaRecords): @O1@'s three files and @O2@'s one, whose
	// JPEG is valid 5.5 and whose TXT and audio/mp3 are not.
	var remaining []entry
	for _, link := range []struct{ xref, path string }{
		{"@F1@", "Family @F1@ > OBJE"}, {"@F1@", "Family @F1@ > MARR > OBJE"},
		{"@I1@", "Individual @I1@ > OBJE"}, {"@I1@", "Individual @I1@ > DEAT > OBJE"},
		{"@S1@", "Source @S1@ > OBJE"},
	} {
		remaining = append(remaining,
			entry{`FORM value "TXT"`, link.xref, "Approximated", link.path + " > FORM", "text/plain"},
			entry{`FORM value "TXT"`, link.xref, "Approximated", link.path + " > FORM", "text/plain"},
			entry{`FORM value "audio/mp3"`, link.xref, "Preserved", link.path + " > FORM", "audio/mp3"})
	}
	for range 2 { // @U1@ points to @O1@ twice
		remaining = append(remaining,
			entry{`FORM value "TXT"`, "@U1@", "Approximated", "Submitter @U1@ > OBJE > FORM", "text/plain"},
			entry{`FORM value "audio/mp3"`, "@U1@", "Preserved", "Submitter @U1@ > OBJE > FORM", "audio/mp3"})
	}
	remaining = append(remaining,
		entry{`CHAR value "UTF-8"`, "", "Preserved", "Header > CHAR", "UTF-8"},
		entry{`STAT value "EXCLUDED"`, "@F1@", "Preserved", "Family @F1@ > SLGS > STAT", "EXCLUDED"},
		entry{`RESN value "confidential"`, "@I1@", "Preserved", "Individual @I1@ > RESN", "RESN CONFIDENTIAL, LOCKED"},
		entry{"SLGC requires a FAMC", "@I1@", "Dropped", "Individual @I1@ > SLGC > FAMC", "FAMC @VOID@"},
		entry{"SLGC requires a FAMC", "@I1@", "Dropped", "Individual @I1@ > SLGC > FAMC", "FAMC @VOID@"},
		entry{`SEX value "X"`, "@I3@", "Preserved", "Individual @I3@ > SEX", "X"},
		entry{`SEX value "U"`, "@I4@", "Preserved", "Individual @I4@ > SEX", "U"},
		entry{"REPO appears more than 1 time", "@S1@", "Preserved", "Source @S1@ > REPO", "REPO @R2@"},
	)
	notes := map[string][]gedcom.ConversionNote{
		"Dropped":      report.Dropped,
		"Normalized":   report.Normalized,
		"Approximated": report.Approximated,
		"Preserved":    report.Preserved,
	}

	v := validator.NewWithOptions(&validator.ValidateOptions{CheckGrammar: true})
	var errs []validator.Issue
	for _, issue := range v.ValidateAll(converted) {
		if issue.Severity == validator.SeverityError {
			errs = append(errs, issue)
		}
	}
	for _, want := range remaining {
		i := slices.IndexFunc(errs, func(e validator.Issue) bool {
			return e.RecordXRef == want.xref && strings.Contains(e.Message, want.message)
		})
		if i < 0 {
			t.Errorf("no grammar error %q on %q; drop it from the list", want.message, want.xref)
			continue
		}
		errs = slices.Delete(errs, i, i+1)
		if !slices.ContainsFunc(notes[want.channel], func(n gedcom.ConversionNote) bool {
			return n.Path == want.path && n.Original == want.original
		}) {
			t.Errorf("grammar error %q on %q has no %s note at %s for %q", want.message, want.xref, want.channel, want.path, want.original)
		}
	}
	for _, e := range errs {
		t.Errorf("grammar error with no report entry: %v", e)
	}
	for _, n := range report.Normalized {
		if n.Path == "Individual @I1@ > RESN" {
			t.Errorf("RESN confidential, not valid 5.5, reported as Normalized: %+v", n)
		}
	}
}
