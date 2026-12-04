package parser

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cacack/gedcom-go/v3/internal/clip"
)

// ErrXRefContainsSpace is wrapped by the [ParseError] reported for an XRef
// identifier containing a space. Such an identifier is invalid in GEDCOM 7.0
// but valid in 5.5 and 5.5.1, so a caller that knows the document's version
// can match this with errors.Is to tell the two apart. An identifier holding
// other whitespace, such as a tab, is reported the same way, though no
// version allows it; gedcom.IsPointerXRefForVersion makes that call.
//
// [Parser.Parse] stops at the first error and discards the recovered lines,
// so it rejects such a line whatever the version; a version-aware caller uses
// [Parser.ParseWithOptions] in lenient mode, which keeps the recovered line.
var ErrXRefContainsSpace = errors.New("xref contains a space")

// MaxNestingDepth is the number of nesting levels accepted, derived from the
// GEDCOM grammar rather than from any resource limit: the level field is at
// most two digits, so the deepest valid level is 99. Valid levels run from 0
// through MaxNestingDepth-1, and a line with a deeper level is rejected.
const MaxNestingDepth = 100

// Parser parses GEDCOM files into Line structures.
type Parser struct {
	lineNumber int
	lastLevel  int
}

// ParseOptions configures the behavior of ParseWithOptions.
type ParseOptions struct {
	// Lenient controls error handling behavior.
	// If true, the parser collects errors and continues parsing.
	// If false (default), the parser fails on the first error.
	Lenient bool

	// MaxErrors is the maximum number of errors to collect in lenient mode.
	// When reached, parsing continues but errors are no longer collected.
	// A value of 0 means unlimited errors will be collected.
	MaxErrors int

	// TolerateOnly, if set, limits lenient mode to errors matching it with
	// errors.Is (such as [ErrXRefContainsSpace]): parsing stops after
	// collecting the first error that does not match, and the lines and
	// errors so far are returned with a nil fatal error. It lets a caller
	// that can accept only some errors fail fast on the rest. The stopping
	// error is recorded even when MaxErrors has been reached. TolerateOnly
	// applies only when Lenient is true; strict mode already stops on the
	// first error.
	TolerateOnly error

	// Filter, if set, is consulted in lenient mode for each line error, in
	// input order, before MaxErrors is applied, and the error is collected
	// only if its KeepError returns true (and MaxErrors has not been
	// reached). It lets a caller bound what is kept while still seeing every
	// error, for instance to count those it drops. The error that stops
	// parsing under TolerateOnly is collected without consulting it.
	Filter ErrorFilter
}

// ErrorFilter decides which lenient-mode errors [Parser.ParseWithOptions]
// collects; see [ParseOptions.Filter]. It is an interface rather than a func
// so that ParseOptions stays comparable; use a comparable implementation,
// such as a pointer.
//
// KeepError receives the error and the full text of the line it rejected.
// The error's Context is clipped to MaxContextBytes; text is not, so a
// filter that classifies the line reads it rather than Context. Retaining
// text keeps the whole line in memory.
type ErrorFilter interface {
	KeepError(pe *ParseError, text string) bool
}

// NewParser creates a new Parser instance.
func NewParser() *Parser {
	return &Parser{
		lineNumber: 0,
		lastLevel:  -1,
	}
}

// Reset resets the parser state for reuse.
func (p *Parser) Reset() {
	p.lineNumber = 0
	p.lastLevel = -1
}

