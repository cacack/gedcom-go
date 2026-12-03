package decoder

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

const entityTestGedcom = `0 HEAD
1 SOUR Test
1 GEDC
2 VERS 5.5
1 CHAR UTF-8
0 @I1@ INDI
1 NAME John /Doe/
2 GIVN John
2 SURN Doe
1 SEX M
1 BIRT
2 DATE 15 JAN 1850
2 PLAC Springfield, IL
1 DEAT
2 DATE 20 MAR 1920
1 FAMC @F1@
0 @I2@ INDI
1 NAME Jane /Smith/
1 SEX F
1 FAMS @F1@
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 CHIL @I3@
1 MARR
2 DATE 10 JUN 1875
2 PLAC Chicago, IL
0 @I3@ INDI
1 NAME Child /Doe/
0 @S1@ SOUR
1 TITL Test Source
1 AUTH John Author
1 PUBL Test Publisher
0 TRLR
`

func TestPopulateEntities(t *testing.T) {
	doc, err := Decode(strings.NewReader(entityTestGedcom))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Test individuals
	individuals := doc.Individuals()
	if len(individuals) != 3 {
		t.Errorf("Individuals() = %d, want 3", len(individuals))
	}

	// Find John Doe
	john := doc.GetIndividual("@I1@")
	if john == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}
	if john.XRef != "@I1@" {
		t.Errorf("john.XRef = %s, want @I1@", john.XRef)
	}
	if len(john.Names) != 1 {
		t.Fatalf("len(john.Names) = %d, want 1", len(john.Names))
	}
	if john.Names[0].Given != "John" {
		t.Errorf("john.Names[0].Given = %s, want John", john.Names[0].Given)
	}
	if john.Names[0].Surname != "Doe" {
		t.Errorf("john.Names[0].Surname = %s, want Doe", john.Names[0].Surname)
	}
	if john.Sex != "M" {
		t.Errorf("john.Sex = %s, want M", john.Sex)
	}

	// Check events
	if len(john.Events) != 2 {
		t.Errorf("len(john.Events) = %d, want 2", len(john.Events))
	}

	// Check birth event
	var birthEvent, deathEvent *struct {
		Type  string
		Date  string
		Place string
	}
	for _, ev := range john.Events {
		if ev.Type == "BIRT" {
			birthEvent = &struct {
				Type  string
				Date  string
				Place string
			}{string(ev.Type), ev.Date, ev.PlaceName()}
		}
		if ev.Type == "DEAT" {
			deathEvent = &struct {
				Type  string
				Date  string
				Place string
			}{string(ev.Type), ev.Date, ev.PlaceName()}
		}
	}
	if birthEvent == nil {
		t.Error("Birth event not found")
	} else {
		if birthEvent.Date != "15 JAN 1850" {
			t.Errorf("birthEvent.Date = %s, want 15 JAN 1850", birthEvent.Date)
		}
		if birthEvent.Place != "Springfield, IL" {
			t.Errorf("birthEvent.Place = %s, want Springfield, IL", birthEvent.Place)
		}
	}
	if deathEvent == nil {
		t.Error("Death event not found")
	}

	// Check family references
	if len(john.ChildInFamilies) != 1 || john.ChildInFamilies[0].FamilyXRef != "@F1@" {
		t.Errorf("john.ChildInFamilies[0].FamilyXRef = %v, want @F1@", john.ChildInFamilies)
	}
	if john.ChildInFamilies[0].Pedigree != "" {
		t.Errorf("john.ChildInFamilies[0].Pedigree = %s, want empty", john.ChildInFamilies[0].Pedigree)
	}

	jane := doc.GetIndividual("@I2@")
	if jane == nil {
		t.Fatal("GetIndividual(@I2@) returned nil")
	}
	if len(jane.SpouseInFamilies) != 1 || jane.SpouseInFamilies[0].FamilyXRef != "@F1@" {
		t.Errorf("jane.SpouseInFamilies = %v, want [@F1@]", jane.SpouseInFamilies)
	}

	// Test families
	families := doc.Families()
	if len(families) != 1 {
		t.Errorf("Families() = %d, want 1", len(families))
	}

	fam := doc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("GetFamily(@F1@) returned nil")
	}
	if fam.Husband != "@I1@" {
		t.Errorf("fam.Husband = %s, want @I1@", fam.Husband)
	}
	if fam.Wife != "@I2@" {
		t.Errorf("fam.Wife = %s, want @I2@", fam.Wife)
	}
	if len(fam.Children) != 1 || fam.Children[0] != "@I3@" {
		t.Errorf("fam.Children = %v, want [@I3@]", fam.Children)
	}

	// Check marriage event
	if len(fam.Events) != 1 {
		t.Errorf("len(fam.Events) = %d, want 1", len(fam.Events))
	} else {
		if fam.Events[0].Type != "MARR" {
			t.Errorf("fam.Events[0].Type = %s, want MARR", fam.Events[0].Type)
		}
		if fam.Events[0].Date != "10 JUN 1875" {
			t.Errorf("fam.Events[0].Date = %s, want 10 JUN 1875", fam.Events[0].Date)
		}
		if fam.Events[0].PlaceName() != "Chicago, IL" {
			t.Errorf("fam.Events[0].PlaceName() = %s, want Chicago, IL", fam.Events[0].PlaceName())
		}
	}

	// Test sources
	sources := doc.Sources()
	if len(sources) != 1 {
		t.Errorf("Sources() = %d, want 1", len(sources))
	}

	src := doc.GetSource("@S1@")
	if src == nil {
		t.Fatal("GetSource(@S1@) returned nil")
	}
	if src.Title != "Test Source" {
		t.Errorf("src.Title = %s, want Test Source", src.Title)
	}
	if src.Author != "John Author" {
		t.Errorf("src.Author = %s, want John Author", src.Author)
	}
	if src.Publication != "Test Publisher" {
		t.Errorf("src.Publication = %s, want Test Publisher", src.Publication)
	}
}

func TestParsePersonalNameFromFull(t *testing.T) {
	// Test name parsing from full name only (no subordinate tags)
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME First Middle /Surname/
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}
	if indi.Names[0].Given != "First Middle" {
		t.Errorf("Given = %s, want First Middle", indi.Names[0].Given)
	}
	if indi.Names[0].Surname != "Surname" {
		t.Errorf("Surname = %s, want Surname", indi.Names[0].Surname)
	}
}

// TestParsePersonalNameSuffixAndSlashes covers the NAME_PERSONAL shapes of
// issue #756: text after the surname slashes is the suffix unless NSFX says
// otherwise, and with more than two slashes the last pair delimits the
// surname. Full always keeps the value as written.
func TestParsePersonalNameSuffixAndSlashes(t *testing.T) {
	tests := []struct {
		name                   string
		lines                  string
		given, surname, suffix string
	}{
		{"suffix after surname", "1 NAME John /Smith/ Jr.", "John", "Smith", "Jr."},
		{"multi-word suffix", "1 NAME Robert /CAPET/ de CLERMONT", "Robert", "CAPET", "de CLERMONT"},
		{"no given name", "1 NAME /Kamanawa/ I", "", "Kamanawa", "I"},
		{"NSFX wins over trailing text", "1 NAME John /Smith/ Jr.\n2 NSFX Sr.", "John", "Smith", "Sr."},
		{"more than two slashes", "1 NAME John /de la /Smith/", "John", "Smith", ""},
		{"more than two slashes with suffix", "1 NAME John /de la /Smith/ III", "John", "Smith", "III"},
		// A slash in the suffix cannot be told from a closing one, so the
		// last pair still delimits the surname.
		{"slash in suffix", "1 NAME John /Smith/ Jr./Sr", "John", " Jr.", "Sr"},
		{"padded surname kept as written", "1 NAME John / Smith /", "John", " Smith ", ""},
		{"no suffix", "1 NAME John /Smith/", "John", "Smith", ""},
		{"unclosed surname", "1 NAME John /Smith", "John", "Smith", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n" + tt.lines + "\n0 TRLR\n"
			doc, err := Decode(strings.NewReader(input))
			if err != nil {
				t.Fatal(err)
			}
			indi := doc.GetIndividual("@I1@")
			if indi == nil || len(indi.Names) != 1 {
				t.Fatalf("want one name, got %+v", indi)
			}
			n := indi.Names[0]
			if n.Given != tt.given || n.Surname != tt.surname || n.Suffix != tt.suffix {
				t.Errorf("Given/Surname/Suffix = %q/%q/%q, want %q/%q/%q",
					n.Given, n.Surname, n.Suffix, tt.given, tt.surname, tt.suffix)
			}
			full := strings.TrimPrefix(strings.SplitN(tt.lines, "\n", 2)[0], "1 NAME ")
			if n.Full != full {
				t.Errorf("Full = %q, want %q", n.Full, full)
			}
		})
	}
}

func TestParseNoSurname(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME Unknown
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}
	if indi.Names[0].Given != "Unknown" {
		t.Errorf("Given = %s, want Unknown", indi.Names[0].Given)
	}
	if indi.Names[0].Surname != "" {
		t.Errorf("Surname = %s, want empty", indi.Names[0].Surname)
	}
}

func TestParsePedigreeLinks(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME Child /One/
1 FAMC @F1@
2 PEDI birth
1 FAMC @F2@
2 PEDI adopted
1 FAMC @F3@
2 PEDI foster
1 FAMC @F4@
2 PEDI sealing
1 FAMC @F5@
0 @I2@ INDI
1 NAME Child /Two/
1 FAMC @F6@
2 PEDI BIRTH
1 FAMC @F7@
2 PEDI ADOPTED
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Test GEDCOM 5.5.1 lowercase values
	child1 := doc.GetIndividual("@I1@")
	if child1 == nil {
		t.Fatal("Individual @I1@ not found")
	}

	if len(child1.ChildInFamilies) != 5 {
		t.Fatalf("len(child1.ChildInFamilies) = %d, want 5", len(child1.ChildInFamilies))
	}

	tests := []struct {
		idx      int
		familyXR string
		pedigree string
	}{
		{0, "@F1@", "birth"},
		{1, "@F2@", "adopted"},
		{2, "@F3@", "foster"},
		{3, "@F4@", "sealing"},
		{4, "@F5@", ""}, // No PEDI tag
	}

	for _, tt := range tests {
		link := child1.ChildInFamilies[tt.idx]
		if link.FamilyXRef != tt.familyXR {
			t.Errorf("ChildInFamilies[%d].FamilyXRef = %s, want %s", tt.idx, link.FamilyXRef, tt.familyXR)
		}
		if link.Pedigree != tt.pedigree {
			t.Errorf("ChildInFamilies[%d].Pedigree = %s, want %s", tt.idx, link.Pedigree, tt.pedigree)
		}
	}

	// Test GEDCOM 7.0 uppercase values (preserving original casing)
	child2 := doc.GetIndividual("@I2@")
	if child2 == nil {
		t.Fatal("Individual @I2@ not found")
	}

	if len(child2.ChildInFamilies) != 2 {
		t.Fatalf("len(child2.ChildInFamilies) = %d, want 2", len(child2.ChildInFamilies))
	}

	if child2.ChildInFamilies[0].FamilyXRef != "@F6@" {
		t.Errorf("ChildInFamilies[0].FamilyXRef = %s, want @F6@", child2.ChildInFamilies[0].FamilyXRef)
	}
	if child2.ChildInFamilies[0].Pedigree != "BIRTH" {
		t.Errorf("ChildInFamilies[0].Pedigree = %s, want BIRTH (uppercase preserved)", child2.ChildInFamilies[0].Pedigree)
	}

	if child2.ChildInFamilies[1].FamilyXRef != "@F7@" {
		t.Errorf("ChildInFamilies[1].FamilyXRef = %s, want @F7@", child2.ChildInFamilies[1].FamilyXRef)
	}
	if child2.ChildInFamilies[1].Pedigree != "ADOPTED" {
		t.Errorf("ChildInFamilies[1].Pedigree = %s, want ADOPTED (uppercase preserved)", child2.ChildInFamilies[1].Pedigree)
	}
}

// === Feature Gap Tests ===
// These tests demonstrate missing GEDCOM features identified in docs/FEATURE-GAPS.md
// They are skipped until implementation is complete.

// TestEventSubordinateTags tests parsing of event subordinate tags.
// Tests Event struct support for TYPE, CAUS, AGE, AGNC subordinates.
// Priority: P1 (Critical)
// Ref: FEATURE-GAPS.md Section 3.1
func TestEventSubordinateTags(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 DEAT Y
2 DATE 20 MAR 1920
2 PLAC Springfield, IL
2 TYPE Natural death
2 CAUS Heart failure
2 AGE 70y
2 AGNC County Coroner
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(indi.Events))
	}

	death := indi.Events[0]
	if death.EventTypeDetail != "Natural death" {
		t.Errorf("Event.EventTypeDetail = %s, want 'Natural death'", death.EventTypeDetail)
	}
	if death.Cause != "Heart failure" {
		t.Errorf("Event.Cause = %s, want 'Heart failure'", death.Cause)
	}
	if death.Age != "70y" {
		t.Errorf("Event.Age = %s, want '70y'", death.Age)
	}
	if death.Agency != "County Coroner" {
		t.Errorf("Event.Agency = %s, want 'County Coroner'", death.Agency)
	}
}

// TestSourceCitationStructure tests parsing of source citation details.
// Validates support for PAGE, QUAY, and DATA subordinates in source citations.
func TestSourceCitationStructure(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 BIRT
2 DATE 15 JAN 1850
2 SOUR @S1@
3 PAGE Page 42, Entry 103
3 QUAY 2
3 DATA
4 DATE 15 JAN 1850
4 TEXT Birth record shows...
0 @S1@ SOUR
1 TITL County Birth Records
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(indi.Events))
	}

	birth := indi.Events[0]
	if len(birth.SourceCitations) != 1 {
		t.Fatalf("len(SourceCitations) = %d, want 1", len(birth.SourceCitations))
	}
	cite := birth.SourceCitations[0]
	if cite.SourceXRef != "@S1@" {
		t.Errorf("SourceXRef = %s, want @S1@", cite.SourceXRef)
	}
	if cite.Page != "Page 42, Entry 103" {
		t.Errorf("Page = %s, want 'Page 42, Entry 103'", cite.Page)
	}
	if cite.Quality == nil || *cite.Quality != 2 {
		t.Errorf("Quality = %v, want 2", cite.Quality)
	}
	if cite.Data == nil {
		t.Fatal("Data is nil, want non-nil")
	}
	if cite.Data.Date != "15 JAN 1850" {
		t.Errorf("Data.Date = %s, want '15 JAN 1850'", cite.Data.Date)
	}
	if len(cite.Data.Text) != 1 || cite.Data.Text[0].Value != "Birth record shows..." {
		t.Errorf("Data.Text = %+v, want one entry 'Birth record shows...'", cite.Data.Text)
	}
}

// TestIndividualAttributes tests parsing of individual attributes.
// Tests parsing of CAST, DSCR, EDUC, IDNO, NATI, SSN, TITL, RELI attributes.
// Priority: P2 (Important)
// Ref: FEATURE-GAPS.md Section 2
func TestIndividualAttributes(t *testing.T) {

	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Smith/
1 CAST Brahmin
1 DSCR Tall, brown hair
1 EDUC PhD Computer Science
2 DATE 1972
2 PLAC MIT, Cambridge, MA
1 IDNO 12345678
1 NATI American
1 SSN 123-45-6789
1 TITL Dr.
1 RELI Methodist
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	// Attributes should be parsed, but currently only OCCU is handled
	// Expected: len(Attributes) = 8
	// Actual: len(Attributes) = 0 (none of these are parsed)
	expectedAttrs := map[string]string{
		"CAST": "Brahmin",
		"DSCR": "Tall, brown hair",
		"EDUC": "PhD Computer Science",
		"IDNO": "12345678",
		"NATI": "American",
		"SSN":  "123-45-6789",
		"TITL": "Dr.",
		"RELI": "Methodist",
	}

	if len(indi.Attributes) != len(expectedAttrs) {
		t.Errorf("len(Attributes) = %d, want %d", len(indi.Attributes), len(expectedAttrs))
	}

	// Check each attribute type and value
	attrMap := make(map[string]string)
	for _, attr := range indi.Attributes {
		attrMap[string(attr.Type)] = attr.Value
	}

	for attrType, expectedValue := range expectedAttrs {
		if value, found := attrMap[attrType]; !found {
			t.Errorf("Attribute %s not found", attrType)
		} else if value != expectedValue {
			t.Errorf("Attribute %s = %s, want %s", attrType, value, expectedValue)
		}
	}

	// Test EDUC with DATE, PLAC subordinates
	for _, attr := range indi.Attributes {
		if attr.Type == "EDUC" {
			if attr.Date != "1972" {
				t.Errorf("EDUC Date = %s, want 1972", attr.Date)
			}
			if attr.PlaceName() != "MIT, Cambridge, MA" {
				t.Errorf("EDUC Place = %s, want 'MIT, Cambridge, MA'", attr.PlaceName())
			}
		}
	}
}

// TestAttributeSubordinates tests parsing of attribute subordinate tags.
// Validates that attributes can have DATE, PLAC, SOUR, NOTE subordinates.
func TestAttributeSubordinates(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 OCCU Software Engineer
2 DATE 2000
2 PLAC Silicon Valley, CA
2 SOUR @S1@
3 PAGE Employment Records
0 @S1@ SOUR
1 TITL Company HR Records
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Attributes) != 1 {
		t.Fatalf("len(Attributes) = %d, want 1", len(indi.Attributes))
	}

	occu := indi.Attributes[0]
	if occu.Type != "OCCU" {
		t.Errorf("Attribute.Type = %s, want OCCU", occu.Type)
	}
	if occu.Value != "Software Engineer" {
		t.Errorf("Attribute.Value = %s, want 'Software Engineer'", occu.Value)
	}
	if occu.Date != "2000" {
		t.Errorf("Attribute.Date = %s, want 2000", occu.Date)
	}
	if occu.PlaceName() != "Silicon Valley, CA" {
		t.Errorf("Attribute.PlaceName() = %s, want 'Silicon Valley, CA'", occu.PlaceName())
	}
	if len(occu.SourceCitations) != 1 {
		t.Fatalf("len(SourceCitations) = %d, want 1", len(occu.SourceCitations))
	}
	if occu.SourceCitations[0].Page != "Employment Records" {
		t.Errorf("SourceCitation.Page = %s, want 'Employment Records'", occu.SourceCitations[0].Page)
	}
}

// TestAttributeTypeDetail pins the subordinate TYPE of an attribute onto
// Attribute.TypeDetail (issue #386). parseAttribute used to discard TYPE for
// every attribute tag, so IDNO — whose TYPE is mandatory in 5.5.1 — decoded
// into a typed value that could not say what kind of identifier it was. The
// two FACT cases are ordered and include an empty payload, whose entire
// meaning is the TYPE line.
func TestAttributeTypeDetail(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Smith/
1 OCCU Bricklayer
2 TYPE Trade
1 IDNO 12345
2 TYPE National ID
1 TITL Dr.
2 TYPE Academic
2 DATE 1980
2 PLAC Oxford, England
1 FACT Distinguished Service Cross
2 TYPE Award
1 FACT
2 TYPE Tomato
1 RELI Methodist
0 TRLR
`
	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	want := []struct {
		attrType   string
		value      string
		typeDetail string
		date       string
		place      string
	}{
		{attrType: "OCCU", value: "Bricklayer", typeDetail: "Trade"},
		{attrType: "IDNO", value: "12345", typeDetail: "National ID"},
		{attrType: "TITL", value: "Dr.", typeDetail: "Academic", date: "1980", place: "Oxford, England"},
		{attrType: "FACT", value: "Distinguished Service Cross", typeDetail: "Award"},
		{attrType: "FACT", value: "", typeDetail: "Tomato"},
		{attrType: "RELI", value: "Methodist", typeDetail: ""},
	}

	if len(indi.Attributes) != len(want) {
		t.Fatalf("len(Attributes) = %d, want %d", len(indi.Attributes), len(want))
	}

	for i, exp := range want {
		attr := indi.Attributes[i]
		if string(attr.Type) != exp.attrType {
			t.Errorf("Attributes[%d].Type = %q, want %q", i, attr.Type, exp.attrType)
		}
		if attr.Value != exp.value {
			t.Errorf("Attributes[%d].Value = %q, want %q", i, attr.Value, exp.value)
		}
		if attr.TypeDetail != exp.typeDetail {
			t.Errorf("Attributes[%d].TypeDetail = %q, want %q", i, attr.TypeDetail, exp.typeDetail)
		}
		if attr.Date != exp.date {
			t.Errorf("Attributes[%d].Date = %q, want %q", i, attr.Date, exp.date)
		}
		if attr.PlaceName() != exp.place {
			t.Errorf("Attributes[%d].PlaceName() = %q, want %q", i, attr.PlaceName(), exp.place)
		}
	}
}

// TestFamilyFactRecognized pins FAM-level FACT as a recognized tag (issue
// #386) that now decodes into Family.Attributes (issue #448). It must not be
// reported as UNKNOWN_TAG, and its subtree — which is now walked — must not
// add diagnostics of its own.
func TestFamilyFactRecognized(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @F1@ FAM
1 FACT Fact
2 TYPE Type of fact
2 HUSB
3 AGE 25y
4 PHRASE Adult
0 TRLR
`
	result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}

	for _, diag := range result.Diagnostics {
		if diag.Code == CodeUnknownTag {
			t.Errorf("unexpected UNKNOWN_TAG: %s", diag.Message)
		}
	}

	fam := result.Document.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("GetFamily(@F1@) returned nil")
	}
	found := false
	for _, tg := range fam.Tags {
		if tg.Level == 1 && tg.Tag == "FACT" {
			found = true
			break
		}
	}
	if !found {
		t.Error("family @F1@ missing raw FACT tag")
	}

	if len(fam.Attributes) != 1 {
		t.Fatalf("len(Attributes) = %d, want 1", len(fam.Attributes))
	}
	if got := fam.Attributes[0].Type; got != "FACT" {
		t.Errorf("Attributes[0].Type = %q, want \"FACT\"", got)
	}
	if got := fam.Attributes[0].Value; got != "Fact" {
		t.Errorf("Attributes[0].Value = %q, want \"Fact\"", got)
	}
	if got := fam.Attributes[0].TypeDetail; got != "Type of fact" {
		t.Errorf("Attributes[0].TypeDetail = %q, want \"Type of fact\"", got)
	}
}

// TestMaximal70FactNotUnknown is the file-backed half of TestFamilyFactRecognized:
// maximal70.ged carries a FACT under both INDI (line 296) and FAM (line 68).
// Scoped to the FACT message so an unrelated regression cannot blame it.
func TestMaximal70FactNotUnknown(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer f.Close()

	result, err := DecodeWithDiagnostics(f, nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}

	for _, diag := range result.Diagnostics {
		if diag.Code == CodeUnknownTag && diag.Message == "unknown tag: FACT" {
			t.Errorf("FACT reported as UNKNOWN_TAG at line %d", diag.Line)
		}
	}
}

