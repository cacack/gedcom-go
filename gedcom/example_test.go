package gedcom_test

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// ExampleDocument demonstrates accessing records in a GEDCOM document.
func ExampleDocument() {
	gedcomData := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME John /Smith/
1 SEX M
0 @I2@ INDI
1 NAME Jane /Doe/
1 SEX F
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
0 TRLR`

	doc, _ := decoder.Decode(strings.NewReader(gedcomData))

	// Access all individuals
	fmt.Printf("Individuals: %d\n", len(doc.Individuals()))

	// Access all families
	fmt.Printf("Families: %d\n", len(doc.Families()))

	// Output:
	// Individuals: 2
	// Families: 1
}

// ExampleDocument_GetIndividual shows XRef-based individual lookup.
func ExampleDocument_GetIndividual() {
	gedcomData := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME Alice /Johnson/
1 SEX F
0 @I2@ INDI
1 NAME Bob /Johnson/
1 SEX M
0 TRLR`

	doc, _ := decoder.Decode(strings.NewReader(gedcomData))

	// Lookup by XRef
	alice := doc.GetIndividual("@I1@")
	if alice != nil && len(alice.Names) > 0 {
		fmt.Printf("Found: %s\n", alice.Names[0].Full)
	}

	// Non-existent XRef returns nil
	unknown := doc.GetIndividual("@I999@")
	fmt.Printf("Unknown is nil: %v\n", unknown == nil)

	// Output:
	// Found: Alice /Johnson/
	// Unknown is nil: true
}

// ExampleDocument_GetFamily shows XRef-based family lookup.
func ExampleDocument_GetFamily() {
	gedcomData := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME John /Smith/
0 @I2@ INDI
1 NAME Jane /Smith/
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
0 TRLR`

	doc, _ := decoder.Decode(strings.NewReader(gedcomData))

	// Lookup family
	family := doc.GetFamily("@F1@")
	if family != nil {
		fmt.Printf("Husband XRef: %s\n", family.Husband)
		fmt.Printf("Wife XRef: %s\n", family.Wife)
	}

	// Output:
	// Husband XRef: @I1@
	// Wife XRef: @I2@
}

// ExampleDocument_traversal shows how to traverse family relationships.
func ExampleDocument_traversal() {
	gedcomData := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME John /Smith/
0 @I2@ INDI
1 NAME Jane /Smith/
0 @I3@ INDI
1 NAME Jimmy /Smith/
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 CHIL @I3@
0 TRLR`

	doc, _ := decoder.Decode(strings.NewReader(gedcomData))

	// Get a family and resolve its members
	family := doc.GetFamily("@F1@")
	if family != nil {
		husband := doc.GetIndividual(family.Husband)
		wife := doc.GetIndividual(family.Wife)

		if husband != nil && len(husband.Names) > 0 {
			fmt.Printf("Husband: %s\n", husband.Names[0].Full)
		}
		if wife != nil && len(wife.Names) > 0 {
			fmt.Printf("Wife: %s\n", wife.Names[0].Full)
		}

		// List children
		for _, childXRef := range family.Children {
			child := doc.GetIndividual(childXRef)
			if child != nil && len(child.Names) > 0 {
				fmt.Printf("Child: %s\n", child.Names[0].Full)
			}
		}
	}

	// Output:
	// Husband: John /Smith/
	// Wife: Jane /Smith/
	// Child: Jimmy /Smith/
}

// ExampleParseDate demonstrates parsing various date formats.
func ExampleParseDate() {
	// Exact date
	date1, _ := gedcom.ParseDate("25 DEC 2020")
	fmt.Printf("Day: %d, Month: %d, Year: %d\n", date1.Day, date1.Month, date1.Year)

	// Partial date (year only)
	date2, _ := gedcom.ParseDate("1850")
	fmt.Printf("Year only: %d\n", date2.Year)

	// Approximate date
	date3, _ := gedcom.ParseDate("ABT 1920")
	fmt.Printf("Approximate year: %d, Modifier: %s\n", date3.Year, date3.Modifier)

	// Output:
	// Day: 25, Month: 12, Year: 2020
	// Year only: 1850
	// Approximate year: 1920, Modifier: ABT
}

