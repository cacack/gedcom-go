package validator

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1030: a person who is their own ancestor.

func TestAncestryCycle(t *testing.T) {
	tests := []struct {
		name string
		file string
		want []string
	}{
		{
			"husband and child of the same family",
			"0 @I1@ INDI\n1 FAMS @F1@\n1 FAMC @F1@\n0 @F1@ FAM\n1 HUSB @I1@\n1 CHIL @I1@\n",
			[]string{"ERROR ANCESTRY_CYCLE @I1@ -> @I1@ line 5"},
		},
		{
			// Two men, each the father of the other, as in longsword.ged.
			"two-person cycle",
			"0 @I1@ INDI\n1 FAMS @F1@\n1 FAMC @F2@\n" +
				"0 @I2@ INDI\n1 FAMS @F2@\n1 FAMC @F1@\n" +
				"0 @F1@ FAM\n1 HUSB @I1@\n1 CHIL @I2@\n" +
				"0 @F2@ FAM\n1 HUSB @I2@\n1 CHIL @I1@\n",
			[]string{"ERROR ANCESTRY_CYCLE @I1@ -> @I2@ line 5", "ERROR ANCESTRY_CYCLE @I2@ -> @I1@ line 8"},
		},
		{
			// @I3@ is the child of @I1@, whose grandparent he is; @I4@
			// descends from the cycle and is not on it.
			"three-generation cycle with a descendant",
			"0 @I1@ INDI\n1 FAMS @F1@\n1 FAMC @F3@\n" +
				"0 @I2@ INDI\n1 FAMS @F2@\n1 FAMC @F1@\n" +
				"0 @I3@ INDI\n1 FAMS @F3@\n1 FAMS @F4@\n1 FAMC @F2@\n" +
				"0 @I4@ INDI\n1 FAMC @F4@\n" +
				"0 @F1@ FAM\n1 HUSB @I1@\n1 CHIL @I2@\n" +
				"0 @F2@ FAM\n1 HUSB @I2@\n1 CHIL @I3@\n" +
				"0 @F3@ FAM\n1 HUSB @I3@\n1 CHIL @I1@\n" +
				"0 @F4@ FAM\n1 HUSB @I3@\n1 CHIL @I4@\n",
			[]string{
				"ERROR ANCESTRY_CYCLE @I1@ -> @I3@ line 5",
				"ERROR ANCESTRY_CYCLE @I2@ -> @I1@ line 8",
				"ERROR ANCESTRY_CYCLE @I3@ -> @I2@ line 11",
			},
		},
		{
			"ordinary pedigree with a cousin marriage",
			"0 @I1@ INDI\n1 FAMS @F1@\n" +
				"0 @I2@ INDI\n1 FAMC @F1@\n1 FAMS @F2@\n" +
				"0 @I3@ INDI\n1 FAMC @F1@\n1 FAMS @F3@\n" +
				"0 @I4@ INDI\n1 FAMC @F2@\n1 FAMS @F4@\n" +
				"0 @I5@ INDI\n1 FAMC @F3@\n1 FAMS @F4@\n" +
				"0 @I6@ INDI\n1 FAMC @F4@\n" +
				"0 @F1@ FAM\n1 HUSB @I1@\n1 CHIL @I2@\n1 CHIL @I3@\n" +
				"0 @F2@ FAM\n1 HUSB @I2@\n1 CHIL @I4@\n" +
				"0 @F3@ FAM\n1 WIFE @I3@\n1 CHIL @I5@\n" +
				"0 @F4@ FAM\n1 HUSB @I4@\n1 WIFE @I5@\n1 CHIL @I6@\n",
			nil,
		},
		{
			// The child side records the link, the family does not.
			"one-sided link",
			"0 @I1@ INDI\n1 FAMS @F1@\n1 FAMC @F1@\n0 @F1@ FAM\n1 HUSB @I1@\n",
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeRecords(t, tt.file)
			assertKeys(t, issueKeys(New().ValidateAll(doc), CodeAncestryCycle), tt.want...)
		})
	}
}

