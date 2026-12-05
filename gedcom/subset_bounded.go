package gedcom

import (
	"errors"
	"fmt"
	"slices"
)

// ErrNotIndividual is returned by BoundedSubset when a seed XRef names a
// record that is not an individual. Use errors.Is to detect it.
var ErrNotIndividual = errors.New("not an individual")

// DroppedPointer records one pointer BoundedSubset removed from an included
// record because it named an individual or family outside the result.
type DroppedPointer struct {
	// XRef is the included record the pointer was removed from.
	XRef string
	// Tag is the tag of the removed line, such as "CHIL", "HUSB" or "ASSO".
	// It is empty when the record has no raw Tags and the pointer was
	// removed from its typed Entity only.
	Tag string
	// Target is the individual or family the pointer named.
	Target string
	// Restorable is true when merge.ZipSharedXRefs is guaranteed to put
	// the line back on combining this subset with one that holds Target:
	// the line is a family's level-1 HUSB, WIFE or CHIL, which every
	// bounded subset holding that individual also holds. It is
	// conservative: another dropped line, such as an ASSO naming an
	// individual outside the set, is restored only when the other subset
	// also holds the record it sat in, and is otherwise lost from the cut.
	Restorable bool
	// Position is where the removed line sat among the record's level-1
	// lines before the cut, counting from 1. It is 0 when that is not
	// recorded: the line was below level 1, or the pointer was removed
	// from the typed Entity only. Every Restorable pointer has one.
	// merge.ZipOptions.DroppedFromDoc2 takes the report, so that zipping
	// puts each line back in its place.
	Position int
}

// droppedMarker temporarily replaces a dropped pointer in a typed field, so
// list entries holding one can be told apart from entries that were already
// empty. No pointer can equal it: it is not @-delimited.
const droppedMarker = "\x00dropped"

// BoundedSubset returns a new self-contained document cut from d along the
// boundary of a set of individuals. Where [Document.Subset] follows every
// reference transitively, and so usually pulls in the whole connected tree,
// BoundedSubset stops at individuals and families. The result holds exactly:
//
//   - the individuals named by individuals;
//   - every family with at least one of them as a member: a family that names
//     one as HUSB, WIFE or CHIL, or that one names with FAMC or FAMS;
//   - everything those records reference, transitively, that is not an
//     individual or a family (sources, repositories, notes, shared notes,
//     media, submitters and submissions), and every such record the header
//     points at, so that bounded subsets of one document share its header
//     but for pointer lines naming an individual or family.
//
// A pointer in an included record that names an individual or family outside
// the result is removed, so no included record points outside the result.
// In the raw Tags the line holding the pointer is removed with its
// subordinate lines (a CHIL's _FREL, an ASSO's RELA); in the typed Entity the
// matching entry (Family.Children, ChildLinks and ChildExtensions,
// Individual.ChildInFamilies and SpouseInFamilies, an Association) is removed,
// an extension block holding it in Event.Tags, Attribute.Tags, their
// AddressTags, a ChildExtension's Tags or the Tags of a substructure outside
// a citation (a name, family link, association, place, media link or file,
// ordinance, CHAN, NOTE, REPO link or DATA, and a DATE, AGE, SDATE, TYPE,
// PEDI, STAT, ROLE, MEDI, TITL, AUTH, PUBL or an event's HUSB, WIFE, FAMC or
// ADOP beneath one, and an ALIA, REFN, EXID, TRAN, FONE, ROMN, MAP, CROP,
// CALN or DATA.EVEN held in an index-aligned holder on its owner) is removed
// with its subordinate lines, and a single pointer field (Family.Husband,
// Event.FamilyXRef, an Alias's IndividualXRef) is cleared, with the
// extension subtags of its line. Each removed
// raw line is reported as a DroppedPointer, in record and line order; a record
// that has no raw Tags reports each pointer removed from its Entity instead.
// DroppedPointer.Restorable tells which of them zipping can put back, and
// DroppedPointer.Position where a level-1 line sat.
//
// Seeds are checked strictly, as Subset checks them: each must resolve to a
// record (an error wrapping ErrUnknownXRef otherwise) that is an individual
// (an error wrapping ErrNotIndividual otherwise). Duplicates are ignored. A
// reference from an included record that resolves to nothing is an error
// wrapping ErrUnknownXRef, as in Subset, rather than a dropped pointer: a
// dangling pointer is a defect of d, and dropping it would lose it silently.
//
// The cut is designed to be undone. Records keep their XRefs, and a family
// on the boundary is in the subset of every member, each copy holding the
// HUSB, WIFE and CHIL lines of the members its subset holds. So, when every
// dropped pointer is Restorable, the bounded subsets of S1 and S2 cut from
// one decoded document (or one whose records all carry raw Tags) combine, with merge.ZipSharedXRefs, into the bounded subset
// of S1 ∪ S2; when S1 ∪ S2 holds every individual, and every other record is
// referenced from one, that is d itself. A pointer that is not Restorable
// (an ASSO, or an event's FAMC naming a family the individual is not a
// member of) may be lost from the cut: keep the two ends in one set to keep
// it. A record without raw Tags is compared in full by the zip, never
// unioned, so a document built in code without Tags does not round-trip; a
// record the cut left with no lines, such as a family whose only line was a
// dropped WIFE, is not such a record and zips back.
//
// The header, trailer, vendor and schema are carried over as Subset carries
// them, and d is not mutated.
func (d *Document) BoundedSubset(individuals []string) (*Document, []DroppedPointer, error) {
	if d == nil {
		return nil, nil, errors.New("bounded subset: source document is nil")
	}
	closure, err := d.boundedClosure(individuals)
	if err != nil {
		return nil, nil, err
	}
	out := d.subsetDocument(closure)

	// dropped reports whether a pointer value names an individual or family
	// outside the result. The closure walk has already rejected every
	// pointer that resolves to nothing. merge's zipper.isBoundaryPointer
	// must accept every line this drops; change the two together.
	dropped := func(ref string) bool {
		if closure[ref] || !d.IsRecordPointer(ref) {
			return false
		}
		return isPersonOrFamily(d.GetRecord(ref))
	}
	var report []DroppedPointer
	for _, r := range out.Records {
		report = append(report, pruneRecord(r, dropped)...)
	}
	return out, report, nil
}

