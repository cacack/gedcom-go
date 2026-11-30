package gedcom

import "slices"

// Descendants returns the XRefs of all transitive descendants of the
// individual identified by xref. Walks family links via SpouseInFamilies
// → Children → Spouse families, breadth-first, with cycle detection.
//
// A family link counts only when both sides record it (the reciprocal-link
// rule, see Individual.IsSpouseIn): each step follows Individual.Children,
// so a FAMS the family does not reciprocate with HUSB or WIFE, or a CHIL
// without a matching FAMC, is not followed.
//
// Every child link is followed, whatever its pedigree, so adopted, foster
// and step children appear; BirthDescendantsWithGenerations follows birth
// links only.
//
// The result does not include the seed xref itself. Spouses of
// descendants are not included; callers who want them should union the
// result with the descendants' Spouses lookups.
//
// Return contract:
//   - nil — invalid input (doc is nil, xref is empty, the record does
//     not exist, or the record is not an individual)
//   - non-nil []string (possibly empty) — input was valid; the slice
//     holds the descendant XRefs, or is empty if there are none
//
// Ordering: descendants are returned in BFS order (closer descendants
// before more distant ones). Ties within a generation follow the source
// document order.
func (d *Document) Descendants(xref string) []string {
	return relativeXRefs(d.DescendantsWithGenerations(xref, 0))
}

// Ancestors returns the XRefs of all transitive ancestors of the
// individual identified by xref. Walks family links via ChildInFamilies
// → husband/wife → that individual's ChildInFamilies, breadth-first,
// with cycle detection.
//
// A family link counts only when both sides record it (the reciprocal-link
// rule, see Individual.IsSpouseIn): each step follows Individual.Parents,
// so a FAMC the family does not reciprocate with CHIL, or a HUSB or WIFE
// without a matching FAMS, is not followed.
//
// Both the husband and wife of each parent family are included, so
// step-parents and adoptive parents recorded via parent family links
// appear in the result alongside biological parents. Callers who want
// only one side should filter the result; BirthAncestorsWithGenerations
// follows birth links only.
//
// The result does not include the seed xref itself.
//
// Return contract:
//   - nil — invalid input (doc is nil, xref is empty, the record does
//     not exist, or the record is not an individual)
//   - non-nil []string (possibly empty) — input was valid; the slice
//     holds the ancestor XRefs, or is empty if there are none
//
// Ordering: ancestors are returned in BFS order (parents before
// grandparents). Within a generation, husband precedes wife and order
// across multiple parent families follows source document order.
func (d *Document) Ancestors(xref string) []string {
	return relativeXRefs(d.AncestorsWithGenerations(xref, 0))
}

// Relative is one person reached by a generational walk, with the
// generation it was reached in: 1 for parents or children, 2 for
// grandparents or grandchildren, and so on.
type Relative struct {
	XRef       string
	Generation int
}

// DescendantsWithGenerations is Descendants with each descendant's
// generation number and an optional depth limit. It walks the same
// links, in the same order and under the same reciprocal-link rule, and
// returns the same people as Descendants when maxGenerations is 0.
//
// maxGenerations limits the walk: the result holds no one beyond that
// generation. Zero or a negative value means unlimited.
//
// A person reachable by more than one path (pedigree collapse, such as
// a child of a cousin marriage) appears once, with the generation of
// the shortest path.
//
// The return contract and ordering match Descendants.
func (d *Document) DescendantsWithGenerations(xref string, maxGenerations int) []Relative {
	return d.walkGenerations(xref, maxGenerations, func(ind *Individual, visit func(string)) {
		for _, child := range ind.Children(d) {
			visit(child.XRef)
		}
	})
}

// AncestorsWithGenerations is Ancestors with each ancestor's generation
// number and an optional depth limit. It walks the same links, in the
// same order and under the same reciprocal-link rule, and returns the
// same people as Ancestors when maxGenerations is 0.
//
// maxGenerations limits the walk: the result holds no one beyond that
// generation. Zero or a negative value means unlimited.
//
// A person reachable by more than one path (pedigree collapse, such as
// a common ancestor of two parents who are cousins) appears once, with
// the generation of the shortest path.
//
// The return contract and ordering match Ancestors.
func (d *Document) AncestorsWithGenerations(xref string, maxGenerations int) []Relative {
	return d.walkGenerations(xref, maxGenerations, func(ind *Individual, visit func(string)) {
		for _, parent := range ind.Parents(d) {
			visit(parent.XRef)
		}
	})
}

// BirthAncestorsWithGenerations is AncestorsWithGenerations restricted to
// birth links: it follows a parent family only when the child's link to it
// passes IsBirthPedigree (PEDI BIRTH in any case, or no PEDI). A parent
// reached only through an ADOPTED, FOSTER, SEALING, OTHER or other link is
// left out, and so are that parent's own ancestors. A parent reached through
// both a birth and a non-birth link, such as a mother in both the birth and
// the step family, is kept.
//
// The depth limit, return contract and ordering match
// AncestorsWithGenerations.
func (d *Document) BirthAncestorsWithGenerations(xref string, maxGenerations int) []Relative {
	return d.walkGenerations(xref, maxGenerations, func(ind *Individual, visit func(string)) {
		for _, link := range ind.ParentLinks(d) {
			if IsBirthPedigree(link.Pedigree) {
				visit(link.Individual.XRef)
			}
		}
	})
}