// ParseLine parses a single GEDCOM line.
// GEDCOM line format: LEVEL [XREF] TAG [VALUE]
// Examples:
//
//	0 HEAD
//	0 @I1@ INDI
//	1 NAME John /Smith/
//	2 GIVN John
//
// Two XRef shapes are reported as errors: an identifier containing a space
// (e.g. "0 @NoTe ref@ NOTE text"), which GEDCOM 7.0 forbids but 5.5 and 5.5.1
// allow, or other whitespace such as a tab, which no version allows, and, at level 0, an identifier with no closing "@" at all (e.g.
// "0 @I1 INDI"), which no version allows. The recovered Line is returned
// alongside the error so lenient callers can keep the record instead of
// dropping it; see [parseSpacedXRef] and [parseUnterminatedXRef]. A level-0
// identifier with no tag after it ("0 @I1@") is likewise reported with a Line
// that keeps the identifier as its tag, so its subordinate lines are not
// reparented onto the preceding record. A returned Line is therefore not proof
// that the line was well formed — check the error too. Which identifiers are
// pointers is spec-interpretation policy SI-010.
//
// Whitespace before the level, and any run of whitespace between the level,
// identifier and tag, is accepted in every version, with no error; the value
// keeps its spacing (SI-012).
func (p *Parser) ParseLine(input string) (*Line, error) {
	p.lineNumber++

	// Trim line endings (CRLF, LF, CR)
	line := strings.TrimRight(input, "\r\n")

	// Empty or whitespace-only lines are invalid
	if strings.TrimSpace(line) == "" {
		return nil, newParseError(p.lineNumber, "empty line", input)
	}

	// Split into parts
	parts := strings.Fields(line)
	if len(parts) < 2 {
		return nil, newParseError(p.lineNumber, "line must have at least level and tag", line)
	}

	// Parse level (first part)
	level, err := strconv.Atoi(parts[0])
	if err != nil {
		// The *strconv.NumError quotes the whole field; clip it like Context
		// so the error does not keep the full line alive.
		var numErr *strconv.NumError
		if errors.As(err, &numErr) {
			numErr.Num = strings.Clone(clip.String(numErr.Num, MaxContextBytes))
		}
		return nil, wrapParseError(p.lineNumber, "invalid level number", line, err)
	}

	if level < 0 {
		return nil, newParseError(p.lineNumber, "level cannot be negative", line)
	}

	// Check nesting depth. The GEDCOM level field is at most two digits, so
	// level 99 (MaxNestingDepth-1) is the deepest the grammar allows.
	if level >= MaxNestingDepth {
		return nil, newParseError(p.lineNumber,
			fmt.Sprintf("level %d exceeds maximum nesting depth (valid levels are 0-%d)",
				level, MaxNestingDepth-1),
			line)
	}

	// Parse XRef and Tag
	var xref, tag string
	var valueStartIdx int

	// Check if second part is an XRef (starts with @ and ends with @)
	if strings.HasPrefix(parts[1], "@") && strings.HasSuffix(parts[1], "@") {
		xref = parts[1]
		if len(parts) < 3 {
			err := newParseError(p.lineNumber, "line with xref must have a tag", line)
			if level == 0 {
				return p.xrefAsTagLine(level, xref, ""), err
			}
			return nil, err
		}
		tag = parts[2]
		valueStartIdx = 3
	} else if id, rest, ok := splitSpacedXRef(parts[1], line); ok {
		return p.parseSpacedXRef(level, line, id, rest)
	} else if id, rest, ok := splitUnterminatedXRef(level, parts[1], line); ok {
		return p.parseUnterminatedXRef(level, line, id, rest)
	} else {
		tag = parts[1]
		valueStartIdx = 2
	}

	// Parse value (everything after the tag)
	var value string
	if valueStartIdx < len(parts) {
		value = sliceValue(line, xref, tag)
	}

	return &Line{
		Level:      level,
		Tag:        tag,
		Value:      value,
		XRef:       xref,
		LineNumber: p.lineNumber,
	}, nil
}

// sliceValue returns the value that follows tag on line, preserving the
// original interior spacing — which is why it works on the raw line rather
// than on the split fields.
//
// The search starts after the level field, and after the XRef if there is
// one. An all-digit tag would otherwise match inside the level ("1 1 x" gives
// value "1 x", #851), and an identifier may contain the tag name
// ("1 @NOTE1@ NOTE See page 5"), where matching inside the identifier gives
// "1@ NOTE See page 5". Either mismatch feeds back in once the line is
// re-encoded, so the line grows on every round trip.
func sliceValue(line, xref, tag string) string {
	// Skip the level field: leading whitespace, then its run of non-space.
	// unicode.IsSpace is the whitespace strings.Fields splits on in ParseLine,
	// so this ends exactly where parts[0] does.
	rest := strings.TrimLeftFunc(line, unicode.IsSpace)
	searchFrom := len(line) - len(rest)
	if end := strings.IndexFunc(rest, unicode.IsSpace); end >= 0 {
		searchFrom += end
	} else {
		searchFrom = len(line)
	}

	if xref != "" {
		if i := strings.Index(line[searchFrom:], xref); i >= 0 {
			searchFrom += i + len(xref)
		}
	}

	rel := strings.Index(line[searchFrom:], tag)
	if rel < 0 {
		return ""
	}

	afterTag := searchFrom + rel + len(tag)
	if afterTag >= len(line) {
		return ""
	}
	return trimDelimiter(line[afterTag:])
}