// boundedClosure computes the XRefs a BoundedSubset of seeds holds.
func (d *Document) boundedClosure(seeds []string) (map[string]bool, error) {
	people, err := d.boundedSeeds(seeds)
	if err != nil {
		return nil, err
	}
	closure := make(map[string]bool, len(people))
	queue := make([]string, 0, len(people))
	add := func(xref string) {
		if !closure[xref] {
			closure[xref] = true
			queue = append(queue, xref)
		}
	}
	for _, xref := range people {
		add(xref)
	}
	for _, xref := range d.memberFamilies(people) {
		add(xref)
	}
	for _, xref := range d.headerRecords() {
		add(xref)
	}

	// Follow every reference except into individuals and families: those
	// are in the result already or are the boundary.
	var walkErr error
	visit := func(p *string) {
		ref := *p
		if walkErr != nil || !d.IsRecordPointer(ref) || closure[ref] {
			return
		}
		target := d.GetRecord(ref)
		switch {
		case target == nil:
			walkErr = &UnknownXRefError{XRef: ref}
		case !isPersonOrFamily(target):
			add(ref)
		}
	}
	for head := 0; head < len(queue); head++ {
		walkRecord(d.XRefMap[queue[head]], visit)
		if walkErr != nil {
			return nil, walkErr
		}
	}
	return closure, nil
}

// headerRecords returns the header's submitter, as Subset carries it, and
// every other record the header points at that is not an individual or
// family. A dangling header pointer is left for subsetHeader to drop.
func (d *Document) headerRecords() []string {
	if d.Header == nil {
		return nil
	}
	var refs []string
	if subm := d.Header.Submitter; d.IsRecordPointer(subm) && d.GetSubmitter(subm) != nil {
		refs = append(refs, subm)
	}
	for _, t := range d.Header.Tags {
		if t == nil {
			continue
		}
		for _, ref := range []string{t.XRef, t.Value} {
			if r := d.GetRecord(ref); d.IsRecordPointer(ref) && r != nil && !isPersonOrFamily(r) {
				refs = append(refs, ref)
			}
		}
	}
	return refs
}

