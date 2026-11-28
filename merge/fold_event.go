package merge

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/errmark"
)

// FoldEventOptions configures FoldEvent.
type FoldEventOptions struct {
	// NotePrefix, when not empty, has FoldEvent write each conflict of
	// drop's under keep as a NOTE: "NOTE <NotePrefix><TAG> <value>", the
	// dropped line's tag and value, with CONT lines for the value's line
	// breaks. For a conflicting line other than the event itself, each line
	// beneath it follows on a line of its own as "<level> <TAG> <value>",
	// its level counted from the conflicting line, so "PLAC Salem" then
	// "1 MAP" then "2 LATI N42.5". The prefix is written as given, in wire
	// form, as a Tag.Value is. The zero value ("") refuses to fold two
	// events with any conflict.
	NotePrefix string
}

// FoldEvent returns a copy of doc with drop, a level-1 event or attribute
// of the individual or family xref, folded into keep, another of that
// record with the same tag. It is FoldSubstructure for two events the
// caller names, except that it compares the lines an event may hold only
// once instead of moving drop's beside keep's:
//
//   - The lines directly under the event that the GEDCOM grammar allows at
//     most once there (PLAC, DATE, TYPE, AGE, ADDR, CAUS, a BIRT's FAMC, a
//     family event's HUSB and WIFE, and the rest) are compared line for
//     line, the lines beneath them included. One of drop's that keep holds
//     identically is not carried; one keep lacks is moved under keep; one
//     that differs from keep's is a conflict, and keep's stays.
//   - The two events' own values, read with their CONT and CONC lines, are
//     a conflict when they differ, except that an empty value and the "Y"
//     that says a named event occurred are the same, as
//     RecordMergeOptions.FoldEvents reads them.
//   - Every other line directly under drop (SOUR, NOTE, OBJE, vendor tags)
//     is moved under keep as FoldSubstructure moves it, unless keep holds
//     one with the same lines.
//
// Which lines may occur only once is the grammar of the version the header
// declares, else of the version the decoder detected; for a document with
// neither, only the lines every version allows once there. A tag the
// version does not define there, such as a vendor tag, may repeat.
//
// With any conflict and an empty opts.NotePrefix, FoldEvent folds nothing
// and returns an error wrapping ErrInvalidMerge that names each
// conflicting tag, or "event value" for the events' own values. With a
// prefix, each conflict is written under keep as a NOTE (see
// FoldEventOptions), after keep's last NOTE, unless keep holds that note
// already or the dropped line has neither a value nor lines beneath it; the
// lines beneath a dropped line that conflicts are carried only in that
// note, and FoldReport.Conflicts holds them.
//
// The record is rebuilt as FoldSubstructure rebuilds it: every line but
// drop's and the notes written keeps its LineNumber, so under a
// layout-preserving encode no other line of the document changes. Its
// Entity is rebuilt from its raw Tags (decoder.SyncEntities); every other
// record is left as it is. The report lists the fold in Folded and each
// conflict, in drop's order, in Conflicts.
//
// doc is never modified. keep and drop are tags of doc's first record with
// xref, compared by pointer, as RepeatedEvents and Record.Tags give them. A
// nil doc returns an error wrapping ErrNilDocument. An xref no record has
// returns one wrapping ErrInvalidMerge and gedcom.ErrUnknownXRef; a record
// that is not an individual or family or has no raw Tags, a keep or drop
// that is not one of its level-1 lines, the two being one line or of
// different tags, or one the decoder does not read as an event or
// attribute returns one wrapping ErrInvalidMerge.
func FoldEvent(doc *gedcom.Document, xref string, keep, drop *gedcom.Tag, opts FoldEventOptions) (*gedcom.Document, *FoldReport, error) {
	if doc == nil {
		return nil, nil, errmark.Mark(ErrNilDocument, errors.New("merge: doc is nil"))
	}
	if err := checkFoldTargets(doc, eventScope, []string{xref}); err != nil {
		return nil, nil, err
	}
	ri := slices.IndexFunc(doc.Records, func(r *gedcom.Record) bool { return r != nil && r.XRef == xref })
	ki, di, err := checkFoldEvent(doc, doc.Records[ri], keep, drop)
	if err != nil {
		return nil, nil, err
	}

	out := doc.Clone()
	r := out.Records[ri]
	roots := buildTree(r.Tags)
	_, k := locate(nil, roots, r.Tags[ki])
	_, d := locate(nil, roots, r.Tags[di])
	dropped := Substructure{Tags: flatten([]*node{d}, nil)}

	conflicts, notes := foldOnce(k, d, &folder{header: out.Header, typ: r.Type},
		onceIn(out.Header, func(t onceTable) []string { return t[string(r.Type)].children[k.tag.Tag] }))
	if len(conflicts) > 0 && opts.NotePrefix == "" {
		tags := make([]string, len(conflicts))
		for i, c := range conflicts {
			tags[i] = c.Drop.Tags[0].Tag
			if c.Drop.Tags[0] == d.tag {
				tags[i] = "event value"
			}
		}
		return nil, nil, fmt.Errorf("merge: %q: %s and %s conflict in %s: %w", xref, keep.Tag, drop.Tag, strings.Join(tags, ", "), ErrInvalidMerge)
	}
	for _, v := range notes {
		if v != "" {
			addMissing(k, noteNode(k.tag.Level+1, opts.NotePrefix+v, out.Header))
		}
	}

	roots = slices.DeleteFunc(roots, func(n *node) bool { return n == d })
	r.Tags = flatten(roots, nil)
	decoder.SyncEntities(&gedcom.Document{Header: out.Header, Records: []*gedcom.Record{r}})
	report := &FoldReport{
		Folded:    []RecordFold{{XRef: xref, Fold: Fold{Drop: dropped, Into: Substructure{Tags: flatten([]*node{k}, nil)}}}},
		Conflicts: conflicts,
	}
	return out, report, nil
}

