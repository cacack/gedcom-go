package converter

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/validator"
)

// Tests for issue #1093: an upgrade to 7.0 left EVEN, FACT and IDNO without
// the TYPE 7.0 requires, and the report said nothing about it.

// TestUpgradeReportsMissingType pins that each EVEN, FACT or IDNO with no
// TYPE is kept as written and is a Preserved note at its TYPE's path, from
// 5.5 and 5.5.1, and that one with a TYPE is not reported.
func TestUpgradeReportsMissingType(t *testing.T) {
	for _, version := range []gedcom.Version{gedcom.Version55, gedcom.Version551} {
		t.Run(version.String(), func(t *testing.T) {
			converted, report, out := convertText(t, `0 HEAD
1 GEDC
2 VERS `+version.String()+`
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
0 @I1@ INDI
1 EVEN
2 DATE 1900
1 FACT Tall
1 IDNO 123
1 IDNO 456
2 TYPE Passport
0 @F1@ FAM
1 EVEN Party
1 FACT Close
0 TRLR
`, gedcom.Version70)
			for _, kept := range []string{"1 EVEN\n2 DATE 1900\n", "1 FACT Tall\n", "1 IDNO 123\n", "1 EVEN Party\n", "1 FACT Close\n"} {
				if !strings.Contains(out, kept) {
					t.Errorf("%q not kept as written:\n%s", kept, out)
				}
			}
			want := []string{
				"Individual @I1@ > EVEN > TYPE",
				"Individual @I1@ > FACT > TYPE",
				"Individual @I1@ > IDNO > TYPE",
				"Family @F1@ > EVEN > TYPE",
				"Family @F1@ > FACT > TYPE",
			}
			var got []string
			for _, n := range report.Preserved {
				if strings.HasSuffix(n.Path, "> TYPE") {
					got = append(got, n.Path)
				}
			}
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("Preserved TYPE notes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
			v := validator.NewWithOptions(&validator.ValidateOptions{CheckGrammar: true})
			missing := 0
			for _, issue := range v.ValidateAll(converted) {
				if issue.Code == validator.CodeMissingRequiredSubstructure && issue.Details["tag"] == "TYPE" {
					missing++
				}
			}
			if missing != len(want) {
				t.Errorf("missing-TYPE errors = %d, want %d (one per note)", missing, len(want))
			}
		})
	}
}

// TestUpgradeReportsMissingTypeOnEntity: a record with no Tags is written from
// its entity, so its typed EVEN, FACT and IDNO with no TYPE are reported too.
func TestUpgradeReportsMissingTypeOnEntity(t *testing.T) {
	doc := &gedcom.Document{
		Header: &gedcom.Header{Version: gedcom.Version551},
		Records: []*gedcom.Record{
			{Type: gedcom.RecordTypeIndividual, XRef: "@I1@", Entity: &gedcom.Individual{
				XRef:   "@I1@",
				Events: []*gedcom.Event{{Type: gedcom.EventGeneric, Date: "1900"}, {Type: gedcom.EventBirth}},
				Attributes: []*gedcom.Attribute{
					{Type: gedcom.AttributeFact, Value: "Tall"},
					{Type: gedcom.AttributeIDNumber, Value: "456", TypeDetail: "Passport"},
				},
			}},
			{Type: gedcom.RecordTypeFamily, XRef: "@F1@", Entity: &gedcom.Family{
				XRef:   "@F1@",
				Events: []*gedcom.Event{{Type: gedcom.EventGeneric, EventTypeDetail: "Party"}, {Type: gedcom.EventGeneric}},
			}},
		},
	}
	_, report, err := Convert(doc, gedcom.Version70)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"Individual @I1@ > EVEN > TYPE",
		"Individual @I1@ > FACT > TYPE",
		"Family @F1@ > EVEN > TYPE",
	}
	var got []string
	for _, n := range report.Preserved {
		if strings.HasSuffix(n.Path, "> TYPE") {
			got = append(got, n.Path)
		}
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("Preserved TYPE notes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