// TestReligiousEvents tests parsing of religious event types.
// Validates support for BARM, BASM, BLES, CONF, FCOM, CHRA event types.
// Priority: P2 (Important)
// Ref: FEATURE-GAPS.md Section 1.1
func TestReligiousEvents(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME Jacob /Cohen/
1 BARM
2 DATE 15 MAR 1963
2 PLAC Temple Beth Israel
0 @I2@ INDI
1 NAME Sarah /Cohen/
1 BASM
2 DATE 20 APR 1964
2 PLAC Temple Beth Israel
0 @I3@ INDI
1 NAME John /Smith/
1 BLES
2 DATE 1 JAN 1950
1 CONF
2 DATE 1 JUN 1962
1 FCOM
2 DATE 1 MAY 1961
1 CHRA
2 DATE 15 AUG 1975
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Test BARM (Bar Mitzvah)
	jacob := doc.GetIndividual("@I1@")
	if jacob == nil {
		t.Fatal("Individual @I1@ not found")
	}
	if len(jacob.Events) != 1 {
		t.Errorf("@I1@ len(Events) = %d, want 1", len(jacob.Events))
	} else if string(jacob.Events[0].Type) != "BARM" {
		t.Errorf("@I1@ Event.Type = %s, want BARM", jacob.Events[0].Type)
	}

	// Test BASM (Bas Mitzvah)
	sarah := doc.GetIndividual("@I2@")
	if sarah == nil {
		t.Fatal("Individual @I2@ not found")
	}
	if len(sarah.Events) != 1 {
		t.Errorf("@I2@ len(Events) = %d, want 1", len(sarah.Events))
	} else if string(sarah.Events[0].Type) != "BASM" {
		t.Errorf("@I2@ Event.Type = %s, want BASM", sarah.Events[0].Type)
	}

	// Test BLES, CONF, FCOM, CHRA
	john := doc.GetIndividual("@I3@")
	if john == nil {
		t.Fatal("Individual @I3@ not found")
	}
	if len(john.Events) != 4 {
		t.Errorf("@I3@ len(Events) = %d, want 4", len(john.Events))
	} else {
		expectedTypes := []string{"BLES", "CONF", "FCOM", "CHRA"}
		for i, expected := range expectedTypes {
			if string(john.Events[i].Type) != expected {
				t.Errorf("@I3@ Event[%d].Type = %s, want %s", i, john.Events[i].Type, expected)
			}
		}
	}
}

// TestLifeEvents tests parsing of life status events.
// Validates support for GRAD, RETI, NATU, ORDN, PROB, WILL, CREM event types.
// Priority: P2 (Important)
// Ref: FEATURE-GAPS.md Sections 1.2, 1.3, 1.4, 1.5
func TestLifeEvents(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 GRAD
2 DATE 1972
2 PLAC MIT, Cambridge, MA
1 NATU
2 DATE 4 JUL 1980
2 PLAC Boston, MA
1 ORDN
2 DATE 15 JUN 1985
1 RETI
2 DATE 1 JAN 2015
1 WILL
2 DATE 5 MAR 2018
1 PROB
2 DATE 20 JUN 2020
1 CREM
2 DATE 25 JUN 2020
2 PLAC Forest Lawn Cemetery
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	expectedEvents := []string{"GRAD", "NATU", "ORDN", "RETI", "WILL", "PROB", "CREM"}
	if len(indi.Events) != len(expectedEvents) {
		t.Errorf("len(Events) = %d, want %d", len(indi.Events), len(expectedEvents))
	}

	for i, expected := range expectedEvents {
		if i >= len(indi.Events) {
			t.Errorf("Event[%d] missing, want %s", i, expected)
			continue
		}
		if string(indi.Events[i].Type) != expected {
			t.Errorf("Event[%d].Type = %s, want %s", i, indi.Events[i].Type, expected)
		}
	}
}

// TestLDSOrdinances tests parsing of LDS ordinance structures.
// Priority: P2 (Critical for LDS users)
// Ref: FEATURE-GAPS.md Section 5
func TestLDSOrdinances(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 BAPL
2 DATE 1 JAN 1950
2 TEMP SLAKE
2 STAT COMPLETED
3 DATE 1 JAN 1950
1 CONL
2 DATE 1 FEB 1950
2 TEMP SLAKE
2 STAT COMPLETED
3 DATE 1 FEB 1950
1 ENDL
2 DATE 1 MAR 1970
2 TEMP LOGAN
1 SLGC
2 DATE 15 APR 1951
2 TEMP SLAKE
2 FAMC @F1@
0 @F1@ FAM
1 SLGS
2 DATE 10 JUN 1949
2 TEMP SLAKE
2 STAT COMPLETED
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	// LDS ordinances should be in a separate field, not Events
	if len(indi.LDSOrdinances) != 4 {
		t.Errorf("len(LDSOrdinances) = %d, want 4", len(indi.LDSOrdinances))
	}

	expectedOrds := []struct {
		ordType string
		date    string
		temple  string
		status  string
		famc    string
	}{
		{"BAPL", "1 JAN 1950", "SLAKE", "COMPLETED", ""},
		{"CONL", "1 FEB 1950", "SLAKE", "COMPLETED", ""},
		{"ENDL", "1 MAR 1970", "LOGAN", "", ""},
		{"SLGC", "15 APR 1951", "SLAKE", "", "@F1@"},
	}

	for i, expected := range expectedOrds {
		if i >= len(indi.LDSOrdinances) {
			t.Errorf("LDSOrdinance[%d] missing", i)
			continue
		}
		ord := indi.LDSOrdinances[i]
		if string(ord.Type) != expected.ordType {
			t.Errorf("LDSOrdinance[%d].Type = %s, want %s", i, ord.Type, expected.ordType)
		}
		if ord.Date != expected.date {
			t.Errorf("LDSOrdinance[%d].Date = %s, want %s", i, ord.Date, expected.date)
		}
		if ord.Temple != expected.temple {
			t.Errorf("LDSOrdinance[%d].Temple = %s, want %s", i, ord.Temple, expected.temple)
		}
		if ord.Status != expected.status {
			t.Errorf("LDSOrdinance[%d].Status = %s, want %s", i, ord.Status, expected.status)
		}
		if ord.FamilyXRef != expected.famc {
			t.Errorf("LDSOrdinance[%d].FamilyXRef = %s, want %s", i, ord.FamilyXRef, expected.famc)
		}
	}

	// Family ordinance
	fam := doc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("Family not found")
	}

	if len(fam.LDSOrdinances) != 1 {
		t.Errorf("len(fam.LDSOrdinances) = %d, want 1", len(fam.LDSOrdinances))
	} else {
		slgs := fam.LDSOrdinances[0]
		if slgs.Type != "SLGS" {
			t.Errorf("fam.LDSOrdinances[0].Type = %s, want SLGS", slgs.Type)
		}
		if slgs.Date != "10 JUN 1949" {
			t.Errorf("fam.LDSOrdinances[0].Date = %s, want '10 JUN 1949'", slgs.Date)
		}
		if slgs.Temple != "SLAKE" {
			t.Errorf("fam.LDSOrdinances[0].Temple = %s, want SLAKE", slgs.Temple)
		}
		if slgs.Status != "COMPLETED" {
			t.Errorf("fam.LDSOrdinances[0].Status = %s, want COMPLETED", slgs.Status)
		}
	}
}

// TestNameExtensions tests parsing of extended name components.
// Validates support for NICK (nickname) and SPFX (surname prefix).
// Priority: P2 (Important for international genealogy)
// Ref: FEATURE-GAPS.md Section 7.1
func TestNameExtensions(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME Johannes Ludwig /von Beethoven/
2 GIVN Johannes Ludwig
2 SURN Beethoven
2 SPFX von
2 NICK Ludwig
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Names) != 1 {
		t.Fatalf("len(Names) = %d, want 1", len(indi.Names))
	}

	name := indi.Names[0]
	if name.SurnamePrefix != "von" {
		t.Errorf("name.SurnamePrefix = %s, want von", name.SurnamePrefix)
	}
	if name.Nickname != "Ludwig" {
		t.Errorf("name.Nickname = %s, want Ludwig", name.Nickname)
	}
}

// TestIndividualAssociations tests parsing of ASSO tag.
// Tests ASSO tag with ROLE/RELA subordinate.
// Priority: P2 (Important for relationship context)
// Ref: FEATURE-GAPS.md Section 8.1
func TestIndividualAssociations(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 ASSO @I2@
2 ROLE GODP
1 ASSO @I3@
2 ROLE WITN
0 @I2@ INDI
1 NAME Jane /Smith/
0 @I3@ INDI
1 NAME Bob /Johnson/
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	// Assert: indi.Associations has 2 entries
	if len(indi.Associations) != 2 {
		t.Fatalf("len(Associations) = %d, want 2", len(indi.Associations))
	}

	// Associations[0]: IndividualXRef=@I2@, Role=GODP (Godparent)
	if indi.Associations[0].IndividualXRef != "@I2@" {
		t.Errorf("Associations[0].IndividualXRef = %s, want @I2@", indi.Associations[0].IndividualXRef)
	}
	if indi.Associations[0].Role != "GODP" {
		t.Errorf("Associations[0].Role = %s, want GODP", indi.Associations[0].Role)
	}

	// Associations[1]: IndividualXRef=@I3@, Role=WITN (Witness)
	if indi.Associations[1].IndividualXRef != "@I3@" {
		t.Errorf("Associations[1].IndividualXRef = %s, want @I3@", indi.Associations[1].IndividualXRef)
	}
	if indi.Associations[1].Role != "WITN" {
		t.Errorf("Associations[1].Role = %s, want WITN", indi.Associations[1].Role)
	}
}

// TestPlaceStructure tests parsing of place structure with coordinates.
// Tests PLAC with FORM and MAP/LATI/LONG subordinates.
// Priority: P2 (Medium - Geographic coordinates enable mapping)
// Ref: Issue #11
func TestPlaceStructure(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 BIRT
2 DATE 15 JAN 1850
2 PLAC Boston, Suffolk, Massachusetts, USA
3 FORM City, County, State, Country
3 MAP
4 LATI N42.3601
4 LONG W71.0589
1 DEAT
2 DATE 20 MAR 1920
2 PLAC Springfield, IL
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(indi.Events))
	}

	// Test birth event with full place structure
	birth := indi.Events[0]
	if birth.Type != "BIRT" {
		t.Errorf("birth.Type = %s, want BIRT", birth.Type)
	}

	// The place name reads through the sole carrier, PlaceDetail
	if birth.PlaceName() != "Boston, Suffolk, Massachusetts, USA" {
		t.Errorf("birth.PlaceName() = %s, want 'Boston, Suffolk, Massachusetts, USA'", birth.PlaceName())
	}

	// Test PlaceDetail structure
	if birth.PlaceDetail == nil {
		t.Fatal("birth.PlaceDetail is nil, want non-nil")
	}
	if birth.PlaceDetail.Name != "Boston, Suffolk, Massachusetts, USA" {
		t.Errorf("birth.PlaceDetail.Name = %s, want 'Boston, Suffolk, Massachusetts, USA'", birth.PlaceDetail.Name)
	}
	if birth.PlaceDetail.Form != "City, County, State, Country" {
		t.Errorf("birth.PlaceDetail.Form = %s, want 'City, County, State, Country'", birth.PlaceDetail.Form)
	}

	// Test coordinates
	if birth.PlaceDetail.Coordinates == nil {
		t.Fatal("birth.PlaceDetail.Coordinates is nil, want non-nil")
	}
	if birth.PlaceDetail.Coordinates.Latitude != "N42.3601" {
		t.Errorf("Coordinates.Latitude = %s, want 'N42.3601'", birth.PlaceDetail.Coordinates.Latitude)
	}
	if birth.PlaceDetail.Coordinates.Longitude != "W71.0589" {
		t.Errorf("Coordinates.Longitude = %s, want 'W71.0589'", birth.PlaceDetail.Coordinates.Longitude)
	}

	// Test death event without coordinates (backward compatibility)
	death := indi.Events[1]
	if death.Type != "DEAT" {
		t.Errorf("death.Type = %s, want DEAT", death.Type)
	}
	if death.PlaceName() != "Springfield, IL" {
		t.Errorf("death.PlaceName() = %s, want 'Springfield, IL'", death.PlaceName())
	}
	if death.PlaceDetail == nil {
		t.Fatal("death.PlaceDetail is nil, want non-nil")
	}
	if death.PlaceDetail.Name != "Springfield, IL" {
		t.Errorf("death.PlaceDetail.Name = %s, want 'Springfield, IL'", death.PlaceDetail.Name)
	}
	// Death place has no coordinates
	if death.PlaceDetail.Coordinates != nil {
		t.Errorf("death.PlaceDetail.Coordinates = %v, want nil (no coordinates)", death.PlaceDetail.Coordinates)
	}
}

// TestFamilyEvents tests parsing of family event types.
// Validates support for extended marriage-related legal events.
func TestFamilyEvents(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 MARB
2 DATE 1 JAN 1875
2 PLAC Boston, MA
1 MARC
2 DATE 5 JAN 1875
1 MARL
2 DATE 8 JAN 1875
1 MARS
2 DATE 10 JAN 1875
1 MARR
2 DATE 15 JAN 1875
2 PLAC Boston, MA
1 DIVF
2 DATE 1 JUN 1900
1 DIV
2 DATE 1 JUL 1900
0 @I1@ INDI
1 NAME John /Doe/
0 @I2@ INDI
1 NAME Jane /Smith/
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	fam := doc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("Family not found")
	}

	// Should have 7 events: MARB, MARC, MARL, MARS, MARR, DIVF, DIV
	if len(fam.Events) != 7 {
		t.Errorf("len(fam.Events) = %d, want 7", len(fam.Events))
	}

	expectedEvents := []struct {
		eventType string
		date      string
		place     string
	}{
		{"MARB", "1 JAN 1875", "Boston, MA"},
		{"MARC", "5 JAN 1875", ""},
		{"MARL", "8 JAN 1875", ""},
		{"MARS", "10 JAN 1875", ""},
		{"MARR", "15 JAN 1875", "Boston, MA"},
		{"DIVF", "1 JUN 1900", ""},
		{"DIV", "1 JUL 1900", ""},
	}

	for i, expected := range expectedEvents {
		if i >= len(fam.Events) {
			t.Errorf("Event[%d] missing, want %s", i, expected.eventType)
			continue
		}
		if string(fam.Events[i].Type) != expected.eventType {
			t.Errorf("Event[%d].Type = %s, want %s", i, fam.Events[i].Type, expected.eventType)
		}
		if fam.Events[i].Date != expected.date {
			t.Errorf("Event[%d].Date = %s, want %s", i, fam.Events[i].Date, expected.date)
		}
		if fam.Events[i].PlaceName() != expected.place {
			t.Errorf("Event[%d].PlaceName() = %s, want %s", i, fam.Events[i].PlaceName(), expected.place)
		}
	}
}

// === Integration Tests ===
// These tests validate parsing against real-world GEDCOM 7.0 test data.

// TestMaximal70Individual tests parsing of maximal70.ged individual @I1@.
// Validates comprehensive GEDCOM 7.0 features from the official test file.
func TestMaximal70Individual(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	// Test name with extensions (NICK, SPFX)
	if len(indi.Names) < 1 {
		t.Fatal("No names found")
	}
	name := indi.Names[0]
	if name.Nickname != "John" {
		t.Errorf("Name.Nickname = %s, want John", name.Nickname)
	}
	if name.SurnamePrefix != "de" {
		t.Errorf("Name.SurnamePrefix = %s, want de", name.SurnamePrefix)
	}
	if name.Given != "Joseph" {
		t.Errorf("Name.Given = %s, want Joseph", name.Given)
	}
	if name.Surname != "Allen" {
		t.Errorf("Name.Surname = %s, want Allen", name.Surname)
	}
	if name.Prefix != "Lt. Cmndr." {
		t.Errorf("Name.Prefix = %s, want 'Lt. Cmndr.'", name.Prefix)
	}
	if name.Suffix != "jr." {
		t.Errorf("Name.Suffix = %s, want jr.", name.Suffix)
	}

	// Test attributes (RESI is parsed as an event, not attribute)
	attrTypes := make(map[string]bool)
	attrTypeDetails := make(map[string]string)
	for _, attr := range indi.Attributes {
		attrTypes[string(attr.Type)] = true
		attrTypeDetails[string(attr.Type)] = attr.TypeDetail
	}
	expectedAttrs := []string{"CAST", "DSCR", "EDUC", "IDNO", "NATI", "OCCU", "RELI", "SSN", "TITL", "FACT"}
	for _, exp := range expectedAttrs {
		if !attrTypes[exp] {
			t.Errorf("Attribute %s not found", exp)
		}
	}

	// Every attribute in maximal70.ged carries a subordinate TYPE (issue #386)
	expectedTypeDetails := map[string]string{
		"CAST": "Caste type",
		"IDNO": "ID number type",
		"FACT": "fact type",
	}
	for attrType, want := range expectedTypeDetails {
		if got := attrTypeDetails[attrType]; got != want {
			t.Errorf("Attribute %s TypeDetail = %q, want %q", attrType, got, want)
		}
	}

	// Test associations
	if len(indi.Associations) < 1 {
		t.Error("No associations found")
	} else {
		// Check that various roles are parsed
		roleFound := make(map[string]bool)
		for _, assoc := range indi.Associations {
			roleFound[assoc.Role] = true
		}
		expectedRoles := []string{"FRIEND", "NGHBR", "GODP"}
		for _, role := range expectedRoles {
			if !roleFound[role] {
				t.Errorf("Association role %s not found", role)
			}
		}
	}

	// Test LDS ordinances
	if len(indi.LDSOrdinances) < 4 {
		t.Errorf("len(LDSOrdinances) = %d, want at least 4", len(indi.LDSOrdinances))
	} else {
		ordTypes := make(map[string]bool)
		for _, ord := range indi.LDSOrdinances {
			ordTypes[string(ord.Type)] = true
		}
		expectedOrds := []string{"BAPL", "CONL", "ENDL", "SLGC"}
		for _, exp := range expectedOrds {
			if !ordTypes[exp] {
				t.Errorf("LDS ordinance %s not found", exp)
			}
		}
	}

	// Test pedigree links
	if len(indi.ChildInFamilies) < 1 {
		t.Error("No FAMC links found")
	} else {
		pediFound := make(map[string]bool)
		for _, link := range indi.ChildInFamilies {
			if link.Pedigree != "" {
				pediFound[link.Pedigree] = true
			}
		}
		expectedPedi := []string{"FOSTER", "ADOPTED", "BIRTH"}
		for _, exp := range expectedPedi {
			if !pediFound[exp] {
				t.Errorf("Pedigree %s not found", exp)
			}
		}
	}
}

// TestMaximal70Family tests parsing of maximal70.ged family @F1@.
func TestMaximal70Family(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	fam := doc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("Family @F1@ not found")
	}

	// Test family events (CENS is not currently parsed as a family event)
	eventTypes := make(map[string]bool)
	for _, event := range fam.Events {
		eventTypes[string(event.Type)] = true
	}
	expectedEvents := []string{"ANUL", "DIV", "DIVF", "ENGA", "MARB", "MARC", "MARL", "MARS", "MARR"}
	for _, exp := range expectedEvents {
		if !eventTypes[exp] {
			t.Errorf("Family event %s not found", exp)
		}
	}

	// Test marriage event details
	for _, event := range fam.Events {
		if event.Type == "MARR" {
			if event.Agency != "Agency" {
				t.Errorf("MARR.Agency = %s, want Agency", event.Agency)
			}
			if event.Cause != "Cause" {
				t.Errorf("MARR.Cause = %s, want Cause", event.Cause)
			}
			if event.Date != "27 MAR 2022" {
				t.Errorf("MARR.Date = %s, want '27 MAR 2022'", event.Date)
			}
			break
		}
	}

	// Test family LDS ordinances
	if len(fam.LDSOrdinances) < 1 {
		t.Error("No family LDS ordinances found")
	} else {
		hasSlgs := false
		for _, ord := range fam.LDSOrdinances {
			if ord.Type == "SLGS" {
				hasSlgs = true
				if ord.Temple != "LOGAN" {
					t.Errorf("SLGS.Temple = %s, want LOGAN", ord.Temple)
				}
				break
			}
		}
		if !hasSlgs {
			t.Error("SLGS ordinance not found")
		}
	}

	// Test source citations with PAGE and QUAY
	if len(fam.SourceCitations) < 1 {
		t.Error("No source citations found")
	} else {
		for _, cite := range fam.SourceCitations {
			if cite.SourceXRef == "@S1@" && cite.Page == "1" {
				if cite.Quality == nil || *cite.Quality != 1 {
					t.Errorf("Citation QUAY = %v, want 1", cite.Quality)
				}
				break
			}
		}
	}
}

// TestMaximal70Source tests parsing of source with coordinates in DATA.
func TestMaximal70Source(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	src := doc.GetSource("@S1@")
	if src == nil {
		t.Fatal("Source @S1@ not found")
	}

	if src.Title != "Title" {
		t.Errorf("Source.Title = %s, want Title", src.Title)
	}
	if src.Author != "Author" {
		t.Errorf("Source.Author = %s, want Author", src.Author)
	}
	if src.Publication != "Publication info" {
		t.Errorf("Source.Publication = %s, want 'Publication info'", src.Publication)
	}
}

// === Edge Case Tests ===
// These tests validate handling of empty, nil, and missing values.

// TestEmptyEventSubordinates tests events without subordinate tags.
func TestEmptyEventSubordinates(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 BIRT
1 DEAT Y
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(indi.Events))
	}

	// Birth with no subordinates
	birth := indi.Events[0]
	if birth.Date != "" {
		t.Errorf("BIRT.Date = %s, want empty", birth.Date)
	}
	if birth.PlaceName() != "" {
		t.Errorf("BIRT.PlaceName() = %s, want empty", birth.PlaceName())
	}
	if birth.PlaceDetail != nil {
		t.Errorf("BIRT.PlaceDetail = %v, want nil", birth.PlaceDetail)
	}

	// Death with just Y value
	death := indi.Events[1]
	if death.Date != "" {
		t.Errorf("DEAT.Date = %s, want empty", death.Date)
	}
}

// TestEmptyAttributeSubordinates tests attributes without subordinate tags.
func TestEmptyAttributeSubordinates(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 OCCU Farmer
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Attributes) != 1 {
		t.Fatalf("len(Attributes) = %d, want 1", len(indi.Attributes))
	}

	attr := indi.Attributes[0]
	if attr.Value != "Farmer" {
		t.Errorf("Attribute.Value = %s, want Farmer", attr.Value)
	}
	if attr.Date != "" {
		t.Errorf("Attribute.Date = %s, want empty", attr.Date)
	}
	if attr.PlaceName() != "" {
		t.Errorf("Attribute.PlaceName() = %s, want empty", attr.PlaceName())
	}
	if len(attr.SourceCitations) != 0 {
		t.Errorf("len(SourceCitations) = %d, want 0", len(attr.SourceCitations))
	}
}

