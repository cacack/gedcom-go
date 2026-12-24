// quality.go provides comprehensive data quality reporting for GEDCOM documents.
//
// The QualityAnalyzer aggregates results from all validators (date logic, references,
// duplicates) and calculates data completeness metrics to provide a comprehensive
// quality overview of a GEDCOM file.

package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// QualityReport contains aggregated validation results and data completeness statistics.
type QualityReport struct {
	// Summary counts
	TotalIndividuals int `json:"total_individuals"`
	TotalFamilies    int `json:"total_families"`
	TotalSources     int `json:"total_sources"`

	// Data completeness counts
	IndividualsWithBirthDate int `json:"individuals_with_birth_date"`
	IndividualsWithDeathDate int `json:"individuals_with_death_date"`
	IndividualsWithSources   int `json:"individuals_with_sources"`
	IndividualsWithPlaces    int `json:"individuals_with_places"`

	// Percentages (calculated) - 0.0 to 1.0
	BirthDateCoverage float64 `json:"birth_date_coverage"`
	DeathDateCoverage float64 `json:"death_date_coverage"`

	// SourceCoverage is IndividualsWithSources / TotalIndividuals. An
	// individual counts when a source citation (SOUR) sits directly under the
	// record, one of its names, one of its events (a GEDCOM 7.0 negative
	// assertion, NO <EVENT>, included) or one of its attributes. Citations
	// anywhere else do not count: on the individual's families, or beneath
	// its sex, associations, LDS ordinances, notes, media links or a name's
	// phonetic and romanized variations.
	SourceCoverage float64 `json:"source_coverage"`

	// Issues by severity
	Errors   []Issue `json:"errors"`
	Warnings []Issue `json:"warnings"`
	Info     []Issue `json:"info"`

	// Issues by category
	DateLogicIssues []Issue `json:"date_logic_issues"`
	ReferenceIssues []Issue `json:"reference_issues"`

	// DuplicateIssues holds one CodePotentialDuplicate issue per candidate
	// pair, and may additionally hold a single CodeDuplicateDetectionLimited
	// issue reporting surname groups that DuplicateConfig.MaxGroupSize
	// suppressed. Count pairs by filtering on CodePotentialDuplicate rather
	// than taking len() of this slice.
	DuplicateIssues []Issue `json:"duplicate_issues"`

	// CompletenessIssues holds the data-quality heuristics: missing birth
	// dates and sources (SeverityInfo), and the nameless individuals
	// (CodeMissingName) and memberless families (CodeEmptyFamily) that
	// [Validator.ValidateAll] also reports at SeverityWarning. None is a spec
	// rule.
	CompletenessIssues []Issue `json:"completeness_issues"`
	CustomTagIssues    []Issue `json:"custom_tag_issues"`

	// ConformanceIssues holds the spec-conformance checks that
	// [Validator.ValidateAll] also runs and the categories above do not
	// cover: the header, encoding and record-level checks. With them and the
	// heuristics in CompletenessIssues, the report's counts cover the same
	// issue set as ValidateAll.
	ConformanceIssues []Issue `json:"conformance_issues"`

	// GrammarIssues holds the grammar conformance check's issues
	// ([CodeUnexpectedSubstructure] and the codes listed with it). It is
	// filled only when the check is enabled (ValidatorConfig.CheckGrammar or
	// WithGrammarCheck) and is empty otherwise.
	GrammarIssues []Issue `json:"grammar_issues"`

	// Summary counts
	TotalIssues  int `json:"total_issues"`
	ErrorCount   int `json:"error_count"`
	WarningCount int `json:"warning_count"`
	InfoCount    int `json:"info_count"`
}

