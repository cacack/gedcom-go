package gedcom

import (
	"errors"
	"fmt"
)

// ErrUnknownXRef is returned by Subset when a seed XRef or a transitively
// referenced XRef cannot be resolved in the source document. Callers can
// use errors.Is to detect this case; use errors.As with *UnknownXRefError
// to recover the specific missing XRef. Document.ReplaceRecord, RemoveRecord
// and AttachMedia wrap it for an XRef the document does not index.
var ErrUnknownXRef = errors.New("unknown xref")

// UnknownXRefError records a specific XRef that could not be resolved.
// It is returned by Subset wrapped with ErrUnknownXRef.
type UnknownXRefError struct {
	// XRef is the missing cross-reference identifier.
	XRef string
	// IsSeed is true when XRef was in the seed list passed to Subset,
	// false when it was discovered while walking the reference graph
	// from an included record.
	IsSeed bool
}

func (e *UnknownXRefError) Error() string {
	if e.IsSeed {
		return fmt.Sprintf("unknown xref %q in seed list", e.XRef)
	}
	return fmt.Sprintf("unknown xref %q reachable from included records", e.XRef)
}

func (e *UnknownXRefError) Is(target error) bool {
	return target == ErrUnknownXRef
}

// Subset returns a new self-contained document containing the records
// identified by the seed XRefs plus everything transitively referenced
// by them (families, sources, notes, media, repositories, submitters,
// shared notes). The source document is not mutated.
//
// XRefs in the result are preserved exactly. Callers who need fresh
// IDs to avoid collisions when later combining documents can apply an
// XRef remap as a separate step.
//
// Header policy: the returned document always has a non-nil Header.
// When the source has a Header, the new one carries Version,
// DeclaredVersion, Encoding, DetectedEncoding, SourceSystem, SourceVersion,
// SourceName, SourceCorporation, SourceData, Destination, Date, Time, Language,
// Copyright, PlaceForm, AncestryTreeID, and Schema from it. When the source's Header is nil,
// an empty *Header is returned so callers can safely access
// sub.Header.Version without a nil check. The Submitter pointer names
// part of the document's own structure rather than something the
// caller asked for, so the
// submitter record it points at is always pulled into the closure and
// the pointer is preserved. Only a pointer that resolves to an actual
// SUBM record is followed: one that names a different record type, or
// resolves to nothing, is cleared rather than reported, since that is
// the source's defect and not the caller's. A value that is not
// pointer-shaped at all -- notably the 7.0 "@VOID@" null pointer -- is
// carried through unchanged, matching what happens to the raw tag.
//
// Note that the submitter record carries whatever Address, Phone and
// Email the source file recorded for the person who produced it. Every
// subset therefore includes those contact details, even when the seeds
// are unrelated to them and even when seeds is empty. Callers extracting
// a branch to share with someone else should clear or replace the
// submitter record if that is not wanted.
//
// Raw header Tags are copied except for any tag whose XRef field points
// at a record not in the closure, which is dropped to keep the result
// self-contained.
//
// Subset operates in strict mode for seeds: each seed must have the
// @xref@ pointer shape and must resolve to a record in the source,
// otherwise an error wrapping ErrUnknownXRef is returned. Empty
// strings, the 7.0 @VOID@ null pointer, and malformed seeds all error rather
// than being silently dropped, so caller mistakes surface immediately.
// Duplicate seed XRefs are deduplicated silently. A nil or empty
// seeds slice produces a document with the carried-over header and,
// because the header must stay self-contained, the submitter record
// that header names plus anything it references.
//
// Strict mode also applies during the closure walk: any reference
// followed from an included record that does not resolve returns an
// error wrapping ErrUnknownXRef. Where "@VOID@" is the null pointer (see
// below), it is silently skipped during the walk (it does not pull
// anything into the closure and does not error); where it is an ordinary
// identifier, a dangling "@VOID@" errors like any other. Inline note text and inline
// citation values that do not have the @xref@ pointer shape are
// likewise ignored during the walk.
//
// Raw tag closure: when walking raw Tags on records, both Tag.XRef
// (the parser-populated pointer field) and Tag.Value are inspected for
// pointer-shaped references. Depending on the parser, custom or vendor
// tags may surface an XRef in either field; following both ensures that
// vendor-extension references are not silently dropped from the subset.
//
// Pointer shape follows the version the source declares
// ([Document.IsPointerXRef]): in a GEDCOM 5.5 or 5.5.1 document a spaced
// pointer such as "@N 1@" is a valid seed and is followed like any other.
// Whether "@VOID@" is the null pointer follows [Document.IsRecordPointer],
// the rule [Apply] uses: it is in a 7.0 document and in one that declares no
// version and has no record named @VOID@. Elsewhere, as in a document
// declaring 5.5 or 5.5.1, it is an ordinary identifier, so it is a valid
// seed and is followed like any other.
func (d *Document) Subset(xrefs []string) (*Document, error) {
	if d == nil {
		return nil, errors.New("subset: source document is nil")
	}

	closure, err := d.subsetClosure(xrefs)
	if err != nil {
		return nil, err
	}

	return d.subsetDocument(closure), nil
}

// subsetDocument copies the records of d named in closure, in document
// order, into a new document with the header, trailer, vendor and schema
// Subset carries.
func (d *Document) subsetDocument(closure map[string]bool) *Document {
	out := &Document{
		Header:  subsetHeader(d, closure),
		Trailer: d.Trailer.Clone(),
		XRefMap: make(map[string]*Record, len(closure)),
		Vendor:  d.Vendor,
		Schema:  cloneSchemaDefinition(d.Schema),
	}

	out.Records = make([]*Record, 0, len(closure))
	for _, record := range d.Records {
		if record == nil || record.XRef == "" {
			continue
		}
		if !closure[record.XRef] {
			continue
		}
		copied := record.Clone()
		out.Records = append(out.Records, copied)
		// The first record defining an XRef keeps it (see XRefMap).
		if _, exists := out.XRefMap[copied.XRef]; !exists {
			out.XRefMap[copied.XRef] = copied
		}
	}
	return out
}

