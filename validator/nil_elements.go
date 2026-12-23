// nil_elements.go reports the nils a hand-built document can hold, which the
// rest of the library skips silently (docs/decisions/0007-error-transparency.md).
//
// A decoded document never holds a nil. One built in code can: a lookup that
// returned nil, an append of a function result that was nil. The encoder skips
// such an element and writes a clean file with one fewer name, event or citation
// than the caller thinks they wrote, so a nil almost always means a bug in the
// code that built the document. This rule is where that bug becomes visible.
//
// The walk is reflective rather than a hand-written list of fields like
// gedcom/xrefwalk.go. Entities carry over a hundred slice-of-pointer fields,
// nested several levels deep; a second hand-kept list of them would drift as
// entities gain fields, and a field it missed would hide exactly the nil this
// rule exists to report. Reflection reaches every exported field of every
// type, today's and tomorrow's.
//
// The walk visits every value of a document, so its per-value cost is what a
// large file pays (#846). It allocates nothing until it finds a nil: the path
// is a stack of steps rendered only by report, and each struct type's fields
// are planned once per walk. The plan leaves out what the types alone show
// can never hold a nil element, so a value such as a Tag, which has no slice
// and no interface below it, is nil-checked and not entered.
//
// The same walk reports an index-aligned holder of extension subtags that has
// fallen out of step with the slice it is aligned with: one longer than its
// slice, SourceCitationData.TextTags and SourceCitation.TextTags as
// CodeUnpairedTextTags (#1106, #1112) and every
// other, such as RefNumberTags, as CodeUnpairedTags (#1111). It is a
// construction bug of the same kind, the encoder drops the extra entries as
// silently, and the walk already reaches every holder.

package validator

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// validateNilElements reports each nil a document holds where an element is
// expected, as CodeNilElement with Details["field"] naming the path to it:
//
//   - a nil *Record in Document.Records ("Records[7]");
//   - a Record.Entity holding a typed nil pointer ("Entity");
//   - a nil element in any slice of a record, its entity or the header, at any
//     depth ("Tags[3]", "Events[2].SourceCitations[1]", "Header.Tags[0]").
//
// RecordXRef is the record holding the nil. A record with no XRef, or with an
// XRef another record shares, is also named by its index, so the path still
// locates it ("Records[4].Names[0]").
//
// A nil pointer that is not a slice element -- an unset optional field such as
// Event.ParsedDate, a nil Header, a Record with no Entity at all -- is not
// reported: it is how a document says "absent", not a lost element.
//
// The walk also reports each index-aligned holder of extension subtags longer
// than the slice it is aligned with: a SourceCitationData's or a
// SourceCitation's TextTags longer than its Text as CodeUnpairedTextTags, and
// any other holder (RefNumberTags
// longer than RefNumbers, and so on) as CodeUnpairedTags.
func validateNilElements(ctx context.Context, doc *gedcom.Document) []Issue {
	w := &nilWalker{}
	xrefCount := make(map[string]int, len(doc.Records))
	for _, record := range doc.Records {
		if record != nil && record.XRef != "" {
			xrefCount[record.XRef]++
		}
	}
	if doc.Header != nil {
		w.walkHeader(doc.Header)
	}
	for i, record := range doc.Records {
		// Stops early, with the issues found so far, once ctx is done.
		if ctx.Err() != nil {
			break
		}
		w.walkRecord(i, record, record != nil && record.XRef != "" && xrefCount[record.XRef] == 1)
	}
	return w.issues
}

// walkHeader walks h, naming its path from "Header".
func (w *nilWalker) walkHeader(h *gedcom.Header) {
	w.xref = ""
	w.steps = append(w.steps[:0], nilStep{name: "Header"})
	w.walk(reflect.ValueOf(h).Elem())
}

// walkRecord walks record, the i-th of a document's Records. A record named
// by an XRef no other record shares (uniqueXRef) is reached by it; any other
// by its index, so the path still locates it.
func (w *nilWalker) walkRecord(i int, record *gedcom.Record, uniqueXRef bool) {
	w.xref = ""
	w.steps = append(w.steps[:0], nilStep{name: "Records"}, nilStep{index: i, isIndex: true})
	if record == nil {
		w.report()
		return
	}
	w.xref = record.XRef
	if uniqueXRef {
		w.steps = w.steps[:0]
	}
	w.walk(reflect.ValueOf(record).Elem())
}

// nilStep is one step of the path to the value being walked: a field name, or
// an index into the slice or array the step before it names.
type nilStep struct {
	name    string
	index   int
	isIndex bool
}

// nilField is a struct field the walk descends into.
type nilField struct {
	index int
	name  string
}

