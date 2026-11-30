package validator

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// writtenFormDoc decodes a document whose header lines are head and whose
// INDI @I1@ (line len(head)+1) carries body.
func writtenFormDoc(t *testing.T, head []string, body ...string) *gedcom.Document {
	t.Helper()
	lines := append(append([]string{}, head...), "0 @I1@ INDI")
	lines = append(append(lines, body...), "0 TRLR")
	doc, err := decoder.Decode(strings.NewReader(strings.Join(lines, "\n") + "\n"))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	return doc
}

var (
	writtenHead70  = []string{"0 HEAD", "1 GEDC", "2 VERS 7.0"}
	writtenHead551 = []string{"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8"}
)

// writtenFormKeys returns the DATE_CASE and DATE_LEADING_ZERO issues as
// comparable strings.
func writtenFormKeys(issues []Issue) []string {
	var out []string
	for _, i := range issues {
		if i.Code != CodeDateCase && i.Code != CodeDateLeadingZero {
			continue
		}
		out = append(out, fmt.Sprintf("%s %s %s line %d %s %q -> %q",
			i.Severity, i.Code, i.RecordXRef, i.LineNumber, i.Details["path"], i.Details["value"], i.Details["written"]))
	}
	return out
}

func strictAll(doc *gedcom.Document) []Issue {
	return NewWithConfig(&ValidatorConfig{Strictness: StrictnessStrict}).ValidateAll(doc)
}