// subsetClosure computes the transitive set of XRefs reachable from
// xrefs, plus the record named by the source header's Submitter
// pointer. Returns an error if any seed or transitive reference cannot
// be resolved; an unresolvable header submitter is skipped instead.
func (d *Document) subsetClosure(xrefs []string) (map[string]bool, error) {
	closure := make(map[string]bool, len(xrefs))
	queue := make([]string, 0, len(xrefs))

	for _, seed := range xrefs {
		if closure[seed] {
			continue
		}
		if !d.IsRecordPointer(seed) || d.GetRecord(seed) == nil {
			return nil, &UnknownXRefError{XRef: seed, IsSeed: true}
		}
		closure[seed] = true
		queue = append(queue, seed)
	}

	// The header's SUBM pointer is part of the document's own structure,
	// not the caller's request, so a subset must carry the record it
	// names -- otherwise the result's header points outside itself. A
	// dangling pointer here is the source's defect, not the caller's, so
	// it is skipped rather than reported; subsetHeader then clears the
	// field. Seeding the queue (rather than the map alone) lets the walk
	// below follow the submitter's own references.
	// GetSubmitter, not GetRecord: the pointer is only followed when it
	// actually names a SUBM record. A header whose SUBM names something
	// else -- a vendor bug, or a hand-edited file -- would otherwise pull
	// that unrelated record, and everything it references, into every
	// subset taken from the document, including ones whose seeds have
	// nothing to do with it.
	if d.Header != nil {
		subm := d.Header.Submitter
		if d.IsRecordPointer(subm) && !closure[subm] && d.GetSubmitter(subm) != nil {
			closure[subm] = true
			queue = append(queue, subm)
		}
	}

	var walkErr error
	// walkRecord rather than VisitForVersion: VisitForVersion takes one
	// version, but @VOID@ also keys on Header.Version and on whether a
	// @VOID@ record exists, which IsRecordPointer combines. walkRecord
	// never passes a nil p.
	visit := func(p *string) {
		if walkErr != nil {
			return
		}
		ref := *p
		if !d.IsRecordPointer(ref) || closure[ref] {
			return
		}
		if d.GetRecord(ref) == nil {
			walkErr = &UnknownXRefError{XRef: ref}
			return
		}
		closure[ref] = true
		queue = append(queue, ref)
	}

	// Every XRef in queue is already validated in closure, so the loop
	// can fetch records directly without re-checking for nil.
	for head := 0; head < len(queue); head++ {
		walkRecord(d.XRefMap[queue[head]], visit)
		if walkErr != nil {
			return nil, walkErr
		}
	}

	return closure, nil
}

// subsetHeader builds the header for a subset document. Version,
// encoding, and similar file-level metadata are preserved. The
// Submitter pointer is kept only when the referenced submitter is in
// the closure -- subsetClosure puts it there whenever it resolves, so
// in practice only a dangling header pointer is cleared. When the
// source has no header, an empty *Header is
// returned (never nil) so callers can rely on sub.Header being usable.
func subsetHeader(src *Document, closure map[string]bool) *Header {
	if src.Header == nil {
		return &Header{}
	}
	h := &Header{
		Version:           src.Header.Version,
		DeclaredVersion:   src.Header.DeclaredVersion,
		Encoding:          src.Header.Encoding,
		DetectedEncoding:  src.Header.DetectedEncoding,
		SourceSystem:      src.Header.SourceSystem,
		SourceVersion:     src.Header.SourceVersion,
		SourceName:        src.Header.SourceName,
		SourceCorporation: src.Header.SourceCorporation.Clone(),
		SourceData:        src.Header.SourceData.Clone(),
		Destination:       src.Header.Destination,
		Date:              src.Header.Date,
		Time:              src.Header.Time,
		Language:          src.Header.Language,
		Copyright:         src.Header.Copyright,
		PlaceForm:         src.Header.PlaceForm,
		AncestryTreeID:    src.Header.AncestryTreeID,
		LineNumber:        src.Header.LineNumber,
	}
	// Mirrors the raw-tag rule below exactly: a pointer outside the closure
	// is dropped, anything else is carried through. The two predicates have
	// to agree, or the typed model and the tags disagree about the same
	// header line -- "@VOID@" is the reachable case, since IsRecordPointer
	// excludes the 7.0 null pointer, so the tag is kept and clearing the
	// field here would say "no submitter" about a header that still encodes
	// one.
	if src.Header.Submitter != "" &&
		(!src.IsRecordPointer(src.Header.Submitter) || closure[src.Header.Submitter]) {
		h.Submitter = src.Header.Submitter
	}
	// A dropped line takes its subordinate lines with it, as pruneTags
	// does for records; left behind, they would attach to the previous
	// line of their parent's level.
	skipBelow := -1
	for _, tag := range src.Header.Tags {
		if tag == nil {
			continue
		}
		if skipBelow >= 0 && tag.Level > skipBelow {
			continue
		}
		skipBelow = -1
		// Tag.Value can also carry a pointer (parsers differ on which
		// field they populate for vendor tags). Drop the tag if its
		// Value resolves to a record outside the closure so the subset
		// stays self-contained.
		if (tag.XRef != "" && !closure[tag.XRef]) ||
			(src.IsRecordPointer(tag.Value) && !closure[tag.Value]) {
			skipBelow = tag.Level
			continue
		}
		h.Tags = append(h.Tags, tag.Clone())
	}
	return h
}