// ExampleParseDate_ranges shows parsing date ranges and periods.
func ExampleParseDate_ranges() {
	// Date range (BET...AND)
	rangeDate, _ := gedcom.ParseDate("BET 1850 AND 1860")
	fmt.Printf("Between: %d and %d\n", rangeDate.Year, rangeDate.EndDate.Year)

	// Date period (FROM...TO)
	periodDate, _ := gedcom.ParseDate("FROM 1880 TO 1920")
	fmt.Printf("From: %d to %d\n", periodDate.Year, periodDate.EndDate.Year)

	// Before date
	beforeDate, _ := gedcom.ParseDate("BEF 1900")
	fmt.Printf("Before: %d, Modifier: %s\n", beforeDate.Year, beforeDate.Modifier)

	// Output:
	// Between: 1850 and 1860
	// From: 1880 to 1920
	// Before: 1900, Modifier: BEF
}

// ExampleDate_Compare demonstrates date comparison.
func ExampleDate_Compare() {
	earlier, _ := gedcom.ParseDate("15 MAR 1920")
	later, _ := gedcom.ParseDate("20 JUN 1985")

	result := earlier.Compare(later)
	if result < 0 {
		fmt.Println("1920 is before 1985")
	}

	// Use convenience methods
	fmt.Printf("IsBefore: %v\n", earlier.IsBefore(later))
	fmt.Printf("IsAfter: %v\n", earlier.IsAfter(later))

	// Output:
	// 1920 is before 1985
	// IsBefore: true
	// IsAfter: false
}

// ExampleDate_ToTime shows converting a date to time.Time.
func ExampleDate_ToTime() {
	date, _ := gedcom.ParseDate("4 JUL 1776")

	t, err := date.ToTime()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Year: %d, Month: %s, Day: %d\n", t.Year(), t.Month(), t.Day())

	// Output:
	// Year: 1776, Month: July, Day: 4
}

// ExampleYearsBetween demonstrates calculating age from dates.
func ExampleYearsBetween() {
	birth, _ := gedcom.ParseDate("15 MAR 1920")
	death, _ := gedcom.ParseDate("20 JUN 1985")

	years, exact, err := gedcom.YearsBetween(birth, death)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Years: %d, Exact calculation: %v\n", years, exact)

	// Output:
	// Years: 65, Exact calculation: true
}

// ExampleDocument_Descendants shows walking the family graph forward.
func ExampleDocument_Descendants() {
	gedcomData := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME John /Smith/
1 FAMS @F1@
0 @I2@ INDI
1 NAME Jane /Smith/
1 FAMS @F1@
0 @I3@ INDI
1 NAME Junior /Smith/
1 FAMC @F1@
1 FAMS @F2@
0 @I4@ INDI
1 NAME Spouse /Smith/
1 FAMS @F2@
0 @I5@ INDI
1 NAME Grandchild /Smith/
1 FAMC @F2@
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 CHIL @I3@
0 @F2@ FAM
1 HUSB @I3@
1 WIFE @I4@
1 CHIL @I5@
0 TRLR`

	doc, _ := decoder.Decode(strings.NewReader(gedcomData))

	for _, xref := range doc.Descendants("@I1@") {
		ind := doc.GetIndividual(xref)
		fmt.Println(ind.Names[0].Full)
	}

	// Output:
	// Junior /Smith/
	// Grandchild /Smith/
}

// ExampleDocument_Ancestors shows walking the family graph backward.
func ExampleDocument_Ancestors() {
	gedcomData := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME Grandpa /Smith/
1 FAMS @F1@
0 @I2@ INDI
1 NAME Grandma /Smith/
1 FAMS @F1@
0 @I3@ INDI
1 NAME Parent /Smith/
1 FAMC @F1@
1 FAMS @F2@
0 @I4@ INDI
1 NAME Mother /Smith/
1 FAMS @F2@
0 @I5@ INDI
1 NAME Child /Smith/
1 FAMC @F2@
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 CHIL @I3@
0 @F2@ FAM
1 HUSB @I3@
1 WIFE @I4@
1 CHIL @I5@
0 TRLR`

	doc, _ := decoder.Decode(strings.NewReader(gedcomData))

	for _, xref := range doc.Ancestors("@I5@") {
		ind := doc.GetIndividual(xref)
		fmt.Println(ind.Names[0].Full)
	}

	// Output:
	// Parent /Smith/
	// Mother /Smith/
	// Grandpa /Smith/
	// Grandma /Smith/
}

