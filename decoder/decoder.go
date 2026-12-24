package decoder

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/cacack/gedcom-go/v3/charset"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/ctxcheck"
	"github.com/cacack/gedcom-go/v3/internal/gedcvers"
	"github.com/cacack/gedcom-go/v3/parser"
	"github.com/cacack/gedcom-go/v3/version"
)

// DecodeResult contains the result of decoding a GEDCOM file with diagnostics.
// In lenient mode, Document may contain partial data even when diagnostics are present.
type DecodeResult struct {
	// Document is the parsed GEDCOM document.
	// In lenient mode, this may be a partial document if some lines failed to parse.
	Document *gedcom.Document

	// Diagnostics contains the issues encountered during parsing, up to
	// [DecodeOptions.MaxDiagnostics].
	// Empty if parsing was successful or StrictMode was enabled.
	// A DUPLICATE_XREF diagnostic is also reported by the validator package;
	// see "Overlap with the validator" in the package documentation.
	Diagnostics Diagnostics
}

// Decode parses a GEDCOM file from an io.Reader and returns a Document.
// This is a convenience function that uses default options, so it decodes in
// lenient mode: malformed lines are recovered from or skipped rather than
// failing the decode. Use [DecodeWithOptions] with StrictMode set to fail on
// the first syntax error, or [DecodeWithDiagnostics] to see what was recovered.
func Decode(r io.Reader) (*gedcom.Document, error) {
	return DecodeWithOptions(r, DefaultOptions())
}

// DecodeWithOptions parses a GEDCOM file with custom options.
//
// It behaves exactly like [DecodeWithDiagnostics] and returns that result's
// Document; the only difference is that diagnostics are discarded. In
// particular, [DecodeOptions.StrictMode] means the same thing here: when false
// (the default), a document is returned with a nil error even if malformed
// lines were recovered from or skipped. A non-nil error is returned alongside
// a non-nil document when an I/O failure interrupts a lenient parse after some
// lines were read, or when no valid lines could be parsed at all.
func DecodeWithOptions(r io.Reader, opts *DecodeOptions) (*gedcom.Document, error) {
	res, err := decode(r, opts, false, nil, nil)
	if res == nil {
		return nil, err
	}
	return res.Document, err
}

// DecodeWithDiagnostics parses a GEDCOM file and returns both the document and any diagnostics.
// This function enables lenient parsing mode when StrictMode is false (the default).
//
// In lenient mode:
//   - Parse errors are collected as diagnostics rather than stopping parsing
//   - A partial document is returned if some valid data was parsed
//   - If a fatal I/O failure interrupts parsing after some lines were read, a
//     non-nil *DecodeResult is returned together with the non-nil error so
//     callers can still recover the partial document. Callers should inspect
//     both the returned *DecodeResult and error rather than discarding the
//     result on err != nil
//   - If no valid lines could be parsed at all, an empty document is returned
//     together with an error wrapping the first *parser.ParseError
//   - An error is returned with a nil *DecodeResult only when an I/O failure
//     occurs before any line was read, the context is done, or the decode
//     goes over [DecodeOptions.MaxValues]
//
// In strict mode (StrictMode=true):
//   - Parsing fails on the first error that stands (see [DecodeOptions.StrictMode])
//   - Diagnostics will be empty on success
func DecodeWithDiagnostics(r io.Reader, opts *DecodeOptions) (*DecodeResult, error) {
	return decode(r, opts, true, nil, nil)
}