// boundedSeeds checks seeds and returns them without duplicates.
func (d *Document) boundedSeeds(seeds []string) ([]string, error) {
	seen := make(map[string]bool, len(seeds))
	people := make([]string, 0, len(seeds))
	for _, seed := range seeds {
		if seen[seed] {
			continue
		}
		r := d.GetRecord(seed)
		if !d.IsRecordPointer(seed) || r == nil {
			return nil, &UnknownXRefError{XRef: seed, IsSeed: true}
		}
		if !r.IsIndividual() {
			return nil, fmt.Errorf("bounded subset: seed %q is a %s record: %w", seed, r.Type, ErrNotIndividual)
		}
		seen[seed] = true
		people = append(people, seed)
	}
	return people, nil
}

// memberFamilies returns the families with a member in people: those a
// person names with FAMC or FAMS, then those naming a person as HUSB, WIFE
// or CHIL. A FAMC or FAMS that resolves to nothing is left for the closure
// walk to report.
func (d *Document) memberFamilies(people []string) []string {
	set := make(map[string]bool, len(people))
	var families []string
	for _, xref := range people {
		set[xref] = true
		indi := d.GetIndividual(xref)
		if indi == nil {
			continue
		}
		links := slices.Concat(indi.ChildInFamilies, indi.SpouseInFamilies)
		for k := range links {
			link := &links[k]
			if d.IsRecordPointer(link.FamilyXRef) && d.GetRecord(link.FamilyXRef).IsFamily() {
				families = append(families, link.FamilyXRef)
			}
		}
	}
	for _, r := range d.Records {
		fam, ok := r.GetFamily()
		if ok && r.XRef != "" && familyHasMember(fam, set) {
			families = append(families, r.XRef)
		}
	}
	return families
}

// familyHasMember reports whether fam names one of people as HUSB, WIFE or
// CHIL.
func familyHasMember(fam *Family, people map[string]bool) bool {
	isPerson := func(xref string) bool { return people[xref] }
	if isPerson(fam.Husband) || isPerson(fam.Wife) {
		return true
	}
	if slices.ContainsFunc(fam.Children, isPerson) {
		return true
	}
	if slices.ContainsFunc(fam.ChildLinks, func(l ChildLink) bool { return isPerson(l.XRef) }) {
		return true
	}
	return slices.ContainsFunc(fam.ChildExtensions, func(c ChildExtension) bool { return isPerson(c.XRef) })
}

// isPersonOrFamily reports whether r is an individual or family record.
func isPersonOrFamily(r *Record) bool {
	return r.IsIndividual() || r.IsFamily()
}

// pruneRecord removes from r, in place, every pointer for which dropped is
// true, and reports what it removed.
func pruneRecord(r *Record, dropped func(string) bool) []DroppedPointer {
	var report []DroppedPointer
	var removed []*Tag
	hasTags := len(r.Tags) > 0
	original := r.Tags
	r.Tags, removed = pruneTags(r.Tags, dropped)
	positions := levelOnePositions(original, removed)
	for i, t := range removed {
		target := t.Value
		if !dropped(target) {
			target = t.XRef
		}
		report = append(report, DroppedPointer{
			XRef: r.XRef, Tag: t.Tag, Target: target,
			Restorable: r.IsFamily() && t.Level == 1 && (t.Tag == "HUSB" || t.Tag == "WIFE" || t.Tag == "CHIL"),
			Position:   positions[i],
		})
	}

	if tags := entityTags(r.Entity); tags != nil {
		*tags, _ = pruneTags(*tags, dropped)
	}
	walkEntity(r.Entity, func(p *string) {
		if dropped(*p) {
			if !hasTags {
				report = append(report, DroppedPointer{XRef: r.XRef, Target: *p})
			}
			*p = droppedMarker
		}
	})
	compactEntity(r.Entity)
	// Any marker left sits in a single-valued field (Family.Husband,
	// Event.FamilyXRef, a citation's raw line), which is cleared.
	walkEntity(r.Entity, func(p *string) {
		if *p == droppedMarker {
			*p = ""
		}
	})
	return report
}

// levelOnePositions returns, for each line of removed, its place among the
// level-1 lines of tags, counting from 1, or 0 for a line at another level.
// removed holds lines of tags, in order. A nil tag, which writes nothing, is
// not counted.
func levelOnePositions(tags, removed []*Tag) []int {
	positions := make([]int, len(removed))
	next, place := 0, 0
	for _, t := range tags {
		if next == len(removed) {
			break
		}
		if t == nil {
			continue
		}
		if t.Level == 1 {
			place++
		}
		if t == removed[next] {
			if t.Level == 1 {
				positions[next] = place
			}
			next++
		}
	}
	return positions
}

