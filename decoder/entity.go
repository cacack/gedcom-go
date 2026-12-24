package decoder

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/alignedtags"
	"github.com/cacack/gedcom-go/v3/internal/atsign"
	"github.com/cacack/gedcom-go/v3/internal/ctxcheck"
)

// tagToken returns a tag value with surrounding whitespace removed, for a typed
// field whose value is a token — an XRef pointer, a name part, an enumerated
// code — rather than prose.
//
// GEDCOM's delimiter is exactly one space and the parser keeps every space past
// it, because in a CONC continuation that space is payload (#426). In a token
// position it never is: a producer writing "1 FAMS  @F1@" means "@F1@". Left
// padded, such a value fails gedcom.IsPointerXRef, so the link is silently
// demoted to inline text and merge's XRef remap skips it — and a padded "SURN"
// disagrees with the same name part derived from the NAME line, which
// parsePersonalName already trims.
//
// Only the typed field is normalized. The raw Tag.Value keeps the original
// bytes, so byte fidelity is untouched; this is ADR-003's dual storage doing
// what it is for. Prose fields — note text, CONT/CONC continuations — must not
// use this, because there the extra space is the payload.
func tagToken(s string) string {
	return strings.TrimSpace(s)
}

// diagnosticCollector is the parse context threaded through entity
// population. It accumulates diagnostics and, because it already reaches every
// parse function, also carries the GEDCOM versions that decide what counts as
// a pointer (isPointer) and how text is unescaped (text). Its methods accept a
// nil receiver, which collects nothing and knows no version.
type diagnosticCollector struct {
	diagnostics Diagnostics

	// version is the GEDCOM version the document's header declares, or ""
	// when it declares none this package recognizes.
	version gedcom.Version

	// textVersion is the version the document is read as, Header.Version: the
	// declared version, or the one detected when it declares none. The encoder
	// escapes a decoded document's text by that version, so the decoder must
	// unescape by it too, or a decode-encode round trip rewrites "@@" in a
	// file that declares no version.
	textVersion gedcom.Version

	// discard drops diagnostics instead of accumulating them, for a decode
	// that reports none but still needs version.
	discard bool

	// budget bounds the diagnostics kept; nil keeps them all.
	budget *diagnosticBudget

	// unknownTags counts, per code and tag name, the CodeUnknownTag and
	// CodeMisplacedTag diagnostics addUnknownTag has seen, so it can stop
	// reporting a tag one line at a time once it passes
	// MaxUnknownTagDiagnosticsPerTag (#730).
	unknownTags map[unknownTagKey]*unknownTagCount

	// scopeRoot and scopeTags are the record (or header) whose lines are
	// being reported, set by enterScope; parents indexes their parents,
	// built by parentOf when first needed.
	scopeRoot string
	scopeTags []*gedcom.Tag
	parents   map[int]lineParent

	// maxValues is DecodeOptions.MaxValues; zero is no limit. values counts
	// the typed values built so far, and over is set by the first one past
	// maxValues, which stops the parse loops (exceeded).
	maxValues int
	values    int
	over      bool
}

// count records one typed value built. It does nothing without a limit.
//
// The rule for MaxValues: every parser that allocates a counted struct calls
// count first, and every loop over a record's or value's child tags checks
// exceeded, so a record stops building once over the limit.
func (c *diagnosticCollector) count() {
	if c == nil || c.maxValues <= 0 {
		return
	}
	c.values++
	if c.values > c.maxValues {
		c.over = true
	}
}

// resetCount starts the count over, for a caller that bounds each record.
func (c *diagnosticCollector) resetCount() { c.values, c.over = 0, false }

// exceeded reports whether more values than the limit have been built, so a
// parse loop stops building more.
func (c *diagnosticCollector) exceeded() bool { return c != nil && c.over }

// limitErr returns the error a decode that went over its limit returns, or
// nil.
func (c *diagnosticCollector) limitErr() error {
	if !c.exceeded() {
		return nil
	}
	return fmt.Errorf("decode: more than %d typed values: %w", c.maxValues, ErrTooManyValues)
}

// MaxUnknownTagDiagnosticsPerTag is the number of CodeUnknownTag diagnostics a
// lenient decode reports for one tag name before it stops reporting that tag
// line by line, and separately the number of CodeMisplacedTag diagnostics.
// Every line is still kept in the raw tags; the lines past the cap
// are counted in one closing diagnostic of the same code per tag, at the line of
// the first of them, so an export that writes the same nonstandard or misplaced
// tag on every event (MyHeritage's RIN, Brother's Keeper's QUAY) yields a handful of
// diagnostics rather than thousands that bury the rest. Unknown level-0 record
// types are not capped.
const MaxUnknownTagDiagnosticsPerTag = 10

// unknownTagKey names one of addUnknownTag's tallies.
type unknownTagKey struct {
	code string
	tag  string
}

// unknownTagCount is addUnknownTag's tally for one code and tag name.
type unknownTagCount struct {
	reported      int
	suppressed    int
	firstOverLine int
}

// quiet returns a collector that discards diagnostics but carries c's
// versions, for a parse whose diagnostics are reported elsewhere.
func (c *diagnosticCollector) quiet() *diagnosticCollector {
	q := &diagnosticCollector{discard: true}
	if c != nil {
		q.version = c.version
		q.textVersion = c.textVersion
	}
	return q
}

// collecting reports whether diagnostics added to c are kept. Helpers check
// it before building a diagnostic, so a decode that discards them does not
// pay for formatting each one.
func (c *diagnosticCollector) collecting() bool {
	return c != nil && !c.discard
}

// add appends a diagnostic to the collector if it is collecting, unless the
// budget is spent, in which case it is only counted.
//
//nolint:gocritic // By value, as NewDiagnostic returns it
func (c *diagnosticCollector) add(d Diagnostic) {
	if !c.collecting() {
		return
	}
	if c.budget != nil && !c.budget.keep(len(c.diagnostics), d.Severity) {
		return
	}
	c.diagnostics = append(c.diagnostics, d)
}

// text returns a typed text value read from a line: the value with the "@"
// escaping of the version the document is read as undone (atsign.Unescape),
// "@@" for "@" throughout in 5.5 and 5.5.1 and only at the start of a line in
// 7.0 (#708). A nil collector knows no version and takes the 7.0 rule. Every typed field that holds text
// is read through it, so it holds what the encoder's text escaping started
// from. Pointer fields are not -- a pointer is not text -- and neither is the
// pointer test that sorts a NOTE into NoteXRefs or InlineNotes, which runs on
// the line as written: "1 NOTE @@I1@" is the text "@I1@", not a link. The raw
// Tags keep the wire form. A lone "@" is a literal "@" (spec-interpretation
// policy SI-005).
func (c *diagnosticCollector) text(s string) string {
	var v gedcom.Version
	if c != nil {
		v = c.textVersion
	}
	return atsign.Unescape(s, v)
}

// textAt returns the free-text payload of tags[idx] with its CONT/CONC lines
// folded in (foldedValue), unescaped as text does. Every typed field whose
// structure's payload is free text, and so may continue onto CONT (and in
// 5.x CONC) lines, is read through it, so a continued value reaches the typed
// model whole rather than as its first line (#1080). Enumerations, dates,
// ages, times, languages, media types and pointers are not free text and
// keep reading the line's own value.
func (c *diagnosticCollector) textAt(tags []*gedcom.Tag, idx int) string {
	return c.text(foldedValue(tags, idx))
}

// tokenTextAt is textAt for a token-like free-text payload, such as a name
// piece, with the surrounding whitespace trimmed (tagToken) after folding.
func (c *diagnosticCollector) tokenTextAt(tags []*gedcom.Tag, idx int) string {
	return c.text(tagToken(foldedValue(tags, idx)))
}

// subordinateText returns textAt of the first direct child of tags[parentIdx]
// named name, or "" if there is none.
func (c *diagnosticCollector) subordinateText(tags []*gedcom.Tag, parentIdx int, name string) string {
	if idx := findSubordinateIndex(tags, parentIdx, name); idx >= 0 {
		return c.textAt(tags, idx)
	}
	return ""
}

// isPointer reports whether a token-position value is an XRef pointer under
// the identifier grammar of the document's version: in GEDCOM 5.5 and 5.5.1 it
// may contain spaces (#579). A nil collector knows no version, and applies
// gedcom.IsPointerXRef.
func (c *diagnosticCollector) isPointer(s string) bool {
	var v gedcom.Version
	if c != nil {
		v = c.version
	}
	return gedcom.IsPointerXRefForVersion(s, v)
}

// addUnknownTag records a diagnostic for a tag the decoder does not accept
// where it is: CodeMisplacedTag when the document's version defines the tag
// but not under the line's parent in the scope enterScope set, otherwise
// CodeUnknownTag. Once a code and tag have been reported
// MaxUnknownTagDiagnosticsPerTag times, further lines are only counted (see
// unknownTagSummaries).
//
// lineNumber must be a line of the record (or header) passed to the last
// enterScope; a caller that reports lines outside one must call enterScope
// first, or every line it reports stays CodeUnknownTag.
func (c *diagnosticCollector) addUnknownTag(lineNumber int, tag, content string) {
	if !c.collecting() {
		return
	}
	code, msg := CodeUnknownTag, fmt.Sprintf("unknown tag: %s", tag)
	if parent, ok := c.parentOf(lineNumber); ok && placementFor(c.textVersion).misplaced(parent.tag, parent.top, tag) {
		code, msg = CodeMisplacedTag, fmt.Sprintf("%s is not allowed under %s", tag, parent.tag)
	}
	if c.unknownTags == nil {
		c.unknownTags = map[unknownTagKey]*unknownTagCount{}
	}
	key := unknownTagKey{code, tag}
	count := c.unknownTags[key]
	if count == nil {
		count = &unknownTagCount{}
		c.unknownTags[key] = count
	}
	if count.reported < MaxUnknownTagDiagnosticsPerTag {
		count.reported++
		c.add(NewDiagnostic(lineNumber, SeverityWarning, code, msg, content))
		return
	}
	if count.suppressed == 0 {
		count.firstOverLine = lineNumber
	}
	count.suppressed++
}

// addUnknownTagOutside55 reports tag, a structure only GEDCOM 5.5 defines, as
// unknown in a document that declares another version. A document declaring no
// version this package recognizes is not reported.
//
// Only 5.5 structures that later versions moved or dropped are gated this way.
// Record identifiers that one version defines and another replaced (RIN, RFN,
// AFN; 7.0 CREA, REFN, UID, INIL) are accepted in every version, as on INDI
// since #375: they carry the same meaning wherever they appear, and real
// exports mix them across versions.
func (c *diagnosticCollector) addUnknownTagOutside55(tag *gedcom.Tag) {
	if c != nil && c.version != "" && c.version != gedcom.Version55 {
		c.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
	}
}

