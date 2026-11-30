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
//     once (FORM, TITL) is one keep's lacks or holds identically, and listed
//     in RecordMergeReport.Folded. Any other FILE of drop is added beside
//     keep's; when keep has a FILE it is also listed in
//     RecordMergeReport.Conflicts with keep's first, since one record then
//     names two files, and choosing between them is the caller's job.
//   - Every pointer to drop (the OBJE links of records, events, citations
//     and the rest, and vendor tags) is repointed to keep, except one that
//     sits beside a line with the same tag naming keep under the same
//     parent, at any level. That line is removed and listed in
//     RecordMergeReport.Collapsed, and the lines under it that the line
//     naming keep does not hold identically are added under that line, as
//     FoldSubstructure adds them.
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

// collapseLinks removes from r each line, at any level, whose value is drop
// and that has a sibling with the same tag whose value is keep, adding the
// lines under it that the sibling does not hold identically under the
// sibling. It returns where each removed line was.
func collapseLinks(r *gedcom.Record, keep, drop string) []gedcom.Reference {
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
					foldChildren(nodes[i], n)
					removed = append(removed, gedcom.Reference{XRef: r.XRef, Path: p})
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