// decode is the single decode pipeline behind every entry point. collect
// controls only whether entity-level diagnostics are gathered; the document
// produced is identical either way, so callers that discard diagnostics skip
// the cost of building them.
//
// target is nil for a whole file. For a fragment (DecodeRecords,
// DecodeHeader) it is the document the fragment is decoded into: the input is
// read under its encoding, version and identifier grammar instead of
// detecting them, and no layout is recorded. check then says whether the
// fragment's lines are of the kind expected, and its error is returned when
// they are not.
//
//nolint:gocyclo // Lenient mode handling requires additional branches
func decode(r io.Reader, opts *DecodeOptions, collect bool, target *gedcom.Document, check func([]*parser.Line) error) (*DecodeResult, error) {
	if opts == nil {
		opts = DefaultOptions()
	}

	// Check context cancellation before starting
	if err := ctxcheck.Err(opts.Context); err != nil {
		return nil, err
	}

	// Wrap reader with UTF-8 validation. Lenient mode replaces each invalid
	// UTF-8 byte with U+FFFD and reports it, rather than losing everything
	// after it (#710). The callback must be set even when diagnostics are
	// not collected: a nil callback fails on the first invalid byte.
	var encodingDiags invalidUTF8Diagnostics
	var codePageDiags Diagnostics
	readerOpts := charset.ReaderOptions{ANSI: opts.ANSIEncoding}
	if !opts.StrictMode {
		readerOpts.OnInvalidUTF8 = func(e *charset.InvalidUTF8Error) {
			if collect {
				encodingDiags.add(e)
			}
		}
		if collect {
			readerOpts.OnAmbiguousANSI = func(a *charset.AmbiguousANSI) {
				codePageDiags = append(codePageDiags, ambiguousANSIDiagnostic(a))
			}
		}
	}
	var validatedReader io.Reader
	var detection charset.Detection
	if target != nil {
		var err error
		if validatedReader, err = fragmentReader(r, target, readerOpts); err != nil {
			return nil, err
		}
	} else {
		validatedReader, detection = charset.NewDetectingReader(r, readerOpts)
	}

	// Wrap with progress tracking if callback provided
	finalReader := validatedReader
	if opts.OnProgress != nil {
		finalReader = &progressReader{
			reader:    validatedReader,
			totalSize: opts.TotalSize,
			callback:  opts.OnProgress,
		}
	}

	// Check the context on every read, so a cancelled decode stops reading
	// within one buffer of input rather than after the whole of it (#743).
	if opts.Context != nil {
		finalReader = &contextReader{ctx: opts.Context, reader: finalReader}
	}

	// Keep a copy of what the parser reads, to record its layout from.
	var source *strings.Builder
	if opts.PreserveLayout && target == nil {
		source = &strings.Builder{}
		finalReader = io.TeeReader(finalReader, source)
	}

	// Parse with appropriate mode
	p := parser.NewParser()
	var lines []*parser.Line
	var diagnostics Diagnostics
	// fatalErr is set when an I/O failure interrupts a lenient-mode parse but
	// partial lines are still available. We fall through to the normal build
	// path (so the partial document gets level-jump normalization and entity
	// population) and surface fatalErr alongside the result at the end.
	var fatalErr error
	// firstParseErr is the first line-level error a lenient parse recovered
	// from, kept so a parse that recovers nothing can still report it.
	var firstParseErr *parser.ParseError

	// Both modes parse leniently: whether an XRef containing a space is an
	// error depends on the GEDCOM version, which is only known once the
	// header has been parsed (#579). Strict mode then fails on the first
	// error that stands. It stops at the first error of any other kind,
	// which stands whatever the version, so a garbage input is not read and
	// buffered in full before being rejected.
	parseOpts := &parser.ParseOptions{Lenient: true}
	// budget bounds lenient diagnostics; strict mode reports none.
	var budget *diagnosticBudget
	// blankLines caps the empty-line errors a lenient parse keeps.
	var blankLines *emptyLines
	if opts.StrictMode {
		parseOpts.TolerateOnly = parser.ErrXRefContainsSpace
	} else {
		budget = newDiagnosticBudget(opts.diagnosticsLimit())
		blankLines = &emptyLines{next: budget}
		parseOpts.Filter = blankLines
	}
	parsedLines, parseErrors, fe := p.ParseWithOptions(finalReader, parseOpts)

	// Recorded before lenient recovery edits the lines; see buildLayout.
	var layout *gedcom.Layout
	if source != nil {
		layout = buildLayout(source.String(), parsedLines, detection.BOM == charset.EncodingUTF8)
	}

	// A cancelled context stops the parse with a read error; report the
	// context's error itself, not that read error or the partial document.
	if err := ctxcheck.Err(opts.Context); err != nil {
		return nil, err
	}

	// Detect GEDCOM version
	detectedVersion := version.DetectVersion(parsedLines)
	// The identifier grammar follows only the version the header declares:
	// a guessed version (no header, or an unrecognized VERS such as 7.0.x)
	// must not relax it to the 5.5 grammar.
	xrefVersion := version.DeclaredVersion(parsedLines)
	if target != nil {
		detectedVersion, xrefVersion = fragmentVersions(target)
	}
	parseErrors = dropPermittedXRefErrors(parsedLines, parseErrors, xrefVersion)

	if opts.StrictMode {
		if len(parseErrors) > 0 {
			return nil, parseErrors[0]
		}
		if fe != nil {
			return nil, fe
		}
		lines = parsedLines
	} else {
		// Lenient mode: convert parse errors to diagnostics and continue.
		// Encoding repairs come first: they happen below the parser.
		diagnostics = append(diagnostics, codePageDiags...)
		diagnostics = append(diagnostics, encodingDiags.result()...)
		diagnostics = append(diagnostics, convertParseErrors(parseErrors)...)
		diagnostics = append(diagnostics, blankLines.summary()...)
		if len(parseErrors) > 0 {
			firstParseErr = parseErrors[0]
		}

		if fe != nil {
			if len(parsedLines) == 0 {
				// No partial data to recover; surface the I/O error directly.
				return nil, fe
			}
			// Partial data — fall through to the normal build path and return
			// fatalErr alongside the result.
			fatalErr = fe
		}

		lines = parsedLines
	}

	// Check if we have any data to work with
	if len(lines) == 0 {
		if check != nil {
			if err := check(lines); err != nil {
				// Every line was rejected: report the first, the structured
				// *parser.ParseError (ADR 0007), rather than the fragment
				// being empty.
				if firstParseErr != nil {
					return nil, fmt.Errorf("no valid GEDCOM lines could be parsed: %w", firstParseErr)
				}
				return nil, err
			}
		}
		// No valid lines parsed - return empty document with diagnostics
		// DetectedEncoding is set as for any decoded header: the validator
		// tells a decoded header from one built in memory by it.
		doc := &gedcom.Document{
			XRefMap: make(map[string]*gedcom.Record),
			Header:  &gedcom.Header{Version: detectedVersion, DetectedEncoding: headerEncoding(detection.Applied)},
			Trailer: &gedcom.Trailer{},
			Layout:  layout,
		}
		// Empty input has no header or trailer. A file whose every line was
		// rejected is reported by those lines' diagnostics instead.
		if target == nil && collect && budget != nil && firstParseErr == nil {
			diagnostics = append(diagnostics, structureDiagnostics(nil)...)
		}
		result := &DecodeResult{
			Document:    doc,
			Diagnostics: budget.apply(diagnostics),
		}

		// If lines were rejected, report the first one so callers keep the
		// structured *parser.ParseError (ADR 0007).
		if firstParseErr != nil {
			return result, fmt.Errorf("no valid GEDCOM lines could be parsed: %w", firstParseErr)
		}

		// Empty input is valid
		return result, nil
	}

	// Create a collector for entity-level diagnostics. Only a lenient decode
	// that reports them keeps them, but every decode needs the version it
	// carries.
	collector := &diagnosticCollector{
		version:     xrefVersion,
		textVersion: detectedVersion,
		discard:     opts.StrictMode || !collect,
		budget:      budget,
		maxValues:   opts.MaxValues,
	}

	// Lenient mode: recover from malformed indentation in real-world exports by
	// clamping over-jumped levels to prevLevel+1 and emitting CodeBadLevelJump.
	// A dropped level-0 line takes its record's subordinate lines with it, so
	// they are not attached to the preceding record (#723).
	if !opts.StrictMode {
		lines = skipOrphanedRecords(lines, budget.levelZero, parseErrors, collector)
	}
	// A fragment is checked once a rejected record line's subordinate lines
	// have gone with it, so a malformed first record line is reported as a
	// skipped record, not as a fragment starting below level 0.
	if check != nil {
		if err := check(lines); err != nil {
			return nil, err
		}
	}
	if !opts.StrictMode {
		normalizeLevelJumps(lines, collector)
	}

	// Build document from lines
	doc := buildDocument(lines, detectedVersion, collector)
	doc.Header.DeclaredVersion = xrefVersion
	doc.Layout = layout
	doc.Header.DetectedEncoding = headerEncoding(detection.Applied)
	if detection.Mismatch() {
		collector.addCharsetMismatch(lines, doc.Header)
	}

	// Convert raw tags to proper entity types
	if err := populateEntities(opts.Context, doc, collector); err != nil {
		return nil, err
	}

	if target == nil && collector.collecting() {
		for _, d := range structureDiagnostics(lines) {
			collector.add(d)
		}
	}

	// Merge entity-level diagnostics with parser diagnostics
	diagnostics = append(diagnostics, collector.diagnostics...)
	diagnostics = append(diagnostics, collector.unknownTagSummaries()...)

	diagnostics = budget.apply(diagnostics)
	if collect && budget != nil {
		locateDiagnostics(diagnostics, lines, budget.levelZero)
	}

	return &DecodeResult{
		Document:    doc,
		Diagnostics: diagnostics,
	}, fatalErr
}