// pruneTags returns tags without each line whose Value or XRef is dropped,
// and without that line's subordinate lines, plus the removed lines that
// held the pointers. tags itself is not modified.
func pruneTags(tags []*Tag, dropped func(string) bool) (kept, removed []*Tag) {
	kept = tags[:0:0]
	skipBelow := -1
	for _, t := range tags {
		if t == nil {
			kept = append(kept, t)
			continue
		}
		if skipBelow >= 0 && t.Level > skipBelow {
			continue
		}
		skipBelow = -1
		if dropped(t.Value) || dropped(t.XRef) {
			removed = append(removed, t)
			skipBelow = t.Level
			continue
		}
		kept = append(kept, t)
	}
	if len(removed) == 0 {
		return tags, nil
	}
	return kept, removed
}

// entityTags returns the address of the entity's own raw Tags, or nil for an
// unknown or nil entity.
//
//nolint:gocyclo // 9 entity types × per-case nil guard; intrinsic shape
func entityTags(entity interface{}) *[]*Tag {
	switch e := entity.(type) {
	case *Individual:
		if e != nil {
			return &e.Tags
		}
	case *Family:
		if e != nil {
			return &e.Tags
		}
	case *Source:
		if e != nil {
			return &e.Tags
		}
	case *Repository:
		if e != nil {
			return &e.Tags
		}
	case *Note:
		if e != nil {
			return &e.Tags
		}
	case *MediaObject:
		if e != nil {
			return &e.Tags
		}
	case *Submitter:
		if e != nil {
			return &e.Tags
		}
	case *Submission:
		if e != nil {
			return &e.Tags
		}
	case *SharedNote:
		if e != nil {
			return &e.Tags
		}
	}
	return nil
}

// compactEntity removes the list entries whose pointer pruneRecord replaced
// with droppedMarker: a family's children, child links and child extensions,
// an individual's family links, and associations. It also removes each
// extension block holding one from the typed copies of record-level extension
// lines (event and ADDR tags, a source's TEXT tags, and the Tags of a
// substructure, #1105), as pruneTags removes it from Record.Tags.
func compactEntity(entity interface{}) {
	compactSubstructureTags(entity)
	isDropped := func(s string) bool { return s == droppedMarker }
	assoDropped := func(a *Association) bool { return a != nil && isDropped(a.IndividualXRef) }
	switch e := entity.(type) {
	case *Individual:
		if e == nil {
			return
		}
		compactAliasTags(e)
		linkDropped := func(l FamilyLink) bool { return isDropped(l.FamilyXRef) }
		e.ChildInFamilies = deleteFunc(e.ChildInFamilies, linkDropped)
		e.SpouseInFamilies = deleteFunc(e.SpouseInFamilies, linkDropped)
		e.Associations = deleteFunc(e.Associations, assoDropped)
		compactEvents(e.Events, e.Attributes, assoDropped)
		compactFamilyLinkTags(e.ChildInFamilies)
		compactFamilyLinkTags(e.SpouseInFamilies)
	case *Family:
		if e == nil {
			return
		}
		compactSpouseTags(e)
		e.Children = deleteFunc(e.Children, isDropped)
		e.ChildLinks = deleteFunc(e.ChildLinks, func(l ChildLink) bool { return isDropped(l.XRef) })
		e.ChildExtensions = deleteFunc(e.ChildExtensions, func(c ChildExtension) bool { return isDropped(c.XRef) })
		for k := range e.ChildExtensions {
			e.ChildExtensions[k].Tags = compactTags(e.ChildExtensions[k].Tags)
		}
		compactEvents(e.Events, e.Attributes, assoDropped)
	case *Source:
		if e != nil {
			e.TextTags = compactTags(e.TextTags)
			e.TitleTags = compactTags(e.TitleTags)
			e.AuthorTags = compactTags(e.AuthorTags)
			e.PublicationTags = compactTags(e.PublicationTags)
		}
	case *Repository:
		if e != nil {
			e.AddressTags = compactTags(e.AddressTags)
		}
	case *Submitter:
		if e != nil {
			e.AddressTags = compactTags(e.AddressTags)
		}
	}
}