// nilWalker collects CodeNilElement, CodeUnpairedTextTags and CodeUnpairedTags
// issues for one document.
type nilWalker struct {
	issues []Issue

	// xref is the XRef of the record being walked, or "" outside one.
	xref string

	// steps is the path from the walk's root to its current position. It is
	// rendered only when a nil is reported.
	steps []nilStep

	// fields caches, per struct type, the fields that can hold a nil element.
	fields map[reflect.Type][]nilField

	// holders caches canHoldElements per type.
	holders map[reflect.Type]bool

	// aligned caches, per struct type, its index-aligned holders.
	aligned map[reflect.Type][]alignedPair

	// onPath holds the pointers between the walk's root and its current
	// position. A hand-built value can be cyclic (a Date whose EndDate is
	// itself); without this the walk would never end.
	onPath map[uintptr]bool
}

// path renders steps as Details["field"] spells it: "Events[2].Tags[0]".
func (w *nilWalker) path() string {
	var b strings.Builder
	for _, s := range w.steps {
		switch {
		case s.isIndex:
			b.WriteByte('[')
			b.WriteString(strconv.Itoa(s.index))
			b.WriteByte(']')
		case b.Len() > 0:
			b.WriteByte('.')
			b.WriteString(s.name)
		default:
			b.WriteString(s.name)
		}
	}
	return b.String()
}

// report records the value at the walk's current position as a nil element.
func (w *nilWalker) report() {
	path := w.path()
	w.issues = append(w.issues, NewIssue(
		SeverityError,
		CodeNilElement,
		path+" is nil",
		w.xref,
	).WithDetail("field", path))
}

// walk reports every nil slice element and typed-nil interface reachable from
// v, the value at the walk's current position.
func (w *nilWalker) walk(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		w.walkPointer(v)
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		if e := v.Elem(); e.Kind() == reflect.Pointer && e.IsNil() {
			w.report()
			return
		}
		w.walk(v.Elem())
	case reflect.Struct:
		w.walkStruct(v)
	case reflect.Slice, reflect.Array:
		w.walkElements(v)
	}
}

// walkPointer walks the value a non-nil pointer points to, unless the walk is
// already inside it. A nil pointer that is not a slice element is an unset
// field, not a nil element, and is not reported.
func (w *nilWalker) walkPointer(v reflect.Value) {
	if v.IsNil() {
		return
	}
	p := v.Pointer()
	if w.onPath[p] {
		return
	}
	if w.onPath == nil {
		w.onPath = make(map[uintptr]bool)
	}
	w.onPath[p] = true
	w.walk(v.Elem())
	delete(w.onPath, p)
}

// alignedPartners maps the name of each index-aligned holder of extension
// subtags (a [][]*gedcom.Tag field) to the slice it is aligned with on the
// same struct; see "Index-aligned Tags" in the gedcom package documentation.
var alignedPartners = map[string]string{
	"TextTags":                "Text",
	"AliasTags":               "Aliases",
	"RefNumberTags":           "RefNumbers",
	"ExternalIDTags":          "ExternalIDs",
	"TransliterationTags":     "Transliterations",
	"PhoneticTags":            "Phonetic",
	"RomanizedTags":           "Romanized",
	"TranslationTags":         "Translations",
	"EventTags":               "Events",
	"EventDateTags":           "Events",
	"CallNumberTags":          "CallNumbers",
	"CallNumberMediaTypeTags": "CallNumbers",
}

// tagListsType is the type of an index-aligned holder of extension subtags.
var tagListsType = reflect.TypeOf([][]*gedcom.Tag(nil))

// alignedPair is an index-aligned holder and the slice it is aligned with,
// by field index and name.
type alignedPair struct {
	holder, partner         int
	holderName, partnerName string
}

// walkStruct walks every exported field that can hold a nil element, and
// checks each index-aligned holder against its slice.
func (w *nilWalker) walkStruct(v reflect.Value) {
	for _, pair := range w.alignedOf(v.Type()) {
		w.checkAligned(v, pair)
	}
	last := len(w.steps)
	w.steps = append(w.steps, nilStep{})
	for _, f := range w.fieldsOf(v.Type()) {
		w.steps[last].name = f.name
		w.walk(v.Field(f.index))
	}
	w.steps = w.steps[:last]
}

