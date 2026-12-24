// streaming.go provides streaming validation for memory-efficient GEDCOM processing.
//
// The StreamingValidator validates records incrementally as they are parsed,
// without requiring a complete Document in memory. This enables:
//   - Validating files larger than available memory
//   - Detecting errors early (fail-fast)
//   - Tracking cross-references for eventual consistency checking
//
// Memory usage is proportional to the number of declared XRefs plus the
// references to XRefs not yet declared, not to the total file size: a
// reference to a record already seen is checked at once and not kept. With
// [StreamingOptions.CrossRecordChecks] set it also grows with the number of
// individuals and families.
//
// # Basic Usage
//
//	sv := validator.NewStreamingValidator(validator.StreamingOptions{})
//	var issues []validator.Issue
//
//	// Process records as they are parsed
//	for _, record := range doc.Records {
//	    issues = append(issues, sv.ValidateRecord(record)...)
//	}
//
//	// Check cross-reference consistency
//	issues = append(issues, sv.Finalize()...)

package validator

import (
	"fmt"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// StreamingOptions configures the StreamingValidator behavior.
type StreamingOptions struct {
	// DateLogic configures date logic validation thresholds.
	// If nil, default values are used.
	DateLogic *DateLogicConfig

	// Strictness controls which severity levels are included in results.
	// The zero value is StrictnessNormal (errors and warnings).
	Strictness Strictness

	// Version is the GEDCOM version of the records being validated. It
	// decides what Finalize makes of a pointer to "@VOID@" that no record
	// declares: in GEDCOM 7.0 it is the null pointer and is never reported,
	// while in 5.5 and 5.5.1 it is an ordinary identifier and is reported as
	// orphaned like any other. The streaming validator is not handed a
	// decoded header, so the version has to be given here; leave it empty when
	// unknown, and @VOID@ is taken as the null pointer, the rule
	// [gedcom.Document.IsNullPointer] applies to a document that declares
	// no version (#703). It also decides whether ValidateRecord compares
	// each DATE with its written form: only when it is gedcom.Version70 are
	// CodeDateCase and CodeDateLeadingZero reported, so an empty or other
	// version skips them, as ValidateAll does for a document whose version
	// it cannot tell.
	//
	// Version is also the header's version for the checks run on the HEAD
	// record and the records after it: CodeMissingSUBM (5.5 and 5.5.1) and the
	// 7.0 checks CodeInvalidEncodingForVersion and CodeBannedControlCharacter.
	// Left empty, they do not run, and CodeXRefTooLong does, as for an unknown
	// version, so set it for a 7.0 file to avoid that warning.
	Version gedcom.Version

	// CrossRecordChecks turns on the checks that compare two records, so a
	// streamed file gets the findings ValidateAll gives it: the date logic
	// across records (CodeChildBeforeParent, CodeMarriageBeforeBirth,
	// CodeUnreasonableParentAge, CodeMarriageAfterDeath,
	// CodeBirthAfterParentDeath), CodeAncestryCycle, and a family link only one
	// side records (CodeUnreciprocatedFAMC, CodeUnreciprocatedFAMS,
	// CodeUnreciprocatedHUSB, CodeUnreciprocatedWIFE,
	// CodeUnreciprocatedCHIL). They are reported by Finalize, whatever order
	// the records arrive in. It is off by default because ValidateRecord then
	// keeps a summary of every individual and family until Finalize; see
	// docs/guides/untrusted-input.md for what each costs. No decoded record
	// is kept.
	//
	// A record with no decoded entity (one built from raw lines alone) is not
	// summarized, so its links and dates take no part, as in ValidateAll.
	CrossRecordChecks bool
}

// usageLocation records where an XRef is referenced.
type usageLocation struct {
	// RecordXRef is the XRef of the record containing the reference.
	RecordXRef string

	// Code is the code the reference is reported under when orphaned: one
	// of the CodeOrphaned* codes for a typed pointer, or CodeBrokenXRef.
	Code string

	// Context is the tag that holds the reference (e.g., "HUSB", "FAMC",
	// "NOTE").
	Context string

	// Field is the path of a typed reference within the record
	// (e.g., "ChildInFamilies[0]"), "" for a raw one.
	Field string

	// Line is the line of the pointer, 0 when unknown.
	Line int
}

// StreamingValidator validates GEDCOM records incrementally without requiring
// a complete Document in memory. Cross-reference validation is deferred until
// Finalize() is called.
//
// The zero value is ready to use and behaves as
// NewStreamingValidator(StreamingOptions{}).
type StreamingValidator struct {
	opts StreamingOptions

	// refs tracks declared and referenced XRefs for Finalize.
	refs xrefTracker

	// nullScope decides which pointer is the null pointer under
	// opts.Version; see addRef.
	nullScope *gedcom.Document

	// graph holds the pointers of the records that can be unreferenced, and
	// the targets of the other records' pointers, for CodeUnreferencedRecord.
	graph *refGraph

	// dateLogic provides date validation for individual records.
	dateLogic *DateLogicValidator

	// structure tracks the stream's HEAD and TRLR records.
	structure fileStructure

	// cross holds a summary of each individual and family, in stream order,
	// when opts.CrossRecordChecks is set; see keepSummary.
	cross crossRecordState

	// nilWalk is the walker of the nil-element check, kept so its per-type
	// plans are built once; it holds no record.
	nilWalk *nilWalker

	// recordIndex counts the records ValidateRecord has seen other than the
	// HEAD and TRLR, as the index in Document.Records.
	recordIndex int
}

// NewStreamingValidator creates a new StreamingValidator with the given options.
//
// opts is stored as given; no field is defaulted. The zero value is already
// the intended default: Strictness is StrictnessNormal, and a nil DateLogic
// makes NewDateLogicValidator use its own defaults.
func NewStreamingValidator(opts StreamingOptions) *StreamingValidator {
	sv := &StreamingValidator{opts: opts}
	sv.init()
	return sv
}

// init builds the state derived from sv.opts and clears the rest.
func (sv *StreamingValidator) init() {
	sv.dateLogic = NewDateLogicValidator(sv.opts.DateLogic)
	// A null pointer names no record by design. The rule is
	// gedcom.Document.IsNullPointer's, applied to a document that carries
	// only the version opts.Version names, so the batch and streaming
	// validators cannot disagree about which value is null.
	sv.nullScope = &gedcom.Document{}
	if sv.opts.Version != "" {
		sv.nullScope.Header = &gedcom.Header{Version: sv.opts.Version, DeclaredVersion: sv.opts.Version}
	}
	sv.Reset()
}

// ready initializes a zero-value StreamingValidator on first use, so one not
// built by NewStreamingValidator does not panic (#1047; ADR 0007). Only the
// constructor and init set dateLogic, so nil means not yet initialized.
func (sv *StreamingValidator) ready() {
	if sv.dateLogic == nil {
		sv.init()
	}
}

// ValidateRecord validates a single record and returns immediate issues.
// Cross-reference issues are deferred to Finalize().
//
// The record should come from the decoder (decoder.DecodeRecord), carrying
// both its typed Entity and its raw Tags, as the ValidateRecord example
// shows. A record holding only raw Tags has its DATE lines and raw pointers
// checked; one built in code with no Tags has only its typed pointers and
// date logic checked, as [Validator.ValidateAll] does.
//
// For the checks it runs, ValidateRecord and Finalize report what
// [Validator.ValidateAll] reports on the same file: the same codes for the
// same record and line. They run:
//
//   - CodeDuplicateHEAD and CodeContentAfterTRLR (see Finalize for a
//     missing HEAD or TRLR), which a decoded Document leaves to the decoder
//   - CodeDuplicateXRef, for a record redeclaring an XRef
//   - every DATE in the record, as ValidateAll does (CodeInvalidDate, and
//     under Version 7.0 CodeDateCase, CodeDateLeadingZero and
//     CodeDateV5Form)
//   - on an individual, the date logic of the individual alone:
//     CodeDeathBeforeBirth, CodeImpossibleAge, CodeBurialBeforeDeath and
//     CodeChristeningBeforeBirth
//   - the typed pointers of an individual (FAMC, FAMS, SOUR) and a family
//     (HUSB, WIFE, CHIL), reported by Finalize under the CodeOrphaned* codes
//     when they name no record of the kind they must
//   - every other pointer in the raw Tags, reported by Finalize as
//     CodeBrokenXRef when it names no record
//   - on the first HEAD record, the header checks: CodeMissingSUBM (from the
//     header's own SUBM pointer, not whether a SUBM record exists),
//     CodeInvalidEncodingForVersion and CodeBannedControlCharacter in the
//     header. A stream with no HEAD gets no header finding
//   - on every other record: CodeMissingName, CodeEmptyFamily,
//     CodeXRefTooLong, CodeOverlappingNotePointers, CodeNilElement,
//     CodeUnpairedTextTags, CodeUnpairedTags, and under Version 7.0
//     CodeBannedControlCharacter
//   - at StrictnessStrict only, the pointers of every record (raw Tags and typed
//     fields), from which Finalize reports CodeUnreferencedRecord; until then
//     the validator keeps the pointers of sources, repositories, media objects
//     and notes, and the targets of every other record's pointers
//
// The version-dependent checks (CodeMissingSUBM, CodeInvalidEncodingForVersion,
// CodeBannedControlCharacter, CodeXRefTooLong) use [StreamingOptions.Version]
// as the header's version. Where the header declares none, Version is empty
// and the first three do not run, while ValidateAll may use the decoder's
// guess. A CodeNilElement path names a record by its XRef when it is the first
// to declare it and by its index in the stream otherwise, since a stream cannot
// know a later record will share the XRef.
//
// With [StreamingOptions.CrossRecordChecks] set, ValidateRecord also keeps a
// small summary of each individual and family (birth and death, sex, family
// links with pedigree; partners, children and marriages), never the decoded
// record, and Finalize reports from the summaries what ValidateAll reports
// for date logic across records (CodeChildBeforeParent,
// CodeMarriageBeforeBirth, CodeUnreasonableParentAge, CodeMarriageAfterDeath,
// CodeBirthAfterParentDeath), CodeAncestryCycle, and the Unreciprocated*
// codes (CodeUnreciprocatedFAMC, FAMS, HUSB, WIFE and CHIL), the same
// whether a family comes before or after its people. The option costs memory
// per individual and per family; docs/guides/untrusted-input.md gives it.
//
// ValidateAll's other checks need more than one record or are not per-record
// conformance checks, and do not run here: with the option off, the
// cross-record checks above; duplicate detection (CodePotentialDuplicate and
// CodeDuplicateDetectionLimited); and the opt-in checks (custom tags, entity tags, grammar, name style). Use
// [Validator.ValidateAll] for them — it trades memory for completeness.
//
// Duplicate detection is in-memory only by design: it would keep a summary
// of every person, about 0.45 to 0.7 KB each, so memory would grow with the
// file (ADR 0009). To find duplicates, decode the file and use
// [DuplicateDetector.FindDuplicatesReport] (from [NewDuplicateDetector]).
func (sv *StreamingValidator) ValidateRecord(record *gedcom.Record) []Issue {
	if record == nil {
		return nil
	}
	sv.ready()

	firstHead := record.Type == "HEAD" && isFileStructure(record) && !sv.structure.sawHead
	issues := sv.structure.check(record)

	// Register this record's XRef as declared. A redefinition is reported
	// at once, and the first declaration stays registered.
	firstDecl := false
	if record.XRef != "" {
		if firstLine, dup := sv.refs.declare(record.XRef, record.LineNumber, kindOf(record)); dup {
			issues = append(issues, duplicateXRefIssue(record, firstLine))
		} else {
			firstDecl = true
		}
	}

	issues = appendRecordDateIssues(issues, sv.opts.Version, record)

	if firstHead {
		issues = append(issues, sv.headerChecks(record)...)
	} else if !isFileStructure(record) {
		issues = append(issues, sv.recordChecks(record, sv.recordIndex, firstDecl)...)
		sv.recordIndex++
	}

	if sv.opts.CrossRecordChecks {
		sv.keepSummary(record, firstDecl)
	}

	// The pointer checks walk what ValidateAll walks: the typed pointers
	// ReferenceValidator checks, then every other raw pointer, as
	// validateBrokenXRefs does. A decoded Document keeps the header and
	// trailer outside Records, so neither checks their pointers.
	lines := newPointerLines(record)
	if ind, ok := record.GetIndividual(); ok {
		issues = append(issues, sv.validateIndividual(lines, ind)...)
	}
	if fam, ok := record.GetFamily(); ok {
		sv.collectFamilyPointers(lines, fam)
	}
	if !isFileStructure(record) {
		sv.collectRawPointers(record)
	}
	// The finding is Info, so only StrictnessStrict keeps it; below that, skip
	// the pointer graph and its memory.
	if sv.opts.Strictness == StrictnessStrict {
		sv.graph.add(sv.nullScope, record)
	}

	return sv.filterByStrictness(issues)
}

// validateIndividual runs the date logic of ind alone and collects its typed
// pointers. Checks that need a parent, spouse or family record are not run.
func (sv *StreamingValidator) validateIndividual(lines *pointerLines, ind *gedcom.Individual) []Issue {
	var issues []Issue
	if issue := sv.dateLogic.checkDeathBeforeBirth(ind); issue != nil {
		issues = append(issues, *issue)
	}
	if issue := sv.dateLogic.checkReasonableAge(ind); issue != nil {
		issues = append(issues, *issue)
	}
	issues = append(issues, sv.dateLogic.checkBurialBeforeDeath(ind)...)
	issues = append(issues, sv.dateLogic.checkChristeningBeforeBirth(ind)...)

	for i := range ind.ChildInFamilies {
		link := &ind.ChildInFamilies[i]
		sv.addTyped(lines, RefTypeFAMC, ind.XRef, link.FamilyXRef, "ChildInFamilies", i)
	}
	for i := range ind.SpouseInFamilies {
		link := &ind.SpouseInFamilies[i]
		sv.addTyped(lines, RefTypeFAMS, ind.XRef, link.FamilyXRef, "SpouseInFamilies", i)
	}
	for i, citation := range ind.SourceCitations {
		if citation != nil {
			sv.addTyped(lines, RefTypeSOUR, ind.XRef, citation.SourceXRef, "SourceCitations", i)
		}
	}
	return issues
}

// collectFamilyPointers collects the typed pointers of fam.
func (sv *StreamingValidator) collectFamilyPointers(lines *pointerLines, fam *gedcom.Family) {
	sv.addTyped(lines, RefTypeHUSB, fam.XRef, fam.Husband, "Husband", -1)
	sv.addTyped(lines, RefTypeWIFE, fam.XRef, fam.Wife, "Wife", -1)
	for i, child := range fam.Children {
		sv.addTyped(lines, RefTypeCHIL, fam.XRef, child, "Children", i)
	}
}

// addTyped records that recordXRef holds a typed pointer of refType to
// target, read from field (with index, or -1 for a field holding one
// pointer). An empty target is skipped, and a null pointer is counted but
// never reported, as ReferenceValidator skips both. The pointer's line and
// field are worked out only when the reference is not already resolved, the
// one case that can be reported.
func (sv *StreamingValidator) addTyped(lines *pointerLines, refType ReferenceType, recordXRef, target, field string, index int) {
	if target == "" {
		return
	}
	keep := !sv.nullScope.IsNullPointer(target)
	c := orphanedCodes[refType]
	site := refSite{want: c.want}
	line := 0
	if keep && !sv.refs.resolves(target, c.want) {
		site.code, site.context, site.field = c.code, string(refType), field
		if index >= 0 {
			site.field = fmt.Sprintf("%s[%d]", field, index)
		}
		line = lines.next(string(refType), target)
	}
	sv.refs.reference(target, recordXRef, site, line, keep)
}

// collectRawPointers collects every pointer in record's raw Tags that the
// typed pointers do not cover, as validateBrokenXRefs checks them: CONT and
// CONC lines are skipped, a value is a pointer under
// gedcom.Document.IsRecordPointer for StreamingOptions.Version, and a
// level-1 pointer the typed entity holds is left to addTyped.
func (sv *StreamingValidator) collectRawPointers(record *gedcom.Record) {
	// Built on the record's first unresolved level-1 pointer, as in
	// validateBrokenXRefs: the counts of a (tag, xref) pair are taken only
	// while xref is unresolved, and every occurrence of the pair in one
	// record is resolved or not alike.
	var covered pointerCounts
	for _, tag := range record.Tags {
		if tag == nil || tag.Tag == "CONT" || tag.Tag == "CONC" {
			continue
		}
		xref := strings.TrimSpace(tag.Value)
		if !sv.nullScope.IsRecordPointer(xref) {
			continue
		}
		if tag.Level == 1 && !sv.refs.resolves(xref, kindOther) {
			if covered == nil {
				covered = typedPointers(record)
			}
			if covered.take(tag.Tag, xref) {
				continue
			}
		}
		sv.refs.reference(xref, record.XRef, refSite{code: CodeBrokenXRef, context: tag.Tag}, tag.LineNumber, true)
	}
}

// Finalize completes validation and returns cross-reference issues.
// This method should be called after all records have been validated with ValidateRecord.
//
// Returns issues for:
//   - Typed pointers that name no record of the kind they must, under the
//     CodeOrphaned* codes, and other pointers that name no record, as
//     CodeBrokenXRef, each with the line of the pointer; never the GEDCOM
//     7.0 null pointer "@VOID@" under [StreamingOptions.Version]
//   - A source, repository, media object or shared note that no chain of
//     pointers from the other records leads to (CodeUnreferencedRecord,
//     SeverityInfo, so only under StrictnessStrict)
//   - A stream with a HEAD record and no TRLR record (CodeMissingTRLR), or
//     with a TRLR and no HEAD (CodeMissingHEAD). A stream with neither, such
//     as a Document's Records, is taken to hold records alone and draws
//     neither, so a headerless file cut off before its TRLR is not reported
func (sv *StreamingValidator) Finalize() []Issue {
	sv.ready()
	var issues []Issue

	sv.refs.orphans(func(xref string, usage usageLocation) {
		if usage.Code == CodeBrokenXRef {
			issues = append(issues, brokenXRef(usage.RecordXRef, usage.Context, xref, usage.Line))
			return
		}
		issues = append(issues, orphaned(ReferenceType(usage.Context), usage.RecordXRef, xref, usage.Line, usage.Field))
	})
	if sv.opts.CrossRecordChecks {
		issues = append(issues, sv.crossRecordIssues()...)
	}
	issues = append(issues, sv.graph.unreferenced()...)
	issues = append(issues, sv.structure.finish()...)

	return sv.filterByStrictness(issues)
}

// Reset clears all internal state, allowing the validator to be reused.
func (sv *StreamingValidator) Reset() {
	sv.refs = newXRefTracker()
	sv.graph = newRefGraph()
	sv.structure = fileStructure{}
	sv.cross = crossRecordState{}
	sv.recordIndex = 0
}

// filterByStrictness filters issues based on the configured strictness level.
func (sv *StreamingValidator) filterByStrictness(issues []Issue) []Issue {
	if len(issues) == 0 {
		return issues
	}

	switch sv.opts.Strictness {
	case StrictnessRelaxed:
		// Only errors
		var result []Issue
		for _, issue := range issues {
			if issue.Severity == SeverityError {
				result = append(result, issue)
			}
		}
		return result
	case StrictnessNormal:
		// Errors and warnings
		var result []Issue
		for _, issue := range issues {
			if issue.Severity == SeverityError || issue.Severity == SeverityWarning {
				result = append(result, issue)
			}
		}
		return result
	case StrictnessStrict:
		// All issues
		return issues
	default:
		// Default to normal strictness
		var result []Issue
		for _, issue := range issues {
			if issue.Severity == SeverityError || issue.Severity == SeverityWarning {
				result = append(result, issue)
			}
		}
		return result
	}
}

// SeenXRefCount returns the number of declared XRefs tracked by the validator.
// This is useful for memory usage monitoring.
func (sv *StreamingValidator) SeenXRefCount() int {
	return sv.refs.seenCount
}

// UsedXRefCount returns the number of unique XRefs referenced by records.
// This is useful for memory usage monitoring.
func (sv *StreamingValidator) UsedXRefCount() int {
	return sv.refs.usedCount
}