// compactAliasTags clears the extension subtags of each dropped ALIA, as its
// raw line goes with its subordinates, and compacts the rest. The Alias stays,
// its pointer cleared later, so AliasTags stays aligned with Aliases.
func compactAliasTags(i *Individual) {
	for k, a := range i.Aliases {
		if a != nil && a.IndividualXRef == droppedMarker && k < len(i.AliasTags) {
			i.AliasTags[k] = nil
		}
	}
	i.AliasTags = compactTagLists(i.AliasTags)
}

// compactEvents removes the dropped associations of events and attributes,
// and each extension block in their Tags that holds a dropped pointer, as
// pruneTags removes it from Record.Tags.
func compactEvents(events []*Event, attrs []*Attribute, dropped func(*Association) bool) {
	for _, ev := range events {
		if ev == nil {
			continue
		}
		ev.Associations = deleteFunc(ev.Associations, dropped)
		compactAssociationTags(ev.Associations)
		compactPlaceTags(ev.PlaceDetail)
		compactMediaTags(ev.Media)
		compactNoteTags(ev.InlineNoteDetails)
		// A dropped FAMC goes with its extension subtags and its ADOP's, as
		// its raw line goes with its subordinates.
		if ev.FamilyXRef == droppedMarker {
			ev.FamilyXRefTags, ev.AdoptedByTags = nil, nil
		}
		ev.AddressTags = compactTags(ev.AddressTags)
		ev.DateTags = compactTags(ev.DateTags)
		ev.AgeTags = compactTags(ev.AgeTags)
		ev.HusbandTags = compactTags(ev.HusbandTags)
		ev.HusbandAgeTags = compactTags(ev.HusbandAgeTags)
		ev.WifeTags = compactTags(ev.WifeTags)
		ev.WifeAgeTags = compactTags(ev.WifeAgeTags)
		ev.SortDateTags = compactTags(ev.SortDateTags)
		ev.FamilyXRefTags = compactTags(ev.FamilyXRefTags)
		ev.AdoptedByTags = compactTags(ev.AdoptedByTags)
		ev.Tags = compactTags(ev.Tags)
	}
	for _, at := range attrs {
		if at == nil {
			continue
		}
		at.Associations = deleteFunc(at.Associations, dropped)
		compactAssociationTags(at.Associations)
		compactPlaceTags(at.PlaceDetail)
		compactMediaTags(at.Media)
		compactNoteTags(at.InlineNoteDetails)
		at.AddressTags = compactTags(at.AddressTags)
		at.DateTags = compactTags(at.DateTags)
		at.AgeTags = compactTags(at.AgeTags)
		at.HusbandTags = compactTags(at.HusbandTags)
		at.HusbandAgeTags = compactTags(at.HusbandAgeTags)
		at.WifeTags = compactTags(at.WifeTags)
		at.WifeAgeTags = compactTags(at.WifeAgeTags)
		at.SortDateTags = compactTags(at.SortDateTags)
		at.Tags = compactTags(at.Tags)
	}
}

// compactSpouseTags compacts a family's HusbandTags and WifeTags, and clears
// those of a dropped spouse, as its raw line goes with its subordinates.
func compactSpouseTags(f *Family) {
	if f.Husband == droppedMarker {
		f.HusbandTags = nil
	}
	if f.Wife == droppedMarker {
		f.WifeTags = nil
	}
	f.HusbandTags = compactTags(f.HusbandTags)
	f.WifeTags = compactTags(f.WifeTags)
}

// compactFamilyLinkTags compacts the Tags of each family link and of its
// inline notes.
func compactFamilyLinkTags(links []FamilyLink) {
	for k := range links {
		links[k].PedigreeTags = compactTags(links[k].PedigreeTags)
		links[k].StatusTags = compactTags(links[k].StatusTags)
		links[k].Tags = compactTags(links[k].Tags)
		compactNoteTags(links[k].InlineNoteDetails)
	}
}