// unknownTagSummaries returns one diagnostic for each code and tag whose
// lines passed MaxUnknownTagDiagnosticsPerTag, at the line of the first line
// not reported individually, counting those lines (that one included). They
// are ordered by that line, so the result does not depend on map order.
func (c *diagnosticCollector) unknownTagSummaries() Diagnostics {
	if !c.collecting() {
		return nil
	}
	var out Diagnostics
	for key, count := range c.unknownTags {
		if count.suppressed == 0 {
			continue
		}
		kind := "unknown"
		if key.code == CodeMisplacedTag {
			kind = "misplaced"
		}
		out = append(out, NewDiagnostic(
			count.firstOverLine,
			SeverityWarning,
			key.code,
			fmt.Sprintf("%s tag: %s (%d more lines with this tag, from this line on, not reported individually)", kind, key.tag, count.suppressed),
			"",
		))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}

// addInvalidValue records an invalid value diagnostic.
func (c *diagnosticCollector) addInvalidValue(lineNumber int, tag, value, reason string) {
	if c.collecting() {
		c.add(NewDiagnostic(
			lineNumber,
			SeverityWarning,
			CodeInvalidValue,
			fmt.Sprintf("invalid value for %s: %s", tag, reason),
			value,
		))
	}
}

// addNonStandardDate records a DATE value that is not a GEDCOM date but was
// read as readAs, its GEDCOM form.
func (c *diagnosticCollector) addNonStandardDate(lineNumber int, value, readAs string) {
	if c.collecting() {
		c.add(NewDiagnostic(
			lineNumber,
			SeverityWarning,
			CodeNonStandardDate,
			fmt.Sprintf("non-standard value for DATE: read as %q", readAs),
			value,
		))
	}
}

// populateEntities converts raw tags in each record into proper entities.
// If collector is nil, no diagnostics are collected (backward compatible behavior).
// It checks ctx before each record and returns ctx's error once it is done.
func populateEntities(ctx context.Context, doc *gedcom.Document, collector *diagnosticCollector) error {
	for _, record := range doc.Records {
		if err := ctxcheck.Err(ctx); err != nil {
			return err
		}
		populateRecordEntity(record, collector)
		if err := collector.limitErr(); err != nil {
			return err
		}
	}
	return nil
}

// populateRecordEntity sets record.Entity to the entity its type parses into
// from its Tags. A record type with no entity is left as it is.
func populateRecordEntity(record *gedcom.Record, collector *diagnosticCollector) {
	collector.count()
	collector.enterScope(string(record.Type), record.Tags)
	switch record.Type {
	case gedcom.RecordTypeIndividual:
		record.Entity = parseIndividual(record, collector)
	case gedcom.RecordTypeFamily:
		record.Entity = parseFamily(record, collector)
	case gedcom.RecordTypeSource:
		record.Entity = parseSource(record, collector)
	case gedcom.RecordTypeSubmitter:
		record.Entity = parseSubmitter(record, collector)
	case gedcom.RecordTypeSubmission:
		record.Entity = parseSubmission(record, collector)
	case gedcom.RecordTypeRepository:
		record.Entity = parseRepository(record, collector)
	case gedcom.RecordTypeNote:
		record.Entity = parseNote(record, collector)
	case gedcom.RecordTypeMedia:
		record.Entity = parseMediaObject(record, collector)
	case gedcom.RecordTypeSharedNote:
		record.Entity = parseSharedNote(record, collector)
	}
}

// parseIndividual converts record tags to an Individual entity.
//
//nolint:gocyclo // GEDCOM parsing inherently requires handling many tag types
func parseIndividual(record *gedcom.Record, collector *diagnosticCollector) *gedcom.Individual {
	indi := &gedcom.Individual{
		XRef: record.XRef,
		Tags: record.Tags,
	}

	for i := 0; i < len(record.Tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := record.Tags[i]
		if tag.Level != 1 {
			continue
		}

		switch tag.Tag {
		case "NAME":
			name := parsePersonalName(record.Tags, i, collector)
			indi.Names = append(indi.Names, name)

		case "SEX":
			indi.Sex = collector.text(tagToken(tag.Value))
			indi.SexDetail = parseSexDetail(record.Tags, i, collector)

		case "BIRT", "DEAT", "BAPM", "BURI", "CENS", "CHR", "ADOP", "RESI", "IMMI", "EMIG",
			"BARM", "BASM", "BLES", "CHRA", "CONF", "FCOM",
			"GRAD", "RETI", "NATU", "ORDN", "PROB", "WILL", "CREM", "EVEN":
			event := parseEvent(record.Tags, i, tag.Tag, individualOwner, collector)
			indi.Events = append(indi.Events, event)

		case "MARR", "DIV", "ENGA", "ANUL", "MARB", "MARC", "MARL", "MARS", "DIVF":
			// A family event written on the individual, as Ancestry exports
			// "1 MARR" (#1020). No version allows it here, so it is still
			// reported (MISPLACED_TAG), but it is typed into Events like an
			// individual event so its DATE and PLAC survive a typed rewrite,
			// which writes it back where it was. As on any individual event,
			// a HUSB/WIFE spouse age beneath it is not typed.
			collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			event := parseEvent(record.Tags, i, tag.Tag, individualOwner, collector)
			indi.Events = append(indi.Events, event)

		case "NO":
			// GEDCOM 7.0: NO tag indicates event did not occur
			// tag.Value contains the event type (e.g., "MARR", "DEAT")
			if strings.TrimSpace(tag.Value) == "" {
				collector.addInvalidValue(tag.LineNumber, "NO", tag.Value, "missing event type")
				continue
			}
			event := parseEvent(record.Tags, i, tag.Value, individualOwner, collector)
			event.IsNegative = true
			indi.Events = append(indi.Events, event)

		case "BAPL", "CONL", "ENDL", "INIL", "SLGC":
			ord := parseLDSOrdinance(record.Tags, i, ldsOrdinanceType(tag.Tag), collector)
			indi.LDSOrdinances = append(indi.LDSOrdinances, ord)

		case "OCCU", "CAST", "DSCR", "EDUC", "IDNO", "NATI", "SSN", "TITL", "RELI", "NCHI", "NMR", "PROP", "FACT":
			attr := parseAttribute(record.Tags, i, tag.Tag, individualOwner, collector)
			indi.Attributes = append(indi.Attributes, attr)

		case "FAMC":
			famLink := parseFamilyLink(record.Tags, i, "FAMC", collector)
			indi.ChildInFamilies = append(indi.ChildInFamilies, famLink)

		case "FAMS":
			famLink := parseFamilyLink(record.Tags, i, "FAMS", collector)
			indi.SpouseInFamilies = append(indi.SpouseInFamilies, famLink)

		case "ASSO":
			assoc := parseAssociation(record.Tags, i, collector)
			indi.Associations = append(indi.Associations, assoc)

		case "SOUR":
			cite := parseSourceCitation(record.Tags, i, tag.Level, collector)
			indi.SourceCitations = append(indi.SourceCitations, cite)

		case "NOTE", "SNOTE":
			indi.NoteXRefs, indi.InlineNotes, indi.InlineNoteDetails = appendNote(
				record.Tags, i, indi.NoteXRefs, indi.InlineNotes, indi.InlineNoteDetails, collector)

		case "OBJE":
			link := parseMediaLink(record.Tags, i, tag.Level, collector)
			indi.Media = append(indi.Media, link)

		case "CHAN":
			indi.ChangeDate = parseChangeDate(record.Tags, i, collector)

		case "CREA":
			indi.CreationDate = parseChangeDate(record.Tags, i, collector)

		case "REFN":
			indi.RefNumbers = append(indi.RefNumbers, parseRefNumber(record.Tags, i, collector))
			indi.RefNumberTags = alignedtags.Append(indi.RefNumberTags, len(indi.RefNumbers), extensionTags(record.Tags, i))

		case "UID", "_UID":
			// _UID is the vendor spelling of UID every 5.5.x desktop producer
			// agrees on (#715); see uidTagName in the encoder for the write side.
			indi.UIDs = append(indi.UIDs, collector.textAt(record.Tags, i))

		case "_FSFTID":
			// Text like any other: an "@@" (written by the encoder, or by the
			// EXID->_FSFTID converter, which doubles every "@" under the 5.x
			// rule, #773) is a literal "@", so FamilySearchID /
			// FamilySearchURL() get the logical id; the raw tag retains "@@".
			indi.FamilySearchID = collector.text(tag.Value)

		case "EXID":
			indi.ExternalIDs = append(indi.ExternalIDs, parseExternalID(record.Tags, i, collector))
			indi.ExternalIDTags = alignedtags.Append(indi.ExternalIDTags, len(indi.ExternalIDs), extensionTags(record.Tags, i))

		case "RESN":
			indi.Restriction = collector.text(tag.Value)

		case "ALIA":
			indi.Aliases = append(indi.Aliases, &gedcom.Alias{
				IndividualXRef: tagToken(tag.Value),
				Phrase:         collector.subordinateText(record.Tags, i, "PHRASE"),
			})
			indi.AliasTags = alignedtags.Append(indi.AliasTags, len(indi.Aliases), extensionTags(record.Tags, i))

		case "ANCI":
			indi.AncestorInterestXRefs = append(indi.AncestorInterestXRefs, tagToken(tag.Value))

		case "DESI":
			indi.DescendantInterestXRefs = append(indi.DescendantInterestXRefs, tagToken(tag.Value))

		case "AFN", "RFN", "RIN", "SUBM":
			// Standard INDI substructures not yet parsed into typed fields; the
			// raw tags remain on Individual.Tags (ADR 0003). Recognizing them
			// keeps UNKNOWN_TAG meaning "nonstandard tag" for callers who filter
			// on it (issue #375). AFN/RFN/RIN are 5.5/5.5.1.
			// FACT is deliberately absent: it now decodes into
			// Individual.Attributes, its subordinate TYPE landing in
			// Attribute.TypeDetail.
			// EVEN is deliberately absent: issue #378 tracks decoding it into
			// Individual.Events, which reclassifies it as a side effect.

		default:
			// Unknown tag - record diagnostic but continue processing
			// Tags starting with _ are vendor extensions and expected
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return indi
}

// parsePersonalName reads the NAME at tags[nameIdx], splitting its value with
// gedcom.SplitPersonalName (spec-interpretation policy SI-009).
//
//nolint:gocyclo // Name parsing requires handling many tag types and edge cases
func parsePersonalName(tags []*gedcom.Tag, nameIdx int, collector *diagnosticCollector) *gedcom.PersonalName {
	collector.count()
	name := &gedcom.PersonalName{
		Full: collector.text(tags[nameIdx].Value),
	}

	// Seed the name parts from the NAME value; GIVN, SURN and NSFX below
	// override them.
	name.Given, name.Surname, name.Suffix = gedcom.SplitPersonalName(name.Full)
	var seen namePiecesSeen

	// Look for subordinate tags (level 2)
	for i := nameIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= 1 {
			break
		}
		if tag.Level == 2 {
			switch tag.Tag {
			case "GIVN":
				setNamePiece(&name.Given, &name.AdditionalGiven, &seen.given, collector.tokenTextAt(tags, i))
			case "SURN":
				setNamePiece(&name.Surname, &name.AdditionalSurnames, &seen.surname, collector.tokenTextAt(tags, i))
			case "NPFX":
				setNamePiece(&name.Prefix, &name.AdditionalPrefixes, &seen.prefix, collector.tokenTextAt(tags, i))
			case "NSFX":
				setNamePiece(&name.Suffix, &name.AdditionalSuffixes, &seen.suffix, collector.tokenTextAt(tags, i))
			case "NICK":
				setNamePiece(&name.Nickname, &name.AdditionalNicknames, &seen.nickname, collector.tokenTextAt(tags, i))
			case "SPFX":
				setNamePiece(&name.SurnamePrefix, &name.AdditionalSurnamePrefixes, &seen.surnamePrefix,
					collector.tokenTextAt(tags, i))
			case "_MARNM":
				name.MarriedName = collector.tokenTextAt(tags, i)
			case "TYPE":
				name.Type = collector.text(tag.Value)
				name.TypePhrase = collector.subordinateText(tags, i, "PHRASE")
				name.TypeTags = extensionTags(tags, i)
			case "TRAN":
				tran := parseNameTransliteration(tags, i, collector)
				name.Transliterations = append(name.Transliterations, tran)
				name.TransliterationTags = alignedtags.Append(name.TransliterationTags, len(name.Transliterations),
					extensionTags(tags, i))
			case "SOUR":
				cite := parseSourceCitation(tags, i, tag.Level, collector)
				name.SourceCitations = append(name.SourceCitations, cite)
			case "NOTE", "SNOTE":
				name.NoteXRefs, name.InlineNotes, name.InlineNoteDetails = appendNote(
					tags, i, name.NoteXRefs, name.InlineNotes, name.InlineNoteDetails, collector)
			case "FONE":
				name.Phonetic = append(name.Phonetic, parseNameVariation(tags, i, collector))
				name.PhoneticTags = alignedtags.Append(name.PhoneticTags, len(name.Phonetic), extensionTags(tags, i))
			case "ROMN":
				name.Romanized = append(name.Romanized, parseNameVariation(tags, i, collector))
				name.RomanizedTags = alignedtags.Append(name.RomanizedTags, len(name.Romanized), extensionTags(tags, i))
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					// Kept with its subordinates relative to NAME (#1105).
					name.Tags = appendRelativeBlock(name.Tags, tags, i, tags[nameIdx].Level)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return name
}

// namePiecesSeen records which name pieces parsePersonalName has read, so a
// repeated piece is told from the first.
type namePiecesSeen struct {
	given, surname, prefix, suffix, nickname, surnamePrefix bool
}

// setNamePiece stores one name-piece value: the first of its tag replaces
// *field (and any value seeded from the NAME payload), and each later one,
// which GEDCOM 7.0 allows, is appended to *more.
func setNamePiece(field *string, more *[]string, seen *bool, value string) {
	if *seen {
		*more = append(*more, value)
		return
	}
	*field = value
	*seen = true
}

// parseNameTransliteration extracts a transliteration from tags starting at tranIdx.
// TRAN tags under NAME contain the transliterated name value and optional component tags.
func parseNameTransliteration(tags []*gedcom.Tag, tranIdx int, collector *diagnosticCollector) *gedcom.Transliteration {
	baseLevel := tags[tranIdx].Level

	tran := &gedcom.Transliteration{
		Value: collector.text(tags[tranIdx].Value),
	}

	// Look for subordinate tags at baseLevel+1 (level 3 for NAME.TRAN)
	for i := tranIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "LANG":
				tran.Language = collector.text(tag.Value)
			case "GIVN":
				tran.Given = collector.textAt(tags, i)
			case "SURN":
				tran.Surname = collector.textAt(tags, i)
			case "NPFX":
				tran.Prefix = collector.textAt(tags, i)
			case "NSFX":
				tran.Suffix = collector.textAt(tags, i)
			case "NICK":
				tran.Nickname = collector.textAt(tags, i)
			case "SPFX":
				tran.SurnamePrefix = collector.textAt(tags, i)
			default:
				if !strings.HasPrefix(tag.Tag, "_") {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return tran
}

// parseNameVariation extracts a GEDCOM 5.5.1 FONE or ROMN name variation from
// tags starting at varIdx.
func parseNameVariation(tags []*gedcom.Tag, varIdx int, collector *diagnosticCollector) *gedcom.NameVariation {
	baseLevel := tags[varIdx].Level

	variation := &gedcom.NameVariation{
		Value: collector.textAt(tags, varIdx),
	}

	for i := varIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "TYPE":
				variation.Type = collector.textAt(tags, i)
			case "GIVN":
				variation.Given = collector.tokenTextAt(tags, i)
			case "SURN":
				variation.Surname = collector.tokenTextAt(tags, i)
			case "NPFX":
				variation.Prefix = collector.tokenTextAt(tags, i)
			case "NSFX":
				variation.Suffix = collector.tokenTextAt(tags, i)
			case "NICK":
				variation.Nickname = collector.tokenTextAt(tags, i)
			case "SPFX":
				variation.SurnamePrefix = collector.tokenTextAt(tags, i)
			case "NOTE", "SOUR":
				// Name-piece notes and citations, kept only in the raw tags
			case "CONT", "CONC":
				// Folded into Value above.
			default:
				if !strings.HasPrefix(tag.Tag, "_") {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return variation
}

// parseFamilyLink extracts a family link from tags starting at linkIdx.
//
// tagName is the link tag being parsed, "FAMC" or "FAMS". The two share the
// FAM-LINK shape in both 5.5.1 and 7.0, so one parser serves both; they differ
// in a single substructure, PEDI, which only a child link may carry.
func parseFamilyLink(tags []*gedcom.Tag, linkIdx int, tagName string, collector *diagnosticCollector) gedcom.FamilyLink {
	collector.count()
	famLink := gedcom.FamilyLink{
		FamilyXRef: tagToken(tags[linkIdx].Value),
	}

	// Look for subordinate tags (level 2)
	for i := linkIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= 1 {
			break
		}
		if tag.Level == 2 {
			switch tag.Tag {
			case "PEDI":
				// A spouse link has no pedigree in either spec. The value is
				// still stored and re-encoded, per the lossless-representation
				// principle -- but it takes the recognized branch, so without
				// this diagnostic a caller auditing file quality would see a
				// clean FAMS while carrying a value invalid in 5.5.1 and 7.0.
				if tagName == "FAMS" {
					collector.addInvalidValue(tag.LineNumber, "PEDI", tag.Value,
						"not valid under FAMS; a spouse link has no pedigree")
				}
				famLink.Pedigree = collector.text(tag.Value)
				famLink.PedigreePhrase = collector.subordinateText(tags, i, "PHRASE")
				famLink.PedigreeTags = extensionTags(tags, i)
			case "NOTE", "SNOTE":
				famLink.NoteXRefs, famLink.InlineNotes, famLink.InlineNoteDetails = appendNote(
					tags, i, famLink.NoteXRefs, famLink.InlineNotes, famLink.InlineNoteDetails, collector)
			case "STAT":
				famLink.Status = collector.text(tag.Value)
				famLink.StatusPhrase = collector.subordinateText(tags, i, "PHRASE")
				famLink.StatusTags = extensionTags(tags, i)
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					// Kept with its subordinates relative to FAMC or FAMS (#1105).
					famLink.Tags = appendRelativeBlock(famLink.Tags, tags, i, tags[linkIdx].Level)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return famLink
}

// parseAssociation extracts an association from tags starting at assoIdx.
func parseAssociation(tags []*gedcom.Tag, assoIdx int, collector *diagnosticCollector) *gedcom.Association {
	collector.count()
	baseLevel := tags[assoIdx].Level

	assoc := &gedcom.Association{
		IndividualXRef: tagToken(tags[assoIdx].Value),
	}

	// Look for subordinate tags at baseLevel+1
	for i := assoIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "RELA", "ROLE": // RELA in 5.5.1, ROLE in 7.0
				// RELA is free text; a ROLE enumeration value has no
				// continuation, so folding leaves it as it is.
				assoc.Role = collector.textAt(tags, i)
				assoc.RolePhrase = collector.subordinateText(tags, i, "PHRASE")
				assoc.RoleTags = extensionTags(tags, i)
			case "TYPE":
				// The associated record's type, defined by 5.5 alone. It is
				// kept whatever the version, and reported as before in a
				// document declaring another (5.5-style exports such as
				// Geneanet's 5.5.1 write it).
				assoc.RecordType = collector.text(tag.Value)
				collector.addUnknownTagOutside55(tag)
			case "PHRASE":
				assoc.Phrase = collector.textAt(tags, i)
			case "NOTE", "SNOTE":
				assoc.NoteXRefs, assoc.InlineNotes, assoc.InlineNoteDetails = appendNote(
					tags, i, assoc.NoteXRefs, assoc.InlineNotes, assoc.InlineNoteDetails, collector)
			case "SOUR":
				cite := parseSourceCitation(tags, i, tag.Level, collector)
				assoc.SourceCitations = append(assoc.SourceCitations, cite)
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					// Kept with its subordinates relative to ASSO (#1105).
					assoc.Tags = appendRelativeBlock(assoc.Tags, tags, i, baseLevel)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return assoc
}

// parseSexDetail parses the substructures under a SEX line (issue #1008), or
// returns nil when none of them fills a field (a bare SEX, or one with only
// extension or unknown children). No version defines any, but producers write
// citations and notes there.
func parseSexDetail(tags []*gedcom.Tag, sexIdx int, collector *diagnosticCollector) *gedcom.SexDetail {
	baseLevel := tags[sexIdx].Level
	var detail gedcom.SexDetail
	for i := sexIdx + 1; i < len(tags) && tags[i].Level > baseLevel; i++ {
		tag := tags[i]
		if tag.Level != baseLevel+1 {
			continue
		}
		switch tag.Tag {
		case "PHRASE":
			detail.Phrase = collector.textAt(tags, i)
		case "NOTE", "SNOTE":
			detail.NoteXRefs, detail.InlineNotes = appendRecordNote(
				tags, i, detail.NoteXRefs, detail.InlineNotes, collector)
		case "SOUR":
			cite := parseSourceCitation(tags, i, tag.Level, collector)
			detail.SourceCitations = append(detail.SourceCitations, cite)
		default:
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}
	if detail.Phrase == "" && len(detail.SourceCitations) == 0 &&
		len(detail.NoteXRefs) == 0 && len(detail.InlineNotes) == 0 {
		return nil
	}
	return &detail
}

// parseRefNumber parses a REFN tag with its optional TYPE subordinate.
func parseRefNumber(tags []*gedcom.Tag, refnIdx int, collector *diagnosticCollector) gedcom.RefNumber {
	return gedcom.RefNumber{
		Value: collector.textAt(tags, refnIdx),
		Type:  collector.subordinateText(tags, refnIdx, "TYPE"),
	}
}

// parseExternalID parses an EXID tag with optional TYPE subordinate.
func parseExternalID(tags []*gedcom.Tag, exidIdx int, collector *diagnosticCollector) *gedcom.ExternalID {
	baseLevel := tags[exidIdx].Level
	exid := &gedcom.ExternalID{
		Value: collector.textAt(tags, exidIdx),
	}

	// Look for TYPE subordinate at baseLevel+1
	for i := exidIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 && tag.Tag == "TYPE" {
			exid.Type = collector.text(tag.Value)
			break
		}
	}
	return exid
}

// parseSourceCitation extracts a source citation from tags starting at sourIdx.
//
//nolint:gocyclo // Child-tag parsing handles many tag types, plus the MaxValues stop
func parseSourceCitation(tags []*gedcom.Tag, sourIdx, baseLevel int, collector *diagnosticCollector) *gedcom.SourceCitation {
	collector.count()
	cite := &gedcom.SourceCitation{}
	cite.SourceXRef, cite.InlineText = pointerOrText(tags, sourIdx, collector)
	inline := cite.SourceXRef == ""

	// Look for subordinate tags at baseLevel+1
	for i := sourIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "PAGE":
				cite.Page = collector.text(foldedValue(tags, i))
			case "QUAY":
				cite.Quality = parseQuality(tag, collector)
			case "DATA":
				// Parse DATA subordinates at baseLevel+2
				cite.Data = parseSourceCitationData(tags, i, baseLevel+1, collector)
			case "_APID":
				// Parse Ancestry Permanent Identifier (vendor extension)
				addAncestryAPID(cite, gedcom.ParseAPID(collector.text(tag.Value)))
			case "NOTE", "SNOTE":
				cite.NoteXRefs, cite.InlineNotes, cite.InlineNoteDetails = appendNote(
					tags, i, cite.NoteXRefs, cite.InlineNotes, cite.InlineNoteDetails, collector)
			case "EVEN":
				cite.Event, cite.EventTags, cite.EventRoleTags = parseSourceCitationEvent(tags, i, collector)
			case "OBJE":
				cite.Media = append(cite.Media, parseMediaLink(tags, i, tag.Level, collector))
			case "TEXT":
				// TEXT_FROM_SOURCE of the 5.5/5.5.1 inline form, {0:M}: one
				// entry each, TextTags[k] belonging to Text[k] (#1112).
				cite.Text = append(cite.Text, collector.textAt(tags, i))
				cite.TextTags = alignedtags.Append(cite.TextTags, len(cite.Text), extensionTags(tags, i))
			case "CONC", "CONT":
				// Folded into InlineText; a pointer has no continuation.
				if !inline {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					// An extension with no typed field, kept with its
					// subordinates relative to the citation (#864).
					cite.Tags = appendRelativeBlock(cite.Tags, tags, i, baseLevel)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return cite
}

// addAncestryAPID stores one parsed _APID on cite: the first in AncestryAPID,
// each later one, which Ancestry writes per matched record, in
// AdditionalAncestryAPIDs (#1101). A value that did not parse is skipped.
func addAncestryAPID(cite *gedcom.SourceCitation, apid *gedcom.AncestryAPID) {
	switch {
	case apid == nil:
	case cite.AncestryAPID == nil:
		cite.AncestryAPID = apid
	default:
		cite.AdditionalAncestryAPIDs = append(cite.AdditionalAncestryAPIDs, apid)
	}
}

// parseQuality parses a citation's QUAY value as an integer 0-3, reporting any
// other value. QUAY 0 is a real assertion, so the result is non-nil for every
// in-range value.
func parseQuality(tag *gedcom.Tag, collector *diagnosticCollector) *int {
	q, err := strconv.Atoi(tag.Value)
	if err != nil || q < 0 || q > 3 {
		collector.addInvalidValue(tag.LineNumber, "QUAY", tag.Value, "expected integer 0-3")
		return nil
	}
	return &q
}

// parseSourceCitationEvent extracts the EVEN substructure of a source citation
// starting at evenIdx: the event type cited from, its GEDCOM 7.0 PHRASE, and
// the ROLE (with its PHRASE) the subject played in it. EVEN's extension
// subtags are returned apart, at levels relative to EVEN, for
// SourceCitation.EventTags: SourceCitationEvent stays comparable (#1081). So
// are ROLE's, relative to ROLE, for SourceCitation.EventRoleTags (#1110).
func parseSourceCitationEvent(
	tags []*gedcom.Tag, evenIdx int, collector *diagnosticCollector,
) (event *gedcom.SourceCitationEvent, extensions, roleExtensions []*gedcom.Tag) {
	baseLevel := tags[evenIdx].Level
	event = &gedcom.SourceCitationEvent{Type: collector.text(tags[evenIdx].Value)}

	for i := evenIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level != baseLevel+1 {
			continue
		}
		switch tag.Tag {
		case "PHRASE":
			event.Phrase = collector.textAt(tags, i)
		case "ROLE":
			event.Role = collector.text(tag.Value)
			event.RolePhrase = collector.subordinateText(tags, i, "PHRASE")
			roleExtensions = extensionTags(tags, i)
		default:
			if strings.HasPrefix(tag.Tag, "_") {
				// Kept with its subordinates relative to EVEN (#1081).
				extensions = appendRelativeBlock(extensions, tags, i, baseLevel)
			} else {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return event, extensions, roleExtensions
}

// parseSourceCitationData extracts source citation data from tags starting at dataIdx.
func parseSourceCitationData(tags []*gedcom.Tag, dataIdx, baseLevel int, collector *diagnosticCollector) *gedcom.SourceCitationData {
	data := &gedcom.SourceCitationData{}

	// Look for subordinate tags at baseLevel+1
	for i := dataIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "DATE":
				data.Date = collector.text(tag.Value)
				data.Time = collector.text(findSubordinate(tags, i, "TIME"))
				data.DatePhrase = collector.subordinateText(tags, i, "PHRASE")
				data.DateTags = extensionTags(tags, i)
			case "TEXT":
				// TEXT is {0:M}: append, never overwrite, so every passage
				// survives in document order (issue #497).
				text, extensions := parseSourceText(tags, i, collector)
				data.Text = append(data.Text, text)
				// TextTags[k] belongs to Text[k] (#1081).
				data.TextTags = alignedtags.Append(data.TextTags, len(data.Text), extensions)
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					// An extension such as Ancestry's _WWW, kept with its
					// subordinates relative to DATA (#974).
					data.Tags = appendRelativeBlock(data.Tags, tags, i, baseLevel)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return data
}

// parseSourceText extracts one DATA.TEXT substructure of a source citation
// starting at textIdx. CONT/CONC continuation lines fold into Value (issue
// #442), and the GEDCOM 7.0 MIME and LANG qualifiers are typed. TEXT's
// extension subtags are returned apart, at levels relative to TEXT, for
// SourceCitationData.TextTags: SourceText stays comparable (#1081).
func parseSourceText(tags []*gedcom.Tag, textIdx int, collector *diagnosticCollector) (*gedcom.SourceText, []*gedcom.Tag) {
	// foldedValue reuses tag.Value when there is no continuation, which saves
	// a copy and an allocation per citation (measured by
	// BenchmarkDecodeCitationHeavy).
	text := &gedcom.SourceText{Value: collector.text(foldedValue(tags, textIdx))}
	var extensions []*gedcom.Tag
	text.MIME, text.Language, extensions = parseTextQualifiers(tags, textIdx, collector)
	return text, extensions
}

// eventDetail is a writable view over the GEDCOM EVENT_DETAIL substructures
// that gedcom.Event and gedcom.Attribute both carry under identical field
// names. parseEvent and parseAttribute each build one over their own struct and
// hand it to parseEventDetailTag, so the shared subtag list lives in exactly one
// switch. Duplicating that switch is what let parseAttribute fall a dozen tags
// behind parseEvent (issue #402); a shared view cannot drift the same way.
//
// Every field must be set by the constructors below: parseEventDetailTag writes
// through the pointers unguarded.
type eventDetail struct {
	owner             detailOwner
	date              *string
	parsedDate        **gedcom.Date
	dateTime          *string
	dateTags          *[]*gedcom.Tag
	placeDetail       **gedcom.PlaceDetail
	cause             *string
	age               *string
	agePhrase         *string
	ageTags           *[]*gedcom.Tag
	husbandAge        *string
	husbandPhrase     *string
	husbandTags       *[]*gedcom.Tag
	husbandAgeTags    *[]*gedcom.Tag
	wifeAge           *string
	wifePhrase        *string
	wifeTags          *[]*gedcom.Tag
	wifeAgeTags       *[]*gedcom.Tag
	agency            *string
	religion          *string
	address           **gedcom.Address
	addressTags       *[]*gedcom.Tag
	phone             *[]string
	email             *[]string
	fax               *[]string
	website           *[]string
	restriction       *string
	uids              *[]string
	sortDate          *string
	sortDateTime      *string
	sortDatePhrase    *string
	sortDateTags      *[]*gedcom.Tag
	sourceCitations   *[]*gedcom.SourceCitation
	media             *[]*gedcom.MediaLink
	associations      *[]*gedcom.Association
	noteXRefs         *[]string
	inlineNotes       *[]string
	inlineNoteDetails *[]*gedcom.InlineNoteDetail
	tags              *[]*gedcom.Tag
}

// detailOwner names the record an event or attribute belongs to. It decides
// whether FAMILY_EVENT_DETAIL's HUSB/WIFE are in grammar: the spec defines them
// under every family event and family attribute, and under no individual one.
// The zero value is reserved so an eventDetail built without an owner matches
// neither constant, and the HUSB/WIFE check stays silent rather than flagging.
type detailOwner int

const (
	_ detailOwner = iota
	individualOwner
	familyOwner
)

// eventDetailOf returns the EVENT_DETAIL view of an event.
func eventDetailOf(e *gedcom.Event, owner detailOwner) eventDetail {
	return eventDetail{
		owner:             owner,
		date:              &e.Date,
		parsedDate:        &e.ParsedDate,
		dateTime:          &e.DateTime,
		dateTags:          &e.DateTags,
		placeDetail:       &e.PlaceDetail,
		cause:             &e.Cause,
		age:               &e.Age,
		agePhrase:         &e.AgePhrase,
		ageTags:           &e.AgeTags,
		husbandAge:        &e.HusbandAge,
		husbandPhrase:     &e.HusbandAgePhrase,
		husbandTags:       &e.HusbandTags,
		husbandAgeTags:    &e.HusbandAgeTags,
		wifeAge:           &e.WifeAge,
		wifePhrase:        &e.WifeAgePhrase,
		wifeTags:          &e.WifeTags,
		wifeAgeTags:       &e.WifeAgeTags,
		agency:            &e.Agency,
		religion:          &e.ReligiousAffiliation,
		address:           &e.Address,
		addressTags:       &e.AddressTags,
		phone:             &e.Phone,
		email:             &e.Email,
		fax:               &e.Fax,
		website:           &e.Website,
		restriction:       &e.Restriction,
		uids:              &e.UIDs,
		sortDate:          &e.SortDate,
		sortDateTime:      &e.SortDateTime,
		sortDatePhrase:    &e.SortDatePhrase,
		sortDateTags:      &e.SortDateTags,
		sourceCitations:   &e.SourceCitations,
		media:             &e.Media,
		associations:      &e.Associations,
		noteXRefs:         &e.NoteXRefs,
		inlineNotes:       &e.InlineNotes,
		inlineNoteDetails: &e.InlineNoteDetails,
		tags:              &e.Tags,
	}
}

// eventDetailOfAttribute returns the EVENT_DETAIL view of an attribute.
func eventDetailOfAttribute(a *gedcom.Attribute, owner detailOwner) eventDetail {
	return eventDetail{
		owner:             owner,
		date:              &a.Date,
		parsedDate:        &a.ParsedDate,
		dateTime:          &a.DateTime,
		dateTags:          &a.DateTags,
		placeDetail:       &a.PlaceDetail,
		cause:             &a.Cause,
		age:               &a.Age,
		agePhrase:         &a.AgePhrase,
		ageTags:           &a.AgeTags,
		husbandAge:        &a.HusbandAge,
		husbandPhrase:     &a.HusbandAgePhrase,
		husbandTags:       &a.HusbandTags,
		husbandAgeTags:    &a.HusbandAgeTags,
		wifeAge:           &a.WifeAge,
		wifePhrase:        &a.WifeAgePhrase,
		wifeTags:          &a.WifeTags,
		wifeAgeTags:       &a.WifeAgeTags,
		agency:            &a.Agency,
		religion:          &a.ReligiousAffiliation,
		address:           &a.Address,
		addressTags:       &a.AddressTags,
		phone:             &a.Phone,
		email:             &a.Email,
		fax:               &a.Fax,
		website:           &a.Website,
		restriction:       &a.Restriction,
		uids:              &a.UIDs,
		sortDate:          &a.SortDate,
		sortDateTime:      &a.SortDateTime,
		sortDatePhrase:    &a.SortDatePhrase,
		sortDateTags:      &a.SortDateTags,
		sourceCitations:   &a.SourceCitations,
		media:             &a.Media,
		associations:      &a.Associations,
		noteXRefs:         &a.NoteXRefs,
		inlineNotes:       &a.InlineNotes,
		inlineNoteDetails: &a.InlineNoteDetails,
		tags:              &a.Tags,
	}
}

// parseEventDetailTag decodes the EVENT_DETAIL subtag at tags[i] into detail.
// It covers every substructure gedcom.Event and gedcom.Attribute share; the
// tags that land in differently named fields (TYPE) or belong to events only
// (FAMC) stay with their own parser, which delegates here for the rest.
// Unrecognized standard tags are reported to collector (ADR 0007).
//
// The switch branches on the owning record, never on event versus attribute:
// HUSB/WIFE (FAMILY_EVENT_DETAIL) are in grammar under a family's events and
// attributes alike, and under neither for an individual (issue #475).
//
//nolint:gocyclo // GEDCOM parsing inherently requires handling many tag types
func parseEventDetailTag(detail *eventDetail, tags []*gedcom.Tag, i int, collector *diagnosticCollector) {
	tag := tags[i]
	switch tag.Tag {
	case "DATE":
		*detail.date = collector.text(tag.Value)
		*detail.dateTime = collector.text(findSubordinate(tags, i, "TIME"))
		*detail.dateTags = extensionTags(tags, i)
		if parsed := parseDateValue(tags, i, collector); parsed != nil {
			*detail.parsedDate = parsed
		}
	case "PLAC":
		*detail.placeDetail = parsePlaceDetail(tags, i, tag.Level, collector)
	case "CAUS":
		*detail.cause = collector.textAt(tags, i)
	case "AGE":
		*detail.age = collector.text(tag.Value)
		*detail.agePhrase = collector.subordinateText(tags, i, "PHRASE")
		*detail.ageTags = extensionTags(tags, i)
	case "AGNC":
		*detail.agency = collector.textAt(tags, i)
	case "RELI":
		*detail.religion = collector.textAt(tags, i)
	case "ADDR":
		*detail.address, *detail.addressTags = parseEventAddress(tags, i, tag.Level, collector)
	case "PHON":
		*detail.phone = append(*detail.phone, collector.textAt(tags, i))
	case "EMAIL":
		*detail.email = append(*detail.email, collector.textAt(tags, i))
	case "FAX":
		*detail.fax = append(*detail.fax, collector.textAt(tags, i))
	case "WWW":
		*detail.website = append(*detail.website, collector.textAt(tags, i))
	case "RESN":
		*detail.restriction = collector.text(tag.Value)
	case "UID", "_UID":
		*detail.uids = append(*detail.uids, collector.textAt(tags, i))
	case "SDATE":
		*detail.sortDate = collector.text(tag.Value)
		*detail.sortDateTime = collector.text(findSubordinate(tags, i, "TIME"))
		*detail.sortDatePhrase = collector.subordinateText(tags, i, "PHRASE")
		*detail.sortDateTags = extensionTags(tags, i)
	case "SOUR":
		cite := parseSourceCitation(tags, i, tag.Level, collector)
		*detail.sourceCitations = append(*detail.sourceCitations, cite)
	case "OBJE":
		link := parseMediaLink(tags, i, tag.Level, collector)
		*detail.media = append(*detail.media, link)
	case "ASSO":
		assoc := parseAssociation(tags, i, collector)
		*detail.associations = append(*detail.associations, assoc)
	case "NOTE", "SNOTE":
		*detail.noteXRefs, *detail.inlineNotes, *detail.inlineNoteDetails = appendNote(
			tags, i, *detail.noteXRefs, *detail.inlineNotes, *detail.inlineNoteDetails, collector)
	case "HUSB", "WIFE":
		// FAMILY_EVENT_DETAIL: the spouse ages on a family event or family
		// attribute (maximal70.ged carries one under FAM.FACT). An
		// individual's events and attributes have no such position, so there
		// the tag is nonstandard.
		switch detail.owner {
		case individualOwner:
			collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
		case familyOwner:
			age, phrase := detail.husbandAge, detail.husbandPhrase
			spouseTags, ageTags := detail.husbandTags, detail.husbandAgeTags
			if tag.Tag == "WIFE" {
				age, phrase = detail.wifeAge, detail.wifePhrase
				spouseTags, ageTags = detail.wifeTags, detail.wifeAgeTags
			}
			*spouseTags = extensionTags(tags, i)
			if ageIdx := findSubordinateIndex(tags, i, "AGE"); ageIdx >= 0 {
				*age = collector.text(tags[ageIdx].Value)
				*phrase = collector.subordinateText(tags, ageIdx, "PHRASE")
				*ageTags = extensionTags(tags, ageIdx)
			}
		}
	default:
		if strings.HasPrefix(tag.Tag, "_") {
			// An extension with no typed field, kept with its subordinates
			// relative to the event or attribute line (#1009).
			*detail.tags = appendRelativeBlock(*detail.tags, tags, i, tag.Level-1)
		} else {
			collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
		}
	}
}

// parseDateValue parses the DATE at tags[i], with its PHRASE (7.0) — the
// date in prose — into a typed Date. A value spelled out in English
// (gedcom.ParseDateLenient) is parsed and reported as CodeNonStandardDate.
// When the payload does not parse, it reports the raw value (which stays in
// Tags), unless it is a 5.x date in an uninterpreted calendar
// (gedcom.ErrUninterpretedCalendar), and returns nil, unless a PHRASE
// carries the date.
//
// A PHRASE is kept whatever the value: beside a value that does not parse
// (including the empty DateValue 7.0 permits when a PHRASE carries the date),
// it yields a phrase-only Date — IsPhrase set, Original the raw value, no
// date components — so the phrase reaches the typed model. An empty value is
// valid there and is not reported. An empty PHRASE is ignored rather than
// assigned, because ParseDate itself fills Phrase for a parenthesized date
// phrase.
func parseDateValue(tags []*gedcom.Tag, i int, collector *diagnosticCollector) *gedcom.Date {
	tag := tags[i]
	value := collector.text(tag.Value)
	phrase := collector.subordinateText(tags, i, "PHRASE")
	parsed, readAs, err := gedcom.ParseDateLenient(value)
	if err == nil {
		if readAs != "" {
			collector.addNonStandardDate(tag.LineNumber, tag.Value, readAs)
		}
		if phrase != "" {
			parsed.Phrase = phrase
		}
		return parsed
	}
	// A date in the @#DROMAN@ or @#DUNKNOWN@ calendar is valid 5.5/5.5.1 the
	// library does not interpret; only 7.0, which has no such escape,
	// reports it (#1032).
	uninterpreted := errors.Is(err, gedcom.ErrUninterpretedCalendar) && collector.version != gedcom.Version70
	if (tag.Value != "" || phrase == "") && !uninterpreted {
		collector.addInvalidValue(tag.LineNumber, "DATE", tag.Value, err.Error())
	}
	if phrase == "" {
		return nil
	}
	return &gedcom.Date{Original: value, Calendar: gedcom.CalendarGregorian, Phrase: phrase, IsPhrase: true}
}

// parseEvent extracts an event from tags starting at eventIdx. A named
// event's payload other than "Y" becomes its Description (spec-interpretation
// policy SI-004).
func parseEvent(tags []*gedcom.Tag, eventIdx int, eventTag string, owner detailOwner, collector *diagnosticCollector) *gedcom.Event {
	collector.count()
	event := &gedcom.Event{
		Type:       gedcom.EventType(eventTag),
		LineNumber: tags[eventIdx].LineNumber,
	}

	// The event line's own payload, with its CONT/CONC lines folded in, is
	// the Description: the descriptor on a generic EVEN, and on a named event
	// whatever text an exporter puts there (FTM and Ancestry write census-row
	// detail on RESI, #734). The bare "Y" occurrence flag of a named event is
	// not a description: it sets Occurred (#865). A 7.0 "NO <tag>" carries
	// the event type as its payload, so it has neither.
	isNegative := tags[eventIdx].Tag == "NO"
	if !isNegative {
		payload := foldedValue(tags, eventIdx)
		if tags[eventIdx].Tag != string(gedcom.EventGeneric) && strings.TrimSpace(payload) == "Y" {
			event.Occurred = true
		} else {
			event.Description = collector.text(payload)
		}
	}

	baseLevel := tags[eventIdx].Level
	detail := eventDetailOf(event, owner)

	// Look for subordinate tags at baseLevel+1
	for i := eventIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "TYPE":
				event.EventTypeDetail = collector.textAt(tags, i)
			case "FAMC":
				if !parseEventFamilyLink(event, tags, i, tags[eventIdx].Tag, owner, collector) {
					parseEventDetailTag(&detail, tags, i, collector)
				}
			case "CONT", "CONC":
				// Folded into Description above. A NO assertion's payload is
				// an event type, which has no continuation.
				if isNegative {
					parseEventDetailTag(&detail, tags, i, collector)
				}
			default:
				// Everything else is EVENT_DETAIL, shared with parseAttribute.
				parseEventDetailTag(&detail, tags, i, collector)
			}
		}
	}

	return event
}

// parseEventFamilyLink types the FAMC at tags[famcIdx] beneath an
// individual's BIRT, CHR or ADOP event (the only events every version gives
// one), with the ADOP and PHRASE beneath it on an ADOP event. eventTag is the
// event line's own tag, so a 7.0 "NO BIRT" is not taken for a birth. It
// reports false for any other position, which the caller treats as an
// unknown tag.
func parseEventFamilyLink(event *gedcom.Event, tags []*gedcom.Tag, famcIdx int, eventTag string, owner detailOwner, collector *diagnosticCollector) bool {
	if owner != individualOwner || (eventTag != "BIRT" && eventTag != "CHR" && eventTag != "ADOP") {
		return false
	}
	event.FamilyXRef = tagToken(tags[famcIdx].Value)
	event.FamilyXRefTags = extensionTags(tags, famcIdx)
	if eventTag == "ADOP" {
		if adopIdx := findSubordinateIndex(tags, famcIdx, "ADOP"); adopIdx >= 0 {
			event.AdoptedBy = collector.text(tags[adopIdx].Value)
			event.AdoptedByPhrase = collector.subordinateText(tags, adopIdx, "PHRASE")
			event.AdoptedByTags = extensionTags(tags, adopIdx)
		}
	}
	return true
}

// parseEventAddress extracts an address structure from tags starting at addrIdx.
// The ADDR payload and its CONT/CONC lines fill Full; ADR1-ADR3 fill Line1-Line3
// alone, so neither overwrites the other. ADDR's extension subtags, with their
// subordinates, are returned apart at levels relative to ADDR, for the owner's
// AddressTags: Address stays comparable (#1081).
//
//nolint:gocyclo // Child-tag parsing handles many tag types, plus the MaxValues stop
func parseEventAddress(tags []*gedcom.Tag, addrIdx, baseLevel int, collector *diagnosticCollector) (*gedcom.Address, []*gedcom.Tag) {
	// A payload already folded into one value (Tags rewritten by the
	// converter, #772) drops its leading empty lines, as the CONT case below
	// does for the same lines unfolded. A value read from a line has none.
	addr := &gedcom.Address{
		Full: strings.TrimLeft(collector.text(tags[addrIdx].Value), "\n"),
	}
	var extensions []*gedcom.Tag

	// Look for subordinate tags at baseLevel+1
	for i := addrIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "ADR1":
				addr.Line1 = collector.textAt(tags, i)
			case "ADR2":
				addr.Line2 = collector.textAt(tags, i)
			case "ADR3":
				addr.Line3 = collector.textAt(tags, i)
			case "CITY":
				addr.City = collector.textAt(tags, i)
			case "STAE":
				addr.State = collector.textAt(tags, i)
			case "POST":
				addr.PostalCode = collector.textAt(tags, i)
			case "CTRY":
				addr.Country = collector.textAt(tags, i)
			case "CONT":
				// Continue the payload on the next line. Not foldContinuation: an
				// empty first line takes the value directly, with no leading
				// newline.
				if addr.Full != "" {
					addr.Full += "\n" + collector.text(tag.Value)
				} else {
					addr.Full = collector.text(tag.Value)
				}
			case "CONC":
				addr.Full += collector.text(tag.Value)
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					extensions = appendRelativeBlock(extensions, tags, i, baseLevel)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return addr, extensions
}

// parsePlaceDetail extracts a place structure with optional coordinates from tags starting at placIdx.
//
//nolint:gocyclo // Child-tag parsing handles many tag types, plus the MaxValues stop
func parsePlaceDetail(tags []*gedcom.Tag, placIdx, baseLevel int, collector *diagnosticCollector) *gedcom.PlaceDetail {
	place := &gedcom.PlaceDetail{
		Name: collector.textAt(tags, placIdx),
	}

	// Look for subordinate tags at baseLevel+1
	for i := placIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "FORM":
				place.Form = collector.textAt(tags, i)
			case "MAP":
				place.Coordinates = parseCoordinates(tags, i, tag.Level, collector)
				place.CoordinatesTags = extensionTags(tags, i)
			case "EXID":
				place.ExternalIDs = append(place.ExternalIDs, parseExternalID(tags, i, collector))
				place.ExternalIDTags = alignedtags.Append(place.ExternalIDTags, len(place.ExternalIDs), extensionTags(tags, i))
			case "NOTE", "SNOTE":
				place.NoteXRefs, place.InlineNotes, place.InlineNoteDetails = appendNote(
					tags, i, place.NoteXRefs, place.InlineNotes, place.InlineNoteDetails, collector)
			case "LANG":
				place.Language = collector.text(tag.Value)
			case "TRAN":
				place.Translations = append(place.Translations, &gedcom.PlaceTranslation{
					Value:    collector.textAt(tags, i),
					Language: collector.text(findSubordinate(tags, i, "LANG")),
				})
				place.TranslationTags = alignedtags.Append(place.TranslationTags, len(place.Translations), extensionTags(tags, i))
			case "FONE":
				place.Phonetic = append(place.Phonetic, parsePlaceVariation(tags, i, collector))
				place.PhoneticTags = alignedtags.Append(place.PhoneticTags, len(place.Phonetic), extensionTags(tags, i))
			case "ROMN":
				place.Romanized = append(place.Romanized, parsePlaceVariation(tags, i, collector))
				place.RomanizedTags = alignedtags.Append(place.RomanizedTags, len(place.Romanized), extensionTags(tags, i))
			case "SOUR":
				// The 5.5 citation of the place name, kept raw and reported
				// in a document declaring another version (#730).
				collector.addUnknownTagOutside55(tag)
			case "CONT", "CONC":
				// Folded into Name above.
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					// Kept with its subordinates relative to PLAC (#1105).
					place.Tags = appendRelativeBlock(place.Tags, tags, i, baseLevel)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return place
}

// parsePlaceVariation extracts a GEDCOM 5.5.1 FONE or ROMN place-name
// variation, with its TYPE, from the tag at varIdx.
func parsePlaceVariation(tags []*gedcom.Tag, varIdx int, collector *diagnosticCollector) *gedcom.PlaceVariation {
	return &gedcom.PlaceVariation{
		Value: collector.textAt(tags, varIdx),
		Type:  collector.subordinateText(tags, varIdx, "TYPE"),
	}
}

// parseCoordinates extracts geographic coordinates from tags starting at mapIdx.
func parseCoordinates(tags []*gedcom.Tag, mapIdx, baseLevel int, collector *diagnosticCollector) *gedcom.Coordinates {
	coords := &gedcom.Coordinates{}

	// Look for subordinate tags at baseLevel+1
	for i := mapIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "LATI":
				coords.Latitude = collector.text(tag.Value)
				validateCoordinate(tag, gedcom.ParseLatitude, collector)
			case "LONG":
				coords.Longitude = collector.text(tag.Value)
				validateCoordinate(tag, gedcom.ParseLongitude, collector)
			default:
				if !strings.HasPrefix(tag.Tag, "_") {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return coords
}

// validateCoordinate records a diagnostic when a LATI or LONG value is present
// but parse rejects it. The raw value is retained by the caller either way
// (ADR 0003): the diagnostic is the signal, not a dropped value.
//
// parse is gedcom.ParseLatitude or gedcom.ParseLongitude, so a swapped axis
// ("LATI E42.3601") is reported here rather than staying silent until some
// caller reaches Coordinates.AsDecimal — which a caller parsing one component
// at a time never does.
func validateCoordinate(tag *gedcom.Tag, parse func(string) (float64, error), collector *diagnosticCollector) {
	if tag.Value == "" {
		return
	}
	if _, err := parse(tag.Value); err != nil {
		collector.addInvalidValue(tag.LineNumber, tag.Tag, tag.Value, err.Error())
	}
}

// parseAttribute extracts an attribute from tags starting at attrIdx.
func parseAttribute(tags []*gedcom.Tag, attrIdx int, attrTag string, owner detailOwner, collector *diagnosticCollector) *gedcom.Attribute {
	collector.count()
	attr := &gedcom.Attribute{
		Type:       gedcom.AttributeType(attrTag),
		Value:      collector.text(foldedValue(tags, attrIdx)),
		LineNumber: tags[attrIdx].LineNumber,
	}

	baseLevel := tags[attrIdx].Level
	detail := eventDetailOfAttribute(attr, owner)

	// Look for subordinate tags at baseLevel+1
	for i := attrIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "TYPE":
				attr.TypeDetail = collector.textAt(tags, i)
			case "CONT", "CONC":
				// Folded into Value above.
			default:
				// Everything else is EVENT_DETAIL, shared with parseEvent.
				parseEventDetailTag(&detail, tags, i, collector)
			}
		}
	}

	return attr
}

// ldsOrdinanceType maps a GEDCOM tag to its LDSOrdinanceType.
func ldsOrdinanceType(tag string) gedcom.LDSOrdinanceType {
	switch tag {
	case "BAPL":
		return gedcom.LDSBaptism
	case "CONL":
		return gedcom.LDSConfirmation
	case "ENDL":
		return gedcom.LDSEndowment
	case "INIL":
		return gedcom.LDSInitiatory
	case "SLGC":
		return gedcom.LDSSealingChild
	case "SLGS":
		return gedcom.LDSSealingSpouse
	default:
		return gedcom.LDSOrdinanceType(tag)
	}
}

// parseLDSOrdinance extracts an LDS ordinance from tags starting at ordIdx.
func parseLDSOrdinance(tags []*gedcom.Tag, ordIdx int, ordType gedcom.LDSOrdinanceType, collector *diagnosticCollector) *gedcom.LDSOrdinance {
	collector.count()
	ord := &gedcom.LDSOrdinance{
		Type: ordType,
	}

	baseLevel := tags[ordIdx].Level

	// Look for subordinate tags at baseLevel+1
	for i := ordIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "DATE":
				ord.Date = collector.text(tag.Value)
				ord.DateTime = collector.text(findSubordinate(tags, i, "TIME"))
				ord.DateTags = extensionTags(tags, i)
				if parsed := parseDateValue(tags, i, collector); parsed != nil {
					ord.ParsedDate = parsed
				}
			case "TEMP":
				ord.Temple = collector.textAt(tags, i)
			case "PLAC":
				ord.Place = collector.textAt(tags, i)
				ord.PlaceDetail = parsePlaceDetail(tags, i, tag.Level, collector)
			case "STAT":
				ord.Status = collector.text(tag.Value)
				ord.StatusTags = extensionTags(tags, i)
				if dateIdx := findSubordinateIndex(tags, i, "DATE"); dateIdx >= 0 {
					ord.StatusDate = collector.text(tags[dateIdx].Value)
					ord.StatusTime = collector.text(findSubordinate(tags, dateIdx, "TIME"))
					ord.StatusDateTags = extensionTags(tags, dateIdx)
				}
			case "FAMC":
				ord.FamilyXRef = tagToken(tag.Value)
			case "NOTE", "SNOTE":
				ord.NoteXRefs, ord.InlineNotes, ord.InlineNoteDetails = appendNote(
					tags, i, ord.NoteXRefs, ord.InlineNotes, ord.InlineNoteDetails, collector)
			case "SOUR":
				ord.SourceCitations = append(ord.SourceCitations, parseSourceCitation(tags, i, tag.Level, collector))
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					// Kept with its subordinates relative to the ordinance (#1105).
					ord.Tags = appendRelativeBlock(ord.Tags, tags, i, baseLevel)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return ord
}

// parseFamily converts record tags to a Family entity.
//
//nolint:gocyclo // GEDCOM parsing inherently requires handling many tag types
func parseFamily(record *gedcom.Record, collector *diagnosticCollector) *gedcom.Family {
	fam := &gedcom.Family{
		XRef: record.XRef,
		Tags: record.Tags,
	}

	for i := 0; i < len(record.Tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := record.Tags[i]
		if tag.Level != 1 {
			continue
		}

		switch tag.Tag {
		case "HUSB":
			fam.Husband = tagToken(tag.Value)
			fam.HusbandPhrase = collector.subordinateText(record.Tags, i, "PHRASE")
			fam.HusbandTags = extensionTags(record.Tags, i)

		case "WIFE":
			fam.Wife = tagToken(tag.Value)
			fam.WifePhrase = collector.subordinateText(record.Tags, i, "PHRASE")
			fam.WifeTags = extensionTags(record.Tags, i)

		case "CHIL":
			child := tagToken(tag.Value)
			fam.Children = append(fam.Children, child)
			father := collector.text(tagToken(findSubordinate(record.Tags, i, "_FREL")))
			mother := collector.text(tagToken(findSubordinate(record.Tags, i, "_MREL")))
			if father != "" || mother != "" {
				fam.ChildLinks = append(fam.ChildLinks,
					gedcom.ChildLink{XRef: child, FatherRelation: father, MotherRelation: mother})
			}
			if ext := childExtensionTags(record.Tags, i); ext != nil {
				fam.ChildExtensions = append(fam.ChildExtensions, gedcom.ChildExtension{XRef: child, Tags: ext})
			}

		case "NCHI", "FACT":
			attr := parseAttribute(record.Tags, i, tag.Tag, familyOwner, collector)
			fam.Attributes = append(fam.Attributes, attr)

		case "MARR", "DIV", "ENGA", "ANUL", "MARB", "MARC", "MARL", "MARS", "DIVF", "CENS", "RESI", "EVEN":
			event := parseEvent(record.Tags, i, tag.Tag, familyOwner, collector)
			fam.Events = append(fam.Events, event)

		case "NO":
			// GEDCOM 7.0: NO tag indicates event did not occur
			// tag.Value contains the event type (e.g., "MARR", "DIV")
			if strings.TrimSpace(tag.Value) == "" {
				collector.addInvalidValue(tag.LineNumber, "NO", tag.Value, "missing event type")
				continue
			}
			event := parseEvent(record.Tags, i, tag.Value, familyOwner, collector)
			event.IsNegative = true
			fam.Events = append(fam.Events, event)

		case "SLGS":
			ord := parseLDSOrdinance(record.Tags, i, ldsOrdinanceType(tag.Tag), collector)
			fam.LDSOrdinances = append(fam.LDSOrdinances, ord)

		case "SOUR":
			cite := parseSourceCitation(record.Tags, i, tag.Level, collector)
			fam.SourceCitations = append(fam.SourceCitations, cite)

		case "NOTE", "SNOTE":
			fam.NoteXRefs, fam.InlineNotes, fam.InlineNoteDetails = appendNote(
				record.Tags, i, fam.NoteXRefs, fam.InlineNotes, fam.InlineNoteDetails, collector)

		case "OBJE":
			link := parseMediaLink(record.Tags, i, tag.Level, collector)
			fam.Media = append(fam.Media, link)

		case "CHAN":
			fam.ChangeDate = parseChangeDate(record.Tags, i, collector)

		case "CREA":
			fam.CreationDate = parseChangeDate(record.Tags, i, collector)

		case "REFN":
			fam.RefNumbers = append(fam.RefNumbers, parseRefNumber(record.Tags, i, collector))
			fam.RefNumberTags = alignedtags.Append(fam.RefNumberTags, len(fam.RefNumbers), extensionTags(record.Tags, i))

		case "UID", "_UID":
			fam.UIDs = append(fam.UIDs, collector.textAt(record.Tags, i))

		case "EXID":
			fam.ExternalIDs = append(fam.ExternalIDs, parseExternalID(record.Tags, i, collector))
			fam.ExternalIDTags = alignedtags.Append(fam.ExternalIDTags, len(fam.ExternalIDs), extensionTags(record.Tags, i))

		case "RESN":
			fam.Restriction = collector.text(tag.Value)

		case "ASSO":
			// GEDCOM 7.0; typed whatever the version, as an event's ASSO is.
			fam.Associations = append(fam.Associations, parseAssociation(record.Tags, i, collector))

		case "SUBM", "RIN":
			// Known tags not yet parsed into typed fields; the raw tags remain
			// on Family.Tags (ADR 0003). Recognizing them keeps UNKNOWN_TAG
			// meaning "nonstandard tag" for callers who filter on it (#375).
			// RIN is the 5.5/5.5.1 automated record ID every record may carry
			// (#730).
			// FACT is deliberately absent: like the INDI side (issue #386) it
			// now decodes into Family.Attributes, so its own substructures are
			// walked and can be diagnosed (issue #448).

		default:
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return fam
}

//nolint:gocyclo // Source parsing requires handling many tag types
func parseSource(record *gedcom.Record, collector *diagnosticCollector) *gedcom.Source {
	src := &gedcom.Source{
		XRef: record.XRef,
		Tags: record.Tags,
	}

	for i := 0; i < len(record.Tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := record.Tags[i]
		if tag.Level != 1 {
			continue
		}

		switch tag.Tag {
		case "TITL":
			src.Title = collector.text(foldedValue(record.Tags, i))
			src.TitleTags = extensionTags(record.Tags, i)
		case "AUTH":
			src.Author = collector.text(foldedValue(record.Tags, i))
			src.AuthorTags = extensionTags(record.Tags, i)
		case "PUBL":
			src.Publication = collector.text(foldedValue(record.Tags, i))
			src.PublicationTags = extensionTags(record.Tags, i)
		case "ABBR":
			src.Abbreviation = collector.textAt(record.Tags, i)
		case "TEXT":
			src.Text = collector.text(foldedValue(record.Tags, i))
			src.TextMIME, src.TextLanguage, src.TextTags = parseTextQualifiers(record.Tags, i, collector)
		case "DATA":
			src.Data = parseSourceData(record.Tags, i, collector)
		case "REPO":
			src.RepositoryLinks = append(src.RepositoryLinks, parseSourceRepositoryLink(record.Tags, i, collector))
		case "NOTE", "SNOTE":
			src.NoteXRefs, src.InlineNotes, src.InlineNoteDetails = appendNote(
				record.Tags, i, src.NoteXRefs, src.InlineNotes, src.InlineNoteDetails, collector)
		case "OBJE":
			link := parseMediaLink(record.Tags, i, tag.Level, collector)
			src.Media = append(src.Media, link)
		case "CHAN":
			src.ChangeDate = parseChangeDate(record.Tags, i, collector)
		case "CREA":
			src.CreationDate = parseChangeDate(record.Tags, i, collector)
		case "REFN":
			src.RefNumbers = append(src.RefNumbers, parseRefNumber(record.Tags, i, collector))
			src.RefNumberTags = alignedtags.Append(src.RefNumberTags, len(src.RefNumbers), extensionTags(record.Tags, i))
		case "UID", "_UID":
			src.UIDs = append(src.UIDs, collector.textAt(record.Tags, i))
		case "EXID":
			src.ExternalIDs = append(src.ExternalIDs, parseExternalID(record.Tags, i, collector))
			src.ExternalIDTags = alignedtags.Append(src.ExternalIDTags, len(src.ExternalIDs), extensionTags(record.Tags, i))
		case "RIN":
			// Known tag not yet parsed into a typed field (#730)
		default:
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return src
}

// parseTextQualifiers reads the GEDCOM 7.0 MIME and LANG qualifiers of the
// TEXT tag at textIdx, and its extension subtags with their subordinates at
// levels relative to TEXT (#1081), diagnosing any other non-continuation
// subordinate.
func parseTextQualifiers(tags []*gedcom.Tag, textIdx int, collector *diagnosticCollector) (mime, lang string, extensions []*gedcom.Tag) {
	baseLevel := tags[textIdx].Level
	for i := textIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level != baseLevel+1 {
			continue
		}
		switch tag.Tag {
		case "CONT", "CONC":
			// Folded into the value by the caller.
		case "MIME":
			mime = collector.text(tag.Value)
		case "LANG":
			lang = collector.text(tag.Value)
		default:
			if strings.HasPrefix(tag.Tag, "_") {
				extensions = appendRelativeBlock(extensions, tags, i, baseLevel)
			} else {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}
	return mime, lang, extensions
}

// parseSourceData extracts the DATA substructure of a source record starting
// at dataIdx: the events recorded (EVEN, each with DATE and PLAC), the
// responsible agency (AGNC), and notes.
func parseSourceData(tags []*gedcom.Tag, dataIdx int, collector *diagnosticCollector) *gedcom.SourceData {
	baseLevel := tags[dataIdx].Level
	data := &gedcom.SourceData{}

	for i := dataIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level != baseLevel+1 {
			continue
		}
		switch tag.Tag {
		case "EVEN":
			event, dateTags := parseSourceDataEvent(tags, i, collector)
			data.Events = append(data.Events, event)
			data.EventTags = alignedtags.Append(data.EventTags, len(data.Events), extensionTags(tags, i))
			data.EventDateTags = alignedtags.Append(data.EventDateTags, len(data.Events), dateTags)
		case "AGNC":
			data.Agency = collector.textAt(tags, i)
		case "NOTE", "SNOTE":
			data.NoteXRefs, data.InlineNotes, data.InlineNoteDetails = appendNote(
				tags, i, data.NoteXRefs, data.InlineNotes, data.InlineNoteDetails, collector)
		default:
			if strings.HasPrefix(tag.Tag, "_") {
				// Kept with its subordinates relative to DATA (#1105).
				data.Tags = appendRelativeBlock(data.Tags, tags, i, baseLevel)
			} else {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return data
}

// parseSourceDataEvent extracts one DATA.EVEN substructure of a source record
// starting at evenIdx: the recorded event types, the period (DATE, with its
// GEDCOM 7.0 PHRASE) and the jurisdiction (PLAC) they cover. DATE's extension
// subtags are returned apart, at levels relative to DATE, for
// SourceData.EventDateTags: SourceDataEvent stays comparable (#1111).
func parseSourceDataEvent(
	tags []*gedcom.Tag, evenIdx int, collector *diagnosticCollector,
) (event *gedcom.SourceDataEvent, dateTags []*gedcom.Tag) {
	baseLevel := tags[evenIdx].Level
	event = &gedcom.SourceDataEvent{Types: collector.text(tags[evenIdx].Value)}

	for i := evenIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level != baseLevel+1 {
			continue
		}
		switch tag.Tag {
		case "DATE":
			event.Date = collector.text(tag.Value)
			event.DatePhrase = collector.subordinateText(tags, i, "PHRASE")
			dateTags = extensionTags(tags, i)
		case "PLAC":
			event.PlaceDetail = parsePlaceDetail(tags, i, tag.Level, collector)
		default:
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return event, dateTags
}

// parseSourceRepositoryLink extracts the structured REPO link of a source from
// tags starting at repoIdx. The REPO substructure may carry a repository XRef
// (or an inline repository by NAME), CALN call numbers (each with an optional
// MEDI media type), and NOTE subordinates.
func parseSourceRepositoryLink(tags []*gedcom.Tag, repoIdx int, collector *diagnosticCollector) *gedcom.SourceRepositoryLink {
	link := &gedcom.SourceRepositoryLink{}

	repoTag := tags[repoIdx]
	baseLevel := repoTag.Level

	if repoTag.Value != "" {
		link.XRef = tagToken(repoTag.Value)
	} else {
		// No XRef value: this is an inline repository referenced by name.
		link.Inline = &gedcom.InlineRepository{}
	}

	for i := repoIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level != baseLevel+1 {
			continue
		}
		switch tag.Tag {
		case "NAME":
			// A NAME subordinate denotes an inline repository. If the REPO tag
			// already carried an XRef value, the record is malformed (XRef and
			// inline name are mutually exclusive); keep the XRef as canonical
			// and ignore the stray NAME rather than populate both fields.
			if link.XRef == "" {
				if link.Inline == nil {
					link.Inline = &gedcom.InlineRepository{}
				}
				link.Inline.Name = collector.textAt(tags, i)
			}
		case "CALN":
			caln, mediTags := parseCallNumber(tags, i, collector)
			link.CallNumbers = append(link.CallNumbers, caln)
			link.CallNumberTags = alignedtags.Append(link.CallNumberTags, len(link.CallNumbers), extensionTags(tags, i))
			link.CallNumberMediaTypeTags = alignedtags.Append(link.CallNumberMediaTypeTags, len(link.CallNumbers), mediTags)
		case "NOTE", "SNOTE":
			link.NoteXRefs, link.InlineNotes, link.InlineNoteDetails = appendNote(
				tags, i, link.NoteXRefs, link.InlineNotes, link.InlineNoteDetails, collector)
		default:
			if strings.HasPrefix(tag.Tag, "_") {
				// Kept with its subordinates relative to REPO (#1105).
				link.Tags = appendRelativeBlock(link.Tags, tags, i, baseLevel)
			} else {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return link
}

// parseCallNumber extracts one CALN entry of a REPO link, starting at calnIdx,
// together with its MEDI media type and (GEDCOM 7.0) the PHRASE under MEDI.
// MEDI and PHRASE are the only substructures any supported GEDCOM version
// defines under CALN, each 0:1; the first of each is typed, and anything else
// stays in the raw tags. MEDI's extension subtags are returned apart, at
// levels relative to MEDI, for SourceRepositoryLink.CallNumberMediaTypeTags:
// CallNumber stays comparable (#1111).
func parseCallNumber(
	tags []*gedcom.Tag, calnIdx int, collector *diagnosticCollector,
) (caln *gedcom.CallNumber, mediTags []*gedcom.Tag) {
	caln = &gedcom.CallNumber{Value: collector.textAt(tags, calnIdx)}
	if mediIdx := findSubordinateIndex(tags, calnIdx, "MEDI"); mediIdx >= 0 {
		caln.MediaType = collector.text(tags[mediIdx].Value)
		caln.MediaPhrase = collector.subordinateText(tags, mediIdx, "PHRASE")
		mediTags = extensionTags(tags, mediIdx)
	}
	return caln, mediTags
}

// findSubordinate returns the value of the first direct child tag of the tag at
// parentIdx that matches name, or "" if none exists.
func findSubordinate(tags []*gedcom.Tag, parentIdx int, name string) string {
	if idx := findSubordinateIndex(tags, parentIdx, name); idx >= 0 {
		return tags[idx].Value
	}
	return ""
}

// findSubordinateIndex returns the index of the first direct child tag of the
// tag at parentIdx that matches name, or -1 if none exists.
func findSubordinateIndex(tags []*gedcom.Tag, parentIdx int, name string) int {
	parentLevel := tags[parentIdx].Level
	for i := parentIdx + 1; i < len(tags); i++ {
		tag := tags[i]
		if tag.Level <= parentLevel {
			break
		}
		if tag.Level == parentLevel+1 && tag.Tag == name {
			return i
		}
	}
	return -1
}

// parseChangeDate extracts a change date structure from tags starting at chanIdx.
// Used for both CHAN (change date) and CREA (creation date) tags.
func parseChangeDate(tags []*gedcom.Tag, chanIdx int, collector *diagnosticCollector) *gedcom.ChangeDate {
	cd := &gedcom.ChangeDate{}

	baseLevel := tags[chanIdx].Level

	// Look for subordinate tags at baseLevel+1
	for i := chanIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "DATE":
				cd.Date = collector.text(tag.Value)
				cd.DateTags = extensionTags(tags, i)
				// Look for TIME subordinate at baseLevel+2
				for j := i + 1; j < len(tags); j++ {
					timeTag := tags[j]
					if timeTag.Level <= baseLevel+1 {
						break
					}
					if timeTag.Level == baseLevel+2 && timeTag.Tag == "TIME" {
						cd.Time = collector.text(timeTag.Value)
						break
					}
				}
			case "NOTE", "SNOTE":
				cd.NoteXRefs, cd.InlineNotes, cd.InlineNoteDetails = appendNote(
					tags, i, cd.NoteXRefs, cd.InlineNotes, cd.InlineNoteDetails, collector)
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					// Kept with its subordinates relative to CHAN or CREA (#1105).
					cd.Tags = appendRelativeBlock(cd.Tags, tags, i, baseLevel)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return cd
}

// parseSubmitter converts record tags to a Submitter entity.
//
//nolint:gocyclo // GEDCOM parsing inherently requires handling many tag types
func parseSubmitter(record *gedcom.Record, collector *diagnosticCollector) *gedcom.Submitter {
	subm := &gedcom.Submitter{
		XRef: record.XRef,
		Tags: record.Tags,
	}

	for i := 0; i < len(record.Tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := record.Tags[i]
		if tag.Level != 1 {
			continue
		}

		switch tag.Tag {
		case "NAME":
			subm.Name = collector.textAt(record.Tags, i)

		case "ADDR":
			subm.Address, subm.AddressTags = parseEventAddress(record.Tags, i, tag.Level, collector)

		case "PHON":
			subm.Phone = append(subm.Phone, collector.textAt(record.Tags, i))

		case "EMAIL":
			subm.Email = append(subm.Email, collector.textAt(record.Tags, i))

		case "FAX":
			subm.Fax = append(subm.Fax, collector.textAt(record.Tags, i))

		case "WWW":
			subm.Website = append(subm.Website, collector.textAt(record.Tags, i))

		case "OBJE":
			subm.Media = append(subm.Media, parseMediaLink(record.Tags, i, tag.Level, collector))

		case "LANG":
			subm.Language = append(subm.Language, collector.text(tag.Value))

		case "NOTE", "SNOTE":
			subm.NoteXRefs, subm.InlineNotes, subm.InlineNoteDetails = appendNote(
				record.Tags, i, subm.NoteXRefs, subm.InlineNotes, subm.InlineNoteDetails, collector)

		case "EXID":
			subm.ExternalIDs = append(subm.ExternalIDs, parseExternalID(record.Tags, i, collector))
			subm.ExternalIDTags = alignedtags.Append(subm.ExternalIDTags, len(subm.ExternalIDs), extensionTags(record.Tags, i))

		case "CHAN":
			subm.ChangeDate = parseChangeDate(record.Tags, i, collector)

		case "CREA":
			subm.CreationDate = parseChangeDate(record.Tags, i, collector)

		case "REFN":
			subm.RefNumbers = append(subm.RefNumbers, parseRefNumber(record.Tags, i, collector))
			subm.RefNumberTags = alignedtags.Append(subm.RefNumberTags, len(subm.RefNumbers), extensionTags(record.Tags, i))

		case "UID", "_UID":
			subm.UIDs = append(subm.UIDs, collector.textAt(record.Tags, i))

		case "RIN", "RFN":
			// Known tags not yet parsed into typed fields. RFN is 5.5/5.5.1
			// (#730).

		default:
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return subm
}

// parseSubmission converts record tags to a Submission entity (SUBN, GEDCOM
// 5.5 and 5.5.1).
func parseSubmission(record *gedcom.Record, collector *diagnosticCollector) *gedcom.Submission {
	subn := &gedcom.Submission{
		XRef: record.XRef,
		Tags: record.Tags,
	}

	for i := 0; i < len(record.Tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := record.Tags[i]
		if tag.Level != 1 {
			continue
		}

		switch tag.Tag {
		case "SUBM":
			subn.SubmitterXRef = tagToken(tag.Value)

		case "FAMF":
			subn.FamilyFileName = collector.textAt(record.Tags, i)

		case "TEMP":
			subn.TempleCode = collector.textAt(record.Tags, i)

		case "ANCE":
			subn.AncestorGenerations = collector.textAt(record.Tags, i)

		case "DESC":
			subn.DescendantGenerations = collector.textAt(record.Tags, i)

		case "ORDI":
			subn.OrdinanceProcessFlag = collector.text(tag.Value)

		case "RIN":
			subn.AutomatedRecordID = collector.textAt(record.Tags, i)

		case "NOTE":
			subn.NoteXRefs, subn.InlineNotes = appendRecordNote(record.Tags, i, subn.NoteXRefs, subn.InlineNotes, collector)

		case "CHAN":
			subn.ChangeDate = parseChangeDate(record.Tags, i, collector)

		default:
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return subn
}

// parseRepository converts record tags to a Repository entity.
//
//nolint:gocyclo // GEDCOM parsing inherently requires handling many tag types
func parseRepository(record *gedcom.Record, collector *diagnosticCollector) *gedcom.Repository {
	repo := &gedcom.Repository{
		XRef: record.XRef,
		Tags: record.Tags,
	}

	for i := 0; i < len(record.Tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := record.Tags[i]
		if tag.Level != 1 {
			continue
		}

		switch tag.Tag {
		case "NAME":
			repo.Name = collector.textAt(record.Tags, i)

		case "ADDR":
			repo.Address, repo.AddressTags = parseEventAddress(record.Tags, i, tag.Level, collector)

		case "PHON":
			repo.Phone = append(repo.Phone, collector.textAt(record.Tags, i))

		case "EMAIL":
			repo.Email = append(repo.Email, collector.textAt(record.Tags, i))

		case "FAX":
			repo.Fax = append(repo.Fax, collector.textAt(record.Tags, i))

		case "WWW":
			repo.Website = append(repo.Website, collector.textAt(record.Tags, i))

		case "NOTE", "SNOTE":
			repo.NoteXRefs, repo.InlineNotes, repo.InlineNoteDetails = appendNote(
				record.Tags, i, repo.NoteXRefs, repo.InlineNotes, repo.InlineNoteDetails, collector)

		case "EXID":
			repo.ExternalIDs = append(repo.ExternalIDs, parseExternalID(record.Tags, i, collector))
			repo.ExternalIDTags = alignedtags.Append(repo.ExternalIDTags, len(repo.ExternalIDs), extensionTags(record.Tags, i))

		case "CHAN":
			repo.ChangeDate = parseChangeDate(record.Tags, i, collector)

		case "CREA":
			repo.CreationDate = parseChangeDate(record.Tags, i, collector)

		case "REFN":
			repo.RefNumbers = append(repo.RefNumbers, parseRefNumber(record.Tags, i, collector))
			repo.RefNumberTags = alignedtags.Append(repo.RefNumberTags, len(repo.RefNumbers), extensionTags(record.Tags, i))

		case "UID", "_UID":
			repo.UIDs = append(repo.UIDs, collector.textAt(record.Tags, i))

		case "RIN":
			// Known tag not yet parsed into a typed field. RIN is 5.5/5.5.1
			// (#730).

		default:
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return repo
}

// foldContinuation folds a CONT/CONC continuation tag into the builder b:
// CONT writes a newline followed by the value, CONC writes the value directly.
// Any other tag is a no-op. Writing into a single builder keeps folding O(n)
// across a run of continuation lines. Callers that special-case an empty base
// (parseEventAddress) intentionally do not use this.
func foldContinuation(b *strings.Builder, tag *gedcom.Tag) {
	switch tag.Tag {
	case "CONT":
		b.WriteString("\n")
		b.WriteString(tag.Value)
	case "CONC":
		b.WriteString(tag.Value)
	}
}

// appendRecordNote classifies a record-level NOTE tag at noteIdx and appends it
// to the appropriate slice. A pointer-shaped value (e.g. "@N1@") is an XRef to a
// shared NOTE/SNOTE record and is appended to xrefs. Any other value is inline
// note text and is appended to inline, with subordinate CONT/CONC lines folded
// in (CONT joins with a newline, CONC concatenates).
//
// It returns the updated xrefs and inline slices.
func appendRecordNote(
	tags []*gedcom.Tag, noteIdx int, xrefs, inline []string, collector *diagnosticCollector,
) (newXRefs, newInline []string) {
	ptr, text := pointerOrText(tags, noteIdx, collector)
	if ptr != "" {
		return append(xrefs, ptr), inline
	}
	return xrefs, append(inline, text)
}

// voidXRef is the GEDCOM 7.0 null pointer, which gedcom.IsPointerXRef rejects.
const voidXRef = "@VOID@"

// pointerOrText reads the payload of tags[idx], a line whose value is either
// an XRef pointer or text (NOTE, and the 5.5/5.5.1 SOUR citation), returning
// exactly one of ptr or text non-empty (both empty for an empty value).
//
// The pointer test runs on the trimmed value, and only a value that passes
// it is stored trimmed. "1 NOTE  @N1@" is a padded pointer (#426 keeps every
// space past the delimiter), and testing the raw value would classify it as
// text, silently dropping the link. Text keeps its raw value, because there a
// leading space is payload, with its CONT/CONC lines folded in; a pointer
// takes no continuation lines, so there is nothing to fold.
//
// "@VOID@", the GEDCOM 7.0 null pointer, fails the pointer test but is a
// pointer here, not text, in every version: in 7.0 "SNOTE @VOID@" and
// "SOUR @VOID@" are void links, written back as such; 5.5 and 5.5.1 do not
// reserve it, so there it is an ordinary identifier, whose pointer
// Document.IsRecordPointer resolves against a record named @VOID@.
//
// A GEDCOM 7.0 NOTE is the exception to the trim: its payload is text, and
// in the 7.0 grammar a value that does not begin with "@" is text, which the
// 7.0 escape rule (a leading "@" doubled) cannot otherwise protect. So a
// 7.0 NOTE drops only trailing whitespace before the pointer test, and
// "1 NOTE  @I1@ " reads back as the text " @I1@ " (#1022). SNOTE, whose 7.0
// payload is only a pointer, keeps the full trim.
func pointerOrText(tags []*gedcom.Tag, idx int, collector *diagnosticCollector) (ptr, text string) {
	p := tagToken(tags[idx].Value)
	if tags[idx].Tag == "NOTE" && collector != nil && collector.textVersion == gedcom.Version70 {
		p = strings.TrimRightFunc(tags[idx].Value, unicode.IsSpace)
	}
	if p == voidXRef || collector.isPointer(p) {
		return p, ""
	}
	return "", collector.text(foldedValue(tags, idx))
}

// appendNote is appendRecordNote for an owner that types the substructures
// of its inline notes: an inline note's MIME, LANG, TRAN and SOUR are read
// into details by appendInlineNoteDetail.
func appendNote(
	tags []*gedcom.Tag, noteIdx int, xrefs, inline []string, details []*gedcom.InlineNoteDetail,
	collector *diagnosticCollector,
) (newXRefs, newInline []string, newDetails []*gedcom.InlineNoteDetail) {
	n := len(inline)
	xrefs, inline = appendRecordNote(tags, noteIdx, xrefs, inline, collector)
	if len(inline) > n {
		details = appendInlineNoteDetail(details, n, tags, noteIdx, collector)
	}
	return xrefs, inline, details
}

// appendInlineNoteDetail reads the MIME, LANG, TRAN and SOUR beneath the
// inline NOTE at tags[noteIdx], the owner's InlineNotes[note], and its
// extension subtags (#1105), and stores them as details[note]. A note without
// any leaves details as it is; one with some first pads details with nil so
// its entries line up with InlineNotes.
func appendInlineNoteDetail(
	details []*gedcom.InlineNoteDetail, note int, tags []*gedcom.Tag, noteIdx int, collector *diagnosticCollector,
) []*gedcom.InlineNoteDetail {
	var detail *gedcom.InlineNoteDetail
	baseLevel := tags[noteIdx].Level
	for i := noteIdx + 1; i < len(tags) && tags[i].Level > baseLevel; i++ {
		tag := tags[i]
		if tag.Level != baseLevel+1 || !isInlineNoteDetailTag(tag.Tag) {
			continue
		}
		if detail == nil {
			detail = &gedcom.InlineNoteDetail{}
		}
		switch tag.Tag {
		case "MIME":
			detail.MIME = collector.text(tag.Value)
		case "LANG":
			detail.Language = collector.text(tag.Value)
		case "TRAN":
			detail.Translations = append(detail.Translations, parseSharedNoteTranslation(tags, i, collector))
			detail.TranslationTags = alignedtags.Append(detail.TranslationTags, len(detail.Translations), extensionTags(tags, i))
		case "SOUR":
			detail.SourceCitations = append(detail.SourceCitations, parseSourceCitation(tags, i, tag.Level, collector))
		default:
			detail.Tags = appendRelativeBlock(detail.Tags, tags, i, baseLevel)
		}
	}
	if detail == nil {
		return details
	}
	for len(details) < note {
		details = append(details, nil)
	}
	return append(details, detail)
}

// extensionTags returns copies of the extension subtags of the line at
// tags[idx], each with its subordinates and re-levelled relative to that line
// (#1105), or nil when it has none.
func extensionTags(tags []*gedcom.Tag, idx int) []*gedcom.Tag {
	var out []*gedcom.Tag
	baseLevel := tags[idx].Level
	for i := idx + 1; i < len(tags) && tags[i].Level > baseLevel; i++ {
		if tags[i].Level == baseLevel+1 && strings.HasPrefix(tags[i].Tag, "_") {
			out = appendRelativeBlock(out, tags, i, baseLevel)
		}
	}
	return out
}

// isInlineNoteDetailTag reports whether a NOTE's subordinate tag fills its
// InlineNoteDetail: MIME, LANG, TRAN, SOUR, or an extension (#1105).
func isInlineNoteDetailTag(tag string) bool {
	switch tag {
	case "MIME", "LANG", "TRAN", "SOUR":
		return true
	}
	return strings.HasPrefix(tag, "_")
}

// childExtensionTags returns copies of the extension subtags of the CHIL at
// tags[chilIdx], other than the _FREL and _MREL that ChildLinks types, each
// with its subordinates and re-levelled relative to the CHIL line (#1009).
func childExtensionTags(tags []*gedcom.Tag, chilIdx int) []*gedcom.Tag {
	var out []*gedcom.Tag
	baseLevel := tags[chilIdx].Level
	for i := chilIdx + 1; i < len(tags) && tags[i].Level > baseLevel; i++ {
		t := tags[i]
		if t.Level == baseLevel+1 && strings.HasPrefix(t.Tag, "_") && t.Tag != "_FREL" && t.Tag != "_MREL" {
			out = appendRelativeBlock(out, tags, i, baseLevel)
		}
	}
	return out
}

// appendRelativeBlock appends to dst a copy of tags[idx] and its subordinate
// lines, each re-levelled relative to an owner at ownerLevel, so the owner's
// line is level 0 and tags[idx], its direct subtag, is level 1. The copies
// leave Record.Tags untouched.
func appendRelativeBlock(dst, tags []*gedcom.Tag, idx, ownerLevel int) []*gedcom.Tag {
	head := tags[idx].Level
	for i := idx; i < len(tags); i++ {
		if i > idx && tags[i].Level <= head {
			break
		}
		t := *tags[i]
		t.Level -= ownerLevel
		dst = append(dst, &t)
	}
	return dst
}

// foldedValue returns the value of tags[idx] with its direct CONT/CONC
// subordinates folded in (CONT joins with a newline, CONC concatenates). A
// value with no continuation lines is returned as-is without allocating, so
// single-line fields on hot paths such as citation PAGE cost nothing extra.
func foldedValue(tags []*gedcom.Tag, idx int) string {
	baseLevel := tags[idx].Level
	var b strings.Builder
	folded := false
	for i := idx + 1; i < len(tags); i++ {
		sub := tags[i]
		if sub.Level <= baseLevel {
			break
		}
		if sub.Level != baseLevel+1 || (sub.Tag != "CONT" && sub.Tag != "CONC") {
			continue
		}
		if !folded {
			b.WriteString(tags[idx].Value)
			folded = true
		}
		foldContinuation(&b, sub)
	}
	if !folded {
		return tags[idx].Value
	}
	return b.String()
}

// parseNote converts record tags to a Note entity.
func parseNote(record *gedcom.Record, collector *diagnosticCollector) *gedcom.Note {
	note := &gedcom.Note{
		XRef: record.XRef,
		Tags: record.Tags,
	}

	// Seed the fold with the level-0 NOTE value; continuation lines fold in
	// below. note.Text is assigned once after the loop to keep folding O(n).
	var b strings.Builder
	b.WriteString(record.Value)

	for i := 0; i < len(record.Tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := record.Tags[i]
		if tag.Level != 1 {
			continue
		}

		switch tag.Tag {
		case "CONT", "CONC":
			// Fold continuation lines back into the primary text, symmetric
			// with parseSharedNote. Before #439 only CONC was folded and CONT
			// went to the Continuation slice, so every multi-line NOTE read
			// back through Text as its first line alone. Continuation is left
			// nil on decode; see its doc comment.
			foldContinuation(&b, tag)

		case "EXID":
			note.ExternalIDs = append(note.ExternalIDs, parseExternalID(record.Tags, i, collector))
			note.ExternalIDTags = alignedtags.Append(note.ExternalIDTags, len(note.ExternalIDs), extensionTags(record.Tags, i))

		case "SOUR":
			note.SourceCitations = append(note.SourceCitations, parseSourceCitation(record.Tags, i, tag.Level, collector))

		case "CHAN":
			note.ChangeDate = parseChangeDate(record.Tags, i, collector)

		case "REFN":
			note.RefNumbers = append(note.RefNumbers, parseRefNumber(record.Tags, i, collector))
			note.RefNumberTags = alignedtags.Append(note.RefNumberTags, len(note.RefNumbers), extensionTags(record.Tags, i))

		case "UID", "_UID":
			note.UIDs = append(note.UIDs, collector.textAt(record.Tags, i))

		case "MIME", "LANG", "TRAN", "RIN":
			// Known tags not yet parsed into typed fields (RIN: #730)

		default:
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	note.Text = collector.text(b.String())

	return note
}

// parseSharedNote converts record tags to a SharedNote entity (GEDCOM 7.0).
// SharedNote records are distinct from NOTE records and support MIME types,
// language tags, and translations for internationalization.
func parseSharedNote(record *gedcom.Record, collector *diagnosticCollector) *gedcom.SharedNote {
	note := &gedcom.SharedNote{
		XRef: record.XRef,
		Tags: record.Tags,
	}

	// Seed the fold with the level-0 SNOTE value; continuation lines fold in
	// below. note.Text is assigned once after the loop to keep folding O(n).
	var b strings.Builder
	b.WriteString(record.Value)

	for i := 0; i < len(record.Tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := record.Tags[i]
		if tag.Level != 1 {
			continue
		}

		switch tag.Tag {
		case "MIME":
			note.MIME = collector.text(tag.Value)

		case "LANG":
			note.Language = collector.text(tag.Value)

		case "TRAN":
			tran := parseSharedNoteTranslation(record.Tags, i, collector)
			note.Translations = append(note.Translations, tran)
			note.TranslationTags = alignedtags.Append(note.TranslationTags, len(note.Translations), extensionTags(record.Tags, i))

		case "SOUR":
			cite := parseSourceCitation(record.Tags, i, tag.Level, collector)
			note.SourceCitations = append(note.SourceCitations, cite)

		case "EXID":
			note.ExternalIDs = append(note.ExternalIDs, parseExternalID(record.Tags, i, collector))
			note.ExternalIDTags = alignedtags.Append(note.ExternalIDTags, len(note.ExternalIDs), extensionTags(record.Tags, i))

		case "CHAN":
			note.ChangeDate = parseChangeDate(record.Tags, i, collector)

		case "CREA":
			note.CreationDate = parseChangeDate(record.Tags, i, collector)

		case "REFN":
			note.RefNumbers = append(note.RefNumbers, parseRefNumber(record.Tags, i, collector))
			note.RefNumberTags = alignedtags.Append(note.RefNumberTags, len(note.RefNumbers), extensionTags(record.Tags, i))

		case "UID", "_UID":
			note.UIDs = append(note.UIDs, collector.textAt(record.Tags, i))

		case "CONT", "CONC":
			// Fold continuation lines back into the primary text so consumers
			// reading SharedNote.Text get the full multi-line body, not just the
			// first line (which lives in record.Value). CONC is invalid in GEDCOM
			// 7.0 SNOTE but is folded in for robustness against malformed input.
			foldContinuation(&b, tag)

		default:
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	note.Text = collector.text(b.String())

	return note
}

// parseSharedNoteTranslation extracts a translation from TRAN tag in a SharedNote.
func parseSharedNoteTranslation(tags []*gedcom.Tag, tranIdx int, collector *diagnosticCollector) *gedcom.SharedNoteTranslation {
	baseLevel := tags[tranIdx].Level

	tran := &gedcom.SharedNoteTranslation{}

	// Seed the fold with the TRAN value; CONT/CONC continuation lines fold in
	// below, symmetric with parseSharedNote's primary-text fold (issue #339).
	// tran.Value is assigned once after the loop to keep folding O(n).
	var b strings.Builder
	b.WriteString(tags[tranIdx].Value)

	// Look for subordinate tags at baseLevel+1
	for i := tranIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "MIME":
				tran.MIME = collector.text(tag.Value)
			case "LANG":
				tran.Language = collector.text(tag.Value)
			case "CONT", "CONC":
				foldContinuation(&b, tag)
			}
		}
	}

	tran.Value = collector.text(b.String())

	return tran
}

// parseMediaObject converts record tags to a MediaObject entity.
//
//nolint:gocyclo // GEDCOM parsing inherently requires handling many tag types
func parseMediaObject(record *gedcom.Record, collector *diagnosticCollector) *gedcom.MediaObject {
	media := &gedcom.MediaObject{
		XRef: record.XRef,
		Tags: record.Tags,
	}

	for i := 0; i < len(record.Tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := record.Tags[i]
		if tag.Level != 1 {
			continue
		}

		switch tag.Tag {
		case "FILE":
			file := parseMediaFile(record.Tags, i, tag.Level, collector)
			media.Files = append(media.Files, file)
		case "NOTE":
			media.NoteXRefs, media.InlineNotes, media.InlineNoteDetails = appendNote(
				record.Tags, i, media.NoteXRefs, media.InlineNotes, media.InlineNoteDetails, collector)
		case "SNOTE":
			// SharedNoteXRefs holds the GEDCOM 7.0 SNOTE pointers and NoteXRefs
			// the NOTE ones, so the two partition (#499). A caller wanting every
			// note pointer concatenates them; nothing needs deduping.
			//
			// The pointer test is what keeps SharedNoteXRefs holding only what
			// its name promises. SNOTE is pointer-only in the 7.0 spec, but a
			// lenient decoder still meets "1 SNOTE some text" in the wild, and
			// an unresolvable entry here is dropped without trace by AllNotes
			// (see allNotes in gedcom/notes.go). Route a non-pointer value
			// through appendRecordNote instead, which files it as inline text
			// with its CONT/CONC continuations folded in.
			if ptr := tagToken(tag.Value); ptr == voidXRef || collector.isPointer(ptr) {
				media.SharedNoteXRefs = append(media.SharedNoteXRefs, ptr)
			} else {
				media.NoteXRefs, media.InlineNotes, media.InlineNoteDetails = appendNote(
					record.Tags, i, media.NoteXRefs, media.InlineNotes, media.InlineNoteDetails, collector)
			}
		case "SOUR":
			cite := parseSourceCitation(record.Tags, i, tag.Level, collector)
			media.SourceCitations = append(media.SourceCitations, cite)
		case "CHAN":
			media.ChangeDate = parseChangeDate(record.Tags, i, collector)
		case "CREA":
			media.CreationDate = parseChangeDate(record.Tags, i, collector)
		case "REFN":
			media.RefNumbers = append(media.RefNumbers, parseRefNumber(record.Tags, i, collector))
			media.RefNumberTags = alignedtags.Append(media.RefNumberTags, len(media.RefNumbers), extensionTags(record.Tags, i))
		case "UID", "_UID":
			media.UIDs = append(media.UIDs, collector.textAt(record.Tags, i))
		case "RESN":
			media.Restriction = collector.text(tag.Value)
		case "EXID":
			media.ExternalIDs = append(media.ExternalIDs, parseExternalID(record.Tags, i, collector))
			media.ExternalIDTags = alignedtags.Append(media.ExternalIDTags, len(media.ExternalIDs), extensionTags(record.Tags, i))
		case "RIN":
			// Known tag not yet parsed into a typed field; the raw tag remains
			// on MediaObject.Tags (ADR 0003) (#730).
		case "FORM", "TITL", "BLOB", "OBJE":
			// The 5.5 record layout, which 5.5.1 moved under FILE: reported
			// in a document declaring another version (#730). FORM and TITL
			// fill the record's own Form and Title (#879), BLOB its Blob
			// (#1112); the OBJE chain stays raw on MediaObject.Tags.
			switch tag.Tag {
			case "FORM":
				media.Form = collector.text(tag.Value)
			case "TITL":
				media.Title = collector.textAt(record.Tags, i)
			case "BLOB":
				media.Blob = collector.textAt(record.Tags, i)
				media.BlobTags = extensionTags(record.Tags, i)
			}
			collector.addUnknownTagOutside55(tag)
		default:
			if !strings.HasPrefix(tag.Tag, "_") {
				collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
			}
		}
	}

	return media
}

// parseMediaFile extracts a MediaFile from FILE tag and its subordinates.
func parseMediaFile(tags []*gedcom.Tag, fileIdx, baseLevel int, collector *diagnosticCollector) *gedcom.MediaFile {
	file := &gedcom.MediaFile{
		FileRef: collector.text(tags[fileIdx].Value),
	}

	for i := fileIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "FORM":
				file.Form = collector.text(tag.Value)
				file.FormTags = extensionTags(tags, i)
				// The media type at baseLevel+2: MEDI in 7.0, TYPE in a
				// 5.5.1 multimedia record.
				for j := i + 1; j < len(tags); j++ {
					mediTag := tags[j]
					if mediTag.Level <= baseLevel+1 {
						break
					}
					if mediTag.Level == baseLevel+2 && (mediTag.Tag == "MEDI" || mediTag.Tag == "TYPE") {
						file.MediaType = collector.text(mediTag.Value)
						file.MediaPhrase = collector.subordinateText(tags, j, "PHRASE")
						file.MediaTypeTags = extensionTags(tags, j)
						break
					}
				}
			case "TITL":
				file.Title = collector.textAt(tags, i)
			case "TRAN":
				tran := parseMediaTranslation(tags, i, tag.Level, collector)
				file.Translations = append(file.Translations, tran)
				file.TranslationTags = alignedtags.Append(file.TranslationTags, len(file.Translations), extensionTags(tags, i))
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					// Kept with its subordinates relative to FILE (#1105).
					file.Tags = appendRelativeBlock(file.Tags, tags, i, baseLevel)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return file
}

// parseMediaTranslation extracts a MediaTranslation from TRAN tag and its subordinates.
func parseMediaTranslation(tags []*gedcom.Tag, tranIdx, baseLevel int, collector *diagnosticCollector) *gedcom.MediaTranslation {
	tran := &gedcom.MediaTranslation{
		FileRef: collector.text(tags[tranIdx].Value),
	}

	for i := tranIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "FORM":
				tran.Form = collector.text(tag.Value)
			default:
				if !strings.HasPrefix(tag.Tag, "_") {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return tran
}

// parseMediaLink extracts a MediaLink from OBJE reference tag and its subordinates.
//
// An inline link (5.5/5.5.1, no pointer) carries its files in FILE lines,
// read as on the OBJE record (#733). 5.5.1 writes FORM under FILE; 5.5 writes
// it beside FILE, and that FORM fills the Form of each file that has none (or,
// with no FILE, of a file with no FileRef).
//
//nolint:gocyclo // Child-tag parsing handles many tag types, plus the MaxValues stop
func parseMediaLink(tags []*gedcom.Tag, objeIdx, baseLevel int, collector *diagnosticCollector) *gedcom.MediaLink {
	link := &gedcom.MediaLink{
		MediaXRef: tagToken(tags[objeIdx].Value),
	}
	form := ""
	var formTags []*gedcom.Tag

	for i := objeIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "CROP":
				link.Crop = parseCropRegion(tags, i, tag.Level, collector)
				link.CropTags = extensionTags(tags, i)
			case "TITL":
				link.Title = collector.textAt(tags, i)
			case "NOTE", "SNOTE":
				// Before #472 this fell through to default and every
				// OBJE-level NOTE was reported as an unknown tag (#470).
				link.NoteXRefs, link.InlineNotes, link.InlineNoteDetails = appendNote(
					tags, i, link.NoteXRefs, link.InlineNotes, link.InlineNoteDetails, collector)
			case "FILE":
				link.Files = append(link.Files, parseMediaFile(tags, i, tag.Level, collector))
			case "FORM":
				// The 5.5 layout. Kept whatever the version, and reported in a
				// document declaring another, as ASSO.TYPE is (MyHeritage FTB
				// writes it in 5.5.1).
				if form == "" {
					form = collector.text(tag.Value)
					formTags = extensionTags(tags, i)
				}
				collector.addUnknownTagOutside55(tag)
			default:
				if strings.HasPrefix(tag.Tag, "_") {
					// Kept with its subordinates relative to OBJE (#1105).
					link.Tags = appendRelativeBlock(link.Tags, tags, i, baseLevel)
				} else {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	if form != "" && len(link.Files) == 0 {
		// A FORM with no FILE still names the format, so it is kept in a file
		// with no FileRef rather than left to the raw tags.
		link.Files = append(link.Files, &gedcom.MediaFile{})
	}
	for _, file := range link.Files {
		if file.Form == "" {
			file.Form = form
			file.FormTags = gedcom.CloneTags(formTags)
		}
	}

	return link
}

// parseCropRegion extracts a CropRegion from CROP tag and its subordinates.
func parseCropRegion(tags []*gedcom.Tag, cropIdx, baseLevel int, collector *diagnosticCollector) *gedcom.CropRegion {
	crop := &gedcom.CropRegion{}

	for i := cropIdx + 1; i < len(tags); i++ {
		if collector.exceeded() {
			break
		}
		tag := tags[i]
		if tag.Level <= baseLevel {
			break
		}
		if tag.Level == baseLevel+1 {
			switch tag.Tag {
			case "TOP":
				if v, err := strconv.Atoi(tag.Value); err == nil {
					crop.Top = v
				} else {
					collector.addInvalidValue(tag.LineNumber, "TOP", tag.Value, "expected integer")
				}
			case "LEFT":
				if v, err := strconv.Atoi(tag.Value); err == nil {
					crop.Left = v
				} else {
					collector.addInvalidValue(tag.LineNumber, "LEFT", tag.Value, "expected integer")
				}
			case "HEIGHT":
				if v, err := strconv.Atoi(tag.Value); err == nil {
					crop.Height = v
				} else {
					collector.addInvalidValue(tag.LineNumber, "HEIGHT", tag.Value, "expected integer")
				}
			case "WIDTH":
				if v, err := strconv.Atoi(tag.Value); err == nil {
					crop.Width = v
				} else {
					collector.addInvalidValue(tag.LineNumber, "WIDTH", tag.Value, "expected integer")
				}
			default:
				if !strings.HasPrefix(tag.Tag, "_") {
					collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
				}
			}
		}
	}

	return crop
}
