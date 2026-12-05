package gedcom_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// boundedFixture is three linked families: @F3@ (parents of @I6@), @F1@
// (parents of @I3@, @I4@, @I5@) and @F2@ (@I3@ and @I6@, parents of @I7@).
const boundedFixture = `0 HEAD
1 GEDC
2 VERS 5.5.1
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
1 SUBM @U1@
0 @U1@ SUBM
1 NAME Example Submitter
0 @R1@ REPO
1 NAME Example Archive
0 @S1@ SOUR
1 TITL Example Parish Register
1 REPO @R1@
0 @N1@ NOTE A shared note
0 @O1@ OBJE
1 FILE example.jpg
2 FORM jpg
0 @I1@ INDI
1 NAME Adam /Example/
1 SEX M
1 SOUR @S1@
1 FAMS @F1@
0 @I2@ INDI
1 NAME Beth /Example/
1 SEX F
1 FAMS @F1@
0 @I3@ INDI
1 NAME Carl /Example/
1 SEX M
1 FAMC @F1@
1 FAMS @F2@
0 @I4@ INDI
1 NAME Dora /Example/
1 SEX F
1 FAMC @F1@
1 ASSO @I8@
2 RELA Godfather
0 @I5@ INDI
1 NAME Eli /Example/
1 FAMC @F1@
0 @I6@ INDI
1 NAME Fay /Sample/
1 SEX F
1 FAMC @F3@
1 FAMS @F2@
1 NOTE @N1@
0 @I7@ INDI
1 NAME Gus /Example/
1 FAMC @F2@
1 OBJE @O1@
0 @I8@ INDI
1 NAME Hal /Sample/
1 FAMS @F3@
0 @I9@ INDI
1 NAME Ida /Sample/
1 FAMS @F3@
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 CHIL @I3@
2 _FREL Natural
1 CHIL @I4@
1 MARR
2 DATE 1900
2 SOUR @S1@
1 CHIL @I5@
0 @F2@ FAM
1 HUSB @I3@
1 WIFE @I6@
1 CHIL @I7@
0 @F3@ FAM
1 HUSB @I8@
1 WIFE @I9@
1 CHIL @I6@
0 TRLR
`

func decodeBounded(t *testing.T) *gedcom.Document {
	t.Helper()
	doc, err := decoder.Decode(strings.NewReader(boundedFixture))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return doc
}

func recordXRefs(doc *gedcom.Document) []string {
	var out []string
	for _, r := range doc.Records {
		out = append(out, r.XRef)
	}
	slices.Sort(out)
	return out
}

// assertSelfContained fails if any record in doc points at a record doc
// does not hold.
func assertSelfContained(t *testing.T, doc *gedcom.Document) {
	t.Helper()
	for _, r := range doc.Records {
		gedcom.VisitForVersion(r, doc.Header.DeclaredVersion, func(ref string) {
			if doc.GetRecord(ref) == nil {
				t.Errorf("%s points outside the result at %s", r.XRef, ref)
			}
		})
	}
}

