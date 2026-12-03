package merge

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/atsign"
	"github.com/cacack/gedcom-go/v3/internal/ctxcheck"
	"github.com/cacack/gedcom-go/v3/internal/errmark"
)

// CollisionStrategy chooses how to handle XRef collisions between
// doc1 and doc2 during Combine.
//
// PrefixDoc2, PrefixAllDoc2 and RenumberDoc2 never rename a doc2 record
// whose XRef is not pointer-shaped (Document.IsPointerXRef is false, such as a recovered
// "@I1"); see RemapXRefs. If doc1 holds the same XRef, Combine returns a
// collision error under every strategy.
type CollisionStrategy int

const (
	// ErrorOnCollision (zero value) returns an error if any XRef in
	// doc2 already exists in doc1. Safe default: callers must
	// explicitly opt in to a remapping strategy. It compares records
	// only: a doc2 pointer to an XRef doc2 does not define keeps its
	// value, so it resolves to doc1's record of that XRef if doc1 has
	// one, and a doc1 pointer to an XRef doc1 does not define resolves to
	// doc2's record of it. Both are listed in
	// CombineReport.BoundDanglingXRefs. RemapXRefs renames such doc2
	// pointers with doc2's records.
	ErrorOnCollision CollisionStrategy = iota
	// PrefixDoc2 prefixes every colliding XRef in doc2 with
	// CombineOptions.Prefix. It renames only the doc2 records whose XRef
	// doc1 also holds; non-colliding XRefs in doc2 are kept as-is. To
	// rename every doc2 record, use PrefixAllDoc2.
	//
	// An XRef doc2 points at but does not define (a dangling pointer)
	// collides too when doc1 defines it: it is prefixed with the colliding
	// records, so it stays dangling instead of resolving to doc1's record,
	// and CombineReport.RemappedXRefs lists it. A doc2 record whose XRef
	// doc1 points at but does not define collides too, and is prefixed so
	// that doc1's pointer stays dangling. Combine fails with a
	// "prefix-collision" CombineError when a prefixed XRef, record or
	// dangling pointer, is one doc1 defines. It fails with ErrInvalidRemap
	// (a *RemapError) when a prefixed record XRef is already the XRef of
	// another doc2 record or of a dangling doc2 pointer, rather than letting
	// that pointer resolve to the renamed record.
	// Requires Prefix to be set (non-empty, body-character-safe).
	PrefixDoc2
	// RenumberDoc2 renumbers every colliding XRef in doc2 to a fresh
	// sequential ID per record type, starting after the highest
	// numeric ID in doc1 for that type. Non-colliding XRefs are kept.
	//
	// An XRef doc2 points at but does not define (a dangling pointer)
	// collides too when doc1 defines it: it is renumbered from its own
	// letter prefix, so it stays dangling instead of resolving to doc1's
	// record, and CombineReport.RemappedXRefs lists it. A doc2 record whose
	// XRef doc1 points at but does not define collides too, and is
	// renumbered so that doc1's pointer stays dangling. No record is
	// renumbered to the XRef of a dangling pointer of either document.
	RenumberDoc2
	// ZipSharedXRefs treats a shared XRef as the same record, for two
	// documents cut from one master, such as the bounded subsets
	// gedcom.Document.BoundedSubset returns. Nothing is renamed. A doc2
	// record whose XRef doc1 also holds is collapsed into doc1's when
	// they write the same lines; when they differ only in pointer lines
	// naming an individual or family (with those lines' subordinates,
	// the lines a bounded subset drops at its boundary), the combined
	// record holds the union of both. Any other difference is a
	// RecordConflict: Combine fails with ErrRecordConflict, or keeps
	// doc1's record when CombineOptions.KeepFirstOnConflict is set.
	//
	// The union keeps each record's other lines in place and merges each
	// run of pointer lines between them in source line order
	// (Tag.LineNumber), keeping each document's own order. Subsets cut in
	// memory from one decoded document carry its line numbers and zip back
	// into its order; subsets encoded and decoded again carry their own
	// files' numbers, so a run both documents contribute to (the children
	// of a family split between them) holds the same lines but its order
	// need not be the master's. To get the master's order then, pass what
	// BoundedSubset reported dropping from doc2 in
	// ZipOptions.DroppedFromDoc2: a record's level-1 pointer lines are
	// merged by the positions recorded there instead. With no report for
	// a record, it takes doc2's order when doc2 holds every level-1
	// pointer line of doc1's. A record whose unioned lines are new has
	// its Entity rebuilt from them (decoder.SyncEntities).
	//
	// Records keep doc1's order, followed by doc2's records doc1 lacks.
	// A record without an XRef (such as an extension's level-0 definition)
	// is one doc1 lacks unless doc1 holds a record without an XRef of the
	// same type, value and lines that no earlier doc2 record matched, so
	// a record both documents hold is held once.
	// Records without raw Tags are compared in full and never unioned,
	// except one with no Entity, or one whose typed Entity writes no lines
	// either, such as a family a bounded subset dropped every line from:
	// it is a record with no lines, and is unioned as one.
	// Headers are unioned as records are when their typed fields match
	// and their lines differ only in such pointer lines; other headers
	// are merged as the other strategies merge them.
	ZipSharedXRefs
	// PrefixAllDoc2 prefixes every XRef in doc2 with CombineOptions.Prefix,
	// whether or not doc1 holds it, so a record's origin can be read from
	// its XRef. It renames every doc2 record with a pointer-shaped XRef
	// (and a record named @VOID@); PrefixDoc2 renames only the colliding
	// ones. An XRef doc2 points at but does not define (a dangling pointer)
	// is prefixed too, so it stays dangling instead of resolving to the
	// doc1 record of that XRef. CombineReport.RemappedXRefs then lists
	// every renamed doc2 XRef, dangling ones included.
	//
	// Requires Prefix to be set (non-empty, body-character-safe). Fails
	// with a "prefix-collision" CombineError when doc1 already holds one
	// of the prefixed XRefs, or when both documents hold a record with
	// the same XRef that is not pointer-shaped and so cannot be renamed.
	// It does not rename around doc1's own dangling pointers: one that
	// already names a prefixed XRef resolves to the doc2 record that takes
	// it, and CombineReport.BoundDanglingXRefs lists it.
	PrefixAllDoc2
)

// CombineOptions configures Combine behavior.
type CombineOptions struct {
	// CollisionStrategy chooses how XRef collisions between doc1 and
	// doc2 are resolved. The zero value (ErrorOnCollision) refuses any
	// collision, requiring the caller to opt in to mutation.
	CollisionStrategy CollisionStrategy
	// Prefix is the string prepended to doc2's XRef bodies: the colliding
	// ones when CollisionStrategy == PrefixDoc2, all of them when it is
	// PrefixAllDoc2. Required for those strategies; must contain no
	// whitespace and must not be empty.
	Prefix string
	// IgnoreEncodingMismatch lets Combine merge documents whose headers
	// declare different, non-empty encodings. Decoded text is UTF-8 in
	// memory and the encoder always writes UTF-8, so the declared CHAR
	// is provenance only. When set, doc1's Encoding is kept and the
	// mismatch is recorded as a HeaderConflict{Field: "Encoding"}. The
	// zero value refuses the mismatch with ErrIncompatibleHeader.
	IgnoreEncodingMismatch bool
	// KeepFirstOnConflict makes ZipSharedXRefs keep doc1's record for an
	// XRef whose two records conflict, and record the conflict in
	// CombineReport.RecordConflicts, instead of failing. Other strategies
	// ignore it.
	KeepFirstOnConflict bool
	// KeepFirstHeader makes the combined header doc1's header alone, under
	// every CollisionStrategy: none of doc2's header structures or values is
	// carried in, not even one whose tag doc1 lacks, and each is reported in
	// CombineReport.HeaderConflicts instead. Every level-1 structure of
	// doc2's raw header Tags, vendor extensions included, is dropped with its
	// subtree and reported as "Tags.<TAG>"; doc2's Encoding, SourceSystem,
	// Language, Copyright, AncestryTreeID, Date, Submitter and PlaceForm, and
	// the document's Schema and Vendor, are reported under those names when
	// non-empty and different from doc1's, and that entry then stands for
	// the structure holding the value, which gets no "Tags.<TAG>" entry of
	// its own (see HeaderConflict). The typed views of doc2's header
	// substructures (SourceVersion, SourceName, SourceCorporation,
	// SourceData, Destination, Time) are dropped with the structure that
	// holds them and reported as its "Tags.<TAG>"; when doc2's Tags have no
	// such structure (a header built in code), each one set and different
	// from doc1's is reported under its own name, a corporation or source
	// data by its Name.
	//
	// The one exception is the version: when doc1's header has no Version
	// (only possible for a header built in code), doc2's Version is used,
	// and so is its DeclaredVersion when doc1's header also has no raw
	// "1 GEDC". They decide how the combined records are read and written,
	// so the combined document cannot go without them; the encoder writes
	// them as a GEDC structure only for a header with no raw Tags. The
	// Trailer still falls back to doc2's, since it is not part of the
	// header.
	//
	// The zero value merges headers by the policy documented on Combine.
	KeepFirstHeader bool
	// Zip holds further options for ZipSharedXRefs. Other strategies
	// ignore it, and nil means none.
	Zip *ZipOptions
	// Context allows cancellation and timeout control. Combine checks it
	// before it starts and before each record it compares, remaps or
	// copies; once it is done
	// Combine stops and returns a nil document and report and the context's
	// error wrapped (errors.Is matches context.Canceled or
	// context.DeadlineExceeded). The inputs are never modified either way.
	// The zero value (nil) means no cancellation.
	Context context.Context
}

