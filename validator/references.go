// references.go provides enhanced orphaned reference detection with typed validation
// for all GEDCOM cross-reference types.
//
// This module validates that all cross-references in a GEDCOM document point to
// existing records. It provides granular detection for different reference types:
// FAMC (child-in-family), FAMS (spouse-in-family), HUSB, WIFE, CHIL, and SOUR.
// It also reports a family link only one side records (a FAMS, FAMC, HUSB,
// WIFE or CHIL whose target exists but does not point back).

package validator

import (
	"fmt"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// ReferenceType represents the type of cross-reference being validated.
type ReferenceType string

const (
	// RefTypeFAMC is a child-in-family reference (Individual.ChildInFamilies).
	RefTypeFAMC ReferenceType = "FAMC"

	// RefTypeFAMS is a spouse-in-family reference (Individual.SpouseInFamilies).
	RefTypeFAMS ReferenceType = "FAMS"

	// RefTypeHUSB is a husband reference (Family.Husband).
	RefTypeHUSB ReferenceType = "HUSB"

	// RefTypeWIFE is a wife reference (Family.Wife).
	RefTypeWIFE ReferenceType = "WIFE"

	// RefTypeCHIL is a child reference (Family.Children).
	RefTypeCHIL ReferenceType = "CHIL"

	// RefTypeSOUR is a source reference (SourceCitation.SourceXRef).
	RefTypeSOUR ReferenceType = "SOUR"
)

// ReferenceValidator provides typed validation of cross-references in GEDCOM documents.
// It detects orphaned references (references to non-existent records) and
// family links the other record does not reciprocate (the Unreciprocated*
// codes), and provides detailed diagnostics including the reference type and
// field location.
type ReferenceValidator struct{}

// NewReferenceValidator creates a new ReferenceValidator.
func NewReferenceValidator() *ReferenceValidator {
	return &ReferenceValidator{}
}

// Validate checks all cross-references in the document and returns issues for
// any orphaned references and non-reciprocated family links found. Each issue
// includes the specific reference type and detailed context about where the
// pointer was found.
func (v *ReferenceValidator) Validate(doc *gedcom.Document) []Issue {
	if doc == nil {
		return nil
	}

	var issues []Issue
	links := newLinkIndex()

	// Walk the records, not doc.Individuals()/Families(), so each entity's
	// pointer lines come from the record it was decoded from. Duplicate XRefs
	// are reported (DUPLICATE_XREF) but kept, and XRefMap holds only the
	// first record per XRef, so a lookup through XRefMap would give every
	// duplicate the first one's lines (ADR 0007).
	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		if ind, ok := record.GetIndividual(); ok {
			issues = append(issues, v.checkIndividualReferences(doc, record, ind, links)...)
		}
		if fam, ok := record.GetFamily(); ok {
			issues = append(issues, v.checkFamilyReferences(doc, record, fam, links)...)
		}
	}

	return issues
}

