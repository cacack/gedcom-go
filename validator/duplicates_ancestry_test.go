package validator

import (
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// namesake returns the lines of an individual Dora /Specimen/ with the given
// further lines, for pairs that match on name and sex alone (0.70).
func namesake(xref string, more ...string) []string {
	return append([]string{"0 " + xref + " INDI", "1 NAME Dora /Specimen/", "1 SEX F"}, more...)
}

// TestFindPotentialDuplicates_AncestorLinkVetoes: nobody is their own
// ancestor, so a pair the file links as ancestor and descendant is not
// reported, in either record order and whatever the link's PEDI, while
// namesakes with no such link still are (#1169).
func TestFindPotentialDuplicates_AncestorLinkVetoes(t *testing.T) {
	mother := namesake("@I5@", "1 FAMS @F3@")
	daughter := namesake("@I6@", "1 BIRT", "2 DATE 2 FEB 1900", "1 FAMC @F3@")
	family := []string{"0 @F3@ FAM", "1 WIFE @I5@", "1 CHIL @I6@"}

	// A grandmother and granddaughter of one name, with a son between them.
	between := []string{"0 @I7@ INDI", "1 NAME Carl /Specimen/", "1 SEX M", "1 FAMC @F3@", "1 FAMS @F4@"}
	granddaughter := namesake("@I6@", "1 FAMC @F4@")
	generations := []string{
		"0 @F3@ FAM", "1 WIFE @I5@", "1 CHIL @I7@",
		"0 @F4@ FAM", "1 HUSB @I7@", "1 CHIL @I6@",
	}

	pedigree := func(pedi string) []string {
		return slices.Concat(mother, namesake("@I6@", "1 FAMC @F3@", "2 PEDI "+pedi), family)
	}

	tests := []struct {
		name     string
		lines    []string
		wantPair bool
	}{
		{name: "mother first", lines: slices.Concat(mother, daughter, family)},
		{name: "daughter first", lines: slices.Concat(daughter, mother, family)},
		{name: "grandmother first", lines: slices.Concat(mother, between, granddaughter, generations)},
		{name: "granddaughter first", lines: slices.Concat(granddaughter, between, mother, generations)},
		{name: "adopted", lines: pedigree("adopted")},
		{name: "foster", lines: pedigree("foster")},
		{name: "sealing", lines: pedigree("sealing")},
		{name: "other", lines: pedigree("other")},
		{
			name: "siblings",
			lines: slices.Concat(
				[]string{"0 @I9@ INDI", "1 NAME Anna /Example/", "1 SEX F", "1 FAMS @F3@"},
				namesake("@I5@", "1 FAMC @F3@"), namesake("@I6@", "1 FAMC @F3@"),
				[]string{"0 @F3@ FAM", "1 WIFE @I9@", "1 CHIL @I5@", "1 CHIL @I6@"}),
			wantPair: true,
		},
		{
			// The link counts only when both sides record it, as in
			// Individual.Parents.
			name:     "link recorded on one side only",
			lines:    slices.Concat(mother, daughter, []string{"0 @F3@ FAM", "1 WIFE @I5@"}),
			wantPair: true,
		},
		{name: "no link", lines: slices.Concat(namesake("@I5@"), namesake("@I6@")), wantPair: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pairs := New().FindPotentialDuplicates(decodeLines(t, tt.lines...))
			if _, ok := findPair(pairs, "@I5@", "@I6@"); ok != tt.wantPair {
				t.Errorf("pair reported = %v, want %v", ok, tt.wantPair)
			}
		})
	}
}

// motherAndDaughter returns two linked namesakes, @I5@ and her child @I6@.
func motherAndDaughter() []string {
	return slices.Concat(
		namesake("@I5@", "1 FAMS @F3@"), namesake("@I6@", "1 FAMC @F3@"),
		[]string{"0 @F3@ FAM", "1 WIFE @I5@", "1 CHIL @I6@"})
}

// TestFindDuplicates_DisableAncestorVeto: with the veto off the linked pair
// is reported as it was before it existed, so a wrongly linked duplicate can
// be found.
func TestFindDuplicates_DisableAncestorVeto(t *testing.T) {
	doc := decodeLines(t, motherAndDaughter()...)
	report := NewDuplicateDetector(&DuplicateConfig{DisableAncestorVeto: true}).FindDuplicatesReport(doc)
	pair, ok := findPair(report.Pairs, "@I5@", "@I6@")
	if !ok {
		t.Fatal("pair not reported with the veto disabled")
	}
	assertConfidence(t, pair, 0.7)
	if len(report.LimitIssues) != 0 {
		t.Errorf("limit issues = %v, want none", report.LimitIssues)
	}
}