// headerEncoding names a charset encoding as a gedcom.Encoding, for
// Header.DetectedEncoding.
func headerEncoding(enc charset.Encoding) gedcom.Encoding {
	switch enc {
	case charset.EncodingANSEL:
		return gedcom.EncodingANSEL
	case charset.EncodingASCII:
		return gedcom.EncodingASCII
	case charset.EncodingLATIN1:
		return gedcom.EncodingLATIN1
	case charset.EncodingWindows1250:
		return gedcom.EncodingWindows1250
	case charset.EncodingCP437:
		return gedcom.EncodingCP437
	case charset.EncodingCP850:
		return gedcom.EncodingCP850
	case charset.EncodingMacRoman:
		return gedcom.EncodingMacRoman
	case charset.EncodingUTF16LE:
		return gedcom.EncodingUTF16LE
	case charset.EncodingUTF16BE:
		return gedcom.EncodingUTF16BE
	default:
		return gedcom.EncodingUTF8
	}
}

// addCharsetMismatch reports that the input was decoded as h.DetectedEncoding
// rather than the h.Encoding its HEAD.CHAR line declares (#709). The
// diagnostic is placed on that line.
func (c *diagnosticCollector) addCharsetMismatch(lines []*parser.Line, h *gedcom.Header) {
	if !c.collecting() {
		return
	}
	lineNumber, lineText := 0, ""
	inHead := false
	for _, line := range lines {
		if line.Level == 0 {
			if inHead {
				break
			}
			inHead = line.Tag == "HEAD" && line.XRef == ""
			continue
		}
		if inHead && line.Level == 1 && line.Tag == "CHAR" {
			lineNumber, lineText = line.LineNumber, strings.TrimRight("1 CHAR "+line.Value, " ")
			break
		}
	}
	c.add(NewDiagnostic(
		lineNumber,
		SeverityWarning,
		CodeCharsetMismatch,
		fmt.Sprintf("header declares CHAR %s but the input was decoded as %s", h.Encoding, h.DetectedEncoding),
		lineText,
	))
}

// dropPermittedXRefErrors removes from errs each parser.ErrXRefContainsSpace
// error whose identifier is valid in version v, as decided by
// gedcom.IsPointerXRefForVersion: GEDCOM 5.5 and 5.5.1 allow a space inside an
// identifier, 7.0 does not (#579). The parser cannot make that call, because it
// does not know the version; it reports every spaced identifier and keeps the
// recovered line, so dropping the error is all that accepting one takes.
func dropPermittedXRefErrors(lines []*parser.Line, errs []*parser.ParseError, v gedcom.Version) []*parser.ParseError {
	var kept []*parser.ParseError
	for _, pe := range errs {
		if errors.Is(pe, parser.ErrXRefContainsSpace) {
			// Lines are in input order, so the recovered line is found by
			// its line number.
			i, found := sort.Find(len(lines), func(i int) int { return pe.Line - lines[i].LineNumber })
			if found && gedcom.IsPointerXRefForVersion(lines[i].XRef, v) {
				continue
			}
		}
		kept = append(kept, pe)
	}
	return kept
}

