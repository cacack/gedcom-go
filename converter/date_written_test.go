package converter_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/converter"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// writtenFormGED is a 5.5.1 file whose dates are not in their 7.0 written
// form (issue #987).
const writtenFormGED = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
	"1 SOUR test\n1 SUBM @U1@\n" +
	"0 @U1@ SUBM\n1 NAME Test\n" +
	"0 @I1@ INDI\n1 NAME John /Doe/\n" +
	"1 BIRT\n2 DATE abt 1923\n" +
	"1 CHR\n2 DATE 07 Jun 1882\n" +
	"1 RESI\n2 DATE bet 1 jan 1900 and 05 feb 1901\n" +
	"1 DEAT\n2 DATE INT 7 jun 1882 (about then)\n" +
	"0 TRLR\n"

// eventDates returns the raw DATE value, and the PHRASE beneath it, of each
// level-1 event of @I1@, keyed by event tag.
func eventDates(doc *gedcom.Document) (dates, phrases map[string]string) {
	dates, phrases = map[string]string{}, map[string]string{}
	event := ""
	for _, tag := range doc.GetRecord("@I1@").Tags {
		switch {
		case tag.Level == 1:
			event = tag.Tag
		case tag.Level == 2 && tag.Tag == "DATE":
			dates[event] = tag.Value
		case tag.Level == 3 && tag.Tag == "PHRASE":
			phrases[event] = tag.Value
		}
	}
	return dates, phrases
}

// TestConvertDateWrittenFormTo70 covers issue #987: converting to 7.0 writes
// each date in capitals without leading zeros, keeps phrase text as written,
// reports each rewrite, and leaves no DATE_CASE or DATE_LEADING_ZERO issue.
func TestConvertDateWrittenFormTo70(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader(writtenFormGED))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	got, report, err := converter.Convert(doc, gedcom.Version70)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}

	dates, phrases := eventDates(got)
	want := map[string]string{
		"BIRT": "ABT 1923",
		"CHR":  "7 JUN 1882",
		"RESI": "BET 1 JAN 1900 AND 5 FEB 1901",
		"DEAT": "7 JUN 1882",
	}
	for event, value := range want {
		if dates[event] != value {
			t.Errorf("%s DATE = %q, want %q", event, dates[event], value)
		}
	}
	if phrases["DEAT"] != "about then" {
		t.Errorf("DEAT PHRASE = %q, want %q", phrases["DEAT"], "about then")
	}

	// The typed events follow the raw tags.
	ind := got.GetIndividual("@I1@")
	for _, e := range ind.Events {
		if value := want[string(e.Type)]; e.Date != value {
			t.Errorf("%s Event.Date = %q, want %q", e.Type, e.Date, value)
		}
		if e.ParsedDate == nil || e.ParsedDate.Original != e.Date {
			t.Errorf("%s ParsedDate = %+v, want Original %q", e.Type, e.ParsedDate, e.Date)
		}
	}
	if p := ind.DeathEvent().ParsedDate; p == nil || p.Phrase != "about then" {
		t.Errorf("DEAT ParsedDate = %+v, want Phrase %q", p, "about then")
	}

	for _, issue := range report.ValidationIssues {
		if strings.Contains(issue, "DATE_CASE") || strings.Contains(issue, "DATE_LEADING_ZERO") {
			t.Errorf("ValidationIssues holds %q", issue)
		}
	}

	if n := transformationCount(report, "DATE_WRITTEN_FORM_CONVERTED"); n != len(want) {
		t.Errorf("DATE_WRITTEN_FORM_CONVERTED count = %d, want %d", n, len(want))
	}
	var notes []string
	for _, n := range report.Normalized {
		if strings.Contains(n.Reason, "written form") {
			notes = append(notes, n.Path+": "+n.Original+" -> "+n.Result)
		}
	}
	for _, wantNote := range []string{
		"Individual @I1@ > BIRT > DATE: abt 1923 -> ABT 1923",
		"Individual @I1@ > CHR > DATE: 07 Jun 1882 -> 7 JUN 1882",
		"Individual @I1@ > RESI > DATE: bet 1 jan 1900 and 05 feb 1901 -> BET 1 JAN 1900 AND 5 FEB 1901",
		"Individual @I1@ > DEAT > DATE: INT 7 jun 1882 (about then) -> 7 JUN 1882 + PHRASE about then",
	} {
		if !slices.Contains(notes, wantNote) {
			t.Errorf("Normalized notes = %q, want %q", notes, wantNote)
		}
	}
}

// TestConvertDateWrittenFormTo5x covers issue #987 on 5.x targets: case and
// digits are left as written, and nothing is reported.
func TestConvertDateWrittenFormTo5x(t *testing.T) {
	for _, target := range []gedcom.Version{gedcom.Version55, gedcom.Version551} {
		t.Run(target.String(), func(t *testing.T) {
			for _, value := range []string{"abt 1923", "07 Jun 1882", "bet 1 jan 1900 and 05 feb 1901"} {
				got, _, report := convertedBirthDate(t, calendarDoc(gedcom.Version551, value), target)
				if got != value {
					t.Errorf("DATE %q became %q, want it unchanged", value, got)
				}
				if n := transformationCount(report, "DATE_WRITTEN_FORM_CONVERTED"); n != 0 {
					t.Errorf("DATE_WRITTEN_FORM_CONVERTED count = %d, want 0", n)
				}
			}
		})
	}
}

// TestConvertDateWrittenFormUnchanged covers values the written form leaves
// alone on a 7.0 target: a date already written, a phrase, and a value
// ParseDate rejects.
func TestConvertDateWrittenFormUnchanged(t *testing.T) {
	for _, value := range []string{"7 JUN 1882", "June 1880", "ABT 1850 (circa)"} {
		got, _, report := convertedBirthDate(t, calendarDoc(gedcom.Version551, value), gedcom.Version70)
		if got != value {
			t.Errorf("DATE %q became %q, want it unchanged", value, got)
		}
		if n := transformationCount(report, "DATE_WRITTEN_FORM_CONVERTED"); n != 0 {
			t.Errorf("%q: DATE_WRITTEN_FORM_CONVERTED count = %d, want 0", value, n)
		}
	}
}
