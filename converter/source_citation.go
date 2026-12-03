package converter

import (
	"slices"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// promoteInlineSourceCitations turns every inline source citation -- a SOUR
// substructure whose payload is a source description rather than a pointer
// ("1 SOUR Family bible", GEDCOM 5.5/5.5.1) -- into a pointer to a new SOUR
// record on a 5.5/5.5.1 -> 7.0 upgrade (issues #738, #793). GEDCOM 7.0 has
// only the pointer form; the gedcom7code test suite (sour-1.ged) gives this
// conversion:
//
//	1 SOUR Family bible        1 SOUR @S1@
//	2 TEXT Born 1850     ->    2 DATA
//	2 QUAY 1                   3 TEXT Born 1850
//	                           2 QUAY 1
//	                           0 @S1@ SOUR
//	                           1 NOTE Family bible
//
// The description becomes the new record's NOTE, and each TEXT of the
// citation moves, in order, under the citation's DATA (added where the first
// TEXT was, or the existing one); everything else stays on the citation. The
// new record's XRef is the first free @S<n>@, and it goes just before the
// record that cites it, where the suite puts it. A citation with an empty payload
// ("1 SOUR", as Ancestry writes to carry an _APID) cites no source at all, so
// it points to @VOID@, the 7.0 null pointer, instead of a new empty record.
// A SOUR in an extension record or beneath an extension tag is left as it is
// (#840): the specification does not define an extension's substructures.
// Each rewrite is a Normalized note, with one aggregate transformation for
// each kind.
//
// It runs after transformTextForVersion, so the description's CONT/CONC lines
// are already folded into its value, and after normalizeXRefsForV7, so the
// XRefs it checks for collisions are final and every pointer passes
// Document.IsPointerXRef.
func promoteInlineSourceCitations(doc *gedcom.Document, report *gedcom.ConversionReport) {
	xrefs := doc.NewXRefAllocator()
	added, voided := 0, 0
	records := make([]*gedcom.Record, 0, len(doc.Records))
	for _, record := range doc.Records {
		if record == nil || isExtension(string(record.Type)) {
			records = append(records, record)
			continue
		}
		promoted, v := promoteRecordCitations(doc, xrefs, record, report)
		records = append(records, promoted...)
		added += len(promoted)
		voided += v
		records = append(records, record)
	}
	if voided > 0 {
		report.AddTransformation(gedcom.Transformation{
			Type:        "EMPTY_SOUR_TO_VOID",
			Description: "Pointed empty source citations at @VOID@",
			Count:       voided,
		})
	}
	if added == 0 {
		return
	}
	doc.Records = records
	report.AddTransformation(gedcom.Transformation{
		Type:        "INLINE_SOUR_TO_RECORD",
		Description: "Converted inline source citations to SOUR records",
		Count:       added,
	})
}

// promoteRecordCitations rewrites each inline citation in record, as
// promoteInlineSourceCitations describes, returning the SOUR records it made,
// in order, and the number of citations it pointed at @VOID@.
//
// The record's lines are copied to out, each citation followed by its
// rewritten block, so the pass stays linear in the record's size. pending
// holds the lines still to copy: the rest of the record and, above it, the
// rest of each rewritten block, which is copied (and its own inline
// citations rewritten) before the lines that follow it.
func promoteRecordCitations(doc *gedcom.Document, xrefs *gedcom.XRefAllocator, record *gedcom.Record, report *gedcom.ConversionReport) (promoted []*gedcom.Record, voided int) {
	var out tagTrail
	rewritten := false
	pending := [][]*gedcom.Tag{record.Tags}
	for len(pending) > 0 {
		top := len(pending) - 1
		tags := pending[top]
		if len(tags) == 0 {
			pending = pending[:top]
			continue
		}
		tag := tags[0]
		if tag != nil && isExtension(tag.Tag) {
			end := blockEnd(tags, 0)
			out.add(tags[:end]...)
			pending[top] = tags[end:]
			continue
		}
		out.add(tag)
		if tag == nil || tag.Tag != "SOUR" || tag.Level < 1 || isSourcePointer(doc, tag.Value) {
			pending[top] = tags[1:]
			continue
		}
		end := blockEnd(tags, 0)
		pending[top] = tags[end:]
		pending = append(pending, citationTextToData(tags[1:end], tag.Level))
		rewritten = true
		note := gedcom.ConversionNote{
			Path:     BuildNestedPath(string(record.Type), record.XRef, out.path(tag)...),
			Original: "SOUR (empty)",
			Reason:   "GEDCOM 7.0 requires a pointer; a citation of no source record points to @VOID@",
		}
		if p := pointCitation(doc, xrefs, tag); p != nil {
			promoted = append(promoted, p)
			note.Original = "SOUR (inline source citation)"
			note.Reason = "GEDCOM 7.0 has no inline source citation; its description moved to a new SOUR record"
		} else {
			voided++
		}
		note.Result = "SOUR " + tag.Value
		report.AddNormalized(note)
	}
	if rewritten {
		record.Tags = out.tags
	}
	return promoted, voided
}

// pointCitation points the inline citation tag at a new SOUR record holding
// its description, added to doc.XRefMap and returned, or at @VOID@ when its
// payload is empty, returning nil.
func pointCitation(doc *gedcom.Document, xrefs *gedcom.XRefAllocator, tag *gedcom.Tag) *gedcom.Record {
	if strings.TrimSpace(tag.Value) == "" {
		tag.Value = v7NullXRef
		return nil
	}
	xref := xrefs.Next("S")
	promoted := &gedcom.Record{
		XRef: xref,
		Type: gedcom.RecordTypeSource,
		Tags: []*gedcom.Tag{{Level: 1, Tag: "NOTE", Value: tag.Value}},
	}
	if doc.XRefMap == nil {
		doc.XRefMap = map[string]*gedcom.Record{}
	}
	doc.XRefMap[xref] = promoted
	tag.Value = xref
	return promoted
}

// isSourcePointer reports whether a SOUR citation's value is a pointer: one
// Document.IsPointerXRef accepts, or the GEDCOM 7.0 null pointer @VOID@.
func isSourcePointer(doc *gedcom.Document, value string) bool {
	v := strings.TrimSpace(value)
	return v == v7NullXRef || doc.IsPointerXRef(v)
}

// citationTextToData returns the subordinate block of an inline citation at
// citeLevel with each direct TEXT (and its subordinates) moved one level down
// under DATA: the citation's own DATA when it has one, else a new DATA where
// the first TEXT was. A block with no TEXT is returned as it is; otherwise
// nil tags are dropped.
func citationTextToData(block []*gedcom.Tag, citeLevel int) []*gedcom.Tag {
	var texts []*gedcom.Tag
	rest := make([]*gedcom.Tag, 0, len(block))
	firstText, dataEnd := -1, -1
	for i := 0; i < len(block); i++ {
		tag := block[i]
		if tag == nil {
			continue
		}
		end := blockEnd(block, i)
		switch {
		case tag.Level != citeLevel+1:
			rest = append(rest, block[i:end]...)
		case tag.Tag == "TEXT":
			if firstText < 0 {
				firstText = len(rest)
			}
			texts = append(texts, shiftLevels(block[i:end], 1)...)
		case tag.Tag == "DATA" && dataEnd < 0:
			rest = append(rest, block[i:end]...)
			dataEnd = len(rest)
		default:
			rest = append(rest, block[i:end]...)
		}
		i = end - 1
	}
	if len(texts) == 0 {
		return block
	}
	if dataEnd >= 0 {
		return slices.Concat(rest[:dataEnd], texts, rest[dataEnd:])
	}
	data := &gedcom.Tag{Level: citeLevel + 1, Tag: "DATA"}
	return slices.Concat(rest[:firstText], []*gedcom.Tag{data}, texts, rest[firstText:])
}

// pointEmptyRepositoryCitations points each repository citation with no
// pointer -- a SOUR record's level-1 REPO with an empty payload, which 5.5.1
// allows to carry a NOTE or CALN for an unrecorded repository -- at @VOID@,
// the 7.0 null pointer, on an upgrade to 7.0, where REPO requires a pointer
// (#1045). Its substructures are kept. Each is a Normalized note, with one
// aggregate transformation.
func pointEmptyRepositoryCitations(doc *gedcom.Document, report *gedcom.ConversionReport) {
	count := 0
	for _, record := range doc.Records {
		if record == nil || record.Type != gedcom.RecordTypeSource {
			continue
		}
		for _, tag := range record.Tags {
			if tag == nil || tag.Level != 1 || tag.Tag != "REPO" || strings.TrimSpace(tag.Value) != "" {
				continue
			}
			tag.Value = v7NullXRef
			count++
			report.AddNormalized(gedcom.ConversionNote{
				Path:     BuildNestedPath(string(record.Type), record.XRef, "REPO"),
				Original: "REPO (empty)",
				Result:   "REPO " + v7NullXRef,
				Reason:   "GEDCOM 7.0 requires a pointer; a citation of no repository record points to @VOID@",
			})
		}
	}
	if count > 0 {
		report.AddTransformation(gedcom.Transformation{
			Type:        "EMPTY_REPO_TO_VOID",
			Description: "Pointed empty repository citations at @VOID@",
			Count:       count,
		})
	}
}

// restoreEmptyRepositoryCitations turns each source record's level-1
// repository citation of @VOID@ that carries substructures back into the
// 5.x REPO with no pointer on a 7.0 -> 5.5/5.5.1 downgrade, the inverse of
// pointEmptyRepositoryCitations, so the NOTE and CALN of an unrecorded
// repository survive (#1045). It runs before dropVoidPointers, which removes
// every other @VOID@ pointer with its block; a bare REPO @VOID@ has nothing
// to keep and is left to it. 5.5.1 allows the empty REPO, a Normalized note
// each; 5.5 requires the pointer, so there the REPO is kept as it is and
// each is a Preserved note. Both representations are rewritten: the Tags,
// and each Source.RepositoryLinks entry, whose XRef is cleared and which
// gets the empty Inline repository Decode gives a REPO with no pointer. A
// record without Tags is reported from its entity.
func restoreEmptyRepositoryCitations(doc *gedcom.Document, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	count := 0
	for _, record := range doc.Records {
		if record == nil || record.Type != gedcom.RecordTypeSource {
			continue
		}
		restored := restoreEmptyRepositoryTags(record.Tags)
		entityRestored := 0
		if src, ok := record.Entity.(*gedcom.Source); ok && src != nil {
			entityRestored = restoreEmptyRepositoryLinks(src.RepositoryLinks)
		}
		if len(record.Tags) == 0 {
			restored = entityRestored
		}
		for range restored {
			note := gedcom.ConversionNote{
				Path:     BuildNestedPath(string(record.Type), record.XRef, "REPO"),
				Original: "REPO " + v7NullXRef,
				Result:   "REPO (empty)",
				Reason:   "GEDCOM 5.5.1 has no null pointer; a REPO with no pointer cites an unrecorded repository and keeps its substructures",
			}
			if targetVersion == gedcom.Version55 {
				note.Reason = "GEDCOM 5.5 has no null pointer and requires REPO's; kept with none so its substructures are not lost"
				report.AddPreserved(note)
			} else {
				report.AddNormalized(note)
			}
		}
		count += restored
	}
	if count > 0 {
		report.AddTransformation(gedcom.Transformation{
			Type:        "VOID_REPO_TO_EMPTY",
			Description: "Restored repository citations of @VOID@ as REPO with no pointer",
			Count:       count,
		})
	}
}

// restoreEmptyRepositoryTags clears the pointer of each level-1 REPO @VOID@
// in a source record's tags that has substructures, returning how many.
func restoreEmptyRepositoryTags(tags []*gedcom.Tag) int {
	count := 0
	for i, tag := range tags {
		if tag == nil || tag.Level != 1 || tag.Tag != "REPO" || strings.TrimSpace(tag.Value) != v7NullXRef ||
			blockEnd(tags, i) == i+1 {
			continue
		}
		tag.Value = ""
		count++
	}
	return count
}

// restoreEmptyRepositoryLinks clears the XRef of each repository link of
// @VOID@ with content, giving it the empty Inline repository Decode gives a
// REPO with no pointer, and returns how many.
func restoreEmptyRepositoryLinks(links []*gedcom.SourceRepositoryLink) int {
	count := 0
	for _, link := range links {
		if link == nil || link.XRef != v7NullXRef || !repositoryLinkHasContent(link) {
			continue
		}
		link.XRef = ""
		if link.Inline == nil {
			link.Inline = &gedcom.InlineRepository{}
		}
		count++
	}
	return count
}

// repositoryLinkHasContent reports whether link carries a call number, a
// note or an inline repository name, which a REPO with no pointer keeps.
func repositoryLinkHasContent(link *gedcom.SourceRepositoryLink) bool {
	return slices.ContainsFunc(link.CallNumbers, func(c *gedcom.CallNumber) bool { return c != nil }) ||
		len(link.NoteXRefs) > 0 || len(link.InlineNotes) > 0 ||
		(link.Inline != nil && link.Inline.Name != "")
}

// reportRepeatedRepositories reports each repository citation of a source
// record after its first on a conversion to 5.5, whose SOURCE_RECORD takes
// one REPO where 5.5.1 and 7.0 take any number. The citation is kept, since
// 5.5 has nowhere else to put it, and is a Preserved note each and SOUR.REPO
// repeats data loss, as other structures kept and not valid 5.5 are. A
// record without Tags is reported from its entity.
func reportRepeatedRepositories(doc *gedcom.Document, report *gedcom.ConversionReport) {
	var affected []string
	for _, record := range doc.Records {
		if record == nil || record.Type != gedcom.RecordTypeSource {
			continue
		}
		pointers := repositoryPointers(record)
		if len(pointers) < 2 {
			continue
		}
		affected = append(affected, record.XRef)
		for _, pointer := range pointers[1:] {
			report.AddPreserved(gedcom.ConversionNote{
				Path:     BuildNestedPath(string(record.Type), record.XRef, "REPO"),
				Original: strings.TrimSpace("REPO " + pointer),
				Result:   strings.TrimSpace("REPO " + pointer),
				Reason:   "GEDCOM 5.5 allows one REPO on a source record; kept as written and not valid 5.5",
			})
		}
	}
	if len(affected) > 0 {
		report.AddDataLoss(gedcom.DataLossItem{
			Feature:         "SOUR.REPO repeats",
			Reason:          "GEDCOM 5.5 allows one REPO on a source record; the others are kept and not valid 5.5",
			AffectedRecords: affected,
		})
	}
}

// repositoryPointers returns the payload of each REPO of a source record, in
// source order: from its Tags, or from its entity when it has none.
func repositoryPointers(record *gedcom.Record) []string {
	var pointers []string
	for _, tag := range record.Tags {
		if tag != nil && tag.Level == 1 && tag.Tag == "REPO" {
			pointers = append(pointers, tag.Value)
		}
	}
	if src, ok := record.Entity.(*gedcom.Source); ok && src != nil && len(record.Tags) == 0 {
		for _, link := range src.RepositoryLinks {
			if link != nil {
				pointers = append(pointers, link.XRef)
			}
		}
	}
	return pointers
}
