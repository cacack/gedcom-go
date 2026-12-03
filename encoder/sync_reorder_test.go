package encoder

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1015: SyncTags keeps each reordered structure's own raw lines, and
// refuses a reorder across tags rather than dropping it.

func TestSyncTagsReorderSameTag(t *testing.T) {
	t.Run("swapped RESI events keep their untyped lines", func(t *testing.T) {
		in := "0 @I1@ INDI\n1 NAME A /B/\n" +
			"1 RESI\n2 DATE 1920\n3 TIME 10:00\n2 PLAC Chicago\n3 FONE Shikago\n" +
			"1 RESI\n2 DATE 1910\n2 PLAC Boston\n"
		want := "0 @I1@ INDI\n1 NAME A /B/\n" +
			"1 RESI\n2 DATE 1910\n2 PLAC Boston\n" +
			"1 RESI\n2 DATE 1920\n3 TIME 10:00\n2 PLAC Chicago\n3 FONE Shikago\n"
		syncCase(t, in, func(doc *gedcom.Document) {
			indi := doc.Individuals()[0]
			swapSameType(t, indi, "RESI")
		}, want)
	})

	t.Run("swapped names keep their extension children", func(t *testing.T) {
		in := "0 @I1@ INDI\n" +
			"1 NAME John /Smith/\n2 _AKA Jack\n3 _APID 1,2::3\n" +
			"1 SEX M\n" +
			"1 NAME Johann /Schmidt/\n2 TYPE birth\n"
		want := "0 @I1@ INDI\n" +
			"1 NAME Johann /Schmidt/\n2 TYPE birth\n" +
			"1 SEX M\n" +
			"1 NAME John /Smith/\n2 _AKA Jack\n3 _APID 1,2::3\n"
		syncCase(t, in, func(doc *gedcom.Document) {
			names := doc.Individuals()[0].Names
			names[0], names[1] = names[1], names[0]
		}, want)
	})

	t.Run("moved and edited structure keeps its untyped lines", func(t *testing.T) {
		in := "0 @I1@ INDI\n" +
			"1 NAME A /One/\n2 _X 1\n" +
			"1 NAME B /Two/\n2 _X 2\n" +
			"1 NAME C /Three/\n2 _X 3\n"
		want := "0 @I1@ INDI\n" +
			"1 NAME C /Three/\n2 _X 3\n" +
			"1 NAME A /One/\n2 _X 1\n" +
			"1 NAME B /Two/\n2 NSFX Jr\n2 _X 2\n"
		syncCase(t, in, func(doc *gedcom.Document) {
			indi := doc.Individuals()[0]
			n := indi.Names
			n[1].Suffix = "Jr"
			indi.Names = []*gedcom.PersonalName{n[2], n[0], n[1]}
		}, want)
	})

	t.Run("reorder with a structure added fills the places, then follows them", func(t *testing.T) {
		in := "0 @I1@ INDI\n1 NAME A /One/\n2 _X 1\n1 SEX M\n1 NAME B /Two/\n2 _X 2\n"
		want := "0 @I1@ INDI\n1 NAME B /Two/\n2 _X 2\n1 SEX M\n1 NAME A /One/\n2 _X 1\n" +
			"1 NAME C /Three/\n2 GIVN C\n2 SURN Three\n"
		syncCase(t, in, func(doc *gedcom.Document) {
			indi := doc.Individuals()[0]
			n := indi.Names
			added := &gedcom.PersonalName{Full: "C /Three/", Given: "C", Surname: "Three"}
			indi.Names = []*gedcom.PersonalName{n[1], n[0], added}
		}, want)
	})

	t.Run("reorder with a structure added before another tag places it by its neighbors", func(t *testing.T) {
		in := "0 @I1@ INDI\n1 RESI\n2 PLAC Alpha\n3 _X 1\n1 BIRT\n2 DATE 1900\n1 RESI\n2 PLAC Beta\n3 _X 2\n"
		want := "0 @I1@ INDI\n1 RESI\n2 PLAC Beta\n3 _X 2\n1 RESI\n2 PLAC New\n" +
			"1 BIRT\n2 DATE 1900\n1 RESI\n2 PLAC Alpha\n3 _X 1\n"
		syncCase(t, in, func(doc *gedcom.Document) {
			indi := doc.Individuals()[0]
			e := indi.Events
			added := &gedcom.Event{Type: "RESI", PlaceDetail: &gedcom.PlaceDetail{Name: "New"}}
			indi.Events = []*gedcom.Event{e[2], added, e[1], e[0]}
		}, want)
	})

	t.Run("reorder with a structure removed empties the last place", func(t *testing.T) {
		in := "0 @I1@ INDI\n1 NAME A /One/\n2 _X 1\n1 SEX M\n1 NAME B /Two/\n2 _X 2\n1 NAME C /Three/\n2 _X 3\n"
		want := "0 @I1@ INDI\n1 NAME C /Three/\n2 _X 3\n1 SEX M\n1 NAME A /One/\n2 _X 1\n"
		syncCase(t, in, func(doc *gedcom.Document) {
			indi := doc.Individuals()[0]
			n := indi.Names
			indi.Names = []*gedcom.PersonalName{n[2], n[0]}
		}, want)
	})

	t.Run("an added attribute reads back where the typed fields hold it", func(t *testing.T) {
		in := "0 @I1@ INDI\n1 OCCU Smith\n1 EDUC School\n"
		want := "0 @I1@ INDI\n1 OCCU Smith\n1 EDUC School\n1 OCCU Tester\n"
		syncCase(t, in, func(doc *gedcom.Document) {
			indi := doc.Individuals()[0]
			indi.Attributes = append(indi.Attributes, &gedcom.Attribute{Type: "OCCU", Value: "Tester"})
		}, want)
	})
}