// trimDelimiter removes the single space separating a tag — or a recovered XRef
// identifier — from the value that follows it.
//
// GEDCOM's delimiter is exactly one space, so every space after the first is
// payload and belongs in the value. Trimming the whole run merges words across
// a CONC continuation ("1 NOTE He said hello" / "2 CONC  and then left" reads
// back as "helloand"), and loses the byte fidelity of lines such as
// "1 NAME  /Mac Imair/" that carry a redundant but real second space.
//
// A remainder that is nothing but spaces is no value at all, and is reported as
// "". That is not a second delimiter rule, it is agreement with the well-formed
// path: there, strings.Fields finds no field after the tag and the value is
// never sliced, so "1 CONT " has always been empty. The XRef-recovery call
// sites reach this function without that guard, and without this they would
// keep a residue of the delimiter run as the value.
func trimDelimiter(s string) string {
	if strings.TrimLeft(s, " ") == "" {
		return ""
	}
	return strings.TrimPrefix(s, " ")
}

// splitSpacedXRef detects an XRef identifier containing a space, e.g.
// "0 @NoTe ref@ NOTE mixed case and space", which strings.Fields splits across
// two or more fields. It returns the identifier and the rest of the line.
//
// ok is false unless the field in the XRef position opens with "@", a later
// "@" closes the identifier at a field boundary, and the identifier really
// does contain a space or other whitespace. Every other shape keeps its existing parse (the field
// becomes the tag): requiring a space keeps well-formed identifiers such as
// "0 @I1@INDI" on that path, and requiring a field boundary keeps a pointer in
// the value ("1 @I1 NOTE see @P1@") from posing as the closing "@".
func splitSpacedXRef(xrefField, line string) (xref, rest string, ok bool) {
	if !strings.HasPrefix(xrefField, "@") {
		return "", "", false
	}

	// The level is numeric, so the first "@" in the line opens the XRef.
	open := strings.Index(line, "@")
	closeOffset := strings.Index(line[open+1:], "@")
	if closeOffset < 0 {
		return "", "", false
	}
	closeIdx := open + 1 + closeOffset

	// Any whitespace strings.Fields splits on counts, not only the space: a
	// tab left out here would make "0 @I\t1@" a record of type "@I" whose
	// re-encoded "0 @I \t1@" then reads back as a spaced identifier (#979).
	// gedcom.IsPointerXRefForVersion still allows only the space.
	xref = line[open : closeIdx+1]
	if !strings.ContainsFunc(xref, unicode.IsSpace) {
		return "", "", false
	}

	rest = line[closeIdx+1:]
	if r, _ := utf8.DecodeRuneInString(rest); rest != "" && !unicode.IsSpace(r) {
		return "", "", false
	}
	return xref, rest, true
}

// splitUnterminatedXRef detects an XRef identifier with no closing "@" at all,
// e.g. "0 @I1 INDI", which the well-formed test above rejects for want of a
// suffix, so strings.Fields turns the identifier into a bogus record type. It
// returns the identifier verbatim — no closing "@" is invented — and the rest
// of the line.
//
// ok is false unless two guards both hold. The line must be at level 0,
// because only a level-0 line introduces a record: [Line.XRef] on a
// subordinate line has no home in the built document, so "recovering" one
// deeper would delete the identifier text instead of preserving it. And the
// line must hold exactly one "@", which is what makes the shape unambiguous —
// every competing reading of a lone "@" carries a second one, so an escaped
// "@@", a pointer or email in the value ("0 @N1 NOTE write to a@b.com"), a
// "@VOID@", a "@#DJULIAN@" calendar escape, "0 @I1@INDI" and "0 @I1 INDI @X@"
// are all excluded by construction and keep their existing parse. It also
// makes this detector disjoint from [splitSpacedXRef], which needs at least
// two "@" to fire.
func splitUnterminatedXRef(level int, xrefField, line string) (xref, rest string, ok bool) {
	if level != 0 || !strings.HasPrefix(xrefField, "@") {
		return "", "", false
	}
	if strings.Count(line, "@") != 1 {
		return "", "", false
	}

	// The lone "@" opens the identifier, so the field starts there and the
	// rest of the line follows it.
	open := strings.Index(line, "@")
	return xrefField, line[open+len(xrefField):], true
}

