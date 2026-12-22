# gedcom-go

[![CI](https://github.com/cacack/gedcom-go/actions/workflows/ci.yml/badge.svg)](https://github.com/cacack/gedcom-go/actions/workflows/ci.yml)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/cacack/gedcom-go/badge)](https://scorecard.dev/viewer/?uri=github.com/cacack/gedcom-go)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/12809/badge)](https://www.bestpractices.dev/projects/12809)
[![codecov](https://codecov.io/gh/cacack/gedcom-go/graph/badge.svg)](https://codecov.io/gh/cacack/gedcom-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/cacack/gedcom-go/v3)](https://goreportcard.com/report/github.com/cacack/gedcom-go/v3)
[![GoDoc](https://pkg.go.dev/badge/github.com/cacack/gedcom-go/v3.svg)](https://pkg.go.dev/github.com/cacack/gedcom-go/v3)
[![Release](https://img.shields.io/github/v/release/cacack/gedcom-go)](https://github.com/cacack/gedcom-go/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/github/go-mod/go-version/cacack/gedcom-go)](https://github.com/cacack/gedcom-go)

A pure Go library for parsing and validating GEDCOM (GEnealogical Data COMmunication) files.

## Features

- **Multi-version Support**: Parse and write GEDCOM 5.5, 5.5.1, and 7.0 with automatic version detection
- **Version Conversion**: Bidirectional conversion between versions with transformation tracking
- **Historical Calendar Support**: Parse dates in Julian, Hebrew, and French Republican calendars with conversion
- **GEDZIP Archives**: Read and write GEDCOM 7 `.gdz` packages, with media read lazily and size limits for untrusted uploads
- **Streaming APIs**: Memory-efficient parsing and encoding for very large files (1M+ records)
- **Comprehensive Validation**: Date logic, orphaned references, duplicates, and quality reports
- **Record-level Diff**: Records added, removed and modified between two documents, with the changed lines, ignoring reordering that does not change meaning
- **Vendor Extensions**: Parse Ancestry.com and FamilySearch custom tags
- **Minimal Dependencies**: only `golang.org/x/text` (Go's extended standard library) for encoding transforms; no third-party dependencies
- **Well-tested**: per-package test coverage floor of ≥85% enforced in CI (currently ~98% measured), with multi-platform CI

See [FEATURES.md](FEATURES.md) for the complete feature list including all supported record types, events, attributes, and encoding details.

## Compatibility

Support status for common genealogy software:

| Software | Status |
|----------|--------|
| Ancestry.com | ✅ Real export tested (2025) |
| FamilySearch | ✅ Real export tested (2025, GEDCOM 5.5.1) |
| MyHeritage | ✅ Real exports tested (2025 web + Family Tree Builder 8 desktop) |
| Gramps | ✅ Real export tested (2025) |
| RootsMagic | ✅ Real export tested (2026) |
| Legacy Family Tree | ✅ Real export tested (Legacy 10, 2025) |
| Ancestris | ✅ Real export tested (v11) |
| Family Tree Maker | ⚠️ Current versions untested (real FTM 17 export ✅) |

Plus vintage-platform coverage (PAF, Family Origins, The Master Genealogist, My Roots, EasyTree, webtreeprint) from real vendored exports. Brother's Keeper 5.2 (`CHAR IBMPC`) decodes as CP437. Real exports from MacFamilyTree 11 (GEDCOM 7.0), Reunion 14, webtrees, Geneanet and Family Historian 7 are vendored too; their `CHAR ANSI` exports over Windows-1250 bytes decode correctly once `DecodeOptions.ANSIEncoding` names the code page, and are flagged with an `AMBIGUOUS_CODEPAGE` warning when it does not.

Full compatibility matrix: [docs/governance/policies/compatibility.md](docs/governance/policies/compatibility.md)

**GEDCOM Specification**: GEDCOM 5.5, 5.5.1, and FamilySearch GEDCOM 7.0 (release 7.0.18; the 7.0 grammar is pinned to [FamilySearch/GEDCOM commit `b2900a1`](testdata/spec/gedcom-7.0/SOURCE)), plus GEDZIP archives. Measured per-structure coverage: [7.0](docs/reference/gedcom-7-coverage.md), [5.5/5.5.1](docs/reference/gedcom-5.5-coverage.md).

## Installation

```bash
go get github.com/cacack/gedcom-go/v3
```

## Requirements

- Go 1.25 or later

That floor is the `go` line in [`go.mod`](go.mod). It names a language version, not a patch release, so requiring this library never raises the Go version your module declares above 1.25. CI tests the floor and the two most recent Go releases, the ones Go's [release policy](https://go.dev/doc/devel/release#policy) supports. Once the floor's release is end-of-life, the floor may move up to a supported one; the changelog says when it does.

## Quick Start

The library provides a simple, single-import API for common operations. Import with an alias for cleaner code:

```go
import gedcomgo "github.com/cacack/gedcom-go/v3"
```

### Parse a GEDCOM File

```go
package main

import (
    "fmt"
    "log"
    "os"

    gedcomgo "github.com/cacack/gedcom-go/v3"
)

func main() {
    f, err := os.Open("family.ged")
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()

    doc, err := gedcomgo.Decode(f)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("GEDCOM Version: %s\n", doc.Header.Version)
    fmt.Printf("Individuals: %d\n", len(doc.Individuals()))
    fmt.Printf("Families: %d\n", len(doc.Families()))
}
```

### Validate a Document

```go
// Validation as []error (each element is a *validator.Issue)
errs := gedcomgo.Validate(doc)

// The same findings as []Issue, with severity levels
issues := gedcomgo.ValidateAll(doc)
for _, issue := range issues {
    fmt.Printf("[%s] %s\n", issue.Severity, issue.Message)
}
```

### Write a GEDCOM File

```go
f, _ := os.Create("output.ged")
defer f.Close()

err := gedcomgo.Encode(f, doc)
```

### Edit and Write a Document

A decoded record is written from its raw tags, not its typed fields, so a typed edit is dropped on encode, with no error, until `SyncTags` carries it into the tags. Call it after editing and before encoding:

```go
person := doc.GetIndividual("@I1@")
person.Sex = "F"

if err := gedcomgo.SyncTags(doc); err != nil {
    log.Fatal(err) // ErrSyncReorder or ErrSyncBaseline; nothing was changed
}
if err := gedcomgo.Encode(w, doc); err != nil {
    log.Fatal(err)
}
```

`gedcomgo.CheckEntityTags(doc)` lists the records whose edits `SyncTags` would carry. See [Editing and merging](docs/guides/editing-and-merging.md) for what `SyncTags` keeps and rewrites.

### Streaming for Large Files

For files too large to materialize in memory (10k+ individuals, exports from major platforms), use the streaming APIs. The parser yields records one at a time; the encoder writes them one at a time. The full `Document` is never constructed, so the heap retained after the operation completes is a small constant rather than proportional to file size.

```go
import (
    "os"

    "github.com/cacack/gedcom-go/v3/charset"
    "github.com/cacack/gedcom-go/v3/encoder"
    "github.com/cacack/gedcom-go/v3/gedcom"
    "github.com/cacack/gedcom-go/v3/parser"
)

// Streaming parse — iterate level-0 records without building a Document.
func countRecords(path string) (map[string]int, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close()

    counts := make(map[string]int)
    for rec, err := range parser.Records(charset.NewReader(f)) {
        if err != nil {
            return nil, err   // rec is nil here; always check err first
        }
        counts[rec.Type]++
    }
    return counts, nil
}

// Streaming encode — call sequence is WriteHeader → WriteRecord* → WriteTrailer → Close.
// Capture Close's error so ErrTrailerNotWritten and flush failures aren't dropped.
func writeStreamed(path string, records []*gedcom.Record) (err error) {
    out, err := os.Create(path)
    if err != nil {
        return err
    }
    defer func() {
        if cerr := out.Close(); cerr != nil && err == nil {
            err = cerr
        }
    }()

    enc := encoder.NewStreamEncoder(out)
    defer func() {
        if cerr := enc.Close(); cerr != nil && err == nil {
            err = cerr
        }
    }()

    if err := enc.WriteHeader(&gedcom.Header{Version: "5.5", Encoding: "UTF-8"}); err != nil {
        return err
    }
    for _, rec := range records {
        if err := enc.WriteRecord(rec); err != nil {
            return err
        }
    }
    return enc.WriteTrailer()
}
```

`charset.NewReader` reads only the header (at most 64 KiB) to detect the encoding, then streams the rest. If you already know the encoding, `charset.NewReaderWithEncoding(f, charset.EncodingUTF8)` skips detection.

Streaming parse retains a small fraction of the heap that batch decode holds after the call returns, and allocates less along the way. See [`examples/stream`](examples/stream/main.go) for the full pattern and [docs/guides/performance.md](docs/guides/performance.md#streaming-apis-performance) for the measurements.

### Convert Between Versions

```go
// Convert to GEDCOM 7.0
converted, report, err := gedcomgo.Convert(doc, gedcomgo.Version70)
if report.HasDataLoss() {
    for _, item := range report.DataLoss {
        fmt.Printf("Lost: %s - %s\n", item.Feature, item.Reason)
    }
}
```

### Read and Write a GEDZIP Archive

A GEDZIP file (`.gdz`) is the GEDCOM 7 package: a zip holding the dataset as `gedcom.ged` plus the media its `FILE` lines name. The `gedzip` package decodes the dataset and opens media one file at a time; nothing is extracted to disk.

```go
zr, err := gedzip.OpenReader("family.gdz", nil) // nil: default limits
if err != nil {
    log.Fatal(err)
}
defer zr.Close()

doc, err := zr.Decode(nil)
if err != nil {
    log.Fatal(err)
}

// References the archive does not satisfy (missing or unusable entry, file: URL,
// invalid path, or a reference to gedcom.ged itself).
for _, p := range zr.CheckRefs(doc) {
    fmt.Printf("%s: %s: %v\n", p.XRef, p.FileRef, p.Err)
}

// Open a media file by its FILE payload, exactly as written in the document.
for _, media := range doc.MediaObjects() {
    for _, file := range media.Files {
        if kind, _ := gedzip.ClassifyFileRef(file.FileRef); kind != gedzip.RefLocal {
            continue // a web URL has no entry
        }
        rc, err := zr.Open(file.FileRef)
        if err != nil {
            log.Fatal(err)
        }
        n, _ := io.Copy(io.Discard, rc)
        rc.Close()
        fmt.Printf("%s: %d bytes\n", file.FileRef, n)
    }
}
```

Writing takes a GEDCOM 7 document and any `fs.FS` holding the files it references:

```go
out, err := os.Create("family.gdz")
if err != nil {
    log.Fatal(err)
}
defer out.Close()

// Local FILE payloads are looked up relative to the directory.
if err := gedzip.Write(out, doc, os.DirFS("family-media"), nil); err != nil {
    log.Fatal(err)
}
```

See the [GEDZIP guide](docs/guides/gedzip.md) for limits on untrusted uploads and what `Write` refuses.

### Working with Records

```go
// Find and display individuals
for _, individual := range doc.Individuals() {
    fmt.Printf("Name: %s\n", individual.FullName()) // "" when unnamed

    // Access events
    for _, event := range individual.Events {
        fmt.Printf("  %s: %s\n", event.Type, event.Date)
    }
}

// O(1) lookup by cross-reference ID
person := doc.GetIndividual("@I1@")
if person != nil {
    fmt.Printf("Found: %s\n", person.FullName())
}

// Navigate family relationships
family := doc.GetFamily("@F1@")
if family != nil {
    husband := doc.GetIndividual(family.Husband)
    wife := doc.GetIndividual(family.Wife)
}
```

### Parse with Diagnostics

Process GEDCOM files with errors while extracting as much valid data as possible. Lenient mode (the default for `DecodeWithDiagnostics`) recovers from common real-world quirks — empty lines, invalid level numbers, unknown or misplaced tags, and **malformed indentation jumps** (e.g., `1 BIRT` directly followed by `4 DATE`, as seen in some Ancestry/MyHeritage exports). Recovered issues are reported as `Diagnostic`s with codes like `BAD_LEVEL_JUMP`, `UNKNOWN_TAG`, `MISPLACED_TAG`, and `EMPTY_LINE` rather than failing the parse.

```go
result, err := gedcomgo.DecodeWithDiagnostics(f)
if err != nil {
    log.Fatal(err) // Fatal I/O error
}

// Check for parse issues
if result.Diagnostics.HasErrors() {
    fmt.Printf("Found %d errors\n", len(result.Diagnostics.Errors()))
    for _, d := range result.Diagnostics {
        fmt.Printf("  Line %d: [%s] %s\n", d.Line, d.Code, d.Message)
    }
}

// Use the partial document
doc := result.Document
fmt.Printf("Parsed %d individuals\n", len(doc.Individuals()))
```

To opt into strict parsing (fail on the first syntax error, no diagnostics collected), pass `&decoder.DecodeOptions{StrictMode: true}` — see [Custom Decode Options](#custom-decode-options).

## Documentation

- **Project Constitution**: [CONSTITUTION.md](CONSTITUTION.md) - Vision, core principles, differentiators, and anti-patterns
- **Usage Guide**: [USAGE.md](USAGE.md) - Comprehensive guide covering basic concepts, examples, and best practices
- **Examples**: See the [`examples/`](examples/) directory ([README](examples/README.md)):
  - [`examples/parse`](examples/parse) - Basic parsing and information display
  - [`examples/encode`](examples/encode) - Creating GEDCOM files programmatically
  - [`examples/query`](examples/query) - Navigating and querying genealogy data
  - [`examples/validate`](examples/validate) - Validating GEDCOM files
  - [`examples/stream`](examples/stream) - Streaming parse and encode for very large files
  - [`examples/date-parsing`](examples/date-parsing) - Parsing GEDCOM date values
  - [`examples/convert`](examples/convert) - Converting between GEDCOM versions and reading the report
  - [`examples/merge`](examples/merge) - Combining two documents with XRef collision handling
  - [`examples/diagnostics`](examples/diagnostics) - Seeing what lenient decoding recovered from
  - [`examples/lazy`](examples/lazy) - Indexed random access to records in a large file
  - [`examples/gedzip`](examples/gedzip) - Reading and writing a GEDZIP (`.gdz`) archive
- **API Documentation**: [pkg.go.dev/github.com/cacack/gedcom-go/v3](https://pkg.go.dev/github.com/cacack/gedcom-go/v3)
- **GEDCOM 7.0 Coverage**: [docs/reference/gedcom-7-coverage.md](docs/reference/gedcom-7-coverage.md) - What this library does with every structure the 7.0 standard defines, derived by decoding rather than estimated
- **GEDCOM 5.5/5.5.1 Coverage**: [docs/reference/gedcom-5.5-coverage.md](docs/reference/gedcom-5.5-coverage.md) - The same for both 5.5 versions, transcribed from the specifications' Lineage-Linked Grammar
- **GEDZIP Archives**: [docs/guides/gedzip.md](docs/guides/gedzip.md) - Reading and writing `.gdz` packages, resolving `FILE` references, and the limits for untrusted uploads
- **Decoding**: [docs/guides/decoding.md](docs/guides/decoding.md) - The decoding contract: what lenient mode recovers from and what strict mode rejects
- **Converting Versions**: [docs/guides/converter.md](docs/guides/converter.md) - Converting documents between GEDCOM 5.5, 5.5.1, and 7.0, and reading the conversion report
- **Editing and Merging**: [docs/guides/editing-and-merging.md](docs/guides/editing-and-merging.md) - Editing a record as text, diffing two documents, combining files, merging duplicate records, and cutting a branch and zipping it back
- **Preserving Layout**: [docs/guides/preserving-layout.md](docs/guides/preserving-layout.md) - Writing an edited file back so it differs from its source only where it was edited
- **Untrusted Input**: [docs/guides/untrusted-input.md](docs/guides/untrusted-input.md) - Every bound on hostile input, the memory each API needs per input byte, and how to size an input limit
- **Security Policy**: [SECURITY.md](SECURITY.md) - Supported versions, reporting a vulnerability, and the scanners that run
- **Vendor Extensions**: [docs/guides/vendor-extensions.md](docs/guides/vendor-extensions.md) - Vendor-specific tag support (`_APID`, `_FSFTID`, etc.)
- **Performance**: [docs/guides/performance.md](docs/guides/performance.md) - Benchmarks and streaming-vs-batch tuning
- **Migrating to v3**: [docs/guides/migration-v3.md](docs/guides/migration-v3.md) - Every breaking change from v2 and its replacement
- **GEDCOM Reference**: [docs/reference/](docs/reference/README.md) - Version differences, specification links, and date formats
- **API Stability**: [docs/governance/policies/api-stability.md](docs/governance/policies/api-stability.md) - Versioning, breaking-change, and deprecation policy
- **Design Decisions**: [docs/decisions/](docs/decisions/README.md) - Architecture Decision Records
- **Comparison**: [COMPARISON.md](COMPARISON.md) - How this library compares with other GEDCOM libraries, in Go and other languages
- **Changelog**: [CHANGELOG.md](CHANGELOG.md)
- **Command-Line Tool**: [gedcom-cli](https://github.com/cacack/gedcom-cli) - A separate project built on this library
- **Contributing**: [CONTRIBUTING.md](CONTRIBUTING.md)

## Advanced Usage

The `gedcomgo` facade also exposes `*WithOptions` variants for the common operations:

```go
doc, err := gedcomgo.DecodeWithOptions(r, decodeOpts)
err = gedcomgo.EncodeWithOptions(w, doc, encodeOpts)
errs := gedcomgo.ValidateWithOptions(doc, validateOpts)
issues := gedcomgo.ValidateAllWithOptions(doc, validateOpts)
```

Option types — `DecodeOptions`, `EncodeOptions`, `ValidateOptions` — are re-exported from the facade. For the full surface area (streaming, diagnostics, converter), import the underlying packages directly:

```go
import (
    "github.com/cacack/gedcom-go/v3/decoder"
    "github.com/cacack/gedcom-go/v3/encoder"
    "github.com/cacack/gedcom-go/v3/validator"
    "github.com/cacack/gedcom-go/v3/converter"
)
```

### Custom Decode Options

```go
// Decode with progress reporting and timeout
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

opts := &gedcomgo.DecodeOptions{
    Context:   ctx,
    TotalSize: fileInfo.Size(),
    OnProgress: func(bytesRead, totalBytes int64) {
        fmt.Printf("\rProgress: %d%%", bytesRead*100/totalBytes)
    },
}
doc, err := gedcomgo.DecodeWithOptions(reader, opts)
```

### Custom Validation Options

```go
// Configure validation strictness and duplicate detection
opts := &gedcomgo.ValidateOptions{
    Strictness: validator.StrictnessStrict,
    MaxErrors:  100,
    SkipRules:  []string{validator.CodeMissingSUBM},
    Duplicates: &validator.DuplicateConfig{
        MinNameSimilarity: 0.9,  // unset fields keep their defaults
        MaxGroupSize:      1000, // skip surname groups larger than this
    },
}
issues := gedcomgo.ValidateAllWithOptions(doc, opts)
```

Every `DuplicateConfig` field's zero value is its default, so a partial literal
changes only what it names; use `validator.ZeroThreshold` for an explicit zero
threshold. `MaxGroupSize` and `MaxNameRunes` bound the cost of duplicate
detection on untrusted input; zero means the default (1000 and 64), not
unlimited. Set
`ValidateOptions.SkipDuplicateDetection` to drop duplicate detection from
`ValidateAll` entirely. See
[performance](docs/guides/performance.md#bounding-untrusted-input) for the
worst-case bound.

### Custom Encoder Options

```go
// Encode with custom line endings and line length
opts := &gedcomgo.EncodeOptions{
    LineEnding:    "\r\n", // CRLF (default is LF)
    MaxLineLength: 120,    // default 248; applies to 5.5/5.5.1 output only (7.0 lines are never split)
}
err := gedcomgo.EncodeWithOptions(writer, doc, opts)
```

To write an edited file back so it differs from its source only where it was
edited, set `PreserveLayout` on both the decode and the encode options; see
[docs/guides/preserving-layout.md](docs/guides/preserving-layout.md).

### Custom Conversion Options

```go
// Convert with strict data loss checking. Start from DefaultOptions so the
// fields you don't name keep their documented defaults.
opts := converter.DefaultOptions()
opts.StrictDataLoss = true  // Fail on any data loss
converted, report, err := converter.ConvertWithOptions(doc, gedcom.Version55, opts)
```

## Packages

For fine-grained control, these packages are available:

- **`charset`** - Character encoding utilities with UTF-8 validation
- **`converter`** - Version conversion with transformation tracking
- **`decoder`** - High-level GEDCOM decoding with automatic version detection
- **`encoder`** - GEDCOM document writing with configurable line endings
- **`gedcom`** - Core data types (Document, Individual, Family, Source, etc.)
- **`gedzip`** - GEDZIP (`.gdz`) archive reading and writing with bounded, lazy media access
- **`merge`** - Combine documents (XRef remap, collision strategies, header merge) and merge two records into one
- **`parser`** - Low-level line parsing with detailed error reporting
- **`validator`** - Document validation with error categorization
- **`version`** - GEDCOM version detection (header and heuristic-based)

## API Stability

This library follows [Semantic Versioning](https://semver.org/). We do not break exported types in v1+ without a major version bump.

### Stable Packages

| Package | Key APIs |
|---------|----------|
| `gedcom` | Document, Individual, Family, Event, Date |
| `decoder` | Decode(), DecodeWithOptions(), DecodeWithDiagnostics(), DecodeRecord(), DecodeStream(), DecodeRecords(), DecodeHeader() |
| `encoder` | Encode(), EncodeWithOptions(), EncodeRecord(), NewStreamEncoder(), NewStreamEncoderWithOptions(), EncodeStreaming(), EncodeStreamingWithOptions() |
| `converter` | Convert(), ConvertWithOptions() |
| `parser` | NewParser(), Parser.Parse(), Parser.ParseLine(), NewRecordIterator(), Records(), NewLineReader(), NewLazyParser() |
| `validator` | New(), Validator.Validate(), Validator.ValidateAll(), NewStreamingValidator() |
| `merge` | Combine(), Individuals(), Families(), RemapXRefs() |
| `gedzip` | OpenReader(), NewReader(), Write() |
| `charset` | NewReader() |
| `version` | DetectVersion() |
| `gedcomgo` | Decode(), Encode(), SyncTags(), Validate(), Convert() |

`gedcomgo` is the root package. Every exported identifier in these packages and in `gedcom/testing` is covered, not only the entry points named here.

### What May Change

- **Results of heuristic features** (which duplicate pairs are reported and their scores, the quality report's wording) may change in minor versions; their signatures are stable
- **Conformance fixes** that bring behavior into line with the GEDCOM spec or documented contract may change results in minor versions; each is listed under [Behavior changes in minor releases](docs/governance/policies/api-stability.md#behavior-changes-in-minor-releases)
- **Struct tags** on the document model may be added or changed in minor versions, which changes `encoding/json` output; each is listed in the same table

### GEDCOM Spec Evolution

As GEDCOM 7.x evolves, we add support additively. New tags and structures are added without breaking existing code.

### Vendor Extensions

Vendor extensions (Ancestry, FamilySearch) are best-effort and not covered by stability guarantees.

For the complete policy including deprecation process, see [docs/governance/policies/api-stability.md](docs/governance/policies/api-stability.md).

## Development

### Quick Start with Makefile

The project includes a Makefile for common development tasks:

```bash
# Show all available commands
make help

# Run all checks and build
make all

# Run tests
make test

# Run tests with coverage (≥85% per-package floor enforced in CI)
make test-coverage

# Generate HTML coverage report
make coverage-html

# Run benchmarks
make bench

# Format code
make fmt

# Run linters
make vet
make lint

# Run pre-commit checks
make pre-commit

# Clean build artifacts
make clean
```

### Manual Commands

You can also use Go commands directly:

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run benchmarks
go test -bench=. ./...

# Download dependencies
go mod download

# Build all packages
go build ./...

# Format code
go fmt ./...

# Run static analysis
go vet ./...
```

## Performance

The library is designed for high performance with efficient memory usage. See
[docs/guides/performance.md](docs/guides/performance.md) for measured benchmarks and the
environment they were run on — run `make bench` to reproduce figures on your own hardware.
For the memory to expect per megabyte of input, see the table in
[docs/guides/untrusted-input.md](docs/guides/untrusted-input.md#unbounded-dimensions).

### Benchmarking

```bash
# Run all benchmarks
make bench

# Run specific package benchmarks
make bench-parse
make bench-decode
make bench-encode

# Save a baseline: the working tree, or the latest release tag
make bench-save
make bench-baseline

# Compare current performance with the baseline (needs benchstat)
make bench-compare
```

No CI job runs the benchmarks or gates on them; the comparison is a manual,
same-machine check. See
[docs/guides/performance.md](docs/guides/performance.md#comparing-against-a-baseline)
for how to read it.

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please ensure:
- All tests pass (`go test ./...`)
- Code coverage remains ≥85%
- Code is formatted (`go fmt ./...`)
- No linter warnings (`go vet ./...`)

See CONTRIBUTING.md for detailed guidelines.