// TestEmptyLDSOrdinance tests LDS ordinances with minimal data.
func TestEmptyLDSOrdinance(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 BAPL
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.LDSOrdinances) != 1 {
		t.Fatalf("len(LDSOrdinances) = %d, want 1", len(indi.LDSOrdinances))
	}

	ord := indi.LDSOrdinances[0]
	if ord.Type != "BAPL" {
		t.Errorf("Type = %s, want BAPL", ord.Type)
	}
	if ord.Date != "" {
		t.Errorf("Date = %s, want empty", ord.Date)
	}
	if ord.Temple != "" {
		t.Errorf("Temple = %s, want empty", ord.Temple)
	}
	if ord.Status != "" {
		t.Errorf("Status = %s, want empty", ord.Status)
	}
}

// TestEmptyAssociation tests associations with minimal data.
func TestEmptyAssociation(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 ASSO @I2@
0 @I2@ INDI
1 NAME Jane /Smith/
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Associations) != 1 {
		t.Fatalf("len(Associations) = %d, want 1", len(indi.Associations))
	}

	assoc := indi.Associations[0]
	if assoc.IndividualXRef != "@I2@" {
		t.Errorf("IndividualXRef = %s, want @I2@", assoc.IndividualXRef)
	}
	if assoc.Role != "" {
		t.Errorf("Role = %s, want empty", assoc.Role)
	}
	if got := len(assoc.NoteXRefs) + len(assoc.InlineNotes); got != 0 {
		t.Errorf("assoc note count = %d, want 0", got)
	}
}

// TestEmptySourceCitation tests source citations with minimal data.
func TestEmptySourceCitation(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 SOUR @S1@
0 @S1@ SOUR
1 TITL Test Source
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.SourceCitations) != 1 {
		t.Fatalf("len(SourceCitations) = %d, want 1", len(indi.SourceCitations))
	}

	cite := indi.SourceCitations[0]
	if cite.SourceXRef != "@S1@" {
		t.Errorf("SourceXRef = %s, want @S1@", cite.SourceXRef)
	}
	if cite.Page != "" {
		t.Errorf("Page = %s, want empty", cite.Page)
	}
	if cite.Quality != nil {
		t.Errorf("Quality = %v, want nil (no QUAY tag)", cite.Quality)
	}
	if cite.Data != nil {
		t.Errorf("Data = %v, want nil", cite.Data)
	}
}

// TestEmptyNameComponents tests name parsing with empty components.
func TestEmptyNameComponents(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME //
0 @I2@ INDI
1 NAME Unknown//
0 @I3@ INDI
1 NAME  /Smith/
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Empty name
	indi1 := doc.GetIndividual("@I1@")
	if indi1 == nil {
		t.Fatal("@I1@ not found")
	}
	if len(indi1.Names) != 1 {
		t.Fatalf("@I1@ len(Names) = %d, want 1", len(indi1.Names))
	}
	if indi1.Names[0].Given != "" {
		t.Errorf("@I1@ Given = %s, want empty", indi1.Names[0].Given)
	}
	if indi1.Names[0].Surname != "" {
		t.Errorf("@I1@ Surname = %s, want empty", indi1.Names[0].Surname)
	}

	// Given only, no surname
	indi2 := doc.GetIndividual("@I2@")
	if indi2 == nil {
		t.Fatal("@I2@ not found")
	}
	if indi2.Names[0].Given != "Unknown" {
		t.Errorf("@I2@ Given = %s, want Unknown", indi2.Names[0].Given)
	}
	if indi2.Names[0].Surname != "" {
		t.Errorf("@I2@ Surname = %s, want empty", indi2.Names[0].Surname)
	}

	// Surname only, no given
	indi3 := doc.GetIndividual("@I3@")
	if indi3 == nil {
		t.Fatal("@I3@ not found")
	}
	if indi3.Names[0].Surname != "Smith" {
		t.Errorf("@I3@ Surname = %s, want Smith", indi3.Names[0].Surname)
	}
}

// TestPlaceWithoutCoordinates tests place parsing without MAP subordinates.
func TestPlaceWithoutCoordinates(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 BIRT
2 PLAC Boston, MA
3 FORM City, State
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(indi.Events))
	}

	birth := indi.Events[0]
	if birth.PlaceDetail == nil {
		t.Fatal("PlaceDetail is nil")
	}
	if birth.PlaceDetail.Name != "Boston, MA" {
		t.Errorf("PlaceDetail.Name = %s, want 'Boston, MA'", birth.PlaceDetail.Name)
	}
	if birth.PlaceDetail.Form != "City, State" {
		t.Errorf("PlaceDetail.Form = %s, want 'City, State'", birth.PlaceDetail.Form)
	}
	if birth.PlaceDetail.Coordinates != nil {
		t.Errorf("PlaceDetail.Coordinates = %v, want nil", birth.PlaceDetail.Coordinates)
	}
}

// TestSourceCitationInvalidQuay tests source citation with non-numeric QUAY.
func TestSourceCitationInvalidQuay(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 SOUR @S1@
2 QUAY invalid
0 @S1@ SOUR
1 TITL Test
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.SourceCitations) != 1 {
		t.Fatalf("len(SourceCitations) = %d, want 1", len(indi.SourceCitations))
	}

	// An invalid QUAY leaves the pointer nil -- distinct from a real QUAY 0.
	if indi.SourceCitations[0].Quality != nil {
		t.Errorf("Quality = %v, want nil (invalid value ignored)", indi.SourceCitations[0].Quality)
	}
}

// TestMultipleSourceCitationsOnEvent tests multiple source citations on same event.
func TestMultipleSourceCitationsOnEvent(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 BIRT
2 DATE 1850
2 SOUR @S1@
3 PAGE p. 10
2 SOUR @S2@
3 PAGE p. 20
3 QUAY 3
0 @S1@ SOUR
1 TITL Source 1
0 @S2@ SOUR
1 TITL Source 2
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(indi.Events))
	}

	birth := indi.Events[0]
	if len(birth.SourceCitations) != 2 {
		t.Fatalf("len(SourceCitations) = %d, want 2", len(birth.SourceCitations))
	}

	// First citation
	if birth.SourceCitations[0].SourceXRef != "@S1@" {
		t.Errorf("Citation[0].SourceXRef = %s, want @S1@", birth.SourceCitations[0].SourceXRef)
	}
	if birth.SourceCitations[0].Page != "p. 10" {
		t.Errorf("Citation[0].Page = %s, want 'p. 10'", birth.SourceCitations[0].Page)
	}

	// Second citation
	if birth.SourceCitations[1].SourceXRef != "@S2@" {
		t.Errorf("Citation[1].SourceXRef = %s, want @S2@", birth.SourceCitations[1].SourceXRef)
	}
	if birth.SourceCitations[1].Page != "p. 20" {
		t.Errorf("Citation[1].Page = %s, want 'p. 20'", birth.SourceCitations[1].Page)
	}
	if q := birth.SourceCitations[1].Quality; q == nil || *q != 3 {
		t.Errorf("Citation[1].Quality = %d, want 3", birth.SourceCitations[1].Quality)
	}
}

// TestEventAddressStructure tests parsing of event address structures.
// Tests ADDR tag with subordinates (ADR1, CITY, STAE, POST, CTRY) and contact info.
// Priority: P1 (Critical for residence and location events)
// Ref: Issue #12
func TestEventAddressStructure(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 RESI
2 DATE 1950
2 ADDR 123 Main St
3 ADR1 123 Main St
3 ADR2 Apt 4B
3 CITY Springfield
3 STAE IL
3 POST 62701
3 CTRY USA
2 PHON (555) 123-4567
2 PHON (555) 987-6543
2 EMAIL john.doe@example.com
2 FAX (555) 111-2222
2 WWW http://www.example.com
1 BIRT
2 DATE 15 JAN 1920
2 PLAC Boston, MA
2 ADDR Boston General Hospital
3 CITY Boston
3 STAE MA
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(indi.Events))
	}

	// Test residence event with full address structure
	resi := indi.Events[0]
	if resi.Type != "RESI" {
		t.Errorf("Event.Type = %s, want RESI", resi.Type)
	}
	if resi.Date != "1950" {
		t.Errorf("Event.Date = %s, want 1950", resi.Date)
	}

	// Test address structure
	if resi.Address == nil {
		t.Fatal("Event.Address is nil, want non-nil")
	}
	if resi.Address.Line1 != "123 Main St" {
		t.Errorf("Address.Line1 = %s, want '123 Main St'", resi.Address.Line1)
	}
	if resi.Address.Line2 != "Apt 4B" {
		t.Errorf("Address.Line2 = %s, want 'Apt 4B'", resi.Address.Line2)
	}
	if resi.Address.City != "Springfield" {
		t.Errorf("Address.City = %s, want Springfield", resi.Address.City)
	}
	if resi.Address.State != "IL" {
		t.Errorf("Address.State = %s, want IL", resi.Address.State)
	}
	if resi.Address.PostalCode != "62701" {
		t.Errorf("Address.PostalCode = %s, want 62701", resi.Address.PostalCode)
	}
	if resi.Address.Country != "USA" {
		t.Errorf("Address.Country = %s, want USA", resi.Address.Country)
	}

	// Test contact information (event-level, not address-level)
	if len(resi.Phone) != 2 {
		t.Fatalf("len(Phone) = %d, want 2", len(resi.Phone))
	}
	if resi.Phone[0] != "(555) 123-4567" {
		t.Errorf("Phone[0] = %s, want '(555) 123-4567'", resi.Phone[0])
	}
	if resi.Phone[1] != "(555) 987-6543" {
		t.Errorf("Phone[1] = %s, want '(555) 987-6543'", resi.Phone[1])
	}

	if len(resi.Email) != 1 {
		t.Fatalf("len(Email) = %d, want 1", len(resi.Email))
	}
	if resi.Email[0] != "john.doe@example.com" {
		t.Errorf("Email[0] = %s, want john.doe@example.com", resi.Email[0])
	}

	if len(resi.Fax) != 1 {
		t.Fatalf("len(Fax) = %d, want 1", len(resi.Fax))
	}
	if resi.Fax[0] != "(555) 111-2222" {
		t.Errorf("Fax[0] = %s, want '(555) 111-2222'", resi.Fax[0])
	}

	if len(resi.Website) != 1 {
		t.Fatalf("len(Website) = %d, want 1", len(resi.Website))
	}
	if resi.Website[0] != "http://www.example.com" {
		t.Errorf("Website[0] = %s, want http://www.example.com", resi.Website[0])
	}

	// Test birth event with minimal address (no ADR1 subordinate)
	birth := indi.Events[1]
	if birth.Type != "BIRT" {
		t.Errorf("Event.Type = %s, want BIRT", birth.Type)
	}

	if birth.Address == nil {
		t.Fatal("Birth.Address is nil, want non-nil")
	}
	if birth.Address.Full != "Boston General Hospital" {
		t.Errorf("Birth.Address.Full = %s, want 'Boston General Hospital'", birth.Address.Full)
	}
	if birth.Address.City != "Boston" {
		t.Errorf("Birth.Address.City = %s, want Boston", birth.Address.City)
	}
	if birth.Address.State != "MA" {
		t.Errorf("Birth.Address.State = %s, want MA", birth.Address.State)
	}

	// Birth should have both PLAC and ADDR
	if birth.PlaceName() != "Boston, MA" {
		t.Errorf("Birth.PlaceName() = %s, want 'Boston, MA'", birth.PlaceName())
	}
}

// TestEventAddressWithContinuation tests ADDR with CONT/CONC.
func TestEventAddressWithContinuation(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 RESI
2 ADDR 123 Main Street
3 CONT Suite 100
3 CITY Springfield
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(indi.Events))
	}

	resi := indi.Events[0]
	if resi.Address == nil {
		t.Fatal("Address is nil")
	}

	expected := "123 Main Street\nSuite 100"
	if resi.Address.Full != expected {
		t.Errorf("Address.Full = %q, want %q", resi.Address.Full, expected)
	}
	if resi.Address.City != "Springfield" {
		t.Errorf("Address.City = %s, want Springfield", resi.Address.City)
	}
}

// TestEventWithoutAddress tests events without address fields.
func TestEventWithoutAddress(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 BIRT
2 DATE 1920
2 PLAC Boston, MA
1 DEAT
2 DATE 1990
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(indi.Events))
	}

	// Birth has no address
	birth := indi.Events[0]
	if birth.Address != nil {
		t.Errorf("Birth.Address = %v, want nil", birth.Address)
	}
	if len(birth.Phone) != 0 {
		t.Errorf("len(Birth.Phone) = %d, want 0", len(birth.Phone))
	}
	if len(birth.Email) != 0 {
		t.Errorf("len(Birth.Email) = %d, want 0", len(birth.Email))
	}

	// Death has no address
	death := indi.Events[1]
	if death.Address != nil {
		t.Errorf("Death.Address = %v, want nil", death.Address)
	}
}

// TestFamilyEventAddress tests address parsing in family events.
func TestFamilyEventAddress(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 MARR
2 DATE 15 JUN 1875
2 PLAC Chicago, IL
2 ADDR St. Patrick's Church
3 CITY Chicago
3 STAE IL
2 PHON (312) 555-1234
0 @I1@ INDI
1 NAME John /Doe/
0 @I2@ INDI
1 NAME Jane /Smith/
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	fam := doc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("Family not found")
	}

	if len(fam.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(fam.Events))
	}

	marr := fam.Events[0]
	if marr.Type != "MARR" {
		t.Errorf("Event.Type = %s, want MARR", marr.Type)
	}

	if marr.Address == nil {
		t.Fatal("Marriage.Address is nil, want non-nil")
	}
	if marr.Address.Full != "St. Patrick's Church" {
		t.Errorf("Address.Full = %s, want 'St. Patrick's Church'", marr.Address.Full)
	}
	if marr.Address.City != "Chicago" {
		t.Errorf("Address.City = %s, want Chicago", marr.Address.City)
	}
	if marr.Address.State != "IL" {
		t.Errorf("Address.State = %s, want IL", marr.Address.State)
	}

	if len(marr.Phone) != 1 {
		t.Fatalf("len(Phone) = %d, want 1", len(marr.Phone))
	}
	if marr.Phone[0] != "(312) 555-1234" {
		t.Errorf("Phone[0] = %s, want '(312) 555-1234'", marr.Phone[0])
	}
}

// TestRecordMetadata tests parsing of record metadata tags.
// Tests CHAN, CREA, REFN, and UID tags on Individual, Family, and Source records.
// Priority: P1 (Critical for synchronization and version tracking)
// Ref: Issue #13
func TestRecordMetadata(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 CHAN
2 DATE 27 MAR 2022
3 TIME 08:56:00
1 CREA
2 DATE 15 JAN 2020
3 TIME 10:30:00
1 REFN 12345
1 UID 12345678-1234-1234-1234-123456789012
0 @F1@ FAM
1 HUSB @I1@
1 CHAN
2 DATE 10 APR 2022
3 TIME 14:20:15
1 REFN FAM-001
1 UID abcdef12-3456-7890-abcd-ef1234567890
0 @S1@ SOUR
1 TITL Test Source
1 CHAN
2 DATE 5 MAY 2022
3 TIME 09:15:30
1 CREA
2 DATE 1 JAN 2019
1 REFN SRC-999
1 UID fedcba98-7654-3210-fedc-ba9876543210
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Test Individual metadata
	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	// Test CHAN (change date)
	if indi.ChangeDate == nil {
		t.Fatal("Individual.ChangeDate is nil, want non-nil")
	}
	if indi.ChangeDate.Date != "27 MAR 2022" {
		t.Errorf("Individual.ChangeDate.Date = %s, want '27 MAR 2022'", indi.ChangeDate.Date)
	}
	if indi.ChangeDate.Time != "08:56:00" {
		t.Errorf("Individual.ChangeDate.Time = %s, want '08:56:00'", indi.ChangeDate.Time)
	}

	// Test CREA (creation date)
	if indi.CreationDate == nil {
		t.Fatal("Individual.CreationDate is nil, want non-nil")
	}
	if indi.CreationDate.Date != "15 JAN 2020" {
		t.Errorf("Individual.CreationDate.Date = %s, want '15 JAN 2020'", indi.CreationDate.Date)
	}
	if indi.CreationDate.Time != "10:30:00" {
		t.Errorf("Individual.CreationDate.Time = %s, want '10:30:00'", indi.CreationDate.Time)
	}

	// Test REFN (reference number)
	if firstRefNumber(indi.RefNumbers) != "12345" {
		t.Errorf("firstRefNumber(Individual.RefNumbers) = %s, want '12345'", firstRefNumber(indi.RefNumbers))
	}

	// Test UID (unique identifier)
	if firstString(indi.UIDs) != "12345678-1234-1234-1234-123456789012" {
		t.Errorf("firstString(Individual.UIDs) = %s, want '12345678-1234-1234-1234-123456789012'", firstString(indi.UIDs))
	}

	// Test Family metadata
	fam := doc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("Family @F1@ not found")
	}

	if fam.ChangeDate == nil {
		t.Fatal("Family.ChangeDate is nil, want non-nil")
	}
	if fam.ChangeDate.Date != "10 APR 2022" {
		t.Errorf("Family.ChangeDate.Date = %s, want '10 APR 2022'", fam.ChangeDate.Date)
	}
	if fam.ChangeDate.Time != "14:20:15" {
		t.Errorf("Family.ChangeDate.Time = %s, want '14:20:15'", fam.ChangeDate.Time)
	}

	if firstRefNumber(fam.RefNumbers) != "FAM-001" {
		t.Errorf("firstRefNumber(Family.RefNumbers) = %s, want 'FAM-001'", firstRefNumber(fam.RefNumbers))
	}

	if firstString(fam.UIDs) != "abcdef12-3456-7890-abcd-ef1234567890" {
		t.Errorf("firstString(Family.UIDs) = %s, want 'abcdef12-3456-7890-abcd-ef1234567890'", firstString(fam.UIDs))
	}

	// Test Source metadata
	src := doc.GetSource("@S1@")
	if src == nil {
		t.Fatal("Source @S1@ not found")
	}

	if src.ChangeDate == nil {
		t.Fatal("Source.ChangeDate is nil, want non-nil")
	}
	if src.ChangeDate.Date != "5 MAY 2022" {
		t.Errorf("Source.ChangeDate.Date = %s, want '5 MAY 2022'", src.ChangeDate.Date)
	}
	if src.ChangeDate.Time != "09:15:30" {
		t.Errorf("Source.ChangeDate.Time = %s, want '09:15:30'", src.ChangeDate.Time)
	}

	if src.CreationDate == nil {
		t.Fatal("Source.CreationDate is nil, want non-nil")
	}
	if src.CreationDate.Date != "1 JAN 2019" {
		t.Errorf("Source.CreationDate.Date = %s, want '1 JAN 2019'", src.CreationDate.Date)
	}

	if firstRefNumber(src.RefNumbers) != "SRC-999" {
		t.Errorf("firstRefNumber(Source.RefNumbers) = %s, want 'SRC-999'", firstRefNumber(src.RefNumbers))
	}

	if firstString(src.UIDs) != "fedcba98-7654-3210-fedc-ba9876543210" {
		t.Errorf("firstString(Source.UIDs) = %s, want 'fedcba98-7654-3210-fedc-ba9876543210'", firstString(src.UIDs))
	}
}

// TestChangeDateWithoutTime tests CHAN/CREA tags with only DATE (no TIME).
func TestChangeDateWithoutTime(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 CHAN
2 DATE 15 JAN 2020
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if indi.ChangeDate == nil {
		t.Fatal("ChangeDate is nil, want non-nil")
	}
	if indi.ChangeDate.Date != "15 JAN 2020" {
		t.Errorf("ChangeDate.Date = %s, want '15 JAN 2020'", indi.ChangeDate.Date)
	}
	if indi.ChangeDate.Time != "" {
		t.Errorf("ChangeDate.Time = %s, want empty", indi.ChangeDate.Time)
	}
}

// TestMetadataEdgeCases tests edge cases for metadata parsing.
func TestMetadataEdgeCases(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME No /Metadata/
0 @I2@ INDI
1 NAME Partial /Metadata/
1 REFN ONLY-REFN
0 @I3@ INDI
1 NAME Only /UID/
1 UID only-uid-value
0 @I4@ INDI
1 NAME Empty /CHAN/
1 CHAN
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Individual with no metadata
	indi1 := doc.GetIndividual("@I1@")
	if indi1 == nil {
		t.Fatal("@I1@ not found")
	}
	if indi1.ChangeDate != nil {
		t.Errorf("@I1@ ChangeDate = %v, want nil", indi1.ChangeDate)
	}
	if indi1.CreationDate != nil {
		t.Errorf("@I1@ CreationDate = %v, want nil", indi1.CreationDate)
	}
	if len(indi1.RefNumbers) != 0 {
		t.Errorf("@I1@ RefNumbers = %+v, want none", indi1.RefNumbers)
	}
	if len(indi1.UIDs) != 0 {
		t.Errorf("@I1@ UIDs = %v, want none", indi1.UIDs)
	}

	// Individual with only REFN
	indi2 := doc.GetIndividual("@I2@")
	if indi2 == nil {
		t.Fatal("@I2@ not found")
	}
	if firstRefNumber(indi2.RefNumbers) != "ONLY-REFN" {
		t.Errorf("@I2@ RefNumber = %s, want 'ONLY-REFN'", firstRefNumber(indi2.RefNumbers))
	}
	if len(indi2.UIDs) != 0 {
		t.Errorf("@I2@ UIDs = %v, want none", indi2.UIDs)
	}

	// Individual with only UID
	indi3 := doc.GetIndividual("@I3@")
	if indi3 == nil {
		t.Fatal("@I3@ not found")
	}
	if firstString(indi3.UIDs) != "only-uid-value" {
		t.Errorf("@I3@ UID = %s, want 'only-uid-value'", firstString(indi3.UIDs))
	}
	if len(indi3.RefNumbers) != 0 {
		t.Errorf("@I3@ RefNumbers = %+v, want none", indi3.RefNumbers)
	}

	// Individual with CHAN but no DATE subordinate
	indi4 := doc.GetIndividual("@I4@")
	if indi4 == nil {
		t.Fatal("@I4@ not found")
	}
	if indi4.ChangeDate == nil {
		t.Fatal("@I4@ ChangeDate is nil, want non-nil (empty ChangeDate)")
	}
	if indi4.ChangeDate.Date != "" {
		t.Errorf("@I4@ ChangeDate.Date = %s, want empty", indi4.ChangeDate.Date)
	}
	if indi4.ChangeDate.Time != "" {
		t.Errorf("@I4@ ChangeDate.Time = %s, want empty", indi4.ChangeDate.Time)
	}
}

