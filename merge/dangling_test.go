package merge_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/merge"
	"github.com/cacack/gedcom-go/v3/validator"
)

// danglingP1 and danglingP2 are the fixture of #925: p2's person points at
// family @F9@, which p2 does not define and p1 does.
const (
	danglingHead = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n"
	danglingP1   = danglingHead +
		"0 @I1@ INDI\n1 NAME Ann /Example/\n1 FAMS @F9@\n" +
		"0 @F9@ FAM\n1 WIFE @I1@\n0 TRLR\n"
	danglingP2 = danglingHead +
		"0 @I1@ INDI\n1 NAME Bob /Sample/\n1 FAMC @F9@\n0 TRLR\n"
)

// assertStillDangling checks that doc2's person, at xref in out, points at
// a family out does not define (so not doc1's @F9@), and that validating
// out still reports the broken FAMC.
func assertStillDangling(t *testing.T, out *gedcom.Document, xref string) {
	t.Helper()
	famc := rawValue(t, out, xref, "FAMC")
	if famc == "@F9@" {
		t.Fatalf("doc2's FAMC resolves to doc1's @F9@")
	}
	if out.GetRecord(famc) != nil {
		t.Errorf("doc2's FAMC %s names a record; want it dangling", famc)
	}
	if ind := out.GetIndividual(xref); ind == nil || len(ind.ChildInFamilies) != 1 ||
		ind.ChildInFamilies[0].FamilyXRef != famc {
		t.Errorf("typed FAMC not rewritten to %s: %+v", famc, ind)
	}
	if got := rawValue(t, out, "@I1@", "FAMS"); got != "@F9@" {
		t.Errorf("doc1 FAMS = %q, want @F9@", got)
	}
	found := false
	for _, e := range validator.New().Validate(out) {
		if strings.Contains(e.Error(), famc) {
			found = true
		}
	}
	if !found {
		t.Errorf("validation of the result does not report the dangling %s", famc)
	}
}

// TestCombine_DanglingPointer_Strategies pins #925 for the strategies that
// rename only collisions: the dangling @F9@ is renamed with doc2.
func TestCombine_DanglingPointer_Strategies(t *testing.T) {
	tests := []struct {
		name    string
		opts    merge.CombineOptions
		person  string
		mapping map[string]string
	}{
		{
			name:    "PrefixDoc2",
			opts:    merge.CombineOptions{CollisionStrategy: merge.PrefixDoc2, Prefix: "B_"},
			person:  "@B_I1@",
			mapping: map[string]string{"@I1@": "@B_I1@", "@F9@": "@B_F9@"},
		},
		{
			name:    "RenumberDoc2",
			opts:    merge.CombineOptions{CollisionStrategy: merge.RenumberDoc2},
			person:  "@I2@",
			mapping: map[string]string{"@I1@": "@I2@", "@F9@": "@F10@"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p1 := decodePrefixAll(t, danglingP1)
			p2 := decodePrefixAll(t, danglingP2)
			out, report, err := merge.Combine(p1, p2, tt.opts)
			if err != nil {
				t.Fatalf("Combine: %v", err)
			}
			if !reflect.DeepEqual(report.RemappedXRefs, tt.mapping) {
				t.Errorf("RemappedXRefs = %v, want %v", report.RemappedXRefs, tt.mapping)
			}
			assertStillDangling(t, out, tt.person)
			if got := rawValue(t, p2, "@I1@", "FAMC"); got != "@F9@" {
				t.Errorf("input doc2 was mutated: FAMC = %q", got)
			}
		})
	}
}

// TestCombine_DanglingPointer_RemapThenCombine pins #925 for a caller that
// prefixes doc2 with RemapXRefs and then combines with ErrorOnCollision.
func TestCombine_DanglingPointer_RemapThenCombine(t *testing.T) {
	p1 := decodePrefixAll(t, danglingP1)
	p2 := decodePrefixAll(t, danglingP2)
	remapped, mapping, err := merge.RemapXRefs(p2, func(old string) string { return "@B_" + old[1:] })
	if err != nil {
		t.Fatalf("RemapXRefs: %v", err)
	}
	want := map[string]string{"@I1@": "@B_I1@", "@F9@": "@B_F9@"}
	if !reflect.DeepEqual(mapping, want) {
		t.Errorf("mapping = %v, want %v", mapping, want)
	}
	out, _, err := merge.Combine(p1, remapped, merge.CombineOptions{})
	if err != nil {
		t.Fatalf("Combine: %v", err)
	}
	assertStillDangling(t, out, "@B_I1@")
}