// ExampleDocument_AncestorsWithGenerations walks back a bounded number
// of generations and reports the generation of each ancestor.
func ExampleDocument_AncestorsWithGenerations() {
	gedcomData := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME Grandpa /Example/
1 FAMS @F1@
0 @I2@ INDI
1 NAME Parent /Example/
1 FAMC @F1@
1 FAMS @F2@
0 @I3@ INDI
1 NAME Child /Example/
1 FAMC @F2@
1 FAMS @F3@
0 @I4@ INDI
1 NAME Grandchild /Example/
1 FAMC @F3@
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I2@
0 @F2@ FAM
1 HUSB @I2@
1 CHIL @I3@
0 @F3@ FAM
1 HUSB @I3@
1 CHIL @I4@
0 TRLR`

	doc, _ := decoder.Decode(strings.NewReader(gedcomData))

	// Parents and grandparents only: the great-grandparent is left out.
	for _, rel := range doc.AncestorsWithGenerations("@I4@", 2) {
		fmt.Println(rel.Generation, doc.GetIndividual(rel.XRef).Names[0].Full)
	}

	// Output:
	// 1 Child /Example/
	// 2 Parent /Example/
}

// ExampleDocument_Subset extracts a self-contained sub-document
// containing a person and everyone transitively referenced by them.
func ExampleDocument_Subset() {
	gedcomData := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME John /Smith/
1 FAMS @F1@
1 SOUR @S1@
0 @I2@ INDI
1 NAME Jane /Smith/
1 FAMS @F1@
0 @I99@ INDI
1 NAME Unrelated /Doe/
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
0 @S1@ SOUR
1 TITL Birth certificate
0 TRLR`

	doc, _ := decoder.Decode(strings.NewReader(gedcomData))

	// Subset including just John and everyone he references.
	sub, err := doc.Subset([]string{"@I1@"})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Records in subset: %d\n", len(sub.Records))

	// @I99@ is in the source but not referenced by @I1@'s closure.
	fmt.Printf("Unrelated included: %v\n", sub.GetIndividual("@I99@") != nil)
	fmt.Printf("Spouse included:    %v\n", sub.GetIndividual("@I2@") != nil)
	fmt.Printf("Source included:    %v\n", sub.GetSource("@S1@") != nil)

	// Output:
	// Records in subset: 4
	// Unrelated included: false
	// Spouse included:    true
	// Source included:    true
}