// ZipOptions holds the options of ZipSharedXRefs that CombineOptions
// points at rather than carries.
type ZipOptions struct {
	// DroppedFromDoc2 holds the pointers gedcom.Document.BoundedSubset
	// reported dropping when it cut doc2 from the master doc1 was also
	// cut from. The zip uses each gedcom.DroppedPointer.Position to put a
	// record's level-1 pointer lines, such as the CHIL lines of a family
	// split between the two, back in the master's order. doc1 needs no
	// report, so a chain of zips passes, at each step, the report of the
	// subset it adds as doc2. The report belongs to the subset as it was
	// cut: do not pass one for a document that has been zipped or edited
	// since.
	//
	// The positions are hints. For a record they do not fit (none
	// recorded, a position repeated or out of range, a dropped line the
	// record still holds, or a pointer line of doc1's that the report
	// does not account for, as when the documents come from different
	// masters or one was edited by hand) the lines are merged as without
	// them. They never change which lines the result holds, only the
	// order of pointer lines within a run.
	DroppedFromDoc2 []gedcom.DroppedPointer
}

// CombineReport describes what Combine did on success. Combine returns
// a nil report on every error path; callers should check err before
// dereferencing the report. The report records both the remapping
// applied to doc2 and any non-fatal header field differences that were
// discarded in favor of doc1.
type CombineReport struct {
	// RemappedXRefs maps doc2's original XRefs to their new XRefs in
	// the combined document. Only XRefs that actually changed are
	// recorded; no-op entries are filtered. Empty if no remap was
	// needed. It also holds the XRefs doc2 points at but does not define
	// that were renamed with its records: every one under PrefixAllDoc2,
	// those doc1 defines under PrefixDoc2 and RenumberDoc2.
	RemappedXRefs map[string]string
	// BoundDanglingXRefs lists, sorted, the XRefs that one input points at
	// without defining and that a record of the other input defines in the
	// combined document, so the pointer resolves to that unrelated record
	// instead of staying dangling. PrefixDoc2 and RenumberDoc2 rename doc2's
	// side of each such XRef, so they list only a prefixed XRef that doc1
	// already dangles to; ErrorOnCollision renames nothing and lists every
	// one; PrefixAllDoc2 lists a prefixed XRef doc1 already dangles to.
	// Always empty under ZipSharedXRefs, which binds a shared XRef by design.
	// A listed XRef that doc1 defines is one doc2 points at; any other is
	// one doc1 points at, now resolving to a record from doc2.
	BoundDanglingXRefs []string
	// HeaderConflicts records header fields where doc2 had a
	// different non-empty value that was dropped in favor of doc1.
	HeaderConflicts []HeaderConflict
	// RecordConflicts lists the shared XRefs whose records ZipSharedXRefs
	// could not union and resolved by keeping doc1's, which it does only
	// with CombineOptions.KeepFirstOnConflict. Empty otherwise.
	RecordConflicts []RecordConflict
}

// HeaderConflict records a single header field or structure of doc2's that
// was dropped in favor of doc1's.
//
// Each dropped doc2 header structure is listed once. When a value it holds
// has a typed field and differs from doc1's, the entry is named for the field
// and gives both values: "Encoding" (CHAR), "SourceSystem" (SOUR),
// "AncestryTreeID" (the _TREE under SOUR), "Language" (LANG), "Copyright"
// (COPR) and "DeclaredVersion" (GEDC), and under
// CombineOptions.KeepFirstHeader also "Schema" (SCHMA), "Date" (DATE),
// "Submitter" (SUBM) and "PlaceForm" (PLAC); the default policy lists the
// last three by tag and merges SCHMA. Otherwise the
// entry is "Tags.<TAG>", with Doc1 "kept" when doc1 has the structure too and
// Doc2 saying why it was dropped. Either entry stands for the whole
// structure, substructures included.
//
// A dropped SOUR is the one structure that can have more than one entry,
// each for a different value: "SourceSystem" and "AncestryTreeID" when both
// differ, and "Vendor", which is not a header structure but the vendor
// detected from SOUR (gedcom.Document.Vendor), so it accompanies
// "SourceSystem" whenever the two files come from different recognized
// vendors.
//
// The default policy merges doc2's SCHMA into doc1's instead of dropping it,
// and lists each tag the two map to different URIs as "Schema.<TAG>", with
// doc1's URI (kept) as Doc1 and doc2's as Doc2. The two schema entries are
// exclusive: "Schema.<TAG>" comes only from the default policy, and "Schema"
// (doc2's whole schema dropped) only from KeepFirstHeader. Under the default
// policy, each other line of doc2's SCHMA the combined one does not hold (a
// level-2 line other than TAG, a TAG that maps nothing, a line beneath a TAG
// doc1 maps that doc1's TAG lacks) is listed as "Tags.SCHMA", one entry per
// line, with Doc1 "kept" and Doc2 the line ("3 _NOTE text").
type HeaderConflict struct {
	// Field is the typed field name, e.g. "SourceSystem", "Language",
	// "Copyright", "Schema", "Vendor", "Schema.<TAG>" for a tag mapped to
	// two URIs, or "Tags.<TAG>" for a raw structure.
	Field string
	// Doc1 is the value kept in the combined header.
	Doc1 string
	// Doc2 is the value dropped from doc2.
	Doc2 string
}

