# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`gedcom-go` is a pure Go library for processing GEDCOM files. GEDCOM (GEnealogical Data COMmunication) is a standard file format for exchanging genealogical data between different genealogy software.

## Quick Start

**Required**: Go 1.25+

```bash
make setup            # Downloads deps, installs tools, sets up hooks
```

This installs git hooks that enforce:
- gofmt formatting, go vet, golangci-lint (v2) — pre-commit
- Per-package test coverage ≥85% — pre-push

## Development Commands

| Command | Description |
|---------|-------------|
| `make test` | Run all tests (with race detector) |
| `make preflight` | Run CI's code checks locally before pushing (not PR title, commit type, dependency review) |
| `make test-coverage` | Run tests with per-package coverage report |
| `make fmt` | Format code |
| `make vet` | Run go vet |
| `make lint` | Run golangci-lint (same rules and exclusions as CI) |
| `make security` | Run gosec + govulncheck |
| `make api-check` | Check for breaking API changes vs latest release |
| `make bench` | Run benchmarks |
| `make fetch-corpora` | Download pinned gedcom.io test files into `.corpora/` (not redistributable; their tests skip without) |
| `make watch-test` | Watch for changes and re-run tests (requires `entr`) |

**Running a single test:**
```bash
go test ./parser -run TestParseLine -v       # Run specific test
go test ./decoder -run TestDecode -v         # Another example
go test ./gedcom -run TestDate -v -count=1   # Skip cache
```

## Architecture

### Package Structure

```
(root)      # Facade package gedcomgo: Decode, Encode, Validate, Convert and re-exported types
gedcom/     # Core data types (Document, Individual, Family, Source, etc.); gedcom/testing has AssertRoundTrip
decoder/    # High-level GEDCOM decoding with automatic version detection
encoder/    # GEDCOM document writing with configurable line endings
parser/     # Low-level line parsing with detailed error reporting
validator/  # Document validation with error categorization
charset/    # Character encoding (UTF-8, ANSEL) with BOM detection
version/    # GEDCOM version detection (5.5, 5.5.1, 7.0)
merge/      # Combine documents (XRef remap, collision strategies, header merge), merge two records
converter/  # Convert documents between GEDCOM versions (5.5 ↔ 5.5.1 ↔ 7.0)
gedzip/     # Read and write GEDZIP (.gdz) archives: bounded reads, lazy media
internal/integration/  # Test-only: cross-package tests (round trips, header write path)
internal/docclaims/  # Test-only: checks README, FEATURES, USAGE, SECURITY and other docs against the code
internal/testcorpus/  # Test helpers shared across packages (fixture walk, known-bad lists, allowlist)
```

### Data Flow

```
GEDCOM file → charset.NewReader() → parser.Parse() → decoder.buildDocument() → gedcom.Document
                  ↓                      ↓                    ↓
            UTF-8 validation      []*parser.Line      Typed entities (Individual, Family, etc.)
```

### Key Types

- **`gedcom.Document`**: Root container with `Header`, `Records`, `XRefMap` for O(1) lookup
- **`gedcom.Record`**: Wrapper holding typed data (`Individual`, `Family`, `Source`, etc.)
- **`gedcom.Individual`**: Person with `Names`, `Events`, `Attributes`, `ChildInFamilies`, `SpouseInFamilies`
- **`gedcom.Family`**: Family unit with `Husband`, `Wife`, `Children` (as XRef strings)
- **`parser.Line`**: Raw parsed line with `Level`, `XRef`, `Tag`, `Value`, `LineNumber`

### Cross-Reference Resolution

Records link via XRef strings (e.g., `"@I1@"`). Use `Document.GetIndividual(xref)` for typed lookup:
```go
family := doc.GetFamily("@F1@")
husband := doc.GetIndividual(family.Husband)  // family.Husband is "@I1@"
```

## Test Data

```
testdata/
├── edge-cases/      # Boundary condition and unusual structure samples
├── encoding/        # Character encoding test files (ANSEL, UTF-16, BOM)
├── gedcom-5.5/      # GEDCOM 5.5 samples
├── gedcom-5.5.1/    # GEDCOM 5.5.1 samples
├── gedcom-7.0/      # GEDCOM 7.0 samples
├── gedcom7code/     # Vendored gedcom7code/test-files suite
├── malformed/       # Invalid files for error testing
├── oxidged/         # Vendored oxidged "every structure" files
└── spec/            # Vendored specification tables (generators read these)
```

## Coverage Requirements

| Level | Threshold | Enforcement |
|-------|-----------|-------------|
| Per-package | ≥85% | Pre-push hook, CI |
| Critical paths | 100% | Code review |

See `docs/testing.md` for critical paths that require 100% coverage.

## Strategic Context

