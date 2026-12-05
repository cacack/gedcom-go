package converter

import (
	"slices"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// voidPointerReason explains each @VOID@ pointer a downgrade removes.
const voidPointerReason = "GEDCOM 5.5/5.5.1 has no null pointer; @VOID@ would be an XRef no record defines"

// dropVoidPointers removes every GEDCOM 7.0 @VOID@ null pointer on a 7.0 ->
// 5.5/5.5.1 downgrade, together with the structure that holds it, and reports
// each as data loss (issue #670). In 5.x @VOID@ is an ordinary identifier, so
// a kept one would be a dangling pointer that Subset and the validator reject.
//
// Both representations are pruned, as dropV7OnlyTags does: each tag whose
// value or XRef is @VOID@ is removed with its subordinate block from the
// header's, each record's and each entity's Tags, and each typed structure
// whose pointer is @VOID@ (a FAMC/FAMS link, ASSO, citation, media link,
// repository link, or note pointer) is removed from its entity. A HUSB, WIFE,
// header SUBM or LDS FAMC pointer is cleared instead, since its field is a
// plain string. A record without Tags is reported from its entity.
func dropVoidPointers(doc *gedcom.Document, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	var affected []string
	lost := false

	if h := doc.Header; h != nil {
		var removed []removedBlock
		h.Tags, removed = dropTagBlocksIn(h.Tags, isVoidPointerTag)
		if h.Submitter == v7NullXRef {
			h.Submitter = ""
			if !slices.ContainsFunc(removed, func(b removedBlock) bool { return b.tag() == "SUBM" }) {
				removed = append(removed, removedBlock{path: []string{"SUBM"}})
			}
		}
		for _, b := range removed {
			lost = true
			report.AddDropped(b.droppedNote("HEAD", "", b.tag()+" "+v7NullXRef, voidPointerReason))
		}
	}

	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		hadTags := len(record.Tags) > 0
		removed := dropTagBlocks(record, isVoidPointerTag)
		entityRemoved := pruneVoidEntity(record.Entity)
		if !hadTags && entityRemoved {
			// The entity names no tag, so the note is for the record.
			lost = true
			affected = append(affected, record.XRef)
			report.AddDropped(gedcom.ConversionNote{
				Path:     BuildNestedPath(string(record.Type), record.XRef),
				Original: v7NullXRef,
				Reason:   voidPointerReason,
			})
			continue
		}
		if len(removed) == 0 {
			continue
		}
		lost = true
		affected = append(affected, record.XRef)
		for _, b := range removed {
			report.AddDropped(b.droppedNote(string(record.Type), record.XRef, b.tag()+" "+v7NullXRef, voidPointerReason))
		}
	}

	if lost {
		report.AddDataLoss(gedcom.DataLossItem{
			Feature:         "@VOID@ null pointers",
			Reason:          "GEDCOM " + targetVersion.String() + " has no null pointer",
			AffectedRecords: affected,
		})
	}
}

// isVoidPointerTag reports whether tag points at the 7.0 null pointer.
func isVoidPointerTag(tag *gedcom.Tag) bool {
	return tag.Value == v7NullXRef || tag.XRef == v7NullXRef
}

func isVoid(s string) bool { return s == v7NullXRef }

// voidPruner removes @VOID@ pointers from a typed entity, mirroring the
// pointer fields gedcom's XRef walker visits, and records whether it removed
// any.
type voidPruner struct{ removed bool }

// pruneVoidEntity removes every @VOID@ pointer from entity and reports whether
// it removed any.
func pruneVoidEntity(entity any) bool {
	p := &voidPruner{}
	switch e := entity.(type) {
	case *gedcom.Individual:
		p.individual(e)
	case *gedcom.Family:
		p.family(e)
	case *gedcom.Source:
		p.source(e)
	case *gedcom.Repository:
		if e != nil {
			e.NoteXRefs = p.strings(e.NoteXRefs)
			p.inlineNoteDetails(e.InlineNoteDetails)
			p.changeDate(e.ChangeDate)
			p.changeDate(e.CreationDate)
			e.AddressTags = p.tags(e.AddressTags)
			p.identifierTags(&e.RefNumberTags, &e.ExternalIDTags)
			e.Tags = p.tags(e.Tags)
		}
	case *gedcom.Note:
		if e != nil {
			e.SourceCitations = p.citations(e.SourceCitations)
			p.changeDate(e.ChangeDate)
			p.identifierTags(&e.RefNumberTags, &e.ExternalIDTags)
			e.Tags = p.tags(e.Tags)
		}
	case *gedcom.MediaObject:
		p.media(e)
	case *gedcom.Submitter:
		if e != nil {
			e.NoteXRefs = p.strings(e.NoteXRefs)
			p.inlineNoteDetails(e.InlineNoteDetails)
			e.Media = p.mediaLinks(e.Media)
			p.changeDate(e.ChangeDate)
			p.changeDate(e.CreationDate)
			e.AddressTags = p.tags(e.AddressTags)
			p.identifierTags(&e.RefNumberTags, &e.ExternalIDTags)
			e.Tags = p.tags(e.Tags)
		}
	case *gedcom.Submission:
		p.submission(e)
	case *gedcom.SharedNote:
		if e != nil {
			e.SourceCitations = p.citations(e.SourceCitations)
			p.changeDate(e.ChangeDate)
			p.changeDate(e.CreationDate)
			e.TranslationTags = p.tagLists(e.TranslationTags)
			p.identifierTags(&e.RefNumberTags, &e.ExternalIDTags)
			e.Tags = p.tags(e.Tags)
		}
	}
	return p.removed
}