// Combine merges doc2 into doc1 and returns the combined document.
//
// Combine never mutates its inputs. Both documents are deep-copied;
// references inside doc2 are rewritten according to opts.CollisionStrategy
// so the combined document keeps referential integrity.
//
// A doc2 pointer to an XRef doc2 does not define is a defect of doc2, and
// Combine keeps it one: PrefixDoc2, RenumberDoc2 and PrefixAllDoc2 rename it
// with doc2's records when doc1 defines that XRef (PrefixAllDoc2 always), so
// it stays dangling rather than resolving to a doc1 record, and validating
// the result still reports it. A doc1 pointer to an XRef doc1 does not define
// is kept dangling the same way: PrefixDoc2 and RenumberDoc2 rename the doc2
// record that defines that XRef. ErrorOnCollision renames neither, and
// PrefixAllDoc2 does not rename around doc1's pointers; both list each XRef
// bound this way in CombineReport.BoundDanglingXRefs. ZipSharedXRefs,
// which treats a shared XRef as one record, binds both to the other
// document's record by design.
//
// Header merge policy:
//
//   - Version and Encoding must be compatible. If both headers have
//     a non-empty value and they differ, Combine returns an error.
//     Equal or one-empty is OK. opts.IgnoreEncodingMismatch waives the
//     Encoding check; doc1's value is then kept and the difference is
//     recorded as a HeaderConflict.
//   - For the other header scalar fields (SourceSystem, Date,
//     Language, Copyright, AncestryTreeID, Vendor) doc1's
//     value is kept. If doc2's value is non-empty AND differs,
//     a HeaderConflict is recorded in the report, and it stands for the
//     doc2 structure holding the value (see HeaderConflict). An empty doc1
//     value takes doc2's, except that SourceSystem, AncestryTreeID and
//     Vendor, which are read from SOUR, stay doc1's when doc1 has a raw
//     SOUR: that SOUR is the one the combined Tags carry, so a differing
//     doc2 value is a HeaderConflict even when doc1's is empty.
//   - The typed views of header substructures (SourceVersion, SourceName,
//     SourceCorporation, SourceData, Destination, Time, PlaceForm) follow the raw
//     structure that holds them (SOUR, DEST, DATE, PLAC): doc1's views are
//     kept, and doc2's replace them only when doc2's structure is the one
//     carried into the combined Tags. They record no HeaderConflict of
//     their own: a doc2 structure dropped because doc1 has one is reported
//     as "Tags.SOUR", "Tags.DEST", "Tags.DATE" or "Tags.PLAC".
//   - PlaceForm set on a header with no raw PLAC (a document assembled in
//     memory) counts as that document's PLAC: doc1's keeps doc2's out, and
//     doc2's is used when doc1 states no form.
//   - The combined document has one default place form, so places from
//     the other input that have no FORM of their own are read under it
//     (see gedcom.Document.PlaceParts). A dropped doc2 form is reported
//     as "Tags.PLAC" when doc2 carries a raw PLAC.
//   - Submitter: doc1's submitter wins if set. If doc1 has none,
//     doc2's submitter is used and is looked up in the remapping
//     (it may have been renamed by collision resolution).
//   - Header tags: doc1's are kept. A doc2 structure whose tag doc1
//     already declares is dropped and recorded as a HeaderConflict
//     ("Tags.<TAG>", unless a typed field's conflict already stands for
//     it), because a GEDCOM header may declare each structure only once.
//     Vendor extensions (underscore-prefixed) sit outside that rule
//     and are kept from both documents.
//   - Schema (GEDCOM 7.0 SCHMA): the combined schema is the union of the
//     two documents' tag mappings, and doc2's TAG lines for the tags doc1
//     does not map are added to doc1's raw SCHMA. A tag both map to
//     different URIs keeps doc1's URI, so doc2's lines with that tag are
//     read under it, and is recorded as a HeaderConflict named
//     "Schema.<TAG>" with both URIs. Every other line of doc2's SCHMA is
//     either in the combined SCHMA or recorded, one HeaderConflict
//     "Tags.SCHMA" per line: a level-2 line other than TAG and the lines
//     beneath it, a TAG that maps nothing, and a line beneath a TAG doc1
//     already maps that doc1's TAG does not hold.
//   - Trailer: doc1's wins; if doc1 has none, doc2's is used.
//
// opts.KeepFirstHeader replaces this policy with doc1's header alone: every
// doc2 header structure and value is dropped and reported, apart from the
// version exception documented on that option.
//
// The combined document has no Layout: it was not read from one file, so
// encoding it with EncodeOptions.PreserveLayout writes the normalized form.
//
// Returns an error if either doc is nil, if the opts are invalid for
// the chosen strategy, or if any header compatibility check fails.
// The error wraps ErrNilDocument for a nil doc, ErrInvalidOptions for
// invalid opts, ErrIncompatibleHeader for compat failures and
// ErrXRefCollision for collision failures, and ErrRecordConflict for a
// ZipSharedXRefs conflict.
func Combine(doc1, doc2 *gedcom.Document, opts CombineOptions) (*gedcom.Document, *CombineReport, error) {
	if err := checkCombinable(doc1, doc2, opts); err != nil {
		return nil, nil, err
	}
	if opts.CollisionStrategy == ZipSharedXRefs {
		return zipCombine(doc1, doc2, opts)
	}

	// Apply the requested collision strategy to produce a remapped
	// version of doc2. RemapXRefs clones doc2 internally, so doc2
	// itself is never mutated.
	remappedDoc2, fullMapping, bound, err := remapDoc2(doc1, doc2, opts)
	if err != nil {
		return nil, nil, err
	}

	// Filter mapping to keep only the entries that actually changed.
	changedMapping := make(map[string]string, len(fullMapping))
	for old, newXRef := range fullMapping {
		if old != newXRef {
			changedMapping[old] = newXRef
		}
	}

	// Clone doc1 so we never mutate the input. Records will be
	// concatenated into this output.
	out, err := cloneDoc(opts.Context, doc1)
	if err != nil {
		return nil, nil, err
	}
	if out.XRefMap == nil {
		out.XRefMap = make(map[string]*gedcom.Record)
	}
	// The output was read from no single file: doc2's lines carry doc2's
	// line numbers, which would index doc1's layout. Drop it, so encoding
	// with PreserveLayout normalizes the output instead of borrowing doc1's
	// blank lines, indentation and terminators for doc2's lines.
	out.Layout = nil

	// Append doc2's (already remapped) records. An XRef already in the
	// map keeps its first definition, the rule Document.XRefMap documents.
	for _, r := range remappedDoc2.Records {
		out.Records = append(out.Records, r)
		if r != nil && r.XRef != "" {
			if _, exists := out.XRefMap[r.XRef]; !exists {
				out.XRefMap[r.XRef] = r
			}
		}
	}

	// Merge headers and document-level metadata.
	var mergedHeader *gedcom.Header
	var headerConflicts []HeaderConflict
	if opts.KeepFirstHeader {
		mergedHeader, headerConflicts = keepFirstHeader(doc1.Header, remappedDoc2.Header)
	} else {
		mergedHeader, headerConflicts = mergeHeaders(doc1.Header, remappedDoc2.Header)
	}
	out.Header = mergedHeader
	headerConflicts = mergeDocMetadata(out, doc1, remappedDoc2, headerConflicts, opts.KeepFirstHeader)

	report := &CombineReport{
		RemappedXRefs:      changedMapping,
		BoundDanglingXRefs: bound,
		HeaderConflicts:    headerConflicts,
	}
	return out, report, nil
}

// remapDoc2 resolves the XRef collisions between doc1 and doc2 by
// opts.CollisionStrategy (see applyStrategy), and also returns the XRefs one
// document's dangling pointers bind to a record of the other in the result
// (see boundDangling).
func remapDoc2(doc1, doc2 *gedcom.Document, opts CombineOptions) (remapped *gedcom.Document, mapping map[string]string, bound []string, err error) {
	collisions := findCollisions(opts.Context, doc1, doc2)
	if err := cancelled(opts.Context); err != nil {
		return nil, nil, nil, err
	}
	doc1Dangling, err := danglingPointers(opts.Context, doc1)
	if err != nil {
		return nil, nil, nil, err
	}
	remapped, mapping, err = applyStrategy(doc1, doc2, doc1Dangling, collisions, opts)
	if err != nil {
		return nil, nil, nil, err
	}
	bound, err = boundDangling(opts.Context, doc1, doc1Dangling, remapped)
	if err != nil {
		return nil, nil, nil, err
	}
	return remapped, mapping, bound, nil
}

// boundDangling returns, sorted, the XRefs one document points at without
// defining that a record of the other defines: doc1's dangling pointers that
// remappedDoc2 defines, and remappedDoc2's that doc1 defines.
func boundDangling(ctx context.Context, doc1 *gedcom.Document, doc1Dangling []string, remappedDoc2 *gedcom.Document) ([]string, error) {
	doc2Dangling, err := danglingPointers(ctx, remappedDoc2)
	if err != nil {
		return nil, err
	}
	bound := append(definedIn(remappedDoc2, doc1Dangling), definedIn(doc1, doc2Dangling)...)
	slices.Sort(bound)
	return slices.Compact(bound), nil
}

// checkCombinable returns the error Combine fails with before doing any
// work: a nil document, a cancelled context, or incompatible headers.
func checkCombinable(doc1, doc2 *gedcom.Document, opts CombineOptions) error {
	if doc1 == nil {
		return errmark.Mark(ErrNilDocument, errors.New("merge: doc1 is nil"))
	}
	if doc2 == nil {
		return errmark.Mark(ErrNilDocument, errors.New("merge: doc2 is nil"))
	}
	if err := cancelled(opts.Context); err != nil {
		return err
	}
	return checkHeaderCompat(doc1.Header, doc2.Header, opts.IgnoreEncodingMismatch)
}