// convertParseErrors converts parser.ParseError instances to Diagnostics.
func convertParseErrors(parseErrors []*parser.ParseError) Diagnostics {
	if len(parseErrors) == 0 {
		return nil
	}

	diagnostics := make(Diagnostics, 0, len(parseErrors))
	for _, pe := range parseErrors {
		code := classifyParseError(pe.Message)
		diagnostics = append(diagnostics, NewDiagnostic(pe.Line, parseErrorSeverity(code), code, pe.Message, pe.Context))
	}
	return diagnostics
}

// parseErrorSeverity returns the severity of a lenient parse error with code.
// Every rejected line is an error except a blank one: no GEDCOM version's
// grammar has a blank line, but skipping it loses nothing, since it holds no
// level, tag or value, so it is a warning (#885), like CodeBadLevelJump.
func parseErrorSeverity(code string) Severity {
	if code == CodeEmptyLine {
		return SeverityWarning
	}
	return SeverityError
}

// MaxEmptyLineDiagnostics is the number of CodeEmptyLine diagnostics a lenient
// decode reports before it stops reporting blank lines one by one. The lines
// past the cap are counted in one closing CodeEmptyLine diagnostic, so a file
// with a blank line after every record (as the Perl Gedcom.pm module writes)
// yields a handful of diagnostics rather than one per record.
const MaxEmptyLineDiagnostics = 10

// emptyLines is a lenient decode's parser.ErrorFilter: it keeps the first
// MaxEmptyLineDiagnostics empty-line errors and counts the rest, and passes
// every error it keeps on to next.
type emptyLines struct {
	next          parser.ErrorFilter
	reported      int
	suppressed    int
	firstOverLine int
}

// KeepError implements parser.ErrorFilter.
func (e *emptyLines) KeepError(pe *parser.ParseError, text string) bool {
	if classifyParseError(pe.Message) == CodeEmptyLine {
		if e.reported == MaxEmptyLineDiagnostics {
			if e.suppressed == 0 {
				e.firstOverLine = pe.Line
			}
			e.suppressed++
			return false
		}
		e.reported++
	}
	return e.next.KeepError(pe, text)
}

// summary returns, if the cap was reached, one diagnostic counting the blank
// lines not reported individually, at the line of the first of them.
func (e *emptyLines) summary() Diagnostics {
	if e.suppressed == 0 {
		return nil
	}
	return Diagnostics{NewDiagnostic(e.firstOverLine, SeverityWarning, CodeEmptyLine,
		fmt.Sprintf("empty line (%d more empty lines, from this line on, skipped and not reported individually)", e.suppressed), "")}
}

// MaxInvalidEncodingDiagnostics is the number of per-byte CodeInvalidEncoding
// diagnostics a lenient decode reports before it stops reporting bytes one by
// one. Every invalid byte is still replaced; the bytes past the cap are counted
// in one closing CodeInvalidEncoding diagnostic, so input that is mostly not
// UTF-8 (a binary file, or a long legacy-encoded export) cannot make the
// diagnostics grow with the file.
const MaxInvalidEncodingDiagnostics = 100

// invalidUTF8Diagnostics accumulates the bytes a lenient decode replaced,
// keeping at most MaxInvalidEncodingDiagnostics of them as diagnostics.
type invalidUTF8Diagnostics struct {
	diags         Diagnostics
	suppressed    int
	firstOverLine int
}

func (c *invalidUTF8Diagnostics) add(e *charset.InvalidUTF8Error) {
	if len(c.diags) < MaxInvalidEncodingDiagnostics {
		c.diags = append(c.diags, invalidUTF8Diagnostic(e))
		return
	}
	if c.suppressed == 0 {
		c.firstOverLine = e.Line
	}
	c.suppressed++
}

// result returns the per-byte diagnostics followed, if the cap was reached, by
// one diagnostic counting the bytes not reported individually, at the line of
// the first of them.
func (c *invalidUTF8Diagnostics) result() Diagnostics {
	if c.suppressed == 0 {
		return c.diags
	}
	return append(c.diags, NewParseError(c.firstOverLine, CodeInvalidEncoding,
		fmt.Sprintf("%d further invalid UTF-8 bytes, from this line on, replaced with U+FFFD and not reported individually", c.suppressed), ""))
}

// invalidUTF8Diagnostic reports an invalid UTF-8 byte that lenient mode
// replaced with U+FFFD. It is an error, not a warning: the character the byte
// stood for is lost, though the line it is on is kept.
func invalidUTF8Diagnostic(e *charset.InvalidUTF8Error) Diagnostic {
	return NewParseError(e.Line, CodeInvalidEncoding,
		fmt.Sprintf("invalid UTF-8 byte 0x%02X at column %d replaced with U+FFFD", e.Byte, e.Column), "")
}

// ambiguousANSIDiagnostic reports that a CHAR ANSI file holds a byte whose
// Windows-1252 reading, the one delivered, differs from its Windows-1250
// one. It is a warning: the file decoded, but its letters may be wrong.
func ambiguousANSIDiagnostic(a *charset.AmbiguousANSI) Diagnostic {
	return NewDiagnostic(a.Line, SeverityWarning, CodeAmbiguousCodePage,
		fmt.Sprintf("CHAR ANSI read as Windows-1252: byte 0x%02X at column %d is %q, but %q in Windows-1250; set DecodeOptions.ANSIEncoding to name the code page",
			a.Byte, a.Column, a.Windows1252, a.Windows1250), "")
}