// deleteVoid removes each element of s whose pointer (ref) is @VOID@.
func deleteVoid[T any](p *voidPruner, s []T, ref func(T) string) []T {
	out := slices.DeleteFunc(s, func(v T) bool { return isVoid(ref(v)) })
	if len(out) != len(s) {
		p.removed = true
	}
	return out
}

// deleteVoidAligned removes each element of s whose pointer (ref) is @VOID@,
// with its entry in holder, the index-aligned holder of the elements'
// extension subtags (#1111), so the two stay aligned.
func deleteVoidAligned[T any](p *voidPruner, s []T, holder [][]*gedcom.Tag, ref func(T) string) ([]T, [][]*gedcom.Tag) {
	var keptTags [][]*gedcom.Tag
	kept := s[:0]
	for k, v := range s {
		if isVoid(ref(v)) {
			p.removed = true
			continue
		}
		if k < len(holder) && holder[k] != nil {
			for len(keptTags) < len(kept) {
				keptTags = append(keptTags, nil)
			}
			keptTags = append(keptTags, holder[k])
		}
		kept = append(kept, v)
	}
	clear(s[len(kept):])
	return kept, keptTags
}

func (p *voidPruner) strings(ss []string) []string {
	return deleteVoid(p, ss, func(s string) string { return s })
}

// clear empties a single pointer field that holds @VOID@.
func (p *voidPruner) clear(s *string) {
	if isVoid(*s) {
		*s = ""
		p.removed = true
	}
}

func (p *voidPruner) tags(tags []*gedcom.Tag) []*gedcom.Tag {
	out, removed := dropTagBlocksIn(tags, isVoidPointerTag)
	if len(removed) > 0 {
		p.removed = true
	}
	return out
}

// tagLists prunes each entry of an index-aligned holder of extension subtags
// (#1111), keeping every entry at its index.
func (p *voidPruner) tagLists(lists [][]*gedcom.Tag) [][]*gedcom.Tag {
	for k := range lists {
		lists[k] = p.tags(lists[k])
	}
	return lists
}

// identifierTags prunes a record's RefNumberTags and ExternalIDTags.
func (p *voidPruner) identifierTags(refNumberTags, externalIDTags *[][]*gedcom.Tag) {
	*refNumberTags = p.tagLists(*refNumberTags)
	*externalIDTags = p.tagLists(*externalIDTags)
}