// mergeDocMetadata merges Schema, Vendor, and Trailer from doc1 and
// the remapped doc2 into out, appending any conflicts to conflicts
// and returning the updated slice. Doc1's values win; doc2's Vendor and
// Trailer are only adopted when doc1's are empty, and doc2's Schema is
// unioned with doc1's (see mergeSchemas). Neither Schema nor Vendor is taken
// from doc2 when keepFirst is set (CombineOptions.KeepFirstHeader). The
// returned conflicts list each dropped structure once (see
// dedupeHeaderConflicts).
func mergeDocMetadata(out, doc1, remappedDoc2 *gedcom.Document, conflicts []HeaderConflict, keepFirst bool) []HeaderConflict {
	// Schema: union the two documents' tag mappings, keeping doc1's URI for
	// a tag both map, which is reported per tag. doc2's SCHMA is merged
	// into doc1's rather than dropped, so it is no "Tags.SCHMA" conflict.
	// KeepFirstHeader keeps doc1's schema alone and reports doc2's whole.
	switch {
	case remappedDoc2.Schema != nil && !keepFirst:
		var schemaConflicts []HeaderConflict
		out.Schema, schemaConflicts = mergeSchemas(doc1.Schema, remappedDoc2.Schema)
		declareSchemaTags(out.Header, remappedDoc2.Header, out.Schema)
		conflicts = slices.DeleteFunc(conflicts, func(c HeaderConflict) bool { return c.Field == "Tags.SCHMA" })
		conflicts = append(conflicts, schemaConflicts...)
		conflicts = append(conflicts, droppedSchemaLines(out.Header, remappedDoc2.Header)...)
	case remappedDoc2.Schema != nil && !schemasEqual(doc1.Schema, remappedDoc2.Schema):
		conflicts = append(conflicts, HeaderConflict{
			Field: "Schema",
			Doc1:  describeSchema(doc1.Schema),
			Doc2:  describeSchema(remappedDoc2.Schema),
		})
	}

	// Vendor: prefer doc1's. Record a conflict if doc2's non-empty
	// value differs. It is read from SOUR, so doc1's stands, even when
	// unknown, when doc1 has the raw SOUR the combined Tags carry.
	sourceHeld := doc1.Header != nil && hasLevel1HeaderTag(doc1.Header.Tags, "SOUR")
	switch {
	case doc1.Vendor == "" && remappedDoc2.Vendor != "" && !keepFirst && !sourceHeld:
		out.Vendor = remappedDoc2.Vendor
	case remappedDoc2.Vendor != "" && doc1.Vendor != remappedDoc2.Vendor:
		conflicts = append(conflicts, HeaderConflict{
			Field: "Vendor",
			Doc1:  string(doc1.Vendor),
			Doc2:  string(remappedDoc2.Vendor),
		})
	}

	// Trailer: prefer doc1's, fall back to doc2's.
	if out.Trailer == nil && remappedDoc2.Trailer != nil {
		out.Trailer = remappedDoc2.Trailer.Clone()
	}

	return dedupeHeaderConflicts(conflicts)
}

// typedFieldHeaderTags maps each typed field a HeaderConflict can name to
// the level-1 header structure that holds its value. SOUR holds two: its own
// value and the _TREE under it (a level-1 _TREE is another structure). Vendor
// is a field of the document, not of a header structure, and is not listed.
var typedFieldHeaderTags = map[string]string{
	"Encoding":        "CHAR",
	"SourceSystem":    "SOUR",
	"Language":        "LANG",
	"Copyright":       "COPR",
	"Date":            "DATE",
	"Submitter":       "SUBM",
	"PlaceForm":       "PLAC",
	"AncestryTreeID":  "SOUR",
	"DeclaredVersion": "GEDC",
	"Schema":          "SCHMA",
}

// dedupeHeaderConflicts removes, for each conflict named for a typed field,
// one "Tags.<TAG>" conflict for the structure holding that field's value, so
// a dropped doc2 header line is listed once, with its values, rather than
// under both names (#943). Order is otherwise kept.
func dedupeHeaderConflicts(conflicts []HeaderConflict) []HeaderConflict {
	covered := make(map[string]bool)
	for _, c := range conflicts {
		if tag, ok := typedFieldHeaderTags[c.Field]; ok {
			covered["Tags."+tag] = true
		}
	}
	if len(covered) == 0 {
		return conflicts
	}
	out := conflicts[:0]
	for _, c := range conflicts {
		if covered[c.Field] {
			delete(covered, c.Field)
			continue
		}
		out = append(out, c)
	}
	return out
}

// ErrIncompatibleHeader is returned by Combine when doc1 and doc2 have
// header fields that cannot be safely merged (e.g., different GEDCOM
// versions or different character encodings).
var ErrIncompatibleHeader = errors.New("incompatible headers")

// ErrXRefCollision is returned by Combine with CollisionStrategy ==
// ErrorOnCollision when doc1 and doc2 share one or more XRef
// identifiers. Use the listed XRefs to choose a remapping strategy.
var ErrXRefCollision = errors.New("xref collision")

// CombineError reports a header-compatibility or collision failure
// from Combine.
type CombineError struct {
	// Kind names the failure: "version", "encoding", "collision",
	// "prefix-collision", "renumber-collision", "missing-prefix",
	// "record-conflict".
	Kind string
	// Doc1 is doc1's value (for version/encoding) or empty.
	Doc1 string
	// Doc2 is doc2's value (for version/encoding) or empty.
	Doc2 string
	// Colliding is the list of colliding XRefs (for collision kinds);
	// truncated for display in Error(). For "record-conflict" it lists
	// the conflicting XRefs.
	Colliding []string
	// Conflicts says what differs in each conflicting record, for
	// "record-conflict"; it is authoritative, and Error() shows only the
	// first reason.
	Conflicts []RecordConflict
}

func (e *CombineError) Error() string {
	switch e.Kind {
	case "version":
		return fmt.Sprintf("merge: incompatible versions: %s vs %s", e.Doc1, e.Doc2)
	case "encoding":
		return fmt.Sprintf("merge: incompatible encodings: %s vs %s (set CombineOptions.IgnoreEncodingMismatch to merge anyway)", e.Doc1, e.Doc2)
	case "collision":
		return fmt.Sprintf("merge: xref collision: %s", summarizeXRefs(e.Colliding))
	case "prefix-collision":
		return fmt.Sprintf("merge: prefix produced new collision: %s", summarizeXRefs(e.Colliding))
	case "renumber-collision":
		return fmt.Sprintf("merge: renumber produced new collision: %s", summarizeXRefs(e.Colliding))
	case "missing-prefix":
		return "merge: PrefixDoc2 and PrefixAllDoc2 strategies require non-empty Prefix"
	case "record-conflict":
		msg := fmt.Sprintf("merge: records conflict: %s", summarizeXRefs(e.Colliding))
		if len(e.Conflicts) > 0 {
			msg += fmt.Sprintf(" (%s: %s)", e.Conflicts[0].XRef, e.Conflicts[0].Reason)
		}
		return msg + " (set CombineOptions.KeepFirstOnConflict to keep doc1's)"
	}
	return "merge: " + e.Kind
}

func (e *CombineError) Is(target error) bool {
	switch target {
	case ErrIncompatibleHeader:
		return e.Kind == "version" || e.Kind == "encoding"
	case ErrXRefCollision:
		return e.Kind == "collision" || e.Kind == "prefix-collision" || e.Kind == "renumber-collision"
	case ErrInvalidOptions:
		return e.Kind == "missing-prefix"
	case ErrRecordConflict:
		return e.Kind == "record-conflict"
	}
	return false
}

// summarizeXRefs formats up to 10 XRefs for display in an error.
func summarizeXRefs(xrefs []string) string {
	const limit = 10
	if len(xrefs) <= limit {
		return strings.Join(xrefs, ", ")
	}
	return strings.Join(xrefs[:limit], ", ") + fmt.Sprintf(" (and %d more)", len(xrefs)-limit)
}

// checkHeaderCompat returns an error if doc1 and doc2 have
// incompatible Version or Encoding fields. Empty values are treated as
// "unknown" and never conflict. ignoreEncoding skips the Encoding check.
//
// Requiring one Version is also what lets Combine copy raw Tag values as they
// are: 5.5/5.5.1 and 7.0 escape "@" in text differently, so a value carried
// across versions would need re-escaping, as the converter does (issue #773).
// A decoded document always has a Version; only a hand-built one can be empty.
func checkHeaderCompat(h1, h2 *gedcom.Header, ignoreEncoding bool) error {
	if h1 == nil || h2 == nil {
		return nil
	}
	if h1.Version != "" && h2.Version != "" && h1.Version != h2.Version {
		return &CombineError{
			Kind: "version",
			Doc1: string(h1.Version),
			Doc2: string(h2.Version),
		}
	}
	if !ignoreEncoding && h1.Encoding != "" && h2.Encoding != "" && h1.Encoding != h2.Encoding {
		return &CombineError{
			Kind: "encoding",
			Doc1: string(h1.Encoding),
			Doc2: string(h2.Encoding),
		}
	}
	return nil
}