// parseSpacedXRef parses a line whose XRef contains a space, as located by
// [splitSpacedXRef].
//
// Whether that is valid depends on the GEDCOM version: the 7.0 Xref grammar
// has no space, while 5.5 and 5.5.1 list the space among pointer characters
// (see gedcom.IsPointerXRefForVersion). The parser does not know the version,
// so the line is always reported, with an error wrapping
// [ErrXRefContainsSpace]; a caller that knows the version decides whether it
// stands. The decoder discards it for 5.5 and 5.5.1 documents and, for 7.0,
// rejects the file in strict mode or records an INVALID_XREF diagnostic in
// lenient mode.
//
// The recovered Line is returned alongside the error so lenient callers can
// keep the record. Dropping the line instead would lose the record and
// silently reparent its subordinate lines onto the preceding record.
//
// The identifier is kept verbatim, spaces included, so nothing is lost and
// re-encoding reproduces the input line.
func (p *Parser) parseSpacedXRef(level int, line, xref, rest string) (*Line, error) {
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		err := newParseError(p.lineNumber, "line with xref must have a tag", line)
		if level == 0 {
			return p.xrefAsTagLine(level, xref, rest), err
		}
		return nil, err
	}
	return p.recoverXRefLine(level, xref, rest, fields[0]),
		wrapParseError(p.lineNumber, "xref contains a space: "+xref, line, ErrXRefContainsSpace)
}

// parseUnterminatedXRef parses a level-0 line whose XRef has no closing "@",
// as located by [splitUnterminatedXRef]. The identifier is not spec-conformant,
// so the line is always reported as an error: strict callers reject the file,
// lenient callers record an INVALID_XREF diagnostic.
//
// As in [parseSpacedXRef], a Line is always returned alongside the error so
// lenient callers keep the record; dropping a level-0 line would lose it and
// silently reparent its subordinate lines onto the preceding record.
//
// Only "0 @I1", with no tag to recover, keeps its pre-existing parse — the
// identifier stays the tag — and is only reported. "0 @I1 HEAD" and
// "0 @I1 TRLR" are recovered like any other tag, giving the same shape as the
// well-formed "0 @X1@ HEAD": the decoder treats a level-0 HEAD/TRLR as
// structural only when it has no XRef, so the line becomes an ordinary record
// that keeps its subordinate lines and cannot overwrite the real header (#416).
//
// The identifier is kept verbatim, so "@I1" stays "@I1" and re-encoding a line
// reproduces the input byte for byte — which also means the output still fails
// this parser's own strict mode on re-read. That holds for "0 @I1" too: it
// keeps the identifier in Tag and the remainder in Value, and the encoder
// writes a level-0 Value. Because
// gedcom.IsPointerXRef requires both delimiters, an ordinary "@I1@" pointer
// elsewhere in the file does not resolve to the recovered record: what this
// recovery buys is the diagnostic and a correctly typed record, not pointer
// resolution.
func (p *Parser) parseUnterminatedXRef(level int, line, xref, rest string) (*Line, error) {
	err := newParseError(p.lineNumber, "xref is missing its closing @: "+xref, line)

	fields := strings.Fields(rest)
	if len(fields) == 0 {
		// No tag follows ("0 @I1"), so there is no record type to recover.
		// Keep the parse this line has always had and report it.
		return p.xrefAsTagLine(level, xref, rest), err
	}
	return p.recoverXRefLine(level, xref, rest, fields[0]), err
}

// xrefAsTagLine builds the Line kept for a reported level-0 line whose
// record type is not recovered: the identifier becomes the tag and the
// remainder the value. It serves lines with no tag ("0 @I1@", "0 @I 1@",
// "0 @I1"). Keeping the line means the record
// still owns its subordinate lines; dropping it would silently reparent them
// onto the preceding record (#398).
func (p *Parser) xrefAsTagLine(level int, xref, rest string) *Line {
	return &Line{
		Level:      level,
		Tag:        xref,
		Value:      trimDelimiter(rest),
		LineNumber: p.lineNumber,
	}
}

// recoverXRefLine builds the Line for a malformed XRef identifier located by
// [splitSpacedXRef] or [splitUnterminatedXRef]. rest is the remainder of the
// line after the identifier and tag is its first field.
func (p *Parser) recoverXRefLine(level int, xref, rest, tag string) *Line {
	// rest holds only whitespace before the tag, so this finds the tag itself.
	afterTag := strings.Index(rest, tag) + len(tag)

	return &Line{
		Level:      level,
		Tag:        tag,
		Value:      trimDelimiter(rest[afterTag:]),
		XRef:       xref,
		LineNumber: p.lineNumber,
	}
}