// TestCombine_DanglingPointer_Zip pins that ZipSharedXRefs is unchanged: a
// shared XRef is the same record by design, so doc2's @F9@ joins doc1's.
func TestCombine_DanglingPointer_Zip(t *testing.T) {
	p1 := decodePrefixAll(t, danglingP1)
	p2 := decodePrefixAll(t, danglingHead+"0 @I2@ INDI\n1 NAME Bob /Sample/\n1 FAMC @F9@\n0 TRLR\n")
	out, report, err := merge.Combine(p1, p2, merge.CombineOptions{CollisionStrategy: merge.ZipSharedXRefs})
	if err != nil {
		t.Fatalf("Combine: %v", err)
	}
	if len(report.RemappedXRefs) != 0 {
		t.Errorf("RemappedXRefs = %v, want none", report.RemappedXRefs)
	}
	if got := rawValue(t, out, "@I2@", "FAMC"); got != "@F9@" {
		t.Errorf("FAMC = %q, want @F9@", got)
	}
}

// TestCombine_DanglingPointer_LeftAloneWhenDoc1Lacks pins that PrefixDoc2
// and RenumberDoc2 rename a dangling pointer only when doc1 defines its XRef.
func TestCombine_DanglingPointer_LeftAloneWhenDoc1Lacks(t *testing.T) {
	p1 := decodePrefixAll(t, danglingHead+"0 @I1@ INDI\n0 TRLR\n")
	p2 := decodePrefixAll(t, danglingP2)
	for _, opts := range []merge.CombineOptions{
		{CollisionStrategy: merge.PrefixDoc2, Prefix: "B_"},
		{CollisionStrategy: merge.RenumberDoc2},
	} {
		out, report, err := merge.Combine(p1, p2, opts)
		if err != nil {
			t.Fatalf("Combine(%v): %v", opts.CollisionStrategy, err)
		}
		if _, ok := report.RemappedXRefs["@F9@"]; ok {
			t.Errorf("strategy %v renamed @F9@: %v", opts.CollisionStrategy, report.RemappedXRefs)
		}
		person := report.RemappedXRefs["@I1@"]
		if got := rawValue(t, out, person, "FAMC"); got != "@F9@" {
			t.Errorf("strategy %v FAMC = %q, want @F9@", opts.CollisionStrategy, got)
		}
	}
}

// TestCombine_DanglingPointer_PrefixCollision pins that under PrefixDoc2 a
// renamed dangling pointer may not land on a doc1 record.
func TestCombine_DanglingPointer_PrefixCollision(t *testing.T) {
	p1 := decodePrefixAll(t, danglingP1[:len(danglingP1)-len("0 TRLR\n")]+"0 @B_F9@ FAM\n0 TRLR\n")
	p2 := decodePrefixAll(t, danglingHead+"0 @I2@ INDI\n1 FAMC @F9@\n0 TRLR\n")
	_, _, err := merge.Combine(p1, p2, merge.CombineOptions{CollisionStrategy: merge.PrefixDoc2, Prefix: "B_"})
	var cerr *merge.CombineError
	if !errors.As(err, &cerr) {
		t.Fatalf("err = %v, want *CombineError", err)
	}
	if cerr.Kind != "prefix-collision" || !reflect.DeepEqual(cerr.Colliding, []string{"@B_F9@"}) {
		t.Errorf("Kind = %q, Colliding = %q, want prefix-collision [@B_F9@]", cerr.Kind, cerr.Colliding)
	}
}

// TestCombine_DanglingPointer_PrefixTakenInDoc2 pins that under PrefixDoc2 a
// colliding record is not prefixed to a name doc2 already uses: neither a
// record's nor a dangling pointer's, which would then resolve to the renamed
// record. Combine fails with ErrInvalidRemap.
func TestCombine_DanglingPointer_PrefixTakenInDoc2(t *testing.T) {
	p1 := decodePrefixAll(t, danglingHead+"0 @I1@ INDI\n0 TRLR\n")
	for name, src := range map[string]string{
		"dangling pointer": danglingHead + "0 @I1@ INDI\n0 @I2@ INDI\n1 ASSO @B_I1@\n2 RELA Friend\n0 TRLR\n",
		"record":           danglingHead + "0 @I1@ INDI\n0 @B_I1@ INDI\n0 TRLR\n",
	} {
		p2 := decodePrefixAll(t, src)
		_, _, err := merge.Combine(p1, p2, merge.CombineOptions{CollisionStrategy: merge.PrefixDoc2, Prefix: "B_"})
		var rerr *merge.RemapError
		if !errors.Is(err, merge.ErrInvalidRemap) || !errors.As(err, &rerr) || rerr.New != "@B_I1@" {
			t.Errorf("%s: err = %v, want a *RemapError for @B_I1@", name, err)
		}
	}
}