// BirthDescendantsWithGenerations is DescendantsWithGenerations restricted
// to birth links: it follows a child only when the child's link to the
// family passes IsBirthPedigree (PEDI BIRTH in any case, or no PEDI). A child
// linked only through an ADOPTED, FOSTER, SEALING, OTHER or other link is
// left out, and so are descendants reached only through that child. A child
// with both a birth and a non-birth link to the same family is kept, as in
// BirthAncestorsWithGenerations.
//
// The depth limit, return contract and ordering match
// DescendantsWithGenerations.
func (d *Document) BirthDescendantsWithGenerations(xref string, maxGenerations int) []Relative {
	return d.walkGenerations(xref, maxGenerations, func(ind *Individual, visit func(string)) {
		for _, fam := range ind.FamiliesAsSpouse(d) {
			for _, child := range fam.ChildrenIndividuals(d) {
				if hasBirthLink(child, fam) {
					visit(child.XRef)
				}
			}
		}
	})
}

// hasBirthLink reports whether child has a FAMC link to fam that passes
// IsBirthPedigree; any one such link counts.
func hasBirthLink(child *Individual, fam *Family) bool {
	return slices.ContainsFunc(child.ChildInFamilies, func(l FamilyLink) bool {
		return l.FamilyXRef == fam.XRef && IsBirthPedigree(l.Pedigree)
	})
}

// walkGenerations is the breadth-first walk behind Ancestors and
// Descendants. next calls visit with each neighbor of an individual in
// order; empty, already-visited and non-individual XRefs are skipped.
// Breadth-first order means each person is first reached by a shortest
// path, so the generation recorded is the shortest.
func (d *Document) walkGenerations(xref string, maxGenerations int, next func(*Individual, func(string))) []Relative {
	if d == nil || xref == "" {
		return nil
	}
	seed := d.GetIndividual(xref)
	if seed == nil {
		return nil
	}

	visited := map[string]bool{xref: true}
	result := []Relative{}
	type step struct {
		ind        *Individual
		generation int
	}
	queue := []step{{seed, 0}}

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		if maxGenerations > 0 && cur.generation >= maxGenerations {
			continue
		}
		generation := cur.generation + 1
		next(cur.ind, func(x string) {
			if x == "" || visited[x] {
				return
			}
			ind := d.GetIndividual(x)
			if ind == nil {
				return
			}
			visited[x] = true
			result = append(result, Relative{XRef: x, Generation: generation})
			queue = append(queue, step{ind, generation})
		})
	}

	return result
}

// relativeXRefs projects a walk result onto its XRefs, keeping nil as nil.
func relativeXRefs(rels []Relative) []string {
	if rels == nil {
		return nil
	}
	xrefs := make([]string, len(rels))
	for i, r := range rels {
		xrefs[i] = r.XRef
	}
	return xrefs
}

// Descendants returns the Individuals that are transitive descendants
// of this individual. Convenience wrapper over Document.Descendants
// that resolves XRefs to Individual records.
//
// A family link counts only when both sides record it (the reciprocal-link
// rule, see IsSpouseIn), as in Document.Descendants.
//
// Return contract matches Document.Descendants:
//   - nil — receiver is nil, doc is nil, or this individual is not in
//     the document
//   - non-nil []*Individual (possibly empty) — otherwise; the slice
//     holds the resolved descendants in BFS order
func (i *Individual) Descendants(doc *Document) []*Individual {
	if i == nil || doc == nil || doc.GetIndividual(i.XRef) == nil {
		return nil
	}
	xrefs := doc.Descendants(i.XRef)
	result := make([]*Individual, 0, len(xrefs))
	for _, x := range xrefs {
		if ind := doc.GetIndividual(x); ind != nil {
			result = append(result, ind)
		}
	}
	return result
}

// Ancestors returns the Individuals that are transitive ancestors of
// this individual. Convenience wrapper over Document.Ancestors that
// resolves XRefs to Individual records.
//
// A family link counts only when both sides record it (the reciprocal-link
// rule, see IsSpouseIn), as in Document.Ancestors.
//
// Return contract matches Document.Ancestors:
//   - nil — receiver is nil, doc is nil, or this individual is not in
//     the document
//   - non-nil []*Individual (possibly empty) — otherwise; the slice
//     holds the resolved ancestors in BFS order
func (i *Individual) Ancestors(doc *Document) []*Individual {
	if i == nil || doc == nil || doc.GetIndividual(i.XRef) == nil {
		return nil
	}
	xrefs := doc.Ancestors(i.XRef)
	result := make([]*Individual, 0, len(xrefs))
	for _, x := range xrefs {
		if ind := doc.GetIndividual(x); ind != nil {
			result = append(result, ind)
		}
	}
	return result
}
