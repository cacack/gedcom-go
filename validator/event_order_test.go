package validator

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1030: the event-order checks.

// decodeRecords decodes a 5.5.1 document holding records, which must open
// with a "0 " line.
func decodeRecords(t *testing.T, records string) *gedcom.Document {
	t.Helper()
	file := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n" + records + "0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// issueKeys returns "SEVERITY CODE @X@ -> @Y@ line N" for each issue with code.
func issueKeys(issues []Issue, code string) []string {
	var keys []string
	for i := range issues {
		if issues[i].Code == code {
			keys = append(keys, fmt.Sprintf("%s %s %s -> %s line %d", issues[i].Severity, issues[i].Code,
				issues[i].RecordXRef, issues[i].RelatedXRef, issues[i].LineNumber))
		}
	}
	return keys
}

func assertKeys(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("issues\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestBurialBeforeDeath(t *testing.T) {
	tests := []struct {
		name   string
		events string
		want   []string
	}{
		{"burial before death", "1 DEAT\n2 DATE 1 JAN 1900\n1 BURI\n2 DATE 1 JAN 1800\n",
			[]string{"ERROR BURIAL_BEFORE_DEATH @I1@ ->  line 8"}},
		{"cremation before death", "1 DEAT\n2 DATE 1 JAN 1900\n1 CREM\n2 DATE 31 DEC 1899\n",
			[]string{"ERROR BURIAL_BEFORE_DEATH @I1@ ->  line 8"}},
		{"approximate burial", "1 DEAT\n2 DATE 1900\n1 BURI\n2 DATE ABT 1850\n",
			[]string{"WARNING BURIAL_BEFORE_DEATH @I1@ ->  line 8"}},
		{"burial after death", "1 DEAT\n2 DATE 1 JAN 1900\n1 BURI\n2 DATE 3 JAN 1900\n", nil},
		{"same day", "1 DEAT\n2 DATE 1 JAN 1900\n1 BURI\n2 DATE 1 JAN 1900\n", nil},
		{"same year, unproven", "1 DEAT\n2 DATE 5 MAR 1900\n1 BURI\n2 DATE 1900\n", nil},
		{"burial before an earlier year", "1 DEAT\n2 DATE 1900\n1 BURI\n2 DATE BEF 1850\n",
			[]string{"ERROR BURIAL_BEFORE_DEATH @I1@ ->  line 8"}},
		{"open-ended burial", "1 DEAT\n2 DATE 1900\n1 BURI\n2 DATE AFT 1850\n", nil},
		{"open-ended death", "1 DEAT\n2 DATE BEF 1900\n1 BURI\n2 DATE 1850\n", nil},
		{"no death date", "1 DEAT Y\n1 BURI\n2 DATE 1850\n", nil},
		{"no burial date", "1 DEAT\n2 DATE 1900\n1 BURI\n2 PLAC Somewhere\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeRecords(t, "0 @I1@ INDI\n"+tt.events)
			assertKeys(t, issueKeys(New().ValidateAll(doc), CodeBurialBeforeDeath), tt.want...)
		})
	}
}

func TestChristeningBeforeBirth(t *testing.T) {
	tests := []struct {
		name   string
		events string
		want   []string
	}{
		{"christening a century before birth", "1 BIRT\n2 DATE 1900\n1 CHR\n2 DATE 1800\n",
			[]string{"ERROR CHRISTENING_BEFORE_BIRTH @I1@ ->  line 8"}},
		{"baptism before birth", "1 BIRT\n2 DATE 10 JUN 1900\n1 BAPM\n2 DATE 9 JUN 1900\n",
			[]string{"ERROR CHRISTENING_BEFORE_BIRTH @I1@ ->  line 8"}},
		{"estimated birth", "1 BIRT\n2 DATE EST 1900\n1 CHR\n2 DATE 1890\n",
			[]string{"WARNING CHRISTENING_BEFORE_BIRTH @I1@ ->  line 8"}},
		{"christening after birth", "1 BIRT\n2 DATE 1 JAN 1900\n1 CHR\n2 DATE 8 JAN 1900\n", nil},
		{"same year, unproven", "1 BIRT\n2 DATE 1900\n1 CHR\n2 DATE 1 JAN 1900\n", nil},
		{"no birth", "1 CHR\n2 DATE 1900\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeRecords(t, "0 @I1@ INDI\n"+tt.events)
			assertKeys(t, issueKeys(New().ValidateAll(doc), CodeChristeningBeforeBirth), tt.want...)
		})
	}
}

