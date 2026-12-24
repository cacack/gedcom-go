package validator

import (
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1028: the streaming validator checks pointers as ValidateAll does,
// reporting the same code for the same record and line.

// sharedIssueKeys returns, sorted, the parityKey of each issue the streaming
// pipeline reports on text, and of each ValidateAll reports outside
// inMemoryOnlyCodes.
func sharedIssueKeys(t *testing.T, text string) (streamed, batch []string) {
	t.Helper()
	issues, ok := streamIssues(strings.NewReader(text), false)
	if !ok {
		t.Fatal("streaming pipeline failed")
	}
	for i := range issues {
		if !streamingOnlyCodes[issues[i].Code] {
			streamed = append(streamed, parityKey(&issues[i]))
		}
	}
	doc, err := decoder.Decode(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	for _, issue := range NewWithOptions(&ValidateOptions{Strictness: StrictnessStrict}).ValidateAll(doc) {
		if !inMemoryOnlyCodes[issue.Code] {
			batch = append(batch, parityKey(&issue))
		}
	}
	sort.Strings(streamed)
	sort.Strings(batch)
	return streamed, batch
}

func TestStreamingValidator_PointersMatchValidateAll(t *testing.T) {
	const head = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n1 SUBM @U1@\n0 @U1@ SUBM\n1 NAME Submitter\n"
	for _, tc := range []struct {
		name string
		body string // records after line 7
		want []string
	}{
		{
			name: "raw pointers anywhere are BROKEN_XREF",
			body: `0 @I1@ INDI
1 NAME John /Doe/
1 NOTE @N404@
1 ASSO @I404@
2 RELA Friend
1 BIRT
2 NOTE @N405@
2 NOTE continued
3 CONT @N406@
0 @F1@ FAM
1 SOUR @S404@
1 NOTE @N407@
0 @S1@ SOUR
1 REPO @R1@
1 REPO @R404@
1 NOTE @N408@
0 @R1@ REPO
1 NAME Archive
1 NOTE @N409@
`,
			want: []string{
				"ERROR BROKEN_XREF @F1@ -> @N407@ line 19",
				"ERROR BROKEN_XREF @F1@ -> @S404@ line 18",
				"ERROR BROKEN_XREF @I1@ -> @I404@ line 11",
				"ERROR BROKEN_XREF @I1@ -> @N404@ line 10",
				"ERROR BROKEN_XREF @I1@ -> @N405@ line 14",
				"ERROR BROKEN_XREF @R1@ -> @N409@ line 26",
				"ERROR BROKEN_XREF @S1@ -> @N408@ line 23",
				"ERROR BROKEN_XREF @S1@ -> @R404@ line 22",
				"INFO UNREFERENCED_RECORD @R1@ ->  line 24",
				"INFO UNREFERENCED_RECORD @S1@ ->  line 20",
				"WARNING EMPTY_FAMILY @F1@ ->  line 17",
			},
		},
		{
			name: "typed pointers to the wrong kind of record",
			body: `0 @I1@ INDI
1 NAME John /Doe/
1 FAMC @I2@
1 FAMS @S1@
1 SOUR @F1@
0 @F1@ FAM
1 HUSB @F1@
1 WIFE @S1@
1 CHIL @I2@
1 CHIL @S1@
0 @S1@ SOUR
1 TITL A source
0 @I2@ INDI
1 NAME Jane /Doe/
1 FAMC @F1@
1 FAMS @I1@
`,
			want: []string{
				"ERROR ORPHANED_CHIL @F1@ -> @S1@ line 17",
				"ERROR ORPHANED_FAMC @I1@ -> @I2@ line 10",
				"ERROR ORPHANED_FAMS @I1@ -> @S1@ line 11",
				"ERROR ORPHANED_FAMS @I2@ -> @I1@ line 23",
				"ERROR ORPHANED_HUSB @F1@ -> @F1@ line 14",
				"ERROR ORPHANED_SOUR @I1@ -> @F1@ line 12",
				"ERROR ORPHANED_WIFE @F1@ -> @S1@ line 15",
			},
		},
		{
			name: "dangling typed pointers carry their line",
			body: `0 @I1@ INDI
1 NAME John /Doe/
1 FAMC @F404@
1 FAMC @F404@
0 @F1@ FAM
1 CHIL @I404@
`,
			want: []string{
				"ERROR ORPHANED_CHIL @F1@ -> @I404@ line 13",
				"ERROR ORPHANED_FAMC @I1@ -> @F404@ line 10",
				"ERROR ORPHANED_FAMC @I1@ -> @F404@ line 11",
			},
		},
		{
			name: "individual date logic",
			body: `0 @I1@ INDI
1 NAME John /Doe/
1 BIRT
2 DATE 1 JAN 1800
1 DEAT
2 DATE 1 JAN 1950
0 @I2@ INDI
1 NAME Jane /Doe/
1 BIRT
2 DATE 1 JAN 1900
1 DEAT
2 DATE 1 JAN 1850
`,
			want: []string{
				"ERROR DEATH_BEFORE_BIRTH @I2@ ->  line 18",
				"WARNING IMPOSSIBLE_AGE @I1@ ->  line 12",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			streamed, batch := sharedIssueKeys(t, head+tc.body+"0 TRLR\n")
			if !slices.Equal(batch, tc.want) {
				t.Errorf("ValidateAll reports\n  %s\nwant\n  %s", strings.Join(batch, "\n  "), strings.Join(tc.want, "\n  "))
			}
			if !slices.Equal(streamed, batch) {
				t.Errorf("streaming reports\n  %s\nValidateAll\n  %s", strings.Join(streamed, "\n  "), strings.Join(batch, "\n  "))
			}
		})
	}
}

// TestStreamingValidator_HandBuiltTypedPointers pins that a record built in
// code, with no raw Tags, has its typed pointers checked by kind, with no
// line, as ValidateAll checks them.
func TestStreamingValidator_HandBuiltTypedPointers(t *testing.T) {
	sv := NewStreamingValidator(StreamingOptions{})
	sv.ValidateRecord(&gedcom.Record{XRef: "@S1@", Type: gedcom.RecordTypeSource, Entity: &gedcom.Source{XRef: "@S1@"}})
	sv.ValidateRecord(&gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: &gedcom.Individual{
		XRef:            "@I1@",
		ChildInFamilies: []gedcom.FamilyLink{{FamilyXRef: "@S1@"}, {FamilyXRef: "@F1@"}},
		NoteXRefs:       []string{"@N404@"},
	}})
	sv.ValidateRecord(&gedcom.Record{XRef: "@F1@", Type: gedcom.RecordTypeFamily, Entity: &gedcom.Family{XRef: "@F1@"}})

	issues := sv.Finalize()
	if len(issues) != 1 {
		t.Fatalf("Finalize = %v, want one issue", issues)
	}
	got := issues[0]
	if got.Code != CodeOrphanedFAMC || got.RelatedXRef != "@S1@" || got.LineNumber != 0 ||
		got.Details["field"] != "ChildInFamilies[0]" || got.Details["reference_type"] != "FAMC" {
		t.Errorf("issue = %+v, want ORPHANED_FAMC to @S1@ at ChildInFamilies[0] with no line", got)
	}
}

// TestXRefTracker_PendingLineOutOfRange pins that a pointer line that does
// not fit a pending reference is reported as unknown (0), not wrapped.
func TestXRefTracker_PendingLineOutOfRange(t *testing.T) {
	for _, tc := range []struct{ line, want int }{
		{1, 1},
		{math.MaxUint32, math.MaxUint32},
		{math.MaxUint32 + 1, 0},
		{-3, 0},
	} {
		tr := newXRefTracker()
		tr.reference("@N1@", "@I1@", refSite{code: CodeBrokenXRef, context: "NOTE"}, tc.line, true)
		var got []int
		tr.orphans(func(_ string, u usageLocation) { got = append(got, u.Line) })
		if len(got) != 1 || got[0] != tc.want {
			t.Errorf("line %d: orphan lines = %v, want [%d]", tc.line, got, tc.want)
		}
	}
}

// Every typed reference type has an orphanedCodes entry: a missing one would
// report under an empty code with no word for the target.
func TestOrphanedCodes_CoverEveryReferenceType(t *testing.T) {
	for _, refType := range []ReferenceType{RefTypeFAMC, RefTypeFAMS, RefTypeHUSB, RefTypeWIFE, RefTypeCHIL, RefTypeSOUR} {
		c, ok := orphanedCodes[refType]
		if !ok || c.code == "" || c.target == "" || c.want == kindOther {
			t.Errorf("orphanedCodes[%s] = %+v, %v; want a code, a target word and a record kind", refType, c, ok)
		}
	}
}

// A family with many dangling CHIL pointers gets each its own line, in order,
// from one walk of its tags rather than one walk per pointer.
func TestStreamingValidator_ManyUnresolvedPointerLines(t *testing.T) {
	const n = 20000
	record := &gedcom.Record{XRef: "@F1@", Type: gedcom.RecordTypeFamily}
	fam := &gedcom.Family{XRef: "@F1@"}
	for i := range n {
		xref := "@I" + strconv.Itoa(i) + "@"
		fam.Children = append(fam.Children, xref)
		record.Tags = append(record.Tags, &gedcom.Tag{Level: 1, Tag: "CHIL", Value: xref, LineNumber: i + 2})
	}
	record.Entity = fam
	sv := NewStreamingValidator(StreamingOptions{})
	sv.ValidateRecord(record)
	issues := sv.Finalize()
	if len(issues) != n {
		t.Fatalf("got %d issues, want %d", len(issues), n)
	}
	lines := make(map[string]int, n)
	for _, issue := range issues {
		if issue.Code != CodeOrphanedCHIL {
			t.Fatalf("got code %s, want %s", issue.Code, CodeOrphanedCHIL)
		}
		lines[issue.RelatedXRef] = issue.LineNumber
	}
	for i := range n {
		if got := lines["@I"+strconv.Itoa(i)+"@"]; got != i+2 {
			t.Fatalf("@I%d@ on line %d, want %d", i, got, i+2)
		}
	}
}