// checkIndividualReferences validates all cross-references within an individual record.
// This includes FAMC (child-in-family), FAMS (spouse-in-family), and SOUR references.
//
// links answers the reciprocal-link rule's lookups; it is shared across the
// Validate call so each family's CHIL list and each individual's FAMC and
// FAMS lists are indexed once, not rescanned per link.
func (v *ReferenceValidator) checkIndividualReferences(doc *gedcom.Document, record *gedcom.Record, ind *gedcom.Individual, links *linkIndex) []Issue {
	var issues []Issue

	lines := newPointerLines(record)

	// Check FAMC references (ChildInFamilies)
	for i := range ind.ChildInFamilies {
		link := &ind.ChildInFamilies[i]
		if skipReference(doc, link.FamilyXRef) {
			continue
		}
		if doc.GetFamily(link.FamilyXRef) == nil {
			issues = append(issues, orphaned(RefTypeFAMC, ind.XRef, link.FamilyXRef, lines.next("FAMC", link.FamilyXRef), fmt.Sprintf("ChildInFamilies[%d]", i)))
		} else if fam := doc.GetFamily(link.FamilyXRef); !links.childIn(ind, fam) {
			issues = append(issues, unreciprocated(CodeUnreciprocatedFAMC, RefTypeFAMC,
				fmt.Sprintf("FAMC to family %s, which does not name %s as CHIL", link.FamilyXRef, ind.XRef),
				ind.XRef, link.FamilyXRef, lines.next("FAMC", link.FamilyXRef), fmt.Sprintf("ChildInFamilies[%d]", i)))
		}
	}

	// Check FAMS references (SpouseInFamilies)
	for i := range ind.SpouseInFamilies {
		link := &ind.SpouseInFamilies[i]
		if skipReference(doc, link.FamilyXRef) {
			continue
		}
		if doc.GetFamily(link.FamilyXRef) == nil {
			issues = append(issues, orphaned(RefTypeFAMS, ind.XRef, link.FamilyXRef, lines.next("FAMS", link.FamilyXRef), fmt.Sprintf("SpouseInFamilies[%d]", i)))
		} else if fam := doc.GetFamily(link.FamilyXRef); !links.spouseIn(ind, fam) {
			issues = append(issues, unreciprocated(CodeUnreciprocatedFAMS, RefTypeFAMS,
				fmt.Sprintf("FAMS to family %s, which does not name %s as HUSB or WIFE", link.FamilyXRef, ind.XRef),
				ind.XRef, link.FamilyXRef, lines.next("FAMS", link.FamilyXRef), fmt.Sprintf("SpouseInFamilies[%d]", i)))
		}
	}

	// Check SOUR references (SourceCitations)
	for i, citation := range ind.SourceCitations {
		if citation == nil || skipReference(doc, citation.SourceXRef) {
			continue
		}
		if doc.GetSource(citation.SourceXRef) == nil {
			issues = append(issues, orphaned(RefTypeSOUR, ind.XRef, citation.SourceXRef, lines.next("SOUR", citation.SourceXRef), fmt.Sprintf("SourceCitations[%d]", i)))
		}
	}

	return issues
}

// checkFamilyReferences validates all cross-references within a family record.
// This includes HUSB, WIFE, and CHIL references.
func (v *ReferenceValidator) checkFamilyReferences(doc *gedcom.Document, record *gedcom.Record, fam *gedcom.Family, links *linkIndex) []Issue {
	var issues []Issue
	lines := newPointerLines(record)

	// Check HUSB reference
	if !skipReference(doc, fam.Husband) {
		if doc.GetIndividual(fam.Husband) == nil {
			issues = append(issues, orphaned(RefTypeHUSB, fam.XRef, fam.Husband, lines.next("HUSB", fam.Husband), "Husband"))
		} else if ind := doc.GetIndividual(fam.Husband); !links.spouseIn(ind, fam) {
			issues = append(issues, unreciprocated(CodeUnreciprocatedHUSB, RefTypeHUSB,
				fmt.Sprintf("HUSB %s in family %s has no FAMS to the family", fam.Husband, fam.XRef),
				fam.Husband, fam.XRef, lines.next("HUSB", fam.Husband), "Husband"))
		}
	}

	// Check WIFE reference
	if !skipReference(doc, fam.Wife) {
		if doc.GetIndividual(fam.Wife) == nil {
			issues = append(issues, orphaned(RefTypeWIFE, fam.XRef, fam.Wife, lines.next("WIFE", fam.Wife), "Wife"))
		} else if ind := doc.GetIndividual(fam.Wife); !links.spouseIn(ind, fam) {
			issues = append(issues, unreciprocated(CodeUnreciprocatedWIFE, RefTypeWIFE,
				fmt.Sprintf("WIFE %s in family %s has no FAMS to the family", fam.Wife, fam.XRef),
				fam.Wife, fam.XRef, lines.next("WIFE", fam.Wife), "Wife"))
		}
	}

	// Check CHIL references
	for i, childXRef := range fam.Children {
		if skipReference(doc, childXRef) {
			continue
		}
		if doc.GetIndividual(childXRef) == nil {
			issues = append(issues, orphaned(RefTypeCHIL, fam.XRef, childXRef, lines.next("CHIL", childXRef), fmt.Sprintf("Children[%d]", i)))
		} else if ind := doc.GetIndividual(childXRef); !links.hasFAMC(ind, fam) {
			issues = append(issues, unreciprocated(CodeUnreciprocatedCHIL, RefTypeCHIL,
				fmt.Sprintf("CHIL %s in family %s has no FAMC to the family", childXRef, fam.XRef),
				childXRef, fam.XRef, lines.next("CHIL", childXRef), fmt.Sprintf("Children[%d]", i)))
		}
	}

	return issues
}

