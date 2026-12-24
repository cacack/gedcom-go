# Testing Guide

This document defines testing requirements and critical paths that must have test coverage.

## Coverage Requirements

| Level | Threshold | Enforcement |
|-------|-----------|-------------|
| Per-package | ≥85% | Pre-push hook, CI |
| Total | ≥85% | CI |
| Critical paths | 100% | Code review |

### What Coverage Measures

Coverage is a floor, not a quality measure. It records which lines ran, not whether any assertion pins what they do. In [#462](https://github.com/cacack/gedcom-go/pull/462), `mergeHeaders` sat at 100% and `merge/roundtrip_test.go` already encoded the merged document. But the test asserted record count, XRef survival and validity, none of which looked at the header, so a `HEAD` carrying two `SOUR`, two `GEDC` and two `CHAR` was written out unnoticed. Assert the content of the result, not just how many there are.

What has caught real defects is showing that a test fails without the change it covers. For a bug fix or behaviour change, revert the change, watch the named test fail, then restore it. For a new feature, stub out the new behaviour instead. Docs-only changes and pure refactors are exempt.

### Cross-Package Tests

Per-package coverage counts only tests in the same package. `internal/integration/header_writepath_test.go` runs `merge`, `converter` and `encoder` together on one document. None of that execution counts toward those packages' numbers.

So a package with cross-package tests can look under-covered when it isn't. Don't "fix" it by duplicating behaviour in a weaker same-package test. To see the attributed number, pass `-coverpkg`:

```bash
go test -coverpkg=./converter -coverprofile=cross.out . ./internal/integration ./converter
go tool cover -func=cross.out
```

The `total:` line is the attributed figure: `converter`'s own tests plus the tests in the root package and `internal/integration/`. This is a reporting aid, not a threshold. The gate stays on per-package numbers.

Put a new cross-package test, such as a round trip through several packages, in `internal/integration/`, a test-only package. Tests of the `gedcomgo` facade stay in the root package. The `TestMain` of `internal/integration/` changes to the module root, as the one in `internal/docclaims/` does. Helpers that more than one test package uses (the fixture walk, the round-trip known-bad lists, the allowlist) live in `internal/testcorpus/`.

### Considered and Declined

These alternatives were weighed and declined in [#409](https://github.com/cacack/gedcom-go/issues/409) (October 2026). If any is adopted later, update this section in the same change.

- **Assertion-presence lint** (flag tests that only check `err`): every defect cited there had an assertion, but it compared counts. A lint would have passed all of them.
- **Suite-wide mutation testing**: it adds a tool and slow runs. The per-change revert check above gives the same evidence where it matters.
- **Patch-coverage threshold**: it is the same line-counting measure on a smaller window, and it would reward line-hitting tests for new code.

### Documentation-Claims Tests

Tests that check a documentation or repository fact against the code (README, FEATURES, USAGE, SECURITY, doc snippets, the Go floor, dependency claims, conflict markers) live in `internal/docclaims/`, a test-only package. They don't call the `gedcomgo` facade as their subject, so they stay out of the root package. Its `TestMain` changes to the module root, so tests there open `README.md`, `docs/` and `testdata/` by repo-relative path. Run them with `go test ./internal/docclaims`.

## Critical Paths (Must Have Tests)

These code paths handle core functionality where bugs would cause data loss or corruption. They require 100% test coverage and explicit edge case testing.

### Parser (`parser/`)

| Function | Why Critical | Required Tests |
|----------|--------------|----------------|
| `(*Parser).ParseLine()` | Extracts level, XRef, tag, and value from every line | Valid lines, malformed lines, edge cases |
| `(*Parser).Parse()` | Assembles the full line stream for a document | Multi-record files, nesting, line endings |
| `(*Parser).ParseWithOptions()` | Strict vs. lenient error handling | Strict/lenient modes, max-errors, recovery |

### Decoder (`decoder/`)

| Function | Why Critical | Required Tests |
|----------|--------------|----------------|
| `Decode()` / `DecodeWithOptions()` | Main entry points | Valid files, malformed, large files |
| `DecodeWithDiagnostics()` | Lossless error collection during decode | Recovered records, error codes, strict vs. lenient |
| `parseIndividual()` (internal) | Most common record type | All INDI substructures |
| `parseFamily()` (internal) | Relationship data | FAM links, children, events, attributes (`CENS`, `FACT`, `NCHI`, `RESI`) |

### Encoder (`encoder/`)

| Function | Why Critical | Required Tests |
|----------|--------------|----------------|
| `Encode()` / `EncodeWithOptions()` | Output generation | Round-trip fidelity |
| `writeRecord()` (internal) | Record serialization | All record types |
| `textToTags()` / `concsplit.Fold()` (internal) | CONC/CONT splitting and newline-safe text output on the typed-entity path | Special characters, newlines, long lines |
| `writeTag()` / `concsplit.Lines()` (internal) | CONT splitting on the raw-tag path — a value carrying a line break must not be written inline, or the output is a continuation with no level and no tag that this library cannot read back ([#419](https://github.com/cacack/gedcom-go/issues/419)) | LF, CRLF and bare CR in a value; leading, trailing and consecutive breaks; encoded output re-decodes |

### Date Parsing (`gedcom/date.go`)

| Function | Why Critical | Required Tests |
|----------|--------------|----------------|
| `ParseDate()` | Date interpretation | All formats from GEDCOM spec |
| `Validate()` | Data integrity | Invalid dates, leap years, edge cases |
| `Compare()` | Sorting/ordering | Partial dates, BC dates, ranges, dual years |
| `Bounds()` | Provable ordering in date-logic validation | Partial dates, modifiers, ranges, dual years, calendars |
| Dual dating | Historical accuracy | `1750/51` format |
| BC dates | Chronological ordering | `44 BC`, comparison |
| Date phrases | Lossless representation | `(unknown)`, `(about 1850)` |

### Validator (`validator/`)

| Function | Why Critical | Required Tests |
|----------|--------------|----------------|
| `(*Validator).Validate()` / `ValidateAll()` | Error detection | All error types |
| `(*XRefValidator).ValidateXRefs()` | Cross-reference integrity | Missing refs, malformed XRefs |
| `(*ReferenceValidator).Validate()` | Link integrity | Broken refs, orphans |

### Character Encoding (`charset/`)

| Function | Why Critical | Required Tests |
|----------|--------------|----------------|
| `DetectBOM()` / `DetectEncodingFromHeader()` | Encoding detection | UTF-8, UTF-16, ANSEL, BOM detection |
| `NewReader()` / `NewReaderWithEncoding()` | Character conversion to UTF-8 | All supported encodings |

### GEDZIP Archives (`gedzip/`)

| Function | Why Critical | Required Tests |
|----------|--------------|----------------|
| `ClassifyFileRef()` | Turns a `FILE` payload into an archive entry name | Every File Path rule, literal and percent-escaped; no result is absolute or holds `..`, a backslash or a control character |
| `NewReader()` limits and entry usability | Bound hostile archives before anything is inflated | Each `ReadOptions` limit; encrypted, symlink, unsupported-method, duplicate and unsafely named entries |

## Test Patterns

### Table-Driven Tests (Required)

All parsing functions must use table-driven tests to explicitly enumerate edge cases:

```go
func TestParseDate(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    *Date
        wantErr bool
    }{
        // Happy paths
        {"exact date", "25 DEC 2020", &Date{Day: 25, Month: 12, Year: 2020}, false},
        {"year only", "1850", &Date{Year: 1850}, false},

        // Edge cases
        {"leap year valid", "29 FEB 2000", &Date{Day: 29, Month: 2, Year: 2000}, false},

        // Error cases
        {"empty", "", nil, true},
        {"signed year", "-500", nil, true},
        {"invalid month", "25 XXX 2020", nil, true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := ParseDate(tt.input)
            // assertions...
        })
    }
}
```

### Round-Trip Tests (Required for Encoder)

Any data that can be encoded must survive a decode→encode→decode cycle. The `gedcom/testing` package provides the assertion: `AssertRoundTrip(t *testing.T, input []byte, opts ...Option)` decodes the input, encodes it, decodes the result and fails the test on any semantic difference.

```go
import (
    "os"
    "testing"

    gedcomtesting "github.com/cacack/gedcom-go/v3/gedcom/testing"
)

func TestRoundTrip(t *testing.T) {
    data, err := os.ReadFile("testdata/gedcom-5.5.1/comprehensive.ged")
    if err != nil {
        t.Fatal(err)
    }

    gedcomtesting.AssertRoundTrip(t, data)
}
```

`CheckRoundTrip` in the same package returns the differences as a report instead of failing a test.

### Spec-Generated Path Sweep

`TestSpecPaths` (`decoder/spec_paths_test.go`) generates whole, valid documents from the vendored specification tables under `testdata/spec` on every run -- nothing is committed as a fixture -- and runs each one down every path a document takes through the library. The documents come from `decoder/spec_cases_test.go`, which extends the coverage harness along three axes:

- **Placement**: every acyclic context path the tables allow for each structure, up to six lines deep (`specCaseMaxDepth`), with the substructures each line requires and the records its pointers name filled in. Every (superstructure, tag) pair of 7.0, 5.5.1 and 5.5 is reached.
- **Payload**: every member of every enumeration set; date, age, time, coordinate and name variants (for 7.0 sampled from the ABNF oracle of ADR 0013, for 5.x read from the printed primitive definitions); a multi-line free-text value (`CONT`, and `CONC` in 5.x); and an extension (`_X`) child under every structure that allows substructures.
- **Path**: decode → encode → decode on the raw write path and the typed one (record `Tags` cleared), comparing typed models; the validator with `CheckGrammar` for the document's own version; and the converter to every other version, whose output must pass that version's grammar check or carry a matching report entry.

The test logs how many (path, payload) cases it ran per version and shape. Known failures live in `decoder/spec_paths_gaps_test.go`, each naming the issue that tracks it; a failure no entry explains fails the test, and so does an entry that explains nothing, so fixing a gap means deleting its line. Hand-written fixtures remain for vendor dialects and lenient parsing.

The full sweep (about 28,000 cases) takes about 2.5 s, or 20 s with `-race`. Under `-short` it runs every payload case and one placement case in eight, and does not report stale entries.

### API Parity and Version Round Trip

Some bugs live between two APIs that answer the same question, each tested alone. `api_parity_test.go` (root package) compares such pairs: `Parser.Parse`, `parser.Records` and `LazyParser` over every fixture's bytes; `Date.ToTime` against `Date.Bounds`, and `Date.Compare` within one calendar against the same day in another, over generated dates; and the `GEDC` header `converter.Convert` writes against the one `EncodeOptions.TargetVersion` writes. Its header comment also names the two pairs tested in their own packages, beside helpers they share there: `Decode` against the streaming decode (`decoder.TestDecodeRecord_MatchesDecodeOnTestdata`) and `ValidateAll` against `StreamingValidator` (`validator.TestStreamingValidator_ParityWithValidateAll`).

`internal/integration/version_roundtrip_test.go` converts every 5.5.1 fixture to 7.0 and back (and every 5.5 fixture to 7.0 and back to 5.5) and fails on a record whose typed model changed with no report note naming it, a header field changed with no report entry, or a structure the downgrade dropped that the source never carried: one the upgrade built from source content and the downgrade cannot read back.

Each intended or known difference is an allowlist entry beside its test, giving the documented contract that makes it intended or the issue tracking it. As in the spec sweep, a difference no entry explains fails the test, and so does an entry that explains nothing.

### Error Message Tests (Required)

Error messages must be tested to ensure they contain actionable information:

```go
func TestValidateErrorMessages(t *testing.T) {
    date, err := gedcom.ParseDate("30 FEB 2020")
    if err != nil {
        t.Fatalf("ParseDate() error = %v", err)
    }

    err = date.Validate()
    if err == nil {
        t.Fatal("Validate() = nil, want an error for 30 FEB")
    }
    for _, want := range []string{"February", "29"} {
        if !strings.Contains(err.Error(), want) {
            t.Errorf("Validate() error = %q, want it to contain %q", err, want)
        }
    }
}
```

## Adding New Features

When adding new functionality:

1. **Write tests first** (TDD approach per constitution)
2. **Cover the critical path** - What's the main success scenario?
3. **Cover edge cases** - What inputs are unusual but valid?
4. **Cover error cases** - What should fail and how?
5. **Check coverage** - Run `go test -cover ./package`

### Checklist for New Features

- [ ] Unit tests for all exported functions
- [ ] Table-driven tests for parsing logic
- [ ] Error case tests with message validation
- [ ] Integration test with real GEDCOM data (if applicable)
- [ ] Benchmark test (if performance-sensitive)
The test items below also appear in the [PR template](../.github/pull_request_template.md). This section is the authoritative wording.

- [ ] Each test for a bug fix or behaviour change was shown to fail without that change (N/A for docs and refactors)
- [ ] Assertions check content, not just counts
- [ ] Coverage ≥85% per package (a floor, not evidence of quality)

## Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Check specific package coverage
go test -cover ./gedcom

# Generate HTML coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run benchmarks
go test -bench=. ./...
```

## CI Coverage Enforcement

The CI pipeline enforces coverage via:

1. **go-test-coverage action** - Fails if any package < 85%
2. **Codecov integration** - Historical tracking and PR comments
3. **Per-package report** - Shows exactly which packages need attention

If CI fails due to coverage:

1. Check the coverage report in the CI output
2. Identify uncovered lines with `go tool cover -html=coverage.out`
3. Add tests for critical paths first
4. Focus on branches (if/else) not just lines
5. If the package is exercised from another package's tests, check the attributed number first (see [Cross-Package Tests](#cross-package-tests))
