package validator

import (
	"context"
	"fmt"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Strictness defines the level of validation strictness.
type Strictness int

const (
	// StrictnessNormal reports errors and warnings. It is the zero value, so
	// an option struct that leaves Strictness unset gets it.
	StrictnessNormal Strictness = iota
	// StrictnessRelaxed reports only errors.
	StrictnessRelaxed
	// StrictnessStrict reports all issues including info.
	StrictnessStrict
)

// ValidatorConfig contains configuration options for the Validator.
//
// Deprecated: use [ValidateOptions] for consistency with the other option
// types ([decoder.DecodeOptions], [encoder.EncodeOptions]). ValidatorConfig
// remains a working alias and will not be removed.
//
//nolint:revive // Name kept for API clarity despite repetition
type ValidatorConfig struct {
	// DateLogic configures date logic validation thresholds.
	// If nil, default values are used.
	DateLogic *DateLogicConfig

	// Duplicates configures duplicate detection thresholds.
	// If nil, default values are used.
	Duplicates *DuplicateConfig

	// Strictness controls which severity levels are included in results.
	// The zero value is StrictnessNormal (errors and warnings).
	Strictness Strictness

	// TagRegistry holds definitions for custom (underscore-prefixed) tags.
	// If nil, custom tag validation is disabled.
	TagRegistry *TagRegistry

	// ValidateCustomTags enables validation of custom (underscore-prefixed) tags.
	// When true and TagRegistry is set, custom tags are validated against the registry.
	// Default: false (backward compatible).
	ValidateCustomTags bool

	// SkipEncodingValidation disables GEDCOM 7.0 encoding validation.
	// When true, UTF-8 enforcement and control character checks are skipped.
	// Default: false (encoding validation enabled).
	SkipEncodingValidation bool

	// SkipDuplicateDetection disables duplicate detection, the most expensive
	// validator.
	//
	// It applies to the [Validator.ValidateAll] sweep only. Asking for
	// duplicates explicitly still runs detection, so
	// [Validator.FindPotentialDuplicates], [Validator.FindPotentialDuplicatesReport]
	// and [Validator.QualityReport] are unaffected — they remain bounded by
	// DuplicateConfig.MaxGroupSize instead.
	//
	// Default: false (duplicate detection enabled).
	SkipDuplicateDetection bool

	// MaxErrors limits the number of issues collected during validation.
	// When set to a positive value, validation stops after this many issues.
	// Default: 0 (unlimited - collect all issues).
	// This is useful for large files where early termination is desired.
	MaxErrors int

	// CheckEntityTags enables the ENTITY_TAGS_DIVERGED check, which reports
	// the header and each record whose typed fields would encode differently
	// from its raw Tags -- a typed edit Encode would silently drop (see
	// encoder.SyncTags). It encodes and decodes the document to compare, about
	// doubling ValidateAll's time (docs/guides/performance.md), and on a
	// decoded document no one has edited it can never fire, so it is off by
	// default: turn it on to check edited documents before encoding them.
	// [Validator.QualityReport] honors it too.
	// Default: false.
	CheckEntityTags bool

	// CheckGrammar enables the grammar conformance check, which holds every
	// structure in the header and records against the specification's
	// structure tables for the version the header declares: substructures
	// not permitted where they stand or defined only by another version,
	// required substructures that are missing, cardinality, enumeration
	// values, payload datatypes (exact dates, times, ages, language tags,
	// integers, pointers) and, in 7.0, record identifier form and deprecated
	// structures. Its codes are listed with [CodeUnexpectedSubstructure].
	// Extension tags ("_X") and their substructures are not checked. It
	// reports what the decoder reads leniently: a value in the wrong case for
	// 7.0 (spec-interpretation policy SI-003), a named event's payload other
	// than Y (SI-004) and a 7.0 record identifier outside the tagchar
	// alphabet (SI-010). A 5.5 or 5.5.1 AGE bound may be written against
	// the number or followed by one space (SI-026).
	// [Validator.QualityReport] honors it too, filing the issues under
	// GrammarIssues.
	// Default: false.
	CheckGrammar bool

	// StyleChecks turns on the personal-name style checks whose codes it
	// lists, such as []string{CodeNameAllCaps, CodeNameSpacing}; see
	// [CodeNameAllCaps] for what they read and report, and the Code of each
	// [AllStyleChecks] entry for every code. They report habits that are valid GEDCOM, so each is
	// off until listed. A code that names no style check is ignored, as
	// SkipRules ignores codes it never sees. They run in
	// [Validator.ValidateAll] and [Validator.Validate] only;
	// [Validator.QualityReport] does not run them.
	// Default: nil (no style checks).
	StyleChecks []string

	// Context allows cancellation and timeout control of
	// [Validator.ValidateAllWithError], which checks it between checks and,
	// in the costliest checks, before each record, and returns its error
	// once it is done. [Validator.ValidateAll] and [Validator.Validate] stop
	// early too, but cannot report it. Nil means no cancellation.
	Context context.Context

	// SkipRules specifies issue codes to exclude from validation results.
	// Issues with codes matching any entry in this slice are filtered out.
	// Example: []string{CodeMissingSUBM, CodeNoSources} to skip those two codes.
	// Default: nil (no rules skipped).
	SkipRules []string
}

// ValidateOptions configures validator behavior. It is the canonical options
// type, aligned with [decoder.DecodeOptions] and [encoder.EncodeOptions].
//
// ValidateOptions is a type alias for [ValidatorConfig]; both names refer to
// the same type and may be used interchangeably.
type ValidateOptions = ValidatorConfig

// DefaultOptions returns the default validator options.
func DefaultOptions() *ValidateOptions {
	return &ValidateOptions{
		Strictness: StrictnessNormal,
	}
}

// NewWithOptions creates a new Validator with the given options.
// If opts is nil, default options are used.
//
// NewWithOptions is the canonical constructor; [NewWithConfig] is retained
// as a backward-compatible alias.
func NewWithOptions(opts *ValidateOptions) *Validator {
	return NewWithConfig(opts)
}

// Validator validates GEDCOM documents against specification rules.
type Validator struct {
	config       *ValidatorConfig
	dateLogic    *DateLogicValidator
	references   *ReferenceValidator
	duplicates   *DuplicateDetector
	quality      *QualityAnalyzer
	tagValidator *TagValidator
	header       *HeaderValidator
	xref         *XRefValidator
	encoding     *EncodingValidator
	notes        *NoteValidator
}

// New creates a new Validator with default configuration.
func New() *Validator {
	return NewWithConfig(nil)
}

// NewWithConfig creates a new Validator with the given configuration.
// If config is nil, default configuration is used.
func NewWithConfig(config *ValidatorConfig) *Validator {
	if config == nil {
		config = &ValidatorConfig{
			Strictness: StrictnessNormal,
		}
	}
	return &Validator{
		config: config,
	}
}

// getDateLogicValidator returns the date logic validator, creating it lazily if needed.
func (v *Validator) getDateLogicValidator() *DateLogicValidator {
	if v.dateLogic == nil {
		var config *DateLogicConfig
		if v.config != nil {
			config = v.config.DateLogic
		}
		v.dateLogic = NewDateLogicValidator(config)
	}
	return v.dateLogic
}

// getReferenceValidator returns the reference validator, creating it lazily if needed.
func (v *Validator) getReferenceValidator() *ReferenceValidator {
	if v.references == nil {
		v.references = NewReferenceValidator()
	}
	return v.references
}

// getDuplicateDetector returns the duplicate detector, creating it lazily if needed.
func (v *Validator) getDuplicateDetector() *DuplicateDetector {
	if v.duplicates == nil {
		var config *DuplicateConfig
		if v.config != nil {
			config = v.config.Duplicates
		}
		v.duplicates = NewDuplicateDetector(config)
	}
	return v.duplicates
}

// getQualityAnalyzer returns the quality analyzer, creating it lazily if needed.
func (v *Validator) getQualityAnalyzer() *QualityAnalyzer {
	if v.quality == nil {
		var opts []QualityOption
		if v.config != nil {
			if v.config.DateLogic != nil {
				opts = append(opts, WithDateLogicConfig(v.config.DateLogic))
			}
			if v.config.Duplicates != nil {
				opts = append(opts, WithDuplicateConfig(v.config.Duplicates))
			}
			if v.config.TagRegistry != nil {
				opts = append(opts, WithTagRegistry(v.config.TagRegistry))
			}
			if v.config.CheckEntityTags {
				opts = append(opts, WithEntityTagsCheck())
			}
			if v.config.CheckGrammar {
				opts = append(opts, WithGrammarCheck())
			}
		}
		v.quality = NewQualityAnalyzer(opts...)
	}
	return v.quality
}

// getTagValidator returns the tag validator, creating it lazily if needed.
func (v *Validator) getTagValidator() *TagValidator {
	if v.tagValidator == nil {
		var registry *TagRegistry
		validateUnknown := false
		if v.config != nil {
			registry = v.config.TagRegistry
			validateUnknown = v.config.ValidateCustomTags
		}
		v.tagValidator = NewTagValidator(registry, validateUnknown)
	}
	return v.tagValidator
}

// getHeaderValidator returns the header validator, creating it lazily if needed.
func (v *Validator) getHeaderValidator() *HeaderValidator {
	if v.header == nil {
		v.header = NewHeaderValidator()
	}
	return v.header
}

// getXRefValidator returns the XRef validator, creating it lazily if needed.
func (v *Validator) getXRefValidator() *XRefValidator {
	if v.xref == nil {
		v.xref = NewXRefValidator()
	}
	return v.xref
}

// getEncodingValidator returns the encoding validator, creating it lazily if needed.
func (v *Validator) getEncodingValidator() *EncodingValidator {
	if v.encoding == nil {
		v.encoding = NewEncodingValidator()
	}
	return v.encoding
}

// getNoteValidator returns the note validator, creating it lazily if needed.
func (v *Validator) getNoteValidator() *NoteValidator {
	if v.notes == nil {
		v.notes = NewNoteValidator()
	}
	return v.notes
}

// Validate validates a GEDCOM document and returns its issues as errors.
//
// It is [Validator.ValidateAll] in the error-interface shape: the same checks,
// the same options and the same order, with every element of the result a
// *[Issue]. Every [ValidateOptions] field applies exactly as it does to
// ValidateAll -- Strictness selects the severities, SkipRules drops codes and
// MaxErrors caps the count -- so at the default StrictnessNormal the result
// holds warnings as well as errors. Use [errors.As] with a *Issue target to
// recover the Severity, Code, RecordXRef and LineNumber.
//
// The result is never nil; a nil document yields an empty slice.
func (v *Validator) Validate(doc *gedcom.Document) []error {
	issues := v.ValidateAll(doc)
	errs := make([]error, len(issues))
	for i := range issues {
		errs[i] = &issues[i]
	}
	return errs
}

// recordChecks runs the record-level spec-conformance checks shared by
// [Validator.ValidateAll] and [QualityAnalyzer.Analyze], so a check added here
// reaches both: raw pointers, duplicate XRefs, nil elements (which only a
// hand-built document holds), date validity (dates that do not exist, e.g.
// 31 FEB, or do not parse), XRef length and note pointers. The record-structure heuristics are
// not conformance checks; both callers run validateRecordStructure themselves.
//
// The nil-element walk, the costliest of them, stops early once ctx is done.
func recordChecks(ctx context.Context, doc *gedcom.Document, xrefs *XRefValidator, notes *NoteValidator) []Issue {
	var issues []Issue
	issues = append(issues, validateBrokenXRefs(doc)...)
	issues = append(issues, validateDuplicateXRefs(doc)...)
	issues = append(issues, validateNilElements(ctx, doc)...)
	issues = append(issues, validateDates(doc)...)
	issues = append(issues, xrefs.ValidateXRefs(doc)...)
	issues = append(issues, notes.ValidateNotePointers(doc)...)
	return issues
}

// ValidateAll runs every document-wide check and returns the findings as
// Issues with severity levels. Issues are filtered by the configured
// Strictness and SkipRules and then capped at MaxErrors.
// [Validator.Validate] returns the same result as []error.
//
// When the configured Context is done, ValidateAll stops early and returns
// only what it found before stopping, which it cannot mark as incomplete:
// a caller that sets Context should call [Validator.ValidateAllWithError],
// which reports the cancellation, or check the context's Err afterwards.
func (v *Validator) ValidateAll(doc *gedcom.Document) []Issue {
	issues, _ := v.ValidateAllWithError(doc)
	return issues
}

// ValidateAllWithError is [Validator.ValidateAll] reporting cancellation. It
// checks the configured Context (see [ValidatorConfig.Context]) between checks
// and, in the costliest checks, before each record. Once the context is done
// it stops and returns the issues found so far, which are incomplete, with the
// context's error wrapped (errors.Is matches context.Canceled or
// context.DeadlineExceeded). Otherwise the error is nil and the issues are
// exactly ValidateAll's.
func (v *Validator) ValidateAllWithError(doc *gedcom.Document) ([]Issue, error) {
	if doc == nil {
		return nil, nil
	}

	ctx := context.Background()
	if v.config != nil && v.config.Context != nil {
		ctx = v.config.Context
	}

	var allIssues []Issue
	// limitIssues report any surname group that exceeded MaxGroupSize, so
	// the caller can tell "no duplicates" from "not everything was
	// compared". They are held back and prepended below rather than
	// appended with the rest — see the note at the prepend.
	var limitIssues []Issue

	for _, check := range v.checks(ctx, doc, &limitIssues) {
		if err := ctx.Err(); err != nil {
			return v.filterByStrictness(allIssues), fmt.Errorf("validation cancelled: %w", err)
		}
		allIssues = append(allIssues, check()...)
	}
	// A check that stopped early returned only part of its findings.
	if err := ctx.Err(); err != nil {
		return v.filterByStrictness(allIssues), fmt.Errorf("validation cancelled: %w", err)
	}

	// Put the "detection was incomplete" notice first. filterByStrictness ends
	// in applyMaxErrors, which truncates by position rather than severity, so
	// an issue appended last is the first one dropped. Losing this particular
	// issue hands the caller "no duplicates" when the truth is "not everything
	// was compared" — and the caller who sets MaxErrors is exactly the hardened
	// caller the cap exists for. A meta-issue about the completeness of the
	// results has to outrank the results themselves.
	if len(limitIssues) > 0 {
		allIssues = append(limitIssues, allIssues...)
	}

	// Filter by strictness
	return v.filterByStrictness(allIssues), nil
}

// checks returns ValidateAll's checks in the order they run. Duplicate
// detection stores its limit notices in limitIssues rather than returning
// them, for ValidateAllWithError to place first.
func (v *Validator) checks(ctx context.Context, doc *gedcom.Document, limitIssues *[]Issue) []func() []Issue {
	return []func() []Issue{
		// Header validation
		func() []Issue { return v.getHeaderValidator().ValidateHeader(doc) },
		// Date logic validation
		func() []Issue { return v.getDateLogicValidator().validate(ctx, doc) },
		// Reference validation
		func() []Issue { return v.getReferenceValidator().Validate(doc) },
		// The record-level conformance checks. QualityAnalyzer.Analyze runs
		// the same helper; a new check belongs there rather than here, and
		// the header and encoding checks in this function have their
		// counterparts in QualityAnalyzer.runConformanceChecks.
		func() []Issue { return recordChecks(ctx, doc, v.getXRefValidator(), v.getNoteValidator()) },
		// Nameless individuals and memberless families: data-quality
		// heuristics, which QualityAnalyzer.Analyze files as completeness
		// issues.
		func() []Issue { return validateRecordStructure(doc) },
		// Sources, repositories, media and notes nothing leads to.
		func() []Issue { return validateUnreferencedRecords(doc) },
		// Typed edits the encoder would not write, when asked to. It is
		// outside recordChecks because it reads the document's raw tags back
		// through the decoder, about a round trip's cost, so it is opt-in
		// (CheckEntityTags), and a caller who also lists its code in
		// SkipRules does not pay for it.
		func() []Issue {
			if v.config != nil && v.config.CheckEntityTags && !v.skips(CodeEntityTagsDiverged) {
				return validateEntityTags(doc)
			}
			return nil
		},
		// The personal-name style checks listed in StyleChecks, if any.
		func() []Issue { return v.nameStyleIssues(doc) },
		// The grammar conformance check, when asked to. It walks every line
		// of the document against the version's structure tables, so it is
		// opt-in (CheckGrammar), stops early once ctx is done, and is not run
		// when SkipRules lists every one of its codes.
		func() []Issue {
			if v.config != nil && v.config.CheckGrammar && !v.skipsAll(grammarCodes) {
				return validateGrammar(ctx, doc)
			}
			return nil
		},
		// Duplicate detection, converted to issues, unless it was skipped.
		func() []Issue {
			if v.config != nil && v.config.SkipDuplicateDetection {
				return nil
			}
			report := v.getDuplicateDetector().findDuplicatesReport(ctx, doc)
			*limitIssues = report.LimitIssues
			issues := make([]Issue, 0, len(report.Pairs))
			for _, pair := range report.Pairs {
				issues = append(issues, pair.ToIssue())
			}
			return issues
		},
		// Custom tag validation, if a registry is configured
		func() []Issue {
			if v.config != nil && v.config.TagRegistry != nil {
				return v.getTagValidator().Validate(doc)
			}
			return nil
		},
		// Encoding validation (GEDCOM 7.0 specific)
		func() []Issue {
			if v.config == nil || !v.config.SkipEncodingValidation {
				return v.getEncodingValidator().Validate(doc)
			}
			return nil
		},
	}
}

// ValidateDateLogic runs date logic validation and returns any issues found.
// This checks for chronological impossibilities like death before birth,
// children born before parents, and unreasonable ages. Dates that do not
// exist on the calendar, such as 31 FEB 1900, or are not dates at all
// (CodeInvalidDate), are reported only by [Validator.ValidateAll],
// [Validator.Validate], [Validator.QualityReport] and
// [StreamingValidator.ValidateRecord].
func (v *Validator) ValidateDateLogic(doc *gedcom.Document) []Issue {
	if doc == nil {
		return nil
	}
	issues := v.getDateLogicValidator().Validate(doc)
	return v.filterByStrictness(issues)
}

// FindOrphanedReferences checks for cross-references that point to non-existent records.
// This includes FAMC, FAMS, HUSB, WIFE, CHIL, and SOUR references. It also
// reports, as warnings under the Unreciprocated* codes, a FAMC, FAMS, HUSB,
// WIFE or CHIL whose target exists but does not point back.
func (v *Validator) FindOrphanedReferences(doc *gedcom.Document) []Issue {
	if doc == nil {
		return nil
	}
	issues := v.getReferenceValidator().Validate(doc)
	return v.filterByStrictness(issues)
}

// ValidateCustomTags validates custom (underscore-prefixed) tags against the configured registry.
// Returns issues for tags that violate parent or value constraints, and optionally for unknown tags.
// This method requires a TagRegistry to be configured; if none is set, it returns nil.
func (v *Validator) ValidateCustomTags(doc *gedcom.Document) []Issue {
	if doc == nil {
		return nil
	}
	// Skip if no registry configured
	if v.config == nil || v.config.TagRegistry == nil {
		return nil
	}
	issues := v.getTagValidator().Validate(doc)
	return v.filterByStrictness(issues)
}

// FindPotentialDuplicates detects potential duplicate individuals based on
// name similarity and birth date proximity.
//
// It deliberately ignores ValidateOptions.SkipDuplicateDetection: that option
// removes duplicate detection from the ValidateAll sweep, whereas calling this
// method is an explicit request for duplicates, and returning none would be
// surprising. DuplicateConfig.MaxGroupSize still applies, so oversized surname
// groups are skipped here as well; use [Validator.FindPotentialDuplicatesReport]
// to learn when that happened.
func (v *Validator) FindPotentialDuplicates(doc *gedcom.Document) []DuplicatePair {
	if doc == nil {
		return nil
	}
	return v.getDuplicateDetector().FindDuplicates(doc)
}

// FindPotentialDuplicatesReport is [Validator.FindPotentialDuplicates] plus the
// issues describing any analysis that DuplicateConfig.MaxGroupSize suppressed.
//
// It exists so a caller working through a configured Validator can tell an
// empty result from an incomplete one without reaching past the abstraction to
// rebuild a [DuplicateDetector] from the same options by hand.
//
// Like FindPotentialDuplicates it ignores ValidateOptions.SkipDuplicateDetection,
// and unlike [Validator.ValidateAll] it applies neither Strictness nor
// MaxErrors filtering — the report is returned whole.
func (v *Validator) FindPotentialDuplicatesReport(doc *gedcom.Document) DuplicateReport {
	if doc == nil {
		return DuplicateReport{}
	}
	return v.getDuplicateDetector().FindDuplicatesReport(doc)
}

// ValidateEncoding validates GEDCOM 7.0 encoding requirements.
// This checks that GEDCOM 7.0 files use UTF-8 encoding and do not contain
// banned C0 control characters.
// For GEDCOM 5.5 and 5.5.1, no encoding restrictions are enforced.
func (v *Validator) ValidateEncoding(doc *gedcom.Document) []Issue {
	if doc == nil {
		return nil
	}
	issues := v.getEncodingValidator().Validate(doc)
	return v.filterByStrictness(issues)
}

// ValidateNotePointers checks note-pointer invariants on media object records.
// A media object's NoteXRefs and SharedNoteXRefs partition its note pointers, so a
// pointer listed in both is reported. Media objects are the only records checked --
// no other entity splits NOTE from SNOTE, so no other entity has this invariant to
// violate. See [NoteValidator] for why the shape occurs, what is out of scope, and
// what each issue carries.
func (v *Validator) ValidateNotePointers(doc *gedcom.Document) []Issue {
	if doc == nil {
		return nil
	}
	issues := v.getNoteValidator().ValidateNotePointers(doc)
	return v.filterByStrictness(issues)
}

// ValidateEntityTags runs the ENTITY_TAGS_DIVERGED check alone: it reports the
// header and each record whose typed fields would encode differently from its
// raw Tags, a typed edit Encode would silently drop until encoder.SyncTags
// carries it into Tags. See [CodeEntityTagsDiverged] for what each issue
// carries. It runs whether or not ValidateOptions.CheckEntityTags is set,
// since calling it asks for the check, and like the other single checks it
// applies Strictness, SkipRules and MaxErrors; at the default strictness the
// Info issue reporting that SyncTags fails on the document is dropped.
func (v *Validator) ValidateEntityTags(doc *gedcom.Document) []Issue {
	if doc == nil {
		return nil
	}
	return v.filterByStrictness(validateEntityTags(doc))
}

// QualityReport generates a data quality report for the document, combining
// validation issues with data completeness statistics.
//
// The report runs the same checks as [Validator.ValidateAll], except the
// opt-in name style checks (ValidateOptions.StyleChecks) -- the
// spec-conformance ones land in [QualityReport].ConformanceIssues -- so its
// counts are not clean for a document ValidateAll flags. It differs from
// ValidateAll in filtering, not coverage: it reports every severity and applies
// none of Strictness, SkipRules, MaxErrors, SkipDuplicateDetection or
// SkipEncodingValidation.
func (v *Validator) QualityReport(doc *gedcom.Document) *QualityReport {
	if doc == nil {
		return &QualityReport{
			Errors:             []Issue{},
			Warnings:           []Issue{},
			Info:               []Issue{},
			DateLogicIssues:    []Issue{},
			ReferenceIssues:    []Issue{},
			DuplicateIssues:    []Issue{},
			CompletenessIssues: []Issue{},
			ConformanceIssues:  []Issue{},
		}
	}
	return v.getQualityAnalyzer().Analyze(doc)
}

// filterByStrictness filters issues based on the configured strictness level.
func (v *Validator) filterByStrictness(issues []Issue) []Issue {
	if len(issues) == 0 {
		return issues
	}

	strictness := StrictnessNormal
	if v.config != nil {
		strictness = v.config.Strictness
	}

	var result []Issue
	switch strictness {
	case StrictnessRelaxed:
		// Only errors
		for _, issue := range issues {
			if issue.Severity == SeverityError {
				result = append(result, issue)
			}
		}
	case StrictnessNormal:
		// Errors and warnings
		for _, issue := range issues {
			if issue.Severity == SeverityError || issue.Severity == SeverityWarning {
				result = append(result, issue)
			}
		}
	case StrictnessStrict:
		// All issues
		result = issues
	default:
		result = issues
	}

	// Apply SkipRules filter
	result = v.filterBySkipRules(result)

	// Apply MaxErrors limit
	result = v.applyMaxErrors(result)

	return result
}

// skips reports whether SkipRules lists code.
func (v *Validator) skips(code string) bool {
	if v.config == nil {
		return false
	}
	for _, skipped := range v.config.SkipRules {
		if skipped == code {
			return true
		}
	}
	return false
}

// skipsAll reports whether SkipRules lists every one of codes.
func (v *Validator) skipsAll(codes []string) bool {
	for _, code := range codes {
		if !v.skips(code) {
			return false
		}
	}
	return true
}

// filterBySkipRules removes issues whose code matches any entry in SkipRules.
func (v *Validator) filterBySkipRules(issues []Issue) []Issue {
	if v.config == nil || len(v.config.SkipRules) == 0 {
		return issues
	}

	// Build a set for O(1) lookup
	skipSet := make(map[string]bool, len(v.config.SkipRules))
	for _, code := range v.config.SkipRules {
		skipSet[code] = true
	}

	var result []Issue
	for _, issue := range issues {
		if !skipSet[issue.Code] {
			result = append(result, issue)
		}
	}
	return result
}

// applyMaxErrors limits the number of issues returned if MaxErrors is set.
func (v *Validator) applyMaxErrors(issues []Issue) []Issue {
	if v.config == nil || v.config.MaxErrors <= 0 {
		return issues
	}

	if len(issues) > v.config.MaxErrors {
		return issues[:v.config.MaxErrors]
	}
	return issues
}
