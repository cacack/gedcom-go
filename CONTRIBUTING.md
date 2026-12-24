# Contributing to gedcom-go

Thank you for your interest in contributing to gedcom-go! This document provides guidelines and instructions for contributing to the project.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Code Standards](#code-standards)
- [Testing Requirements](#testing-requirements)
- [Submitting Changes](#submitting-changes)
- [Reporting Issues](#reporting-issues)

## Code of Conduct

This project adheres to a simple code of conduct:

- Be respectful and inclusive
- Provide constructive feedback
- Focus on what is best for the community
- Show empathy towards other community members

## Getting Started

### Prerequisites

- Go 1.25 or later
- Git
- Familiarity with the GEDCOM specification (helpful but not required)

### Setup Development Environment

1. **Fork and clone the repository**
   ```bash
   git clone https://github.com/YOUR_USERNAME/gedcom-go
   cd gedcom-go
   ```

2. **Run the setup command**
   ```bash
   make setup
   ```

   This single command will:
   - Download Go dependencies
   - Install development tools (golangci-lint, gosec, govulncheck, go-test-coverage, apidiff)
   - Install git hooks for faster feedback (catch CI failures locally)
   - Verify everything works by running tests

   **Git hooks installed:**

   | Hook | Checks | Purpose |
   |------|--------|---------|
   | pre-commit | gofmt, go mod tidy, go vet, golangci-lint, tests | Fast feedback on every commit |
   | commit-msg | `feat`/`fix` commits must touch library code | Keep the changelog to library changes |
   | pre-push | Coverage thresholds (85% per-package) | Catch coverage issues before CI |

   You'll see output like:

   ```text
   ═══════════════════════════════════════════════
     Development environment ready!
   ═══════════════════════════════════════════════

     Git hooks installed:
       pre-commit: gofmt, go vet, golangci-lint, tests
       commit-msg: feat/fix type must touch library code
       pre-push:   coverage threshold checks (85%)
   ```

**Individual setup commands** (if you prefer manual setup):
```bash
make download        # Download dependencies
make install-tools   # Install dev tools
make setup-hooks     # Install git hooks
make test            # Verify tests pass
```

**The mise tasks.** `mise.toml` defines three tasks: `mise run setup`,
`mise run test` and `mise run lint`. They are for the hive Builder, whose
container has no `make`, and CI's "Mise Tasks" job runs the same tasks to
check that they still work. Contributors use `make setup`, `make test` and
`make lint`; the Makefile remains the entry point for people.
The mise tasks differ in two ways:

- `mise run test` runs without the race detector, which `make test` uses.
- `mise run setup` only downloads module dependencies. It installs no git
  hooks; `mise install` installs the tools.

For detailed environment information, see [CLAUDE.md](CLAUDE.md).

## Development Workflow

### 1. Create a Branch

Create a descriptive branch name:

```bash
git checkout -b feature/add-date-parsing
git checkout -b fix/invalid-utf8-handling
git checkout -b docs/improve-examples
```

### 2. Make Your Changes

- Write clear, idiomatic Go code
- Follow the project's code style (see [Code Standards](#code-standards))
- Add tests for new functionality
- Update documentation as needed

### 3. Test Your Changes

**Using Makefile (recommended):**

```bash
# Run all tests (includes race detector)
make test

# Report test coverage; `make check-coverage` enforces the 85% thresholds
make test-coverage

# Run CI's code checks locally before pushing
make preflight

# Run benchmarks
make bench
```

**Fetched test corpora:** run `make fetch-corpora` once to download the
gedcom.io test files into the gitignored `.corpora/` directory. They may be used
but not redistributed, so they are not in the repository; the tests that need
them skip until they are fetched. See
[testdata/README.md](testdata/README.md#fetched-at-test-time-gedcomio-test-files).

**Using Go commands directly:**

```bash
# Run all tests
go test ./...

# Check test coverage
go test -cover ./...

# Run specific package tests
go test ./parser -v

# Run with race detector
go test -race ./...
```

**Continuous testing while developing:**

```bash
# Watch for file changes and re-run tests (requires entr)
make watch-test

# Install entr: brew install entr (macOS) or apt install entr (Linux)
```

### 4. Format and Lint

**Using Makefile (recommended):**

```bash
# Format code
make fmt

# Run vet
make vet

# Run golangci-lint (same rules and exclusions as CI)
make lint

# Run security scanners (gosec, govulncheck)
make security

# Check for undeclared breaking API changes vs latest release
make api-check

# Run all checks (fmt, vet, test)
make check
```

**Using Go commands directly:**

```bash
# Format code
go fmt ./...

# Run vet
go vet ./...
```

### 5. Commit Your Changes

We use [Conventional Commits](https://www.conventionalcommits.org/) with specific types:

| Type | Use for | In changelog? |
|------|---------|---------------|
| `feat` | New library capabilities (GEDCOM parsing, validation, etc.) | Yes |
| `fix` | Bug fixes in the library | Yes |
| `perf` | Performance improvements | Yes |
| `refactor` | Code restructuring without behavior change | No |
| `test` | Test-only changes (new tests, test infrastructure) | No |
| `docs` | Documentation changes | No |
| `ci` | Development infrastructure (pipelines, deps, tooling, hooks) | No |
| `chore` | Miscellaneous maintenance | No |

**Important**: `feat` and `fix` are reserved for changes to the GEDCOM library itself—what users consume. Use `ci` for development tooling, `refactor` for internal restructuring.

Format: `type(scope): description`

```bash
git commit -m "feat(parser): add GEDCOM 7.0 date support"
git commit -m "fix(decoder): handle invalid UTF-8 sequences"
git commit -m "ci: add PR title validation workflow"
git commit -m "refactor(gedcom): extract date parsing to separate file"
```

Commit message guidelines:
- Use present tense ("add feature" not "added feature")
- Use imperative mood ("move cursor to..." not "moves cursor to...")
- Limit first line to 72 characters
- Reference issues and pull requests when relevant

#### Breaking changes

Mark a breaking library change with `!` after the type (`feat(gedcom)!:`,
`fix(decoder)!:`) and a `BREAKING CHANGE:` footer that tells a caller how to
migrate. Add an entry to the release's migration guide as well (for v3,
[`docs/guides/migration-v3.md`](docs/guides/migration-v3.md)).
`make api-check` then requires each incompatible change to remove a symbol
marked `// Deprecated:` in the last release, or to be listed in
[`scripts/api-compat-allowlist.txt`](scripts/api-compat-allowlist.txt) with a
link to its migration-guide heading.

`make api-check` flags signature changes, but **a clean run does not mean a
change is compatible**. A change that alters behaviour or the meaning of a value
without touching a signature — a constant renumbered, a function newly returning
an error on the same input, different contents in an exported field or map key,
a zero value that now means something else — is a *semantic break*. It needs the
`!`, the footer and the guide entry just the same, and because no tool will ask
for them, the commit body must say why the change is breaking. See
[Semantic Breaks](docs/governance/policies/api-stability.md#semantic-breaks) in
the API stability policy for the full process and the known cases.

### 6. Push and Create Pull Request

```bash
git push origin feature/your-branch-name
```

Then create a pull request on GitHub.

## Code Standards

### Go Style Guide

Follow the official [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments) and [Effective Go](https://golang.org/doc/effective_go) guidelines.

### Project-Specific Guidelines

1. **Package Organization**
   - Keep packages focused and cohesive
   - Avoid circular dependencies
   - Use `internal/` for private implementation details

2. **Naming Conventions**
   - Use clear, descriptive names
   - Follow Go naming conventions (MixedCaps for exported, mixedCaps for unexported)
   - Avoid abbreviations unless well-known (e.g., `ID`, `URL`, `UTF8`)

3. **Documentation**
   - All exported types, functions, and constants must have godoc comments
   - Package-level documentation should explain the package's purpose
   - Include usage examples in godoc format where helpful

4. **Specification Interpretation**
   - A new leniency (accepting what a GEDCOM specification forbids), a new
     choice where a specification is ambiguous or silent, or a form it allows
     that the library does not support needs a row in
     [docs/governance/policies/spec-interpretation.md](docs/governance/policies/spec-interpretation.md),
     added in the same change
   - Cite the row's ID (e.g. `SI-001`) in the godoc of each package that
     applies the policy, and name the test that enforces it; the
     `internal/specinterp` test fails otherwise
   - Apply an existing row's policy rather than a second reading of the
     same gap

5. **Error Handling**
   - Return errors, don't panic (except for truly exceptional situations)
   - Provide context in error messages
   - Use custom error types when appropriate
   - Include line numbers for parsing/validation errors

6. **Code Organization**
   ```go
   // Good: Clear structure
   package parser

   import (
       "fmt"
       "io"
   )

   // Line represents a GEDCOM line with level, tag, and value.
   type Line struct {
       Level int
       Tag   string
       Value string
   }

   // ParseLine parses a single GEDCOM line.
   func ParseLine(s string) (*Line, error) {
       // Implementation
   }
   ```

## Testing Requirements

### Coverage Requirements

| Level | Threshold | Enforcement |
|-------|-----------|-------------|
| Per-package | ≥85% | Pre-push hook, CI |
| Total | ≥85% | Pre-push hook, CI |
| Critical paths | 100% | Code review |

- **Target**: 90%+ coverage for core packages (parser, decoder, validator)
- **Examples**: 0% is acceptable (examples are for demonstration)

The pre-push hook will block pushes if any package falls below 85% coverage.

Check coverage:
```bash
make test-coverage   # Coverage report with the total
make check-coverage  # Enforces the per-package and total thresholds (same as CI)
go test -cover ./... # Quick coverage summary
```

For details on critical paths and testing patterns, see [docs/testing.md](docs/testing.md).

### What CI Runs Where

| Trigger | Tests |
|---------|-------|
| Pull request, push to `main` or a release branch, merge queue | Once: Ubuntu, `stable`, without `-race` (the Coverage Check job) |
| Nightly | 3 operating systems × 3 Go versions (the `go.mod` floor, `oldstable`, `stable`), all under `-race` |

A race, an OS-specific failure or a break on the `go.mod` floor therefore shows up in the next nightly run, not on the pull request; run `make test` (which uses `-race`) locally when a change touches concurrency. `go vet`, which CI runs on every pull request, still flags standard-library APIs newer than the floor. The library has no OS-specific code; from August to November 2026, every macOS or Windows test failure was line endings or a slow runner, never the library.

Tests that skip under `-short` (`make test-short`, not used in CI) are the ones that walk the whole fixture corpus or a multi-megabyte file:

- `internal/integration`: `TestJSONRoundTripFixtures`, `TestVersionRoundTrip`
- `converter`: `TestConvertedEntitiesAgreeWithTags`
- `decoder`: `TestScaleFixture`, `TestLargeRealWorldFiles`, `TestDecodeDeadlineOnLargeInput`, `TestMaxDiagnosticsBoundsMemory`
- `encoder`: `TestEncodeRecord_MatchesEncodeForDecodedFiles`, `TestSyncTagsUnmodifiedIsNoOp`, `TestSyncTagsReachesFixpoint`, `TestSyncRoundUnmodifiedConverges`
- `validator`: `TestNoIssueCarriesLineNumberDetailKey`, `TestValidateNilElements_MatchesReferenceWalk`, `TestEntityTagsDivergedNotOnConverterOutput`, `TestDuplicateCapPreservesCorpusResults`

`grep -rn 'testing.Short()' --include='*_test.go' .` gives the current list. A new corpus-walking test that takes more than about ten seconds under `-race` should skip under `-short` the same way.

### Test Guidelines

1. **Table-Driven Tests**
   - Use table-driven tests for multiple test cases
   - Include edge cases and error conditions

   ```go
   func TestParseLine(t *testing.T) {
       tests := []struct {
           name    string
           input   string
           want    *Line
           wantErr bool
       }{
           {"valid line", "0 HEAD", &Line{Level: 0, Tag: "HEAD"}, false},
           {"invalid level", "X HEAD", nil, true},
       }

       for _, tt := range tests {
           t.Run(tt.name, func(t *testing.T) {
               got, err := ParseLine(tt.input)
               if (err != nil) != tt.wantErr {
                   t.Errorf("ParseLine() error = %v, wantErr %v", err, tt.wantErr)
                   return
               }
               // Compare got with tt.want
           })
       }
   }
   ```

2. **Test Organization**
   - One test file per source file (`foo.go` → `foo_test.go`)
   - Use descriptive test names
   - Test both success and failure cases
   - Include edge cases (empty input, nil values, boundary conditions)

3. **Benchmark Tests**
   - Add benchmarks for performance-critical code
   - Name benchmarks with `Benchmark` prefix

   ```go
   func BenchmarkParseLine(b *testing.B) {
       input := "0 @I1@ INDI"
       for i := 0; i < b.N; i++ {
           ParseLine(input)
       }
   }
   ```

4. **Integration Tests**
   - Place in `*_test.go` files; gate slow ones on `testing.Short()`
   - Test with real GEDCOM files from `testdata/`

## Submitting Changes

### Pull Request Process

1. **Before Submitting**

   Run CI's code checks locally:
   ```bash
   make preflight
   ```

   This runs 10 checks: tidy, module path, format, vet, lint, tests (with race detector), coverage thresholds, example builds, security scans (gosec, govulncheck), and API compatibility. It does not run CI's PR title, commit type and dependency review checks, or its additional security scanners (gitleaks, Trivy, osv-scanner, Semgrep).

   Additionally:
   - Update documentation if needed
   - Add/update tests for your changes

2. **Pull Request Description**
   New PRs open with [`.github/pull_request_template.md`](.github/pull_request_template.md). Fill in each section and work through its checklist.

3. **Review Process**
   - Maintainers will review your PR
   - Address any feedback or requested changes
   - Once approved, a maintainer will merge your PR

### What to Expect

- Initial response within 3-5 business days
- Constructive feedback to help improve your contribution
- Possible requests for changes or clarifications
- Merged PRs will be included in the next release

## Reporting Issues

### Before Creating an Issue

1. **Search existing issues** - Your issue may already be reported
2. **Check documentation** - The answer might be in the docs
3. **Try the latest version** - The issue may already be fixed

### Creating a Good Issue

Include the following information:

1. **Bug Reports**
   ```markdown
   **Description**
   Clear description of the bug

   **To Reproduce**
   Steps to reproduce the behavior:
   1. Parse file 'example.ged'
   2. Call GetIndividual("@I1@")
   3. See error

   **Expected Behavior**
   What you expected to happen

   **Actual Behavior**
   What actually happened

   **Environment**
   - Go version: 1.25.0
   - OS: macOS 14.0
   - gedcom-go version: v3.13.0

   **Sample GEDCOM**
   Attach a minimal GEDCOM file that reproduces the issue
   ```

2. **Feature Requests**
   ```markdown
   **Problem**
   Describe the problem you're trying to solve

   **Proposed Solution**
   Describe how you'd like it to work

   **Alternatives Considered**
   Other approaches you've thought about

   **Additional Context**
   Any other relevant information
   ```

3. **Questions**
   - Use Issues for questions, bug reports, and feature requests

## Additional Resources

- [GEDCOM 5.5 Specification](https://www.gedcom.org/gedcom.html)
- [GEDCOM 5.5.1 Specification](https://www.familysearch.org/developers/docs/gedcom/)
- [GEDCOM 7.0 Specification](https://gedcom.io/specifications/FamilySearchGEDCOMv7.html)
- [Go Documentation](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go)

## Questions?

If you have questions about contributing:

- Open a GitHub issue
- Check existing documentation
- Review closed issues and PRs for similar questions

Thank you for contributing to gedcom-go! 🎉