// Parse reads a GEDCOM file from a reader and returns all parsed lines.
// Supports all line ending styles: LF (Unix), CRLF (Windows), CR (old Macintosh).
// A UTF-8 BOM at the start of r is skipped, as the record iterators do.
//
// If r fails with an error exposing ErrorLine() int, that line is reported as
// ParseError.Line in preference to the parser's own counter.
//
// A reader failure outranks any syntax error the truncated final line would
// produce; see [lineScanner.Truncated].
func (p *Parser) Parse(r io.Reader) ([]*Line, error) {
	p.Reset()

	br, _ := skipUTF8BOM(r)
	scanner := newLineScanner(br)
	var lines []*Line

	for scanner.Scan() {
		if scanner.Truncated() {
			// Not a line — the head of one the reader cut short. Drop it and
			// let the reader error below be the failure that is reported.
			break
		}
		text := scanner.Text()
		line, err := p.ParseLine(text)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, wrapParseError(readErrorLine(err, p.lineNumber), "error reading input", "", err)
	}

	return lines, nil
}

// ParseWithOptions reads a GEDCOM file with configurable error handling.
// In lenient mode, it collects parse errors and continues parsing. A UTF-8
// BOM at the start of r is skipped, as [Parser.Parse] does.
// Returns:
//   - lines: parsed lines, including any line recovered from a reported error
//     (see [Parser.ParseLine]); may be partial in lenient mode
//   - parseErrors: syntax errors encountered (only populated in lenient mode);
//     an error here does not imply its line is missing from lines
//   - fatalErr: unrecoverable errors like I/O failures
//
// If r fails with an error exposing ErrorLine() int, that line is reported as
// ParseError.Line in preference to the parser's own counter. A reader failure
// outranks the truncated final line it leaves behind: that fragment is dropped
// from lines and produces no entry in parseErrors, so no silently shortened
// value enters the partial document. See [lineScanner.Truncated].
func (p *Parser) ParseWithOptions(r io.Reader, opts *ParseOptions) (
	lines []*Line,
	parseErrors []*ParseError,
	fatalErr error,
) {
	p.Reset()

	// Handle nil options - default to strict mode
	if opts == nil {
		opts = &ParseOptions{}
	}
	// Normalize negative MaxErrors to unlimited (0)
	if opts.MaxErrors < 0 {
		opts.MaxErrors = 0
	}

	br, _ := skipUTF8BOM(r)
	scanner := newLineScanner(br)

	for scanner.Scan() {
		if scanner.Truncated() {
			// Not a line — the head of one the reader cut short. Drop it: a
			// fragment that happens to hold two fields ("1 NAME Fr") would
			// otherwise enter the document as a complete, silently shortened
			// line, and one that does not would report a syntax error the
			// input never contained.
			break
		}
		text := scanner.Text()
		line, err := p.ParseLine(text)
		if err != nil {
			if !opts.Lenient {
				// Strict mode: fail on first error
				return nil, nil, err
			}

			// Lenient mode: collect the error and continue
			parseErr := p.asParseError(err, text)

			// A recovered line (e.g. an XRef containing a space) is kept so the
			// record survives; otherwise the problematic line is skipped.
			if line != nil {
				lines = append(lines, line)
			}
			// The error that stops parsing is always recorded, even past
			// MaxErrors, so truncated lines never come back without a cause.
			if opts.TolerateOnly != nil && !errors.Is(parseErr, opts.TolerateOnly) {
				return lines, append(parseErrors, parseErr), nil
			}
			if opts.Filter != nil && !opts.Filter.KeepError(parseErr, text) {
				continue
			}
			// Only collect if under MaxErrors limit (0 = unlimited)
			if opts.MaxErrors == 0 || len(parseErrors) < opts.MaxErrors {
				parseErrors = append(parseErrors, parseErr)
			}
			continue
		}
		lines = append(lines, line)
	}

	// Scanner errors are I/O errors - always fatal
	if err := scanner.Err(); err != nil {
		fatalErr = wrapParseError(readErrorLine(err, p.lineNumber), "error reading input", "", err)
		return lines, parseErrors, fatalErr
	}

	return lines, parseErrors, nil
}

// asParseError returns err as a *ParseError, wrapping it at the current line
// with text as its context when it is not one.
func (p *Parser) asParseError(err error, text string) *ParseError {
	if pe, ok := err.(*ParseError); ok {
		return pe
	}
	return wrapParseError(p.lineNumber, err.Error(), text, err)
}