// classifyParseError maps a parse error message to a diagnostic code.
//
// CodeBadLevelJump is never returned here: it means the line was clamped and
// kept, and it is only ever emitted by normalizeLevelJumps. An over-limit
// level therefore classifies as CodeInvalidLevel, alongside the other level
// rejections. The remaining codes say only what was wrong with the line, not
// whether it survived.
//
// A blank line is matched on the parser's whole message, not a substring: its
// code also makes it a warning and caps how many are reported, and another
// message can echo input that contains the words (an XRef with a space).
func classifyParseError(message string) string {
	msg := strings.ToLower(message)

	switch {
	case msg == "empty line":
		return CodeEmptyLine
	case strings.Contains(msg, "invalid level") ||
		strings.Contains(msg, "level cannot be negative") ||
		strings.Contains(msg, "nesting depth"):
		return CodeInvalidLevel
	case strings.Contains(msg, "xref"):
		return CodeInvalidXRef
	default:
		return CodeSyntaxError
	}
}

// buildDocument constructs a Document from parsed lines.
// If collector is nil, no diagnostics are collected.
func buildDocument(lines []*parser.Line, ver gedcom.Version, collector *diagnosticCollector) *gedcom.Document {
	doc := &gedcom.Document{
		XRefMap: make(map[string]*gedcom.Record),
		Header:  &gedcom.Header{Version: ver},
		Trailer: &gedcom.Trailer{},
	}

	if len(lines) == 0 {
		return doc
	}

	// Build header
	buildHeader(doc, lines, ver, collector)

	// Build records and XRefMap
	buildRecords(doc, lines, collector)

	return doc
}

// buildHeader extracts header information from lines, and reports unknown
// header tags to collector (see reportUnknownHeaderTags).
//
//nolint:gocyclo // Header parsing requires handling many tag types
func buildHeader(doc *gedcom.Document, lines []*parser.Line, ver gedcom.Version, collector *diagnosticCollector) {
	inHead := false
	inSour := false

	for _, line := range lines {
		// The GEDCOM grammar gives HEAD no cross-reference identifier, so
		// `0 @X1@ HEAD` is not a header: treating it as one would let a second,
		// bogus header overwrite the real header's typed fields. buildRecords
		// keeps it as an ordinary record and reports it.
		if line.Level == 0 && line.Tag == "HEAD" && line.XRef == "" {
			inHead = true
			if doc.Header.LineNumber == 0 {
				doc.Header.LineNumber = line.LineNumber
			}
			continue
		}

		if line.Level == 0 {
			inHead = false
			inSour = false
		}

		if !inHead {
			continue
		}

		// Preserve every header sub-tag in raw form (lossless dual storage,
		// mirroring how buildRecords populates Record.Tags). Typed fields are
		// still extracted below; this guarantees custom/unmapped header tags
		// (e.g. _RTLSAVE, _PROJECT_GUID, header NOTEs) are not dropped.
		doc.Header.Tags = append(doc.Header.Tags, &gedcom.Tag{
			Level:      line.Level,
			Tag:        line.Tag,
			Value:      line.Value,
			XRef:       line.XRef,
			LineNumber: line.LineNumber,
		})

		// Track when we're inside SOUR structure
		if line.Level == 1 && line.Tag == "SOUR" {
			inSour = true
			continue
		}

		// Exit SOUR when we see another level 1 tag
		if line.Level == 1 {
			inSour = false
		}

		// Extract header fields. A header tag handled here must also be listed
		// in headerSubstructures, or it is reported as UNKNOWN_TAG.
		switch line.Tag {
		case "CHAR":
			// Level 1 only: HEAD.CHAR is the one charset declaration. It is
			// the level charset detection reads and the level the encoder
			// rewrites to UTF-8, so a CHAR nested deeper is neither honoured
			// nor typed here; it stays in Header.Tags and is written back
			// verbatim. See #464.
			//
			// tagToken, not line.Value: the encoding name is a token compared
			// by exact string in validator/encoding.go, so a producer's
			// "1 CHAR  UTF-8" would otherwise be reported invalid for a file
			// charset detection reads perfectly well. See #426.
			if line.Level == 1 {
				doc.Header.Encoding = gedcom.Encoding(tagToken(line.Value))
			}
		case "DATE":
			// Level 1 only: HEAD.SOUR.DATA.DATE is the source data's
			// publication date, not the file's transmission date.
			if line.Level == 1 {
				doc.Header.Date = collector.text(line.Value)
			}
		case "LANG":
			// Level 1 only: a deeper LANG, such as a 7.0 HEAD.NOTE.LANG, is
			// the language of that structure, not of the file. See #785.
			if line.Level == 1 {
				doc.Header.Language = collector.text(line.Value)
			}
		case "SUBM":
			// Level 1 only: the header's own pointer to the submitter record.
			if line.Level == 1 {
				doc.Header.Submitter = line.Value
			}
		case "_TREE":
			// Ancestry.com tree identifier (subordinate of SOUR)
			if inSour && line.Level == 2 {
				doc.Header.AncestryTreeID = collector.text(line.Value)
			}
		}
	}

	parseHeaderStructures(doc.Header, collector)

	// Ensure header has a version
	if doc.Header.Version == "" {
		doc.Header.Version = ver
	}

	// Set Vendor (from HEAD.SOUR, SOUR.NAME and SOUR.CORP) and Schema (from
	// a 7.0 HEAD.SCHMA) as ReplaceHeader sets them for a header replaced
	// later. It cannot fail: doc and its header are not nil.
	_ = doc.ReplaceHeader(doc.Header)

	reportUnknownHeaderTags(doc.Header.Tags, collector)
}