// TestFamilyStatisticsAttributes tests parsing of family statistics attributes (NCHI, NMR, PROP).
// Tests number of children, number of marriages, and property attributes on individuals and families.
// Priority: P2 (Important for demographic/genealogical statistics)
// Ref: Issue #17
func TestFamilyStatisticsAttributes(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 NCHI 3
1 NMR 2
1 PROP House and land
2 DATE 1920
2 PLAC Springfield, IL
0 @I2@ INDI
1 NAME Jane /Smith/
1 NCHI 5
1 NMR 1
1 PROP Estate in Boston
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 NCHI 3
1 CHIL @I3@
1 CHIL @I4@
1 CHIL @I5@
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Test individual @I1@ with all three statistics attributes
	indi1 := doc.GetIndividual("@I1@")
	if indi1 == nil {
		t.Fatal("Individual @I1@ not found")
	}

	if len(indi1.Attributes) != 3 {
		t.Fatalf("@I1@ len(Attributes) = %d, want 3", len(indi1.Attributes))
	}

	// Build attribute map for easier testing
	attrMap := make(map[string]string)
	attrDates := make(map[string]string)
	attrPlaces := make(map[string]string)
	for _, attr := range indi1.Attributes {
		attrMap[string(attr.Type)] = attr.Value
		attrDates[string(attr.Type)] = attr.Date
		attrPlaces[string(attr.Type)] = attr.PlaceName()
	}

	// Test NCHI (Number of Children)
	if nchi, ok := attrMap["NCHI"]; !ok {
		t.Error("NCHI attribute not found on @I1@")
	} else if nchi != "3" {
		t.Errorf("NCHI.Value = %s, want 3", nchi)
	}

	// Test NMR (Number of Marriages)
	if nmr, ok := attrMap["NMR"]; !ok {
		t.Error("NMR attribute not found on @I1@")
	} else if nmr != "2" {
		t.Errorf("NMR.Value = %s, want 2", nmr)
	}

	// Test PROP (Property/Possessions)
	if prop, ok := attrMap["PROP"]; !ok {
		t.Error("PROP attribute not found on @I1@")
	} else {
		if prop != "House and land" {
			t.Errorf("PROP.Value = %s, want 'House and land'", prop)
		}
		if attrDates["PROP"] != "1920" {
			t.Errorf("PROP.Date = %s, want 1920", attrDates["PROP"])
		}
		if attrPlaces["PROP"] != "Springfield, IL" {
			t.Errorf("PROP.Place = %s, want 'Springfield, IL'", attrPlaces["PROP"])
		}
	}

	// Test individual @I2@ with different values
	indi2 := doc.GetIndividual("@I2@")
	if indi2 == nil {
		t.Fatal("Individual @I2@ not found")
	}

	if len(indi2.Attributes) != 3 {
		t.Fatalf("@I2@ len(Attributes) = %d, want 3", len(indi2.Attributes))
	}

	attrMap2 := make(map[string]string)
	for _, attr := range indi2.Attributes {
		attrMap2[string(attr.Type)] = attr.Value
	}

	if nchi, ok := attrMap2["NCHI"]; !ok {
		t.Error("NCHI attribute not found on @I2@")
	} else if nchi != "5" {
		t.Errorf("@I2@ NCHI.Value = %s, want 5", nchi)
	}

	if nmr, ok := attrMap2["NMR"]; !ok {
		t.Error("NMR attribute not found on @I2@")
	} else if nmr != "1" {
		t.Errorf("@I2@ NMR.Value = %s, want 1", nmr)
	}

	if prop, ok := attrMap2["PROP"]; !ok {
		t.Error("PROP attribute not found on @I2@")
	} else if prop != "Estate in Boston" {
		t.Errorf("@I2@ PROP.Value = %s, want 'Estate in Boston'", prop)
	}

	// Test family @F1@ with NCHI field
	fam := doc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("Family @F1@ not found")
	}

	if fam.NumberOfChildren() != "3" {
		t.Errorf("Family.NumberOfChildren() = %s, want 3", fam.NumberOfChildren())
	}

	// Verify the family has 3 CHIL tags
	if len(fam.Children) != 3 {
		t.Errorf("len(fam.Children) = %d, want 3", len(fam.Children))
	}
}

// TestEventAdministrativeTags tests parsing of event administrative tags (RESN, UID, SDATE).
// Tests restriction notice, unique identifier, and sort date fields.
// Priority: P1 (Critical for privacy controls and proper date ordering)
// Ref: Issue #16
func TestEventAdministrativeTags(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 BIRT
2 DATE 1 JAN 1900
2 PLAC Springfield, IL
2 RESN confidential
2 UID 12345678-1234-1234-1234-123456789012
2 SDATE 1900-01-01
1 DEAT
2 DATE 20 MAR 1970
2 RESN privacy
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual not found")
	}

	if len(indi.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(indi.Events))
	}

	// Test birth event with all three administrative tags
	birth := indi.Events[0]
	if birth.Type != "BIRT" {
		t.Errorf("Event.Type = %s, want BIRT", birth.Type)
	}
	if birth.Date != "1 JAN 1900" {
		t.Errorf("Event.Date = %s, want '1 JAN 1900'", birth.Date)
	}
	if birth.Restriction != "confidential" {
		t.Errorf("Event.Restriction = %s, want 'confidential'", birth.Restriction)
	}
	if firstString(birth.UIDs) != "12345678-1234-1234-1234-123456789012" {
		t.Errorf("firstString(Event.UIDs) = %s, want '12345678-1234-1234-1234-123456789012'", firstString(birth.UIDs))
	}
	if birth.SortDate != "1900-01-01" {
		t.Errorf("Event.SortDate = %s, want '1900-01-01'", birth.SortDate)
	}

	// Test death event with only RESN tag
	death := indi.Events[1]
	if death.Type != "DEAT" {
		t.Errorf("Event.Type = %s, want DEAT", death.Type)
	}
	if death.Restriction != "privacy" {
		t.Errorf("Event.Restriction = %s, want 'privacy'", death.Restriction)
	}
	if len(death.UIDs) != 0 {
		t.Errorf("Event.UIDs = %v, want none", death.UIDs)
	}
	if death.SortDate != "" {
		t.Errorf("Event.SortDate = %s, want empty", death.SortDate)
	}
}

func TestSubmitterParsing(t *testing.T) {
	gedcom := `0 HEAD
1 SOUR Test
1 GEDC
2 VERS 5.5
1 CHAR UTF-8
0 @U1@ SUBM
1 NAME John Q. Genealogist
1 ADDR 123 Main St
2 CITY Springfield
2 STAE IL
2 POST 62701
2 CTRY USA
1 PHON (555) 123-4567
1 EMAIL user@example.com
1 LANG English
1 LANG German
1 NOTE Submitter note
0 @U2@ SUBM
1 NAME Jane Smith
1 PHON (555) 987-6543
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Test Submitters() returns all submitters
	submitters := doc.Submitters()
	if len(submitters) != 2 {
		t.Fatalf("Submitters() = %d, want 2", len(submitters))
	}

	// Test GetSubmitter with first submitter
	subm1 := doc.GetSubmitter("@U1@")
	if subm1 == nil {
		t.Fatal("GetSubmitter(@U1@) returned nil")
	}

	// Test submitter fields
	if subm1.XRef != "@U1@" {
		t.Errorf("subm1.XRef = %s, want @U1@", subm1.XRef)
	}
	if subm1.Name != "John Q. Genealogist" {
		t.Errorf("subm1.Name = %s, want 'John Q. Genealogist'", subm1.Name)
	}

	// Test address
	if subm1.Address == nil {
		t.Fatal("subm1.Address is nil")
	}
	if subm1.Address.Full != "123 Main St" {
		t.Errorf("subm1.Address.Full = %s, want '123 Main St'", subm1.Address.Full)
	}
	if subm1.Address.City != "Springfield" {
		t.Errorf("subm1.Address.City = %s, want 'Springfield'", subm1.Address.City)
	}
	if subm1.Address.State != "IL" {
		t.Errorf("subm1.Address.State = %s, want 'IL'", subm1.Address.State)
	}
	if subm1.Address.PostalCode != "62701" {
		t.Errorf("subm1.Address.PostalCode = %s, want '62701'", subm1.Address.PostalCode)
	}
	if subm1.Address.Country != "USA" {
		t.Errorf("subm1.Address.Country = %s, want 'USA'", subm1.Address.Country)
	}

	// Test phone
	if len(subm1.Phone) != 1 {
		t.Fatalf("len(subm1.Phone) = %d, want 1", len(subm1.Phone))
	}
	if subm1.Phone[0] != "(555) 123-4567" {
		t.Errorf("subm1.Phone[0] = %s, want '(555) 123-4567'", subm1.Phone[0])
	}

	// Test email
	if len(subm1.Email) != 1 {
		t.Fatalf("len(subm1.Email) = %d, want 1", len(subm1.Email))
	}
	if subm1.Email[0] != "user@example.com" {
		t.Errorf("subm1.Email[0] = %s, want 'user@example.com'", subm1.Email[0])
	}

	// Test languages (multiple)
	if len(subm1.Language) != 2 {
		t.Fatalf("len(subm1.Language) = %d, want 2", len(subm1.Language))
	}
	if subm1.Language[0] != "English" {
		t.Errorf("subm1.Language[0] = %s, want 'English'", subm1.Language[0])
	}
	if subm1.Language[1] != "German" {
		t.Errorf("subm1.Language[1] = %s, want 'German'", subm1.Language[1])
	}

	// Test notes
	if len(subm1.InlineNotes) != 1 {
		t.Fatalf("len(subm1.InlineNotes) = %d, want 1", len(subm1.InlineNotes))
	}
	if subm1.InlineNotes[0] != "Submitter note" {
		t.Errorf("subm1.InlineNotes[0] = %s, want 'Submitter note'", subm1.InlineNotes[0])
	}

	// Test second submitter (minimal)
	subm2 := doc.GetSubmitter("@U2@")
	if subm2 == nil {
		t.Fatal("GetSubmitter(@U2@) returned nil")
	}
	if subm2.XRef != "@U2@" {
		t.Errorf("subm2.XRef = %s, want @U2@", subm2.XRef)
	}
	if subm2.Name != "Jane Smith" {
		t.Errorf("subm2.Name = %s, want 'Jane Smith'", subm2.Name)
	}
	if len(subm2.Phone) != 1 {
		t.Fatalf("len(subm2.Phone) = %d, want 1", len(subm2.Phone))
	}
	if subm2.Phone[0] != "(555) 987-6543" {
		t.Errorf("subm2.Phone[0] = %s, want '(555) 987-6543'", subm2.Phone[0])
	}

	// Test GetSubmitter with non-existent xref
	nonExistent := doc.GetSubmitter("@U999@")
	if nonExistent != nil {
		t.Error("GetSubmitter(@U999@) should return nil")
	}
}

// TestRepositoryParsing tests parsing of Repository (REPO) records.
// Ref: Issue #15
func TestRepositoryParsing(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5
0 @R1@ REPO
1 NAME Family History Library
1 ADDR 35 North West Temple Street
2 CITY Salt Lake City
2 STAE Utah
2 POST 84150
2 CTRY USA
1 PHON (801) 240-2584
1 EMAIL fhl@familysearch.org
1 WWW https://www.familysearch.org
1 NOTE Great resource for genealogy research
0 @R2@ REPO
1 NAME National Archives
1 ADDR 8601 Adelphi Road
2 CITY College Park
2 STAE Maryland
2 POST 20740
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Test Repositories() method
	repositories := doc.Repositories()
	if len(repositories) != 2 {
		t.Fatalf("len(Repositories()) = %d, want 2", len(repositories))
	}

	// Test GetRepository for first repository
	repo1 := doc.GetRepository("@R1@")
	if repo1 == nil {
		t.Fatal("GetRepository(@R1@) returned nil")
	}
	if repo1.XRef != "@R1@" {
		t.Errorf("repo1.XRef = %s, want @R1@", repo1.XRef)
	}
	if repo1.Name != "Family History Library" {
		t.Errorf("repo1.Name = %s, want 'Family History Library'", repo1.Name)
	}

	// Test address structure
	if repo1.Address == nil {
		t.Fatal("repo1.Address is nil")
	}
	if repo1.Address.Full != "35 North West Temple Street" {
		t.Errorf("repo1.Address.Full = %s, want '35 North West Temple Street'", repo1.Address.Full)
	}
	if repo1.Address.City != "Salt Lake City" {
		t.Errorf("repo1.Address.City = %s, want 'Salt Lake City'", repo1.Address.City)
	}
	if repo1.Address.State != "Utah" {
		t.Errorf("repo1.Address.State = %s, want 'Utah'", repo1.Address.State)
	}
	if repo1.Address.PostalCode != "84150" {
		t.Errorf("repo1.Address.PostalCode = %s, want '84150'", repo1.Address.PostalCode)
	}
	if repo1.Address.Country != "USA" {
		t.Errorf("repo1.Address.Country = %s, want 'USA'", repo1.Address.Country)
	}

	// Test contact information
	if want := []string{"(801) 240-2584"}; !reflect.DeepEqual(repo1.Phone, want) {
		t.Errorf("repo1.Phone = %q, want %q", repo1.Phone, want)
	}
	if want := []string{"fhl@familysearch.org"}; !reflect.DeepEqual(repo1.Email, want) {
		t.Errorf("repo1.Email = %q, want %q", repo1.Email, want)
	}
	if want := []string{"https://www.familysearch.org"}; !reflect.DeepEqual(repo1.Website, want) {
		t.Errorf("repo1.Website = %q, want %q", repo1.Website, want)
	}

	// Test notes
	if len(repo1.InlineNotes) != 1 {
		t.Fatalf("len(repo1.InlineNotes) = %d, want 1", len(repo1.InlineNotes))
	}
	if repo1.InlineNotes[0] != "Great resource for genealogy research" {
		t.Errorf("repo1.InlineNotes[0] = %s, want 'Great resource for genealogy research'", repo1.InlineNotes[0])
	}

	// Test second repository
	repo2 := doc.GetRepository("@R2@")
	if repo2 == nil {
		t.Fatal("GetRepository(@R2@) returned nil")
	}
	if repo2.XRef != "@R2@" {
		t.Errorf("repo2.XRef = %s, want @R2@", repo2.XRef)
	}
	if repo2.Name != "National Archives" {
		t.Errorf("repo2.Name = %s, want 'National Archives'", repo2.Name)
	}

	// Test GetRepository with non-existent xref
	nonExistent := doc.GetRepository("@R999@")
	if nonExistent != nil {
		t.Error("GetRepository(@R999@) should return nil")
	}
}

// TestNoteParsing tests parsing of Note (NOTE) records.
// Ref: Issue #15
func TestNoteParsing(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5
0 @N1@ NOTE This is a shared note that can be
1 CONT referenced from multiple records.
1 CONT It supports continuation lines.
0 @N2@ NOTE Short note
0 @N3@ NOTE This note has conc
1 CONC atenation without space.
1 CONT And continuation with newline.
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Test Notes() method
	notes := doc.Notes()
	if len(notes) != 3 {
		t.Fatalf("len(Notes()) = %d, want 3", len(notes))
	}

	// Test GetNote for first note with CONT
	note1 := doc.GetNote("@N1@")
	if note1 == nil {
		t.Fatal("GetNote(@N1@) returned nil")
	}
	if note1.XRef != "@N1@" {
		t.Errorf("note1.XRef = %s, want @N1@", note1.XRef)
	}
	// #439: CONT lines fold into Text, so Text is the whole note body.
	expectedText := "This is a shared note that can be\nreferenced from multiple records.\nIt supports continuation lines."
	if note1.Text != expectedText {
		t.Errorf("note1.Text = %q, want %q", note1.Text, expectedText)
	}

	// Test second note (short note without continuation)
	note2 := doc.GetNote("@N2@")
	if note2 == nil {
		t.Fatal("GetNote(@N2@) returned nil")
	}
	if note2.XRef != "@N2@" {
		t.Errorf("note2.XRef = %s, want @N2@", note2.XRef)
	}
	if note2.Text != "Short note" {
		t.Errorf("note2.Text = %s, want 'Short note'", note2.Text)
	}

	// Test third note with CONC and CONT
	note3 := doc.GetNote("@N3@")
	if note3 == nil {
		t.Fatal("GetNote(@N3@) returned nil")
	}
	if note3.XRef != "@N3@" {
		t.Errorf("note3.XRef = %s, want @N3@", note3.XRef)
	}
	// CONC concatenates with no separator, CONT joins with a newline; both
	// land in Text.
	expectedText3 := "This note has concatenation without space.\nAnd continuation with newline."
	if note3.Text != expectedText3 {
		t.Errorf("note3.Text = %q, want %q", note3.Text, expectedText3)
	}

	// Test GetNote with non-existent xref
	nonExistent := doc.GetNote("@N999@")
	if nonExistent != nil {
		t.Error("GetNote(@N999@) should return nil")
	}
}

// TestNoteContinuationFolding covers #439: every CONT and CONC line on a NOTE
// record folds into Note.Text, in the order they appear.
func TestNoteContinuationFolding(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "CONT only",
			body: "0 @N1@ NOTE First line.\n1 CONT Second line.\n1 CONT Third line.\n",
			want: "First line.\nSecond line.\nThird line.",
		},
		{
			name: "CONC only",
			body: "0 @N1@ NOTE Concat start\n1 CONC ed together\n",
			want: "Concat started together",
		},
		{
			name: "mixed chain",
			body: "0 @N1@ NOTE Line one begin\n1 CONC s here.\n1 CONT Line two begin\n1 CONC s here.\n1 CONT Line three.\n",
			want: "Line one begins here.\nLine two begins here.\nLine three.",
		},
		{
			name: "empty CONT is a blank line",
			body: "0 @N1@ NOTE First line.\n1 CONT\n1 CONT Third line.\n",
			want: "First line.\n\nThird line.",
		},
		{
			name: "CONT before any text",
			body: "0 @N1@ NOTE\n1 CONT Second line.\n",
			want: "\nSecond line.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n" + tt.body + "0 TRLR\n"
			doc, err := Decode(strings.NewReader(src))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			note := doc.GetNote("@N1@")
			if note == nil {
				t.Fatal("GetNote(@N1@) returned nil")
			}
			if note.Text != tt.want {
				t.Errorf("Text = %q, want %q", note.Text, tt.want)
			}
		})
	}
}

// TestParseMediaObject_SingleFile tests basic OBJE record with one FILE
func TestParseMediaObject_SingleFile(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @O1@ OBJE
1 FILE example.jpg
2 FORM image/jpeg
3 MEDI PHOTO
2 TITL Example Photo
0 TRLR`

	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	media := doc.GetMediaObject("@O1@")
	if media == nil {
		t.Fatal("GetMediaObject(@O1@) returned nil")
	}

	if media.XRef != "@O1@" {
		t.Errorf("media.XRef = %s, want @O1@", media.XRef)
	}

	if len(media.Files) != 1 {
		t.Fatalf("len(media.Files) = %d, want 1", len(media.Files))
	}

	file := media.Files[0]
	if file.FileRef != "example.jpg" {
		t.Errorf("file.FileRef = %s, want example.jpg", file.FileRef)
	}
	if file.Form != "image/jpeg" {
		t.Errorf("file.Form = %s, want image/jpeg", file.Form)
	}
	if file.MediaType != "PHOTO" {
		t.Errorf("file.MediaType = %s, want PHOTO", file.MediaType)
	}
	if file.Title != "Example Photo" {
		t.Errorf("file.Title = %s, want 'Example Photo'", file.Title)
	}
}

// TestParseMediaObject_MultipleFiles tests OBJE with multiple FILE entries
func TestParseMediaObject_MultipleFiles(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @1@ OBJE
1 FILE example.jpg
2 FORM image/jpeg
3 MEDI PHOTO
2 TITL Example Image File
1 FILE example.mp3
2 FORM application/x-mp3
2 TITL Sound Clip
1 NOTE note in OBJE record
0 TRLR`

	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	media := doc.GetMediaObject("@1@")
	if media == nil {
		t.Fatal("GetMediaObject(@1@) returned nil")
	}

	if len(media.Files) != 2 {
		t.Fatalf("len(media.Files) = %d, want 2", len(media.Files))
	}

	// Verify first file (JPEG)
	file1 := media.Files[0]
	if file1.FileRef != "example.jpg" {
		t.Errorf("file1.FileRef = %s, want example.jpg", file1.FileRef)
	}
	if file1.Form != "image/jpeg" {
		t.Errorf("file1.Form = %s, want image/jpeg", file1.Form)
	}
	if file1.MediaType != "PHOTO" {
		t.Errorf("file1.MediaType = %s, want PHOTO", file1.MediaType)
	}
	if file1.Title != "Example Image File" {
		t.Errorf("file1.Title = %s, want 'Example Image File'", file1.Title)
	}

	// Verify second file (MP3)
	file2 := media.Files[1]
	if file2.FileRef != "example.mp3" {
		t.Errorf("file2.FileRef = %s, want example.mp3", file2.FileRef)
	}
	if file2.Form != "application/x-mp3" {
		t.Errorf("file2.Form = %s, want application/x-mp3", file2.Form)
	}
	if file2.Title != "Sound Clip" {
		t.Errorf("file2.Title = %s, want 'Sound Clip'", file2.Title)
	}
}

// TestParseMediaObject_WithTranslations tests FILE with TRAN substructures
func TestParseMediaObject_WithTranslations(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @O1@ OBJE
1 FILE media/original.mp3
2 FORM audio/mp3
3 MEDI AUDIO
2 TITL Object title
2 TRAN media/derived.oga
3 FORM audio/ogg
2 TRAN media/transcript.vtt
3 FORM text/vtt
0 TRLR`

	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	media := doc.GetMediaObject("@O1@")
	if media == nil {
		t.Fatal("GetMediaObject(@O1@) returned nil")
	}

	if len(media.Files) != 1 {
		t.Fatalf("len(media.Files) = %d, want 1", len(media.Files))
	}

	file := media.Files[0]
	if file.FileRef != "media/original.mp3" {
		t.Errorf("file.FileRef = %s, want media/original.mp3", file.FileRef)
	}
	if file.Form != "audio/mp3" {
		t.Errorf("file.Form = %s, want audio/mp3", file.Form)
	}
	if file.MediaType != "AUDIO" {
		t.Errorf("file.MediaType = %s, want AUDIO", file.MediaType)
	}

	if len(file.Translations) != 2 {
		t.Fatalf("len(file.Translations) = %d, want 2", len(file.Translations))
	}

	// Verify first translation (OGA)
	trans1 := file.Translations[0]
	if trans1.FileRef != "media/derived.oga" {
		t.Errorf("trans1.FileRef = %s, want media/derived.oga", trans1.FileRef)
	}
	if trans1.Form != "audio/ogg" {
		t.Errorf("trans1.Form = %s, want audio/ogg", trans1.Form)
	}

	// Verify second translation (VTT transcript)
	trans2 := file.Translations[1]
	if trans2.FileRef != "media/transcript.vtt" {
		t.Errorf("trans2.FileRef = %s, want media/transcript.vtt", trans2.FileRef)
	}
	if trans2.Form != "text/vtt" {
		t.Errorf("trans2.Form = %s, want text/vtt", trans2.Form)
	}
}