// findCollisions returns the sorted list of XRefs present in both
// doc1 and doc2.
func findCollisions(ctx context.Context, doc1, doc2 *gedcom.Document) []string {
	set1 := make(map[string]bool)
	for _, r := range doc1.Records {
		// Stops early, with a partial answer, once ctx is done; Combine
		// checks ctx before using it.
		if ctxcheck.Err(ctx) != nil {
			return nil
		}
		if r != nil && r.XRef != "" {
			set1[r.XRef] = true
		}
	}
	var collisions []string
	for _, r := range doc2.Records {
		if ctxcheck.Err(ctx) != nil {
			return nil
		}
		if r == nil || r.XRef == "" {
			continue
		}
		if set1[r.XRef] {
			collisions = append(collisions, r.XRef)
		}
	}
	return collisions
}

// applyStrategy resolves collisions per opts.CollisionStrategy and
// returns the remapped doc2 plus the full transform mapping (including
// no-op entries — caller filters).
//
// For PrefixDoc2 and RenumberDoc2 a collision is also an XRef doc2 points at
// but does not define (a dangling pointer) when doc1 defines it: renamed with
// doc2's colliding records, the pointer stays dangling instead of resolving to
// doc1's record. So is a doc2 record whose XRef is one of doc1Dangling, the
// XRefs doc1 points at but does not define: renamed, it leaves doc1's pointer
// dangling. ErrorOnCollision compares records only.
func applyStrategy(doc1, doc2 *gedcom.Document, doc1Dangling, collisions []string, opts CombineOptions) (*gedcom.Document, map[string]string, error) {
	switch opts.CollisionStrategy {
	case ErrorOnCollision:
		if len(collisions) > 0 {
			return nil, nil, &CombineError{Kind: "collision", Colliding: collisions}
		}
		// No remap needed; just clone doc2 so the caller can safely
		// concatenate without aliasing the input.
		out, err := cloneDoc(opts.Context, doc2)
		return out, nil, err

	case PrefixDoc2:
		collisions = append(collisions, definedIn(doc2, doc1Dangling)...)
		return applyPrefixStrategy(opts.Context, doc1, doc2, collisions, opts.Prefix, false)

	case PrefixAllDoc2:
		return applyPrefixStrategy(opts.Context, doc1, doc2, collisions, opts.Prefix, true)

	case RenumberDoc2:
		dangling, err := danglingPointers(opts.Context, doc2)
		if err != nil {
			return nil, nil, err
		}
		collisions = append(collisions, definedIn(doc1, dangling)...)
		collisions = append(collisions, definedIn(doc2, doc1Dangling)...)
		transform := renumberTransform(doc1, doc2, collisions, slices.Concat(dangling, doc1Dangling))
		out, mapping, err := remapXRefs(opts.Context, doc2, transform, dangling)
		if err != nil {
			return nil, nil, err
		}
		// Defensive: renumber arithmetic seeds counters above both
		// doc1's and doc2's existing numeric XRefs, so a fresh
		// collision should be impossible. Verify anyway — if a future
		// edit to renumberTransform introduces an off-by-one, this
		// check surfaces it instead of letting silent referential
		// corruption into the combined document.
		newCollisions := postRemapCollisions(doc1, out)
		newCollisions = append(newCollisions, danglingCollisions(doc1, dangling, mapping)...)
		if len(newCollisions) > 0 {
			return nil, nil, &CombineError{Kind: "renumber-collision", Colliding: newCollisions}
		}
		return out, mapping, nil
	}
	return nil, nil, errmark.Mark(ErrInvalidOptions, fmt.Errorf("merge: unknown CollisionStrategy %d", opts.CollisionStrategy))
}

// applyPrefixStrategy implements the PrefixDoc2 and PrefixAllDoc2
// paths: validate the prefix, remap only colliding XRefs (every XRef
// when all is set), then verify the result doesn't collide with doc1
// (e.g. doc1 already had the prefixed name, or shares a non-pointer
// XRef that cannot be renamed).
//
// The XRefs doc2 points at but does not define are prefixed as well: every
// one when all is set, the ones doc1 defines otherwise. Left bare, such a
// dangling pointer would resolve to the doc1 record of the same XRef once the
// documents are combined.
func applyPrefixStrategy(ctx context.Context, doc1, doc2 *gedcom.Document, collisions []string, prefix string, all bool) (*gedcom.Document, map[string]string, error) {
	if prefix == "" {
		return nil, nil, &CombineError{Kind: "missing-prefix"}
	}
	dangling, err := danglingPointers(ctx, doc2)
	if err != nil {
		return nil, nil, err
	}
	collisionSet := make(map[string]bool, len(collisions))
	for _, c := range collisions {
		collisionSet[c] = true
	}
	for _, c := range definedIn(doc1, dangling) {
		collisionSet[c] = true
	}
	transform := prefixTransform(prefix, collisionSet, all)
	out, mapping, err := remapXRefs(ctx, doc2, transform, dangling)
	if err != nil {
		return nil, nil, err
	}
	newCollisions := postRemapCollisions(doc1, out)
	newCollisions = append(newCollisions, danglingCollisions(doc1, dangling, mapping)...)
	if len(newCollisions) > 0 {
		return nil, nil, &CombineError{Kind: "prefix-collision", Colliding: newCollisions}
	}
	return out, mapping, nil
}

// definedIn returns, in order, the XRefs of xrefs that a record of doc
// carries.
func definedIn(doc *gedcom.Document, xrefs []string) []string {
	defined := recordXRefs(doc)
	var out []string
	for _, x := range xrefs {
		if defined[x] {
			out = append(out, x)
		}
	}
	return out
}

// danglingCollisions returns the XRefs the dangling pointers of doc2 were
// mapped to that doc1 defines: a renamed dangling pointer must not land on a
// doc1 record either.
func danglingCollisions(doc1 *gedcom.Document, dangling []string, mapping map[string]string) []string {
	defined := recordXRefs(doc1)
	var out []string
	for _, old := range dangling {
		if defined[mapping[old]] {
			out = append(out, mapping[old])
		}
	}
	return out
}

// danglingPointers returns, sorted, the XRefs that doc's records and header
// point at and no record of doc defines. Pointers are found as
// gedcom.VisitForVersion finds them under the version doc declares. It checks
// ctx before each record, failing as cancelled does once ctx is done.
func danglingPointers(ctx context.Context, doc *gedcom.Document) ([]string, error) {
	defined := recordXRefs(doc)
	var version gedcom.Version
	if doc.Header != nil {
		version = doc.Header.DeclaredVersion
	}
	seen := make(map[string]bool)
	var dangling []string
	visit := func(xref string) {
		if !defined[xref] && !seen[xref] {
			seen[xref] = true
			dangling = append(dangling, xref)
		}
	}
	for _, r := range doc.Records {
		if err := cancelled(ctx); err != nil {
			return nil, err
		}
		gedcom.VisitForVersion(r, version, visit)
	}
	if h := doc.Header; h != nil {
		// The header is not a record; wrapping its pointer-bearing values
		// in one classifies them by the same rule as every record's.
		tags := make([]*gedcom.Tag, 0, len(h.Tags)+1)
		tags = append(tags, &gedcom.Tag{Value: h.Submitter})
		tags = append(tags, h.Tags...)
		gedcom.VisitForVersion(&gedcom.Record{Tags: tags}, version, visit)
	}
	slices.Sort(dangling)
	return dangling, nil
}

// recordXRefs returns the set of non-empty XRefs doc's records carry.
func recordXRefs(doc *gedcom.Document) map[string]bool {
	set := make(map[string]bool, len(doc.Records))
	for _, r := range doc.Records {
		if r != nil && r.XRef != "" {
			set[r.XRef] = true
		}
	}
	return set
}