// TestFindDuplicatesBetween_NoAncestorVeto: no link joins two documents, so
// one file's mother is still paired with the other file's daughter even when
// both files hold the link and the same XRefs.
func TestFindDuplicatesBetween_NoAncestorVeto(t *testing.T) {
	a, b := decodeLines(t, motherAndDaughter()...), decodeLines(t, motherAndDaughter()...)
	for _, config := range []*DuplicateConfig{nil, relativesConfig} {
		if got := len(NewDuplicateDetector(config).FindDuplicatesBetween(a, b)); got != 4 {
			t.Errorf("config %+v: got %d pairs, want all 4", config, got)
		}
	}
}

// TestFindDuplicates_AncestorVeto_SpousePass: the veto also covers the pairs
// only CompareRelatives compares, those sharing a spouse's name but not a
// surname, and forgets one group's members when it moves to the next.
func TestFindDuplicates_AncestorVeto_SpousePass(t *testing.T) {
	// @AW@ is the mother of @BW@; both married a John Smith and had an Ann
	// and a Thomas.
	lines := slices.Concat(marriedFamily("A", "Mary /Smith/"), marriedFamily("B", "Mary /Jones/"),
		[]string{"0 @L@ FAM", "1 WIFE @AW@", "1 CHIL @BW@"})
	lines = replaceLine(lines, "0 @AW@ INDI", "0 @AW@ INDI\n1 FAMS @L@")
	lines = replaceLine(lines, "0 @BW@ INDI", "0 @BW@ INDI\n1 FAMC @L@")
	doc := decodeLines(t, lines...)

	pairs := NewDuplicateDetector(relativesConfig).FindDuplicates(doc)
	if _, ok := findPair(pairs, "@AW@", "@BW@"); ok {
		t.Error("linked pair reported by the spouse pass")
	}
	if _, ok := findPair(pairs, "@AH@", "@BH@"); !ok {
		t.Error("the unlinked husbands are no longer reported")
	}
	off := &DuplicateConfig{CompareRelatives: true, DisableAncestorVeto: true}
	if _, ok := findPair(NewDuplicateDetector(off).FindDuplicates(doc), "@AW@", "@BW@"); !ok {
		t.Error("pair not reported with the veto disabled")
	}
}

// TestFindDuplicates_AncestorVeto_Cycle: detection finishes when parent links
// form a cycle. The two on it are linked to each other and ruled out, and so
// is their descendant with each; two siblings below it are still a pair.
func TestFindDuplicates_AncestorVeto_Cycle(t *testing.T) {
	doc := decodeLines(t, slices.Concat(
		namesake("@A@", "1 FAMC @F1@", "1 FAMS @F2@"),
		namesake("@B@", "1 FAMC @F2@", "1 FAMS @F1@"),
		namesake("@C@", "1 FAMC @F2@"),
		namesake("@SELF@", "1 FAMC @F3@", "1 FAMS @F3@"),
		[]string{"0 @F1@ FAM", "1 WIFE @B@", "1 CHIL @A@"},
		[]string{"0 @F2@ FAM", "1 WIFE @A@", "1 CHIL @B@", "1 CHIL @C@"},
		[]string{"0 @F3@ FAM", "1 WIFE @SELF@", "1 CHIL @SELF@"},
	)...)

	report := NewDuplicateDetector(nil).FindDuplicatesReport(doc)
	for _, p := range [][2]string{{"@A@", "@B@"}, {"@A@", "@C@"}, {"@B@", "@C@"}} {
		if _, ok := findPair(report.Pairs, p[0], p[1]); ok {
			t.Errorf("linked pair %v reported", p)
		}
	}
	if len(report.Pairs) != 3 {
		t.Errorf("got %d pairs, want 3: @SELF@ with each of the others", len(report.Pairs))
	}
	if len(report.LimitIssues) != 0 {
		t.Errorf("limit issues = %v, want none: a cycle is not a cut", report.LimitIssues)
	}
}

