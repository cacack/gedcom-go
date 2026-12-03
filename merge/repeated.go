package merge

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/errmark"
)

// EventGroup is the level-1 substructures of one record that record the same
// event, by the rule RecordMergeOptions.FoldEvents defines.
type EventGroup struct {
	// XRef is the record's XRef.
	XRef string
	// Members are the substructures in document order, at least two.
	// FoldRepeatedEvents folds the others into the first. Each member after
	// the first records the same event as the first once the members before
	// it are folded in, as FoldEvents compares drop's substructure with
	// keep's after earlier folds. The tags are those of the document given,
	// not copies.
	Members []Substructure
}

// FoldReport describes what FoldRepeatedEvents, FoldRepeatedNames or
// FoldEvent did.
type FoldReport struct {
	// Folded lists one fold per substructure removed, in the order of
	// RepeatedEvents' groups (RepeatedNames' for FoldRepeatedNames) and of
	// their members. Fold.Drop is the member
	// removed and Fold.Into the group's first member after every fold into
	// it, both with the tags of the folded document.
	Folded []RecordFold
	// Conflicts lists, in drop's order, the lines of the substructure
	// FoldEvent folded that differ from keep's where keep may hold only
	// one: Keep is keep's line, with the lines beneath it, in the folded
	// document; Drop is drop's, which is not. For the two events' own
	// values, each is the event's line with its CONT and CONC lines. Only
	// FoldEvent reports any.
	Conflicts []Conflict
}

// RecordFold is one substructure of a record folded into another of the
// same record.
type RecordFold struct {
	// XRef is the record's XRef.
	XRef string
	Fold
}

// RepeatedEvents returns the groups of level-1 substructures that record
// the same event, by the rule RecordMergeOptions.FoldEvents defines, within
// each individual and family record of doc, or within those of them xrefs
// names when it names any. Groups are in document order of record and of
// first member. Each substructure is compared with the substructures before
// it that are not themselves in a group as a later member, and joins the
// group of the first that records the same event.
//
// An empty xrefs means every record, not none: spreading an empty selection,
// RepeatedEvents(doc, selected...), searches the whole document. Check
// len(selected) first when an empty selection should search nothing.
//
// A record with no raw Tags (a hand-built one), or one xrefs names that is
// missing or neither an individual nor a family, has no groups; so does a
// nil doc. doc is not modified.
//
// Each substructure is compared with each earlier one left, so the time is
// quadratic in a record's events; RepeatedEventsContext bounds it.
func RepeatedEvents(doc *gedcom.Document, xrefs ...string) []EventGroup {
	groups, _ := RepeatedEventsContext(context.Background(), doc, xrefs...)
	return groups
}

// RepeatedEventsContext is RepeatedEvents honoring ctx: it checks ctx before
// each record and each level-1 substructure it compares, and once ctx is done
// returns nil groups and an error wrapping ctx.Err(). A nil ctx is never
// done.
func RepeatedEventsContext(ctx context.Context, doc *gedcom.Document, xrefs ...string) ([]EventGroup, error) {
	var groups []EventGroup
	err := findRepeats(ctx, doc, eventScope, xrefs, foldEvents, func(xref string, members []Substructure) {
		groups = append(groups, EventGroup{XRef: xref, Members: members})
	})
	if err != nil {
		return nil, err
	}
	return groups, nil
}

// findRepeats calls add with each group fold finds in each record of doc in
// scope, only those xrefs names when it names any, in order. It checks ctx
// as RepeatedEventsContext documents. doc is not modified.
func findRepeats(ctx context.Context, doc *gedcom.Document, scope foldScope, xrefs []string, fold foldFunc, add func(xref string, members []Substructure)) error {
	if doc == nil {
		return cancelled(ctx)
	}
	for _, r := range foldTargets(doc, scope, xrefs) {
		if err := cancelled(ctx); err != nil {
			return err
		}
		_, repeats, err := fold(ctx, doc.Header, r)
		if err != nil {
			return err
		}
		for _, rep := range repeats {
			add(r.XRef, rep.members)
		}
	}
	return cancelled(ctx)
}