// postRemapCollisions returns any XRefs in remapped that now collide
// with doc1's XRefs. Used by PrefixDoc2 and PrefixAllDoc2 to detect e.g. doc1 having
// @z_I1@ already when doc2's @I1@ gets prefixed with "z_".
func postRemapCollisions(doc1, remapped *gedcom.Document) []string {
	set1 := make(map[string]bool)
	for _, r := range doc1.Records {
		if r != nil && r.XRef != "" {
			set1[r.XRef] = true
		}
	}
	var collisions []string
	for _, r := range remapped.Records {
		if r == nil || r.XRef == "" {
			continue
		}
		if set1[r.XRef] {
			collisions = append(collisions, r.XRef)
		}
	}
	return collisions
}

// prefixTransform returns a transform that applies prefix only to
// XRefs present in the collisions set. Non-colliding XRefs are
// returned unchanged, unless all is set: then every XRef is prefixed.
//
// Input is shaped like "@I1@"; output is "@<prefix>I1@" so the
// pointer shape is preserved.
func prefixTransform(prefix string, collisions map[string]bool, all bool) func(string) string {
	return func(old string) string {
		if !all && !collisions[old] {
			return old
		}
		return "@" + prefix + old[1:]
	}
}

// renumberTransform builds a transform that renumbers colliding XRefs
// using the next free per-type sequential number above doc1's highest
// numeric XRef for that record type. Non-colliding XRefs in doc2 are
// returned unchanged.
//
// Record-type letter prefixes follow GEDCOM convention:
//
//	I  → Individual
//	F  → Family
//	S  → Source
//	R  → Repository
//	N  → Note
//	M  → Media object
//	U  → Submitter  (GEDCOM 5.5/5.5.1 commonly write @SUBM1@; we use the first letter)
//	SNOTE → Shared note (GEDCOM 7.0)
//
// For each colliding record we look up its RecordType in doc2 and
// pick the next sequential number for that letter, starting at
// max(doc1ID, doc2ID) + 1 to avoid producing another collision. The numeric
// XRefs in dangling, which doc1 or doc2 points at without defining, seed the
// counters too, so a renumbered record never takes the name of a dangling
// pointer.
func renumberTransform(doc1, doc2 *gedcom.Document, collisions, dangling []string) func(string) string {
	// Map RecordType → letter prefix used in XRef bodies.
	typePrefix := map[gedcom.RecordType]string{
		gedcom.RecordTypeIndividual: "I",
		gedcom.RecordTypeFamily:     "F",
		gedcom.RecordTypeSource:     "S",
		gedcom.RecordTypeRepository: "R",
		gedcom.RecordTypeNote:       "N",
		gedcom.RecordTypeMedia:      "M",
		gedcom.RecordTypeSubmitter:  "U",
		gedcom.RecordTypeSharedNote: "SNOTE",
	}

	// counters[prefix] holds the next free numeric suffix for that
	// prefix. Seed from doc1 AND doc2's existing numeric XRefs so we
	// never collide with anything already present.
	counters := make(map[string]int)
	seed := func(xref string) {
		p, n, ok := extractIDNumber(xref)
		if ok && n >= counters[p] {
			counters[p] = n + 1
		}
	}
	seedCounters := func(d *gedcom.Document) {
		for _, r := range d.Records {
			if r != nil && r.XRef != "" {
				seed(r.XRef)
			}
		}
	}
	seedCounters(doc1)
	seedCounters(doc2)
	for _, x := range dangling {
		seed(x)
	}

	// Build a record-type lookup keyed by doc2 XRef so the transform
	// closure can pick the right prefix per colliding XRef.
	doc2Type := make(map[string]gedcom.RecordType, len(doc2.Records))
	for _, r := range doc2.Records {
		if r == nil || r.XRef == "" {
			continue
		}
		doc2Type[r.XRef] = r.Type
	}

	collisionSet := make(map[string]bool, len(collisions))
	for _, c := range collisions {
		collisionSet[c] = true
	}

	// Pre-compute the new XRef for every colliding record so the
	// transform closure is cheap and deterministic.
	resolved := make(map[string]string, len(collisions))
	for _, old := range collisions {
		typ := doc2Type[old]
		prefix, ok := typePrefix[typ]
		if !ok {
			// Unknown record type — fall back to extracting the
			// existing XRef's letter prefix, or "X" if that fails.
			if p, _, ok := extractIDNumber(old); ok {
				prefix = p
			} else {
				prefix = "X"
			}
		}
		n := counters[prefix]
		counters[prefix] = n + 1
		resolved[old] = "@" + prefix + strconv.Itoa(n) + "@"
	}

	return func(old string) string {
		if !collisionSet[old] {
			return old
		}
		return resolved[old]
	}
}

// extractIDNumber parses "@I5@" into ("I", 5, true). Returns ok=false
// for XRefs that don't fit the letter-prefix-then-digits shape (e.g.
// "@MYID@", "@SUBM_A@").
func extractIDNumber(xref string) (prefix string, num int, ok bool) {
	if len(xref) < 3 || xref[0] != '@' || xref[len(xref)-1] != '@' {
		return "", 0, false
	}
	body := xref[1 : len(xref)-1]
	// Find the first digit.
	split := -1
	for i, c := range body {
		if c >= '0' && c <= '9' {
			split = i
			break
		}
	}
	if split <= 0 {
		return "", 0, false
	}
	prefix = body[:split]
	digits := body[split:]
	// Body must be letters-then-digits with nothing else after.
	for _, c := range digits {
		if c < '0' || c > '9' {
			return "", 0, false
		}
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		return "", 0, false
	}
	return prefix, n, true
}

// mergeHeaders combines two headers preferring h1's values for scalar
// fields. Non-empty h2 values that differ from h1 are recorded as
// HeaderConflict entries.
//
// h1 is expected to already be a fresh clone (Combine clones doc1
// via doc1.Clone() before calling). h2 is the (already-remapped) doc2
// header — its Submitter has already been rewritten if needed.
//
// Header.Tags: doc1's are kept, and doc2's are appended only where they
// cannot collide. A GEDCOM header has no repeatable substructures -- SOUR,
// DEST, DATE, SUBM, FILE, COPR, GEDC, CHAR and the rest are all {0:1} or
// {1:1} -- so appending doc2's wholesale produced a HEAD declaring two of
// each, which is not a valid header in any version. Vendor extensions
// (underscore-prefixed) are still carried from both documents: those are
// outside the grammar, so the original "preserve any custom tags" intent
// holds for exactly the tags it can hold for.
//
// Each dropped structure is reported as a HeaderConflict, matching how the
// scalar fields already report a doc2 value discarded in favour of doc1.
// Concatenation was harmless while the encoder rebuilt HEAD from scalar
// fields and ignored these tags; it writes them now.
func mergeHeaders(h1, h2 *gedcom.Header) (*gedcom.Header, []HeaderConflict) {
	if h1 == nil && h2 == nil {
		return nil, nil
	}
	if h1 == nil {
		// Take h2 wholesale. Caller already cloned the input docs.
		return h2.Clone(), nil
	}
	if h2 == nil {
		return h1.Clone(), nil
	}

	out := h1.Clone()
	conflicts := mergeScalarHeaderFields(out, h1, h2, false)

	// Date: prefer h1's. If h1 has no Date and h2 has one, adopt h2's
	// silently. No typed "Date" conflict is recorded, because transmission
	// dates will essentially always differ and it would be noise; a doc2
	// "1 DATE" structure dropped from the raw Tags below is still reported,
	// as "Tags.DATE", like any other colliding header structure.
	if h1.Date == "" && h2.Date != "" {
		out.Date = h2.Date
	}

	// Submitter: doc1 wins if set; otherwise doc2's (already-remapped)
	// submitter is adopted. We do NOT report a conflict here because
	// recording every dropped doc2 submitter would create noise.
	if h1.Submitter == "" && h2.Submitter != "" {
		out.Submitter = h2.Submitter
	}

	// Tags: h1's clone already has the doc1 tags; append the doc2 tags that
	// do not collide with them.
	//
	// A typed Submitter occupies the SUBM slot even when doc1 carries no raw
	// tag for it. Without that, a hand-built doc1 (typed field set, Tags
	// empty) merged with a decoded doc2 appends doc2's "1 SUBM" unopposed --
	// and because the encoder writes a header from Tags whenever they are
	// non-empty, the encoded file would name doc2's submitter while
	// out.Submitter still named doc1's. The doc1-wins rule would invert on
	// the way to disk, with no conflict reported.
	//
	// Date is the same case: a typed doc1 Date must keep doc2's "1 DATE" out,
	// or the encoded header would carry doc2's date under doc1's field.
	occupied := make(map[string]bool)
	if h1.Submitter != "" {
		occupied["SUBM"] = true
	}
	if h1.Date != "" {
		occupied["DATE"] = true
	}
	// PlaceForm is the third: the encoder writes a hand-built header's
	// PlaceForm as PLAC.FORM (#875), so a typed doc1 form must keep doc2's
	// "1 PLAC" out, or the file would state doc2's default place form for
	// doc1's places.
	if hasPlaceForm(h1) {
		occupied["PLAC"] = true
	}
	mergeHeaderStructureViews(out, h1, h2, occupied)
	tagConflicts := appendNonCollidingHeaderTags(out, h2, occupied)
	conflicts = append(conflicts, tagConflicts...)

	// Keeping doc2's DATE out is only half of doc1 winning: once out.Tags is
	// non-empty the encoder writes the header from Tags alone, so a date that
	// lives only in doc1's typed field would vanish from the file. Give it a
	// raw line of its own so the encoded header says what out.Date says.
	if h1.Date != "" && !hasLevel1HeaderTag(h1.Tags, "DATE") && len(out.Tags) > 0 {
		insertHeaderDateTag(out, h1.Date)
	}

	mergeTypedPlaceForm(out, h1, h2)

	return out, conflicts
}