func TestBoundedSubset_OneIndividual(t *testing.T) {
	doc := decodeBounded(t)
	sub, dropped, err := doc.BoundedSubset([]string{"@I3@"})
	if err != nil {
		t.Fatalf("BoundedSubset: %v", err)
	}

	want := []string{"@F1@", "@F2@", "@I3@", "@R1@", "@S1@", "@U1@"}
	if got := recordXRefs(sub); !slices.Equal(got, want) {
		t.Errorf("records = %v, want %v", got, want)
	}
	assertSelfContained(t, sub)

	wantDropped := []gedcom.DroppedPointer{
		{XRef: "@F1@", Tag: "HUSB", Target: "@I1@", Restorable: true, Position: 1},
		{XRef: "@F1@", Tag: "WIFE", Target: "@I2@", Restorable: true, Position: 2},
		{XRef: "@F1@", Tag: "CHIL", Target: "@I4@", Restorable: true, Position: 4},
		{XRef: "@F1@", Tag: "CHIL", Target: "@I5@", Restorable: true, Position: 6},
		{XRef: "@F2@", Tag: "WIFE", Target: "@I6@", Restorable: true, Position: 2},
		{XRef: "@F2@", Tag: "CHIL", Target: "@I7@", Restorable: true, Position: 3},
	}
	if !reflect.DeepEqual(dropped, wantDropped) {
		t.Errorf("dropped = %+v\nwant %+v", dropped, wantDropped)
	}

	f1 := sub.GetFamily("@F1@")
	if f1.Husband != "" || f1.Wife != "" || !slices.Equal(f1.Children, []string{"@I3@"}) {
		t.Errorf("typed F1 = husband %q wife %q children %v", f1.Husband, f1.Wife, f1.Children)
	}
	// The CHIL kept its subordinate _FREL; the MARR and its citation stay.
	var lines []string
	for _, tag := range sub.GetRecord("@F1@").Tags {
		lines = append(lines, tag.Tag+" "+tag.Value)
	}
	wantLines := []string{"CHIL @I3@", "_FREL Natural", "MARR ", "DATE 1900", "SOUR @S1@"}
	if !slices.Equal(lines, wantLines) {
		t.Errorf("F1 lines = %q, want %q", lines, wantLines)
	}

	// The source is not mutated.
	if got := doc.GetFamily("@F1@").Husband; got != "@I1@" {
		t.Errorf("source F1 husband = %q", got)
	}
}

// TestBoundedSubset_TypedMatchesTags pins the typed pruning to what the
// decoder builds from the pruned Tags.
func TestBoundedSubset_TypedMatchesTags(t *testing.T) {
	doc := decodeBounded(t)
	for _, seeds := range [][]string{{"@I3@"}, {"@I4@"}, {"@I4@", "@I8@"}, {"@I6@", "@I9@"}, {"@I7@"}} {
		sub, _, err := doc.BoundedSubset(seeds)
		if err != nil {
			t.Fatalf("%v: %v", seeds, err)
		}
		rebuilt := sub.Clone()
		decoder.SyncEntities(rebuilt)
		for i, r := range sub.Records {
			if !reflect.DeepEqual(r.Entity, rebuilt.Records[i].Entity) {
				t.Errorf("%v: %s typed entity differs from one built from its Tags", seeds, r.XRef)
			}
		}
	}
}

func TestBoundedSubset_Association(t *testing.T) {
	doc := decodeBounded(t)
	sub, dropped, err := doc.BoundedSubset([]string{"@I4@"})
	if err != nil {
		t.Fatal(err)
	}
	if got := sub.GetIndividual("@I4@").Associations; len(got) != 0 {
		t.Errorf("associations = %+v, want none", got)
	}
	want := gedcom.DroppedPointer{XRef: "@I4@", Tag: "ASSO", Target: "@I8@", Restorable: false, Position: 4}
	if !slices.Contains(dropped, want) {
		t.Errorf("dropped = %+v, want it to hold %+v", dropped, want)
	}

	// With the associate inside the set, the ASSO stays.
	sub, _, err = doc.BoundedSubset([]string{"@I4@", "@I8@"})
	if err != nil {
		t.Fatal(err)
	}
	if got := sub.GetIndividual("@I4@").Associations; len(got) != 1 {
		t.Errorf("associations = %+v, want one", got)
	}
}