// FoldRepeatedEvents returns a copy of doc with each group RepeatedEvents
// finds folded into its first member, as RecordMergeOptions.FoldEvents folds
// drop's substructure into keep's: the first member keeps its lines, and
// gains each line of the others it does not hold identically (citations,
// notes, a place it lacks). Each other member is removed from the record.
//
// An empty xrefs means every record, not none, as for RepeatedEvents:
// spreading an empty selection, FoldRepeatedEvents(doc, selected...), folds
// the whole document. Check len(selected) first when an empty selection
// should fold nothing.
//
// Only the records folded change: their raw Tags are rebuilt, and their
// Entity with them, as Decode builds it (decoder.SyncEntities), so typed
// edits to them not yet carried into Tags (encoder.SyncTags) are discarded.
// Every other record keeps its Tags line for line. Folding the result
// again folds nothing.
//
// doc is never modified. A nil doc returns an error wrapping
// ErrNilDocument. An XRef in xrefs that no record has returns one wrapping
// ErrInvalidMerge and gedcom.ErrUnknownXRef, and one that names a record
// that is not an individual or a family, or has no raw Tags, returns one
// wrapping ErrInvalidMerge.
//
// Each substructure is compared with each earlier one left, so the time is
// quadratic in a record's events; FoldRepeatedEventsContext bounds it.
func FoldRepeatedEvents(doc *gedcom.Document, xrefs ...string) (*gedcom.Document, *FoldReport, error) {
	return FoldRepeatedEventsContext(context.Background(), doc, xrefs...)
}

// FoldRepeatedEventsContext is FoldRepeatedEvents honoring ctx: it checks ctx
// before the fold starts, before each record copied or folded, before each
// level-1 substructure compared, and once more before returning; once ctx is
// done it returns a nil document and report and an error wrapping ctx.Err().
// A nil ctx is never done.
func FoldRepeatedEventsContext(ctx context.Context, doc *gedcom.Document, xrefs ...string) (*gedcom.Document, *FoldReport, error) {
	return foldRepeated(ctx, doc, eventScope, xrefs, foldEvents)
}

// foldFunc folds the repeated substructures of one record, checking ctx
// before each level-1 substructure (see foldRecord).
type foldFunc func(ctx context.Context, header *gedcom.Header, r *gedcom.Record) ([]*node, []*repeat, error)

// foldRepeated returns a copy of doc with each record in scope, only those
// xrefs names when it names any, folded by fold, and the report of what it
// folded, as FoldRepeatedEventsContext and FoldRepeatedNamesContext do.
func foldRepeated(ctx context.Context, doc *gedcom.Document, scope foldScope, xrefs []string, fold foldFunc) (*gedcom.Document, *FoldReport, error) {
	if doc == nil {
		return nil, nil, errmark.Mark(ErrNilDocument, errors.New("merge: doc is nil"))
	}
	if err := cancelled(ctx); err != nil {
		return nil, nil, err
	}
	if err := checkFoldTargets(doc, scope, xrefs); err != nil {
		return nil, nil, err
	}
	out, err := cloneDoc(ctx, doc)
	if err != nil {
		return nil, nil, err
	}
	report := &FoldReport{}
	var changed []*gedcom.Record
	for _, r := range foldTargets(out, scope, xrefs) {
		if err := cancelled(ctx); err != nil {
			return nil, nil, err
		}
		kept, repeats, err := fold(ctx, out.Header, r)
		if err != nil {
			return nil, nil, err
		}
		if len(repeats) == 0 {
			continue
		}
		r.Tags = flatten(kept, nil)
		changed = append(changed, r)
		for _, rep := range repeats {
			into := Substructure{Tags: flatten([]*node{rep.into}, nil)}
			for _, m := range rep.members[1:] {
				report.Folded = append(report.Folded, RecordFold{XRef: r.XRef, Fold: Fold{Drop: m, Into: into}})
			}
		}
	}
	decoder.SyncEntities(&gedcom.Document{Header: out.Header, Records: changed})
	// A deadline that passed during the last of the work is still an error.
	if err := cancelled(ctx); err != nil {
		return nil, nil, err
	}
	return out, report, nil
}

// foldScope is the record types a fold applies to.
type foldScope struct {
	types []gedcom.RecordType
	noun  string // the types, for an error: "an individual or family"
}

var (
	eventScope = foldScope{types: []gedcom.RecordType{gedcom.RecordTypeIndividual, gedcom.RecordTypeFamily}, noun: "an individual or family"}
	nameScope  = foldScope{types: []gedcom.RecordType{gedcom.RecordTypeIndividual}, noun: "an individual"}
)