// linkIndex answers the reciprocal-link rule's lookups (those of
// gedcom.Individual.IsSpouseIn and IsChildIn) in O(1), each set built on
// first use. Calling those methods per pointer rescans a family's CHIL list
// or an individual's FAMC or FAMS list each time, which is quadratic when
// one family or individual holds many links (#1055).
type linkIndex struct {
	chil       map[*gedcom.Family]map[string]struct{}
	famc, fams map[*gedcom.Individual]map[string]struct{}
}

func newLinkIndex() *linkIndex {
	return &linkIndex{
		chil: map[*gedcom.Family]map[string]struct{}{},
		famc: map[*gedcom.Individual]map[string]struct{}{},
		fams: map[*gedcom.Individual]map[string]struct{}{},
	}
}

// childIn reports what ind.IsChildIn(fam) does: ind has a FAMC to fam and
// fam names ind as CHIL.
func (x *linkIndex) childIn(ind *gedcom.Individual, fam *gedcom.Family) bool {
	if !x.hasFAMC(ind, fam) {
		return false
	}
	return inSet(x.chil, fam, len(fam.Children), func(k int) string { return fam.Children[k] }, ind.XRef)
}

// spouseIn reports what ind.IsSpouseIn(fam) does: fam names ind as HUSB or
// WIFE and ind has a FAMS to fam.
func (x *linkIndex) spouseIn(ind *gedcom.Individual, fam *gedcom.Family) bool {
	if !linkable(ind, fam) || (fam.Husband != ind.XRef && fam.Wife != ind.XRef) {
		return false
	}
	return inSet(x.fams, ind, len(ind.SpouseInFamilies), func(k int) string { return ind.SpouseInFamilies[k].FamilyXRef }, fam.XRef)
}

// hasFAMC reports whether ind records its side of being a child in fam: a
// FAMC to it, both having an XRef. The CHIL loop, which already holds fam's
// side, checks only this, as gedcom.Family.ChildrenIndividuals does.
func (x *linkIndex) hasFAMC(ind *gedcom.Individual, fam *gedcom.Family) bool {
	return linkable(ind, fam) && inSet(x.famc, ind, len(ind.ChildInFamilies), func(k int) string { return ind.ChildInFamilies[k].FamilyXRef }, fam.XRef)
}

// linkable reports whether ind and fam can be linked at all: both exist and
// have an XRef, so an empty pointer never matches an empty XRef.
func linkable(ind *gedcom.Individual, fam *gedcom.Family) bool {
	return ind != nil && fam != nil && ind.XRef != "" && fam.XRef != ""
}

// smallList is the longest list inSet scans rather than indexes: a set
// costs more than a short scan, and most lists hold a link or two.
const smallList = 8

// inSet reports whether at(k) == xref for some k below n, in the list of n
// XRefs owner holds. A list longer than smallList is indexed in sets[owner]
// on first use.
func inSet[K comparable](sets map[K]map[string]struct{}, owner K, n int, at func(int) string, xref string) bool {
	if n <= smallList {
		for k := range n {
			if at(k) == xref {
				return true
			}
		}
		return false
	}
	set, ok := sets[owner]
	if !ok {
		set = make(map[string]struct{}, n)
		for k := range n {
			set[at(k)] = struct{}{}
		}
		sets[owner] = set
	}
	_, ok = set[xref]
	return ok
}

