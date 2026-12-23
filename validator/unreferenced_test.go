package validator

import (
	"github.com/cacack/gedcom-go/v3/gedcom"
	"strconv"
	"strings"
	"testing"
)

func unreferencedKeys(issues []Issue) []string {
	var out []string
	for i := range issues {
		if issues[i].Code == CodeUnreferencedRecord {
			out = append(out, issues[i].RecordXRef+"@"+strconv.Itoa(issues[i].LineNumber))
		}
	}
	return out
}

// both runs doc through Validator and StreamingValidator, fails if their
// UNREFERENCED_RECORD findings differ, and returns them.
func bothUnreferenced(t *testing.T, lines ...string) []string {
	t.Helper()
	text := strings.Join(lines, "\n") + "\n"
	doc := decodeString(t, lines...)
	batch := unreferencedKeys(NewWithOptions(&ValidateOptions{Strictness: StrictnessStrict, SkipDuplicateDetection: true}).ValidateAll(doc))
	streamed, ok := streamIssues(strings.NewReader(text), false)
	if !ok {
		t.Fatal("stream failed")
	}
	if a, b := strings.Join(batch, ","), strings.Join(unreferencedKeys(streamed), ","); a != b {
		t.Errorf("validators disagree: batch %q, streaming %q", a, b)
	}
	if rep := unreferencedKeys(NewQualityAnalyzer().Analyze(doc).ReferenceIssues); strings.Join(rep, ",") != strings.Join(batch, ",") {
		t.Errorf("QualityReport ReferenceIssues = %v, want %v", rep, batch)
	}
	return batch
}

func TestUnreferenced_AllFiveTypesReported(t *testing.T) {
	t.Parallel()
	got := bothUnreferenced(t,
		"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8",
		"0 @I1@ INDI", "1 NAME A /B/",
		"0 @S1@ SOUR", "1 TITL t",
		"0 @R1@ REPO", "1 NAME r",
		"0 @M1@ OBJE", "1 FILE f.jpg",
		"0 @N1@ NOTE text",
		"0 @U1@ SUBM", "1 NAME u",
		"0 TRLR")
	if want := "@S1@@7,@R1@@9,@M1@@11,@N1@@13"; strings.Join(got, ",") != want {
		t.Fatalf("got %v, want %s (SOUR, REPO, OBJE, NOTE; not INDI or SUBM)", got, want)
	}
}

func TestUnreferenced_ReachableFromRootsGetNone(t *testing.T) {
	t.Parallel()
	got := bothUnreferenced(t,
		"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8",
		"0 @I1@ INDI", "1 NAME A /B/", "1 SOUR @S1@",
		"0 @F1@ FAM", "1 HUSB @I1@", "1 OBJE @M1@",
		"0 @_V@ _VENDOR", "1 NOTE @N1@",
		"0 @S1@ SOUR", "1 REPO @R1@",
		"0 @R1@ REPO", "1 NAME r",
		"0 @M1@ OBJE", "1 FILE f.jpg",
		"0 @N1@ NOTE text",
		"0 @U1@ SUBM", "1 NAME u",
		"0 TRLR")
	if len(got) != 0 {
		t.Errorf("got %v, want none", got)
	}
}

func TestUnreferenced_HeadAndSubmitterAreRoots(t *testing.T) {
	t.Parallel()
	got := bothUnreferenced(t,
		"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8", "1 SUBM @U1@", "1 NOTE @N1@",
		"0 @U1@ SUBM", "1 NAME u", "1 OBJE @M1@",
		"0 @N1@ NOTE x",
		"0 @M1@ OBJE", "1 FILE f.jpg",
		"0 TRLR")
	if len(got) != 0 {
		t.Errorf("got %v, want none", got)
	}
}

func TestUnreferenced_ChainAndCycle(t *testing.T) {
	t.Parallel()
	got := bothUnreferenced(t,
		"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8",
		"0 @S1@ SOUR", "1 REPO @R1@",
		"0 @R1@ REPO", "1 NAME r",
		"0 @S2@ SOUR", "1 NOTE @N2@",
		"0 @N2@ NOTE x", "1 SOUR @S2@",
		"0 TRLR")
	if want := "@S1@@5,@R1@@7,@S2@@9,@N2@@11"; strings.Join(got, ",") != want {
		t.Errorf("got %v, want %s (the SOUR, its REPO and the cycle's two records)", got, want)
	}
}

func TestUnreferenced_CycleReachedFromRootIsQuiet(t *testing.T) {
	t.Parallel()
	got := bothUnreferenced(t,
		"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8",
		"0 @I1@ INDI", "1 SOUR @S2@",
		"0 @S2@ SOUR", "1 NOTE @N2@",
		"0 @N2@ NOTE x", "1 SOUR @S2@",
		"0 TRLR")
	if len(got) != 0 {
		t.Errorf("got %v, want none", got)
	}
}

