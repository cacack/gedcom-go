package validator

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// invalidDateKeys returns the INVALID_DATE issues as "xref path value"
// strings.
func invalidDateKeys(issues []Issue) []string {
	var out []string
	for _, i := range FilterByCode(issues, CodeInvalidDate) {
		out = append(out, strings.Join([]string{i.RecordXRef, i.Details["path"], i.Details["value"]}, " "))
	}
	return out
}

// streamingInvalidDateKeys runs the StreamingValidator over doc's records.
func streamingInvalidDateKeys(doc *gedcom.Document) []string {
	sv := NewStreamingValidator(StreamingOptions{})
	var issues []Issue
	for _, r := range doc.Records {
		issues = append(issues, sv.ValidateRecord(r)...)
	}
	return invalidDateKeys(issues)
}

// TestInvalidDateSkipsExtensions pins that a DATE in an extension record or
// below an extension structure is not held to the date grammar (#1026),
// while a bad DATE under a standard structure still is, in ValidateAll and
// the StreamingValidator alike.
func TestInvalidDateSkipsExtensions(t *testing.T) {
	src := strings.Join([]string{
		"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8",
		"0 @I1@ INDI",
		"1 BIRT", "2 DATE FOO",
		"1 _MILT", "2 DATE Y",
		"1 DEAT", "2 _EXT", "3 DATE N",
		"1 NO _MILT", "2 DATE BAR",
		"0 _EVDEF BIRT", "1 DATE Y",
		"0 @X1@ _PLAC", "1 SOUR", "2 DATE Y",
		"0 TRLR",
	}, "\n") + "\n"
	doc, err := decoder.Decode(strings.NewReader(src))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	want := []string{`@I1@ BIRT.DATE FOO`, `@I1@ NO.DATE BAR`}
	if got := invalidDateKeys(New().ValidateAll(doc)); !slices.Equal(got, want) {
		t.Errorf("ValidateAll INVALID_DATE = %q, want %q", got, want)
	}
	if got := streamingInvalidDateKeys(doc); !slices.Equal(got, want) {
		t.Errorf("StreamingValidator INVALID_DATE = %q, want %q", got, want)
	}
}

// TestInvalidDateSkipsExtensionTypedEntity pins that a record built in code
// has an event or attribute of an extension type skipped, as its raw
// subtree would be, while a negative assertion of an extension type (1 NO
// _MILT) is still checked, as its raw NO.DATE is.
func TestInvalidDateSkipsExtensionTypedEntity(t *testing.T) {
	ind := &gedcom.Individual{
		XRef: "@I1@",
		Events: []*gedcom.Event{
			{Type: gedcom.EventBirth, Date: "FOO"},
			{Type: "_MILT", Date: "Y"},
			{Type: "_MILT", IsNegative: true, Date: "BAR"},
		},
		Attributes: []*gedcom.Attribute{{Type: "_ATTR", Date: "N"}},
	}
	doc := &gedcom.Document{Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: ind}}}
	want := []string{`@I1@ BIRT.DATE FOO`, `@I1@ _MILT.DATE BAR`}
	if got := invalidDateKeys(validateDates(doc)); !slices.Equal(got, want) {
		t.Errorf("INVALID_DATE = %q, want %q", got, want)
	}
}

// TestInvalidDateRootsMagicEVDEF pins the RootsMagic fixture (#1026): its
// _EVDEF records use DATE as a Y/N flag and give no INVALID_DATE, while a
// bad DATE added under a standard structure in the same file still does.
func TestInvalidDateRootsMagicEVDEF(t *testing.T) {
	data, err := os.ReadFile("../testdata/edge-cases/rootsmagic-2026-export.ged")
	if err != nil {
		t.Skipf("fixture not found: %v", err)
	}
	trlr := bytes.LastIndex(data, []byte("0 TRLR"))
	if trlr < 0 {
		t.Fatal("fixture has no TRLR")
	}
	src := string(data[:trlr]) + "0 @IBAD@ INDI\n1 BIRT\n2 DATE FOO BAR\n" + string(data[trlr:])
	doc, err := decoder.Decode(strings.NewReader(src))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	want := []string{`@IBAD@ BIRT.DATE FOO BAR`}
	if got := invalidDateKeys(New().ValidateAll(doc)); !slices.Equal(got, want) {
		t.Errorf("ValidateAll INVALID_DATE = %q, want %q", got, want)
	}
	if got := streamingInvalidDateKeys(doc); !slices.Equal(got, want) {
		t.Errorf("StreamingValidator INVALID_DATE = %q, want %q", got, want)
	}
}