// A dropped line's Position counts the record's level-1 lines from 1, the
// dropped ones included, and skips a nil tag; a line below level 1 has none.
func TestBoundedSubset_DroppedPosition(t *testing.T) {
	doc := gedcom.NewDocument(gedcom.Version551)
	for _, r := range []*gedcom.Record{
		{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: &gedcom.Individual{XRef: "@I1@"}, Tags: []*gedcom.Tag{
			nil,
			{Level: 1, Tag: "NAME", Value: "Ann /Example/"},
			{Level: 1, Tag: "ASSO", Value: "@I2@"},
			{Level: 2, Tag: "RELA", Value: "Friend"},
			{Level: 1, Tag: "EVEN"},
			{Level: 2, Tag: "ASSO", Value: "@I2@"},
			{Level: 1, Tag: "ASSO", Value: "@I3@"},
		}},
		{XRef: "@I2@", Type: gedcom.RecordTypeIndividual, Entity: &gedcom.Individual{XRef: "@I2@"}},
		{XRef: "@I3@", Type: gedcom.RecordTypeIndividual, Entity: &gedcom.Individual{XRef: "@I3@"}},
	} {
		if err := doc.AddRecord(r); err != nil {
			t.Fatal(err)
		}
	}
	_, dropped, err := doc.BoundedSubset([]string{"@I1@"})
	if err != nil {
		t.Fatal(err)
	}
	want := []gedcom.DroppedPointer{
		{XRef: "@I1@", Tag: "ASSO", Target: "@I2@", Position: 2},
		{XRef: "@I1@", Tag: "ASSO", Target: "@I2@"},
		{XRef: "@I1@", Tag: "ASSO", Target: "@I3@", Position: 4},
	}
	if !reflect.DeepEqual(dropped, want) {
		t.Errorf("dropped = %+v\nwant %+v", dropped, want)
	}
}

func TestBoundedSubset_AllIndividualsIsWholeDocument(t *testing.T) {
	doc := decodeBounded(t)
	var all []string
	for _, r := range doc.Records {
		if r.IsIndividual() {
			all = append(all, r.XRef)
		}
	}
	sub, dropped, err := doc.BoundedSubset(all)
	if err != nil {
		t.Fatal(err)
	}
	if len(dropped) != 0 {
		t.Errorf("dropped = %+v, want none", dropped)
	}
	if !slices.Equal(recordXRefs(sub), recordXRefs(doc)) {
		t.Errorf("records = %v, want %v", recordXRefs(sub), recordXRefs(doc))
	}
}

func TestBoundedSubset_Errors(t *testing.T) {
	doc := decodeBounded(t)

	_, _, err := doc.BoundedSubset([]string{"@I99@"})
	var unknown *gedcom.UnknownXRefError
	if !errors.As(err, &unknown) || !unknown.IsSeed || unknown.XRef != "@I99@" {
		t.Errorf("unknown seed: err = %v", err)
	}

	_, _, err = doc.BoundedSubset([]string{"@F1@"})
	if !errors.Is(err, gedcom.ErrNotIndividual) {
		t.Errorf("family seed: err = %v, want ErrNotIndividual", err)
	}

	var nilDoc *gedcom.Document
	if _, _, err := nilDoc.BoundedSubset(nil); err == nil {
		t.Error("nil document: want an error")
	}

	dangling, err := decoder.Decode(strings.NewReader(strings.Replace(boundedFixture, "1 NOTE @N1@", "1 NOTE @N9@", 1)))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = dangling.BoundedSubset([]string{"@I6@"})
	if !errors.As(err, &unknown) || unknown.IsSeed || unknown.XRef != "@N9@" {
		t.Errorf("dangling reference: err = %v", err)
	}
}

