package merge

import (
	"slices"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Conflict is one substructure of drop that Sources, Repositories or Media
// did not carry to keep, because its line may occur only once in the record
// and keep holds a different one, or, with Carried set, a FILE of drop that
// Media added beside keep's FILE. Keep is keep's substructure, which the
// merged document has; Drop is drop's, repointed, which it does not unless
// Carried is set, so a caller that wants its value (as a note, say) takes it
// from here. Media reports a line under a link to drop that it did not carry
// to the link to keep it folded that link into the same way, at the link's
// level. When drop itself
// repeats such a line and keep has none, drop's first is carried and Keep is
// that line, for each later one. FoldEvent reports the lines of an event it
// folds the same way (FoldReport.Conflicts), one level down.
type Conflict struct {
	Keep, Drop Substructure
	// Carried reports that Drop is in the merged document too: a FILE of
	// drop that Media added beside keep's, since a media record may name
	// more than one file. It is false for every other conflict.
	Carried bool
	// Link is where the link to drop was, when Media reports a line under
	// it: the holding record's xref and the tag path to the link, as in
	// RecordMergeReport.Collapsed, so a caller can tell which link lost
	// which line. Like Collapsed, it names no occurrence, so two links with
	// the same path in one record (under two BIRT, say) report the same
	// Link. Its Path is its own, shared with neither Collapsed nor another
	// Conflict. It is the zero Reference for every other conflict.
	Link gedcom.Reference
}

// Sources is Individuals for two source records, with one difference: most
// level-1 lines of a source may occur only once, so drop's lines are not
// simply added beside keep's.
//
//   - A line that may occur only once (TITL, AUTH, PUBL, ABBR, TEXT, DATA,
//     CHAN; see below) is carried to keep when keep has none (only the
//     first, if drop repeats it; the rest are conflicts). When both have
//     one and they are identical, line for line, drop's is deduplicated.
//     When they differ, keep's stays and drop's is not carried: the pair is
//     listed in RecordMergeReport.Conflicts, and choosing between them is
//     the caller's job. Two records rarely share a CHAN, so expect one
//     there.
//   - Every other line (NOTE, OBJE, REFN, REPO, vendor tags) is added and
//     deduplicated as Individuals does it.
//   - Every pointer to drop anywhere in the document, at any level, in
//     typed fields and raw Tags alike (citations under records, events,
//     names and notes, vendor tags), is rewritten to name keep. No citation
//     is removed, even one that then repeats a sibling line for line, and
//     the lines under a citation (PAGE, DATA, QUAY, vendor tags) are not
//     touched: RecordMergeReport.Collapsed is always empty.
//   - drop is removed from Records and XRefMap.
//
// Which lines may occur only once is each version's own grammar: REPO does
// under a 5.5 source and not under a 5.5.1 or 7.0 one, RIN does in 5.5 and
// 5.5.1, CREA in 7.0. The version is the one the header declares, or else
// the one the decoder detected; for a document with neither, only the lines
// that may occur once in every version are held to it. A tag the version
// does not define, such as a vendor tag, may repeat.
//
// Errors, the treatment of doc and the rebuilding of keep's Entity are as
// for Individuals.
func Sources(doc *gedcom.Document, keep, drop string, opts RecordMergeOptions) (*gedcom.Document, *RecordMergeReport, error) {
	return mergeRecords(doc, gedcom.RecordTypeSource, keep, drop, opts)
}

// Repositories is Sources for two repository records. The lines that may
// occur only once are NAME, ADDR and CHAN, with RIN in 5.5 and 5.5.1 and
// CREA in 7.0; PHON, EMAIL, FAX, WWW, NOTE, REFN and vendor tags are added
// and deduplicated. Pointers to drop (the REPO lines of sources) are
// repointed to keep, and as in Individuals one that would then repeat a
// sibling line for line, such as the second REPO of a source that cited
// both repositories with the same call number, is removed and listed in
// RecordMergeReport.Collapsed.
func Repositories(doc *gedcom.Document, keep, drop string, opts RecordMergeOptions) (*gedcom.Document, *RecordMergeReport, error) {
	return mergeRecords(doc, gedcom.RecordTypeRepository, keep, drop, opts)
}

// onceRule is what a merge of two records of type typ does with a level-1
// line of drop that may occur only once in the record, by the GEDCOM
// version of the document under header (onceIn).
type onceRule struct {
	header *gedcom.Header
	typ    gedcom.RecordType
	// tags is the level-1 tags that may occur only once.
	tags map[string]bool
}

func newOnceRule(doc *gedcom.Document, typ gedcom.RecordType) *onceRule {
	return &onceRule{header: doc.Header, typ: typ,
		tags: onceIn(doc.Header, func(t onceTable) []string { return t[string(typ)].tags })}
}

// conflicts reports whether such a line that keep holds differently is
// left out as a conflict (sources, repositories and media) rather than
// folded into keep's when the values match (individuals and families).
func (o *onceRule) conflicts() bool {
	return o.typ == gedcom.RecordTypeSource || o.typ == gedcom.RecordTypeRepository || o.typ == gedcom.RecordTypeMedia
}

// match returns the index of the first of subs that drop's level-1 line d
// folds into, or -1 when none does: d's tag may occur only once (or d is a
// media record's FILE, isMediaFile), the line
// has d's tag and value (CONT and CONC lines included), and each line
// directly under d that may occur only once under that tag is one the line
// lacks or covers (holds with the same value, CONT and CONC lines included,
// and at least the other lines beneath it), so the fold
// repeats nothing.
func (o *onceRule) match(subs []*node, d *node) int {
	if !o.tags[d.tag.Tag] && !o.isMediaFile(d) {
		return -1
	}
	under := onceIn(o.header, func(t onceTable) []string { return t[string(o.typ)].children[d.tag.Tag] })
	return slices.IndexFunc(subs, func(k *node) bool {
		if k.tag.Tag != d.tag.Tag || fullValue(k) != fullValue(d) {
			return false
		}
		for _, c := range d.children {
			if isContinuation(d, c) || !under[c.tag.Tag] || slices.ContainsFunc(k.children, func(x *node) bool { return covers(x, c) }) {
				continue
			}
			if slices.ContainsFunc(k.children, func(x *node) bool { return x.tag.Tag == c.tag.Tag }) {
				return false
			}
		}
		return true
	})
}

// foldCovered is foldChildren for d folded into k by onceRule.match, except
// that a line under d that a line under k covers is not added.
func foldCovered(k, d *node) {
	for _, c := range d.children {
		if !isContinuation(d, c) && !slices.ContainsFunc(k.children, func(x *node) bool { return covers(x, c) }) {
			k.children = insertAfterLastSameTag(k.children, c)
		}
	}
}

// collapsesRepeats reports whether merging two records of type typ removes a
// pointer line that, once repointed, would repeat a sibling. A source's
// pointers are citations, and a merge of sources leaves every citation in
// place.
func collapsesRepeats(typ gedcom.RecordType) bool {
	return typ != gedcom.RecordTypeSource
}