func (p *voidPruner) individual(i *gedcom.Individual) {
	if i == nil {
		return
	}
	i.ChildInFamilies = p.familyLinks(i.ChildInFamilies)
	i.SpouseInFamilies = p.familyLinks(i.SpouseInFamilies)
	for _, n := range i.Names {
		if n == nil {
			continue
		}
		n.NoteXRefs = p.strings(n.NoteXRefs)
		p.inlineNoteDetails(n.InlineNoteDetails)
		n.SourceCitations = p.citations(n.SourceCitations)
		n.TypeTags = p.tags(n.TypeTags)
		n.TransliterationTags = p.tagLists(n.TransliterationTags)
		n.PhoneticTags = p.tagLists(n.PhoneticTags)
		n.RomanizedTags = p.tagLists(n.RomanizedTags)
		n.Tags = p.tags(n.Tags)
	}
	i.NoteXRefs = p.strings(i.NoteXRefs)
	p.inlineNoteDetails(i.InlineNoteDetails)
	if i.SexDetail != nil {
		i.SexDetail.NoteXRefs = p.strings(i.SexDetail.NoteXRefs)
		i.SexDetail.SourceCitations = p.citations(i.SexDetail.SourceCitations)
	}
	i.Associations = p.associations(i.Associations)
	// A void ALIA goes with its extension subtags, as its raw line goes with
	// its subordinates.
	i.Aliases, i.AliasTags = deleteVoidAligned(p, i.Aliases, i.AliasTags, func(a *gedcom.Alias) string {
		if a == nil {
			return ""
		}
		return a.IndividualXRef
	})
	i.AliasTags = p.tagLists(i.AliasTags)
	i.AncestorInterestXRefs = p.strings(i.AncestorInterestXRefs)
	i.DescendantInterestXRefs = p.strings(i.DescendantInterestXRefs)
	i.SourceCitations = p.citations(i.SourceCitations)
	i.Media = p.mediaLinks(i.Media)
	p.events(i.Events)
	p.attributes(i.Attributes)
	p.ordinances(i.LDSOrdinances)
	p.changeDate(i.ChangeDate)
	p.changeDate(i.CreationDate)
	p.identifierTags(&i.RefNumberTags, &i.ExternalIDTags)
	i.Tags = p.tags(i.Tags)
}

func (p *voidPruner) family(f *gedcom.Family) {
	if f == nil {
		return
	}
	// A void spouse goes with its extension subtags, as its raw line goes
	// with its subordinates.
	if isVoid(f.Husband) {
		f.HusbandTags = nil
	}
	if isVoid(f.Wife) {
		f.WifeTags = nil
	}
	p.clear(&f.Husband)
	p.clear(&f.Wife)
	f.HusbandTags = p.tags(f.HusbandTags)
	f.WifeTags = p.tags(f.WifeTags)
	f.Children = p.strings(f.Children)
	f.ChildLinks = deleteVoid(p, f.ChildLinks, func(l gedcom.ChildLink) string { return l.XRef })
	f.ChildExtensions = deleteVoid(p, f.ChildExtensions, func(c gedcom.ChildExtension) string { return c.XRef })
	for k := range f.ChildExtensions {
		f.ChildExtensions[k].Tags = p.tags(f.ChildExtensions[k].Tags)
	}
	f.NoteXRefs = p.strings(f.NoteXRefs)
	p.inlineNoteDetails(f.InlineNoteDetails)
	f.Associations = p.associations(f.Associations)
	f.SourceCitations = p.citations(f.SourceCitations)
	f.Media = p.mediaLinks(f.Media)
	p.events(f.Events)
	p.attributes(f.Attributes)
	p.ordinances(f.LDSOrdinances)
	p.changeDate(f.ChangeDate)
	p.changeDate(f.CreationDate)
	p.identifierTags(&f.RefNumberTags, &f.ExternalIDTags)
	f.Tags = p.tags(f.Tags)
}

func (p *voidPruner) source(s *gedcom.Source) {
	if s == nil {
		return
	}
	s.RepositoryLinks = deleteVoid(p, s.RepositoryLinks, func(l *gedcom.SourceRepositoryLink) string {
		if l == nil {
			return ""
		}
		return l.XRef
	})
	for _, l := range s.RepositoryLinks {
		if l == nil {
			continue
		}
		l.NoteXRefs = p.strings(l.NoteXRefs)
		p.inlineNoteDetails(l.InlineNoteDetails)
		l.CallNumberTags = p.tagLists(l.CallNumberTags)
		l.CallNumberMediaTypeTags = p.tagLists(l.CallNumberMediaTypeTags)
		l.Tags = p.tags(l.Tags)
	}
	s.NoteXRefs = p.strings(s.NoteXRefs)
	p.inlineNoteDetails(s.InlineNoteDetails)
	s.Media = p.mediaLinks(s.Media)
	if s.Data != nil {
		s.Data.NoteXRefs = p.strings(s.Data.NoteXRefs)
		p.inlineNoteDetails(s.Data.InlineNoteDetails)
		for _, e := range s.Data.Events {
			if e != nil {
				p.place(e.PlaceDetail)
			}
		}
		s.Data.EventTags = p.tagLists(s.Data.EventTags)
		s.Data.EventDateTags = p.tagLists(s.Data.EventDateTags)
		s.Data.Tags = p.tags(s.Data.Tags)
	}
	p.changeDate(s.ChangeDate)
	p.changeDate(s.CreationDate)
	s.TextTags = p.tags(s.TextTags)
	s.TitleTags = p.tags(s.TitleTags)
	s.AuthorTags = p.tags(s.AuthorTags)
	s.PublicationTags = p.tags(s.PublicationTags)
	p.identifierTags(&s.RefNumberTags, &s.ExternalIDTags)
	s.Tags = p.tags(s.Tags)
}