// TestSyncTagsReorderAcrossTags pins the documented answer for a reorder
// SyncTags cannot express: ErrSyncReorder, with the document unchanged.
func TestSyncTagsReorderAcrossTags(t *testing.T) {
	in := syncHead + "0 @I1@ INDI\n1 NAME A /B/\n1 BIRT\n2 DATE 1900\n1 DEAT\n2 DATE 1950\n0 TRLR\n"
	doc := decodeGEDCOM(t, in)
	indi := doc.Individuals()[0]
	indi.Events[0], indi.Events[1] = indi.Events[1], indi.Events[0]
	before := doc.Records[0].Tags

	err := SyncTags(doc)
	if !errors.Is(err, ErrSyncReorder) {
		t.Fatalf("SyncTags = %v, want ErrSyncReorder", err)
	}
	if !strings.Contains(err.Error(), "@I1@") {
		t.Errorf("error %q does not name the record", err)
	}
	var reorder *SyncReorderError
	if !errors.As(err, &reorder) || reorder.XRef != "@I1@" || reorder.Type != gedcom.RecordTypeIndividual {
		t.Errorf("SyncTags = %#v, want a *SyncReorderError naming INDI @I1@", err)
	}
	if !sameLines(doc.Records[0].Tags, before) {
		t.Error("SyncTags changed Tags though it returned an error")
	}
}

// swapSameType swaps the first two events or attributes of tag on indi.
func swapSameType(t *testing.T, indi *gedcom.Individual, tag string) {
	t.Helper()
	var ev []int
	for i, e := range indi.Events {
		if string(e.Type) == tag {
			ev = append(ev, i)
		}
	}
	if len(ev) >= 2 {
		indi.Events[ev[0]], indi.Events[ev[1]] = indi.Events[ev[1]], indi.Events[ev[0]]
		return
	}
	var at []int
	for i, a := range indi.Attributes {
		if string(a.Type) == tag {
			at = append(at, i)
		}
	}
	if len(at) < 2 {
		t.Fatalf("fewer than two %s structures", tag)
	}
	indi.Attributes[at[0]], indi.Attributes[at[1]] = indi.Attributes[at[1]], indi.Attributes[at[0]]
}

// reverseWithin reverses the order of the elements of s that share a key,
// leaving each key's places where they were.
func reverseWithin[T any](s []T, key func(T) string) {
	places := make(map[string][]int)
	var order []string
	for i, v := range s {
		k := key(v)
		if _, ok := places[k]; !ok {
			order = append(order, k)
		}
		places[k] = append(places[k], i)
	}
	for _, k := range order {
		idx := places[k]
		for i, j := 0, len(idx)-1; i < j; i, j = i+1, j-1 {
			s[idx[i]], s[idx[j]] = s[idx[j]], s[idx[i]]
		}
	}
}

// lineSet returns every record line of doc as its path from the record (each
// ancestor's tag and value) and its own level, tag, xref and value, sorted. The
// path makes a line moved under another structure count as lost.
func lineSet(doc *gedcom.Document) []string {
	var lines []string
	for _, rec := range doc.Records {
		var path []string // the lines above the current one, from level 1
		for _, tag := range rec.Tags {
			if tag == nil {
				continue
			}
			depth := max(tag.Level-1, 0)
			if depth < len(path) {
				path = path[:depth]
			}
			lines = append(lines, fmt.Sprintf("%s|%s|%d|%s|%s|%s",
				rec.XRef, strings.Join(path, "/"), tag.Level, tag.Tag, tag.XRef, tag.Value))
			path = append(path, tag.Tag+" "+tag.Value)
		}
	}
	slices.Sort(lines)
	return lines
}