// lineOfDescent builds a document of a chain of generations+1 people, each
// the parent of the next, whose first and last are namesakes, and extra
// further namesakes who are siblings of the last.
func lineOfDescent(generations, extra int) *gedcom.Document {
	people := make([]*gedcom.Individual, generations+1)
	families := make([]*gedcom.Family, generations)
	for i := range people {
		people[i] = &gedcom.Individual{XRef: fmt.Sprintf("@I%d@", i)}
	}
	for i := range families {
		xref := fmt.Sprintf("@F%d@", i)
		families[i] = &gedcom.Family{XRef: xref, Wife: people[i].XRef, Children: []string{people[i+1].XRef}}
		people[i].SpouseInFamilies = []gedcom.FamilyLink{{FamilyXRef: xref}}
		people[i+1].ChildInFamilies = []gedcom.FamilyLink{{FamilyXRef: xref}}
	}
	last := families[generations-1]
	for i := range extra {
		sibling := &gedcom.Individual{
			XRef:            fmt.Sprintf("@X%d@", i),
			ChildInFamilies: []gedcom.FamilyLink{{FamilyXRef: last.XRef}},
		}
		last.Children = append(last.Children, sibling.XRef)
		people = append(people, sibling)
	}
	for i, ind := range people {
		if i == 0 || i >= generations {
			ind.Sex = "F"
			ind.Names = []*gedcom.PersonalName{{Full: "Dora /Specimen/", Given: "Dora", Surname: "Specimen"}}
		}
	}
	return makeDocument(people, families)
}

// TestFindDuplicates_AncestorVeto_Bounds: a link past a bound is missed, so
// the pair is reported and the notice counts the individuals whose ancestry
// was cut; at the bound the pair is ruled out and there is no notice.
func TestFindDuplicates_AncestorVeto_Bounds(t *testing.T) {
	tests := []struct {
		name         string
		generations  int
		siblings     int // of the last person, namesakes left out
		repeatedFAMC int
		wantPair     bool
	}{
		{name: "at the walk bound", generations: maxAncestryLinks},
		{name: "past the walk bound", generations: maxAncestryLinks + 1, wantPair: true},
		// Reading the last person's parents costs their FAMC, the family's
		// CHIL and the mother's FAMS.
		{name: "at the read bound", generations: 1, siblings: maxParentLinkReads - 3},
		{name: "past the read bound", generations: 1, siblings: maxParentLinkReads - 2, wantPair: true},
		{name: "one family named by many FAMC", generations: 1, repeatedFAMC: maxParentLinkReads, wantPair: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := lineOfDescent(tt.generations, 0)
			last := doc.GetIndividual(fmt.Sprintf("@I%d@", tt.generations))
			fam := doc.GetFamily(last.ChildInFamilies[0].FamilyXRef)
			for i := range tt.siblings {
				fam.Children = append(fam.Children, fmt.Sprintf("@S%d@", i))
			}
			for range tt.repeatedFAMC {
				last.ChildInFamilies = append(last.ChildInFamilies, last.ChildInFamilies[0])
			}

			report := NewDuplicateDetector(nil).FindDuplicatesReport(doc)
			if _, ok := findPair(report.Pairs, "@I0@", last.XRef); ok != tt.wantPair {
				t.Errorf("pair reported = %v, want %v", ok, tt.wantPair)
			}
			if !tt.wantPair {
				if len(report.LimitIssues) != 0 {
					t.Errorf("limit issues = %v, want none", report.LimitIssues)
				}
				return
			}
			if len(report.LimitIssues) != 1 {
				t.Fatalf("got %d limit issues, want 1", len(report.LimitIssues))
			}
			issue := report.LimitIssues[0]
			if got := issue.Details["truncated_ancestries"]; got != "1" {
				t.Errorf("truncated_ancestries = %q, want 1", got)
			}
			want := "Duplicate detection read only part of the ancestry of 1 individual(s); " +
				"some reported pairs may be a person and their own ancestor"
			if issue.Message != want {
				t.Errorf("message = %q, want %q", issue.Message, want)
			}
		})
	}
}

// TestFindDuplicates_AncestorVeto_NearestFirst: a walk that is cut has met
// the nearest ancestors, so a parent is ruled out however deep the pedigree.
func TestFindDuplicates_AncestorVeto_NearestFirst(t *testing.T) {
	doc := lineOfDescent(maxAncestryLinks+1, 0)
	last := doc.GetIndividual(fmt.Sprintf("@I%d@", maxAncestryLinks+1))
	parent := doc.GetIndividual(fmt.Sprintf("@I%d@", maxAncestryLinks))
	parent.Names, parent.Sex = last.Names, last.Sex

	report := NewDuplicateDetector(nil).FindDuplicatesReport(doc)
	if _, ok := findPair(report.Pairs, parent.XRef, last.XRef); ok {
		t.Error("parent and child reported")
	}
}