// compactSubstructureTags compacts the Tags of the substructures a record
// holds directly (#1105), other than those in events, attributes and family
// links, which compactEvents and compactEntity reach after removing dropped
// entries. Like the rest of the compaction it does not descend into
// citations, whose raw lines keep their markers until pruneRecord clears
// them.
//
//nolint:gocyclo // One case per entity type, each naming its substructures.
func compactSubstructureTags(entity interface{}) {
	switch e := entity.(type) {
	case *Individual:
		if e == nil {
			return
		}
		compactIdentifierTags(&e.RefNumberTags, &e.ExternalIDTags)
		for _, n := range e.Names {
			if n == nil {
				continue
			}
			n.TypeTags = compactTags(n.TypeTags)
			n.TransliterationTags = compactTagLists(n.TransliterationTags)
			n.PhoneticTags = compactTagLists(n.PhoneticTags)
			n.RomanizedTags = compactTagLists(n.RomanizedTags)
			n.Tags = compactTags(n.Tags)
			compactNoteTags(n.InlineNoteDetails)
		}
		compactAssociationTags(e.Associations)
		compactNoteTags(e.InlineNoteDetails)
		compactMediaTags(e.Media)
		compactOrdinanceTags(e.LDSOrdinances)
		compactChangeDateTags(e.ChangeDate, e.CreationDate)
	case *Family:
		if e == nil {
			return
		}
		compactIdentifierTags(&e.RefNumberTags, &e.ExternalIDTags)
		compactAssociationTags(e.Associations)
		compactNoteTags(e.InlineNoteDetails)
		compactMediaTags(e.Media)
		compactOrdinanceTags(e.LDSOrdinances)
		compactChangeDateTags(e.ChangeDate, e.CreationDate)
	case *Source:
		if e == nil {
			return
		}
		compactIdentifierTags(&e.RefNumberTags, &e.ExternalIDTags)
		for _, l := range e.RepositoryLinks {
			if l != nil {
				l.CallNumberTags = compactTagLists(l.CallNumberTags)
				l.CallNumberMediaTypeTags = compactTagLists(l.CallNumberMediaTypeTags)
				l.Tags = compactTags(l.Tags)
				compactNoteTags(l.InlineNoteDetails)
			}
		}
		if e.Data != nil {
			e.Data.EventTags = compactTagLists(e.Data.EventTags)
			e.Data.EventDateTags = compactTagLists(e.Data.EventDateTags)
			e.Data.Tags = compactTags(e.Data.Tags)
			compactNoteTags(e.Data.InlineNoteDetails)
			for _, ev := range e.Data.Events {
				if ev != nil {
					compactPlaceTags(ev.PlaceDetail)
				}
			}
		}
		compactNoteTags(e.InlineNoteDetails)
		compactMediaTags(e.Media)
		compactChangeDateTags(e.ChangeDate, e.CreationDate)
	case *Repository:
		if e != nil {
			compactIdentifierTags(&e.RefNumberTags, &e.ExternalIDTags)
			compactNoteTags(e.InlineNoteDetails)
			compactChangeDateTags(e.ChangeDate, e.CreationDate)
		}
	case *Submitter:
		if e != nil {
			compactIdentifierTags(&e.RefNumberTags, &e.ExternalIDTags)
			compactNoteTags(e.InlineNoteDetails)
			compactMediaTags(e.Media)
			compactChangeDateTags(e.ChangeDate, e.CreationDate)
		}
	case *MediaObject:
		if e != nil {
			compactIdentifierTags(&e.RefNumberTags, &e.ExternalIDTags)
			e.BlobTags = compactTags(e.BlobTags)
			compactFileTags(e.Files)
			compactNoteTags(e.InlineNoteDetails)
			compactChangeDateTags(e.ChangeDate, e.CreationDate)
		}
	case *Note:
		if e != nil {
			compactIdentifierTags(&e.RefNumberTags, &e.ExternalIDTags)
			compactChangeDateTags(e.ChangeDate)
		}
	case *SharedNote:
		if e != nil {
			compactIdentifierTags(&e.RefNumberTags, &e.ExternalIDTags)
			e.TranslationTags = compactTagLists(e.TranslationTags)
			compactChangeDateTags(e.ChangeDate, e.CreationDate)
		}
	case *Submission:
		if e != nil {
			compactChangeDateTags(e.ChangeDate)
		}
	}
}

// compactNoteTags compacts the extension subtags of each inline note's details.
func compactNoteTags(details []*InlineNoteDetail) {
	for _, d := range details {
		if d != nil {
			d.TranslationTags = compactTagLists(d.TranslationTags)
			d.Tags = compactTags(d.Tags)
		}
	}
}