// TestSyncTagsPermutationKeepsLines is the property the issue asks for: on
// every fixture, reversing each tag's structures within Events, Names and
// Attributes, then SyncTags, loses no raw line, and a full reversal of those
// slices either does the same or returns ErrSyncReorder.
func TestSyncTagsPermutationKeepsLines(t *testing.T) {
	// A corpus walk: skipped in -short mode, which PR CI uses on macOS and
	// Windows (#903). Ubuntu, main and Nightly run it in full.
	if testing.Short() {
		t.Skip("skipping corpus walk in -short mode")
	}
	paths, _ := filepath.Glob("../testdata/*/*.ged")
	more, _ := filepath.Glob("../testdata/*/*/*.ged")
	permuted, fullSynced, fullRefused := 0, 0, 0
	for _, path := range append(paths, more...) {
		if strings.Contains(path, "malformed") || filepath.Base(path) == "longsword.ged" {
			continue
		}
		for _, full := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/full=%t", path, full), func(t *testing.T) {
				data, err := os.ReadFile(path) // #nosec G304 -- path comes from the repo's own testdata
				if err != nil {
					t.Fatal(err)
				}
				doc, err := decoder.Decode(strings.NewReader(string(data)))
				if err != nil {
					t.Skipf("fixture does not decode: %v", err)
				}
				before := lineSet(doc)
				permuted += permute(doc, full)

				if err := SyncTags(doc); err != nil {
					switch {
					case errors.Is(err, ErrSyncBaseline) || errors.Is(err, ErrLineBreak):
						t.Skipf("fixture cannot be synced: %v", err)
					case full && errors.Is(err, ErrSyncReorder):
						fullRefused++
						return
					}
					t.Fatalf("SyncTags: %v", err)
				}
				if full {
					fullSynced++
				}
				after := lineSet(doc)
				if missing := lostLines(before, after); len(missing) > 0 {
					t.Errorf("%d raw lines lost, first %q", len(missing), missing[0])
				}
				once := encodeToString(t, doc)
				syncTags(t, doc)
				if twice := encodeToString(t, doc); twice != once {
					t.Errorf("second SyncTags changed the output:\n%s", firstDiff(once, twice))
				}
			})
		}
	}
	if permuted == 0 {
		t.Fatal("no fixture had a structure to permute")
	}
	// Neither outcome of a full reversal may be vacuous: some fixtures must
	// sync it and some must be refused it.
	if fullSynced == 0 || fullRefused == 0 {
		t.Errorf("full reversal synced %d fixtures and refused %d; want both above 0", fullSynced, fullRefused)
	}
}

// permute reverses the Events, Names and Attributes of every individual, and
// the Events of every family: within each tag, or with full the whole slice.
// It returns how many slices it changed.
func permute(doc *gedcom.Document, full bool) int {
	changed := 0
	// A 7.0 NO assertion shares its Type with the event, but is written as NO.
	eventKey := func(e *gedcom.Event) string { return fmt.Sprint(e.Type, e.IsNegative) }
	attrKey := func(a *gedcom.Attribute) string { return string(a.Type) }
	nameKey := func(*gedcom.PersonalName) string { return "" }
	if full {
		eventKey = func(*gedcom.Event) string { return "" }
		attrKey = func(*gedcom.Attribute) string { return "" }
	}
	count := func(n int) {
		if n > 1 {
			changed++
		}
	}
	for _, indi := range doc.Individuals() {
		count(len(indi.Events))
		count(len(indi.Names))
		count(len(indi.Attributes))
		reverseWithin(indi.Events, eventKey)
		reverseWithin(indi.Names, nameKey)
		reverseWithin(indi.Attributes, attrKey)
	}
	for _, fam := range doc.Families() {
		count(len(fam.Events))
		reverseWithin(fam.Events, eventKey)
	}
	return changed
}

// lostLines returns the lines of the sorted list before missing from the
// sorted list after, counting repeats.
func lostLines(before, after []string) []string {
	var lost []string
	i := 0
	for _, line := range before {
		for i < len(after) && after[i] < line {
			i++
		}
		if i < len(after) && after[i] == line {
			i++
			continue
		}
		lost = append(lost, line)
	}
	return lost
}