// parseHeaderStructures fills the Header's typed views of HEAD.SOUR and its
// subtree (VERS, NAME, CORP, DATA), HEAD.DEST, HEAD.COPR, HEAD.DATE.TIME and
// HEAD.PLAC.FORM from h.Tags, whose levels start at 1. Free text is read with
// its CONT/CONC lines folded in (#1080), which is why these are read here,
// from the whole subtree, and not line by line as the header is collected.
// Each is read only at its own position, so a VERS under GEDC or a DATE.TIME
// under SOUR.DATA is not mistaken for one.
// Unknown subordinates are left to reportUnknownHeaderTags, so the CORP address
// is parsed with a collector that discards diagnostics, to avoid reporting them
// twice; collector supplies the version text values are unescaped for, and
// receives the diagnostic for a normalized GEDC.VERS.
func parseHeaderStructures(h *gedcom.Header, collector *diagnosticCollector) {
	quiet := collector.quiet()
	parent := ""
	for i, tag := range h.Tags {
		if tag.Level == 1 {
			parent = tag.Tag
			switch tag.Tag {
			case "SOUR":
				h.SourceSystem = quiet.textAt(h.Tags, i)
			case "DEST":
				h.Destination = quiet.textAt(h.Tags, i)
			case "COPR":
				// HEAD.COPR, the file's copyright. HEAD.SOUR.DATA.COPR is the
				// source data's (Header.SourceData), read below. See #785.
				h.Copyright = quiet.textAt(h.Tags, i)
			}
			continue
		}
		if tag.Level != 2 {
			continue
		}
		switch parent + "." + tag.Tag {
		case "SOUR.VERS":
			h.SourceVersion = quiet.textAt(h.Tags, i)
		case "SOUR.NAME":
			h.SourceName = quiet.textAt(h.Tags, i)
		case "SOUR.CORP":
			h.SourceCorporation = parseHeaderCorporation(h.Tags, i, quiet)
		case "SOUR.DATA":
			h.SourceData = parseHeaderSourceData(h.Tags, i, quiet)
		case "DATE.TIME":
			h.Time = quiet.text(tag.Value)
		case "PLAC.FORM":
			h.PlaceForm = quiet.textAt(h.Tags, i)
		case "GEDC.VERS":
			reportNormalizedVersion(tag, collector)
		}
	}
}

// reportNormalizedVersion reports a GEDC.VERS value that is not a conforming
// version string but is read as the version it plainly means, such as 5.51 for
// 5.5.1 (see gedcvers.Resolve), so the reading is not silent (#741). A value
// Resolve does not recognize is deliberately not reported: the version is then
// detected from the file's tags, and no value was normalized.
func reportNormalizedVersion(vers *gedcom.Tag, collector *diagnosticCollector) {
	r := gedcvers.Resolve(vers.Value)
	if !r.Normalized {
		return
	}
	collector.addInvalidValue(vers.LineNumber, "GEDC.VERS", vers.Value,
		fmt.Sprintf("%q is not a GEDCOM version string; normalized to %s", vers.Value, r.Declared))
}

// parseHeaderSourceData builds the DATA structure at tags[dataIdx] from its
// DATE (with the DATE's TIME) and COPR subordinates. COPR is multi-line text,
// so its CONT/CONC lines are folded in.
func parseHeaderSourceData(tags []*gedcom.Tag, dataIdx int, quiet *diagnosticCollector) *gedcom.HeaderSourceData {
	data := &gedcom.HeaderSourceData{Name: quiet.textAt(tags, dataIdx)}
	level := tags[dataIdx].Level
	parent := ""
	for i := dataIdx + 1; i < len(tags) && tags[i].Level > level; i++ {
		tag := tags[i]
		switch {
		case tag.Level == level+1:
			parent = tag.Tag
			switch tag.Tag {
			case "DATE":
				data.Date = quiet.text(tag.Value)
			case "COPR":
				data.Copyright = quiet.textAt(tags, i)
			}
		case tag.Level == level+2 && parent == "DATE" && tag.Tag == "TIME":
			data.Time = quiet.text(tag.Value)
		}
	}
	return data
}

// parseHeaderCorporation builds the CORP structure at tags[corpIdx] from its
// subordinates: an ADDR and the PHON, EMAIL, FAX and WWW siblings of it.
func parseHeaderCorporation(tags []*gedcom.Tag, corpIdx int, quiet *diagnosticCollector) *gedcom.Corporation {
	corp := &gedcom.Corporation{Name: quiet.textAt(tags, corpIdx)}
	level := tags[corpIdx].Level
	for i := corpIdx + 1; i < len(tags) && tags[i].Level > level; i++ {
		tag := tags[i]
		if tag.Level != level+1 {
			continue
		}
		switch tag.Tag {
		case "ADDR":
			// A read view of Header.Tags, which keep ADDR's extension subtags.
			corp.Address, _ = parseEventAddress(tags, i, tag.Level, quiet)
		case "PHON":
			corp.Phone = append(corp.Phone, quiet.textAt(tags, i))
		case "EMAIL":
			corp.Email = append(corp.Email, quiet.textAt(tags, i))
		case "FAX":
			corp.Fax = append(corp.Fax, quiet.textAt(tags, i))
		case "WWW":
			corp.Website = append(corp.Website, quiet.textAt(tags, i))
		}
	}
	return corp
}