// ExampleIndividual_Descendants shows the convenience wrapper that
// resolves descendants to *Individual records.
func ExampleIndividual_Descendants() {
	gedcomData := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME Parent /Smith/
1 FAMS @F1@
0 @I2@ INDI
1 NAME Child /Smith/
1 FAMC @F1@
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I2@
0 TRLR`

	doc, _ := decoder.Decode(strings.NewReader(gedcomData))
	parent := doc.GetIndividual("@I1@")

	for _, child := range parent.Descendants(doc) {
		fmt.Println(child.Names[0].Full)
	}

	// Output:
	// Child /Smith/
}

// ExampleDate_Validate shows date validation.
func ExampleDate_Validate() {
	// Valid date
	validDate, _ := gedcom.ParseDate("28 FEB 2020")
	if err := validDate.Validate(); err == nil {
		fmt.Println("Feb 28, 2020 is valid")
	}

	// Invalid date (Feb 30 doesn't exist)
	invalidDate := &gedcom.Date{Day: 30, Month: 2, Year: 2020}
	if err := invalidDate.Validate(); err != nil {
		fmt.Println("Feb 30 is invalid")
	}

	// Output:
	// Feb 28, 2020 is valid
	// Feb 30 is invalid
}

// ExampleParseCoordinate shows parsing a single GEDCOM coordinate component
// to signed decimal degrees.
func ExampleParseCoordinate() {
	lat, _ := gedcom.ParseCoordinate("N42.3601")
	long, _ := gedcom.ParseCoordinate("W71.0589")
	fmt.Printf("lat=%.4f long=%.4f\n", lat, long)

	// Output:
	// lat=42.3601 long=-71.0589
}

// ExampleCoordinates_AsDecimal shows converting a place's Coordinates to
// signed decimal degrees with range validation.
func ExampleCoordinates_AsDecimal() {
	coords := &gedcom.Coordinates{Latitude: "S33.8688", Longitude: "E151.2093"}
	lat, long, err := coords.AsDecimal()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("lat=%.4f long=%.4f\n", lat, long)

	// Output:
	// lat=-33.8688 long=151.2093
}

// ExampleDocument_MinimumVersion shows choosing the lowest GEDCOM version that
// losslessly represents a document for version-aware export.
func ExampleDocument_MinimumVersion() {
	// A document using a GEDCOM 7.0-only feature (a negative event assertion).
	doc := &gedcom.Document{
		Records: []*gedcom.Record{
			{
				Type: gedcom.RecordTypeIndividual,
				Entity: &gedcom.Individual{
					Events: []*gedcom.Event{{Type: gedcom.EventBirth, IsNegative: true}},
				},
			},
		},
	}

	fmt.Println("requires 7.0:", doc.RequiresGEDCOM7())
	fmt.Println("minimum version:", doc.MinimumVersion())

	// Output:
	// requires 7.0: true
	// minimum version: 7.0
}

// ExampleParseDate_errors shows telling an absent date from a malformed one
// with errors.Is and the ErrEmptyDate and ErrInvalidDate sentinels.
func ExampleParseDate_errors() {
	for _, s := range []string{"", "25 DEC 2020", "32 FOO 1850"} {
		_, err := gedcom.ParseDate(s)
		switch {
		case errors.Is(err, gedcom.ErrEmptyDate):
			fmt.Printf("%q: no date\n", s)
		case errors.Is(err, gedcom.ErrInvalidDate):
			fmt.Printf("%q: malformed: %v\n", s, err)
		default:
			fmt.Printf("%q: ok\n", s)
		}
	}

	// Output:
	// "": no date
	// "25 DEC 2020": ok
	// "32 FOO 1850": malformed: invalid month code 'FOO' for Gregorian calendar
}

// ExampleParseLatitude_errors shows matching coordinate failures with
// errors.Is and the ErrEmptyCoordinate and ErrInvalidCoordinate sentinels.
func ExampleParseLatitude_errors() {
	for _, s := range []string{" ", "E42.3601", "N42.3601"} {
		_, err := gedcom.ParseLatitude(s)
		switch {
		case errors.Is(err, gedcom.ErrEmptyCoordinate):
			fmt.Printf("%q: no coordinate\n", s)
		case errors.Is(err, gedcom.ErrInvalidCoordinate):
			fmt.Printf("%q: malformed: %v\n", s, err)
		default:
			fmt.Printf("%q: ok\n", s)
		}
	}

	// Output:
	// " ": no coordinate
	// "E42.3601": malformed: latitude must use N/S direction, got "E42.3601"
	// "N42.3601": ok
}

// ExampleNewDocument builds a minimal GEDCOM 7.0 document from typed structs.
// AddRecord keeps XRefMap in step with Records, and a record with no Tags is
// encoded from its Entity.
func ExampleNewDocument() {
	doc := gedcom.NewDocument(gedcom.Version70)
	err := doc.AddRecord(&gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual,
		Entity: &gedcom.Individual{XRef: "@I1@", Sex: "F",
			Names: []*gedcom.PersonalName{{Full: "Ada /Lovelace/"}}}})
	if err != nil {
		log.Fatal(err)
	}
	if err := encoder.Encode(os.Stdout, doc); err != nil {
		log.Fatal(err)
	}
	// Output:
	// 0 HEAD
	// 1 GEDC
	// 2 VERS 7.0
	// 0 @I1@ INDI
	// 1 NAME Ada /Lovelace/
	// 1 SEX F
	// 0 TRLR
}

// pathExampleData is the input shared by the Record path helper examples.
const pathExampleData = `0 HEAD
1 GEDC
2 VERS 5.5.1
1 SOUR FamilyApp
2 VERS 4.2
0 @I1@ INDI
1 NAME John /Smith/
1 BIRT
2 DATE 1 JAN 1900
2 PLAC Boston, Massachusetts
3 MAP
4 LATI N42.36
4 LONG W71.06
1 RESI
2 PLAC Chicago, Illinois
1 RESI
2 PLAC Denver, Colorado
1 _UID 6B3F0D7C
0 TRLR`

// ExampleRecord_Find reads a structure from the raw tags by path, without a
// level-tracking loop.
func ExampleRecord_Find() {
	doc, err := decoder.Decode(strings.NewReader(pathExampleData))
	if err != nil {
		log.Fatal(err)
	}
	rec := doc.XRefMap["@I1@"]

	if plac := rec.Find("BIRT", "PLAC"); plac != nil {
		fmt.Println("Birth place:", plac.Value)
	}
	if uid := rec.Find("_UID"); uid != nil {
		fmt.Println("UID:", uid.Value)
	}

	// Output:
	// Birth place: Boston, Massachusetts
	// UID: 6B3F0D7C
}

// ExampleRecord_FindAll collects every tag at a path, in document order.
func ExampleRecord_FindAll() {
	doc, err := decoder.Decode(strings.NewReader(pathExampleData))
	if err != nil {
		log.Fatal(err)
	}
	rec := doc.XRefMap["@I1@"]

	for _, plac := range rec.FindAll("RESI", "PLAC") {
		fmt.Println("Residence:", plac.Value)
	}

	// Output:
	// Residence: Chicago, Illinois
	// Residence: Denver, Colorado
}

// ExampleRecord_Subtree returns a tag together with everything nested beneath
// it.
func ExampleRecord_Subtree() {
	doc, err := decoder.Decode(strings.NewReader(pathExampleData))
	if err != nil {
		log.Fatal(err)
	}
	rec := doc.XRefMap["@I1@"]

	for _, tag := range rec.Subtree(rec.Find("BIRT", "PLAC")) {
		fmt.Println(strings.TrimSpace(fmt.Sprint(tag.Level, " ", tag.Tag, " ", tag.Value)))
	}

	// Output:
	// 2 PLAC Boston, Massachusetts
	// 3 MAP
	// 4 LATI N42.36
	// 4 LONG W71.06
}

// ExampleRecord_FullValue reads a raw tag's value with its CONC line folded
// in, and SetFullValue replaces the value and its continuation lines while
// keeping the MAP beneath it.
func ExampleRecord_FullValue() {
	data := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 BIRT
2 PLAC Springfield, Sangamon Co
3 CONC unty, Illinois
3 MAP
4 LATI N39.8
4 LONG W89.6
0 TRLR`
	doc, err := decoder.Decode(strings.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	rec := doc.XRefMap["@I1@"]
	plac := rec.Find("BIRT", "PLAC")

	fmt.Println("Value:    ", plac.Value)
	fmt.Println("FullValue:", rec.FullValue(plac))

	rec.SetFullValue(plac, "Springfield,\nIllinois", doc.Header.Version)
	for _, tag := range rec.Subtree(plac) {
		fmt.Println(strings.TrimSpace(fmt.Sprint(tag.Level, " ", tag.Tag, " ", tag.Value)))
	}

	// Output:
	// Value:     Springfield, Sangamon Co
	// FullValue: Springfield, Sangamon County, Illinois
	// 2 PLAC Springfield,
	// 3 CONT Illinois
	// 3 MAP
	// 4 LATI N39.8
	// 4 LONG W89.6
}

// ExampleRecord_MoveSubstructure makes a person's second name the first,
// sets its TYPE, and removes its vendor tag, editing Record.Tags in place:
// every line the edits do not touch is kept, with its LineNumber.
func ExampleRecord_MoveSubstructure() {
	data := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME Ann /Example/
2 SOUR @S1@
1 NAME Annie /Example/
2 TYPE aka
2 _CUSTOM kept until removed
1 SEX F
0 TRLR`
	doc, err := decoder.Decode(strings.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	rec := doc.XRefMap["@I1@"]
	names := rec.FindAll("NAME")

	rec.MoveSubstructure(names[1], names[0])
	rec.SetChild(names[1], "TYPE", "birth", doc.Header.Version)
	rec.SetChild(names[1], "NICK", "Nan", doc.Header.Version)
	rec.RemoveChildren(names[1], "_CUSTOM")
	for _, tag := range rec.Tags {
		fmt.Println(strings.TrimSpace(fmt.Sprint(tag.Level, " ", tag.Tag, " ", tag.Value)))
	}

	// Output:
	// 1 NAME Annie /Example/
	// 2 TYPE birth
	// 2 NICK Nan
	// 1 NAME Ann /Example/
	// 2 SOUR @S1@
	// 1 SEX F
}

// ExampleRecord_MoveToParent hoists a citation from under SEX, where GEDCOM
// 7.0 does not permit one, to the record: its PAGE goes up a level with it.
// A second, identical citation is dropped rather than repeated.
func ExampleRecord_MoveToParent() {
	data := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 SEX M
2 SOUR @S1@
3 PAGE p. 4
1 BIRT
2 SOUR @S1@
3 PAGE p. 4
0 TRLR`
	doc, err := decoder.Decode(strings.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	rec := doc.XRefMap["@I1@"]

	fmt.Println(rec.MoveToParent(rec.Find("SEX", "SOUR"), nil, doc.Header.Version))
	fmt.Println(rec.MoveToParent(rec.Find("BIRT", "SOUR"), nil, doc.Header.Version))
	for _, tag := range rec.Tags {
		fmt.Println(strings.TrimSpace(fmt.Sprint(tag.Level, " ", tag.Tag, " ", tag.Value)))
	}

	// Output:
	// true false
	// false true
	// 1 SEX M
	// 1 BIRT
	// 1 SOUR @S1@
	// 2 PAGE p. 4
}

// ExampleHeader_Find reads a header structure by path.
func ExampleHeader_Find() {
	doc, err := decoder.Decode(strings.NewReader(pathExampleData))
	if err != nil {
		log.Fatal(err)
	}

	if vers := doc.Header.Find("SOUR", "VERS"); vers != nil {
		fmt.Println("Source version:", vers.Value)
	}

	// Output:
	// Source version: 4.2
}

// ExampleAgeAt shows the age range two partial dates allow.
func ExampleAgeAt() {
	birth, _ := gedcom.ParseDate("1850")
	death, _ := gedcom.ParseDate("12 MAR 1921")

	youngest, oldest, ok := gedcom.AgeAt(birth, death)
	fmt.Println(youngest, oldest, ok)

	birth, _ = gedcom.ParseDate("15 MAR 1920")
	death, _ = gedcom.ParseDate("14 MAR 1985")
	youngest, oldest, _ = gedcom.AgeAt(birth, death)
	fmt.Printf("exact: %v, age %d\n", youngest == oldest, youngest)

	// Output:
	// 70 71 true
	// exact: true, age 64
}

const relativesGEDCOM = `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Smith/
1 FAMS @F1@
1 FAMS @F2@
0 @I2@ INDI
1 NAME Mary /Jones/
1 FAMS @F1@
0 @I3@ INDI
1 NAME Ann /Brown/
1 FAMS @F2@
0 @I4@ INDI
1 NAME Tom /Smith/
1 FAMC @F1@
2 PEDI birth
0 @I5@ INDI
1 NAME Sue /Smith/
1 FAMC @F1@
2 PEDI adopted
0 @I6@ INDI
1 NAME Bob /Smith/
1 FAMC @F2@
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 CHIL @I4@
1 CHIL @I5@
0 @F2@ FAM
1 HUSB @I1@
1 WIFE @I3@
1 CHIL @I6@
0 TRLR`

// ExampleIndividual_ParentLinks tells birth and adoptive parents apart.
func ExampleIndividual_ParentLinks() {
	doc, _ := decoder.Decode(strings.NewReader(relativesGEDCOM))

	for _, link := range doc.GetIndividual("@I5@").ParentLinks(doc) {
		fmt.Printf("%s (%s, %s)\n", link.Individual.FullName(), link.Family.XRef, link.Pedigree)
	}

	// Output:
	// John /Smith/ (@F1@, adopted)
	// Mary /Jones/ (@F1@, adopted)
}

// ExampleIndividual_Siblings lists full and half siblings.
func ExampleIndividual_Siblings() {
	doc, _ := decoder.Decode(strings.NewReader(relativesGEDCOM))

	for _, sibling := range doc.GetIndividual("@I4@").Siblings(doc) {
		kind := "full"
		if sibling.Half {
			kind = "half"
		}
		fmt.Printf("%s: %s sibling via %s\n", sibling.Individual.FullName(), kind, sibling.Family.XRef)
	}

	// Output:
	// Sue /Smith/: full sibling via @F1@
	// Bob /Smith/: half sibling via @F2@
}

// ExampleIndividual_PresumedLiving tells the presumed living from the dead,
// with a fixed reference year so the result does not change over time.
func ExampleIndividual_PresumedLiving() {
	gedcomData := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME Ada /Example/
1 BIRT
2 DATE 1890
0 @I2@ INDI
1 NAME Ben /Example/
1 DEAT Y
0 @I3@ INDI
1 NAME Cal /Example/
1 BIRT
2 DATE 1990
0 @I4@ INDI
1 NAME Dee /Example/
0 TRLR`

	doc, _ := decoder.Decode(strings.NewReader(gedcomData))
	cfg := gedcom.LivingConfig{ReferenceYear: 2026} // MaxAge defaults to 110

	for _, ind := range doc.Individuals() {
		living, reason := ind.PresumedLiving(doc, cfg)
		fmt.Printf("%s: living=%v (%s)\n", ind.FullName(), living, reason)
	}

	// Output:
	// Ada /Example/: living=false (old-event)
	// Ben /Example/: living=false (death)
	// Cal /Example/: living=true (within-threshold)
	// Dee /Example/: living=true (no-dates)
}

// ExamplePlaceDetail_Parts pairs each part of a place name with the label its
// FORM states for that position. The empty county keeps its position, so the
// parts after it stay aligned with their labels.
func ExamplePlaceDetail_Parts() {
	place := &gedcom.PlaceDetail{
		Name: "Darmstadt, , Hessen, Germany",
		Form: "City, County, State, Country",
	}

	for _, part := range place.Parts("").Parts {
		fmt.Printf("%s: %q\n", part.Label, part.Name)
	}

	// Output:
	// City: "Darmstadt"
	// County: ""
	// State: "Hessen"
	// Country: "Germany"
}

// ExampleSplitPersonalName tells what a NAME value says apart from what its
// part lines say: Given holds the GIVN line, and SplitPersonalName on Full
// gives the value's own given name, surname and suffix.
func ExampleSplitPersonalName() {
	const input = `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Smith/ Jr.
2 GIVN Jon
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(input))
	if err != nil {
		log.Fatal(err)
	}
	name := doc.GetIndividual("@I1@").Name()

	given, surname, suffix := gedcom.SplitPersonalName(name.Full)
	fmt.Printf("value: %q %q %q\n", given, surname, suffix)
	fmt.Printf("GIVN:  %q\n", name.Given)

	// Output:
	// value: "John" "Smith" "Jr."
	// GIVN:  "Jon"
}

// ExampleSamePersonalName shows a pair of NAME values that are the same name
// and a pair that are not.
func ExampleSamePersonalName() {
	fmt.Println(gedcom.SamePersonalName("John /Smith/ Jr.", "john  smith, jr"))
	fmt.Println(gedcom.SamePersonalName("John /Smith/", "Jon /Smith/"))
	// Output:
	// true
	// false
}