// String returns a human-readable summary of the quality report.
func (r *QualityReport) String() string {
	var sb strings.Builder

	sb.WriteString("GEDCOM Quality Report\n")
	sb.WriteString("=====================\n")
	fmt.Fprintf(&sb, "Records: %d individuals, %d families, %d sources\n",
		r.TotalIndividuals, r.TotalFamilies, r.TotalSources)

	sb.WriteString("\nData Completeness:\n")
	fmt.Fprintf(&sb, "- Birth dates: %.0f%% (%d/%d)\n",
		r.BirthDateCoverage*100, r.IndividualsWithBirthDate, r.TotalIndividuals)
	fmt.Fprintf(&sb, "- Sources: %.0f%% (%d/%d)\n",
		r.SourceCoverage*100, r.IndividualsWithSources, r.TotalIndividuals)

	fmt.Fprintf(&sb, "\nIssues Found: %d total\n", r.TotalIssues)
	fmt.Fprintf(&sb, "- Errors: %d\n", r.ErrorCount)
	fmt.Fprintf(&sb, "- Warnings: %d\n", r.WarningCount)
	fmt.Fprintf(&sb, "- Info: %d\n", r.InfoCount)

	// Top issues by code
	if r.TotalIssues > 0 {
		sb.WriteString("\nTop Issues:\n")
		issueCounts := r.countIssuesByCode()
		// Sort by count descending
		type codeCount struct {
			code  string
			count int
		}
		var counts []codeCount
		for code, count := range issueCounts {
			counts = append(counts, codeCount{code, count})
		}
		sort.Slice(counts, func(i, j int) bool {
			return counts[i].count > counts[j].count
		})
		// Show top 5
		for i, cc := range counts {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&sb, "- %s: %d\n", cc.code, cc.count)
		}
	}

	return sb.String()
}

// countIssuesByCode returns a map of issue codes to their counts.
func (r *QualityReport) countIssuesByCode() map[string]int {
	counts := make(map[string]int)
	allIssues := append(append(append([]Issue{}, r.Errors...), r.Warnings...), r.Info...)
	for _, issue := range allIssues {
		counts[issue.Code]++
	}
	return counts
}

// JSON returns the report in JSON format.
func (r *QualityReport) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

// IssuesForRecord returns all issues affecting a specific record.
func (r *QualityReport) IssuesForRecord(xref string) []Issue {
	var result []Issue
	allIssues := append(append(append([]Issue{}, r.Errors...), r.Warnings...), r.Info...)
	for _, issue := range allIssues {
		if issue.RecordXRef == xref || issue.RelatedXRef == xref {
			result = append(result, issue)
		}
	}
	return result
}

// IssuesByCode returns all issues with a specific error code.
func (r *QualityReport) IssuesByCode(code string) []Issue {
	var result []Issue
	allIssues := append(append(append([]Issue{}, r.Errors...), r.Warnings...), r.Info...)
	for _, issue := range allIssues {
		if issue.Code == code {
			result = append(result, issue)
		}
	}
	return result
}

// QualityAnalyzer aggregates validation results from multiple validators.
type QualityAnalyzer struct {
	dateLogic    *DateLogicValidator
	references   *ReferenceValidator
	duplicates   *DuplicateDetector
	tagValidator *TagValidator

	// checkEntityTags adds the ENTITY_TAGS_DIVERGED check (WithEntityTagsCheck).
	checkEntityTags bool

	// checkGrammar adds the grammar conformance check (WithGrammarCheck).
	checkGrammar bool
}

// QualityOption is a functional option for configuring QualityAnalyzer.
type QualityOption func(*QualityAnalyzer)

// WithDateLogicConfig returns a QualityOption that sets the date logic configuration.
func WithDateLogicConfig(config *DateLogicConfig) QualityOption {
	return func(a *QualityAnalyzer) {
		a.dateLogic = NewDateLogicValidator(config)
	}
}

// WithDuplicateConfig returns a QualityOption that sets the duplicate detection configuration.
func WithDuplicateConfig(config *DuplicateConfig) QualityOption {
	return func(a *QualityAnalyzer) {
		a.duplicates = NewDuplicateDetector(config)
	}
}

// WithTagRegistry returns a QualityOption that enables custom tag validation.
// When a registry is provided, custom tags are validated against registry definitions.
// Unknown custom tags are reported as warnings.
func WithTagRegistry(registry *TagRegistry) QualityOption {
	return func(a *QualityAnalyzer) {
		a.tagValidator = NewTagValidator(registry, true)
	}
}

// WithEntityTagsCheck returns a QualityOption that adds the
// ENTITY_TAGS_DIVERGED check to the report's conformance issues. That check
// encodes and decodes the document to compare its typed fields with its raw
// Tags, about a round trip's cost (see docs/guides/performance.md), so it is
// off by default. It is the analyzer's counterpart of
// ValidatorConfig.CheckEntityTags.
func WithEntityTagsCheck() QualityOption {
	return func(a *QualityAnalyzer) {
		a.checkEntityTags = true
	}
}

// WithGrammarCheck returns a QualityOption that adds the grammar
// conformance check, filing its issues under GrammarIssues. It is the
// analyzer's counterpart of ValidatorConfig.CheckGrammar.
func WithGrammarCheck() QualityOption {
	return func(a *QualityAnalyzer) {
		a.checkGrammar = true
	}
}

