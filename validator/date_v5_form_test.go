package validator

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/payloadgrammar"
)

// v5FormKeys returns the DATE_V5_FORM issues as comparable strings.
func v5FormKeys(issues []Issue) []string {
	var out []string
	for _, i := range issues {
		if i.Code != CodeDateV5Form {
			continue
		}
		v7, hasV7 := i.Details["v7"]
		if !hasV7 {
			v7 = "<none>"
		}
		out = append(out, fmt.Sprintf("%s %s line %d %s %q [%s] -> %q phrase %q",
			i.Severity, i.RecordXRef, i.LineNumber, i.Details["path"], i.Details["value"], i.Details["forms"], v7, i.Details["phrase"]))
	}
	return out
}

// v5FormBody holds one DATE per 5.5-only form, on lines 5 to 34 of a
// document with a three-line header.
var v5FormBody = []string{
	"1 BIRT", "2 DATE 21 FEB 1750/51", // line 6
	"1 DEAT", "2 DATE 44 BC", // line 8
	"1 BURI", "2 DATE 44 B.C.", // line 10
	"1 CHR", "2 DATE 44 b.c.e.", // line 12
	"1 BAPM", "2 DATE @#DJULIAN@ 1 JAN 1700", // line 14
	"1 RESI", "2 DATE (unknown)", // line 16
	"1 EVEN", "2 DATE INT 1850 (about then)", // line 18
	"1 CENS", "2 DATE INT @#DFRENCH R@ 1 VEND 1 (an I)", // line 20
	"1 GRAD", "2 DATE INT 1850", // line 22
	"1 OCCU Smith", "2 DATE BET @#DJULIAN@ 44 BC AND 1750/51", // line 24
	"1 RETI", "2 DATE 44 BCE", // line 26: 7.0 form, not reported
	"1 NATU", "2 DATE @#DJULIAN@ BET 1 JAN 1700 AND 1701", // line 28
	"1 EMIG", "2 DATE @#DJULIAN@ FROM 1700 TO @#DGREGORIAN@ 1750", // line 30
	"1 IMMI", "2 DATE @#DJULIAN@1 JAN 1700", // line 32
	"1 PROB", "2 DATE @#DJULIAN@ INT 1700 (x)", // line 34
}

// v5FormWant is what a 7.0 document holding v5FormBody reports.
var v5FormWant = []string{
	`WARNING @I1@ line 6 BIRT.DATE "21 FEB 1750/51" [dual year] -> "<none>" phrase ""`,
	`WARNING @I1@ line 8 DEAT.DATE "44 BC" [B.C. epoch] -> "44 BCE" phrase ""`,
	`WARNING @I1@ line 10 BURI.DATE "44 B.C." [B.C. epoch] -> "44 BCE" phrase ""`,
	`WARNING @I1@ line 12 CHR.DATE "44 b.c.e." [B.C. epoch] -> "44 BCE" phrase ""`,
	`WARNING @I1@ line 14 BAPM.DATE "@#DJULIAN@ 1 JAN 1700" [calendar escape] -> "JULIAN 1 JAN 1700" phrase ""`,
	`WARNING @I1@ line 16 RESI.DATE "(unknown)" [date phrase] -> "" phrase "unknown"`,
	`WARNING @I1@ line 18 EVEN.DATE "INT 1850 (about then)" [INT date] -> "1850" phrase "about then"`,
	`WARNING @I1@ line 20 CENS.DATE "INT @#DFRENCH R@ 1 VEND 1 (an I)" [INT date, calendar escape] -> "FRENCH_R 1 VEND 1" phrase "an I"`,
	`WARNING @I1@ line 22 GRAD.DATE "INT 1850" [INT date] -> "1850" phrase ""`,
	`WARNING @I1@ line 24 OCCU.DATE "BET @#DJULIAN@ 44 BC AND 1750/51" [dual year, calendar escape, B.C. epoch] -> "<none>" phrase ""`,
	`WARNING @I1@ line 28 NATU.DATE "@#DJULIAN@ BET 1 JAN 1700 AND 1701" [calendar escape] -> "BET JULIAN 1 JAN 1700 AND JULIAN 1701" phrase ""`,
	`WARNING @I1@ line 30 EMIG.DATE "@#DJULIAN@ FROM 1700 TO @#DGREGORIAN@ 1750" [calendar escape] -> "FROM JULIAN 1700 TO GREGORIAN 1750" phrase ""`,
	`WARNING @I1@ line 32 IMMI.DATE "@#DJULIAN@1 JAN 1700" [calendar escape] -> "JULIAN 1 JAN 1700" phrase ""`,
	`WARNING @I1@ line 34 PROB.DATE "@#DJULIAN@ INT 1700 (x)" [INT date, calendar escape] -> "JULIAN 1700" phrase "x"`,
}