// orphanedCodes maps each typed reference type to the code its orphaned
// pointer is reported under and the kind of record it must name, as a word
// for the message and as the StreamingValidator tracks it.
var orphanedCodes = map[ReferenceType]struct {
	code, target string
	want         recordKind
}{
	RefTypeFAMC: {CodeOrphanedFAMC, "family", kindFamily},
	RefTypeFAMS: {CodeOrphanedFAMS, "family", kindFamily},
	RefTypeHUSB: {CodeOrphanedHUSB, "individual", kindIndividual},
	RefTypeWIFE: {CodeOrphanedWIFE, "individual", kindIndividual},
	RefTypeCHIL: {CodeOrphanedCHIL, "individual", kindIndividual},
	RefTypeSOUR: {CodeOrphanedSOUR, "source", kindSource},
}

// orphaned builds the error for a typed pointer of refType, at line in the
// record recordXRef, that names no record of the kind it must: the issue
// [Validator.ValidateAll] and [StreamingValidator.Finalize] both report.
func orphaned(refType ReferenceType, recordXRef, xref string, line int, field string) Issue {
	c := orphanedCodes[refType]
	return NewIssue(SeverityError, c.code,
		fmt.Sprintf("%s reference to non-existent %s %s", refType, c.target, xref), recordXRef).
		WithRelatedXRef(xref).
		WithLineNumber(line).
		WithDetail("reference_type", string(refType)).
		WithDetail("field", field)
}

// unreciprocated builds the warning for a family link only one side records.
// Whichever side holds the pointer, the issue names the individual as its
// record and the family as the related record, so one one-way link reads the
// same from either direction; line is that of the pointer that is there.
func unreciprocated(code string, refType ReferenceType, message, indXRef, famXRef string, line int, field string) Issue {
	return NewIssue(SeverityWarning, code, message, indXRef).
		WithRelatedXRef(famXRef).
		WithLineNumber(line).
		WithDetail("reference_type", string(refType)).
		WithDetail("field", field)
}

// skipReference reports whether a typed pointer field holds nothing to
// resolve: it is empty, or it is the GEDCOM 7.0 null pointer "@VOID@" in doc.
// A null pointer deliberately names no record, so it is not an orphaned
// reference and is not counted as a reference at all. Which values are null
// is decided by [gedcom.Document.IsNullPointer], the same rule the
// BROKEN_XREF check applies to raw tags (#703).
func skipReference(doc *gedcom.Document, xref string) bool {
	return xref == "" || doc.IsNullPointer(xref)
}

// pointerLines finds the source line of a typed pointer by looking up the
// level-1 raw tag it was decoded from. The typed entities carry no line
// numbers, but the record's raw Tags do (ADR 0003, ADR 0007).
type pointerLines struct {
	record *gedcom.Record
	// lines maps tag + "\x00" + trimmed value to the line numbers of the
	// level-1 tags not yet matched, in order. It is built on the first call
	// to next, so a record whose pointers all resolve indexes nothing, and
	// one walk of Tags serves every pointer: a record with many unresolved
	// pointers stays linear in its size, not quadratic.
	lines map[string][]int
}

// newPointerLines returns a line finder over record, the record the checked
// entity was decoded from, which must be non-nil. Do not look the record up by
// XRef: with duplicate XRefs, doc.XRefMap holds only the first one.
func newPointerLines(record *gedcom.Record) *pointerLines {
	return &pointerLines{record: record}
}

// next returns the line number of the next unmatched level-1 tag named tag
// whose trimmed value is xref, so repeated pointers (two CHIL lines naming the
// same child) each get their own line. It returns 0 when the record has no
// such raw tag, as for an entity built in code.
func (p *pointerLines) next(tag, xref string) int {
	if p.lines == nil {
		p.lines = map[string][]int{}
		for _, t := range p.record.Tags {
			if t == nil || t.Level != 1 {
				continue
			}
			key := t.Tag + "\x00" + strings.TrimSpace(t.Value)
			p.lines[key] = append(p.lines[key], t.LineNumber)
		}
	}
	key := tag + "\x00" + xref
	found := p.lines[key]
	if len(found) == 0 {
		return 0
	}
	p.lines[key] = found[1:]
	return found[0]
}

