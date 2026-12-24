package validator

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// A date in the @#DROMAN@ or @#DUNKNOWN@ calendar is valid 5.5.1 the library
// does not interpret, so it is not INVALID_DATE there (#1032). A 7.0
// document has no such escape and still reports it (see
// TestDateV5FormInvalidDateOnly).
func TestUninterpretedCalendarNotInvalidDate(t *testing.T) {
	issues := invalidDateIssues(t,
		"1 PROB", "2 DATE @#DUNKNOWN@ 1871",
		"1 WILL", "2 DATE @#DROMAN@ 1860",
		"1 DEAT", "2 DATE ABT @#droman@ 1700",
		"1 BURI", "2 DATE BET @#DUNKNOWN@ 1700 AND 1750",
	)
	if len(issues) != 0 {
		t.Errorf("INVALID_DATE issues = %v, want none", issues)
	}

	// A typed entity built in code is read from its Date string the same way.
	doc := &gedcom.Document{
		Header: &gedcom.Header{Version: gedcom.Version551, DeclaredVersion: gedcom.Version551},
		Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: &gedcom.Individual{
			XRef:   "@I1@",
			Names:  []*gedcom.PersonalName{{Full: "A /B/"}},
			Events: []*gedcom.Event{{Type: gedcom.EventDeath, Date: "@#DROMAN@ 1860"}},
		}}},
	}
	if issues := FilterByCode(New().ValidateAll(doc), CodeInvalidDate); len(issues) != 0 {
		t.Errorf("typed entity: INVALID_DATE issues = %v, want none", issues)
	}

	// The streaming validator shares the check.
	sv := NewStreamingValidator(StreamingOptions{Version: gedcom.Version551})
	if issues := sv.ValidateRecord(doc.Records[0]); len(issues) != 0 {
		t.Errorf("streaming: issues = %v, want none", issues)
	}
}

// The oxidged 5.5.1 files hold both escapes; neither DATE line is reported
// by the decoder or the validator, and each is written back as read.
func TestUninterpretedCalendarOxidged(t *testing.T) {
	for _, path := range []string{"../testdata/oxidged/full551.ged", "../testdata/oxidged/maximal551.ged"} {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			res, err := decoder.DecodeWithDiagnostics(bytes.NewReader(data), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range res.Diagnostics {
				if strings.Contains(d.Context, "@#D") {
					t.Errorf("diagnostic %v, want none for a calendar escape", d)
				}
			}
			if issues := FilterByCode(New().ValidateAll(res.Document), CodeInvalidDate); len(issues) != 0 {
				t.Errorf("INVALID_DATE issues = %v, want none", issues)
			}

			var out bytes.Buffer
			if err := encoder.Encode(&out, res.Document); err != nil {
				t.Fatal(err)
			}
			for _, line := range []string{"2 DATE @#DUNKNOWN@ 1871", "2 DATE @#DROMAN@ 1860"} {
				if !strings.Contains(out.String(), line) {
					t.Errorf("encoded output lacks %q", line)
				}
			}
		})
	}
}