func TestBoundedSubset_EmptySeedsKeepsSubmitter(t *testing.T) {
	doc := decodeBounded(t)
	sub, dropped, err := doc.BoundedSubset(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := recordXRefs(sub); !slices.Equal(got, []string{"@U1@"}) || len(dropped) != 0 {
		t.Errorf("records = %v, dropped = %v", got, dropped)
	}
	if sub.Header.Submitter != "@U1@" {
		t.Errorf("header submitter = %q", sub.Header.Submitter)
	}
}

// TestBoundedSubset_HandBuilt covers a record with no raw Tags, whose
// pointers are removed from the typed Entity and reported without a tag.
func TestBoundedSubset_HandBuilt(t *testing.T) {
	doc := gedcom.NewDocument(gedcom.Version551)
	add := func(r *gedcom.Record) {
		if err := doc.AddRecord(r); err != nil {
			t.Fatal(err)
		}
	}
	add(&gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: &gedcom.Individual{
		XRef:             "@I1@",
		SpouseInFamilies: []gedcom.FamilyLink{{FamilyXRef: "@F1@"}},
		Associations:     []*gedcom.Association{{IndividualXRef: "@I2@"}},
		Events:           []*gedcom.Event{{Type: "ADOP", FamilyXRef: "@F2@"}},
		Attributes: []*gedcom.Attribute{{Type: "OCCU", Associations: []*gedcom.Association{
			{IndividualXRef: "@I2@"}, {IndividualXRef: "@I1@"},
		}}},
	}})
	add(&gedcom.Record{XRef: "@I2@", Type: gedcom.RecordTypeIndividual, Entity: &gedcom.Individual{XRef: "@I2@"}})
	add(&gedcom.Record{XRef: "@F1@", Type: gedcom.RecordTypeFamily, Entity: &gedcom.Family{
		XRef: "@F1@", Husband: "@I1@", Wife: "@I2@", Children: []string{"@I2@"},
		ChildLinks: []gedcom.ChildLink{{XRef: "@I2@"}},
		Events:     []*gedcom.Event{{Type: "MARR", Associations: []*gedcom.Association{{IndividualXRef: "@I2@"}}}},
	}})
	add(&gedcom.Record{XRef: "@F2@", Type: gedcom.RecordTypeFamily, Entity: &gedcom.Family{XRef: "@F2@", Wife: "@I2@"}})

	sub, dropped, err := doc.BoundedSubset([]string{"@I1@"})
	if err != nil {
		t.Fatal(err)
	}
	assertSelfContained(t, sub)
	indi := sub.GetIndividual("@I1@")
	if len(indi.Associations) != 0 || indi.Events[0].FamilyXRef != "" ||
		len(indi.SpouseInFamilies) != 1 || indi.SpouseInFamilies[0].FamilyXRef != "@F1@" {
		t.Errorf("individual = %+v", indi)
	}
	if got := indi.Attributes[0].Associations; len(got) != 1 || got[0].IndividualXRef != "@I1@" {
		t.Errorf("attribute associations = %+v, want only @I1@", got)
	}
	fam := sub.GetFamily("@F1@")
	if fam.Husband != "@I1@" || fam.Wife != "" || len(fam.Children) != 0 || len(fam.ChildLinks) != 0 {
		t.Errorf("family = %+v", fam)
	}
	if got := fam.Events[0].Associations; got != nil {
		t.Errorf("family event associations = %+v, want none", got)
	}
	want := []gedcom.DroppedPointer{
		{XRef: "@I1@", Target: "@I2@"}, // ASSO
		{XRef: "@I1@", Target: "@F2@"}, // ADOP FAMC
		{XRef: "@I1@", Target: "@I2@"}, // OCCU ASSO
		{XRef: "@F1@", Target: "@I2@"}, // WIFE
		{XRef: "@F1@", Target: "@I2@"}, // CHIL
		{XRef: "@F1@", Target: "@I2@"}, // child link
		{XRef: "@F1@", Target: "@I2@"}, // MARR ASSO
	}
	if !reflect.DeepEqual(dropped, want) {
		t.Errorf("dropped = %+v, want %+v", dropped, want)
	}
}

// A header line pointing at a person outside the result is dropped with its
// subordinate lines; left behind, they would attach to the line before it.
func TestBoundedSubset_HeaderPointerDropsSubLines(t *testing.T) {
	src := strings.Replace(boundedFixture, "1 SUBM @U1@\n",
		"1 SUBM @U1@\n1 _HOME @I2@\n2 _NOTE Example home person\n1 _X keep\n", 1)
	doc, err := decoder.Decode(strings.NewReader(src))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	sub, _, err := doc.BoundedSubset([]string{"@I3@"})
	if err != nil {
		t.Fatalf("BoundedSubset: %v", err)
	}
	var lines []string
	for _, tag := range sub.Header.Tags {
		if strings.HasPrefix(tag.Tag, "_") {
			lines = append(lines, tag.Tag+" "+tag.Value)
		}
	}
	if want := []string{"_X keep"}; !slices.Equal(lines, want) {
		t.Errorf("header vendor lines = %q, want %q", lines, want)
	}
}