func TestMarriageAfterDeath(t *testing.T) {
	tests := []struct {
		name string
		marr string
		want []string
	}{
		{"marriage 145 years after death", "1 MARR\n2 DATE 2045\n",
			[]string{"ERROR MARRIAGE_AFTER_DEATH @I1@ -> @F1@ line 14"}},
		{"approximate marriage", "1 MARR\n2 DATE ABT 1950\n",
			[]string{"WARNING MARRIAGE_AFTER_DEATH @I1@ -> @F1@ line 14"}},
		{"marriage before death", "1 MARR\n2 DATE 1890\n", nil},
		{"same year, unproven", "1 MARR\n2 DATE 1900\n", nil},
		{"undated marriage", "1 MARR Y\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeRecords(t, "0 @I1@ INDI\n1 DEAT\n2 DATE 5 MAR 1900\n1 FAMS @F1@\n"+
				"0 @I2@ INDI\n1 FAMS @F1@\n"+
				"0 @F1@ FAM\n1 HUSB @I1@\n1 WIFE @I2@\n"+tt.marr)
			assertKeys(t, issueKeys(New().ValidateAll(doc), CodeMarriageAfterDeath), tt.want...)
		})
	}
}

func TestBirthAfterParentDeath(t *testing.T) {
	// The child @I3@ is born on 1 JAN 1900 (line 20).
	family := func(fatherDeath, motherDeath, pedigree string) string {
		return "0 @I1@ INDI\n1 SEX M\n1 DEAT\n2 DATE " + fatherDeath + "\n1 FAMS @F1@\n" +
			"0 @I2@ INDI\n1 SEX F\n1 DEAT\n2 DATE " + motherDeath + "\n1 FAMS @F1@\n" +
			"0 @F1@ FAM\n1 HUSB @I1@\n1 WIFE @I2@\n1 CHIL @I3@\n" +
			"0 @I3@ INDI\n1 BIRT\n2 DATE 1 JAN 1900\n1 FAMC @F1@\n" + pedigree
	}
	tests := []struct {
		name string
		file string
		want []string
	}{
		{"born 140 years after the mother died", family("1950", "1760", ""),
			[]string{"ERROR BIRTH_AFTER_PARENT_DEATH @I3@ -> @I2@ line 20"}},
		{"born the day after the mother died", family("1950", "31 DEC 1899", ""),
			[]string{"ERROR BIRTH_AFTER_PARENT_DEATH @I3@ -> @I2@ line 20"}},
		{"born a year after the father died", family("1 JAN 1899", "1950", ""),
			[]string{"ERROR BIRTH_AFTER_PARENT_DEATH @I3@ -> @I1@ line 20"}},
		{"approximate death", family("ABT 1850", "1950", ""),
			[]string{"WARNING BIRTH_AFTER_PARENT_DEATH @I3@ -> @I1@ line 20"}},
		{"posthumous child of the father", family("1 MAY 1899", "1950", ""), nil},
		{"father died 301 days before", family("6 MAR 1899", "1950", ""),
			[]string{"ERROR BIRTH_AFTER_PARENT_DEATH @I3@ -> @I1@ line 20"}},
		{"father died exactly 300 days before", family("7 MAR 1899", "1950", ""), nil},
		{"mother died the day of the birth", family("1950", "1 JAN 1900", ""), nil},
		{"both alive at the birth", family("1950", "1950", ""), nil},
		{"same year, unproven", family("1950", "1900", ""), nil},
		{"adopted child", family("1800", "1800", "2 PEDI adopted\n"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeRecords(t, tt.file)
			assertKeys(t, issueKeys(New().ValidateAll(doc), CodeBirthAfterParentDeath), tt.want...)
		})
	}
}