// TestAncestryCycle_NotInValidateIndividual pins that the cycle check needs
// the whole document: ValidateIndividual does not run it.
func TestAncestryCycle_NotInValidateIndividual(t *testing.T) {
	doc := decodeRecords(t, "0 @I1@ INDI\n1 FAMS @F1@\n1 FAMC @F1@\n0 @F1@ FAM\n1 HUSB @I1@\n1 CHIL @I1@\n")
	v := NewDateLogicValidator(nil)
	if got := issueKeys(v.ValidateIndividual(doc, doc.GetIndividual("@I1@")), CodeAncestryCycle); got != nil {
		t.Errorf("ValidateIndividual: %v", got)
	}
	if got := issueKeys(v.Validate(doc), CodeAncestryCycle); len(got) != 1 {
		t.Errorf("Validate: %v, want one", got)
	}
}

// TestAncestryCycle_DuplicateXRef pins that a second record with a taken XRef
// is not a node of its own: the first record speaks for the XRef.
func TestAncestryCycle_DuplicateXRef(t *testing.T) {
	self := &gedcom.Individual{XRef: "@I1@",
		ChildInFamilies:  []gedcom.FamilyLink{{FamilyXRef: "@F1@"}},
		SpouseInFamilies: []gedcom.FamilyLink{{FamilyXRef: "@F1@"}}}
	doc := makeDocument([]*gedcom.Individual{self}, []*gedcom.Family{
		{XRef: "@F1@", Husband: "@I1@", Children: []string{"@I1@"}},
	})
	doc.Records = append(doc.Records, &gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual,
		Entity: &gedcom.Individual{XRef: "@I1@"}})
	assertKeys(t, issueKeys(checkAncestryCycles(context.Background(), doc), CodeAncestryCycle),
		"ERROR ANCESTRY_CYCLE @I1@ -> @I1@ line 0")
}

func TestAncestryCycle_Cancelled(t *testing.T) {
	doc := decodeRecords(t, "0 @I1@ INDI\n1 FAMS @F1@\n1 FAMC @F1@\n0 @F1@ FAM\n1 HUSB @I1@\n1 CHIL @I1@\n")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := checkAncestryCycles(ctx, doc); got != nil {
		t.Errorf("cancelled: %v", got)
	}
	if got := checkAncestryCycles(context.Background(), nil); got != nil {
		t.Errorf("nil document: %v", got)
	}
}

// TestAncestryCycle_DeepPedigree pins that a long chain, and a cycle closing
// it, are walked without recursion.
func TestAncestryCycle_DeepPedigree(t *testing.T) {
	const n = 20000
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "0 @I%d@ INDI\n1 FAMC @F%d@\n", i, i)
		if i > 1 {
			fmt.Fprintf(&b, "1 FAMS @F%d@\n", i-1)
		}
	}
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "0 @F%d@ FAM\n1 CHIL @I%d@\n", i, i)
		if i < n {
			fmt.Fprintf(&b, "1 HUSB @I%d@\n", i+1)
		}
	}
	doc := decodeRecords(t, b.String())
	if got := checkAncestryCycles(context.Background(), doc); got != nil {
		t.Fatalf("chain: %d issues", len(got))
	}

	// Make @I1@ the father of the oldest, @In@: every person is on the cycle.
	doc.GetFamily(fmt.Sprintf("@F%d@", n)).Husband = "@I1@"
	first := doc.GetIndividual("@I1@")
	first.SpouseInFamilies = append(first.SpouseInFamilies, gedcom.FamilyLink{FamilyXRef: fmt.Sprintf("@F%d@", n)})
	if got := checkAncestryCycles(context.Background(), doc); len(got) != n {
		t.Fatalf("cycle: %d issues, want %d", len(got), n)
	}
}
