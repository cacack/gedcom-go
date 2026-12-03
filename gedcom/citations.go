package gedcom

// CitationRef is one citation of a source: where it is, its SOUR line, and
// the PAGE and media pointers beneath that line.
type CitationRef struct {
	// Reference is the holder of the citation, "" for the header and for a
	// level-0 record with no xref, and the tag path to its SOUR line, such
	// as ["INDI", "DEAT", "SOUR"] or ["HEAD", "NOTE", "SOUR"].
	Reference

	// Tag is the citation's SOUR line, the holder's own: Record.Subtree or
	// Header.Subtree gives it with every line beneath it.
	Tag *Tag

	// Page is the value of the citation's first PAGE, with its CONT and CONC
	// lines folded in as Record.FullValue folds them, or "" when it has none.
	// It is the wire form, as Tag.Value is: an escaped "@@" is not unescaped.
	Page string

	// MediaXRefs are the pointers of the citation's OBJE lines, in order. An
	// OBJE whose value is not a record pointer, an inline media link or a
	// GEDCOM 7.0 "@VOID@" null pointer, is not listed.
	MediaXRefs []string
}

// Citations returns every citation of the source sourceXRef in d: each SOUR
// line whose value is sourceXRef, in the header's Tags and then in each
// record's Tags, in document order. It returns nil when there is none, when
// sourceXRef is not a record pointer by the rule of IsRecordPointer (so a
// GEDCOM 7.0 "@VOID@" citation is never reported), and for a nil d.
//
// A citation's holder and path are those RemoveRecord reports for its SOUR
// line, and its PAGE and OBJE are the SOUR line's children by the same
// nesting rule (SI-023): a line whose level skips past the citation's child
// level, kept by a strict decode or built in code, is still its child.
//
// Like Record.FindAll, it reads raw Tags, which are what the encoder writes:
// a record with no Tags (one built in code) is not searched, and an Entity
// edited since decoding is seen only once its edit is carried into Tags
// (encoder.SyncTags).
func (d *Document) Citations(sourceXRef string) []CitationRef {
	if d == nil || !d.IsRecordPointer(sourceXRef) {
		return nil
	}
	var cites []CitationRef
	if h := d.Header; h != nil {
		cites = d.appendCitations(cites, "", "HEAD", h.Tags, sourceXRef)
	}
	for _, r := range d.Records {
		if r != nil {
			cites = d.appendCitations(cites, r.XRef, string(r.Type), r.Tags, sourceXRef)
		}
	}
	return cites
}

// appendCitations appends to cites each citation of xref in tags, held by
// owner under the level-0 tag root. A citation's PAGE and OBJE are the SOUR
// line's children by tagParents (SI-023).
func (d *Document) appendCitations(cites []CitationRef, owner, root string, tags []*Tag, xref string) []CitationRef {
	parents := tagParents(tags)
	walkTagPaths(root, tags, parents, func(i int, path []string) {
		sour := tags[i]
		if sour.Level < 1 || sour.Tag != "SOUR" || sour.Value != xref {
			return
		}
		c := CitationRef{Reference: Reference{XRef: owner, Path: append([]string(nil), path...)}, Tag: sour}
		hasPage := false
		for j := i + 1; j < len(tags); j++ {
			child := tags[j]
			if child == nil || parents[j] != i {
				if child != nil && child.Level <= sour.Level {
					break // past sour's subtree
				}
				continue
			}
			switch {
			case child.Tag == "PAGE" && !hasPage:
				// From child on, so the PAGE is found at once rather than
				// by a scan from the record's start, per citation.
				c.Page, hasPage = fullValue(tags[j:], child), true
			case child.Tag == "OBJE" && d.IsRecordPointer(child.Value):
				c.MediaXRefs = append(c.MediaXRefs, child.Value)
			}
		}
		cites = append(cites, c)
	})
	return cites
}