// TestParseMediaObject_FullMetadata tests OBJE with all metadata
func TestParseMediaObject_FullMetadata(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @O1@ OBJE
1 RESN CONFIDENTIAL, LOCKED
1 FILE media/photo.jpg
2 FORM image/jpeg
3 MEDI PHOTO
1 REFN 1
2 TYPE User-generated identifier
1 REFN 10
1 UID 69ebdd0e-c78c-4b81-873f-dc8ac30a48b9
1 NOTE Test note
1 SNOTE @N1@
1 SOUR @S1@
2 PAGE 1
1 CHAN
2 DATE 27 MAR 2022
3 TIME 08:56
1 CREA
2 DATE 27 MAR 2022
3 TIME 08:55
0 @N1@ SNOTE Shared note
0 @S1@ SOUR
1 TITL Test Source
0 TRLR`

	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	media := doc.GetMediaObject("@O1@")
	if media == nil {
		t.Fatal("GetMediaObject(@O1@) returned nil")
	}

	if media.Restriction != "CONFIDENTIAL, LOCKED" {
		t.Errorf("media.Restriction = %s, want 'CONFIDENTIAL, LOCKED'", media.Restriction)
	}

	if len(media.RefNumbers) != 2 {
		t.Errorf("len(media.RefNumbers) = %d, want 2", len(media.RefNumbers))
	} else {
		if r := media.RefNumbers[0]; r.Value != "1" || r.Type != "User-generated identifier" {
			t.Errorf("media.RefNumbers[0] = %+v, want {1 User-generated identifier}", r)
		}
		if r := media.RefNumbers[1]; r.Value != "10" || r.Type != "" {
			t.Errorf("media.RefNumbers[1] = %+v, want {10 }", r)
		}
	}

	if len(media.UIDs) != 1 {
		t.Errorf("len(media.UIDs) = %d, want 1", len(media.UIDs))
	}
	if media.UIDs[0] != "69ebdd0e-c78c-4b81-873f-dc8ac30a48b9" {
		t.Errorf("media.UIDs[0] = %s, want '69ebdd0e-c78c-4b81-873f-dc8ac30a48b9'", media.UIDs[0])
	}

	if len(media.SharedNoteXRefs) != 1 {
		t.Errorf("len(media.SharedNoteXRefs) = %d, want 1", len(media.SharedNoteXRefs))
	} else if media.SharedNoteXRefs[0] != "@N1@" {
		t.Errorf("media.SharedNoteXRefs[0] = %s, want @N1@", media.SharedNoteXRefs[0])
	}

	// The inline NOTE text lands in InlineNotes. NoteXRefs stays empty: the
	// only pointer here is an SNOTE, and the two pointer slices partition.
	if len(media.InlineNotes) != 1 {
		t.Errorf("len(media.InlineNotes) = %d, want 1", len(media.InlineNotes))
	}
	if len(media.NoteXRefs) != 0 {
		t.Errorf("media.NoteXRefs = %#v, want empty", media.NoteXRefs)
	}

	if len(media.SourceCitations) != 1 {
		t.Errorf("len(media.SourceCitations) = %d, want 1", len(media.SourceCitations))
	}

	if media.ChangeDate == nil {
		t.Error("media.ChangeDate is nil")
	}

	if media.CreationDate == nil {
		t.Error("media.CreationDate is nil")
	}
}

// TestParseMediaLink_Basic tests simple OBJE reference without CROP or TITL
func TestParseMediaLink_Basic(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @O1@ OBJE
1 FILE example.jpg
2 FORM image/jpeg
0 @I1@ INDI
1 NAME John /Doe/
1 OBJE @O1@
0 TRLR`

	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	individual := doc.GetIndividual("@I1@")
	if individual == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}

	if len(individual.Media) != 1 {
		t.Fatalf("len(individual.Media) = %d, want 1", len(individual.Media))
	}

	link := individual.Media[0]
	if link.MediaXRef != "@O1@" {
		t.Errorf("link.MediaXRef = %s, want @O1@", link.MediaXRef)
	}
	if link.Crop != nil {
		t.Error("link.Crop should be nil")
	}
	if link.Title != "" {
		t.Errorf("link.Title = %s, want empty string", link.Title)
	}
}

// TestParseMediaLink_WithCrop tests OBJE reference with complete CROP structure
func TestParseMediaLink_WithCrop(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @O1@ OBJE
1 FILE example.jpg
2 FORM image/jpeg
0 @I1@ INDI
1 NAME John /Doe/
1 OBJE @O1@
2 CROP
3 TOP 0
3 LEFT 0
3 HEIGHT 100
3 WIDTH 100
2 TITL Title
0 TRLR`

	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	individual := doc.GetIndividual("@I1@")
	if individual == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}

	if len(individual.Media) != 1 {
		t.Fatalf("len(individual.Media) = %d, want 1", len(individual.Media))
	}

	link := individual.Media[0]
	if link.Crop == nil {
		t.Fatal("link.Crop is nil")
	}

	if link.Crop.Top != 0 {
		t.Errorf("link.Crop.Top = %d, want 0", link.Crop.Top)
	}
	if link.Crop.Left != 0 {
		t.Errorf("link.Crop.Left = %d, want 0", link.Crop.Left)
	}
	if link.Crop.Height != 100 {
		t.Errorf("link.Crop.Height = %d, want 100", link.Crop.Height)
	}
	if link.Crop.Width != 100 {
		t.Errorf("link.Crop.Width = %d, want 100", link.Crop.Width)
	}
}

// TestParseMediaLink_WithPartialCrop tests CROP with only some values specified
func TestParseMediaLink_WithPartialCrop(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @O1@ OBJE
1 FILE example.jpg
2 FORM image/jpeg
0 @I1@ INDI
1 NAME John /Doe/
1 OBJE @O1@
2 CROP
3 TOP 100
3 LEFT 100
2 TITL Title
0 TRLR`

	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	individual := doc.GetIndividual("@I1@")
	if individual == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}

	if len(individual.Media) != 1 {
		t.Fatalf("len(individual.Media) = %d, want 1", len(individual.Media))
	}

	link := individual.Media[0]
	if link.Crop == nil {
		t.Fatal("link.Crop is nil")
	}

	if link.Crop.Top != 100 {
		t.Errorf("link.Crop.Top = %d, want 100", link.Crop.Top)
	}
	if link.Crop.Left != 100 {
		t.Errorf("link.Crop.Left = %d, want 100", link.Crop.Left)
	}
	// Missing values should default to 0
	if link.Crop.Height != 0 {
		t.Errorf("link.Crop.Height = %d, want 0", link.Crop.Height)
	}
	if link.Crop.Width != 0 {
		t.Errorf("link.Crop.Width = %d, want 0", link.Crop.Width)
	}
}

// TestParseMediaLink_WithTitleOverride tests OBJE reference with TITL override
func TestParseMediaLink_WithTitleOverride(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @X1@ OBJE
1 FILE gifts.webm
2 FORM application/x-other
3 MEDI VIDEO
1 FILE cake.webm
2 FORM application/x-other
3 MEDI VIDEO
1 NOTE note in OBJE link
0 @2@ INDI
1 NAME John /Doe/
1 OBJE @X1@
2 TITL fifth birthday party
0 TRLR`

	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	individual := doc.GetIndividual("@2@")
	if individual == nil {
		t.Fatal("GetIndividual(@2@) returned nil")
	}

	if len(individual.Media) != 1 {
		t.Fatalf("len(individual.Media) = %d, want 1", len(individual.Media))
	}

	link := individual.Media[0]
	if link.MediaXRef != "@X1@" {
		t.Errorf("link.MediaXRef = %s, want @X1@", link.MediaXRef)
	}
	if link.Title != "fifth birthday party" {
		t.Errorf("link.Title = %s, want 'fifth birthday party'", link.Title)
	}
}

// TestParseMediaLink_Full tests OBJE reference with both CROP and TITL
func TestParseMediaLink_Full(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @O1@ OBJE
1 FILE example.jpg
2 FORM image/jpeg
0 @I1@ INDI
1 NAME John /Doe/
1 OBJE @O1@
2 CROP
3 TOP 50
3 LEFT 25
3 HEIGHT 200
3 WIDTH 150
2 TITL Cropped Portrait
0 TRLR`

	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	individual := doc.GetIndividual("@I1@")
	if individual == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}

	if len(individual.Media) != 1 {
		t.Fatalf("len(individual.Media) = %d, want 1", len(individual.Media))
	}

	link := individual.Media[0]
	if link.MediaXRef != "@O1@" {
		t.Errorf("link.MediaXRef = %s, want @O1@", link.MediaXRef)
	}
	if link.Title != "Cropped Portrait" {
		t.Errorf("link.Title = %s, want 'Cropped Portrait'", link.Title)
	}

	if link.Crop == nil {
		t.Fatal("link.Crop is nil")
	}
	if link.Crop.Top != 50 {
		t.Errorf("link.Crop.Top = %d, want 50", link.Crop.Top)
	}
	if link.Crop.Left != 25 {
		t.Errorf("link.Crop.Left = %d, want 25", link.Crop.Left)
	}
	if link.Crop.Height != 200 {
		t.Errorf("link.Crop.Height = %d, want 200", link.Crop.Height)
	}
	if link.Crop.Width != 150 {
		t.Errorf("link.Crop.Width = %d, want 150", link.Crop.Width)
	}
}

// TestSourceInlineRepositoryDecoding tests decoding of inline repository definitions
func TestSourceInlineRepositoryDecoding(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @S1@ SOUR
1 TITL Test Source
1 REPO
2 NAME State Archives
0 @S2@ SOUR
1 TITL Source with XRef
1 REPO @R1@
0 @S3@ SOUR
1 TITL Source no repo
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Test source with inline repository
	src1 := doc.GetSource("@S1@")
	if src1 == nil {
		t.Fatal("Source @S1@ not found")
	}
	if src1.Title != "Test Source" {
		t.Errorf("src1.Title = %s, want 'Test Source'", src1.Title)
	}
	if len(src1.RepositoryLinks) != 1 {
		t.Fatalf("len(src1.RepositoryLinks) = %d, want 1", len(src1.RepositoryLinks))
	}
	if src1.RepositoryLinks[0].XRef != "" {
		t.Errorf("src1.RepositoryLinks[0].XRef = %s, want empty", src1.RepositoryLinks[0].XRef)
	}
	if src1.RepositoryLinks[0].Inline == nil {
		t.Fatal("src1.RepositoryLinks[0].Inline is nil, want non-nil")
	}
	if src1.RepositoryLinks[0].Inline.Name != "State Archives" {
		t.Errorf("src1.RepositoryLinks[0].Inline.Name = %s, want 'State Archives'", src1.RepositoryLinks[0].Inline.Name)
	}

	// Test source with XRef repository
	src2 := doc.GetSource("@S2@")
	if src2 == nil {
		t.Fatal("Source @S2@ not found")
	}
	if len(src2.RepositoryLinks) != 1 {
		t.Fatalf("len(src2.RepositoryLinks) = %d, want 1", len(src2.RepositoryLinks))
	}
	if src2.RepositoryLinks[0].XRef != "@R1@" {
		t.Errorf("src2.RepositoryLinks[0].XRef = %s, want '@R1@'", src2.RepositoryLinks[0].XRef)
	}
	if src2.RepositoryLinks[0].Inline != nil {
		t.Errorf("src2.RepositoryLinks[0].Inline should be nil when XRef is present")
	}

	// Test source with no repository
	src3 := doc.GetSource("@S3@")
	if src3 == nil {
		t.Fatal("Source @S3@ not found")
	}
	if src3.RepositoryLinks != nil {
		t.Errorf("src3.RepositoryLinks = %+v, want nil", src3.RepositoryLinks)
	}
}

// TestSourceInlineRepositoryRoundtrip tests decoding and re-encoding preserves inline repository
func TestSourceInlineRepositoryRoundtrip(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @S1@ SOUR
1 TITL Census Records
1 REPO
2 NAME County Archives
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	src := doc.GetSource("@S1@")
	if src == nil {
		t.Fatal("Source not found")
	}
	if len(src.RepositoryLinks) != 1 || src.RepositoryLinks[0].Inline == nil {
		t.Fatal("RepositoryLinks[0].Inline is nil after decode")
	}
	if src.RepositoryLinks[0].Inline.Name != "County Archives" {
		t.Errorf("RepositoryLinks[0].Inline.Name = %s, want 'County Archives'", src.RepositoryLinks[0].Inline.Name)
	}
}

// TestSourceRepositoryLinkDecoding tests decoding of the structured REPO link
// carrying CALN (with MEDI) and NOTE subordinates (Issue #289).
func TestSourceRepositoryLinkDecoding(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @S1@ SOUR
1 TITL Census Record
1 REPO @R1@
2 CALN MS-1234
3 MEDI Manuscript
2 CALN Roll 42
2 NOTE Held in archives, advance booking required
0 TRLR
`
	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}

	src := doc.GetSource("@S1@")
	if src == nil {
		t.Fatal("Source @S1@ not found")
	}

	if len(src.RepositoryLinks) != 1 {
		t.Fatalf("len(src.RepositoryLinks) = %d, want 1", len(src.RepositoryLinks))
	}
	link := src.RepositoryLinks[0]
	if link.XRef != "@R1@" {
		t.Errorf("link.XRef = %q, want %q", link.XRef, "@R1@")
	}
	if link.Inline != nil {
		t.Errorf("link.Inline = %+v, want nil for XRef link", link.Inline)
	}
	wantCALN := []string{"MS-1234|Manuscript|", "Roll 42||"}
	if got := callNumberTriples(link.CallNumbers); !reflect.DeepEqual(got, wantCALN) {
		t.Errorf("link.CallNumbers = %q, want %q", got, wantCALN)
	}
	wantNotes := []string{"Held in archives, advance booking required"}
	if !reflect.DeepEqual(link.InlineNotes, wantNotes) {
		t.Errorf("link.InlineNotes = %v, want %v", link.InlineNotes, wantNotes)
	}

}

// TestSourceRepositoryLinkInlineDecoding tests the structured REPO link for an
// inline (by-name) repository with call-number metadata (Issue #289).
func TestSourceRepositoryLinkInlineDecoding(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @S1@ SOUR
1 TITL Parish Register
1 REPO
2 NAME State Archives
2 CALN PR-99
0 TRLR
`
	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}

	src := doc.GetSource("@S1@")
	if src == nil {
		t.Fatal("Source @S1@ not found")
	}
	if len(src.RepositoryLinks) != 1 {
		t.Fatalf("len(src.RepositoryLinks) = %d, want 1", len(src.RepositoryLinks))
	}
	link := src.RepositoryLinks[0]
	if link.XRef != "" {
		t.Errorf("link.XRef = %q, want empty", link.XRef)
	}
	if link.Inline == nil || link.Inline.Name != "State Archives" {
		t.Errorf("link.Inline = %+v, want Name 'State Archives'", link.Inline)
	}
	if got, want := callNumberTriples(link.CallNumbers), []string{"PR-99||"}; !reflect.DeepEqual(got, want) {
		t.Errorf("link.CallNumbers = %q, want %q", got, want)
	}

}

// TestSourceRepositoryLinkMalformedXRefAndName verifies that a REPO carrying
// both an XRef value and a stray NAME subordinate keeps the XRef canonical and
// does not populate the inline form, preserving the XRef/Inline mutual
// exclusion invariant.
func TestSourceRepositoryLinkMalformedXRefAndName(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @S1@ SOUR
1 TITL Parish Register
1 REPO @R1@
2 NAME Stray Name
0 TRLR
`
	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	src := doc.GetSource("@S1@")
	if src == nil {
		t.Fatal("Source @S1@ not found")
	}
	if len(src.RepositoryLinks) != 1 {
		t.Fatalf("len(src.RepositoryLinks) = %d, want 1", len(src.RepositoryLinks))
	}
	link := src.RepositoryLinks[0]
	if link.XRef != "@R1@" {
		t.Errorf("link.XRef = %q, want %q", link.XRef, "@R1@")
	}
	if link.Inline != nil {
		t.Errorf("link.Inline = %+v, want nil (XRef is canonical)", link.Inline)
	}
}

// TestSourceRepositoryLinkDuplicateCALN verifies that duplicate CALN strings
// with differing MEDI subordinates keep their own CALN/MEDI pairing (#553).
// v2 keyed MEDI by the CALN text, so the later MEDI overwrote the earlier.
func TestSourceRepositoryLinkDuplicateCALN(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @S1@ SOUR
1 TITL Parish Register
1 REPO @R1@
2 CALN Box 1
3 MEDI Manuscript
2 CALN Box 1
3 MEDI Photo
0 TRLR
`
	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	link := doc.GetSource("@S1@").RepositoryLinks[0]
	want := []string{"Box 1|Manuscript|", "Box 1|Photo|"}
	if got := callNumberTriples(link.CallNumbers); !reflect.DeepEqual(got, want) {
		t.Errorf("link.CallNumbers = %q, want %q", got, want)
	}
}

