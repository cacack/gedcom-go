package merge

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/errmark"
)

// voidXRef is the GEDCOM 7.0 null pointer. IsPointerXRef rejects it, but a
// record may carry it as an ordinary identifier, so RemapXRefs never skips it.
const voidXRef = "@VOID@"

// RemapXRefs returns a new document with every XRef remapped by the
// transform function. The input document is not modified.
//
// For each record in doc with a non-empty XRef, transform is called
// with the current XRef (e.g., "@I1@") and must return the new XRef
// (e.g., "@A_I1@"). The returned XRef must:
//
//   - have the @xref@ pointer shape under the version doc declares
//     (doc.IsPointerXRef returns true; a GEDCOM 5.5/5.5.1 document allows
//     spaces, such as "@N 1@")
//   - not collide with another transform output in the same call
//
// Records with an empty XRef (records that have no definition site,
// such as the implicit header) are skipped and contribute no mapping
// entry. So are records whose XRef is not pointer-shaped
// (doc.IsPointerXRef returns false), such as "@I1" recovered from a
// malformed "0 @I1 INDI" line: no pointer can name such a record, so it
// keeps its XRef unchanged and the transform is not called for it. This
// mirrors gedcom.Visit, which skips non-pointer values. A record named
// @VOID@ is not skipped (see below).
//
// An XRef that doc points at but no record of doc defines (a dangling
// pointer) is passed to transform too, after the records' XRefs, and every
// pointer to it is rewritten to the result, which the rules above bind like a
// record's: it must be pointer-shaped and must not equal another result. The
// returned mapping holds its entry. Renamed with the records, the pointer
// stays dangling when the document is combined with another that defines the
// old XRef, instead of resolving to that document's record. Pointers are
// found as gedcom.VisitForVersion finds them under the version doc declares,
// so the GEDCOM 7.0 null pointer @VOID@ is never one.
//
// A record named @VOID@ (allowed in GEDCOM 5.5 and 5.5.1) is remapped like
// any other, and so are its @VOID@ pointers unless @VOID@ is the null
// pointer in doc (Document.IsRecordPointer); see gedcom.Apply. The transform may
// return @VOID@ unchanged for it (an identity result is always accepted),
// so the Combine strategies that keep non-colliding XRefs as-is succeed
// (PrefixAllDoc2 renames it like every other doc2 XRef).
//
// A raw line whose whole value is shaped like a remapped pointer is
// rewritten, as the line grammar reads such a value as a pointer, even
// where the typed model reads it as text ("1 TITL @R1@" sets Source.Title).
// Such a record's Entity is then rebuilt from its Tags, as Decode builds it
// (decoder.SyncEntities), so the typed text follows the line; a typed edit
// to that record not yet carried into Tags (encoder.SyncTags) is discarded.
//
// On success, RemapXRefs returns:
//
//   - the remapped document (a deep copy of doc with all references
//     rewritten, including header references, raw tag references, and
//     entries in Document.XRefMap)
//   - the old → new mapping that was applied (a fresh map; caller
//     mutations do not affect internal state)
//   - nil error
//
// On a transform failure, RemapXRefs returns a nil document, a nil
// mapping, and an error wrapping ErrInvalidRemap. Use errors.As with
// *RemapError to recover the offending input/output pair. RemapXRefs
// does not return a partially-remapped document.
//
// If doc is nil, RemapXRefs returns an error wrapping ErrNilDocument; if
// transform is nil, one wrapping ErrInvalidOptions. These conditions are
// programmer mistakes rather than data problems and intentionally do NOT
// wrap ErrInvalidRemap. Callers using errors.Is(err, ErrInvalidRemap) to
// distinguish data errors from programmer errors will get the expected
// false on nil-input.
//
// Example transform that prefixes every XRef:
//
//	doc2, mapping, err := merge.RemapXRefs(doc, func(old string) string {
//	    // old is shaped like "@I1@"; produce "@A_I1@" (valid xref shape).
//	    return "@A_" + old[1:]
//	})
func RemapXRefs(doc *gedcom.Document, transform func(old string) string) (*gedcom.Document, map[string]string, error) {
	return RemapXRefsContext(context.Background(), doc, transform)
}

// RemapXRefsContext is RemapXRefs honoring ctx: it checks ctx before each
// record it scans, maps and copies, and once ctx is done returns a nil
// document, a nil mapping, and an error wrapping ctx.Err(). A nil ctx is
// never done.
func RemapXRefsContext(ctx context.Context, doc *gedcom.Document, transform func(old string) string) (*gedcom.Document, map[string]string, error) {
	var dangling []string
	if doc != nil {
		var err error
		if dangling, err = danglingPointers(ctx, doc); err != nil {
			return nil, nil, err
		}
	}
	return remapXRefs(ctx, doc, transform, dangling)
}

