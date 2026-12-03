// Package validator provides GEDCOM document validation functionality.
//
// This package validates GEDCOM documents against specification rules for
// different GEDCOM versions (5.5, 5.5.1, 7.0). It checks for structural
// correctness, required fields, and valid cross-references.
//
// [Validator.ValidateAll] runs every document-wide check and returns []Issue,
// each finding carrying a severity, a Code* constant, the affected record and,
// where the check has one, the source line. [Validator.Validate] returns the
// same findings as []error, each element a *Issue.
//
// # Usage
//
// For validation returning errors:
//
//	doc, _ := decoder.Decode(reader)
//	v := validator.New()
//	errs := v.Validate(doc)
//	for _, err := range errs {
//	    fmt.Printf("%v\n", err)
//	}
//
// Recover the structured finding from an error with errors.As:
//
//	for _, err := range errs {
//	    var issue *validator.Issue
//	    if errors.As(err, &issue) && issue.Code == validator.CodeBrokenXRef {
//	        fmt.Printf("broken pointer at line %d\n", issue.LineNumber)
//	    }
//	}
//
// Or work with Issues directly:
//
//	v := validator.New()
//	issues := v.ValidateAll(doc)
//	for _, issue := range issues {
//	    fmt.Printf("[%s] %s: %s\n", issue.Severity, issue.Code, issue.Message)
//	}
//
// # Overlap with decode diagnostics
//
// The findings of this package and the decoder's diagnostics
// (decoder.DecodeResult.Diagnostics) are not disjoint: a finding can appear
// in both. For a decoded document the only code for which it can is
// DUPLICATE_XREF ([CodeDuplicateXRef] here, decoder.CodeDuplicateXRef there).
// A lenient decode reports each record that redefines an XRef, and
// [Validator.ValidateAll], [Validator.QualityReport] and [StreamingValidator]
// report the same record on the same line, because they also cover documents that were built in
// code or decoded in strict mode, where there is no diagnostic. The
// file-structure codes ([CodeMissingHEAD] and the rest) are reported by
// [StreamingValidator] for a streamed file, whose HEAD and TRLR records it
// sees, and by the decoder for a decoded one; [Validator.ValidateAll] never
// reports them, as a Document keeps neither line. Every other code is
// reported by one package only.
//
// A caller that reports both lists can pass the issues through
// gedcomgo.WithoutDiagnosed, which drops each DUPLICATE_XREF issue whose line
// a diagnostic already reports and keeps the rest:
//
//	result, err := decoder.DecodeWithDiagnostics(reader, nil)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	issues := validator.New().ValidateAll(result.Document)
//	issues = gedcomgo.WithoutDiagnosed(issues, result.Diagnostics)
//
// # Individual Validators
//
// You can run specific validators independently:
//
//	v := validator.New()
//	dateIssues := v.ValidateDateLogic(doc)      // Check date logic
//	refIssues := v.FindOrphanedReferences(doc)  // Find broken references
//	duplicates := v.FindPotentialDuplicates(doc) // Find potential duplicates
//
// Duplicate detection skips any surname group larger than
// [DuplicateConfig.MaxGroupSize] and compares a given name longer than
// [DuplicateConfig.MaxNameRunes] on its prefix. Use
// [Validator.FindPotentialDuplicatesReport] instead of
// [Validator.FindPotentialDuplicates] to tell an empty result from an
// incomplete one.
//
// # Grammar Conformance
//
// Set [ValidatorConfig.CheckGrammar] to hold every structure against the
// specification's structure tables for the declared version: substructure
// placement, cardinality, required substructures, enumeration values, payload
// datatypes, version-foreign tags and 7.0 deprecations
// ([CodeUnexpectedSubstructure] and the codes listed with it). It is off by
// default; the tables are generated from testdata/spec by go generate.
//
//	v := validator.NewWithOptions(&validator.ValidateOptions{CheckGrammar: true})
//	issues := v.ValidateAll(doc)
//
// # Name Style Checks
//
// List codes in [ValidatorConfig.StyleChecks] to report habits in personal
// names that are valid GEDCOM, such as a surname in capitals or a nickname in
// quotes ([CodeNameAllCaps] and the codes listed with it). Each is off until
// listed; [AllStyleChecks] lists them all, each check's Code being the value to
// list (see its example for turning on every one).
//
//	v := validator.NewWithOptions(&validator.ValidateOptions{
//		StyleChecks: []string{validator.CodeNameAllCaps},
//	})
//	issues := v.ValidateAll(doc)
//
// # Quality Reports
//
// Combine validation issues with completeness statistics. The report runs the
// same checks as ValidateAll, less the name style checks, but applies no
// Strictness, SkipRules or MaxErrors filtering -- see [Validator.QualityReport]:
//
//	v := validator.New()
//	report := v.QualityReport(doc)
//	fmt.Printf("Errors: %d, Warnings: %d\n", report.ErrorCount, report.WarningCount)
//	fmt.Printf("Birth date coverage: %.0f%%\n", report.BirthDateCoverage*100)
//
// # Options
//
// Use [NewWithOptions] together with [ValidateOptions] to customize validation
// behavior. Every option applies to Validate and ValidateAll alike.
// [ValidatorConfig] is retained as a backward-compatible alias.
// Call [DefaultOptions] for a populated starting point.
//
//   - Strictness             — StrictnessRelaxed | StrictnessNormal (default) | StrictnessStrict
//   - MaxErrors              — cap collected issues (0 = unlimited)
//   - SkipRules              — issue codes to exclude (e.g. []string{validator.CodeMissingSUBM})
//   - DateLogic              — date-logic thresholds (e.g. MaxReasonableAge)
//   - Duplicates             — duplicate-detection thresholds
//   - TagRegistry            — definitions for custom (underscore) tags
//   - ValidateCustomTags     — enable custom-tag validation against registry
//   - SkipEncodingValidation — disable GEDCOM 7.0 encoding checks
//   - SkipDuplicateDetection — drop duplicate detection from the ValidateAll sweep
//
// Example combining strictness with skip rules:
//
//	opts := &validator.ValidateOptions{
//	    Strictness: validator.StrictnessStrict,
//	    MaxErrors:  100,
//	    SkipRules:  []string{validator.CodeMissingSUBM},
//	    DateLogic:  &validator.DateLogicConfig{MaxReasonableAge: 110},
//	}
//	issues := validator.NewWithOptions(opts).ValidateAll(doc)
package validator
