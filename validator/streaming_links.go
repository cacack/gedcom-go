// streaming_links.go holds the StreamingValidator's opt-in checks across
// records (StreamingOptions.CrossRecordChecks): the date logic that compares
// two people or a person and a family, ancestry cycles, and family links only
// one side records.
//
// ValidateRecord keeps a compact summary of each individual and family
// (personSum and familySum: ids, line numbers and the few dates the checks
// read), never the decoded record. Finalize then checks each record in turn
// against a small Document built from the summaries of the records around it
// and runs the batch validator's own check functions on it, so the rules are
// not written twice and the findings do not depend on whether a family
// arrives before or after its people. Only one neighborhood is decoded at a
// time.

package validator

import (
	"math"
	"slices"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// noXRef stands for an empty pointer or XRef in a summary.
const noXRef = math.MaxUint32

// ptrSum is a pointer kept by a summary: the id of the XRef it names, in the
// validator's XRef table, and the line of the pointer (0 when unknown).
type ptrSum struct{ id, line uint32 }

// famcSum is a FAMC pointer and whether its pedigree is a birth pedigree.
type famcSum struct {
	ptrSum
	nonBirth bool
}

// marriageSum is a marriage with a parsed date: the date and its line.
type marriageSum struct {
	date *gedcom.Date
	line uint32
}

// personSum is what the cross-record checks read of an individual.
type personSum struct {
	birth, death         *gedcom.Date // first birth and death with a parsed date
	famc                 []famcSum
	fams                 []ptrSum
	id, line             uint32 // XRef id (noXRef when none) and record line
	birthLine, deathLine uint32
	sex                  byte // 'F', 'M' or 0
}

// familySum is what the cross-record checks read of a family.
type familySum struct {
	children      []ptrSum
	marriages     []marriageSum
	husband, wife ptrSum
	id, line      uint32
}

// crossRecordState is the StreamingValidator's summaries, in the blocks that
// keep a list of millions from needing a second copy of itself as it grows.
type crossRecordState struct {
	people   blocks[personSum]
	families blocks[familySum]

	// order lists the records in stream order: index<<1, with the low bit
	// set for a family.
	order blocks[uint32]

	// first maps an XRef id to 1 + the order entry of the individual or
	// family that declared it first, as Document.XRefMap keeps the first
	// record of an XRef. An XRef first declared by any other record has no
	// entry, so a lookup of it finds neither an individual nor a family.
	first blocks[uint32]
}

// u32 narrows a line number, or gives 0 when it does not fit.
func u32(n int) uint32 {
	if n < 0 || n > math.MaxUint32 {
		return 0
	}
	return uint32(n) // #nosec G115 -- range checked above
}

// pointerID returns the id of xref in the XRef table, or noXRef for none.
func (sv *StreamingValidator) pointerID(xref string) uint32 {
	if xref == "" {
		return noXRef
	}
	return sv.refs.id(xref)
}

// keepSummary adds a summary of record, an individual or a family, to the
// summaries. firstDecl is whether record is the first to declare its XRef.
// It keeps nothing of record: strings are not held, and dates are copied.
func (sv *StreamingValidator) keepSummary(record *gedcom.Record, firstDecl bool) {
	st := &sv.cross
	var entry uint32
	id := sv.pointerID(record.XRef)
	lines := newPointerLines(record)
	if ind, ok := record.GetIndividual(); ok {
		entry = u32(st.people.len()) << 1
		st.people.append(sv.summarizeIndividual(ind, record, id, lines))
	} else if fam, ok := record.GetFamily(); ok {
		entry = u32(st.families.len())<<1 | 1
		st.families.append(sv.summarizeFamily(fam, record, id, lines))
	} else {
		return
	}
	st.order.append(entry)
	if !firstDecl || id == noXRef {
		return
	}
	for st.first.len() <= int(id) {
		st.first.append(0)
	}
	*st.first.at(int(id)) = u32(st.order.len())
}

// summarizeIndividual keeps ind's sex, its first birth and death with a
// parsed date (the events BirthDate and DeathDate read, each with the line an
// issue reports) and its family links, each with the line of its pointer.
func (sv *StreamingValidator) summarizeIndividual(ind *gedcom.Individual, record *gedcom.Record, id uint32, lines *pointerLines) personSum {
	sum := personSum{id: id, line: u32(record.LineNumber)}
	switch ind.Sex {
	case "F":
		sum.sex = 'F'
	case "M":
		sum.sex = 'M'
	}
	if event := ind.BirthEvent(); event != nil && event.ParsedDate != nil {
		sum.birth, sum.birthLine = copyDate(event.ParsedDate), u32(event.LineNumber)
	}
	if event := ind.DeathEvent(); event != nil && event.ParsedDate != nil {
		sum.death, sum.deathLine = copyDate(event.ParsedDate), u32(event.LineNumber)
	}
	if n := len(ind.ChildInFamilies); n > 0 {
		sum.famc = make([]famcSum, n)
		for i := range ind.ChildInFamilies {
			link := &ind.ChildInFamilies[i]
			sum.famc[i] = famcSum{
				ptrSum:   ptrSum{sv.pointerID(link.FamilyXRef), u32(lines.next("FAMC", link.FamilyXRef))},
				nonBirth: !gedcom.IsBirthPedigree(link.Pedigree),
			}
		}
	}
	if n := len(ind.SpouseInFamilies); n > 0 {
		sum.fams = make([]ptrSum, n)
		for i := range ind.SpouseInFamilies {
			link := &ind.SpouseInFamilies[i]
			sum.fams[i] = ptrSum{sv.pointerID(link.FamilyXRef), u32(lines.next("FAMS", link.FamilyXRef))}
		}
	}
	return sum
}

// summarizeFamily keeps fam's partners and children, each with the line of
// its pointer, and every marriage that occurred with a parsed date.
func (sv *StreamingValidator) summarizeFamily(fam *gedcom.Family, record *gedcom.Record, id uint32, lines *pointerLines) familySum {
	sum := familySum{id: id, line: u32(record.LineNumber), husband: ptrSum{id: noXRef}, wife: ptrSum{id: noXRef}}
	if fam.Husband != "" {
		sum.husband = ptrSum{sv.pointerID(fam.Husband), u32(lines.next("HUSB", fam.Husband))}
	}
	if fam.Wife != "" {
		sum.wife = ptrSum{sv.pointerID(fam.Wife), u32(lines.next("WIFE", fam.Wife))}
	}
	if n := len(fam.Children); n > 0 {
		sum.children = make([]ptrSum, n)
		for i, child := range fam.Children {
			sum.children[i] = ptrSum{sv.pointerID(child), u32(lines.next("CHIL", child))}
		}
	}
	for _, event := range fam.OccurredEvents() {
		if event.Type == gedcom.EventMarriage && event.ParsedDate != nil {
			sum.marriages = append(sum.marriages, marriageSum{copyDate(event.ParsedDate), u32(event.LineNumber)})
		}
	}
	return sum
}

// copyDate returns a copy of d that shares nothing with it: its strings are
// cloned, so it does not keep the decoded record's text alive. It drops the
// phrase fields, which no check reads and which can be long.
func copyDate(d *gedcom.Date) *gedcom.Date {
	if d == nil {
		return nil
	}
	c := *d
	c.Original = strings.Clone(d.Original)
	c.CalendarTag = strings.Clone(d.CalendarTag)
	c.MonthTag = strings.Clone(d.MonthTag)
	c.EpochTag = strings.Clone(d.EpochTag)
	c.Phrase, c.InterpretedFrom = "", ""
	c.EndDate = copyDate(d.EndDate)
	return &c
}

// crossFinalizer decodes the summaries a record's checks need, one
// neighborhood at a time, and runs the batch validator's checks on them.
type crossFinalizer struct {
	sv *StreamingValidator
	st *crossRecordState
}

// scene is the throwaway Document one record is checked against: the record
// and its neighbors, the records its checks read. A neighbor is decoded with
// only the links that lead back into the scene, so a family of thousands is
// not decoded whole for each of its children, nor a person of many families
// for each of those.
type scene struct {
	f        *crossFinalizer
	doc      *gedcom.Document
	families idSet // the families whose links a neighbor keeps
}

func (f *crossFinalizer) newScene() *scene {
	return &scene{f: f, doc: &gedcom.Document{
		Header:  f.sv.nullScope.Header,
		XRefMap: map[string]*gedcom.Record{},
	}}
}

// idSet is a set of XRef ids: a list while it is small, as most are, and
// indexed past smallList.
type idSet struct {
	list  []uint32
	index map[uint32]struct{}
}

func (s *idSet) add(id uint32) {
	s.list = append(s.list, id)
	if s.index == nil && len(s.list) > smallList {
		s.index = make(map[uint32]struct{}, len(s.list))
		for _, old := range s.list {
			s.index[old] = struct{}{}
		}
	} else if s.index != nil {
		s.index[id] = struct{}{}
	}
}

func (s *idSet) has(id uint32) bool {
	if s.index != nil {
		_, ok := s.index[id]
		return ok
	}
	return slices.Contains(s.list, id)
}

func (f *crossFinalizer) xref(id uint32) string {
	if id == noXRef {
		return ""
	}
	return f.sv.refs.xrefs.get(id)
}

// lookup returns the order entry of the individual or family that first
// declared id.
func (f *crossFinalizer) lookup(id uint32) (entry uint32, ok bool) {
	if id == noXRef || int(id) >= f.st.first.len() {
		return 0, false
	}
	n := *f.st.first.at(int(id))
	if n == 0 {
		return 0, false
	}
	return *f.st.order.at(int(n) - 1), true
}

// individual decodes a person, with its XRef, the dates its checks read and
// its links: those to the families in only, or all of them when only is nil.
func (f *crossFinalizer) individual(sum *personSum, only *idSet) *gedcom.Individual {
	ind := &gedcom.Individual{XRef: f.xref(sum.id)}
	switch sum.sex {
	case 'F':
		ind.Sex = "F"
	case 'M':
		ind.Sex = "M"
	}
	if sum.birth != nil {
		ind.Events = append(ind.Events, &gedcom.Event{Type: gedcom.EventBirth, ParsedDate: sum.birth, LineNumber: int(sum.birthLine)})
	}
	if sum.death != nil {
		ind.Events = append(ind.Events, &gedcom.Event{Type: gedcom.EventDeath, ParsedDate: sum.death, LineNumber: int(sum.deathLine)})
	}
	for _, link := range sum.famc {
		if only != nil && !only.has(link.id) {
			continue
		}
		l := gedcom.FamilyLink{FamilyXRef: f.xref(link.id)}
		if link.nonBirth {
			l.Pedigree = "ADOPTED"
		}
		ind.ChildInFamilies = append(ind.ChildInFamilies, l)
	}
	for _, link := range sum.fams {
		if only == nil || only.has(link.id) {
			ind.SpouseInFamilies = append(ind.SpouseInFamilies, gedcom.FamilyLink{FamilyXRef: f.xref(link.id)})
		}
	}
	return ind
}

// family decodes a family, with the given children of it.
func (f *crossFinalizer) family(sum *familySum, children []ptrSum) *gedcom.Family {
	fam := &gedcom.Family{XRef: f.xref(sum.id), Husband: f.xref(sum.husband.id), Wife: f.xref(sum.wife.id)}
	for _, child := range children {
		fam.Children = append(fam.Children, f.xref(child.id))
	}
	for _, m := range sum.marriages {
		fam.Events = append(fam.Events, &gedcom.Event{Type: gedcom.EventMarriage, ParsedDate: m.date, LineNumber: int(m.line)})
	}
	return fam
}

// addPeople adds the individuals that ptrs name, first declared as such and
// not in the scene yet, with their links to the scene's families.
func (s *scene) addPeople(ptrs ...ptrSum) {
	for _, ptr := range ptrs {
		entry, ok := s.f.lookup(ptr.id)
		if !ok || entry&1 == 1 {
			continue
		}
		xref := s.f.xref(ptr.id)
		if _, in := s.doc.XRefMap[xref]; in {
			continue
		}
		ind := s.f.individual(s.f.st.people.at(int(entry>>1)), &s.families)
		s.doc.XRefMap[xref] = &gedcom.Record{XRef: xref, Type: gedcom.RecordTypeIndividual, Entity: ind}
	}
}

// addAround adds the families person p links to, with their partners. A
// family that names p as HUSB or WIFE comes with all its children; of any
// other family's, only p itself is read, so only p is listed.
func (s *scene) addAround(p *personSum) {
	f := s.f
	var people []ptrSum
	addFamily := func(id uint32) {
		entry, ok := f.lookup(id)
		if !ok || entry&1 == 0 || s.families.has(id) {
			return
		}
		sum := f.st.families.at(int(entry >> 1))
		children := sum.children
		if p.id == noXRef || (sum.husband.id != p.id && sum.wife.id != p.id) {
			k := slices.IndexFunc(children, func(c ptrSum) bool { return c.id == p.id })
			children = children[max(k, 0) : k+1]
		}
		s.families.add(id)
		people = append(append(people, sum.husband, sum.wife), children...)
		xref := f.xref(id)
		s.doc.XRefMap[xref] = &gedcom.Record{XRef: xref, Type: gedcom.RecordTypeFamily, Entity: f.family(sum, children)}
	}
	for _, link := range p.fams {
		addFamily(link.id)
	}
	for _, link := range p.famc {
		addFamily(link.id)
	}
	// People are decoded last, when all the families they may link to are in.
	s.addPeople(people...)
}

// summaryGraph is who is whose parent, for the ancestry cycle check, as person
// indexes. Only the individuals a pointer can reach have a node.
type summaryGraph struct {
	nodes     []int32  // 1 + the node of a person, or 0 for none
	nodeOf    []uint32 // the person of each node
	edgeStart []uint32 // the parents of node i are edges[edgeStart[i]:edgeStart[i+1]]
	edges     []uint32
}

// add gives person idx a node with the parents ind has in doc.
func (g *summaryGraph) add(f *crossFinalizer, idx uint32, ind *gedcom.Individual, doc *gedcom.Document) {
	g.nodes[idx] = int32(len(g.nodeOf)) + 1 // #nosec G115 -- bounded by the number of individuals
	g.nodeOf = append(g.nodeOf, idx)
	g.edgeStart = append(g.edgeStart, u32(len(g.edges)))
	for _, parent := range ind.Parents(doc) {
		if id, ok := f.sv.refs.xrefs.lookup(parent.XRef); ok {
			if e, ok := f.lookup(id); ok && e&1 == 0 {
				g.edges = append(g.edges, e>>1)
			}
		}
	}
}

// cycles returns the ancestry cycle issues. Call it once, after every add.
func (g *summaryGraph) cycles(f *crossFinalizer) []Issue {
	g.edgeStart = append(g.edgeStart, u32(len(g.edges)))
	parents := make([][]int, len(g.nodeOf))
	for i := range g.nodeOf {
		for _, p := range g.edges[g.edgeStart[i]:g.edgeStart[i+1]] {
			if g.nodes[p] > 0 {
				parents[i] = append(parents[i], int(g.nodes[p])-1)
			}
		}
	}
	return cycleIssues(parents, func(i int) (string, int) {
		p := f.st.people.at(int(g.nodeOf[i]))
		return f.xref(p.id), int(p.line)
	})
}

// crossRecordIssues runs the checks across records over the summaries kept
// by ValidateRecord, as ValidateAll runs them over a Document: the date
// logic over each individual in stream order, the ancestry cycles, then the
// reciprocal-link check over each individual and family. The orphaned
// pointers the reference check also finds are dropped: Finalize reports the
// typed ones already.
func (sv *StreamingValidator) crossRecordIssues() []Issue {
	f := &crossFinalizer{sv: sv, st: &sv.cross}
	dateIssues, linkIssues, graph := f.checkRecords()
	return slices.Concat(dateIssues, graph.cycles(f), linkIssues)
}

// checkRecords runs every check but the ancestry cycles, one record at a
// time, and returns their issues and the graph the cycle check reads.
func (f *crossFinalizer) checkRecords() (dateIssues, linkIssues []Issue, graph *summaryGraph) {
	sv, st := f.sv, f.st
	refs := NewReferenceValidator()
	graph = &summaryGraph{nodes: make([]int32, st.people.len())}
	for n := range st.order.len() {
		entry := *st.order.at(n)
		idx := entry >> 1
		s := f.newScene()
		if entry&1 == 1 {
			sum := st.families.at(int(idx))
			s.families.add(sum.id)
			s.addPeople(sum.husband, sum.wife)
			s.addPeople(sum.children...)
			rec, fam := f.subjectFamily(sum)
			linkIssues = append(linkIssues, keepLinks(refs.checkFamilyReferences(s.doc, rec, fam, newLinkIndex()))...)
			continue
		}

		sum := st.people.at(int(idx))
		rec, ind := f.subjectPerson(sum)
		first, ok := f.lookup(sum.id)
		isFirst := ok && first == entry // the record Document.XRefMap keeps for its XRef
		if isFirst {
			s.doc.XRefMap[rec.XRef] = rec
		}
		s.addAround(sum)
		dateIssues = append(dateIssues, sv.dateLogic.checkChildBeforeParent(s.doc, ind)...)
		dateIssues = append(dateIssues, sv.dateLogic.checkMarriageBeforeBirth(s.doc, ind)...)
		dateIssues = append(dateIssues, sv.dateLogic.checkReasonableParentAge(s.doc, ind)...)
		dateIssues = append(dateIssues, sv.dateLogic.checkMarriageAfterDeath(s.doc, ind)...)
		dateIssues = append(dateIssues, sv.dateLogic.checkBirthAfterParentDeath(s.doc, ind)...)
		if isFirst {
			graph.add(f, idx, ind, s.doc)
		}
		linkIssues = append(linkIssues, keepLinks(refs.checkIndividualReferences(s.doc, rec, ind, newLinkIndex()))...)
	}

	return dateIssues, linkIssues, graph
}

// subjectPerson decodes a person as the record being checked: with the
// raw pointer tags the reference check reads the lines of pointers from.
func (f *crossFinalizer) subjectPerson(sum *personSum) (*gedcom.Record, *gedcom.Individual) {
	ind := f.individual(sum, nil)
	rec := &gedcom.Record{XRef: ind.XRef, Type: gedcom.RecordTypeIndividual, LineNumber: int(sum.line), Entity: ind}
	for _, link := range sum.famc {
		rec.Tags = append(rec.Tags, pointerTag("FAMC", f.xref(link.id), link.line))
	}
	for _, link := range sum.fams {
		rec.Tags = append(rec.Tags, pointerTag("FAMS", f.xref(link.id), link.line))
	}
	return rec, ind
}

// subjectFamily decodes a family as the record being checked.
func (f *crossFinalizer) subjectFamily(sum *familySum) (*gedcom.Record, *gedcom.Family) {
	fam := f.family(sum, sum.children)
	rec := &gedcom.Record{XRef: fam.XRef, Type: gedcom.RecordTypeFamily, LineNumber: int(sum.line), Entity: fam}
	if fam.Husband != "" {
		rec.Tags = append(rec.Tags, pointerTag("HUSB", fam.Husband, sum.husband.line))
	}
	if fam.Wife != "" {
		rec.Tags = append(rec.Tags, pointerTag("WIFE", fam.Wife, sum.wife.line))
	}
	for i, child := range sum.children {
		rec.Tags = append(rec.Tags, pointerTag("CHIL", fam.Children[i], child.line))
	}
	return rec, fam
}

func pointerTag(tag, xref string, line uint32) *gedcom.Tag {
	return &gedcom.Tag{Level: 1, Tag: tag, Value: xref, LineNumber: int(line)}
}

// keepLinks keeps the unreciprocated-link issues of the reference check.
func keepLinks(issues []Issue) []Issue {
	var kept []Issue
	for _, issue := range issues {
		switch issue.Code {
		case CodeUnreciprocatedFAMC, CodeUnreciprocatedFAMS, CodeUnreciprocatedHUSB,
			CodeUnreciprocatedWIFE, CodeUnreciprocatedCHIL:
			kept = append(kept, issue)
		}
	}
	return kept
}