// lineScanner reads GEDCOM lines, handling all line ending styles: LF, CRLF,
// and CR (old Macintosh). It adds the one fact [bufio.Scanner] cannot report:
// whether the token it just returned actually reached a line terminator.
//
// That matters because bufio.Scanner passes atEOF to its split function
// whenever the reader has failed, not only at io.EOF (bufio/scan.go: the
// argument is `s.err != nil`). A read that fails part-way through a line
// therefore makes the scanner emit the residue it already holds as if it were
// a whole line, when it is really the head of a line whose remaining bytes
// never arrived. [lineScanner.Truncated] identifies that token so callers can
// drop it and report the reader failure instead of guessing at the fragment.
type lineScanner struct {
	*bufio.Scanner

	// unterminated records whether the most recent token was emitted by the
	// at-EOF fall-through, i.e. with no line terminator after it.
	unterminated bool

	// consumed is the number of input bytes the most recent token occupied,
	// terminator included.
	consumed int
}

// newLineScanner wraps r in a scanner that splits GEDCOM lines no longer than
// [MaxLineBytes]; a longer line fails the scan with [bufio.ErrTooLong].
//
// The limit counts content only, matching readGEDCOMLine, so split enforces it
// itself. The buffer leaves two bytes beyond it for a CRLF terminator, or for
// the byte after a CR that decides whether the CR starts a CRLF pair.
func newLineScanner(r io.Reader) *lineScanner {
	s := &lineScanner{Scanner: bufio.NewScanner(r)}
	s.Buffer(make([]byte, 0, 4096), MaxLineBytes+2)
	s.Split(s.split)
	return s
}

// Truncated reports whether the token just returned by Scan is the head of a
// line the reader failed part-way through, rather than a line.
//
// Both halves are needed. Unterminated alone is the ordinary shape of a final
// line with no trailing newline, which is valid and must be kept; a reader
// error alone still leaves every complete line the scanner already holds worth
// parsing. Only their conjunction means bytes are missing from the token. A
// token that did reach a terminator is complete even if the read that would
// have followed it failed — including the CRLF pair split across the failure
// point, where the CR terminates the line and only the LF is lost.
//
// An unterminated token is always the last one: the fall-through that produces
// it consumes all remaining data, so the next split call sees an empty buffer
// and ends the scan.
func (s *lineScanner) Truncated() bool {
	return s.unterminated && s.Err() != nil
}

// Consumed reports the number of input bytes the token just returned by Scan
// occupied, terminator included: the line's length plus 0, 1 or 2 for no
// terminator, LF or CR, or CRLF. Summed over every token it equals the number
// of bytes read, so callers can track byte offsets without guessing at line
// ending widths. It is meaningful only after Scan returned true.
func (s *lineScanner) Consumed() int {
	return s.consumed
}

// split is the [bufio.SplitFunc] backing lineScanner. It is based on
// bufio.ScanLines but adds CR-only support.
func (s *lineScanner) split(data []byte, atEOF bool) (advance int, token []byte, err error) {
	s.unterminated = false
	s.consumed = 0

	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}

	// Look for CR or LF
	for i := 0; i < len(data); i++ {
		if i > MaxLineBytes {
			// No terminator within MaxLineBytes of content.
			return 0, nil, bufio.ErrTooLong
		}
		if data[i] == '\n' {
			// Found LF - this could be standalone or part of CRLF
			s.consumed = i + 1
			return i + 1, data[0:i], nil
		}
		if data[i] == '\r' {
			// Found CR - check if followed by LF (CRLF)
			if i+1 < len(data) {
				if data[i+1] == '\n' {
					// CRLF - return line without either terminator
					s.consumed = i + 2
					return i + 2, data[0:i], nil
				}
				// CR alone - return line
				s.consumed = i + 1
				return i + 1, data[0:i], nil
			}
			// CR at end of data - need more data to determine if CRLF
			if !atEOF {
				return 0, nil, nil
			}
			// At EOF with CR - treat as line ending
			s.consumed = i + 1
			return i + 1, data[0:i], nil
		}
	}

	// If we're at EOF, return remaining data as final line. No terminator
	// followed it, so record that: if the scan ended because the reader failed
	// rather than because the input ran out, this token is a fragment.
	if atEOF {
		if len(data) > MaxLineBytes {
			return 0, nil, bufio.ErrTooLong
		}
		s.unterminated = true
		s.consumed = len(data)
		return len(data), data, nil
	}

	// Request more data
	return 0, nil, nil
}