// NewQualityAnalyzer creates a new QualityAnalyzer with the given options.
// By default, it creates validators with their default configurations.
func NewQualityAnalyzer(opts ...QualityOption) *QualityAnalyzer {
	a := &QualityAnalyzer{
		dateLogic:  NewDateLogicValidator(nil),
		references: NewReferenceValidator(),
		duplicates: NewDuplicateDetector(nil),
	}

	for _, opt := range opts {
		opt(a)
	}

	return a
}

// Analyze runs every check [Validator.ValidateAll] runs, plus completeness
// metrics, and aggregates the issues by severity. Unlike ValidateAll it applies
// no Strictness, SkipRules or MaxErrors filtering.
func (a *QualityAnalyzer) Analyze(doc *gedcom.Document) *QualityReport {
	report := &QualityReport{
		Errors:             []Issue{},
		Warnings:           []Issue{},
		Info:               []Issue{},
		DateLogicIssues:    []Issue{},
		ReferenceIssues:    []Issue{},
		DuplicateIssues:    []Issue{},
		CompletenessIssues: []Issue{},
		CustomTagIssues:    []Issue{},
		ConformanceIssues:  []Issue{},
		GrammarIssues:      []Issue{},
	}

	if doc == nil {
		return report
	}

	// Calculate summary counts
	individuals := doc.Individuals()
	families := doc.Families()
	sources := doc.Sources()

	report.TotalIndividuals = len(individuals)
	report.TotalFamilies = len(families)
	report.TotalSources = len(sources)

	// Run validators
	a.runDateLogicValidator(doc, report)
	a.runReferenceValidator(doc, report)
	a.runDuplicateDetector(doc, report)
	a.runTagValidator(doc, report)
	a.runConformanceChecks(doc, report)
	if a.checkGrammar {
		report.GrammarIssues = append(report.GrammarIssues, validateGrammar(context.Background(), doc)...)
	}

	// Calculate completeness metrics and generate completeness issues,
	// including the record-structure heuristics ValidateAll also reports.
	report.CompletenessIssues = append(report.CompletenessIssues, validateRecordStructure(doc)...)
	a.calculateCompleteness(individuals, report)

	// Aggregate issues by severity
	a.aggregateIssues(report)

	return report
}

// runDateLogicValidator runs date logic validation and adds issues to the report.
func (a *QualityAnalyzer) runDateLogicValidator(doc *gedcom.Document, report *QualityReport) {
	issues := a.dateLogic.Validate(doc)
	report.DateLogicIssues = issues
}

// runReferenceValidator runs reference validation and adds issues to the report.
func (a *QualityAnalyzer) runReferenceValidator(doc *gedcom.Document, report *QualityReport) {
	report.ReferenceIssues = a.references.Validate(doc)
	report.ReferenceIssues = append(report.ReferenceIssues, validateUnreferencedRecords(doc)...)
}

// runDuplicateDetector runs duplicate detection and converts results to issues.
// Any limit issues join the pairs in DuplicateIssues so aggregateIssues routes
// them into Warnings: a report that silently dropped the notice would present a
// partial sweep as a complete one.
func (a *QualityAnalyzer) runDuplicateDetector(doc *gedcom.Document, report *QualityReport) {
	result := a.duplicates.FindDuplicatesReport(doc)
	for _, pair := range result.Pairs {
		report.DuplicateIssues = append(report.DuplicateIssues, pair.ToIssue())
	}
	report.DuplicateIssues = append(report.DuplicateIssues, result.LimitIssues...)
}

// runTagValidator runs custom tag validation if a tag validator is configured.
func (a *QualityAnalyzer) runTagValidator(doc *gedcom.Document, report *QualityReport) {
	if a.tagValidator == nil {
		return
	}
	issues := a.tagValidator.Validate(doc)
	report.CustomTagIssues = issues
}

// runConformanceChecks runs the spec-conformance checks that ValidateAll runs
// and the record-quality validators above do not, so the report's counts are
// not clean for a document ValidateAll flags. The record-level checks come
// from recordChecks, which ValidateAll also calls; the header, entity-tags and
// encoding checks mirror ValidateAll's own calls.
func (a *QualityAnalyzer) runConformanceChecks(doc *gedcom.Document, report *QualityReport) {
	var issues []Issue
	issues = append(issues, NewHeaderValidator().ValidateHeader(doc)...)
	issues = append(issues, recordChecks(context.Background(), doc, NewXRefValidator(), NewNoteValidator())...)
	if a.checkEntityTags {
		issues = append(issues, validateEntityTags(doc)...)
	}
	issues = append(issues, NewEncodingValidator().Validate(doc)...)
	report.ConformanceIssues = append(report.ConformanceIssues, issues...)
}