// remapXRefs is RemapXRefs checking ctx before each record it maps and
// copies (see cloneDoc), failing as cancelled does once ctx is done.
//
// dangling lists pointer targets doc names but does not define. Each is
// mapped through transform like a record's XRef, so pointers to it are
// rewritten too.
func remapXRefs(ctx context.Context, doc *gedcom.Document, transform func(old string) string, dangling []string) (*gedcom.Document, map[string]string, error) {
	if doc == nil {
		return nil, nil, errmark.Mark(ErrNilDocument, errors.New("merge: doc is nil"))
	}
	if transform == nil {
		return nil, nil, errmark.Mark(ErrInvalidOptions, errors.New("merge: transform is nil"))
	}

	mapping := make(map[string]string)
	// seenNew maps a newly produced XRef back to the old XRef that
	// produced it, so we can name the conflicting pair in the error.
	seenNew := make(map[string]string)

	mapOne := func(old string) error {
		return mapXRef(doc, transform, mapping, seenNew, old)
	}

	for _, r := range doc.Records {
		if err := cancelled(ctx); err != nil {
			return nil, nil, err
		}
		if r == nil || (r.XRef != voidXRef && !doc.IsPointerXRef(r.XRef)) {
			continue
		}
		if err := mapOne(r.XRef); err != nil {
			return nil, nil, err
		}
	}
	for _, xref := range dangling {
		if _, mapped := mapping[xref]; mapped {
			continue
		}
		if err := mapOne(xref); err != nil {
			return nil, nil, err
		}
	}

	out, err := cloneDoc(ctx, doc)
	if err != nil {
		return nil, nil, err
	}
	rewrites := rawRewrites(out, mapping)
	gedcom.Apply(out, mapping)
	syncTextRewrites(out, rewrites)

	// Return a defensive copy so caller mutations don't surprise us or
	// the document we just produced.
	result := make(map[string]string, len(mapping))
	for k, v := range mapping {
		result[k] = v
	}
	return out, result, nil
}

// mapXRef records transform's result for old in mapping. seenNew maps each
// XRef already produced back to the XRef it was produced from; a second XRef
// producing the same one, or a malformed result, is a RemapError.
func mapXRef(doc *gedcom.Document, transform func(old string) string, mapping, seenNew map[string]string, old string) error {
	newXRef := transform(old)
	// An identity result is accepted unchecked: it renames nothing, and
	// only @VOID@ can reach here without passing IsPointerXRef.
	if newXRef != old && !doc.IsPointerXRef(newXRef) {
		return &RemapError{
			Old:    old,
			New:    newXRef,
			Reason: "transform produced a malformed XRef (must satisfy Document.IsPointerXRef; spaces are allowed only when Header.DeclaredVersion is 5.5 or 5.5.1)",
		}
	}
	if prevOld, dup := seenNew[newXRef]; dup {
		return &RemapError{
			Old:    old,
			New:    newXRef,
			Reason: fmt.Sprintf("collides with mapping for %q", prevOld),
		}
	}
	seenNew[newXRef] = old
	mapping[old] = newXRef
	return nil
}

// rawRewrites returns, for each record of doc with raw Tags, the values of
// its lines that gedcom.Apply will rewrite under mapping, as Apply's
// pointer test would find them.
func rawRewrites(doc *gedcom.Document, mapping map[string]string) map[*gedcom.Record]map[string]bool {
	var out map[*gedcom.Record]map[string]bool
	for _, r := range doc.Records {
		if r == nil {
			continue
		}
		for _, t := range r.Tags {
			if t == nil {
				continue
			}
			if to, ok := mapping[t.Value]; !ok || to == t.Value {
				continue
			}
			if out == nil {
				out = make(map[*gedcom.Record]map[string]bool)
			}
			if out[r] == nil {
				out[r] = make(map[string]bool)
			}
			out[r][t.Value] = true
		}
	}
	return out
}

// syncTextRewrites rebuilds from its Tags, as Decode builds it
// (decoder.SyncEntities), the Entity of each record whose typed model still
// holds a value gedcom.Apply rewrote in its raw lines: pointer-shaped text,
// such as "1 TITL @R1@", which the line grammar reads as a pointer and the
// typed model as text. rewrites is what rawRewrites returned before Apply.
func syncTextRewrites(doc *gedcom.Document, rewrites map[*gedcom.Record]map[string]bool) {
	var stale []*gedcom.Record
	for r, olds := range rewrites {
		if holdsString(reflect.ValueOf(r.Entity), olds) {
			stale = append(stale, r)
		}
	}
	if len(stale) > 0 {
		decoder.SyncEntities(&gedcom.Document{Header: doc.Header, Records: stale})
	}
}

// tagsType is the type of a raw Tags field, which holds lines, not the
// typed model.
var tagsType = reflect.TypeFor[[]*gedcom.Tag]()

// holdsString reports whether a string in v, outside raw Tags, is one of
// set.
func holdsString(v reflect.Value, set map[string]bool) bool {
	switch v.Kind() {
	case reflect.String:
		return set[v.String()]
	case reflect.Pointer, reflect.Interface:
		return !v.IsNil() && holdsString(v.Elem(), set)
	case reflect.Struct:
		for i := range v.NumField() {
			if holdsString(v.Field(i), set) {
				return true
			}
		}
	case reflect.Slice, reflect.Array:
		if v.Type() == tagsType {
			return false
		}
		for i := range v.Len() {
			if holdsString(v.Index(i), set) {
				return true
			}
		}
	case reflect.Map:
		for it := v.MapRange(); it.Next(); {
			if holdsString(it.Key(), set) || holdsString(it.Value(), set) {
				return true
			}
		}
	}
	return false
}