// keepFirstHeader returns doc1's header alone, for
// CombineOptions.KeepFirstHeader: a clone of h1 that takes nothing of h2's
// but an empty Version or DeclaredVersion (see mergeScalarHeaderFields), and
// a conflict for each level-1 structure of h2's Tags and each typed value of
// h2's that differs from h1's. h1 nil counts as an empty header, and h2 nil
// as nothing to drop.
func keepFirstHeader(h1, h2 *gedcom.Header) (*gedcom.Header, []HeaderConflict) {
	if h2 == nil {
		return h1.Clone(), nil
	}
	if h1 == nil {
		h1 = &gedcom.Header{}
	}
	out := h1.Clone()
	conflicts := mergeScalarHeaderFields(out, h1, h2, true)
	for _, f := range []struct{ name, v1, v2 string }{
		{"Date", h1.Date, h2.Date},
		{"Submitter", h1.Submitter, h2.Submitter},
		{"PlaceForm", h1.PlaceForm, h2.PlaceForm},
	} {
		if f.v2 != "" && f.v1 != f.v2 {
			conflicts = append(conflicts, HeaderConflict{Field: f.name, Doc1: f.v1, Doc2: f.v2})
		}
	}
	conflicts = append(conflicts, droppedHeaderViews(h1, h2)...)
	for _, t := range h2.Tags {
		if t == nil || t.Level != 1 {
			continue
		}
		kept := ""
		if hasLevel1HeaderTag(h1.Tags, t.Tag) {
			kept = "kept"
		}
		conflicts = append(conflicts, HeaderConflict{
			Field: "Tags." + t.Tag,
			Doc1:  kept,
			Doc2:  "dropped (KeepFirstHeader keeps doc1's header alone)",
		})
	}
	return out, conflicts
}

// droppedHeaderViews returns a conflict for each typed view of a doc2 header
// substructure (SourceVersion, SourceName, SourceCorporation, SourceData,
// Destination, Time) that differs from h1's while h2's Tags have no level-1
// structure to hold it, as in a header built in code. A view whose structure
// h2's Tags carry is reported with that structure, as "Tags.<TAG>".
func droppedHeaderViews(h1, h2 *gedcom.Header) []HeaderConflict {
	var conflicts []HeaderConflict
	add := func(holder, field, v1, v2 string, differs bool) {
		if differs && !hasLevel1HeaderTag(h2.Tags, holder) {
			conflicts = append(conflicts, HeaderConflict{Field: field, Doc1: v1, Doc2: v2})
		}
	}
	for _, f := range []struct{ holder, name, v1, v2 string }{
		{"SOUR", "SourceVersion", h1.SourceVersion, h2.SourceVersion},
		{"SOUR", "SourceName", h1.SourceName, h2.SourceName},
		{"DEST", "Destination", h1.Destination, h2.Destination},
		{"DATE", "Time", h1.Time, h2.Time},
	} {
		add(f.holder, f.name, f.v1, f.v2, f.v2 != "" && f.v1 != f.v2)
	}
	if c2 := h2.SourceCorporation; c2 != nil {
		v1 := ""
		if h1.SourceCorporation != nil {
			v1 = h1.SourceCorporation.Name
		}
		add("SOUR", "SourceCorporation", v1, c2.Name, !reflect.DeepEqual(h1.SourceCorporation, c2))
	}
	if d2 := h2.SourceData; d2 != nil {
		v1 := ""
		if h1.SourceData != nil {
			v1 = h1.SourceData.Name
		}
		add("SOUR", "SourceData", v1, d2.Name, !reflect.DeepEqual(h1.SourceData, d2))
	}
	return conflicts
}

// mergeTypedPlaceForm settles a default place form that lives only in a typed
// PlaceForm field, once the raw tags are merged.
func mergeTypedPlaceForm(out, h1, h2 *gedcom.Header) {
	// A hand-built doc2 states its default place form in the typed field
	// alone, so there is no raw PLAC for mergeHeaderStructureViews to follow.
	// Promote it when doc1 states no form of either kind.
	if !hasPlaceForm(h1) && !hasLevel1HeaderTag(h1.Tags, "PLAC") &&
		hasPlaceForm(h2) && !hasLevel1HeaderTag(h2.Tags, "PLAC") {
		out.PlaceForm = h2.PlaceForm
	}

	// As with DATE, a form that lives only in the typed field needs a raw
	// structure once out.Tags is non-empty, or the encoded header would drop it.
	if hasPlaceForm(out) && !hasLevel1HeaderTag(out.Tags, "PLAC") && len(out.Tags) > 0 {
		insertHeaderPlaceFormTags(out)
	}
}

// hasPlaceForm reports whether h states a default place form. A form that is
// empty after trimming is no form, as it is to the encoder and to
// gedcom.PlaceDetail.Parts.
func hasPlaceForm(h *gedcom.Header) bool {
	return strings.TrimSpace(h.PlaceForm) != ""
}

// insertHeaderPlaceFormTags inserts a "1 PLAC" / "2 FORM" pair for
// out.PlaceForm into out.Tags where the header grammar puts it: before NOTE,
// the only structure that follows PLAC in 5.5, 5.5.1 and 7.0, or last when
// there is no NOTE. Tags hold the wire form, so the value is escaped for the
// header's version.
func insertHeaderPlaceFormTags(out *gedcom.Header) {
	at := len(out.Tags)
	for i, t := range out.Tags {
		if t != nil && t.Level == 1 && t.Tag == "NOTE" {
			at = i
			break
		}
	}
	out.Tags = slices.Insert(out.Tags, at,
		&gedcom.Tag{Level: 1, Tag: "PLAC"},
		&gedcom.Tag{Level: 2, Tag: "FORM", Value: atsign.Escape(out.PlaceForm, out.Version)})
}

// mergeHeaderStructureViews merges the typed read views of header
// substructures (SourceVersion, SourceName, SourceCorporation, SourceData,
// Destination, Time, PlaceForm) into out, a clone of h1. Each view follows the level-1
// structure that holds it, because appendNonCollidingHeaderTags moves a doc2
// structure into out.Tags whole or not at all: when doc2's structure is the
// one out will carry, its views replace h1's -- even views a hand-built h1
// set without a raw structure, since Tags governs encoding -- so a view never
// describes a structure other than the one the encoded header holds. A typed
// h1 Date or PlaceForm is the exception: the encoder writes both from the
// field on a hand-built header, so each occupies its structure. No
// conflict is recorded here: when both documents carry the structure,
// dropping doc2's is already reported as "Tags.<tag>". occupied is the set
// passed to appendNonCollidingHeaderTags, computed before it runs.
func mergeHeaderStructureViews(out, h1, h2 *gedcom.Header, occupied map[string]bool) {
	adopts := func(tag string) bool {
		return !occupied[tag] && !hasLevel1HeaderTag(h1.Tags, tag) && hasLevel1HeaderTag(h2.Tags, tag)
	}
	if adopts("SOUR") {
		out.SourceVersion = h2.SourceVersion
		out.SourceName = h2.SourceName
		out.SourceCorporation = h2.SourceCorporation.Clone()
		out.SourceData = h2.SourceData.Clone()
	}
	if adopts("DEST") {
		out.Destination = h2.Destination
	}
	if adopts("DATE") {
		out.Time = h2.Time
	}
	if adopts("PLAC") {
		out.PlaceForm = h2.PlaceForm
	}
}