func (p *voidPruner) submission(s *gedcom.Submission) {
	if s == nil {
		return
	}
	p.clear(&s.SubmitterXRef)
	s.NoteXRefs = p.strings(s.NoteXRefs)
	p.changeDate(s.ChangeDate)
	s.Tags = p.tags(s.Tags)
}

func (p *voidPruner) media(m *gedcom.MediaObject) {
	if m == nil {
		return
	}
	m.NoteXRefs = p.strings(m.NoteXRefs)
	p.inlineNoteDetails(m.InlineNoteDetails)
	m.SharedNoteXRefs = p.strings(m.SharedNoteXRefs)
	m.SourceCitations = p.citations(m.SourceCitations)
	p.changeDate(m.ChangeDate)
	p.changeDate(m.CreationDate)
	p.mediaFiles(m.Files)
	p.identifierTags(&m.RefNumberTags, &m.ExternalIDTags)
	m.BlobTags = p.tags(m.BlobTags)
	m.Tags = p.tags(m.Tags)
}

func (p *voidPruner) familyLinks(links []gedcom.FamilyLink) []gedcom.FamilyLink {
	links = deleteVoid(p, links, func(l gedcom.FamilyLink) string { return l.FamilyXRef })
	for k := range links {
		links[k].NoteXRefs = p.strings(links[k].NoteXRefs)
		p.inlineNoteDetails(links[k].InlineNoteDetails)
		links[k].PedigreeTags = p.tags(links[k].PedigreeTags)
		links[k].StatusTags = p.tags(links[k].StatusTags)
		links[k].Tags = p.tags(links[k].Tags)
	}
	return links
}

func (p *voidPruner) inlineNoteDetails(details []*gedcom.InlineNoteDetail) {
	for _, d := range details {
		if d != nil {
			d.SourceCitations = p.citations(d.SourceCitations)
			d.TranslationTags = p.tagLists(d.TranslationTags)
			d.Tags = p.tags(d.Tags)
		}
	}
}

func (p *voidPruner) associations(assocs []*gedcom.Association) []*gedcom.Association {
	assocs = deleteVoid(p, assocs, func(a *gedcom.Association) string {
		if a == nil {
			return ""
		}
		return a.IndividualXRef
	})
	for _, a := range assocs {
		if a == nil {
			continue
		}
		a.NoteXRefs = p.strings(a.NoteXRefs)
		p.inlineNoteDetails(a.InlineNoteDetails)
		a.SourceCitations = p.citations(a.SourceCitations)
		a.RoleTags = p.tags(a.RoleTags)
		a.Tags = p.tags(a.Tags)
	}
	return assocs
}

func (p *voidPruner) citations(cites []*gedcom.SourceCitation) []*gedcom.SourceCitation {
	cites = deleteVoid(p, cites, func(c *gedcom.SourceCitation) string {
		if c == nil {
			return ""
		}
		return c.SourceXRef
	})
	for _, c := range cites {
		if c == nil {
			continue
		}
		c.NoteXRefs = p.strings(c.NoteXRefs)
		p.inlineNoteDetails(c.InlineNoteDetails)
		c.Media = p.mediaLinks(c.Media)
		c.EventTags = p.tags(c.EventTags)
		c.EventRoleTags = p.tags(c.EventRoleTags)
		c.TextTags = p.tagLists(c.TextTags)
		if c.Data != nil {
			c.Data.DateTags = p.tags(c.Data.DateTags)
			c.Data.TextTags = p.tagLists(c.Data.TextTags)
		}
	}
	return cites
}

func (p *voidPruner) mediaLinks(links []*gedcom.MediaLink) []*gedcom.MediaLink {
	links = deleteVoid(p, links, func(l *gedcom.MediaLink) string {
		if l == nil {
			return ""
		}
		return l.MediaXRef
	})
	for _, l := range links {
		if l == nil {
			continue
		}
		l.NoteXRefs = p.strings(l.NoteXRefs)
		p.inlineNoteDetails(l.InlineNoteDetails)
		p.mediaFiles(l.Files)
		l.CropTags = p.tags(l.CropTags)
		l.Tags = p.tags(l.Tags)
	}
	return links
}