// An extension block under an event, an attribute, an ADDR, a source's TEXT or
// a CHIL line that points outside the result leaves the entity's copy of the
// lines, as it leaves Record.Tags.
func TestBoundedSubset_ExtensionPointerDropsBlock(t *testing.T) {
	const src = `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @I1@ INDI
1 BIRT
2 _SHAR @I9@
3 ROLE Witness
2 _XYZ keep
1 OCCU Smith
2 _SHAR @I9@
2 ADDR Main St
3 _SHAR @I9@
3 _XYZ keep
1 SOUR @S1@
0 @I2@ INDI
0 @I9@ INDI
0 @S1@ SOUR
1 TEXT Passage
2 _SHAR @I9@
2 _XYZ keep
1 REPO @R1@
0 @R1@ REPO
1 NAME Archive
1 ADDR Main St
2 _SHAR @I9@
2 _XYZ keep
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I2@
2 _SHAR @I9@
2 _XYZ keep
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	sub, _, err := doc.BoundedSubset([]string{"@I1@", "@I2@"})
	if err != nil {
		t.Fatal(err)
	}
	assertSelfContained(t, sub)
	onlyXYZ := func(tags []*gedcom.Tag) bool {
		return len(tags) == 1 && tags[0].Level == 1 && tags[0].Tag == "_XYZ" && tags[0].Value == "keep"
	}
	indi := sub.GetIndividual("@I1@")
	if got := indi.Events[0].Tags; !onlyXYZ(got) {
		t.Errorf("event Tags = %+v, want only _XYZ", got)
	}
	if got := indi.Attributes[0].Tags; got != nil {
		t.Errorf("attribute Tags = %+v, want none", got)
	}
	if got := indi.Attributes[0].AddressTags; !onlyXYZ(got) {
		t.Errorf("attribute AddressTags = %+v, want only _XYZ", got)
	}
	if got := sub.GetSource("@S1@").TextTags; !onlyXYZ(got) {
		t.Errorf("source TextTags = %+v, want only _XYZ", got)
	}
	if got := sub.GetRepository("@R1@").AddressTags; !onlyXYZ(got) {
		t.Errorf("repository AddressTags = %+v, want only _XYZ", got)
	}
	fam := sub.GetFamily("@F1@")
	if len(fam.ChildExtensions) != 1 || !onlyXYZ(fam.ChildExtensions[0].Tags) {
		t.Errorf("child extensions = %+v, want only _XYZ", fam.ChildExtensions)
	}
}

// TestBoundedSubset_SubstructurePointerDropsBlock checks that an extension
// block naming an individual outside the result is removed, with its
// subordinates, from the Tags of each substructure that holds one, as from
// Record.Tags, that the blocks beside it stay, and that a dropped spouse's
// extension subtags go with it.
// Ref: Issue #1105
func TestBoundedSubset_SubstructurePointerDropsBlock(t *testing.T) {
	const src = `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @I1@ INDI
1 NAME Ann /Example/
2 _SHAR @I9@
3 ROLE Witness
2 _XYZ keep
1 BIRT
2 PLAC Town
3 _SHAR @I9@
3 _XYZ keep
1 FAMS @F1@
2 _SHAR @I9@
2 _XYZ keep
1 NOTE Inline
2 _SHAR @I9@
2 _XYZ keep
1 OBJE
2 FILE a.jpg
3 FORM jpg
3 _SHAR @I9@
3 _XYZ keep
2 _SHAR @I9@
2 _XYZ keep
1 BAPL
2 _SHAR @I9@
2 _XYZ keep
1 CHAN
2 DATE 1 JAN 2020
2 _SHAR @I9@
2 _XYZ keep
1 SOUR @S1@
0 @I9@ INDI
0 @S1@ SOUR
1 DATA
2 _SHAR @I9@
2 _XYZ keep
1 REPO @R1@
2 _SHAR @I9@
2 _XYZ keep
0 @R1@ REPO
1 NAME Archive
0 @F1@ FAM
1 HUSB @I1@
2 _PREF Y
1 WIFE @I9@
2 _PREF N
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	sub, _, err := doc.BoundedSubset([]string{"@I1@"})
	if err != nil {
		t.Fatal(err)
	}
	assertSelfContained(t, sub)
	onlyXYZ := func(tags []*gedcom.Tag) bool {
		return len(tags) == 1 && tags[0].Level == 1 && tags[0].Tag == "_XYZ" && tags[0].Value == "keep"
	}
	indi := sub.GetIndividual("@I1@")
	source := sub.GetSource("@S1@")
	for _, c := range []struct {
		name string
		tags []*gedcom.Tag
	}{
		{"name", indi.Names[0].Tags},
		{"place", indi.Events[0].PlaceDetail.Tags},
		{"spouse link", indi.SpouseInFamilies[0].Tags},
		{"inline note", indi.InlineNoteDetails[0].Tags},
		{"media link", indi.Media[0].Tags},
		{"media file", indi.Media[0].Files[0].Tags},
		{"ordinance", indi.LDSOrdinances[0].Tags},
		{"CHAN", indi.ChangeDate.Tags},
		{"source DATA", source.Data.Tags},
		{"REPO link", source.RepositoryLinks[0].Tags},
	} {
		if !onlyXYZ(c.tags) {
			t.Errorf("%s Tags = %+v, want only _XYZ", c.name, c.tags)
		}
	}
	// The dropped WIFE goes with its _PREF; the kept HUSB keeps its own.
	fam := sub.GetFamily("@F1@")
	if fam.Wife != "" || fam.WifeTags != nil || len(fam.HusbandTags) != 1 {
		t.Errorf("family Wife = %q, WifeTags = %+v, HusbandTags = %+v; want the wife's gone and the husband's kept",
			fam.Wife, fam.WifeTags, fam.HusbandTags)
	}
}