// headerSubstructures lists, for each header context, the tags GEDCOM 5.5,
// 5.5.1 and 7.0 define beneath it -- the union of the three, as the record
// parsers accept any version's tags. A context is the dotted path of tags from
// HEAD. Only the contexts listed here are checked: the subordinates of a
// context absent from the map (a leaf such as HEAD.DEST, or a deep one such as
// a 7.0 HEAD.NOTE's SOUR citation) are not reported.
//
// Every key's last tag is listed under its parent, so a path through an
// unknown tag can never reach a checked context.
var headerSubstructures = map[string]map[string]bool{
	"HEAD": {
		"SOUR": true, "DEST": true, "DATE": true, "SUBM": true, "SUBN": true,
		"FILE": true, "COPR": true, "GEDC": true, "CHAR": true, "LANG": true,
		"PLAC": true, "NOTE": true, "SNOTE": true, "SCHMA": true,
	},
	"HEAD.SOUR":           {"VERS": true, "NAME": true, "CORP": true, "DATA": true},
	"HEAD.SOUR.CORP":      {"ADDR": true, "PHON": true, "EMAIL": true, "FAX": true, "WWW": true},
	"HEAD.SOUR.CORP.ADDR": {"ADR1": true, "ADR2": true, "ADR3": true, "CITY": true, "STAE": true, "POST": true, "CTRY": true},
	"HEAD.SOUR.DATA":      {"DATE": true, "COPR": true},
	"HEAD.SOUR.DATA.DATE": {"TIME": true},
	"HEAD.SOUR.DATA.COPR": {},
	"HEAD.DATE":           {"TIME": true},
	"HEAD.GEDC":           {"VERS": true, "FORM": true},
	"HEAD.CHAR":           {"VERS": true},
	"HEAD.PLAC":           {"FORM": true},
	"HEAD.NOTE":           {"MIME": true, "LANG": true, "TRAN": true, "SOUR": true},
	"HEAD.SCHMA":          {"TAG": true},
}

// reportUnknownHeaderTags reports each header tag that headerSubstructures
// does not list under its context, as the record parsers do for theirs
// (issue #449). Underscore-prefixed tags are extensions and are not reported
// (ADR 0003). CONT and CONC are accepted in every checked context: they
// continue a line's payload rather than add a substructure, and GEDCOM 7.0
// allows CONT under any line. Only the unknown tag itself is reported, not its
// subordinates. tags is Header.Tags, so its levels start at 1.
func reportUnknownHeaderTags(tags []*gedcom.Tag, collector *diagnosticCollector) {
	if !collector.collecting() {
		return
	}
	collector.enterScope("HEAD", tags)

	// path[i] is the tag at level i on the way to the current line.
	path := []string{"HEAD"}
	for _, tag := range tags {
		if tag.Level < 1 || tag.Level > len(path) {
			continue
		}
		path = append(path[:tag.Level], tag.Tag)

		known, checked := headerSubstructures[strings.Join(path[:tag.Level], ".")]
		if !checked || known[tag.Tag] || tag.Tag == "CONT" || tag.Tag == "CONC" ||
			strings.HasPrefix(tag.Tag, "_") {
			continue
		}
		collector.addUnknownTag(tag.LineNumber, tag.Tag, tag.Value)
	}
}

// buildRecords extracts records from lines and builds the XRefMap.
// If collector is nil, no diagnostics are collected.
func buildRecords(doc *gedcom.Document, lines []*parser.Line, collector *diagnosticCollector) {
	var currentRecord *gedcom.Record
	var currentTags []*gedcom.Tag

	for _, line := range lines {
		// Level 0 lines are records or structural tags
		if line.Level == 0 {
			// Save previous record if exists
			if currentRecord != nil {
				currentRecord.Tags = currentTags
				doc.Records = append(doc.Records, currentRecord)
				currentTags = nil
			}

			// Skip HEAD and TRLR — but only the real ones. Neither takes a
			// cross-reference identifier in the GEDCOM grammar, so a line such
			// as `0 @X1@ HEAD` is not the document's header or trailer. Skipping
			// it would drop the line and silently reparent its subordinates;
			// keep it as an ordinary record (Type "HEAD"/"TRLR", XRef "@X1@")
			// and report the misplaced identifier instead.
			if line.Tag == "HEAD" || line.Tag == "TRLR" {
				if line.XRef == "" {
					currentRecord = nil
					continue
				}
				collector.addXRefOnStructuralLine(line)
			}

			// Start new record
			currentRecord = newRecord(line)

			checkRecordType(line, collector)
			indexRecord(doc, currentRecord, line, collector)

			continue
		}

		// Add tags to current record
		if currentRecord != nil {
			currentTags = append(currentTags, newTag(line))
		}
	}

	// Save last record. DecodeRecord assembles a single record the same way
	// (newRecord, newTag, nil Tags when there are no subordinates); keep the
	// two in step.
	if currentRecord != nil {
		currentRecord.Tags = currentTags
		doc.Records = append(doc.Records, currentRecord)
	}
}

// newRecord returns the record a level-0 line starts, with no Tags yet.
func newRecord(line *parser.Line) *gedcom.Record {
	return &gedcom.Record{
		XRef:       line.XRef,
		Type:       gedcom.RecordType(line.Tag),
		Value:      line.Value,
		LineNumber: line.LineNumber,
	}
}

// newTag returns the raw tag a subordinate line is kept as.
//
// XRef is carried through even at level >= 1. Well-formed GEDCOM never has an
// XRef there, so this is empty for valid input; it is non-empty when the
// line carries one anyway: closed ("1 @X1@ NOTE"), a lone "@" ("1 @ NOTE"),
// or a malformed identifier splitSpacedXRef recovered ("1 @I 1@ NOTE").
// Lossless representation requires keeping it rather than dropping it on the
// floor.
func newTag(line *parser.Line) *gedcom.Tag {
	return &gedcom.Tag{
		Level:      line.Level,
		Tag:        line.Tag,
		Value:      line.Value,
		XRef:       line.XRef,
		LineNumber: line.LineNumber,
	}
}