// TestFindDuplicates_AncestorVeto_CutWithoutPair: a cut walk that still finds
// the link leaves no doubtful pair, so there is no notice.
func TestFindDuplicates_AncestorVeto_CutWithoutPair(t *testing.T) {
	doc := lineOfDescent(maxAncestryLinks+1, 0)
	first, last := doc.GetIndividual("@I0@"), doc.GetIndividual(fmt.Sprintf("@I%d@", maxAncestryLinks+1))
	parent := doc.GetIndividual(fmt.Sprintf("@I%d@", maxAncestryLinks))
	parent.Names, parent.Sex = last.Names, last.Sex
	first.Names = nil

	report := NewDuplicateDetector(nil).FindDuplicatesReport(doc)
	if len(report.Pairs) != 0 || len(report.LimitIssues) != 0 {
		t.Errorf("got %d pairs and limit issues %v, want neither", len(report.Pairs), report.LimitIssues)
	}
}

// manySmallGroups builds a line of descent as deep as a walk goes with pairs
// of namesake siblings near its end, each pair a surname group of its own
// ("P00000", "P00001" and so on), so that every sibling's walk is about as
// long as one can be.
func manySmallGroups(pairs int) *gedcom.Document {
	const spread = 50 // families the pairs share, to stay within maxParentLinkReads
	line := lineOfDescent(maxAncestryLinks, 0)
	people, families := line.Individuals(), line.Families()
	for i := range 2 * pairs {
		fam := families[len(families)-1-i/2%spread]
		surname := fmt.Sprintf("P%05d", i/2)
		sibling := &gedcom.Individual{
			XRef:            fmt.Sprintf("@P%d@", i),
			Sex:             "F",
			Names:           []*gedcom.PersonalName{{Full: "Dora /" + surname + "/", Given: "Dora", Surname: surname}},
			ChildInFamilies: []gedcom.FamilyLink{{FamilyXRef: fam.XRef}},
		}
		fam.Children = append(fam.Children, sibling.XRef)
		people = append(people, sibling)
	}
	return makeDocument(people, families)
}

// TestFindDuplicates_AncestorVeto_SweepBudget: many small groups under one
// deep ancestry share the sweep's budget of links. The groups compared after
// it is spent miss a distant link, say so on the notice, and still rule out a
// parent; which groups those are does not vary between runs.
func TestFindDuplicates_AncestorVeto_SweepBudget(t *testing.T) {
	const pairs = 1000
	doc := manySmallGroups(pairs)
	budget := baseSweepAncestryLinks + sweepAncestryLinksPerIndividual*len(doc.Individuals())
	if needed := 2 * pairs * (maxAncestryLinks - 50); needed < budget*5/4 {
		t.Fatalf("the walks need %d links, too few to spend the budget of %d", needed, budget)
	}
	// Give the line's first person the name of the first group and the
	// second person that of the last, and put a mother and daughter in the
	// group compared after every other.
	doc.GetIndividual("@I0@").Names = doc.GetIndividual("@P0@").Names
	doc.GetIndividual("@I1@").Names = doc.GetIndividual("@P1999@").Names
	doc.GetIndividual("@I1@").Sex = "F"
	mother := doc.GetIndividual(fmt.Sprintf("@I%d@", maxAncestryLinks-1))
	daughter := doc.GetIndividual(fmt.Sprintf("@I%d@", maxAncestryLinks))
	mother.Names = []*gedcom.PersonalName{{Full: "Dora /Zuletzt/", Given: "Dora", Surname: "Zuletzt"}}
	mother.Sex, daughter.Names = "F", mother.Names

	d := NewDuplicateDetector(nil)
	report := d.FindDuplicatesReport(doc)
	if _, ok := findPair(report.Pairs, "@I0@", "@P0@"); ok {
		t.Error("distant ancestor reported by the first group, within the budget")
	}
	if _, ok := findPair(report.Pairs, "@I1@", "@P1999@"); !ok {
		t.Error("distant ancestor not reported by the last group, past the budget")
	}
	if _, ok := findPair(report.Pairs, mother.XRef, daughter.XRef); ok {
		t.Error("mother and daughter reported past the budget")
	}
	if len(report.LimitIssues) != 1 {
		t.Fatalf("got %d limit issues, want 1", len(report.LimitIssues))
	}
	again := d.FindDuplicatesReport(doc)
	if !slices.Equal(pairLines(again.Pairs), pairLines(report.Pairs)) {
		t.Error("pairs vary between runs")
	}
	got, want := again.LimitIssues[0].Details["truncated_ancestries"], report.LimitIssues[0].Details["truncated_ancestries"]
	if got != want {
		t.Errorf("truncated_ancestries varies between runs: %s, then %s", want, got)
	}
}

