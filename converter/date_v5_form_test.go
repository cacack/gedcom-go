package converter

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/validator"
)

// v5FormEvents holds one 5.5.1 DATE per event tag: forms the converter
// rewrites for 7.0, and a dual year, which it leaves as written.
var v5FormEvents = []struct{ tag, value string }{
	{"BIRT", "21 FEB 1750/51"},
	{"DEAT", "44 B.C."},
	{"BURI", "@#DJULIAN@ 1 JAN 1700"},
	{"CHR", "@#DJULIAN@ 44 BC"},
	{"RESI", "(unknown)"},
	{"EVEN", "INT 1850 (about then)"},
	{"GRAD", "INT 1850"},
	{"CENS", "INT @#DFRENCH R@ 1 VEND 1 (an I)"},
}

// v5FormText returns a document of version vers holding v5FormEvents and a
// CHAN.DATE INT date.
func v5FormText(vers string) string {
	lines := []string{"0 HEAD", "1 GEDC", "2 VERS " + vers, "1 CHAR UTF-8", "0 @I1@ INDI"}
	for _, e := range v5FormEvents {
		lines = append(lines, "1 "+e.tag, "2 DATE "+e.value)
	}
	lines = append(lines, "1 CHAN", "2 DATE INT 1 JAN 1850 (y)", "0 TRLR")
	return strings.Join(lines, "\n") + "\n"
}

// TestConvertDateV5FormLeftAsWritten pins the api-stability row for #986:
// converting 5.5.1 to 7.0 rewrites escapes, epochs and movable phrases, but
// leaves a dual year and a CHAN.DATE INT date as written, so
// ValidationIssues holds a DATE_V5_FORM warning for exactly those two.
func TestConvertDateV5FormLeftAsWritten(t *testing.T) {
	_, report, err := Convert(decodeText(t, v5FormText("5.5.1")), gedcom.Version70)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	var got []string
	for _, issue := range report.ValidationIssues {
		if strings.Contains(issue, validator.CodeDateV5Form) {
			got = append(got, issue)
		}
	}
	if len(got) != 2 || !strings.Contains(got[0], `"21 FEB 1750/51"`) || !strings.Contains(got[1], `"INT 1 JAN 1850 (y)"`) {
		t.Errorf("DATE_V5_FORM issues = %q, want one for the dual year and one for CHAN.DATE", got)
	}
}

// TestConvertDateV5FormMatchesValidator pins that DATE_V5_FORM's 7.0 form
// (Details["v7"] and ["phrase"]) for a value is what Convert writes for the
// same 5.5.1 value, so the two rewrites of a 5.5 date cannot drift apart.
func TestConvertDateV5FormMatchesValidator(t *testing.T) {
	converted, _, err := Convert(decodeText(t, v5FormText("5.5.1")), gedcom.Version70)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	type form struct{ value, phrase string }
	written := map[string]form{}
	var event string
	for _, tag := range converted.Records[0].Tags {
		switch {
		case tag.Level == 1:
			event = tag.Tag
		case tag.Level == 2 && tag.Tag == "DATE":
			written[event] = form{value: tag.Value}
		case tag.Level == 3 && tag.Tag == "PHRASE":
			f := written[event]
			f.phrase = tag.Value
			written[event] = f
		}
	}

	issues := validator.FilterByCode(validator.New().ValidateAll(decodeText(t, v5FormText("7.0"))), validator.CodeDateV5Form)
	checked := 0
	for _, issue := range issues {
		v7, ok := issue.Details["v7"]
		if !ok {
			continue
		}
		event := issue.Details["tag"]
		want := form{value: v7, phrase: issue.Details["phrase"]}
		if got := written[event]; got != want {
			t.Errorf("%s %q: Convert writes %+v, DATE_V5_FORM gives %+v", event, issue.Details["value"], got, want)
		}
		checked++
	}
	if checked != len(v5FormEvents)-1 {
		t.Errorf("checked %d values, want %d (all but the dual year)", checked, len(v5FormEvents)-1)
	}
}