// TestDateWrittenFormReported pins issue #983: in a 7.0 document a DATE that
// parses but is not in capitals is a DATE_CASE warning and one with a leading
// zero a DATE_LEADING_ZERO info, each with its line, value and written form.
func TestDateWrittenFormReported(t *testing.T) {
	doc := writtenFormDoc(t, writtenHead70,
		"1 BIRT", "2 DATE 07 Jun 1882", // line 6
		"1 DEAT", "2 DATE abt 1923", // line 8
		"1 BURI", "2 DATE 7 JUN 1882",
		"1 CHR", "2 DATE ABT 1923",
		"1 RESI", "2 DATE FROM 1900 TO 1910",
		"1 EVEN", "2 DATE INT 1900 (about then)",
		"1 OCCU Smith", "2 DATE 31 feb 1900", // INVALID_DATE only
		"1 CENS", "2 SOUR @S1@", "3 DATA", "4 DATE bet 0900 and 1910", // line 22
	)
	got := writtenFormKeys(strictAll(doc))
	want := []string{
		`WARNING DATE_CASE @I1@ line 6 BIRT.DATE "07 Jun 1882" -> "7 JUN 1882"`,
		`INFO DATE_LEADING_ZERO @I1@ line 6 BIRT.DATE "07 Jun 1882" -> "7 JUN 1882"`,
		`WARNING DATE_CASE @I1@ line 8 DEAT.DATE "abt 1923" -> "ABT 1923"`,
		`WARNING DATE_CASE @I1@ line 22 CENS.SOUR.DATA.DATE "bet 0900 and 1910" -> "BET 900 AND 1910"`,
		`INFO DATE_LEADING_ZERO @I1@ line 22 CENS.SOUR.DATA.DATE "bet 0900 and 1910" -> "BET 900 AND 1910"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("issues =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	issues := FilterByCode(strictAll(doc), CodeDateCase)
	if len(issues) == 0 || issues[0].Message != `BIRT date "07 Jun 1882" is not in capitals as GEDCOM 7.0 writes it: "7 JUN 1882"` {
		t.Errorf("DATE_CASE message = %v", issues)
	}
	if n := len(FilterByCode(strictAll(doc), CodeInvalidDate)); n != 1 {
		t.Errorf("INVALID_DATE issues = %d, want 1 (31 feb 1900)", n)
	}
	// The default strictness keeps the warning and drops the info.
	wantNormal := []string{want[0], want[2], want[3]}
	if got := writtenFormKeys(New().ValidateAll(doc)); !slices.Equal(got, wantNormal) {
		t.Errorf("StrictnessNormal issues =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(wantNormal, "\n"))
	}
}

// TestDateWrittenFormGrammarOverlap pins the overlap FEATURES.md documents:
// with CheckGrammar on, an exact date in CHAN.DATE not in capitals is both an
// INVALID_PAYLOAD error (the grammar check) and a DATE_CASE warning.
func TestDateWrittenFormGrammarOverlap(t *testing.T) {
	doc := writtenFormDoc(t, writtenHead70, "1 NAME John /Doe/", "1 CHAN", "2 DATE 1 jan 2020")
	issues := NewWithConfig(&ValidatorConfig{CheckGrammar: true}).ValidateAll(doc)
	if n := len(FilterByCode(issues, CodeInvalidPayload)); n != 1 {
		t.Errorf("INVALID_PAYLOAD issues = %d, want 1", n)
	}
	want := []string{`WARNING DATE_CASE @I1@ line 7 CHAN.DATE "1 jan 2020" -> "1 JAN 2020"`}
	if got := writtenFormKeys(issues); !slices.Equal(got, want) {
		t.Errorf("written-form issues = %v, want %v", got, want)
	}
}

// TestDateWrittenFormOnly70 pins that a 5.5.1 document, and one with no known
// version, gets neither code for the same values.
func TestDateWrittenFormOnly70(t *testing.T) {
	body := []string{"1 BIRT", "2 DATE 07 Jun 1882", "1 DEAT", "2 DATE abt 1923"}
	for name, head := range map[string][]string{
		"5.5.1":           writtenHead551,
		"no GEDC.VERS":    {"0 HEAD", "1 CHAR UTF-8"},
		"unknown version": {"0 HEAD", "1 GEDC", "2 VERS 9.9"},
	} {
		if got := writtenFormKeys(strictAll(writtenFormDoc(t, head, body...))); len(got) != 0 {
			t.Errorf("%s: issues = %v, want none", name, got)
		}
	}
	ind := &gedcom.Individual{XRef: "@I1@", Events: []*gedcom.Event{{Type: gedcom.EventBirth, Date: "07 Jun 1882"}}}
	noHeader := &gedcom.Document{Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: ind}}}
	if got := writtenFormKeys(validateDates(noHeader)); len(got) != 0 {
		t.Errorf("no header: issues = %v, want none", got)
	}
}

// TestDateWrittenFormStreaming pins that the StreamingValidator, given
// Version 7.0, reports what ValidateAll reports, and nothing without it.
func TestDateWrittenFormStreaming(t *testing.T) {
	doc := writtenFormDoc(t, writtenHead70,
		"1 BIRT", "2 DATE 07 Jun 1882",
		"1 DEAT", "2 DATE abt 1923",
		"1 BURI", "2 DATE FROM 1900 TO 1910",
	)
	stream := func(version gedcom.Version) []string {
		sv := NewStreamingValidator(StreamingOptions{Strictness: StrictnessStrict, Version: version})
		var issues []Issue
		for _, record := range doc.Records {
			issues = append(issues, sv.ValidateRecord(record)...)
		}
		return writtenFormKeys(append(issues, sv.Finalize()...))
	}
	all := writtenFormKeys(strictAll(doc))
	if len(all) != 3 {
		t.Fatalf("ValidateAll issues = %v, want 3", all)
	}
	if got := stream(gedcom.Version70); !slices.Equal(got, all) {
		t.Errorf("streaming 7.0 = %v, want %v", got, all)
	}
	for _, v := range []gedcom.Version{"", gedcom.Version551} {
		if got := stream(v); len(got) != 0 {
			t.Errorf("streaming %q = %v, want none", v, got)
		}
	}
}

// TestDateWrittenFormTypedEntity pins that a record built in code is judged
// on the Date string the encoder writes, not on its ParsedDate's Original,
// and that HEAD.DATE is judged as well.
func TestDateWrittenFormTypedEntity(t *testing.T) {
	parsed, err := gedcom.ParseDate("7 JUN 1882")
	if err != nil {
		t.Fatal(err)
	}
	ind := &gedcom.Individual{
		XRef: "@I1@",
		Events: []*gedcom.Event{
			{Type: gedcom.EventBirth, Date: "07 Jun 1882", ParsedDate: parsed},
			{Type: gedcom.EventDeath, Date: "abt 1923"},
			{Type: gedcom.EventBurial, ParsedDate: parsed},
		},
	}
	doc := &gedcom.Document{
		Header:  &gedcom.Header{Version: gedcom.Version70, Date: "1 jan 2020"},
		Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: ind}},
	}
	got := writtenFormKeys(validateDates(doc))
	want := []string{
		`WARNING DATE_CASE  line 0 DATE "1 jan 2020" -> "1 JAN 2020"`,
		`WARNING DATE_CASE @I1@ line 0 BIRT.DATE "07 Jun 1882" -> "7 JUN 1882"`,
		`INFO DATE_LEADING_ZERO @I1@ line 0 BIRT.DATE "07 Jun 1882" -> "7 JUN 1882"`,
		`WARNING DATE_CASE @I1@ line 0 DEAT.DATE "abt 1923" -> "ABT 1923"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("issues =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestInvalidDateValueWithoutOriginal pins that a ParsedDate built in code
// with no Original is reported under the Date string that holds it.
func TestInvalidDateValueWithoutOriginal(t *testing.T) {
	ind := &gedcom.Individual{
		XRef:   "@I1@",
		Events: []*gedcom.Event{{Type: gedcom.EventBirth, Date: "31 FEB 1900", ParsedDate: &gedcom.Date{Day: 31, Month: 2, Year: 1900}}},
	}
	doc := &gedcom.Document{Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: ind}}}
	got := validateDates(doc)
	if len(got) != 1 || got[0].Code != CodeInvalidDate || got[0].Details["value"] != "31 FEB 1900" {
		t.Errorf("issues = %v, want one INVALID_DATE with value 31 FEB 1900", got)
	}
}