// alignedOf returns the index-aligned holders of struct type t that have a
// partner slice, planned once per type.
func (w *nilWalker) alignedOf(t reflect.Type) []alignedPair {
	pairs, ok := w.aligned[t]
	if ok {
		return pairs
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Type != tagListsType {
			continue
		}
		if partner, ok := t.FieldByName(alignedPartners[f.Name]); ok && partner.Type.Kind() == reflect.Slice {
			pairs = append(pairs, alignedPair{holder: i, partner: partner.Index[0], holderName: f.Name, partnerName: partner.Name})
		}
	}
	if w.aligned == nil {
		w.aligned = make(map[reflect.Type][]alignedPair)
	}
	w.aligned[t] = pairs
	return pairs
}

// checkAligned reports an index-aligned holder of struct v holding more
// entries than the slice it is aligned with. Entry i belongs to element i, so
// an entry past the end of the slice has no line to be written under, and the
// encoder drops it: an element was removed without its entry, which may also
// have moved the extension subtags of a later element onto an earlier one.
// TextTags is reported as CodeUnpairedTextTags, with the Details #1106 gave
// it, and every other holder as CodeUnpairedTags.
func (w *nilWalker) checkAligned(v reflect.Value, pair alignedPair) {
	elements := v.Field(pair.partner).Len()
	tags := v.Field(pair.holder).Len()
	if tags <= elements {
		return
	}
	w.steps = append(w.steps, nilStep{name: pair.holderName})
	path := w.path()
	w.steps = w.steps[:len(w.steps)-1]
	message := fmt.Sprintf("%s has %d entries but %s has %d; %s[i] belongs to %s[i], and entries past %s are not written",
		path, tags, pair.partnerName, elements, pair.holderName, pair.partnerName, pair.partnerName)
	if pair.holderName == "TextTags" {
		w.issues = append(w.issues, NewIssue(SeverityError, CodeUnpairedTextTags, message, w.xref).
			WithDetail("field", path).
			WithDetail("text", strconv.Itoa(elements)).
			WithDetail("textTags", strconv.Itoa(tags)))
		return
	}
	w.issues = append(w.issues, NewIssue(SeverityError, CodeUnpairedTags, message, w.xref).
		WithDetail("field", path).
		WithDetail("partner", pair.partnerName).
		WithDetail("elements", strconv.Itoa(elements)).
		WithDetail("tags", strconv.Itoa(tags)))
}

// fieldsOf returns the exported fields of struct type t that can hold a nil
// element.
func (w *nilWalker) fieldsOf(t reflect.Type) []nilField {
	fields, ok := w.fields[t]
	if ok {
		return fields
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.IsExported() && w.canHold(f.Type) {
			fields = append(fields, nilField{index: i, name: f.Name})
		}
	}
	if w.fields == nil {
		w.fields = make(map[reflect.Type][]nilField)
	}
	w.fields[t] = fields
	return fields
}

// walkElements reports each nil element of a slice or array and walks the rest.
func (w *nilWalker) walkElements(v reflect.Value) {
	elem := v.Type().Elem()
	nilable := elem.Kind() == reflect.Pointer || elem.Kind() == reflect.Interface
	descend := w.canHold(elem)
	if !nilable && !descend {
		return
	}
	last := len(w.steps)
	w.steps = append(w.steps, nilStep{isIndex: true})
	for i := 0; i < v.Len(); i++ {
		w.steps[last].index = i
		e := v.Index(i)
		if nilable && e.IsNil() {
			w.report()
			continue
		}
		if descend {
			w.walk(e)
		}
	}
	w.steps = w.steps[:last]
}

// canHold is canHoldElements, cached per type.
func (w *nilWalker) canHold(t reflect.Type) bool {
	holds, ok := w.holders[t]
	if ok {
		return holds
	}
	holds = canHoldElements(t, make(map[reflect.Type]bool))
	if w.holders == nil {
		w.holders = make(map[reflect.Type]bool)
	}
	w.holders[t] = holds
	return holds
}

// canHoldElements reports whether walking a non-nil value of type t could
// report anything: whether a nilable slice or array element, or an interface,
// is reachable from it through exported fields. A type from which none is
// reachable is not walked. seen holds the struct types already being searched,
// which is what ends the search of a type that contains itself.
func canHoldElements(t reflect.Type, seen map[reflect.Type]bool) bool {
	switch t.Kind() {
	case reflect.Interface:
		return true
	case reflect.Pointer:
		return canHoldElements(t.Elem(), seen)
	case reflect.Slice, reflect.Array:
		k := t.Elem().Kind()
		return k == reflect.Pointer || k == reflect.Interface || canHoldElements(t.Elem(), seen)
	case reflect.Struct:
		if seen[t] {
			return false
		}
		seen[t] = true
		for i := 0; i < t.NumField(); i++ {
			if f := t.Field(i); f.IsExported() && canHoldElements(f.Type, seen) {
				return true
			}
		}
	}
	return false
}