- **[CONSTITUTION.md](CONSTITUTION.md)** — Vision, core principles, differentiators, anti-patterns (principles only; no plans or timetables)
- **[GitHub Milestones](https://github.com/cacack/gedcom-go/milestones)** — Planned work and exit criteria; the only place execution and sequencing live.

Two principles are **NON-NEGOTIABLE**: Test Coverage (≥85%) and Lossless Representation. See CONSTITUTION.md for all six core principles.

## Documentation Structure

- **README.md**: Project overview, quick start, installation
- **FEATURES.md**: Exhaustive list of implemented features
- **IDEAS.md**: Unvetted ideas and rough concepts (create when needed)
- **GitHub Issues**: Single source of truth for planned work
- **docs/**: Implementation reference material, organized by type
  - `decisions/` - Architecture Decision Records (see below)
  - `reference/` - Lookup material: `gedcom-versions.md`, `gedcom-specifications.md`, `gedcom-date-formats.md`, `gedcom-7-coverage.md` and `gedcom-5.5-coverage.md` (both generated by `make spec-coverage`; do not edit by hand)
  - `guides/` - How-to guides: `converter.md`, `decoding.md`, `editing-and-merging.md`, `gedzip.md`, `migration-v3.md`, `performance.md`, `preserving-layout.md`, `untrusted-input.md`, `vendor-extensions.md`
  - `governance/policies/` - `api-stability.md` (versioning/compatibility policy), `compatibility.md` (vendor matrix)
  - `testing.md` - Test coverage requirements and critical paths
  - `archive/` - Completed plans and point-in-time audit reports (historical; not maintained)

### Architecture Decision Records

Key design decisions are documented in `docs/decisions/`:

| ADR | Decision |
|-----|----------|
| 0001 | Custom Date struct for lossless GEDCOM dates |
| 0002 | XRef resolution via strings + O(1) map lookup |
| 0003 | Lossless dual storage (raw tags + typed entity) |
| 0004 | Encoding detection cascade (BOM → Header → UTF-8) |
| 0005 | Version detection (header-first with tag fallback) |
| 0006 | Line continuation handling (CONT/CONC) |
| 0007 | Error transparency (line numbers, context, never panic) |
| 0008 | Validator architecture (pluggable, configurable) |
| 0009 | Bounded duplicate detection (per-group cap, skip whole) |
| 0010 | GEDCOM 7.0 PHRASE as a sibling `<Value>Phrase` field |
| 0011 | Grammar conformance check generated from the vendored spec tables |
| 0012 | GEDZIP archive model (archive apart from document, strict resolution, bounded reads) |
| 0013 | GEDCOM 7.0 ABNF as a test oracle for payload parsers |
| 0014 | Extension calendars, months and epochs kept as tags, with no place in time |

### Workflow for New Ideas

1. **Quick idea**: Add to `IDEAS.md` for later consideration
2. **Vetted feature**: Create GitHub issue with appropriate labels
3. **Implementation reference**: Add detailed docs in `docs/` folder

### Issue Labels

Effort: `effort:low`, `effort:medium`, `effort:high`
Value: `value:low`, `value:medium`, `value:high`
Area: `area:encoding`, `area:parsing`, `area:validation`, `area:api`, `area:tooling`, `area:dx`
Hive state: `needs-triage`, `triaged`, `needs-human`, `agent-stop`, `in-progress`, `in-review`, `rework`, `inspected`, `human-merge` are managed by the hive roles (`.github/workflows/hive-*.yml`, policy in `.github/hive/hive.toml`); don't set `triaged` by hand. `ready` starts the Builder on an issue and is a maintainer's call — never add it unasked.

## Git Conventions

### Commit Messages
Use conventional commits with defined types. See [CONTRIBUTING.md](CONTRIBUTING.md#5-commit-your-changes) for the full list.

Key distinction: `feat`/`fix` are for **library changes** (what users consume), not development tooling.
- `feat(parser): add GEDCOM 7.0 date support` — library feature
- `ci: add PR title validation` — development tooling (not `feat`)

### PR Titles
PR titles must **NOT** use conventional commit format:
- **Good**: `Add GEDCOM 7.0 header parsing`
- **Bad**: `feat(parser): add GEDCOM 7.0 header parsing`

This prevents duplicate changelog entries (release-please picks up both PR titles and commits).

### Branch Strategy
- Rebase feature branches on `main` before merging
- Use merge commits (not squash) to preserve commit history
- CI enforces PR title format (release-please PRs are exempt)

## Downstream Consumer

This library is consumed by `github.com/cacack/my-family`, which depends on tagged releases via the Go module system — it builds against the published artifact, not a local `replace`. When adding features:

1. **Driven by evidence**: Features need proof of need — corpus behaviour, spec coverage, or a downstream request. See [CONSTITUTION.md](CONSTITUTION.md#what-counts-as-evidence); note that my-family's silence is not evidence of sufficiency, since `Record.Tags` always lets it work around a gap
2. **Self-contained commits**: Each enhancement should be a complete, testable unit with its own tests
3. **Verify after release**: Consumer verification happens once a version is released, since my-family pulls the released artifact. After tagging a release, bump my-family and run its tests: from the my-family checkout, `go get github.com/cacack/gedcom-go/v3@latest && go test ./...`
4. **API stability**: Follow `docs/governance/policies/api-stability.md`; prefer additive changes over breaking ones
5. **Document in commit**: Note which my-family feature drove the change (e.g., "feat(decoder): add entity parsing for GEDCOM import")
