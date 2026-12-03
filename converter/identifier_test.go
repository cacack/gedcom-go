package converter

import (
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Tests for issue #1041: the EXIDs the upgrade writes for AFN, RFN and RIN
// become those tags again on a downgrade; any other EXID is still dropped.

// TestIdentifiersRoundTripThrough70 is the issue's first criterion: the three
// identifiers survive 5.x -> 7.0 -> 5.x unchanged.
func TestIdentifiersRoundTripThrough70(t *testing.T) {
	const lines = "1 AFN 456\n1 RFN 123\n1 RIN 9\n"
	const subm = "1 NAME Sub\n1 RFN Resource:5431\n"
	for _, v := range []string{"5.5", "5.5.1"} {
		t.Run(v, func(t *testing.T) {
			src := "0 HEAD\n1 SOUR My System\n1 SUBM @U1@\n1 GEDC\n2 VERS " + v +
				"\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n0 @U1@ SUBM\n" + subm +
				"0 @I1@ INDI\n1 NAME John /Doe/\n" + lines + "0 TRLR\n"
			_, _, up := convertText(t, src, gedcom.Version70)
			if strings.Contains(up, "AFN 456") || !strings.Contains(up, "1 EXID 456\n") {
				t.Fatalf("upgrade did not write EXID:\n%s", up)
			}
			_, report, down := convertText(t, up, gedcom.Version(v))
			if !strings.Contains(down, "1 NAME John /Doe/\n"+lines) || !strings.Contains(down, subm) {
				t.Errorf("identifiers not restored:\n%s", down)
			}
			if strings.Contains(down, "EXID") {
				t.Errorf("output keeps an EXID:\n%s", down)
			}
			if hasDataLoss(report, "EXID tags", "@I1@") {
				t.Errorf("EXID reported as data loss: %+v", report.DataLoss)
			}
			if !slices.ContainsFunc(report.Transformations, func(tr gedcom.Transformation) bool {
				return tr.Type == "EXID_TO_IDENTIFIER" && tr.Count == 4
			}) {
				t.Errorf("no EXID_TO_IDENTIFIER of count 4 in %+v", report.Transformations)
			}
		})
	}
}

// TestIdentifierExtensionsRoundTripThrough70 pins that a 5.x identifier's own
// extension structures survive the round trip: the upgrade carries them onto
// the EXID beside its TYPE, and the downgrade restores the tag with them
// (found by the whole-document round trip of #1089).
func TestIdentifierExtensionsRoundTripThrough70(t *testing.T) {
	const lines = "1 RIN 1\n2 _CTAG Custom tag on the record ID\n"
	src := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
		"0 @I1@ INDI\n1 NAME John /Doe/\n" + lines + "0 TRLR\n"
	_, _, up := convertText(t, src, gedcom.Version70)
	_, report, down := convertText(t, up, gedcom.Version551)
	if !strings.Contains(down, "1 NAME John /Doe/\n"+lines) {
		t.Errorf("RIN and its extension not restored:\n%s", down)
	}
	if hasDataLoss(report, "EXID tags", "@I1@") {
		t.Errorf("EXID reported as data loss: %+v", report.DataLoss)
	}
}

// TestEXIDToIdentifiers covers which EXIDs map back and which are left for the
// data-loss sweep, the issue's second criterion among them.
func TestEXIDToIdentifiers(t *testing.T) {
	const (
		afn = "https://gedcom.io/terms/v7/AFN"
		rfn = "https://gedcom.io/terms/v7/RFN"
		rin = "https://gedcom.io/terms/v7/RIN"
	)
	tests := []struct {
		name string
		exid string // the EXID block, under @I1@
		want string // the 5.5.1 output's line for it; "" when dropped
	}{
		{"AFN", "1 EXID 456\n2 TYPE " + afn, "1 AFN 456\n"},
		{"RFN bare", "1 EXID 123\n2 TYPE " + rfn, "1 RFN 123\n"},
		{"RFN resource", "1 EXID 5431\n2 TYPE " + rfn + "#Resource", "1 RFN Resource:5431\n"},
		{"RFN escaped resource", "1 EXID 1\n2 TYPE " + rfn + "#My%20Res", "1 RFN My Res:1\n"},
		{"RIN header system", "1 EXID 9\n2 TYPE " + rin + "#My%20System", "1 RIN 9\n"},
		{"RIN bare", "1 EXID 9\n2 TYPE " + rin, "1 RIN 9\n"},
		{"RIN other system", "1 EXID 9\n2 TYPE " + rin + "#Other", ""},
		{"RFN resource with colon", "1 EXID 1\n2 TYPE " + rfn + "#a:b", ""},
		{"RFN empty fragment", "1 EXID 1\n2 TYPE " + rfn + "#", ""},
		{"AFN with fragment", "1 EXID 1\n2 TYPE " + afn + "#x", ""},
		{"other TYPE", "1 EXID 1\n2 TYPE https://example.com/id", ""},
		{"no TYPE", "1 EXID 1", ""},
		{"two TYPEs", "1 EXID 1\n2 TYPE " + afn + "\n2 TYPE " + afn, ""},
		{"extra subordinate", "1 EXID 1\n2 TYPE " + afn + "\n2 NOTE kept", ""},
		{"nested under TYPE", "1 EXID 1\n2 TYPE " + afn + "\n3 NOTE kept", ""},
		{"extension under TYPE", "1 EXID 1\n2 TYPE " + afn + "\n3 _X kept", ""},
		// Extension structures beside the TYPE go back under the tag.
		{"extension beside TYPE", "1 EXID 9\n2 TYPE " + rin + "\n2 _CTAG mine\n3 _SUB deeper", "1 RIN 9\n2 _CTAG mine\n3 _SUB deeper\n"},
		{"extension before TYPE", "1 EXID 9\n2 _CTAG mine\n2 TYPE " + rin, "1 RIN 9\n2 _CTAG mine\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := "0 HEAD\n1 SOUR My System\n1 GEDC\n2 VERS 7.0\n" +
				"0 @I1@ INDI\n1 NAME John /Doe/\n" + tt.exid + "\n0 TRLR\n"
			_, report, out := convertText(t, src, gedcom.Version551)
			if strings.Contains(out, "EXID") {
				t.Errorf("output keeps an EXID:\n%s", out)
			}
			dropped := hasDataLoss(report, "EXID tags", "@I1@")
			if tt.want == "" {
				if !dropped {
					t.Errorf("EXID not reported as data loss: %+v", report.DataLoss)
				}
				return
			}
			if dropped {
				t.Errorf("EXID reported as data loss: %+v", report.DataLoss)
			}
			if !strings.Contains(out, "1 NAME John /Doe/\n"+tt.want) {
				t.Errorf("output lacks %q:\n%s", tt.want, out)
			}
		})
	}
}

