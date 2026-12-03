package validator

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// lineCodes are the codes whose line #1029 pins: the date-logic codes and
// MISSING_SUBM.
var lineCodes = []string{
	CodeDeathBeforeBirth, CodeChildBeforeParent, CodeMarriageBeforeBirth,
	CodeImpossibleAge, CodeUnreasonableParentAge, CodeMissingSUBM,
}

// lineKeys returns "CODE @X@ line N" for each issue with one of lineCodes.
func lineKeys(issues []Issue) []string {
	var keys []string
	for _, issue := range issues {
		if slices.Contains(lineCodes, issue.Code) {
			keys = append(keys, fmt.Sprintf("%s %s line %d", issue.Code, issue.RecordXRef, issue.LineNumber))
		}
	}
	slices.Sort(keys)
	return keys
}

// TestIssueLines_DecodedFile pins that on a decoded file each date-logic code
// carries the line of the event it is about (the death, the child's birth or
// the marriage), and MISSING_SUBM the "0 HEAD" line.
func TestIssueLines_DecodedFile(t *testing.T) {
	const file = `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @I1@ INDI
1 SEX M
1 BIRT
2 DATE 1 JAN 1900
1 DEAT
2 DATE 1 JAN 2050
1 FAMS @F1@
0 @I2@ INDI
1 BIRT
2 DATE 1 JAN 1905
1 FAMC @F1@
0 @I3@ INDI
1 BIRT
2 DATE 1 JAN 1950
1 DEAT
2 DATE 1 JAN 1940
1 FAMC @F2@
1 FAMS @F3@
0 @I4@ INDI
1 SEX M
1 BIRT
2 DATE 1 JAN 1960
1 FAMS @F2@
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I2@
0 @F2@ FAM
1 HUSB @I4@
1 CHIL @I3@
0 @F3@ FAM
1 WIFE @I3@
1 MARR
2 DATE 1 JAN 1945
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Header.LineNumber != 1 {
		t.Errorf("Header.LineNumber = %d, want 1", doc.Header.LineNumber)
	}
	want := []string{
		"CHILD_BEFORE_PARENT @I3@ line 17",
		"DEATH_BEFORE_BIRTH @I3@ line 19",
		"IMPOSSIBLE_AGE @I1@ line 9",
		"MARRIAGE_BEFORE_BIRTH @I3@ line 36",
		"MISSING_SUBM  line 1",
		"UNREASONABLE_PARENT_AGE @I1@ line 13",
	}
	got := lineKeys(New().ValidateAll(doc))
	if !slices.Equal(got, want) {
		t.Errorf("issues\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// TestIssueLines_HandBuilt pins that a document built in code, with no line
// information, still reports these codes on line 0.
func TestIssueLines_HandBuilt(t *testing.T) {
	ind := makeIndividual("@I1@", 1950, 1940)
	father := makeIndividual("@I2@", 1940, 0) // 10 at the birth
	father.Sex = "M"
	father.SpouseInFamilies = []gedcom.FamilyLink{{FamilyXRef: "@F1@"}}
	mother := makeIndividual("@I3@", 1960, 0) // born after the child
	mother.Sex = "F"
	mother.SpouseInFamilies = []gedcom.FamilyLink{{FamilyXRef: "@F1@"}}
	ind.ChildInFamilies = []gedcom.FamilyLink{{FamilyXRef: "@F1@"}}
	ind.SpouseInFamilies = []gedcom.FamilyLink{{FamilyXRef: "@F2@"}}
	doc := makeDocument([]*gedcom.Individual{ind, father, mother}, []*gedcom.Family{
		{XRef: "@F1@", Husband: "@I2@", Wife: "@I3@", Children: []string{"@I1@"}},
		{XRef: "@F2@", Wife: "@I1@", Events: []*gedcom.Event{{Type: gedcom.EventMarriage, ParsedDate: makeYearDate(1945)}}},
	})
	doc.Header = &gedcom.Header{Version: gedcom.Version551, DeclaredVersion: gedcom.Version551}

	got := lineKeys(New().ValidateAll(doc))
	codes := map[string]bool{}
	for _, key := range got {
		codes[strings.Fields(key)[0]] = true
		if !strings.HasSuffix(key, " line 0") {
			t.Errorf("%s: want line 0", key)
		}
	}
	for _, code := range []string{CodeDeathBeforeBirth, CodeChildBeforeParent, CodeMarriageBeforeBirth, CodeUnreasonableParentAge, CodeMissingSUBM} {
		if !codes[code] {
			t.Errorf("no %s issue; got %v", code, got)
		}
	}
}