// checkRecordType reports a level-0 line whose tag is not a record type the
// decoder knows. Such a line is still kept as a record of that type, with no
// entity.
func checkRecordType(line *parser.Line, collector *diagnosticCollector) {
	if isUnknownRecordTag(line.Tag) {
		collector.addUnknownRecordType(line)
	}
}

// isUnknownRecordTag reports whether a level-0 tag is outside the standard
// record set and not otherwise accounted for. Extension records ("_CUSTOM")
// are allowed. HEAD and TRLR only start a record when they carry an XRef,
// which buildRecords reports as INVALID_XREF. A tag starting with "@" is a
// level-0 XRef with no tag, which the parser already reported as INVALID_XREF.
func isUnknownRecordTag(tag string) bool {
	if tag == "HEAD" || tag == "TRLR" ||
		strings.HasPrefix(tag, "_") || strings.HasPrefix(tag, "@") {
		return false
	}
	return !standardRecordTypes[gedcom.RecordType(tag)]
}

// indexRecord adds a record just started from a level-0 line to doc.XRefMap,
// reporting a redefined XRef to collector.
func indexRecord(doc *gedcom.Document, record *gedcom.Record, line *parser.Line, collector *diagnosticCollector) {
	// Index in XRefMap if it has an XRef. The first definition of an XRef
	// wins: a later record reusing it stays in Records (nothing is dropped)
	// but pointers keep resolving to the first, and the redefinition is
	// reported.
	if line.XRef != "" {
		if first, exists := doc.XRefMap[line.XRef]; exists {
			collector.addDuplicateXRef(line, first.LineNumber)
		} else {
			doc.XRefMap[line.XRef] = record
		}
	}
}

// standardRecordTypes is the set of level-0 record tags the GEDCOM 5.5, 5.5.1
// and 7.0 grammars define, other than HEAD and TRLR.
var standardRecordTypes = map[gedcom.RecordType]bool{
	gedcom.RecordTypeIndividual: true,
	gedcom.RecordTypeFamily:     true,
	gedcom.RecordTypeSource:     true,
	gedcom.RecordTypeRepository: true,
	gedcom.RecordTypeNote:       true,
	gedcom.RecordTypeMedia:      true,
	gedcom.RecordTypeSubmitter:  true,
	gedcom.RecordTypeSubmission: true,
	gedcom.RecordTypeSharedNote: true,
}

// lineContext reconstructs a line from its parsed fields, the same shape the
// parser reports raw lines in, for a diagnostic's Context.
func lineContext(line *parser.Line) string {
	parts := []string{strconv.Itoa(line.Level)}
	if line.XRef != "" {
		parts = append(parts, line.XRef)
	}
	parts = append(parts, line.Tag)
	if line.Value != "" {
		parts = append(parts, line.Value)
	}
	return strings.Join(parts, " ")
}

// addDuplicateXRef records a level-0 line that defines an XRef an earlier
// record already defined (firstLine). SeverityError: every pointer to the
// XRef is ambiguous, and the decoder resolves it to the first definition.
func (c *diagnosticCollector) addDuplicateXRef(line *parser.Line, firstLine int) {
	if !c.collecting() {
		return
	}
	c.add(NewDiagnostic(
		line.LineNumber,
		SeverityError,
		CodeDuplicateXRef,
		fmt.Sprintf("duplicate xref %s: already defined at line %d; pointers resolve to the first definition", line.XRef, firstLine),
		lineContext(line),
	))
}

// addUnknownRecordType records a level-0 line whose tag is neither a standard
// record type nor an extension ("_" prefix), as CodeUnknownTag with
// SeverityWarning, the code and severity unknown subordinate tags use. A tag
// that is a standard record type in another case ("indi") is named as such:
// tags are case-sensitive, so the record still gets no entity.
func (c *diagnosticCollector) addUnknownRecordType(line *parser.Line) {
	if !c.collecting() {
		return
	}
	msg := fmt.Sprintf("unknown record type: %s", line.Tag)
	if upper := strings.ToUpper(line.Tag); standardRecordTypes[gedcom.RecordType(upper)] {
		msg += fmt.Sprintf(" (tags are case-sensitive; did you mean %s?)", upper)
	}
	c.add(NewDiagnostic(
		line.LineNumber,
		SeverityWarning,
		CodeUnknownTag,
		msg,
		lineContext(line),
	))
}

// addXRefOnStructuralLine records a level-0 HEAD or TRLR line that carries a
// cross-reference identifier the GEDCOM grammar does not allow there.
//
// The code is CodeInvalidXRef — an XRef where the grammar forbids one, the same
// classification the malformed-XRef shapes in the parser use. Severity is
// SeverityError, not SeverityWarning: the line is not a valid header or trailer,
// so the file is wrong even though the decoder keeps the data as a record.
func (c *diagnosticCollector) addXRefOnStructuralLine(line *parser.Line) {
	if !c.collecting() {
		return
	}
	c.add(NewDiagnostic(
		line.LineNumber,
		SeverityError,
		CodeInvalidXRef,
		fmt.Sprintf("xref not allowed on %s: %s", line.Tag, line.XRef),
		lineContext(line),
	))
}

// contextReader fails each Read with ctx's error once ctx is done, so the
// parser stops at its next read instead of consuming the rest of the input.
type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

// Read implements io.Reader.
func (c *contextReader) Read(buf []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.reader.Read(buf)
}