// TestEXIDToIdentifiersByRecord pins that an EXID maps back only where the
// target grammar defines its tag on the record, for both 5.x targets.
func TestEXIDToIdentifiersByRecord(t *testing.T) {
	tests := []struct {
		record string // the level-0 line
		typ    string // the TYPE URI's tag
		want   string // the output's level-1 line; "" when dropped
	}{
		{"0 @F1@ FAM", "RIN", "1 RIN 1\n"},
		{"0 @F1@ FAM", "AFN", ""},
		{"0 @S1@ SOUR", "RFN", ""},
		{"0 @U1@ SUBM", "RFN", "1 RFN 1\n"},
		{"0 @N1@ SNOTE Text", "RIN", "1 RIN 1\n"},
		{"0 @N1@ SNOTE Text", "AFN", ""},
	}
	for _, target := range []gedcom.Version{gedcom.Version55, gedcom.Version551} {
		for _, tt := range tests {
			t.Run(target.String()+" "+tt.record+" "+tt.typ, func(t *testing.T) {
				src := "0 HEAD\n1 GEDC\n2 VERS 7.0\n" + tt.record +
					"\n1 EXID 1\n2 TYPE https://gedcom.io/terms/v7/" + tt.typ + "\n0 TRLR\n"
				_, report, out := convertText(t, src, target)
				xref := strings.Fields(tt.record)[1]
				dropped := hasDataLoss(report, "EXID tags", xref)
				if strings.Contains(out, "EXID") || dropped != (tt.want == "") {
					t.Errorf("dropped = %v, want %v:\n%s", dropped, tt.want == "", out)
				}
				if tt.want != "" && !strings.Contains(out, tt.want) {
					t.Errorf("output lacks %q:\n%s", tt.want, out)
				}
			})
		}
	}
}