// TestBirthAfterParentDeath_UnknownSex pins that a parent of unknown sex is
// held to the father's allowance, and is named "parent".
func TestBirthAfterParentDeath_UnknownSex(t *testing.T) {
	doc := decodeRecords(t, "0 @I1@ INDI\n1 DEAT\n2 DATE 1 MAY 1899\n1 FAMS @F1@\n"+
		"0 @I2@ INDI\n1 DEAT\n2 DATE 1800\n1 FAMS @F2@\n"+
		"0 @F1@ FAM\n1 HUSB @I1@\n1 CHIL @I3@\n"+
		"0 @F2@ FAM\n1 HUSB @I2@\n1 CHIL @I3@\n"+
		"0 @I3@ INDI\n1 BIRT\n2 DATE 1 JAN 1900\n1 FAMC @F1@\n1 FAMC @F2@\n")
	issues := New().ValidateAll(doc)
	assertKeys(t, issueKeys(issues, CodeBirthAfterParentDeath), "ERROR BIRTH_AFTER_PARENT_DEATH @I3@ -> @I2@ line 20")
	for _, issue := range issues {
		if issue.Code == CodeBirthAfterParentDeath && !strings.Contains(issue.Message, "after parent died") {
			t.Errorf("message %q, want it to name the parent", issue.Message)
		}
	}
}

// TestEventOrder_Streaming pins that the per-individual event-order checks
// run in the StreamingValidator and the cross-record ones do not.
func TestEventOrder_Streaming(t *testing.T) {
	doc := decodeRecords(t, "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n1 CHR\n2 DATE 1800\n1 DEAT\n2 DATE 1950\n1 BURI\n2 DATE 1940\n1 FAMS @F1@\n"+
		"0 @F1@ FAM\n1 HUSB @I1@\n1 MARR\n2 DATE 1990\n")
	sv := NewStreamingValidator(StreamingOptions{})
	var issues []Issue
	for _, record := range doc.Records {
		issues = append(issues, sv.ValidateRecord(record)...)
	}
	issues = append(issues, sv.Finalize()...)
	assertKeys(t, issueKeys(issues, CodeChristeningBeforeBirth), "ERROR CHRISTENING_BEFORE_BIRTH @I1@ ->  line 8")
	assertKeys(t, issueKeys(issues, CodeBurialBeforeDeath), "ERROR BURIAL_BEFORE_DEATH @I1@ ->  line 12")
	assertKeys(t, issueKeys(issues, CodeMarriageAfterDeath))
	assertKeys(t, issueKeys(New().ValidateAll(doc), CodeMarriageAfterDeath), "ERROR MARRIAGE_AFTER_DEATH @I1@ -> @F1@ line 17")
}

func TestProvenOrderSeverity_Nil(t *testing.T) {
	date := &gedcom.Date{Original: "1900", Year: 1900}
	if _, found := provenOrderSeverity(nil, date, 0); found {
		t.Error("nil a: found")
	}
	if _, found := provenOrderSeverity(date, nil, 0); found {
		t.Error("nil b: found")
	}
	if _, found := provenOrderSeverity(&gedcom.Date{IsPhrase: true}, date, 0); found {
		t.Error("phrase: found")
	}
}

// TestEventOrder_NilDocument pins that the cross-record checks need a document.
func TestEventOrder_NilDocument(t *testing.T) {
	v := NewDateLogicValidator(nil)
	ind := makeIndividual("@I1@", 1900, 1950)
	if got := v.checkMarriageAfterDeath(nil, ind); got != nil {
		t.Errorf("checkMarriageAfterDeath(nil) = %v", got)
	}
	if got := v.checkBirthAfterParentDeath(nil, ind); got != nil {
		t.Errorf("checkBirthAfterParentDeath(nil) = %v", got)
	}
}