// compactAssociationTags compacts the Tags of each association and of its
// inline notes.
func compactAssociationTags(assocs []*Association) {
	for _, a := range assocs {
		if a != nil {
			a.RoleTags = compactTags(a.RoleTags)
			a.Tags = compactTags(a.Tags)
			compactNoteTags(a.InlineNoteDetails)
		}
	}
}

// compactPlaceTags compacts the extension subtags a place holds and those of
// its inline notes.
func compactPlaceTags(p *PlaceDetail) {
	if p != nil {
		p.TranslationTags = compactTagLists(p.TranslationTags)
		p.PhoneticTags = compactTagLists(p.PhoneticTags)
		p.RomanizedTags = compactTagLists(p.RomanizedTags)
		p.ExternalIDTags = compactTagLists(p.ExternalIDTags)
		p.CoordinatesTags = compactTags(p.CoordinatesTags)
		p.Tags = compactTags(p.Tags)
		compactNoteTags(p.InlineNoteDetails)
	}
}

// compactMediaTags compacts the Tags of each media link, its files and its
// inline notes.
func compactMediaTags(links []*MediaLink) {
	for _, l := range links {
		if l != nil {
			l.CropTags = compactTags(l.CropTags)
			l.Tags = compactTags(l.Tags)
			compactFileTags(l.Files)
			compactNoteTags(l.InlineNoteDetails)
		}
	}
}

// compactFileTags compacts the extension subtags each file holds.
func compactFileTags(files []*MediaFile) {
	for _, f := range files {
		if f != nil {
			f.FormTags = compactTags(f.FormTags)
			f.MediaTypeTags = compactTags(f.MediaTypeTags)
			f.TranslationTags = compactTagLists(f.TranslationTags)
			f.Tags = compactTags(f.Tags)
		}
	}
}

// compactOrdinanceTags compacts the Tags of each ordinance, its place and its
// inline notes.
func compactOrdinanceTags(ords []*LDSOrdinance) {
	for _, o := range ords {
		if o == nil {
			continue
		}
		o.DateTags = compactTags(o.DateTags)
		o.StatusTags = compactTags(o.StatusTags)
		o.StatusDateTags = compactTags(o.StatusDateTags)
		o.Tags = compactTags(o.Tags)
		compactPlaceTags(o.PlaceDetail)
		compactNoteTags(o.InlineNoteDetails)
	}
}

// compactChangeDateTags compacts the Tags of each CHAN or CREA and of its
// inline notes.
func compactChangeDateTags(dates ...*ChangeDate) {
	for _, cd := range dates {
		if cd != nil {
			cd.DateTags = compactTags(cd.DateTags)
			cd.Tags = compactTags(cd.Tags)
			compactNoteTags(cd.InlineNoteDetails)
		}
	}
}

// compactTags removes from tags each block whose line holds a dropped
// pointer, with its subordinates, returning nil when nothing is left.
func compactTags(tags []*Tag) []*Tag {
	kept, _ := pruneTags(tags, func(s string) bool { return s == droppedMarker })
	if len(kept) == 0 {
		return nil
	}
	return kept
}

// compactTagLists compacts each entry of an index-aligned holder of extension
// subtags (#1111), keeping every entry at its index, and returns nil when no
// entry is left with tags.
func compactTagLists(lists [][]*Tag) [][]*Tag {
	empty := true
	for k := range lists {
		lists[k] = compactTags(lists[k])
		empty = empty && lists[k] == nil
	}
	if empty {
		return nil
	}
	return lists
}

// compactIdentifierTags compacts a record's RefNumberTags and ExternalIDTags.
func compactIdentifierTags(refNumberTags, externalIDTags *[][]*Tag) {
	*refNumberTags = compactTagLists(*refNumberTags)
	*externalIDTags = compactTagLists(*externalIDTags)
}

// deleteFunc is slices.DeleteFunc, returning nil rather than an empty slice
// when nothing is left, as the decoder leaves a list it found no entries for.
func deleteFunc[S ~[]E, E any](s S, del func(E) bool) S {
	s = slices.DeleteFunc(s, del)
	if len(s) == 0 {
		return nil
	}
	return s
}