// ReferenceReport provides statistics about cross-references in a document.
type ReferenceReport struct {
	// TotalReferences is the total count of all cross-references found.
	TotalReferences int

	// ValidReferences is the count of references pointing to existing records.
	ValidReferences int

	// OrphanedReferences is the count of references pointing to non-existent records.
	OrphanedReferences int

	// ByType contains counts broken down by reference type.
	// Keys are ReferenceType values (FAMC, FAMS, HUSB, WIFE, CHIL, SOUR).
	// Values are counts for that reference type.
	ByType map[string]int

	// OrphanedByType contains orphaned reference counts broken down by type.
	OrphanedByType map[string]int
}

// Report generates a comprehensive reference statistics report for the document.
// It counts all references, validates them, and provides breakdowns by type.
func (v *ReferenceValidator) Report(doc *gedcom.Document) *ReferenceReport {
	report := &ReferenceReport{
		ByType:         make(map[string]int),
		OrphanedByType: make(map[string]int),
	}

	if doc == nil {
		return report
	}

	// Count and validate individual references
	for _, ind := range doc.Individuals() {
		v.countIndividualReferences(doc, ind, report)
	}

	// Count and validate family references
	for _, fam := range doc.Families() {
		v.countFamilyReferences(doc, fam, report)
	}

	return report
}

// countIndividualReferences counts all references in an individual record.
func (v *ReferenceValidator) countIndividualReferences(doc *gedcom.Document, ind *gedcom.Individual, report *ReferenceReport) {
	// Count FAMC references
	for k := range ind.ChildInFamilies {
		link := &ind.ChildInFamilies[k]
		if skipReference(doc, link.FamilyXRef) {
			continue
		}
		report.TotalReferences++
		report.ByType[string(RefTypeFAMC)]++
		if doc.GetFamily(link.FamilyXRef) == nil {
			report.OrphanedReferences++
			report.OrphanedByType[string(RefTypeFAMC)]++
		} else {
			report.ValidReferences++
		}
	}

	// Count FAMS references
	for k := range ind.SpouseInFamilies {
		link := &ind.SpouseInFamilies[k]
		if skipReference(doc, link.FamilyXRef) {
			continue
		}
		report.TotalReferences++
		report.ByType[string(RefTypeFAMS)]++
		if doc.GetFamily(link.FamilyXRef) == nil {
			report.OrphanedReferences++
			report.OrphanedByType[string(RefTypeFAMS)]++
		} else {
			report.ValidReferences++
		}
	}

	// Count SOUR references
	for _, citation := range ind.SourceCitations {
		if citation == nil || skipReference(doc, citation.SourceXRef) {
			continue
		}
		report.TotalReferences++
		report.ByType[string(RefTypeSOUR)]++
		if doc.GetSource(citation.SourceXRef) == nil {
			report.OrphanedReferences++
			report.OrphanedByType[string(RefTypeSOUR)]++
		} else {
			report.ValidReferences++
		}
	}
}

// countFamilyReferences counts all references in a family record.
func (v *ReferenceValidator) countFamilyReferences(doc *gedcom.Document, fam *gedcom.Family, report *ReferenceReport) {
	// Count HUSB reference
	if !skipReference(doc, fam.Husband) {
		report.TotalReferences++
		report.ByType[string(RefTypeHUSB)]++
		if doc.GetIndividual(fam.Husband) == nil {
			report.OrphanedReferences++
			report.OrphanedByType[string(RefTypeHUSB)]++
		} else {
			report.ValidReferences++
		}
	}

	// Count WIFE reference
	if !skipReference(doc, fam.Wife) {
		report.TotalReferences++
		report.ByType[string(RefTypeWIFE)]++
		if doc.GetIndividual(fam.Wife) == nil {
			report.OrphanedReferences++
			report.OrphanedByType[string(RefTypeWIFE)]++
		} else {
			report.ValidReferences++
		}
	}

	// Count CHIL references
	for _, childXRef := range fam.Children {
		if skipReference(doc, childXRef) {
			continue
		}
		report.TotalReferences++
		report.ByType[string(RefTypeCHIL)]++
		if doc.GetIndividual(childXRef) == nil {
			report.OrphanedReferences++
			report.OrphanedByType[string(RefTypeCHIL)]++
		} else {
			report.ValidReferences++
		}
	}
}