func (p *voidPruner) mediaFiles(files []*gedcom.MediaFile) {
	for _, f := range files {
		if f != nil {
			f.FormTags = p.tags(f.FormTags)
			f.MediaTypeTags = p.tags(f.MediaTypeTags)
			f.TranslationTags = p.tagLists(f.TranslationTags)
			f.Tags = p.tags(f.Tags)
		}
	}
}

func (p *voidPruner) events(events []*gedcom.Event) {
	for _, e := range events {
		if e == nil {
			continue
		}
		e.NoteXRefs = p.strings(e.NoteXRefs)
		p.inlineNoteDetails(e.InlineNoteDetails)
		p.place(e.PlaceDetail)
		e.SourceCitations = p.citations(e.SourceCitations)
		e.Media = p.mediaLinks(e.Media)
		e.Associations = p.associations(e.Associations)
		// A void FAMC goes with its extension subtags and its ADOP's, as its
		// raw line goes with its subordinates.
		if isVoid(e.FamilyXRef) {
			e.FamilyXRefTags, e.AdoptedByTags = nil, nil
		}
		p.clear(&e.FamilyXRef)
		e.AddressTags = p.tags(e.AddressTags)
		e.DateTags = p.tags(e.DateTags)
		e.AgeTags = p.tags(e.AgeTags)
		e.HusbandTags = p.tags(e.HusbandTags)
		e.HusbandAgeTags = p.tags(e.HusbandAgeTags)
		e.WifeTags = p.tags(e.WifeTags)
		e.WifeAgeTags = p.tags(e.WifeAgeTags)
		e.SortDateTags = p.tags(e.SortDateTags)
		e.FamilyXRefTags = p.tags(e.FamilyXRefTags)
		e.AdoptedByTags = p.tags(e.AdoptedByTags)
		e.Tags = p.tags(e.Tags)
	}
}

func (p *voidPruner) attributes(attrs []*gedcom.Attribute) {
	for _, a := range attrs {
		if a == nil {
			continue
		}
		a.NoteXRefs = p.strings(a.NoteXRefs)
		p.inlineNoteDetails(a.InlineNoteDetails)
		p.place(a.PlaceDetail)
		a.SourceCitations = p.citations(a.SourceCitations)
		a.Media = p.mediaLinks(a.Media)
		a.Associations = p.associations(a.Associations)
		a.AddressTags = p.tags(a.AddressTags)
		a.DateTags = p.tags(a.DateTags)
		a.AgeTags = p.tags(a.AgeTags)
		a.HusbandTags = p.tags(a.HusbandTags)
		a.HusbandAgeTags = p.tags(a.HusbandAgeTags)
		a.WifeTags = p.tags(a.WifeTags)
		a.WifeAgeTags = p.tags(a.WifeAgeTags)
		a.SortDateTags = p.tags(a.SortDateTags)
		a.Tags = p.tags(a.Tags)
	}
}

func (p *voidPruner) place(pd *gedcom.PlaceDetail) {
	if pd != nil {
		pd.NoteXRefs = p.strings(pd.NoteXRefs)
		p.inlineNoteDetails(pd.InlineNoteDetails)
		pd.TranslationTags = p.tagLists(pd.TranslationTags)
		pd.PhoneticTags = p.tagLists(pd.PhoneticTags)
		pd.RomanizedTags = p.tagLists(pd.RomanizedTags)
		pd.ExternalIDTags = p.tagLists(pd.ExternalIDTags)
		pd.CoordinatesTags = p.tags(pd.CoordinatesTags)
		pd.Tags = p.tags(pd.Tags)
	}
}

func (p *voidPruner) ordinances(ords []*gedcom.LDSOrdinance) {
	for _, o := range ords {
		if o == nil {
			continue
		}
		p.clear(&o.FamilyXRef)
		o.NoteXRefs = p.strings(o.NoteXRefs)
		p.inlineNoteDetails(o.InlineNoteDetails)
		p.place(o.PlaceDetail)
		o.SourceCitations = p.citations(o.SourceCitations)
		o.DateTags = p.tags(o.DateTags)
		o.StatusTags = p.tags(o.StatusTags)
		o.StatusDateTags = p.tags(o.StatusDateTags)
		o.Tags = p.tags(o.Tags)
	}
}

func (p *voidPruner) changeDate(cd *gedcom.ChangeDate) {
	if cd != nil {
		cd.NoteXRefs = p.strings(cd.NoteXRefs)
		p.inlineNoteDetails(cd.InlineNoteDetails)
		cd.DateTags = p.tags(cd.DateTags)
		cd.Tags = p.tags(cd.Tags)
	}
}