// TestFamilySearchIDParsing tests parsing of the _FSFTID tag (FamilySearch Family Tree ID).
// This is a vendor extension from FamilySearch.org.
// Ref: Issue #80
func TestFamilySearchIDParsing(t *testing.T) {
	gedcom := `0 HEAD
1 SOUR FamilySearch
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 _FSFTID KWCJ-QN7
0 @I2@ INDI
1 NAME Jane /Smith/
1 _FSFTID ABCD-123
0 @I3@ INDI
1 NAME Bob /Jones/
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Test individual with _FSFTID
	indi1 := doc.GetIndividual("@I1@")
	if indi1 == nil {
		t.Fatal("Individual @I1@ not found")
	}
	if indi1.FamilySearchID != "KWCJ-QN7" {
		t.Errorf("indi1.FamilySearchID = %s, want 'KWCJ-QN7'", indi1.FamilySearchID)
	}

	// Test another individual with different _FSFTID
	indi2 := doc.GetIndividual("@I2@")
	if indi2 == nil {
		t.Fatal("Individual @I2@ not found")
	}
	if indi2.FamilySearchID != "ABCD-123" {
		t.Errorf("indi2.FamilySearchID = %s, want 'ABCD-123'", indi2.FamilySearchID)
	}

	// Test individual without _FSFTID
	indi3 := doc.GetIndividual("@I3@")
	if indi3 == nil {
		t.Fatal("Individual @I3@ not found")
	}
	if indi3.FamilySearchID != "" {
		t.Errorf("indi3.FamilySearchID = %s, want empty", indi3.FamilySearchID)
	}
}

// TestFamilySearchIDEscapedValue verifies that a _FSFTID whose on-disk value is
// escaped (leading "@@", as emitted by the EXID->_FSFTID downgrade for a
// pointer-shaped id) is unescaped back into Individual.FamilySearchID, while the
// raw tag retains the escaped form. Ref: issue #346.
func TestFamilySearchIDEscapedValue(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 _FSFTID @@I2@
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}
	if indi.FamilySearchID != "@I2@" {
		t.Errorf("FamilySearchID = %q, want %q (unescaped)", indi.FamilySearchID, "@I2@")
	}
	// The raw tag must keep the escaped form so re-encoding stays spec-safe.
	var raw string
	for _, tag := range indi.Tags {
		if tag.Tag == "_FSFTID" {
			raw = tag.Value
		}
	}
	if raw != "@@I2@" {
		t.Errorf("raw _FSFTID tag value = %q, want %q (escaped)", raw, "@@I2@")
	}
}

// TestFamilySearchIDWithFile tests parsing _FSFTID from a GEDCOM file.
func TestFamilySearchIDWithFile(t *testing.T) {
	f, err := os.Open("../testdata/edge-cases/familysearch-extensions.ged")
	if err != nil {
		t.Skip("Test file not available: ", err)
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}
	if indi.FamilySearchID != "KWCJ-QN7" {
		t.Errorf("FamilySearchID = %s, want 'KWCJ-QN7'", indi.FamilySearchID)
	}
}

// === GEDCOM 7.0 ASSO/PHRASE Tests ===
// These tests validate parsing of GEDCOM 7.0 association features including
// PHRASE subordinates for human-readable descriptions and SOUR citations.
// Ref: Issues #40, #39

// TestParseAssociationWithPhrase tests parsing ASSO with PHRASE subordinate.
func TestParseAssociationWithPhrase(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 ASSO @I2@
2 PHRASE Godparent at baptism
2 ROLE GODP
0 @I2@ INDI
1 NAME Jane /Smith/
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	if len(indi.Associations) != 1 {
		t.Fatalf("len(Associations) = %d, want 1", len(indi.Associations))
	}

	assoc := indi.Associations[0]
	if assoc.IndividualXRef != "@I2@" {
		t.Errorf("IndividualXRef = %s, want @I2@", assoc.IndividualXRef)
	}
	if assoc.Phrase != "Godparent at baptism" {
		t.Errorf("Phrase = %s, want 'Godparent at baptism'", assoc.Phrase)
	}
	if assoc.Role != "GODP" {
		t.Errorf("Role = %s, want GODP", assoc.Role)
	}
}

// TestParseAssociationWithSourceCitation tests parsing ASSO with SOUR subordinate.
func TestParseAssociationWithSourceCitation(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 ASSO @I2@
2 ROLE WITN
2 SOUR @S1@
3 PAGE Page 123
0 @I2@ INDI
1 NAME Bob /Witness/
0 @S1@ SOUR
1 TITL Baptism Registry
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	if len(indi.Associations) != 1 {
		t.Fatalf("len(Associations) = %d, want 1", len(indi.Associations))
	}

	assoc := indi.Associations[0]
	if assoc.IndividualXRef != "@I2@" {
		t.Errorf("IndividualXRef = %s, want @I2@", assoc.IndividualXRef)
	}
	if assoc.Role != "WITN" {
		t.Errorf("Role = %s, want WITN", assoc.Role)
	}
	if len(assoc.SourceCitations) != 1 {
		t.Fatalf("len(SourceCitations) = %d, want 1", len(assoc.SourceCitations))
	}
	cite := assoc.SourceCitations[0]
	if cite.SourceXRef != "@S1@" {
		t.Errorf("SourceXRef = %s, want @S1@", cite.SourceXRef)
	}
	if cite.Page != "Page 123" {
		t.Errorf("Page = %s, want 'Page 123'", cite.Page)
	}
}

// TestParseAssociationWithPhraseAndSource tests ASSO with both PHRASE and SOUR.
func TestParseAssociationWithPhraseAndSource(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 ASSO @I3@
2 PHRASE Association text
2 ROLE OTHER
2 NOTE Note text
2 SOUR @S1@
3 PAGE 1
2 SOUR @S2@
3 PAGE 2
0 @I3@ INDI
1 NAME Associated /Person/
0 @S1@ SOUR
1 TITL Source 1
0 @S2@ SOUR
1 TITL Source 2
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	if len(indi.Associations) != 1 {
		t.Fatalf("len(Associations) = %d, want 1", len(indi.Associations))
	}

	assoc := indi.Associations[0]
	if assoc.IndividualXRef != "@I3@" {
		t.Errorf("IndividualXRef = %s, want @I3@", assoc.IndividualXRef)
	}
	if assoc.Phrase != "Association text" {
		t.Errorf("Phrase = %s, want 'Association text'", assoc.Phrase)
	}
	if assoc.Role != "OTHER" {
		t.Errorf("Role = %s, want OTHER", assoc.Role)
	}
	if len(assoc.InlineNotes) != 1 || assoc.InlineNotes[0] != "Note text" {
		t.Errorf("InlineNotes = %v, want ['Note text']", assoc.InlineNotes)
	}
	if len(assoc.SourceCitations) != 2 {
		t.Fatalf("len(SourceCitations) = %d, want 2", len(assoc.SourceCitations))
	}
	if assoc.SourceCitations[0].SourceXRef != "@S1@" {
		t.Errorf("SourceCitations[0].SourceXRef = %s, want @S1@", assoc.SourceCitations[0].SourceXRef)
	}
	if assoc.SourceCitations[0].Page != "1" {
		t.Errorf("SourceCitations[0].Page = %s, want 1", assoc.SourceCitations[0].Page)
	}
	if assoc.SourceCitations[1].SourceXRef != "@S2@" {
		t.Errorf("SourceCitations[1].SourceXRef = %s, want @S2@", assoc.SourceCitations[1].SourceXRef)
	}
}

// TestParseAssociationBackwardCompatibility tests ASSO without PHRASE (GEDCOM 5.5.1 style).
func TestParseAssociationBackwardCompatibility(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
1 ASSO @I2@
2 RELA GODP
0 @I2@ INDI
1 NAME Old /Style/
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	if len(indi.Associations) != 1 {
		t.Fatalf("len(Associations) = %d, want 1", len(indi.Associations))
	}

	assoc := indi.Associations[0]
	if assoc.IndividualXRef != "@I2@" {
		t.Errorf("IndividualXRef = %s, want @I2@", assoc.IndividualXRef)
	}
	if assoc.Role != "GODP" {
		t.Errorf("Role = %s, want GODP (from RELA tag)", assoc.Role)
	}
	if assoc.Phrase != "" {
		t.Errorf("Phrase = %s, want empty (5.5.1 style)", assoc.Phrase)
	}
}

// === GEDCOM 7.0 NAME TRAN (Transliteration) Tests ===
// These tests validate parsing of GEDCOM 7.0 name transliteration features.
// Ref: Issue #39

// TestParsePersonalNameWithSingleTran tests NAME with a single TRAN subordinate.
func TestParsePersonalNameWithSingleTran(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
2 GIVN John
2 SURN Doe
2 TRAN John /Doe/
3 LANG en-GB
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	if len(indi.Names) != 1 {
		t.Fatalf("len(Names) = %d, want 1", len(indi.Names))
	}

	name := indi.Names[0]
	if len(name.Transliterations) != 1 {
		t.Fatalf("len(Transliterations) = %d, want 1", len(name.Transliterations))
	}

	tran := name.Transliterations[0]
	if tran.Value != "John /Doe/" {
		t.Errorf("Transliteration.Value = %s, want 'John /Doe/'", tran.Value)
	}
	if tran.Language != "en-GB" {
		t.Errorf("Transliteration.Language = %s, want 'en-GB'", tran.Language)
	}
}

// TestParsePersonalNameWithMultipleTran tests NAME with multiple TRAN subordinates.
func TestParsePersonalNameWithMultipleTran(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME Lt. Cmndr. Joseph "John" /de Allen/ jr.
2 NPFX Lt. Cmndr.
2 GIVN Joseph
2 NICK John
2 SPFX de
2 SURN Allen
2 NSFX jr.
2 TRAN npfx John /spfx Doe/ nsfx
3 LANG en-GB
3 NPFX npfx
3 GIVN John
3 NICK John
3 SPFX spfx
3 SURN Doe
3 NSFX nsfx
2 TRAN John /Doe/
3 LANG en-CA
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	if len(indi.Names) != 1 {
		t.Fatalf("len(Names) = %d, want 1", len(indi.Names))
	}

	name := indi.Names[0]
	if len(name.Transliterations) != 2 {
		t.Fatalf("len(Transliterations) = %d, want 2", len(name.Transliterations))
	}

	// First transliteration with all components
	tran1 := name.Transliterations[0]
	if tran1.Value != "npfx John /spfx Doe/ nsfx" {
		t.Errorf("Transliteration[0].Value = %s, want 'npfx John /spfx Doe/ nsfx'", tran1.Value)
	}
	if tran1.Language != "en-GB" {
		t.Errorf("Transliteration[0].Language = %s, want 'en-GB'", tran1.Language)
	}
	if tran1.Prefix != "npfx" {
		t.Errorf("Transliteration[0].Prefix = %s, want 'npfx'", tran1.Prefix)
	}
	if tran1.Given != "John" {
		t.Errorf("Transliteration[0].Given = %s, want 'John'", tran1.Given)
	}
	if tran1.Nickname != "John" {
		t.Errorf("Transliteration[0].Nickname = %s, want 'John'", tran1.Nickname)
	}
	if tran1.SurnamePrefix != "spfx" {
		t.Errorf("Transliteration[0].SurnamePrefix = %s, want 'spfx'", tran1.SurnamePrefix)
	}
	if tran1.Surname != "Doe" {
		t.Errorf("Transliteration[0].Surname = %s, want 'Doe'", tran1.Surname)
	}
	if tran1.Suffix != "nsfx" {
		t.Errorf("Transliteration[0].Suffix = %s, want 'nsfx'", tran1.Suffix)
	}

	// Second transliteration with minimal components
	tran2 := name.Transliterations[1]
	if tran2.Value != "John /Doe/" {
		t.Errorf("Transliteration[1].Value = %s, want 'John /Doe/'", tran2.Value)
	}
	if tran2.Language != "en-CA" {
		t.Errorf("Transliteration[1].Language = %s, want 'en-CA'", tran2.Language)
	}
}

// TestParsePersonalNameWithTranFromMaximal70 tests NAME TRAN parsing from maximal70.ged.
func TestParsePersonalNameWithTranFromMaximal70(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	if len(indi.Names) < 1 {
		t.Fatal("No names found")
	}

	name := indi.Names[0]
	if len(name.Transliterations) != 2 {
		t.Fatalf("len(Transliterations) = %d, want 2", len(name.Transliterations))
	}

	// First TRAN: en-GB with all components
	tran1 := name.Transliterations[0]
	if tran1.Language != "en-GB" {
		t.Errorf("Transliteration[0].Language = %s, want 'en-GB'", tran1.Language)
	}
	if tran1.Given != "John" {
		t.Errorf("Transliteration[0].Given = %s, want 'John'", tran1.Given)
	}
	if tran1.Surname != "Doe" {
		t.Errorf("Transliteration[0].Surname = %s, want 'Doe'", tran1.Surname)
	}

	// Second TRAN: en-CA
	tran2 := name.Transliterations[1]
	if tran2.Language != "en-CA" {
		t.Errorf("Transliteration[1].Language = %s, want 'en-CA'", tran2.Language)
	}
}

// TestParseNameWithoutTran tests NAME parsing backward compatibility (no TRAN).
func TestParseNameWithoutTran(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Doe/
2 GIVN John
2 SURN Doe
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	if len(indi.Names) != 1 {
		t.Fatalf("len(Names) = %d, want 1", len(indi.Names))
	}

	name := indi.Names[0]
	if len(name.Transliterations) != 0 {
		t.Errorf("len(Transliterations) = %d, want 0 (no TRAN in 5.5.1)", len(name.Transliterations))
	}
	if name.Given != "John" {
		t.Errorf("Given = %s, want 'John'", name.Given)
	}
	if name.Surname != "Doe" {
		t.Errorf("Surname = %s, want 'Doe'", name.Surname)
	}
}

// TestMaximal70AssociationsFromFile tests parsing associations from maximal70.ged.
func TestMaximal70AssociationsFromFile(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Check individual @I1@ associations (has PHRASE in maximal70.ged)
	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	// Find association with PHRASE
	foundPhraseAssoc := false
	for _, assoc := range indi.Associations {
		if assoc.Phrase != "" {
			foundPhraseAssoc = true
			if assoc.Phrase != "Mr Stockdale" {
				t.Errorf("Phrase = %s, want 'Mr Stockdale'", assoc.Phrase)
			}
			break
		}
	}
	if !foundPhraseAssoc {
		t.Error("No association with PHRASE found in @I1@")
	}

	// Note: Family associations are not currently implemented in the Family type.
	// This test only checks Individual associations.
}

// TestSharedNoteParsing tests parsing of GEDCOM 7.0 SNOTE records.
func TestSharedNoteParsing(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE A simple shared note
0 @SN2@ SNOTE A shared note with metadata
1 MIME text/plain
1 LANG en
0 @SN3@ SNOTE A shared note with translation
1 LANG en
1 TRAN Eine geteilte Notiz
2 LANG de
2 MIME text/plain
0 @SN4@ SNOTE A shared note with source
1 SOUR @S1@
2 PAGE Page 42
1 CHAN
2 DATE 25 MAY 2021
0 @SN5@ SNOTE A shared note with external ID
1 EXID ABC123
2 TYPE https://example.org/id-type
0 @S1@ SOUR Test Source
1 TITL A Test Source
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	// Test SharedNotes() method
	notes := doc.SharedNotes()
	if len(notes) != 5 {
		t.Fatalf("len(SharedNotes()) = %d, want 5", len(notes))
	}

	// Test simple note
	sn1 := doc.GetSharedNote("@SN1@")
	if sn1 == nil {
		t.Fatal("GetSharedNote(@SN1@) returned nil")
	}
	if sn1.XRef != "@SN1@" {
		t.Errorf("sn1.XRef = %s, want @SN1@", sn1.XRef)
	}
	if sn1.Text != "A simple shared note" {
		t.Errorf("sn1.Text = %s, want 'A simple shared note'", sn1.Text)
	}

	// Test note with metadata
	sn2 := doc.GetSharedNote("@SN2@")
	if sn2 == nil {
		t.Fatal("GetSharedNote(@SN2@) returned nil")
	}
	if sn2.MIME != "text/plain" {
		t.Errorf("sn2.MIME = %s, want 'text/plain'", sn2.MIME)
	}
	if sn2.Language != "en" {
		t.Errorf("sn2.Language = %s, want 'en'", sn2.Language)
	}

	// Test note with translation
	sn3 := doc.GetSharedNote("@SN3@")
	if sn3 == nil {
		t.Fatal("GetSharedNote(@SN3@) returned nil")
	}
	if len(sn3.Translations) != 1 {
		t.Fatalf("len(sn3.Translations) = %d, want 1", len(sn3.Translations))
	}
	tran := sn3.Translations[0]
	if tran.Value != "Eine geteilte Notiz" {
		t.Errorf("tran.Value = %s, want 'Eine geteilte Notiz'", tran.Value)
	}
	if tran.Language != "de" {
		t.Errorf("tran.Language = %s, want 'de'", tran.Language)
	}
	if tran.MIME != "text/plain" {
		t.Errorf("tran.MIME = %s, want 'text/plain'", tran.MIME)
	}

	// Test note with source citation and change date
	sn4 := doc.GetSharedNote("@SN4@")
	if sn4 == nil {
		t.Fatal("GetSharedNote(@SN4@) returned nil")
	}
	if len(sn4.SourceCitations) != 1 {
		t.Fatalf("len(sn4.SourceCitations) = %d, want 1", len(sn4.SourceCitations))
	}
	if sn4.SourceCitations[0].SourceXRef != "@S1@" {
		t.Errorf("SourceCitation.SourceXRef = %s, want '@S1@'", sn4.SourceCitations[0].SourceXRef)
	}
	if sn4.SourceCitations[0].Page != "Page 42" {
		t.Errorf("SourceCitation.Page = %s, want 'Page 42'", sn4.SourceCitations[0].Page)
	}
	if sn4.ChangeDate == nil {
		t.Fatal("sn4.ChangeDate is nil")
	}
	if sn4.ChangeDate.Date != "25 MAY 2021" {
		t.Errorf("sn4.ChangeDate.Date = %s, want '25 MAY 2021'", sn4.ChangeDate.Date)
	}

	// Test note with external ID
	sn5 := doc.GetSharedNote("@SN5@")
	if sn5 == nil {
		t.Fatal("GetSharedNote(@SN5@) returned nil")
	}
	if len(sn5.ExternalIDs) != 1 {
		t.Fatalf("len(sn5.ExternalIDs) = %d, want 1", len(sn5.ExternalIDs))
	}
	if sn5.ExternalIDs[0].Value != "ABC123" {
		t.Errorf("ExternalID.Value = %s, want 'ABC123'", sn5.ExternalIDs[0].Value)
	}
	if sn5.ExternalIDs[0].Type != "https://example.org/id-type" {
		t.Errorf("ExternalID.Type = %s, want 'https://example.org/id-type'", sn5.ExternalIDs[0].Type)
	}
}

// TestSharedNoteMultiLineText verifies that CONT continuation lines are folded
// back into SharedNote.Text on decode (issue #329). GEDCOM 7.0 uses CONT only,
// but a stray CONC (invalid in 7.0) must still fold in rather than be dropped.
func TestSharedNoteMultiLineText(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE Line1
1 CONT Line2
1 CONT Line3
0 @SN2@ SNOTE Only line
1 MIME text/plain
0 @SN3@ SNOTE First
1 CONC Second
1 CONT Third
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	sn1 := doc.GetSharedNote("@SN1@")
	if sn1 == nil {
		t.Fatal("GetSharedNote(@SN1@) returned nil")
	}
	if want := "Line1\nLine2\nLine3"; sn1.Text != want {
		t.Errorf("sn1.Text = %q, want %q", sn1.Text, want)
	}

	// A single-line SNOTE (no CONT) must be unaffected by the fold logic.
	sn2 := doc.GetSharedNote("@SN2@")
	if sn2 == nil {
		t.Fatal("GetSharedNote(@SN2@) returned nil")
	}
	if want := "Only line"; sn2.Text != want {
		t.Errorf("sn2.Text = %q, want %q", sn2.Text, want)
	}

	// CONC concatenates without a newline; a following CONT still adds one.
	sn3 := doc.GetSharedNote("@SN3@")
	if sn3 == nil {
		t.Fatal("GetSharedNote(@SN3@) returned nil")
	}
	if want := "FirstSecond\nThird"; sn3.Text != want {
		t.Errorf("sn3.Text = %q, want %q", sn3.Text, want)
	}
}

// TestSharedNoteMultiLineTranslation verifies CONT/CONC lines subordinate to a
// TRAN fold into the translation Value, symmetric with the primary-text fold
// (issue #339). Before the fix, a multi-line translation truncated to its first
// line.
func TestSharedNoteMultiLineTranslation(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @N1@ SNOTE Primary line one.
1 CONT Primary line two.
1 MIME text/html
1 LANG en
1 TRAN Translation line one.
2 CONT Translation line two.
2 LANG es
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatal(err)
	}

	sn := doc.GetSharedNote("@N1@")
	if sn == nil {
		t.Fatal("GetSharedNote(@N1@) returned nil")
	}

	// Primary text still folds (regression guard for #329).
	if want := "Primary line one.\nPrimary line two."; sn.Text != want {
		t.Errorf("sn.Text = %q, want %q", sn.Text, want)
	}

	if len(sn.Translations) != 1 {
		t.Fatalf("len(Translations) = %d, want 1", len(sn.Translations))
	}
	tran := sn.Translations[0]
	if want := "Translation line one.\nTranslation line two."; tran.Value != want {
		t.Errorf("tran.Value = %q, want %q", tran.Value, want)
	}
	if tran.Language != "es" {
		t.Errorf("tran.Language = %q, want %q", tran.Language, "es")
	}
}

// TestSharedNoteParsingFromFile tests parsing SNOTE records from notes-1.ged.
func TestSharedNoteParsingFromFile(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/familysearch-examples/notes-1.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/gedcom-7.0/familysearch-examples/notes-1.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatal(err)
	}

	// The file has 3 SNOTE records: @3@, @4@, @5@
	notes := doc.SharedNotes()
	if len(notes) != 3 {
		t.Fatalf("len(SharedNotes()) = %d, want 3", len(notes))
	}

	// Test @3@ - single-use note with CHAN
	sn3 := doc.GetSharedNote("@3@")
	if sn3 == nil {
		t.Fatal("GetSharedNote(@3@) returned nil")
	}
	if sn3.Text != "A single-use note record" {
		t.Errorf("@3@ Text = %q, want 'A single-use note record'", sn3.Text)
	}
	if sn3.ChangeDate == nil {
		t.Error("@3@ ChangeDate is nil")
	} else if sn3.ChangeDate.Date != "25 MAY 2021" {
		t.Errorf("@3@ ChangeDate.Date = %s, want '25 MAY 2021'", sn3.ChangeDate.Date)
	}

	// Test @4@ - dual-use note with CHAN
	sn4 := doc.GetSharedNote("@4@")
	if sn4 == nil {
		t.Fatal("GetSharedNote(@4@) returned nil")
	}
	if sn4.Text != "A dual-use note record" {
		t.Errorf("@4@ Text = %q, want 'A dual-use note record'", sn4.Text)
	}

	// Test @5@ - cyclic note with SOUR reference
	sn5 := doc.GetSharedNote("@5@")
	if sn5 == nil {
		t.Fatal("GetSharedNote(@5@) returned nil")
	}
	if sn5.Text != "A cyclic note record" {
		t.Errorf("@5@ Text = %q, want 'A cyclic note record'", sn5.Text)
	}
	if len(sn5.SourceCitations) != 1 {
		t.Errorf("len(@5@ SourceCitations) = %d, want 1", len(sn5.SourceCitations))
	} else if sn5.SourceCitations[0].SourceXRef != "@2@" {
		t.Errorf("@5@ SourceCitation.SourceXRef = %s, want '@2@'", sn5.SourceCitations[0].SourceXRef)
	}
}

// TestSharedNoteEdgeCases tests edge cases for SharedNote parsing.
func TestSharedNoteEdgeCases(t *testing.T) {
	t.Run("empty SNOTE text", func(t *testing.T) {
		gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE
1 LANG en
0 TRLR
`
		doc, err := Decode(strings.NewReader(gedcom))
		if err != nil {
			t.Fatal(err)
		}

		sn := doc.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("GetSharedNote(@SN1@) returned nil")
		}
		if sn.Text != "" {
			t.Errorf("sn.Text = %q, want empty string", sn.Text)
		}
		if sn.Language != "en" {
			t.Errorf("sn.Language = %q, want 'en'", sn.Language)
		}
	})

	t.Run("multiple translations", func(t *testing.T) {
		gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE Hello World
1 LANG en
1 TRAN Hola Mundo
2 LANG es
1 TRAN Bonjour le Monde
2 LANG fr
1 TRAN Hallo Welt
2 LANG de
2 MIME text/plain
0 TRLR
`
		doc, err := Decode(strings.NewReader(gedcom))
		if err != nil {
			t.Fatal(err)
		}

		sn := doc.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("GetSharedNote(@SN1@) returned nil")
		}
		if len(sn.Translations) != 3 {
			t.Fatalf("len(Translations) = %d, want 3", len(sn.Translations))
		}

		// Check Spanish translation
		if sn.Translations[0].Value != "Hola Mundo" {
			t.Errorf("Translation[0].Value = %q, want 'Hola Mundo'", sn.Translations[0].Value)
		}
		if sn.Translations[0].Language != "es" {
			t.Errorf("Translation[0].Language = %q, want 'es'", sn.Translations[0].Language)
		}

		// Check French translation
		if sn.Translations[1].Value != "Bonjour le Monde" {
			t.Errorf("Translation[1].Value = %q, want 'Bonjour le Monde'", sn.Translations[1].Value)
		}
		if sn.Translations[1].Language != "fr" {
			t.Errorf("Translation[1].Language = %q, want 'fr'", sn.Translations[1].Language)
		}

		// Check German translation with MIME
		if sn.Translations[2].Value != "Hallo Welt" {
			t.Errorf("Translation[2].Value = %q, want 'Hallo Welt'", sn.Translations[2].Value)
		}
		if sn.Translations[2].Language != "de" {
			t.Errorf("Translation[2].Language = %q, want 'de'", sn.Translations[2].Language)
		}
		if sn.Translations[2].MIME != "text/plain" {
			t.Errorf("Translation[2].MIME = %q, want 'text/plain'", sn.Translations[2].MIME)
		}
	})

	t.Run("custom tags preserved", func(t *testing.T) {
		gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE A note with custom data
1 _CUSTOM custom value
1 _PRIORITY high
0 TRLR
`
		doc, err := Decode(strings.NewReader(gedcom))
		if err != nil {
			t.Fatal(err)
		}

		sn := doc.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("GetSharedNote(@SN1@) returned nil")
		}
		if sn.Text != "A note with custom data" {
			t.Errorf("sn.Text = %q, want 'A note with custom data'", sn.Text)
		}
		// Custom tags should be preserved in Tags slice
		if len(sn.Tags) < 2 {
			t.Errorf("len(sn.Tags) = %d, want at least 2 (for custom tags)", len(sn.Tags))
		}
	})

	t.Run("GetSharedNote returns nil for non-existent XRef", func(t *testing.T) {
		gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE Test note
0 TRLR
`
		doc, err := Decode(strings.NewReader(gedcom))
		if err != nil {
			t.Fatal(err)
		}

		sn := doc.GetSharedNote("@NONEXISTENT@")
		if sn != nil {
			t.Errorf("GetSharedNote(@NONEXISTENT@) = %v, want nil", sn)
		}
	})

	t.Run("GetSharedNote returns nil for wrong record type", func(t *testing.T) {
		gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Smith/
0 TRLR
`
		doc, err := Decode(strings.NewReader(gedcom))
		if err != nil {
			t.Fatal(err)
		}

		// @I1@ is an INDI, not an SNOTE
		sn := doc.GetSharedNote("@I1@")
		if sn != nil {
			t.Errorf("GetSharedNote(@I1@) = %v, want nil for INDI record", sn)
		}
	})

	t.Run("SharedNotes returns empty slice when none exist", func(t *testing.T) {
		gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Smith/
0 TRLR
`
		doc, err := Decode(strings.NewReader(gedcom))
		if err != nil {
			t.Fatal(err)
		}

		notes := doc.SharedNotes()
		if len(notes) != 0 {
			t.Errorf("len(SharedNotes()) = %d, want 0", len(notes))
		}
	})

	t.Run("SNOTE with text/html MIME type", func(t *testing.T) {
		gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE <p>This is <b>HTML</b> content</p>
1 MIME text/html
1 LANG en
0 TRLR
`
		doc, err := Decode(strings.NewReader(gedcom))
		if err != nil {
			t.Fatal(err)
		}

		sn := doc.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("GetSharedNote(@SN1@) returned nil")
		}
		if sn.MIME != "text/html" {
			t.Errorf("sn.MIME = %q, want 'text/html'", sn.MIME)
		}
		if sn.Text != "<p>This is <b>HTML</b> content</p>" {
			t.Errorf("sn.Text = %q, want '<p>This is <b>HTML</b> content</p>'", sn.Text)
		}
	})

	t.Run("SNOTE with BCP 47 language tag", func(t *testing.T) {
		gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE Chinese simplified text
1 LANG zh-Hans
0 @SN2@ SNOTE Chinese traditional text
1 LANG zh-Hant
0 TRLR
`
		doc, err := Decode(strings.NewReader(gedcom))
		if err != nil {
			t.Fatal(err)
		}

		sn1 := doc.GetSharedNote("@SN1@")
		if sn1 == nil {
			t.Fatal("GetSharedNote(@SN1@) returned nil")
		}
		if sn1.Language != "zh-Hans" {
			t.Errorf("sn1.Language = %q, want 'zh-Hans'", sn1.Language)
		}

		sn2 := doc.GetSharedNote("@SN2@")
		if sn2 == nil {
			t.Fatal("GetSharedNote(@SN2@) returned nil")
		}
		if sn2.Language != "zh-Hant" {
			t.Errorf("sn2.Language = %q, want 'zh-Hant'", sn2.Language)
		}
	})

	t.Run("SNOTE with multiple external IDs", func(t *testing.T) {
		gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE Note with multiple IDs
1 EXID FS-123
2 TYPE http://www.familysearch.org/ark
1 EXID ANC-456
2 TYPE http://www.ancestry.com/id
0 TRLR
`
		doc, err := Decode(strings.NewReader(gedcom))
		if err != nil {
			t.Fatal(err)
		}

		sn := doc.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("GetSharedNote(@SN1@) returned nil")
		}
		if len(sn.ExternalIDs) != 2 {
			t.Fatalf("len(ExternalIDs) = %d, want 2", len(sn.ExternalIDs))
		}
		if sn.ExternalIDs[0].Value != "FS-123" {
			t.Errorf("ExternalIDs[0].Value = %q, want 'FS-123'", sn.ExternalIDs[0].Value)
		}
		if sn.ExternalIDs[1].Value != "ANC-456" {
			t.Errorf("ExternalIDs[1].Value = %q, want 'ANC-456'", sn.ExternalIDs[1].Value)
		}
	})

	t.Run("SNOTE with multiple source citations", func(t *testing.T) {
		gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE Note with multiple sources
1 SOUR @S1@
2 PAGE p. 10
1 SOUR @S2@
2 PAGE p. 20
0 @S1@ SOUR First Source
0 @S2@ SOUR Second Source
0 TRLR
`
		doc, err := Decode(strings.NewReader(gedcom))
		if err != nil {
			t.Fatal(err)
		}

		sn := doc.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("GetSharedNote(@SN1@) returned nil")
		}
		if len(sn.SourceCitations) != 2 {
			t.Fatalf("len(SourceCitations) = %d, want 2", len(sn.SourceCitations))
		}
		if sn.SourceCitations[0].SourceXRef != "@S1@" {
			t.Errorf("SourceCitations[0].SourceXRef = %q, want '@S1@'", sn.SourceCitations[0].SourceXRef)
		}
		if sn.SourceCitations[1].SourceXRef != "@S2@" {
			t.Errorf("SourceCitations[1].SourceXRef = %q, want '@S2@'", sn.SourceCitations[1].SourceXRef)
		}
	})
}

// TestNOTagIndividual tests parsing of NO (negative assertion) tags on individuals.
// GEDCOM 7.0 NO tag indicates an event did NOT occur.
// Ref: Issue #121
func TestNOTagIndividual(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 NO MARR
2 DATE FROM 1800 TO 1850
1 NO DEAT
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}
	if len(indi.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(indi.Events))
	}

	// First NO assertion: never married
	marrEvent := indi.Events[0]
	if marrEvent.Type != "MARR" {
		t.Errorf("Events[0].Type = %s, want MARR", marrEvent.Type)
	}
	if !marrEvent.IsNegative {
		t.Error("Events[0].IsNegative should be true")
	}
	if marrEvent.Date != "FROM 1800 TO 1850" {
		t.Errorf("Events[0].Date = %q, want 'FROM 1800 TO 1850'", marrEvent.Date)
	}

	// Second NO assertion: no death record
	deatEvent := indi.Events[1]
	if deatEvent.Type != "DEAT" {
		t.Errorf("Events[1].Type = %s, want DEAT", deatEvent.Type)
	}
	if !deatEvent.IsNegative {
		t.Error("Events[1].IsNegative should be true")
	}
}

// TestNOTagFamily tests parsing of NO (negative assertion) tags on families.
// Ref: Issue #121
func TestNOTagFamily(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 NO DIV
1 NO ANUL
0 @I1@ INDI
1 NAME John /Doe/
0 @I2@ INDI
1 NAME Jane /Smith/
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	fam := doc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("GetFamily(@F1@) returned nil")
	}
	if len(fam.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(fam.Events))
	}

	// First NO assertion: no divorce
	divEvent := fam.Events[0]
	if divEvent.Type != "DIV" {
		t.Errorf("Events[0].Type = %s, want DIV", divEvent.Type)
	}
	if !divEvent.IsNegative {
		t.Error("Events[0].IsNegative should be true")
	}

	// Second NO assertion: no annulment
	anulEvent := fam.Events[1]
	if anulEvent.Type != "ANUL" {
		t.Errorf("Events[1].Type = %s, want ANUL", anulEvent.Type)
	}
	if !anulEvent.IsNegative {
		t.Error("Events[1].IsNegative should be true")
	}
}

// TestNOTagWithSubordinates tests parsing of NO tags with subordinate structures.
// Ref: Issue #121
func TestNOTagWithSubordinates(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 NO NATU
2 DATE FROM 1700 TO 1800
3 PHRASE No date phrase
2 NOTE Note text about naturalization
2 SOUR @S1@
3 PAGE p. 42
0 @S1@ SOUR
1 TITL Test Source
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}
	if len(indi.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(indi.Events))
	}

	event := indi.Events[0]
	if event.Type != "NATU" {
		t.Errorf("Event.Type = %s, want NATU", event.Type)
	}
	if !event.IsNegative {
		t.Error("Event.IsNegative should be true")
	}
	if event.Date != "FROM 1700 TO 1800" {
		t.Errorf("Event.Date = %q, want 'FROM 1700 TO 1800'", event.Date)
	}

	// Check subordinates
	if len(event.InlineNotes) != 1 {
		t.Fatalf("len(InlineNotes) = %d, want 1", len(event.InlineNotes))
	}
	if event.InlineNotes[0] != "Note text about naturalization" {
		t.Errorf("InlineNotes[0] = %q, want 'Note text about naturalization'", event.InlineNotes[0])
	}

	if len(event.SourceCitations) != 1 {
		t.Fatalf("len(SourceCitations) = %d, want 1", len(event.SourceCitations))
	}
	if event.SourceCitations[0].SourceXRef != "@S1@" {
		t.Errorf("SourceCitations[0].SourceXRef = %q, want '@S1@'", event.SourceCitations[0].SourceXRef)
	}
	if event.SourceCitations[0].Page != "p. 42" {
		t.Errorf("SourceCitations[0].Page = %q, want 'p. 42'", event.SourceCitations[0].Page)
	}
}

// TestNOTagMultiple tests multiple NO assertions on the same record.
// Ref: Issue #121
func TestNOTagMultiple(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 BIRT
2 DATE 1 JAN 1800
1 NO MARR
1 NO DEAT
1 NO EMIG
1 NO NATU
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}

	// Should have 5 events: 1 BIRT + 4 NO assertions
	if len(indi.Events) != 5 {
		t.Fatalf("len(Events) = %d, want 5", len(indi.Events))
	}

	// First event is normal birth
	if indi.Events[0].Type != "BIRT" {
		t.Errorf("Events[0].Type = %s, want BIRT", indi.Events[0].Type)
	}
	if indi.Events[0].IsNegative {
		t.Error("Events[0].IsNegative should be false for BIRT")
	}

	// Remaining events are NO assertions
	expectedTypes := []string{"MARR", "DEAT", "EMIG", "NATU"}
	for i, expectedType := range expectedTypes {
		event := indi.Events[i+1]
		if string(event.Type) != expectedType {
			t.Errorf("Events[%d].Type = %s, want %s", i+1, event.Type, expectedType)
		}
		if !event.IsNegative {
			t.Errorf("Events[%d].IsNegative should be true for %s", i+1, expectedType)
		}
	}
}

// TestNOTagFamilyWithSubordinates tests NO tags on family with full subordinate structures.
// Based on maximal70.ged test data.
// Ref: Issue #121
func TestNOTagFamilyWithSubordinates(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 NO DIV
2 DATE FROM 1700 TO 1800
3 PHRASE No date phrase
2 NOTE Note text
2 SNOTE @N2@
2 SOUR @S1@
3 PAGE 1
2 SOUR @S1@
3 PAGE 2
1 NO ANUL
0 @I1@ INDI
1 NAME John /Doe/
0 @I2@ INDI
1 NAME Jane /Smith/
0 @S1@ SOUR
1 TITL Source One
0 @N2@ SNOTE Shared note two
0 TRLR
`
	doc, err := Decode(strings.NewReader(gedcom))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	fam := doc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("GetFamily(@F1@) returned nil")
	}
	if len(fam.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(fam.Events))
	}

	// First NO assertion: no divorce, with subordinates
	divEvent := fam.Events[0]
	if divEvent.Type != "DIV" {
		t.Errorf("Events[0].Type = %s, want DIV", divEvent.Type)
	}
	if !divEvent.IsNegative {
		t.Error("Events[0].IsNegative should be true")
	}
	if divEvent.Date != "FROM 1700 TO 1800" {
		t.Errorf("Events[0].Date = %q, want 'FROM 1700 TO 1800'", divEvent.Date)
	}

	// Check subordinates on NO DIV. The SNOTE pointer lands in NoteXRefs and
	// the inline NOTE in InlineNotes (issue #447).
	if len(divEvent.InlineNotes) != 1 || divEvent.InlineNotes[0] != "Note text" {
		t.Errorf("InlineNotes = %q, want [\"Note text\"]", divEvent.InlineNotes)
	}
	if len(divEvent.NoteXRefs) != 1 || divEvent.NoteXRefs[0] != "@N2@" {
		t.Errorf("NoteXRefs = %q, want [\"@N2@\"]", divEvent.NoteXRefs)
	}
	if len(divEvent.SourceCitations) != 2 {
		t.Fatalf("len(SourceCitations) = %d, want 2", len(divEvent.SourceCitations))
	}
	if divEvent.SourceCitations[0].Page != "1" {
		t.Errorf("SourceCitations[0].Page = %q, want '1'", divEvent.SourceCitations[0].Page)
	}
	if divEvent.SourceCitations[1].Page != "2" {
		t.Errorf("SourceCitations[1].Page = %q, want '2'", divEvent.SourceCitations[1].Page)
	}

	// Second NO assertion: no annulment (minimal)
	anulEvent := fam.Events[1]
	if anulEvent.Type != "ANUL" {
		t.Errorf("Events[1].Type = %s, want ANUL", anulEvent.Type)
	}
	if !anulEvent.IsNegative {
		t.Error("Events[1].IsNegative should be true")
	}
}