// foldOnce folds the event d into k as FoldEvent does, the notes aside: it
// adds each line directly under d to k unless k holds it identically or, for
// a tag in once, holds a different one. It returns each conflict, in d's
// order, and the text each would be noted with ("" for none).
func foldOnce(k, d *node, f *folder, once map[string]bool) (conflicts []Conflict, notes []string) {
	if !f.sameValue(k, d) {
		conflicts = append(conflicts, Conflict{Keep: valueLines(k), Drop: valueLines(d)})
		if v := fullValue(d); v != "" {
			notes = append(notes, d.tag.Tag+" "+v)
		} else {
			notes = append(notes, "")
		}
	}
	for _, c := range d.children {
		if isContinuation(d, c) {
			continue
		}
		if once[c.tag.Tag] && !slices.ContainsFunc(k.children, func(x *node) bool { return sameTree(x, c, nil) }) {
			if i := slices.IndexFunc(k.children, func(x *node) bool { return x.tag.Tag == c.tag.Tag }); i >= 0 {
				conflicts = append(conflicts, Conflict{Keep: Substructure{Tags: flatten(k.children[i:i+1], nil)}, Drop: Substructure{Tags: flatten([]*node{c}, nil)}})
				notes = append(notes, noteText(c))
				continue
			}
		}
		addMissing(k, c)
	}
	return conflicts, notes
}

// checkFoldEvent returns the indexes in r.Tags of keep and drop, or why
// FoldEvent cannot fold them.
func checkFoldEvent(doc *gedcom.Document, r *gedcom.Record, keep, drop *gedcom.Tag) (ki, di int, err error) {
	ki, di = slices.Index(r.Tags, keep), slices.Index(r.Tags, drop)
	switch {
	case ki < 0 || di < 0 || keep.Level != 1 || drop.Level != 1:
		return 0, 0, fmt.Errorf("merge: %q: keep and drop must be level-1 lines of the record: %w", r.XRef, ErrInvalidMerge)
	case ki == di:
		return 0, 0, fmt.Errorf("merge: %q: %s into itself: %w", r.XRef, keep.Tag, ErrInvalidMerge)
	case keep.Tag != drop.Tag:
		return 0, 0, fmt.Errorf("merge: %q: %s and %s are different tags: %w", r.XRef, keep.Tag, drop.Tag, ErrInvalidMerge)
	}
	f := &folder{header: doc.Header, typ: r.Type}
	for _, n := range buildTree(r.Tags) {
		if n.tag == keep && !f.applies(n) {
			return 0, 0, fmt.Errorf("merge: %q: %s is not an event or attribute: %w", r.XRef, keep.Tag, ErrInvalidMerge)
		}
	}
	return ki, di, nil
}

// noteText returns the text FoldEvent notes the conflicting line n with:
// its tag and value, then each line beneath it, its value's continuations
// aside, as "<level> <TAG> <value>" with its level counted from n's. It
// returns "" when n has neither a value nor a line beneath it.
func noteText(n *node) string {
	var b strings.Builder
	var write func(n *node, depth int)
	write = func(n *node, depth int) {
		if depth > 0 {
			b.WriteString("\n" + strconv.Itoa(depth) + " ")
		}
		b.WriteString(n.tag.Tag)
		if v := fullValue(n); v != "" {
			b.WriteString(" " + v)
		}
		for _, c := range n.children {
			if !isContinuation(n, c) {
				write(c, depth+1)
			}
		}
	}
	write(n, 0)
	if b.String() == n.tag.Tag {
		return ""
	}
	return b.String()
}

// valueLines returns n's line with the CONT and CONC lines that continue
// its value.
func valueLines(n *node) Substructure {
	tags := []*gedcom.Tag{n.tag}
	for _, c := range n.children {
		if isContinuation(n, c) {
			tags = append(tags, c.tag)
		}
	}
	return Substructure{Tags: tags}
}

// noteNode returns a new NOTE line at level holding value, with the CONT
// and CONC lines Record.SetFullValue splits it into for h's version.
func noteNode(level int, value string, h *gedcom.Header) *node {
	note := &gedcom.Tag{Level: level, Tag: "NOTE"}
	r := &gedcom.Record{Tags: []*gedcom.Tag{note}}
	var v gedcom.Version
	if h != nil {
		v = h.Version
	}
	r.SetFullValue(note, value, v)
	return buildTree(r.Tags)[0]
}