// calculateCompleteness calculates data completeness metrics and generates completeness issues.
func (a *QualityAnalyzer) calculateCompleteness(individuals []*gedcom.Individual, report *QualityReport) {
	for _, ind := range individuals {
		// Check birth date
		if ind.BirthDate() != nil {
			report.IndividualsWithBirthDate++
		} else {
			// Generate MISSING_BIRTH_DATE issue
			issue := NewIssue(
				SeverityInfo,
				CodeMissingBirthDate,
				"individual has no birth date recorded",
				ind.XRef,
			)
			report.CompletenessIssues = append(report.CompletenessIssues, issue)
		}

		// Check death date
		if ind.DeathDate() != nil {
			report.IndividualsWithDeathDate++
		}

		// Check sources
		if hasSource(ind) {
			report.IndividualsWithSources++
		} else {
			// Generate NO_SOURCES issue
			issue := NewIssue(
				SeverityInfo,
				CodeNoSources,
				"individual has no source citations",
				ind.XRef,
			)
			report.CompletenessIssues = append(report.CompletenessIssues, issue)
		}

		// Check places (any event with a place)
		if a.hasPlace(ind) {
			report.IndividualsWithPlaces++
		}
	}

	// Calculate percentages
	if report.TotalIndividuals > 0 {
		report.BirthDateCoverage = float64(report.IndividualsWithBirthDate) / float64(report.TotalIndividuals)
		report.DeathDateCoverage = float64(report.IndividualsWithDeathDate) / float64(report.TotalIndividuals)
		report.SourceCoverage = float64(report.IndividualsWithSources) / float64(report.TotalIndividuals)
	}
}

// hasPlace checks if an individual has any event with a place. Negative
// assertions (NO <EVENT>) are skipped: they record events that did not happen.
func (a *QualityAnalyzer) hasPlace(ind *gedcom.Individual) bool {
	for _, event := range ind.OccurredEvents() {
		if event.PlaceName() != "" {
			return true
		}
	}
	return false
}

// hasSource checks if an individual has a source citation on the record itself,
// a name, an event or an attribute. Unlike hasPlace it reads negative
// assertions (NO <EVENT>): a citation there supports a statement about the
// person, whether or not the event happened.
func hasSource(ind *gedcom.Individual) bool {
	if hasCitation(ind.SourceCitations) {
		return true
	}
	for _, name := range ind.Names {
		if name != nil && hasCitation(name.SourceCitations) {
			return true
		}
	}
	for _, event := range ind.Events {
		if event != nil && hasCitation(event.SourceCitations) {
			return true
		}
	}
	for _, attr := range ind.Attributes {
		if attr != nil && hasCitation(attr.SourceCitations) {
			return true
		}
	}
	return false
}

// hasCitation reports whether citations holds a non-nil entry.
func hasCitation(citations []*gedcom.SourceCitation) bool {
	for _, cite := range citations {
		if cite != nil {
			return true
		}
	}
	return false
}

// aggregateIssues collects all issues and sorts them by severity.
func (a *QualityAnalyzer) aggregateIssues(report *QualityReport) {
	// Collect all issues
	var allIssues []Issue
	allIssues = append(allIssues, report.DateLogicIssues...)
	allIssues = append(allIssues, report.ReferenceIssues...)
	allIssues = append(allIssues, report.DuplicateIssues...)
	allIssues = append(allIssues, report.CompletenessIssues...)
	allIssues = append(allIssues, report.CustomTagIssues...)
	allIssues = append(allIssues, report.ConformanceIssues...)
	allIssues = append(allIssues, report.GrammarIssues...)

	// Sort by severity (Errors first, then Warnings, then Info)
	sort.Slice(allIssues, func(i, j int) bool {
		return allIssues[i].Severity < allIssues[j].Severity
	})

	// Categorize by severity
	for _, issue := range allIssues {
		switch issue.Severity {
		case SeverityError:
			report.Errors = append(report.Errors, issue)
			report.ErrorCount++
		case SeverityWarning:
			report.Warnings = append(report.Warnings, issue)
			report.WarningCount++
		case SeverityInfo:
			report.Info = append(report.Info, issue)
			report.InfoCount++
		}
	}

	report.TotalIssues = report.ErrorCount + report.WarningCount + report.InfoCount
}
