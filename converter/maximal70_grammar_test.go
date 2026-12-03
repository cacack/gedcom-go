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
		{`TYPE value "Portrait"`, "@O1@", "Normalized", "MediaObject @O1@ > FILE > FORM > TYPE", "MEDI OTHER + PHRASE Portrait"},
		{`TYPE value "Transcript"`, "@O1@", "Normalized", "MediaObject @O1@ > FILE > FORM > TYPE", "MEDI OTHER + PHRASE Transcript"},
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