// TestNOTagMissingEventTypeIndividual tests that NO tag without event type is rejected.
// Ref: Issue #121
func TestNOTagMissingEventTypeIndividual(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Smith/
1 NO
0 TRLR`

	result, err := DecodeWithDiagnostics(strings.NewReader(gedcom), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}

	indi := result.Document.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found")
	}

	// NO tag without event type should not create an event
	if len(indi.Events) != 0 {
		t.Errorf("Expected 0 events, got %d", len(indi.Events))
	}

	// Should have diagnostic about missing event type
	if len(result.Diagnostics) == 0 {
		t.Error("Expected diagnostic for missing event type")
	} else {
		found := false
		for _, d := range result.Diagnostics {
			if strings.Contains(d.Message, "missing event type") {
				found = true
				break
			}
		}
		if !found {
			t.Error("Expected diagnostic message to contain 'missing event type'")
		}
	}
}

// TestNOTagMissingEventTypeFamily tests that NO tag without event type is rejected on families.
// Ref: Issue #121
func TestNOTagMissingEventTypeFamily(t *testing.T) {
	gedcom := `0 HEAD
1 GEDC
2 VERS 7.0
0 @F1@ FAM
1 HUSB @I1@
1 NO
0 TRLR`

	result, err := DecodeWithDiagnostics(strings.NewReader(gedcom), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}

	fam := result.Document.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("Family @F1@ not found")
	}

	// NO tag without event type should not create an event
	if len(fam.Events) != 0 {
		t.Errorf("Expected 0 events, got %d", len(fam.Events))
	}

	// Should have diagnostic about missing event type
	if len(result.Diagnostics) == 0 {
		t.Error("Expected diagnostic for missing event type")
	} else {
		found := false
		for _, d := range result.Diagnostics {
			if strings.Contains(d.Message, "missing event type") {
				found = true
				break
			}
		}
		if !found {
			t.Error("Expected diagnostic message to contain 'missing event type'")
		}
	}
}

// TestPaddedTokenValues covers the consumers that the #426 parser change would
// otherwise break. The parser keeps every space past the one delimiter, because
// in a CONC continuation that space is payload — but in a token position it is
// not, and these fields are compared by exact string or resolved through
// Document.XRefMap.
func TestPaddedTokenValues(t *testing.T) {
	src := "0 HEAD\n1 CHAR  UTF-8\n1 GEDC\n2 VERS 5.5.1\n" +
		"0 @I1@ INDI\n" +
		"1 SEX  M\n" +
		"1 NAME John /Smith/\n2 GIVN  John\n2 SURN  Smith\n" +
		"1 NOTE  @N1@\n" +
		"1 FAMS  @F1@\n" +
		"0 @F1@ FAM\n1 HUSB  @I1@\n1 CHIL  @I2@\n" +
		"0 @N1@ NOTE Shared note body.\n" +
		"0 TRLR\n"

	doc, err := Decode(strings.NewReader(src))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if got := string(doc.Header.Encoding); got != "UTF-8" {
		t.Errorf("Header.Encoding = %q, want %q", got, "UTF-8")
	}

	indi := doc.GetIndividual("@I1@")
	if indi.Sex != "M" {
		t.Errorf("Sex = %q, want %q", indi.Sex, "M")
	}
	if indi.Names[0].Given != "John" || indi.Names[0].Surname != "Smith" {
		t.Errorf("Given/Surname = %q/%q, want %q/%q",
			indi.Names[0].Given, indi.Names[0].Surname, "John", "Smith")
	}

	// A padded pointer must stay a pointer: classified as an XRef, stored
	// trimmed, and resolvable through the document.
	if len(indi.NoteXRefs) != 1 || indi.NoteXRefs[0] != "@N1@" {
		t.Fatalf("NoteXRefs = %q, want [\"@N1@\"]", indi.NoteXRefs)
	}
	if doc.GetNote(indi.NoteXRefs[0]) == nil {
		t.Error("note xref does not resolve")
	}
	if len(indi.InlineNotes) != 0 {
		t.Errorf("InlineNotes = %q, want none — the pointer was demoted to text", indi.InlineNotes)
	}

	if len(indi.SpouseInFamilies) != 1 || indi.SpouseInFamilies[0].FamilyXRef != "@F1@" {
		t.Errorf("SpouseInFamilies = %+v, want [\"@F1@\"]", indi.SpouseInFamilies)
	}

	fam := doc.GetFamily("@F1@")
	if fam.Husband != "@I1@" {
		t.Errorf("Husband = %q, want %q", fam.Husband, "@I1@")
	}
	if doc.GetIndividual(fam.Husband) == nil {
		t.Error("husband xref does not resolve")
	}
	if len(fam.Children) != 1 || fam.Children[0] != "@I2@" {
		t.Errorf("Children = %q, want [\"@I2@\"]", fam.Children)
	}
}

// TestPaddedInlineNoteKeepsPayload is the counterweight to TestPaddedTokenValues:
// prose must NOT be trimmed, because that is the space #426 exists to keep.
func TestPaddedInlineNoteKeepsPayload(t *testing.T) {
	src := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n" +
		"0 @I1@ INDI\n1 NOTE He said hello\n2 CONC  and then left\n0 TRLR\n"

	doc, err := Decode(strings.NewReader(src))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	indi := doc.GetIndividual("@I1@")
	want := "He said hello and then left"
	if len(indi.InlineNotes) != 1 || indi.InlineNotes[0] != want {
		t.Errorf("InlineNotes = %q, want [%q]", indi.InlineNotes, want)
	}
}

// misplacedTagsIn returns the tag of every CodeMisplacedTag diagnostic.
func misplacedTagsIn(diags Diagnostics) []string {
	var tags []string
	for _, d := range diags {
		if d.Code == CodeMisplacedTag {
			tag, _, _ := strings.Cut(d.Message, " ")
			tags = append(tags, tag)
		}
	}
	return tags
}

// unknownTagsIn returns the tag names of every UNKNOWN_TAG diagnostic in diags.
// The tests below assert on which tags the decoder failed to recognize, and the
// tag name is the part of the message that matters.
func unknownTagsIn(diags Diagnostics) []string {
	var tags []string
	for _, d := range diags {
		if d.Code == CodeUnknownTag {
			tags = append(tags, strings.TrimPrefix(d.Message, "unknown tag: "))
		}
	}
	return tags
}

// TestEventDetailAssociationReligionSharedNote pins the three EVENT_DETAIL
// substructures parseEvent used to drop (issue #447): ASSO, RELI and SNOTE.
// A conformant 7.0 event carrying all three must decode into typed fields and
// produce no UNKNOWN_TAG.
func TestEventDetailAssociationReligionSharedNote(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 BAPM
2 DATE 3 MAR 1850
2 RELI Baptist
2 ASSO @I2@
3 ROLE CLERGY
2 NOTE Inline note
2 SNOTE @N1@
0 @I2@ INDI
1 NAME Rev /Green/
0 @N1@ SNOTE Shared note
0 TRLR
`
	result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}
	if got := unknownTagsIn(result.Diagnostics); len(got) != 0 {
		t.Errorf("UNKNOWN_TAG diagnostics = %v, want none", got)
	}

	indi := result.Document.GetIndividual("@I1@")
	if indi == nil || len(indi.Events) != 1 {
		t.Fatalf("GetIndividual(@I1@) = %v, want one event", indi)
	}
	event := indi.Events[0]

	if event.ReligiousAffiliation != "Baptist" {
		t.Errorf("ReligiousAffiliation = %q, want \"Baptist\"", event.ReligiousAffiliation)
	}
	if len(event.Associations) != 1 {
		t.Fatalf("len(Associations) = %d, want 1", len(event.Associations))
	}
	if got := event.Associations[0].IndividualXRef; got != "@I2@" {
		t.Errorf("Associations[0].IndividualXRef = %q, want \"@I2@\"", got)
	}
	if got := event.Associations[0].Role; got != "CLERGY" {
		t.Errorf("Associations[0].Role = %q, want \"CLERGY\"", got)
	}
	if want := []string{"Inline note"}; !reflect.DeepEqual(event.InlineNotes, want) {
		t.Errorf("InlineNotes = %v, want %v", event.InlineNotes, want)
	}
	if want := []string{"@N1@"}; !reflect.DeepEqual(event.NoteXRefs, want) {
		t.Errorf("NoteXRefs = %v, want %v", event.NoteXRefs, want)
	}
}

// TestEventInlineNoteFoldsContinuation pins the behaviour change from routing
// event NOTEs through appendRecordNote: before issue #447 an event note was the
// raw NOTE value alone, so a multi-line note read back as its first line.
func TestEventInlineNoteFoldsContinuation(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 BIRT
2 NOTE First line
3 CONT Second line
3 CONC  continued
0 TRLR
`
	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	event := doc.GetIndividual("@I1@").Events[0]
	want := "First line\nSecond line continued"
	if len(event.InlineNotes) != 1 || event.InlineNotes[0] != want {
		t.Errorf("InlineNotes = %q, want [%q]", event.InlineNotes, want)
	}
}

// TestAttributeEventDetail pins the full EVENT_DETAIL set on an attribute
// (issue #402). parseAttribute used to recognize only NOTE/AGE/DATE/PLAC/SOUR,
// so every other subtag was reported as unknown.
func TestAttributeEventDetail(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 OCCU Blacksmith
2 TYPE Trade
2 DATE 1880
2 AGE 30y
2 PLAC Springfield
3 FORM City
3 MAP
4 LATI N39.7
4 LONG W89.6
2 CAUS Apprenticeship
2 AGNC Guild of Smiths
2 RELI Methodist
2 RESN confidential
2 UID 12345
2 SDATE 1880-01-01
2 ADDR 1 Forge Lane
3 CITY Springfield
2 PHON +1 555 0100
2 EMAIL smith@example.com
2 FAX +1 555 0101
2 WWW https://example.com
2 OBJE @M1@
2 ASSO @I2@
3 ROLE OTHER
2 SOUR @S1@
3 PAGE 12
2 NOTE Inline note
2 SNOTE @N1@
0 @I2@ INDI
1 NAME Other /Person/
0 @M1@ OBJE
1 FILE forge.jpg
0 @S1@ SOUR
1 TITL Guild Register
0 @N1@ SNOTE Shared note
0 TRLR
`
	result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}
	if got := unknownTagsIn(result.Diagnostics); len(got) != 0 {
		t.Errorf("UNKNOWN_TAG diagnostics = %v, want none", got)
	}

	indi := result.Document.GetIndividual("@I1@")
	if indi == nil || len(indi.Attributes) != 1 {
		t.Fatalf("GetIndividual(@I1@) = %v, want one attribute", indi)
	}
	attr := indi.Attributes[0]

	strFields := []struct {
		name string
		got  string
		want string
	}{
		{"Value", attr.Value, "Blacksmith"},
		{"TypeDetail", attr.TypeDetail, "Trade"},
		{"Date", attr.Date, "1880"},
		{"Place", attr.PlaceName(), "Springfield"},
		{"Cause", attr.Cause, "Apprenticeship"},
		{"Agency", attr.Agency, "Guild of Smiths"},
		{"ReligiousAffiliation", attr.ReligiousAffiliation, "Methodist"},
		{"Restriction", attr.Restriction, "confidential"},
		{"UID", firstString(attr.UIDs), "12345"},
		{"SortDate", attr.SortDate, "1880-01-01"},
	}
	for _, f := range strFields {
		if f.got != f.want {
			t.Errorf("%s = %q, want %q", f.name, f.got, f.want)
		}
	}

	if attr.ParsedDate == nil || attr.ParsedDate.Year != 1880 {
		t.Errorf("ParsedDate = %+v, want year 1880", attr.ParsedDate)
	}
	if attr.PlaceDetail == nil || attr.PlaceDetail.Form != "City" {
		t.Fatalf("PlaceDetail = %+v, want Form \"City\"", attr.PlaceDetail)
	}
	if attr.PlaceDetail.Coordinates == nil || attr.PlaceDetail.Coordinates.Latitude != "N39.7" {
		t.Errorf("PlaceDetail.Coordinates = %+v, want latitude N39.7", attr.PlaceDetail.Coordinates)
	}
	if attr.Address == nil || attr.Address.City != "Springfield" {
		t.Fatalf("Address = %+v, want City \"Springfield\"", attr.Address)
	}
	if attr.Address.Full != "1 Forge Lane" {
		t.Errorf("Address.Full = %q, want \"1 Forge Lane\"", attr.Address.Full)
	}

	sliceFields := []struct {
		name string
		got  []string
		want []string
	}{
		{"Phone", attr.Phone, []string{"+1 555 0100"}},
		{"Email", attr.Email, []string{"smith@example.com"}},
		{"Fax", attr.Fax, []string{"+1 555 0101"}},
		{"Website", attr.Website, []string{"https://example.com"}},
		{"NoteXRefs", attr.NoteXRefs, []string{"@N1@"}},
		{"InlineNotes", attr.InlineNotes, []string{"Inline note"}},
	}
	for _, f := range sliceFields {
		if !reflect.DeepEqual(f.got, f.want) {
			t.Errorf("%s = %v, want %v", f.name, f.got, f.want)
		}
	}

	if len(attr.Media) != 1 || attr.Media[0].MediaXRef != "@M1@" {
		t.Errorf("Media = %+v, want one link to @M1@", attr.Media)
	}
	if len(attr.Associations) != 1 || attr.Associations[0].IndividualXRef != "@I2@" {
		t.Errorf("Associations = %+v, want one link to @I2@", attr.Associations)
	}
	if len(attr.SourceCitations) != 1 || attr.SourceCitations[0].Page != "12" {
		t.Errorf("SourceCitations = %+v, want one citation with page 12", attr.SourceCitations)
	}
}