// TestCombine_DanglingPointer_RenumberSkipsDanglingNames pins that
// RenumberDoc2 never gives a renumbered record the name of a pointer doc2
// leaves dangling.
func TestCombine_DanglingPointer_RenumberSkipsDanglingNames(t *testing.T) {
	p1 := decodePrefixAll(t, danglingHead+"0 @I1@ INDI\n0 TRLR\n")
	p2 := decodePrefixAll(t, danglingHead+"0 @I1@ INDI\n1 ASSO @I5@\n2 RELA Friend\n0 TRLR\n")
	_, report, err := merge.Combine(p1, p2, merge.CombineOptions{CollisionStrategy: merge.RenumberDoc2})
	if err != nil {
		t.Fatalf("Combine: %v", err)
	}
	if got := report.RemappedXRefs["@I1@"]; got != "@I6@" {
		t.Errorf("@I1@ renumbered to %s, want @I6@ (past the dangling @I5@)", got)
	}
}

// TestRemapXRefs_DanglingPointer pins that RemapXRefs passes a dangling
// pointer to transform and rewrites the pointers to it.
func TestRemapXRefs_DanglingPointer(t *testing.T) {
	doc := decodePrefixAll(t, danglingP2)
	var seen []string
	out, mapping, err := merge.RemapXRefs(doc, func(old string) string {
		seen = append(seen, old)
		return "@X" + old[1:]
	})
	if err != nil {
		t.Fatalf("RemapXRefs: %v", err)
	}
	if !reflect.DeepEqual(seen, []string{"@I1@", "@F9@"}) {
		t.Errorf("transform saw %v, want records then dangling pointers", seen)
	}
	if mapping["@F9@"] != "@XF9@" {
		t.Errorf("mapping = %v", mapping)
	}
	if got := rawValue(t, out, "@XI1@", "FAMC"); got != "@XF9@" {
		t.Errorf("FAMC = %q, want @XF9@", got)
	}
}

// doc1DanglingP1 is the fixture of #1036: doc1's person is a child of @F2@,
// which doc1 does not define, as after a privacy-filtered export.
const doc1DanglingP1 = danglingHead +
	"0 @I1@ INDI\n1 NAME Ann /Example/\n1 FAMS @F1@\n1 FAMC @F2@\n" +
	"0 @F1@ FAM\n1 WIFE @I1@\n0 TRLR\n"

// assertDoc1StillDangling checks that doc1's FAMC @F2@ names no record of out
// and that validating out still reports it.
func assertDoc1StillDangling(t *testing.T, out *gedcom.Document) {
	t.Helper()
	if got := rawValue(t, out, "@I1@", "FAMC"); got != "@F2@" {
		t.Fatalf("doc1 FAMC = %q, want @F2@", got)
	}
	if rec := out.GetRecord("@F2@"); rec != nil {
		t.Errorf("doc1's dangling FAMC @F2@ resolves to a doc2 record")
	}
	found := false
	for _, issue := range validator.NewReferenceValidator().Validate(out) {
		if issue.Code == validator.CodeOrphanedFAMC && issue.RelatedXRef == "@F2@" {
			found = true
		}
	}
	if !found {
		t.Errorf("validation of the result does not report doc1's dangling @F2@")
	}
}