// checkFoldTargets reports why xrefs cannot be folded in doc under scope,
// or nil when they can. Of several XRefs that cannot, it reports the first
// in xrefs.
func checkFoldTargets(doc *gedcom.Document, scope foldScope, xrefs []string) error {
	if len(xrefs) == 0 {
		return nil
	}
	errs := make(map[string]error, len(xrefs))
	for _, xref := range xrefs {
		errs[xref] = fmt.Errorf("merge: %q: %w: %w", xref, ErrInvalidMerge, gedcom.ErrUnknownXRef)
	}
	found := make(map[string]bool, len(xrefs))
	for _, r := range doc.Records {
		if r == nil {
			continue
		}
		if _, named := errs[r.XRef]; !named {
			continue
		}
		if !found[r.XRef] {
			found[r.XRef] = true
			errs[r.XRef] = nil
		}
		if errs[r.XRef] != nil {
			continue
		}
		if !slices.Contains(scope.types, r.Type) {
			errs[r.XRef] = fmt.Errorf("merge: %q is not %s record: %w", r.XRef, scope.noun, ErrInvalidMerge)
		} else if len(r.Tags) == 0 {
			errs[r.XRef] = fmt.Errorf("merge: %q has no raw Tags: %w", r.XRef, ErrInvalidMerge)
		}
	}
	for _, xref := range xrefs {
		if errs[xref] != nil {
			return errs[xref]
		}
	}
	return nil
}

// foldTargets returns doc's records in scope with raw Tags, only those
// xrefs names when it names any, in document order.
func foldTargets(doc *gedcom.Document, scope foldScope, xrefs []string) []*gedcom.Record {
	var named map[string]bool
	if len(xrefs) > 0 {
		named = make(map[string]bool, len(xrefs))
		for _, xref := range xrefs {
			named[xref] = true
		}
	}
	var out []*gedcom.Record
	for _, r := range doc.Records {
		if r == nil || len(r.Tags) == 0 || !slices.Contains(scope.types, r.Type) {
			continue
		}
		if named != nil && !named[r.XRef] {
			continue
		}
		out = append(out, r)
	}
	return out
}

// repeat is one group of substructures a fold found the same.
type repeat struct {
	into    *node          // the first member, every later one folded in
	members []Substructure // each member's lines as they were
}

// foldEvents folds each level-1 substructure of r into the first earlier
// one left that records the same event (folder.match, foldEvent), as
// foldRecord does.
func foldEvents(ctx context.Context, header *gedcom.Header, r *gedcom.Record) ([]*node, []*repeat, error) {
	f := &folder{header: header, typ: r.Type}
	return foldRecord(ctx, r, f.match, foldEvent)
}

// foldRecord folds each level-1 substructure of r into the first earlier
// one left that match finds (its index in kept, or -1 for none), by fold,
// and returns the substructures left and the groups folded, in order of
// first member. Only the tree is changed: r's Tags and the tags in them are
// not. match compares a substructure with each one kept, so the cost is
// quadratic in their number; ctx is checked before each substructure, and
// once it is done foldRecord returns its error, wrapped.
func foldRecord(ctx context.Context, r *gedcom.Record, match func(kept []*node, n *node) int, fold func(k, d *node)) ([]*node, []*repeat, error) {
	var kept []*node
	byInto := map[*node]*repeat{}
	for _, n := range buildTree(r.Tags) {
		if err := cancelled(ctx); err != nil {
			return nil, nil, err
		}
		i := match(kept, n)
		if i < 0 {
			kept = append(kept, n)
			continue
		}
		rep := byInto[kept[i]]
		if rep == nil {
			rep = &repeat{into: kept[i], members: []Substructure{{Tags: flatten(kept[i:i+1], nil)}}}
			byInto[kept[i]] = rep
		}
		rep.members = append(rep.members, Substructure{Tags: flatten([]*node{n}, nil)})
		fold(kept[i], n)
	}
	ordered := make([]*repeat, 0, len(byInto))
	for _, k := range kept {
		if rep := byInto[k]; rep != nil {
			ordered = append(ordered, rep)
		}
	}
	return kept, ordered, nil
}
