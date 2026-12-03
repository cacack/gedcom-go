package merge_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/merge"
)

// TestIndividuals_SelfPointers pins that a pointer the merge leaves naming
// keep from keep itself is kept and listed in RecordMergeReport.SelfPointers:
// keep's ASSO to drop and drop's ASSO to keep (here one identical line, so
// drop's is deduplicated), and a 7.0-style ASSO under drop's event. A
// self-pointer either record held before the merge is not listed.
func TestIndividuals_SelfPointers(t *testing.T) {
	const text = `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @I1@ INDI
1 NAME Ann /Example/
1 ASSO @I2@
2 RELA Godmother
1 ALIA @I1@
0 @I2@ INDI
1 NAME Ann /Example/
1 ASSO @I1@
2 RELA Godmother
1 BIRT
2 ASSO @I1@
3 RELA Witness
1 ASSO @I2@
2 RELA Self
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	out, report, err := merge.Individuals(doc, "@I1@", "@I2@", merge.RecordMergeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range report.SelfPointers {
		var ls []string
		for _, tag := range s.Tags {
			ls = append(ls, strings.TrimSpace(tag.Tag+" "+tag.Value))
		}
		got = append(got, strings.Join(ls, " / "))
	}
	want := []string{"ASSO @I1@ / RELA Godmother", "ASSO @I1@ / RELA Witness"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SelfPointers = %q, want %q", got, want)
	}
	// The lines are kept, and are the merged document's own.
	keep := out.GetRecord("@I1@")
	for _, s := range report.SelfPointers {
		found := false
		for _, tag := range keep.Tags {
			found = found || tag == s.Tags[0]
		}
		if !found {
			t.Errorf("%s %s is not a line of the merged @I1@", s.Tags[0].Tag, s.Tags[0].Value)
		}
	}
}