// TestCombine_Doc1DanglingPointer pins #1036: no strategy that renames doc2
// gives a doc2 record the XRef doc1 points at but does not define, and one
// that does not lists the binding in CombineReport.BoundDanglingXRefs.
func TestCombine_Doc1DanglingPointer(t *testing.T) {
	prefix := merge.CombineOptions{CollisionStrategy: merge.PrefixDoc2, Prefix: "B_"}
	renumber := merge.CombineOptions{CollisionStrategy: merge.RenumberDoc2}
	tests := []struct {
		name    string
		doc2    string
		opts    merge.CombineOptions
		mapping map[string]string
	}{
		{
			name:    "renumbered past doc1's dangling XRef",
			doc2:    danglingHead + "0 @I1@ INDI\n0 @F1@ FAM\n0 TRLR\n",
			opts:    renumber,
			mapping: map[string]string{"@I1@": "@I2@", "@F1@": "@F3@"},
		},
		{
			name:    "RenumberDoc2 renames a doc2 record doc1 dangles to",
			doc2:    danglingHead + "0 @I2@ INDI\n1 FAMS @F2@\n0 @F2@ FAM\n1 HUSB @I2@\n0 TRLR\n",
			opts:    renumber,
			mapping: map[string]string{"@F2@": "@F3@"},
		},
		{
			name:    "PrefixDoc2 renames a doc2 record doc1 dangles to",
			doc2:    danglingHead + "0 @I2@ INDI\n1 FAMS @F2@\n0 @F2@ FAM\n1 HUSB @I2@\n0 TRLR\n",
			opts:    prefix,
			mapping: map[string]string{"@F2@": "@B_F2@"},
		},
		{
			name:    "PrefixAllDoc2 renames every doc2 record",
			doc2:    danglingHead + "0 @F2@ FAM\n0 TRLR\n",
			opts:    prefixAllOpts("B_"),
			mapping: map[string]string{"@F2@": "@B_F2@"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, report, err := merge.Combine(decodePrefixAll(t, doc1DanglingP1), decodePrefixAll(t, tt.doc2), tt.opts)
			if err != nil {
				t.Fatalf("Combine: %v", err)
			}
			if !reflect.DeepEqual(report.RemappedXRefs, tt.mapping) {
				t.Errorf("RemappedXRefs = %v, want %v", report.RemappedXRefs, tt.mapping)
			}
			if len(report.BoundDanglingXRefs) != 0 {
				t.Errorf("BoundDanglingXRefs = %v, want none", report.BoundDanglingXRefs)
			}
			assertDoc1StillDangling(t, out)
		})
	}
}

// TestCombine_BoundDanglingXRefs pins #1036 for the cases no strategy renames
// around: each lists the XRef a dangling pointer binds to in the report.
func TestCombine_BoundDanglingXRefs(t *testing.T) {
	tests := []struct {
		name  string
		doc1  string
		doc2  string
		opts  merge.CombineOptions
		bound []string
	}{
		{
			name:  "ErrorOnCollision binds doc1's dangling pointer",
			doc1:  doc1DanglingP1,
			doc2:  danglingHead + "0 @F2@ FAM\n0 TRLR\n",
			bound: []string{"@F2@"},
		},
		{
			name:  "ErrorOnCollision binds doc2's dangling pointer",
			doc1:  danglingHead + "0 @F9@ FAM\n0 TRLR\n",
			doc2:  danglingHead + "0 @I2@ INDI\n1 FAMC @F9@\n0 TRLR\n",
			bound: []string{"@F9@"},
		},
		{
			name:  "PrefixAllDoc2 binds doc1's pointer to a prefixed XRef",
			doc1:  danglingHead + "0 @I1@ INDI\n1 FAMC @B_F2@\n0 TRLR\n",
			doc2:  danglingHead + "0 @F2@ FAM\n0 TRLR\n",
			opts:  prefixAllOpts("B_"),
			bound: []string{"@B_F2@"},
		},
		{
			name:  "PrefixDoc2 binds doc1's pointer to a prefixed XRef",
			doc1:  danglingHead + "0 @F2@ FAM\n0 @I1@ INDI\n1 FAMC @B_F2@\n0 TRLR\n",
			doc2:  danglingHead + "0 @F2@ FAM\n0 TRLR\n",
			opts:  merge.CombineOptions{CollisionStrategy: merge.PrefixDoc2, Prefix: "B_"},
			bound: []string{"@B_F2@"},
		},
		{
			name: "ZipSharedXRefs binds by design and lists nothing",
			doc1: doc1DanglingP1,
			doc2: danglingHead + "0 @F2@ FAM\n0 TRLR\n",
			opts: merge.CombineOptions{CollisionStrategy: merge.ZipSharedXRefs},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, report, err := merge.Combine(decodePrefixAll(t, tt.doc1), decodePrefixAll(t, tt.doc2), tt.opts)
			if err != nil {
				t.Fatalf("Combine: %v", err)
			}
			if !reflect.DeepEqual(report.BoundDanglingXRefs, tt.bound) {
				t.Errorf("BoundDanglingXRefs = %v, want %v", report.BoundDanglingXRefs, tt.bound)
			}
		})
	}
}