// TestBoundedSubset_StringPayloadPointerDropsBlock checks that an extension
// block naming an individual outside the result is removed from the Tags held
// beside a string payload, as from Record.Tags, that the blocks beside it
// stay, and that a dropped event FAMC's extension subtags, and its ADOP's, go
// with it.
// Ref: Issue #1110
func TestBoundedSubset_StringPayloadPointerDropsBlock(t *testing.T) {
	const src = `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME Ann /Example/
2 TYPE BIRTH
3 _SHAR @I9@
3 _XYZ keep
1 BIRT
2 DATE 2000
3 _SHAR @I9@
3 _XYZ keep
1 ADOP
2 FAMC @F9@
3 ADOP BOTH
4 _XYZ adop
3 _XYZ famc
1 FAMC @F1@
2 PEDI BIRTH
3 _SHAR @I9@
3 _XYZ keep
1 BAPL
2 STAT COMPLETED
3 DATE 1 JAN 2000
4 _SHAR @I9@
4 _XYZ keep
3 _SHAR @I9@
3 _XYZ keep
1 CHAN
2 DATE 1 JAN 2020
3 _SHAR @I9@
3 _XYZ keep
1 SOUR @S1@
0 @I9@ INDI
1 FAMS @F9@
0 @F9@ FAM
1 HUSB @I9@
0 @F1@ FAM
1 CHIL @I1@
1 MARR
2 HUSB
3 AGE 30y
4 _SHAR @I9@
4 _XYZ keep
3 _SHAR @I9@
3 _XYZ keep
0 @S1@ SOUR
1 TITL Register
2 _SHAR @I9@
2 _XYZ keep
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	sub, _, err := doc.BoundedSubset([]string{"@I1@"})
	if err != nil {
		t.Fatal(err)
	}
	assertSelfContained(t, sub)
	onlyXYZ := func(tags []*gedcom.Tag) bool {
		return len(tags) == 1 && tags[0].Level == 1 && tags[0].Tag == "_XYZ" && tags[0].Value == "keep"
	}
	indi := sub.GetIndividual("@I1@")
	ord := indi.LDSOrdinances[0]
	marr := sub.GetFamily("@F1@").Events[0]
	for _, c := range []struct {
		name string
		tags []*gedcom.Tag
	}{
		{"name TYPE", indi.Names[0].TypeTags},
		{"event DATE", indi.Events[0].DateTags},
		{"FAMC PEDI", indi.ChildInFamilies[0].PedigreeTags},
		{"ordinance STAT", ord.StatusTags},
		{"ordinance STAT.DATE", ord.StatusDateTags},
		{"CHAN DATE", indi.ChangeDate.DateTags},
		{"family event HUSB", marr.HusbandTags},
		{"family event HUSB.AGE", marr.HusbandAgeTags},
		{"source TITL", sub.GetSource("@S1@").TitleTags},
	} {
		if !onlyXYZ(c.tags) {
			t.Errorf("%s Tags = %+v, want only _XYZ", c.name, c.tags)
		}
	}
	if adop := indi.Events[1]; adop.FamilyXRef != "" || adop.FamilyXRefTags != nil || adop.AdoptedByTags != nil {
		t.Errorf("adoption FamilyXRef = %q, FamilyXRefTags = %+v, AdoptedByTags = %+v; want all gone with @F9@",
			adop.FamilyXRef, adop.FamilyXRefTags, adop.AdoptedByTags)
	}
}

// TestBoundedSubset_ComparablePointerDropsBlock checks that an extension
// block naming an individual outside the result is removed from the
// index-aligned holders of comparable structures, as from Record.Tags, that
// the blocks beside it stay at their index, and that a dropped ALIA's
// extension subtags go with it while its Alias, cleared, stays aligned.
// Ref: Issue #1111
func TestBoundedSubset_ComparablePointerDropsBlock(t *testing.T) {
	const src = `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME Ann /Example/
2 TRAN Anne
3 _SHAR @I9@
3 _XYZ keep
1 BIRT
2 PLAC Paris
3 MAP
4 LATI N48.85
4 LONG E2.35
4 _SHAR @I9@
4 _XYZ keep
1 ALIA @I9@
2 _XYZ alias
1 ALIA @I1@
2 _SHAR @I9@
2 _XYZ keep
1 REFN 1
2 _SHAR @I9@
2 _XYZ keep
1 SOUR @S1@
0 @I9@ INDI
0 @S1@ SOUR
1 REPO @R1@
2 CALN 12
3 _SHAR @I9@
3 _XYZ keep
0 @R1@ REPO
1 NAME Archive
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	sub, _, err := doc.BoundedSubset([]string{"@I1@"})
	if err != nil {
		t.Fatal(err)
	}
	assertSelfContained(t, sub)
	onlyXYZ := func(tags []*gedcom.Tag) bool {
		return len(tags) == 1 && tags[0].Level == 1 && tags[0].Tag == "_XYZ" && tags[0].Value == "keep"
	}
	indi := sub.GetIndividual("@I1@")
	for _, c := range []struct {
		name string
		tags []*gedcom.Tag
	}{
		{"name TRAN", indi.Names[0].TransliterationTags[0]},
		{"place MAP", indi.Events[0].PlaceDetail.CoordinatesTags},
		{"second ALIA", indi.AliasTags[1]},
		{"REFN", indi.RefNumberTags[0]},
		{"CALN", sub.GetSource("@S1@").RepositoryLinks[0].CallNumberTags[0]},
	} {
		if !onlyXYZ(c.tags) {
			t.Errorf("%s Tags = %+v, want only _XYZ", c.name, c.tags)
		}
	}
	if len(indi.Aliases) != 2 || indi.Aliases[0].IndividualXRef != "" || indi.AliasTags[0] != nil {
		t.Errorf("Aliases = %+v, AliasTags = %+v; want the first cleared with its tags, both kept in place",
			indi.Aliases, indi.AliasTags)
	}
}