// hasLevel1HeaderTag reports whether tags carries a level-1 structure named name.
func hasLevel1HeaderTag(tags []*gedcom.Tag, name string) bool {
	for _, t := range tags {
		if t != nil && t.Level == 1 && t.Tag == name {
			return true
		}
	}
	return false
}

// insertHeaderDateTag inserts a "1 DATE value" structure into out.Tags at the
// position the header grammar gives it: after SOUR/DEST (and, in 7.0, after
// GEDC/SCHMA, which open the header), before the first structure the grammar
// places after DATE. With none of those present it goes last. Inserting only
// in front of a level-1 tag keeps every existing subtree intact.
func insertHeaderDateTag(out *gedcom.Header, value string) {
	after := map[string]bool{
		"SUBM": true, "SUBN": true, "FILE": true, "COPR": true,
		"CHAR": true, "LANG": true, "PLAC": true, "NOTE": true,
	}
	// 5.5/5.5.1 declare GEDC late, after DATE; 7.0 puts it first.
	if out.Version != gedcom.Version70 {
		after["GEDC"] = true
	}

	at := len(out.Tags)
	for i, t := range out.Tags {
		if t != nil && t.Level == 1 && after[t.Tag] {
			at = i
			break
		}
	}

	tag := &gedcom.Tag{Level: 1, Tag: "DATE", Value: value}
	out.Tags = append(out.Tags, nil)
	copy(out.Tags[at+1:], out.Tags[at:])
	out.Tags[at] = tag
}

// appendNonCollidingHeaderTags appends h2's header structures to out, skipping
// any whose level-1 tag out already carries, and returns a conflict for each
// one dropped.
//
// A skipped structure takes its whole subtree with it: Header.Tags is a flat,
// level-encoded list, so dropping a parent and keeping its children would
// re-parent them under whatever structure precedes them in the output.
//
// occupied names level-1 structures out already carries in a typed field
// rather than a raw tag, so a document assembled in memory defends its header
// against doc2's tags the same way a decoded one does.
func appendNonCollidingHeaderTags(out, h2 *gedcom.Header, occupied map[string]bool) []HeaderConflict {
	present := make(map[string]bool, len(occupied))
	for tag := range occupied {
		present[tag] = true
	}
	for _, t := range out.Tags {
		if t != nil && t.Level == 1 {
			present[t.Tag] = true
		}
	}

	var conflicts []HeaderConflict
	skipping := false

	for _, t := range h2.Tags {
		if t == nil {
			continue
		}

		if t.Level <= 1 {
			// A vendor extension is outside the grammar that makes these
			// structures singular, so both documents' copies are kept.
			collides := t.Level == 1 && present[t.Tag] && !strings.HasPrefix(t.Tag, "_")
			skipping = collides
			if collides {
				conflicts = append(conflicts, HeaderConflict{
					Field: "Tags." + t.Tag,
					Doc1:  "kept",
					Doc2:  "dropped (header structure may appear only once)",
				})
			}
		}

		if skipping {
			continue
		}

		if t.Level == 1 {
			present[t.Tag] = true
		}
		out.Tags = append(out.Tags, t.Clone())
	}

	return conflicts
}

// mergeScalarHeaderFields applies h1-wins-promote-h2 logic to the
// scalar string fields on Header. It writes promoted values into out
// (which is expected to be a clone of h1) and returns the list of
// recorded conflicts. Extracted from mergeHeaders to keep cyclomatic
// complexity manageable.
//
// keepFirst (CombineOptions.KeepFirstHeader) promotes only Version and
// DeclaredVersion; any other non-empty h2 value that differs from h1's,
// empty or not, is recorded as a conflict.
func mergeScalarHeaderFields(out, h1, h2 *gedcom.Header, keepFirst bool) []HeaderConflict {
	var conflicts []HeaderConflict

	// Each entry knows its name, the two string values to compare,
	// and a setter that promotes h2's typed value into out when h1
	// is empty. The setter is closure-bound so the typed Version /
	// Encoding aliases survive without a string switch.
	fields := []struct {
		name string
		v1   string
		v2   string
		set  func()
		// version marks the fields keepFirst still promotes.
		version bool
	}{
		{"Version", string(h1.Version), string(h2.Version), func() { out.Version = h2.Version }, true},
		// DeclaredVersion selects the pointer grammar (Document.IsPointerXRef).
		// Promoting doc2's when doc1 declares none keeps doc2's spaced
		// 5.5/5.5.1 pointers recognized in the combined document (#591);
		// checkHeaderCompat has already required the two Versions to agree.
		// It is promoted only when doc1 has no raw "1 GEDC": otherwise doc1's
		// GEDC (with an unrecognized or missing VERS) wins in Tags, doc2's is
		// dropped, and the field would claim a version the encoded header
		// does not declare.
		{"DeclaredVersion", string(h1.DeclaredVersion), string(h2.DeclaredVersion), func() {
			if !hasLevel1HeaderTag(h1.Tags, "GEDC") {
				out.DeclaredVersion = h2.DeclaredVersion
			}
		}, true},
		{"Encoding", string(h1.Encoding), string(h2.Encoding), func() { out.Encoding = h2.Encoding }, false},
		{"SourceSystem", h1.SourceSystem, h2.SourceSystem, func() { out.SourceSystem = h2.SourceSystem }, false},
		{"Language", h1.Language, h2.Language, func() { out.Language = h2.Language }, false},
		{"Copyright", h1.Copyright, h2.Copyright, func() { out.Copyright = h2.Copyright }, false},
		{"AncestryTreeID", h1.AncestryTreeID, h2.AncestryTreeID, func() { out.AncestryTreeID = h2.AncestryTreeID }, false},
	}
	// SourceSystem and AncestryTreeID are read from SOUR. When doc1 has a
	// raw SOUR, it is the one the combined Tags carry, so its values stand
	// even when empty, and doc2's differing one is a conflict.
	sourceHeld := hasLevel1HeaderTag(h1.Tags, "SOUR")
	for _, f := range fields {
		held := sourceHeld && (f.name == "SourceSystem" || f.name == "AncestryTreeID")
		// If h1 is empty and h2 is non-empty, promote h2's value
		// silently — there's no real conflict.
		if f.v1 == "" && f.v2 != "" && (!keepFirst || f.version) && !held {
			f.set()
			continue
		}
		if f.v2 != "" && f.v1 != f.v2 {
			conflicts = append(conflicts, HeaderConflict{
				Field: f.name,
				Doc1:  f.v1,
				Doc2:  f.v2,
			})
		}
	}
	return conflicts
}

// cloneSchema returns a deep copy of a SchemaDefinition.
func cloneSchema(s *gedcom.SchemaDefinition) *gedcom.SchemaDefinition {
	if s == nil {
		return nil
	}
	out := &gedcom.SchemaDefinition{}
	if s.TagMappings != nil {
		out.TagMappings = make(map[string]string, len(s.TagMappings))
		for k, v := range s.TagMappings {
			out.TagMappings[k] = v
		}
	}
	return out
}

// schemasEqual reports whether two SchemaDefinitions have the same
// tag mappings.
func schemasEqual(a, b *gedcom.SchemaDefinition) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if len(a.TagMappings) != len(b.TagMappings) {
		return false
	}
	for k, v := range a.TagMappings {
		if b.TagMappings[k] != v {
			return false
		}
	}
	return true
}

// describeSchema returns a short string describing a schema for
// reporting in HeaderConflict.
func describeSchema(s *gedcom.SchemaDefinition) string {
	if s == nil || len(s.TagMappings) == 0 {
		return ""
	}
	return fmt.Sprintf("%d tag mapping(s)", len(s.TagMappings))
}

// cancelled returns ctx's error, wrapped, once ctx is done, and nil otherwise
// or when ctx is nil.
func cancelled(ctx context.Context) error {
	if err := ctxcheck.Err(ctx); err != nil {
		return fmt.Errorf("merge: cancelled: %w", err)
	}
	return nil
}

// cloneDoc is doc.Clone() checking ctx before each record, failing as
// cancelled does once ctx is done.
func cloneDoc(ctx context.Context, doc *gedcom.Document) (*gedcom.Document, error) {
	out, err := ctxcheck.Clone(ctx, doc)
	if err != nil {
		return nil, cancelled(ctx)
	}
	return out, nil
}