// TestEXIDToIdentifiersReport pins the Normalized note, a second EXID's
// indexed path, and that a nil inside a mapped block is kept.
func TestEXIDToIdentifiersReport(t *testing.T) {
	record := &gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Tags: []*gedcom.Tag{
		{Level: 1, Tag: "EXID", Value: "456"},
		{Level: 2, Tag: "TYPE", Value: exidTypeAFN},
		{Level: 1, Tag: "EXID", Value: "9"},
		nil,
		{Level: 2, Tag: "TYPE", Value: exidTypeRIN},
	}}
	doc := &gedcom.Document{Records: []*gedcom.Record{nil, record}}
	report := &gedcom.ConversionReport{}
	transformEXIDToIdentifiers(doc, report, gedcom.Version551)

	if len(record.Tags) != 3 || record.Tags[0].Tag != "AFN" || record.Tags[1].Tag != "RIN" || record.Tags[2] != nil {
		t.Fatalf("Tags = %+v", record.Tags)
	}
	want := map[string]string{
		"Individual @I1@ > EXID":    "AFN 456",
		"Individual @I1@ > EXID[1]": "RIN 9",
	}
	if len(report.Normalized) != len(want) {
		t.Fatalf("Normalized = %+v", report.Normalized)
	}
	for _, n := range report.Normalized {
		if want[n.Path] != n.Result {
			t.Errorf("note %q = %q, want %q", n.Path, n.Result, want[n.Path])
		}
	}
	if got := report.Normalized[0].Original; got != "EXID 456 (TYPE "+exidTypeAFN+")" {
		t.Errorf("Original = %q", got)
	}
}

// TestEXIDToIdentifiersOnce pins that 5.x's one AFN, RFN or RIN per record
// holds: a second EXID for a tag, or one for a tag the record already has, is
// left for the data-loss sweep instead of writing the tag twice.
func TestEXIDToIdentifiersOnce(t *testing.T) {
	record := &gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Tags: []*gedcom.Tag{
		{Level: 1, Tag: "RIN", Value: "7"},
		{Level: 1, Tag: "EXID", Value: "456"},
		{Level: 2, Tag: "TYPE", Value: exidTypeAFN},
		{Level: 1, Tag: "EXID", Value: "789"},
		{Level: 2, Tag: "TYPE", Value: exidTypeAFN},
		{Level: 1, Tag: "EXID", Value: "9"},
		{Level: 2, Tag: "TYPE", Value: exidTypeRIN},
	}}
	doc := &gedcom.Document{Records: []*gedcom.Record{record}}
	report := &gedcom.ConversionReport{}
	transformEXIDToIdentifiers(doc, report, gedcom.Version551)

	var got []string
	for _, tag := range record.Tags {
		got = append(got, strings.TrimSpace(tag.Tag+" "+tag.Value))
	}
	want := []string{"RIN 7", "AFN 456", "EXID 789", "TYPE " + exidTypeAFN, "EXID 9", "TYPE " + exidTypeRIN}
	if !slices.Equal(got, want) {
		t.Errorf("Tags = %q, want %q", got, want)
	}
	if len(report.Normalized) != 1 {
		t.Errorf("Normalized = %+v", report.Normalized)
	}

	src := "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @I1@ INDI\n1 EXID 1\n2 TYPE " + exidTypeAFN +
		"\n1 EXID 2\n2 TYPE " + exidTypeAFN + "\n0 TRLR\n"
	_, report, out := convertText(t, src, gedcom.Version551)
	if strings.Count(out, "1 AFN ") != 1 || !strings.Contains(out, "1 AFN 1\n") {
		t.Errorf("want one AFN 1:\n%s", out)
	}
	if !hasDataLoss(report, "EXID tags", "@I1@") {
		t.Errorf("second EXID not reported as data loss: %+v", report.DataLoss)
	}
}