// TestDateV5FormV7MatchesGrammar pins that every 7.0 form DATE_V5_FORM
// gives for v5FormBody is a DateValue the GEDCOM 7.0 ABNF accepts.
func TestDateV5FormV7MatchesGrammar(t *testing.T) {
	o := payloadgrammar.Load(t)
	doc := writtenFormDoc(t, writtenHead70, v5FormBody...)
	for _, issue := range FilterByCode(New().ValidateAll(doc), CodeDateV5Form) {
		if v7, ok := issue.Details["v7"]; ok && !o.Accepts(payloadgrammar.DateValue, v7) {
			t.Errorf("%q: v7 %q is not a 7.0 DateValue", issue.Details["value"], v7)
		}
	}
}

// TestDateV5FormExactSlot pins that a DateExact slot (HEAD.DATE,
// HEAD.SOUR.DATA.DATE, CHAN.DATE, CREA.DATE) gets no 7.0 form: 7.0 takes
// only an exact Gregorian date there, with no calendar, epoch or PHRASE.
func TestDateV5FormExactSlot(t *testing.T) {
	head := append(append([]string{}, writtenHead70...),
		"1 DATE @#DJULIAN@ 1 JAN 1700",               // line 4
		"1 SOUR X", "2 DATA D", "3 DATE 1 JAN 44 BC", // line 7
	)
	doc := writtenFormDoc(t, head,
		"1 CHAN", "2 DATE INT 1 JAN 1850 (y)", // line 10
		"1 CREA", "2 DATE @#DGREGORIAN@ 1 JAN 1850", // line 12
		"1 BIRT", "2 DATE 1 JAN 44 BC", // line 14: not exact
	)
	want := []string{
		`WARNING  line 4 DATE "@#DJULIAN@ 1 JAN 1700" [calendar escape] -> "<none>" phrase ""`,
		`WARNING  line 7 SOUR.DATA.DATE "1 JAN 44 BC" [B.C. epoch] -> "<none>" phrase ""`,
		`WARNING @I1@ line 10 CHAN.DATE "INT 1 JAN 1850 (y)" [INT date] -> "<none>" phrase ""`,
		`WARNING @I1@ line 12 CREA.DATE "@#DGREGORIAN@ 1 JAN 1850" [calendar escape] -> "<none>" phrase ""`,
		`WARNING @I1@ line 14 BIRT.DATE "1 JAN 44 BC" [B.C. epoch] -> "1 JAN 44 BCE" phrase ""`,
	}
	issues := FilterByCode(validateDates(doc), CodeDateV5Form)
	if got := v5FormKeys(issues); !slices.Equal(got, want) {
		t.Errorf("issues =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	const exactMsg = `CHAN date "INT 1 JAN 1850 (y)" uses a form GEDCOM 7.0 removed (INT date); 7.0 takes only an exact Gregorian date here`
	if !slices.ContainsFunc(issues, func(i Issue) bool { return i.Message == exactMsg }) {
		t.Errorf("no issue with message %q", exactMsg)
	}
	// A header built in code, with no Tags, is judged as HEAD.DATE.
	typed := &gedcom.Document{Header: &gedcom.Header{Version: gedcom.Version70, Date: "1 JAN 44 BC"}}
	if got := v5FormKeys(validateDates(typed)); !slices.Equal(got, []string{`WARNING  line 0 DATE "1 JAN 44 BC" [B.C. epoch] -> "<none>" phrase ""`}) {
		t.Errorf("typed header issues = %v", got)
	}
}

// TestDateV5FormReported pins issue #986: in a 7.0 document a DATE holding a
// form 7.0 removed is a DATE_V5_FORM warning naming the forms, with its line,
// the value as written and the 7.0 form where one exists.
func TestDateV5FormReported(t *testing.T) {
	doc := writtenFormDoc(t, writtenHead70, v5FormBody...)
	if got := v5FormKeys(New().ValidateAll(doc)); !slices.Equal(got, v5FormWant) {
		t.Errorf("issues =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(v5FormWant, "\n"))
	}

	messages := map[string]string{
		"44 BC":                 `DEAT date "44 BC" uses a form GEDCOM 7.0 removed (B.C. epoch); 7.0 writes "44 BCE"`,
		"21 FEB 1750/51":        `BIRT date "21 FEB 1750/51" uses a form GEDCOM 7.0 removed (dual year); 7.0 has no form for it`,
		"(unknown)":             `RESI date "(unknown)" uses a form GEDCOM 7.0 removed (date phrase); 7.0 writes an empty DATE with PHRASE "unknown"`,
		"INT 1850 (about then)": `EVEN date "INT 1850 (about then)" uses a form GEDCOM 7.0 removed (INT date); 7.0 writes "1850" with PHRASE "about then"`,
	}
	for _, issue := range FilterByCode(New().ValidateAll(doc), CodeDateV5Form) {
		if want, ok := messages[issue.Details["value"]]; ok && issue.Message != want {
			t.Errorf("message = %q, want %q", issue.Message, want)
		}
	}
}

// TestDateV5FormOnly70 pins that a 5.5, 5.5.1 or unknown-version document
// gets no DATE_V5_FORM for the same values.
func TestDateV5FormOnly70(t *testing.T) {
	for name, head := range map[string][]string{
		"5.5":             {"0 HEAD", "1 GEDC", "2 VERS 5.5", "1 CHAR UTF-8"},
		"5.5.1":           writtenHead551,
		"no GEDC.VERS":    {"0 HEAD", "1 CHAR UTF-8"},
		"unknown version": {"0 HEAD", "1 GEDC", "2 VERS 9.9"},
	} {
		if got := v5FormKeys(strictAll(writtenFormDoc(t, head, v5FormBody...))); len(got) != 0 {
			t.Errorf("%s: issues = %v, want none", name, got)
		}
	}
}

// TestDateV5FormStreaming pins that the StreamingValidator, given Version
// 7.0, reports what ValidateAll reports, and nothing without it.
func TestDateV5FormStreaming(t *testing.T) {
	doc := writtenFormDoc(t, writtenHead70, v5FormBody...)
	stream := func(version gedcom.Version) []string {
		sv := NewStreamingValidator(StreamingOptions{Version: version})
		var issues []Issue
		for _, record := range doc.Records {
			issues = append(issues, sv.ValidateRecord(record)...)
		}
		return v5FormKeys(append(issues, sv.Finalize()...))
	}
	if got := stream(gedcom.Version70); !slices.Equal(got, v5FormWant) {
		t.Errorf("streaming 7.0 =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(v5FormWant, "\n"))
	}
	for _, v := range []gedcom.Version{"", gedcom.Version55, gedcom.Version551} {
		if got := stream(v); len(got) != 0 {
			t.Errorf("streaming %q = %v, want none", v, got)
		}
	}
}

// TestDateV5FormInvalidDateOnly pins that a value ParseDate rejects, or one
// that does not exist, is reported only as INVALID_DATE.
func TestDateV5FormInvalidDateOnly(t *testing.T) {
	doc := writtenFormDoc(t, writtenHead70,
		"1 BIRT", "2 DATE ABT 1850 (circa)",
		"1 DEAT", "2 DATE @#DROMAN@ 1700",
		"1 BURI", "2 DATE 30 FEB 1750/51",
	)
	issues := strictAll(doc)
	if got := v5FormKeys(issues); len(got) != 0 {
		t.Errorf("DATE_V5_FORM issues = %v, want none", got)
	}
	if n := len(FilterByCode(issues, CodeInvalidDate)); n != 3 {
		t.Errorf("INVALID_DATE issues = %d, want 3", n)
	}
}

// TestDateV5FormTypedEntity pins that a record built in code is judged on
// the Date string the encoder writes, and that HEAD.DATE is judged as well.
func TestDateV5FormTypedEntity(t *testing.T) {
	ind := &gedcom.Individual{
		XRef: "@I1@",
		Events: []*gedcom.Event{
			{Type: gedcom.EventBirth, Date: "@#DJULIAN@ 44 B.C."},
			{Type: gedcom.EventDeath, Date: "JULIAN 44 BCE"},
		},
	}
	doc := &gedcom.Document{
		Header:  &gedcom.Header{Version: gedcom.Version70, Date: "1 JAN 1750/51"},
		Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: ind}},
	}
	want := []string{
		`WARNING  line 0 DATE "1 JAN 1750/51" [dual year] -> "<none>" phrase ""`,
		`WARNING @I1@ line 0 BIRT.DATE "@#DJULIAN@ 44 B.C." [calendar escape, B.C. epoch] -> "JULIAN 44 BCE" phrase ""`,
	}
	if got := v5FormKeys(validateDates(doc)); !slices.Equal(got, want) {
		t.Errorf("issues =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
