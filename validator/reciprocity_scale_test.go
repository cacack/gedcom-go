package validator

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/scalecheck"
)

// largeFamilyDoc builds a document with one family @F1@ of n reciprocated
// children: CHIL on the family and a FAMC on each child.
func largeFamilyDoc(n int) *gedcom.Document {
	doc := &gedcom.Document{XRefMap: map[string]*gedcom.Record{}}
	add := func(xref string, typ gedcom.RecordType, entity interface{}) {
		rec := &gedcom.Record{XRef: xref, Type: typ, Entity: entity}
		doc.Records = append(doc.Records, rec)
		doc.XRefMap[xref] = rec
	}
	fam := &gedcom.Family{XRef: "@F1@", Children: make([]string, n)}
	for k := range fam.Children {
		fam.Children[k] = fmt.Sprintf("@C%d@", k)
		add(fam.Children[k], gedcom.RecordTypeIndividual, &gedcom.Individual{
			XRef:            fam.Children[k],
			ChildInFamilies: []gedcom.FamilyLink{{FamilyXRef: "@F1@"}},
		})
	}
	add("@F1@", gedcom.RecordTypeFamily, fam)
	return doc
}

// TestReferenceValidator_LinearInFamilySize guards that the FAMC and CHIL
// reciprocity checks stay linear in a family's size. The measurement is
// scalecheck.Linear's: one validation of a large family against as many
// validations of a small one as make up the same number of children.
func TestReferenceValidator_LinearInFamilySize(t *testing.T) {
	scalecheck.Linear(t, "Validate", 2000, 32000, func(n int) func() {
		doc := largeFamilyDoc(n)
		return func() {
			if issues := NewReferenceValidator().Validate(doc); len(issues) != 0 {
				t.Fatalf("Validate reported %d issues on a reciprocated family, want 0", len(issues))
			}
		}
	})
}

// manyFamilyLinksDoc builds a document whose individual @P@ is a reciprocated
// spouse in n families and @C@ a reciprocated child in each of them.
func manyFamilyLinksDoc(n int) *gedcom.Document {
	doc := &gedcom.Document{XRefMap: map[string]*gedcom.Record{}}
	add := func(xref string, typ gedcom.RecordType, entity interface{}) {
		rec := &gedcom.Record{XRef: xref, Type: typ, Entity: entity}
		doc.Records = append(doc.Records, rec)
		doc.XRefMap[xref] = rec
	}
	p := &gedcom.Individual{XRef: "@P@"}
	c := &gedcom.Individual{XRef: "@C@"}
	for k := range n {
		xref := fmt.Sprintf("@F%d@", k)
		p.SpouseInFamilies = append(p.SpouseInFamilies, gedcom.FamilyLink{FamilyXRef: xref})
		c.ChildInFamilies = append(c.ChildInFamilies, gedcom.FamilyLink{FamilyXRef: xref})
		add(xref, gedcom.RecordTypeFamily, &gedcom.Family{XRef: xref, Husband: "@P@", Children: []string{"@C@"}})
	}
	add("@P@", gedcom.RecordTypeIndividual, p)
	add("@C@", gedcom.RecordTypeIndividual, c)
	return doc
}

// TestReferenceValidator_LinearInFamilyLinks guards that the reciprocity
// checks stay linear in one individual's FAMS and FAMC links (#1055): each
// FAMS, FAMC, HUSB and CHIL check once rescanned all of them.
func TestReferenceValidator_LinearInFamilyLinks(t *testing.T) {
	scalecheck.Linear(t, "Validate", 2000, 32000, func(n int) func() {
		doc := manyFamilyLinksDoc(n)
		return func() {
			if issues := NewReferenceValidator().Validate(doc); len(issues) != 0 {
				t.Fatalf("Validate reported %d issues on reciprocated links, want 0", len(issues))
			}
		}
	})
}

func BenchmarkReferenceValidator_LargeFamily(b *testing.B) {
	doc := largeFamilyDoc(40000)
	v := NewReferenceValidator()
	b.ResetTimer()
	for b.Loop() {
		_ = v.Validate(doc)
	}
}

// TestValidateAll_LinearInRecordSize guards that ValidateAll stays linear in
// the lines of one record full of pointers (#1051): each unresolved typed
// pointer once had its line looked for through the whole record. The family
// holds n CHIL lines, half naming no record and half the one child.
func TestValidateAll_LinearInRecordSize(t *testing.T) {
	scalecheck.Linear(t, "ValidateAll", 6250, 100000, func(n int) func() {
		var b strings.Builder
		b.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n0 @I1@ INDI\n1 FAMC @F1@\n0 @F1@ FAM\n")
		for i := range n / 2 {
			fmt.Fprintf(&b, "1 CHIL @I%d@\n1 CHIL @I1@\n", i+2)
		}
		b.WriteString("0 TRLR\n")
		doc, err := decoder.Decode(strings.NewReader(b.String()))
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		v := New()
		return func() {
			if issues := v.ValidateAll(doc); len(issues) < n/2 {
				t.Fatalf("ValidateAll reported %d issues, want at least %d", len(issues), n/2)
			}
		}
	})
}