// TestAttributeUnknownSubtagFlagged pins that an attribute still diagnoses a
// nonstandard subtag: recognizing the EVENT_DETAIL set must not silence the
// tags that genuinely are unknown (ADR 0007).
func TestAttributeUnknownSubtagFlagged(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 OCCU Blacksmith
2 NUMB 3
2 _CUSTOM keep quiet
0 TRLR
`
	result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}
	got := unknownTagsIn(result.Diagnostics)
	if want := []string{"NUMB"}; !reflect.DeepEqual(got, want) {
		t.Errorf("UNKNOWN_TAG diagnostics = %v, want %v", got, want)
	}
}

// TestSpouseAgeSubtagsOnlyUnderFamily pins issue #475: HUSB/WIFE
// (FAMILY_EVENT_DETAIL) have no position under an individual's events or
// attributes, so there they are MISPLACED_TAG (#884). The check keys on the owning
// record, not on event versus attribute, so both INDI shapes are covered.
func TestSpouseAgeSubtagsOnlyUnderFamily(t *testing.T) {
	for _, context := range []string{"1 OCCU Blacksmith", "1 BIRT"} {
		t.Run(context, func(t *testing.T) {
			input := "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @I1@ INDI\n" + context + `
2 HUSB
3 AGE 25y
2 WIFE
3 AGE 25y
0 TRLR
`
			result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
			if err != nil {
				t.Fatalf("DecodeWithDiagnostics() error = %v", err)
			}
			got := misplacedTagsIn(result.Diagnostics)
			if want := []string{"HUSB", "WIFE"}; !reflect.DeepEqual(got, want) {
				t.Errorf("MISPLACED_TAG diagnostics = %v, want %v", got, want)
			}
		})
	}
}

// TestSpouseAgeSubtagsAcceptedUnderFamilyMaximal70 is the other half of #475:
// maximal70.ged carries HUSB/WIFE under FAM.NCHI, FAM.RESI, FAM.FACT and
// FAM.MARR, and none of them may be diagnosed.
func TestSpouseAgeSubtagsAcceptedUnderFamilyMaximal70(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer f.Close()

	result, err := DecodeWithDiagnostics(f, nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}
	for _, tag := range unknownTagsIn(result.Diagnostics) {
		if tag == "HUSB" || tag == "WIFE" {
			t.Errorf("unexpected UNKNOWN_TAG %s in maximal70.ged", tag)
		}
	}
}

// TestFamilyEventAndAttributeContexts pins the four FAM contexts parseFamily
// never read (issue #448): CENS and RESI decode as events, NCHI and FACT as
// attributes. NCHI lives only in Family.Attributes — Family.NumberOfChildren() reads
// populated alongside the new Family.Attributes entry.
func TestFamilyEventAndAttributeContexts(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @F1@ FAM
1 CENS
2 DATE 1900
2 PLAC Springfield
1 RESI
2 DATE 1905
2 PLAC Chicago
1 NCHI 3
2 DATE 1910
1 FACT Homesteaders
2 TYPE Lifestyle
0 TRLR
`
	result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}
	if got := unknownTagsIn(result.Diagnostics); len(got) != 0 {
		t.Errorf("UNKNOWN_TAG diagnostics = %v, want none", got)
	}

	fam := result.Document.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("GetFamily(@F1@) returned nil")
	}

	if len(fam.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(fam.Events))
	}
	if fam.Events[0].Type != "CENS" || fam.Events[0].Date != "1900" || fam.Events[0].PlaceName() != "Springfield" {
		t.Errorf("Events[0] = %+v, want CENS 1900 Springfield", fam.Events[0])
	}
	if fam.Events[1].Type != "RESI" || fam.Events[1].Date != "1905" || fam.Events[1].PlaceName() != "Chicago" {
		t.Errorf("Events[1] = %+v, want RESI 1905 Chicago", fam.Events[1])
	}

	if len(fam.Attributes) != 2 {
		t.Fatalf("len(Attributes) = %d, want 2", len(fam.Attributes))
	}
	if fam.Attributes[0].Type != "NCHI" || fam.Attributes[0].Value != "3" || fam.Attributes[0].Date != "1910" {
		t.Errorf("Attributes[0] = %+v, want NCHI 3 dated 1910", fam.Attributes[0])
	}
	if fam.Attributes[1].Type != "FACT" || fam.Attributes[1].TypeDetail != "Lifestyle" {
		t.Errorf("Attributes[1] = %+v, want FACT with TypeDetail \"Lifestyle\"", fam.Attributes[1])
	}
	if fam.NumberOfChildren() != "3" {
		t.Errorf("NumberOfChildren() = %q, want \"3\" (read from Attributes)", fam.NumberOfChildren())
	}
}

// TestFamilyDetailContextsDiagnoseUnknownSubtags is the diagnostic half of
// issue #448: before parseFamily read CENS/FACT/NCHI/RESI, a nonstandard tag
// under any of them produced no UNKNOWN_TAG at all, so a caller filtering on
// that code could not see what the library had not understood.
//
// One subtest per context rather than one combined document: a single
// regression in any one of the four is otherwise indistinguishable from a
// regression in all of them.
func TestFamilyDetailContextsDiagnoseUnknownSubtags(t *testing.T) {
	tests := []struct {
		name    string
		context string
	}{
		{name: "CENS", context: "1 CENS"},
		{name: "RESI", context: "1 RESI"},
		{name: "NCHI", context: "1 NCHI 3"},
		{name: "FACT", context: "1 FACT Homesteaders"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @F1@ FAM\n" +
				tt.context + "\n2 NUMB 1\n2 _CUSTOM keep quiet\n0 TRLR\n"
			result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
			if err != nil {
				t.Fatalf("DecodeWithDiagnostics() error = %v", err)
			}
			// NUMB is nonstandard under a FAM detail context and must be
			// reported; the underscore tag is a vendor extension and must not
			// be (ADR 0003).
			want := []string{"NUMB"}
			if got := unknownTagsIn(result.Diagnostics); !reflect.DeepEqual(got, want) {
				t.Errorf("UNKNOWN_TAG diagnostics under %q = %v, want %v", tt.context, got, want)
			}
		})
	}
}

// TestSharedNoteRecognizedInSubstructures pins SNOTE as standard wherever the
// 7.0 spec allows it (issue #447). None of these contexts may report it as
// unknown, and the three that split notes must route it to NoteXRefs.
func TestSharedNoteRecognizedInSubstructures(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
2 SNOTE @N1@
1 FAMC @F1@
2 SNOTE @N1@
1 BIRT
2 PLAC Springfield
3 SNOTE @N1@
2 SOUR @S1@
3 SNOTE @N1@
1 BAPL
2 SNOTE @N1@
1 CHAN
2 DATE 1 JAN 2020
2 SNOTE @N1@
0 @F1@ FAM
1 CHIL @I1@
0 @S1@ SOUR
1 REPO @R1@
2 SNOTE @N1@
0 @R1@ REPO
1 NAME Archive
0 @N1@ SNOTE Shared note
0 TRLR
`
	result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}
	if got := unknownTagsIn(result.Diagnostics); len(got) != 0 {
		t.Errorf("UNKNOWN_TAG diagnostics = %v, want none", got)
	}

	indi := result.Document.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}
	want := []string{"@N1@"}
	if len(indi.Events) != 1 || len(indi.Events[0].SourceCitations) != 1 {
		t.Fatalf("Events = %+v, want one event with one citation", indi.Events)
	}
	if got := indi.Events[0].SourceCitations[0].NoteXRefs; !reflect.DeepEqual(got, want) {
		t.Errorf("SourceCitations[0].NoteXRefs = %v, want %v", got, want)
	}
	if len(indi.LDSOrdinances) != 1 {
		t.Fatalf("len(LDSOrdinances) = %d, want 1", len(indi.LDSOrdinances))
	}
	if got := indi.LDSOrdinances[0].NoteXRefs; !reflect.DeepEqual(got, want) {
		t.Errorf("LDSOrdinances[0].NoteXRefs = %v, want %v", got, want)
	}
	if indi.ChangeDate == nil {
		t.Fatal("ChangeDate = nil, want the CHAN structure")
	}
	if got := indi.ChangeDate.NoteXRefs; !reflect.DeepEqual(got, want) {
		t.Errorf("ChangeDate.NoteXRefs = %v, want %v", got, want)
	}
}

// TestSubstructureNotesSplit pins the note split promoted onto source
// citations, LDS ordinances and change dates: inline text and shared-note
// pointers land in the typed fields, with CONT/CONC folded in.
func TestSubstructureNotesSplit(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 SOUR @S1@
2 NOTE Citation note
3 CONT second line
1 BAPL
2 NOTE Ordinance note
1 CHAN
2 DATE 1 JAN 2020
2 NOTE Change note
0 @S1@ SOUR
1 TITL A Source
0 TRLR
`
	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	indi := doc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}

	wantCite := []string{"Citation note\nsecond line"}
	if got := indi.SourceCitations[0].InlineNotes; !reflect.DeepEqual(got, wantCite) {
		t.Errorf("SourceCitations[0].InlineNotes = %v, want %v", got, wantCite)
	}
	if got, want := indi.LDSOrdinances[0].InlineNotes, []string{"Ordinance note"}; !reflect.DeepEqual(got, want) {
		t.Errorf("LDSOrdinances[0].InlineNotes = %v, want %v", got, want)
	}
	if got, want := indi.ChangeDate.InlineNotes, []string{"Change note"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ChangeDate.InlineNotes = %v, want %v", got, want)
	}
}

// TestMalformedCoordinateDiagnostic pins issue #504's decoder half: a LATI or
// LONG value that gedcom.ParseCoordinate rejects is reported as INVALID_VALUE
// at decode time instead of lying dormant until some caller reaches AsDecimal.
// The raw text must survive into the typed model regardless (ADR 0003) -- the
// diagnostic is the signal, not a dropped value, so asserting only the
// diagnostic misses half the contract.
func TestMalformedCoordinateDiagnostic(t *testing.T) {
	f, err := os.Open("../testdata/malformed/coordinates.ged")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer f.Close()

	result, err := DecodeWithDiagnostics(f, nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}

	// Lines 20 and 21 are the LATI/LONG lines of @I1@'s MAP in the fixture.
	wantDiags := []struct {
		tag   string
		value string
		line  int
	}{
		{tag: "LATI", value: "Nnan", line: 20},
		{tag: "LONG", value: "E0x1p3", line: 21},
	}
	for _, want := range wantDiags {
		found := false
		for _, d := range result.Diagnostics {
			if d.Code != CodeInvalidValue || !strings.Contains(d.Message, want.tag) {
				continue
			}
			found = true
			if d.Severity != SeverityWarning {
				t.Errorf("%s diagnostic Severity = %v, want %v", want.tag, d.Severity, SeverityWarning)
			}
			if d.Context != want.value {
				t.Errorf("%s diagnostic Context = %q, want %q", want.tag, d.Context, want.value)
			}
			if d.Line != want.line {
				t.Errorf("%s diagnostic Line = %d, want %d", want.tag, d.Line, want.line)
			}
			if !strings.Contains(d.Message, want.value) {
				t.Errorf("%s diagnostic Message = %q, want it to name %q", want.tag, d.Message, want.value)
			}
			break
		}
		if !found {
			t.Errorf("no %s diagnostic with code %s, got: %v", want.tag, CodeInvalidValue, result.Diagnostics)
		}
	}

	// Lossless: the rejected text is still in the typed model.
	indi := result.Document.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}
	coords := indi.Events[0].PlaceDetail.Coordinates
	if coords == nil {
		t.Fatal("@I1@ birth PlaceDetail.Coordinates is nil, want non-nil")
	}
	if coords.Latitude != "Nnan" {
		t.Errorf("Coordinates.Latitude = %q, want %q", coords.Latitude, "Nnan")
	}
	if coords.Longitude != "E0x1p3" {
		t.Errorf("Coordinates.Longitude = %q, want %q", coords.Longitude, "E0x1p3")
	}

	// @I2@ in the same fixture is well-formed and must stay quiet: exactly the
	// two diagnostics above, no more.
	invalid := 0
	for _, d := range result.Diagnostics {
		if d.Code == CodeInvalidValue {
			invalid++
		}
	}
	if invalid != len(wantDiags) {
		t.Errorf("INVALID_VALUE diagnostics = %d, want %d: %v", invalid, len(wantDiags), result.Diagnostics)
	}
}

// TestCoordinateDiagnosticQuietCases covers the values that must NOT produce a
// diagnostic: well-formed pairs, and an empty LATI/LONG (an absent value is a
// separate concern from a malformed one). A swapped axis is NOT quiet -- see
// TestSwappedAxisCoordinateDiagnostic.
func TestCoordinateDiagnosticQuietCases(t *testing.T) {
	tests := []struct {
		name string
		lati string
		long string
	}{
		{name: "well-formed", lati: "N42.3601", long: "W71.0589"},
		{name: "integer degrees", lati: "S0", long: "E180"},
		{name: "lowercase directions", lati: "n42.3601", long: "w71.0589"},
		{name: "empty values", lati: "", long: ""},
		{name: "empty latitude only", lati: "", long: "W71.0589"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 BIRT
2 PLAC Somewhere
3 MAP
4 LATI ` + tt.lati + `
4 LONG ` + tt.long + `
0 TRLR
`
			result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
			if err != nil {
				t.Fatalf("DecodeWithDiagnostics() error = %v", err)
			}
			for _, d := range result.Diagnostics {
				if d.Code == CodeInvalidValue {
					t.Errorf("unexpected INVALID_VALUE diagnostic: %+v", d)
				}
			}

			indi := result.Document.GetIndividual("@I1@")
			if indi == nil {
				t.Fatal("GetIndividual(@I1@) returned nil")
			}
			coords := indi.Events[0].PlaceDetail.Coordinates
			if coords == nil {
				t.Fatal("birth PlaceDetail.Coordinates is nil, want non-nil")
			}
			if coords.Latitude != tt.lati {
				t.Errorf("Coordinates.Latitude = %q, want %q", coords.Latitude, tt.lati)
			}
			if coords.Longitude != tt.long {
				t.Errorf("Coordinates.Longitude = %q, want %q", coords.Longitude, tt.long)
			}
		})
	}
}

// TestSwappedAxisCoordinateDiagnostic pins that a coordinate whose direction
// letter belongs to the other axis is reported at decode time. Each component
// is a well-formed coordinate on its own, so ParseCoordinate alone cannot see
// the defect -- only the axis-aware ParseLatitude/ParseLongitude can. Without
// this the value stays silent all the way through a consumer that parses one
// component at a time and never reaches Coordinates.AsDecimal.
func TestSwappedAxisCoordinateDiagnostic(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 BIRT
2 PLAC Somewhere
3 MAP
4 LATI E42.3601
4 LONG N71.0589
0 TRLR
`
	result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}

	wantDiags := []struct {
		line  int
		tag   string
		value string
	}{
		{line: 8, tag: "LATI", value: "E42.3601"},
		{line: 9, tag: "LONG", value: "N71.0589"},
	}

	invalid := 0
	for _, d := range result.Diagnostics {
		if d.Code == CodeInvalidValue {
			invalid++
		}
	}
	if invalid != len(wantDiags) {
		t.Errorf("INVALID_VALUE diagnostics = %d, want %d: %v", invalid, len(wantDiags), result.Diagnostics)
	}

	// Each wanted diagnostic must actually be present. Counting alone would let
	// a line-attribution regression through: two diagnostics on the wrong lines
	// still total two, and every content assertion below would be skipped.
	for _, want := range wantDiags {
		found := false
		for _, d := range result.Diagnostics {
			if d.Code != CodeInvalidValue || d.Line != want.line {
				continue
			}
			found = true
			if !strings.Contains(d.Message, want.tag) {
				t.Errorf("line %d message = %q, want it to name %s", d.Line, d.Message, want.tag)
			}
			if !strings.Contains(d.Message, "direction") {
				t.Errorf("line %d message = %q, want it to name the direction problem", d.Line, d.Message)
			}
			if d.Context != want.value {
				t.Errorf("line %d context = %q, want %q", d.Line, d.Context, want.value)
			}
		}
		if !found {
			t.Errorf("no INVALID_VALUE diagnostic on line %d for %s: %v", want.line, want.tag, result.Diagnostics)
		}
	}

	// Lossless: the raw text survives regardless of the diagnostic (ADR 0003).
	indi := result.Document.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}
	coords := indi.Events[0].PlaceDetail.Coordinates
	if coords == nil {
		t.Fatal("birth PlaceDetail.Coordinates is nil, want non-nil")
	}
	if coords.Latitude != "E42.3601" {
		t.Errorf("Coordinates.Latitude = %q, want %q", coords.Latitude, "E42.3601")
	}
	if coords.Longitude != "N71.0589" {
		t.Errorf("Coordinates.Longitude = %q, want %q", coords.Longitude, "N71.0589")
	}
}

// TestOutOfRangeCoordinateDiagnostic pins the third decode-time check. A value
// can be well-formed and on the right axis and still be impossible; because the
// decoder validates through ParseLatitude/ParseLongitude rather than
// ParseCoordinate, the range comes with it. This is the check most likely to
// fire on real data, so it is documented as a diagnostic-count change in
// docs/governance/policies/api-stability.md.
func TestOutOfRangeCoordinateDiagnostic(t *testing.T) {
	tests := []struct {
		name    string
		lati    string
		long    string
		wantTag string
	}{
		{name: "latitude above 90", lati: "N95", long: "W71.0589", wantTag: "LATI"},
		{name: "latitude below -90", lati: "S90.5", long: "W71.0589", wantTag: "LATI"},
		{name: "longitude above 180", lati: "N42.3601", long: "E181", wantTag: "LONG"},
		{name: "longitude below -180", lati: "N42.3601", long: "W180.0001", wantTag: "LONG"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 BIRT
2 PLAC Somewhere
3 MAP
4 LATI ` + tt.lati + `
4 LONG ` + tt.long + `
0 TRLR
`
			result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
			if err != nil {
				t.Fatalf("DecodeWithDiagnostics() error = %v", err)
			}

			found := false
			for _, d := range result.Diagnostics {
				if d.Code != CodeInvalidValue {
					continue
				}
				found = true
				if !strings.Contains(d.Message, tt.wantTag) {
					t.Errorf("message = %q, want it to name %s", d.Message, tt.wantTag)
				}
				if !strings.Contains(d.Message, "out of range") {
					t.Errorf("message = %q, want it to name the range problem", d.Message)
				}
			}
			if !found {
				t.Errorf("no INVALID_VALUE diagnostic: %v", result.Diagnostics)
			}

			// Warnings only: an out-of-range coordinate must not fail the decode.
			if result.Diagnostics.HasErrors() {
				t.Errorf("HasErrors() = true, want false: %v", result.Diagnostics)
			}
		})
	}
}

// TestBoundaryCoordinatesAreQuiet guards the other side of the range check:
// the extremes are valid coordinates and must not warn.
func TestBoundaryCoordinatesAreQuiet(t *testing.T) {
	for _, tt := range []struct{ lati, long string }{
		{lati: "N90", long: "E180"},
		{lati: "S90", long: "W180"},
	} {
		t.Run(tt.lati+"/"+tt.long, func(t *testing.T) {
			input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 BIRT
2 PLAC Somewhere
3 MAP
4 LATI ` + tt.lati + `
4 LONG ` + tt.long + `
0 TRLR
`
			result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
			if err != nil {
				t.Fatalf("DecodeWithDiagnostics() error = %v", err)
			}
			for _, d := range result.Diagnostics {
				if d.Code == CodeInvalidValue {
					t.Errorf("unexpected INVALID_VALUE diagnostic: %+v", d)
				}
			}
		})
	}
}

// TestParseMediaFileTypeSpelling pins that a 5.5.1 multimedia record's
// FILE.FORM.TYPE fills MediaType, as 7.0's FILE.FORM.MEDI does.
func TestParseMediaFileTypeSpelling(t *testing.T) {
	input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @O1@ OBJE\n1 FILE photo.jpg\n2 FORM jpg\n3 TYPE photo\n0 TRLR\n"
	doc, err := Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	media := doc.GetMediaObject("@O1@")
	if media == nil || len(media.Files) != 1 || media.Files[0].MediaType != "photo" {
		t.Fatalf("media = %+v, want one file with MediaType photo", media)
	}
}