// TestAncestryVeto_ReusesMemory: one group's ancestor lists are reused by the
// next, so what a sweep holds does not grow with the number of groups.
func TestAncestryVeto_ReusesMemory(t *testing.T) {
	if raceDetectorEnabled {
		t.Skip("allocation counts are not meaningful under the race detector")
	}
	const size, groups = 50, 20
	doc := lineOfDescent(size*groups-1, 0)
	people := doc.Individuals()
	v := NewDuplicateDetector(nil).newAncestryVeto(doc, len(people), new(skippedGroups))
	sweep := func() {
		for group := range slices.Chunk(people, size) {
			v.startGroup(group)
			for i := range group {
				if !v.linked(group[0], group[i]) && i > 0 {
					t.Errorf("%s and %s not linked", group[0].XRef, group[i].XRef)
				}
			}
		}
	}
	sweep() // reads every parent and sizes the lists
	if allocs := testing.AllocsPerRun(5, sweep); allocs != 0 {
		t.Errorf("%.0f allocations over %d further groups, want 0", allocs, groups)
	}
}

// TestFindDuplicates_AncestorVeto_NoAllocsPerPair: a pair the veto rules out
// allocates nothing, like any other rejected pair. Every pair of the chain's
// namesakes is linked.
func TestFindDuplicates_AncestorVeto_NoAllocsPerPair(t *testing.T) {
	if raceDetectorEnabled {
		t.Skip("allocation counts are not meaningful under the race detector")
	}
	const n = 200
	doc := lineOfDescent(n-1, 0)
	for _, ind := range doc.Individuals() {
		ind.Names, ind.Sex = doc.GetIndividual("@I0@").Names, "F"
	}
	d := NewDuplicateDetector(nil)
	if got := len(d.FindDuplicates(doc)); got != 0 {
		t.Fatalf("got %d pairs, want 0", got)
	}

	pairs := n * (n - 1) / 2
	allocs := testing.AllocsPerRun(5, func() { _ = d.FindDuplicates(doc) })
	if perPair := allocs / float64(pairs); perPair > 0.2 {
		t.Errorf("%.0f allocations over %d ruled-out pairs, %.2f per pair; want only the per-individual setup",
			allocs, pairs, perPair)
	}
}

// TestFindDuplicates_AncestorVeto_Concurrent: one detector sweeps one
// document from several goroutines, each with its own ancestry (under -race).
func TestFindDuplicates_AncestorVeto_Concurrent(t *testing.T) {
	doc := lineOfDescent(50, 20)
	d := NewDuplicateDetector(nil)
	want := pairLines(d.FindDuplicates(doc))
	if len(want) != 21*20/2 {
		t.Fatalf("got %d pairs, want %d: the siblings with each other", len(want), 21*20/2)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if got := pairLines(d.FindDuplicates(doc)); !slices.Equal(got, want) {
				t.Errorf("got %d pairs, want %d", len(got), len(want))
			}
		})
	}
	wg.Wait()
}

// BenchmarkFindDuplicates_DeepAncestry is the ancestor veto's worst case for
// one group: a full surname group of namesakes who all share one ancestry as
// deep as a walk goes, against the same sweep with the veto off.
func BenchmarkFindDuplicates_DeepAncestry(b *testing.B) {
	benchmarkAncestorVeto(b, lineOfDescent(maxAncestryLinks, DefaultMaxGroupSize-2))
}

// BenchmarkFindDuplicates_DeepAncestryManyGroups is its worst case for a
// document: 20,000 surname pairs under one such ancestry, which spend the
// sweep's whole budget of links.
func BenchmarkFindDuplicates_DeepAncestryManyGroups(b *testing.B) {
	benchmarkAncestorVeto(b, manySmallGroups(20000))
}

func benchmarkAncestorVeto(b *testing.B, doc *gedcom.Document) {
	for _, off := range []bool{false, true} {
		b.Run(fmt.Sprintf("disabled=%v", off), func(b *testing.B) {
			d := NewDuplicateDetector(&DuplicateConfig{DisableAncestorVeto: off})
			b.ReportAllocs()
			for b.Loop() {
				d.FindDuplicatesReport(doc)
			}
		})
	}
}