func TestUnreferenced_VoidPointer(t *testing.T) {
	t.Parallel()
	// In 7.0 @VOID@ is the null pointer: it reaches nothing.
	got := bothUnreferenced(t,
		"0 HEAD", "1 GEDC", "2 VERS 7.0",
		"0 @I1@ INDI", "1 SOUR @VOID@",
		"0 @S1@ SOUR", "1 TITL t",
		"0 TRLR")
	if len(got) != 1 {
		t.Errorf("got %v, want one finding for the source", got)
	}
}

func TestUnreferenced_SharedNote70AndIssueFields(t *testing.T) {
	t.Parallel()
	doc := decodeString(t,
		"0 HEAD", "1 GEDC", "2 VERS 7.0",
		"0 @N1@ SNOTE text",
		"0 TRLR")
	var found []Issue
	for _, i := range NewWithOptions(&ValidateOptions{Strictness: StrictnessStrict}).ValidateAll(doc) {
		if i.Code == CodeUnreferencedRecord {
			found = append(found, i)
		}
	}
	if len(found) != 1 || found[0].RecordXRef != "@N1@" || found[0].LineNumber != 4 || found[0].Severity != SeverityInfo {
		t.Fatalf("got %+v", found)
	}
	// Hidden at the default strictness.
	for _, i := range New().ValidateAll(doc) {
		if i.Code == CodeUnreferencedRecord {
			t.Errorf("reported at StrictnessNormal: %+v", i)
		}
	}
}

func TestUnreferenced_NeverIndiOrFam(t *testing.T) {
	t.Parallel()
	got := bothUnreferenced(t,
		"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8",
		"0 @I1@ INDI", "0 @F1@ FAM", "0 @U1@ SUBM", "0 TRLR")
	if len(got) != 0 {
		t.Errorf("got %v, want none", got)
	}
}

func TestUnreferenced_TypedOnlyPointersAreFollowed(t *testing.T) {
	t.Parallel()
	doc := decodeString(t,
		"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8",
		"0 @I1@ INDI", "1 NAME A /B/",
		"0 @S1@ SOUR", "1 TITL t",
		"0 @S2@ SOUR", "1 TITL u",
		"0 TRLR")
	ind := doc.GetIndividual("@I1@")
	if ind == nil {
		t.Fatal("no individual")
	}
	// Edited through the typed field only; the raw Tags still hold no SOUR.
	ind.SourceCitations = append(ind.SourceCitations, &gedcom.SourceCitation{SourceXRef: "@S1@"})

	var got []string
	for _, i := range NewWithOptions(&ValidateOptions{Strictness: StrictnessStrict, SkipDuplicateDetection: true}).ValidateAll(doc) {
		if i.Code == CodeUnreferencedRecord {
			got = append(got, i.RecordXRef)
		}
	}
	if strings.Join(got, ",") != "@S2@" {
		t.Errorf("Validator reported %v, want only @S2@", got)
	}

	sv := NewStreamingValidator(StreamingOptions{Strictness: StrictnessStrict})
	var streamed []string
	for _, r := range doc.Records {
		for _, i := range sv.ValidateRecord(r) {
			if i.Code == CodeUnreferencedRecord {
				streamed = append(streamed, i.RecordXRef)
			}
		}
	}
	for _, i := range sv.Finalize() {
		if i.Code == CodeUnreferencedRecord {
			streamed = append(streamed, i.RecordXRef)
		}
	}
	if strings.Join(streamed, ",") != "@S2@" {
		t.Errorf("StreamingValidator reported %v, want only @S2@", streamed)
	}
}

func TestUnreferenced_DuplicateXRefKeepsItsPointers(t *testing.T) {
	t.Parallel()
	// The second @S1@ is the only record that cites @R1@.
	got := bothUnreferenced(t,
		"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8",
		"0 @I1@ INDI", "1 SOUR @S1@",
		"0 @S1@ SOUR", "1 TITL t",
		"0 @S1@ SOUR", "1 REPO @R1@",
		"0 @R1@ REPO", "1 NAME r",
		"0 TRLR")
	if len(got) != 0 {
		t.Errorf("got %v, want none", got)
	}
}

func TestUnreferenced_StreamingKeepsNoGraphBelowStrict(t *testing.T) {
	t.Parallel()
	doc := decodeString(t,
		"0 HEAD", "1 GEDC", "2 VERS 5.5.1", "1 CHAR UTF-8",
		"0 @I1@ INDI", "1 SOUR @S1@",
		"0 @S1@ SOUR", "1 TITL t",
		"0 TRLR")
	sv := NewStreamingValidator(StreamingOptions{})
	for _, r := range doc.Records {
		sv.ValidateRecord(r)
	}
	if n := len(sv.graph.roots) + len(sv.graph.nodes); n != 0 {
		t.Errorf("graph holds %d entries at StrictnessNormal, want 0", n)
	}
}
