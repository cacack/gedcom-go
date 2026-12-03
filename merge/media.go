package merge

import (
	"slices"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Media is Sources for two multimedia (OBJE) records, with two differences.
//
//   - A FILE of drop, which may repeat, that keep holds with the same value
//     (CONT and CONC lines included) is folded into keep's FILE, as
//     Individuals folds a SEX, when each line under it that may occur only
//     once (FORM, TITL) is one keep's lacks or holds with at least the
//     lines beneath it (a FORM with a MEDI under it holds a bare FORM of
//     the same value; a TITL whose CONT and CONC lines differ from keep's
//     is not held), and listed
//     in RecordMergeReport.Folded. Any other FILE of drop is added beside
//     keep's; when keep has a FILE it is also listed in
//     RecordMergeReport.Conflicts with keep's first, with Conflict.Carried
//     set, since one record then names two files, and choosing between them is the caller's job.
//   - Every pointer to drop (the OBJE links of records, events, citations
//     and the rest, and vendor tags) is repointed to keep, except one that
//     sits beside a line with the same tag naming keep under the same
//     parent, at any level. That line is removed and listed in
//     RecordMergeReport.Collapsed, and the lines under it that the line
//     naming keep does not hold identically are added under that line, as
//     FoldSubstructure adds them, except a line that may occur only once
//     under an OBJE link (CROP and TITL in 7.0; FILE, FORM and TITL in 5.5;
//     TITL in 5.5.1) that the line naming keep holds differently: that one
//     stays keep's and the pair is listed in RecordMergeReport.Conflicts,
//     with Conflict.Link naming the removed link as Collapsed does.
//
// The lines that may occur only once are each version's own grammar: RIN
// and CHAN in 5.5 and 5.5.1, with FORM, TITL, BLOB and OBJE in 5.5; RESN,
// CHAN and CREA in 7.0. Errors, the treatment of doc and the rebuilding of
// keep's Entity are as for Individuals.
func Media(doc *gedcom.Document, keep, drop string, opts RecordMergeOptions) (*gedcom.Document, *RecordMergeReport, error) {
	return mergeRecords(doc, gedcom.RecordTypeMedia, keep, drop, opts)
}

// isMediaFile reports whether drop's level-1 line d is the FILE of a media
// record, which Media folds into keep's FILE of the same value or else
// reports as a conflict.
func (o *onceRule) isMediaFile(d *node) bool {
	return o.typ == gedcom.RecordTypeMedia && d.tag.Tag == "FILE"
}

// linkOnce returns the tags directly under an OBJE link that the version
// of the document under h allows at most once (onceIn).
func linkOnce(h *gedcom.Header) map[string]bool {
	return onceIn(h, func(t onceTable) []string { return t["INDI"].children["OBJE"] })
}

// collapseLinks removes from r each line, at any level, whose value is drop
// and that has a sibling with the same tag whose value is keep, adding the
// lines under it that the sibling does not hold identically under the
// sibling, except, under an OBJE, a line whose tag is in once that the
// sibling holds differently, which it lists in report.Conflicts instead. It
// returns where each removed line was.
func collapseLinks(r *gedcom.Record, keep, drop string, once map[string]bool, report *RecordMergeReport) []gedcom.Reference {
	if !slices.ContainsFunc(r.Tags, func(t *gedcom.Tag) bool { return t != nil && t.Value == drop }) {
		return nil
	}
	var removed []gedcom.Reference
	var walk func(nodes []*node, path []string) []*node
	walk = func(nodes []*node, path []string) []*node {
		var kept []*node
		for _, n := range nodes {
			p := append(slices.Clone(path), n.tag.Tag)
			n.children = walk(n.children, p)
			if n.tag.Value == drop {
				if i := slices.IndexFunc(nodes, func(k *node) bool { return k.tag.Tag == n.tag.Tag && k.tag.Value == keep }); i >= 0 {
					ref := gedcom.Reference{XRef: r.XRef, Path: p}
					foldLink(nodes[i], n, ref, once, report)
					removed = append(removed, ref)
					continue
				}
			}
			kept = append(kept, n)
		}
		return kept
	}
	roots := walk(buildTree(r.Tags), []string{string(r.Type)})
	if len(removed) > 0 {
		r.Tags = flatten(roots, nil)
	}
	return removed
}

// foldLink is foldChildren for the link d folded into the link k, except
// that, when they are OBJE links, a line under d whose tag is in once and
// that k holds differently is not added but listed in report.Conflicts,
// with a copy of ref, where d was, as Conflict.Link.
func foldLink(k, d *node, ref gedcom.Reference, once map[string]bool, report *RecordMergeReport) {
	for _, c := range d.children {
		if isContinuation(d, c) {
			continue
		}
		if d.tag.Tag == "OBJE" && once[c.tag.Tag] {
			if i := slices.IndexFunc(k.children, func(x *node) bool { return x.tag.Tag == c.tag.Tag }); i >= 0 {
				if !sameTree(k.children[i], c, nil) {
					report.Conflicts = append(report.Conflicts, Conflict{
						Keep: Substructure{Tags: flatten(k.children[i:i+1], nil)},
						Drop: Substructure{Tags: flatten([]*node{c}, nil)},
						Link: gedcom.Reference{XRef: ref.XRef, Path: slices.Clone(ref.Path)},
					})
				}
				continue
			}
		}
		addMissing(k, c)
	}
}
