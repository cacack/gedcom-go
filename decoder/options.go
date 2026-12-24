package decoder

import (
	"context"
	"errors"

	"github.com/cacack/gedcom-go/v3/charset"
)

// ProgressCallback reports parsing progress during GEDCOM decoding.
// bytesRead is the cumulative bytes read so far.
// totalBytes is the expected total size, or -1 if unknown.
type ProgressCallback func(bytesRead, totalBytes int64)

// DecodeOptions provides configuration options for decoding GEDCOM files.
//
// The nesting ceiling is not configurable: the GEDCOM grammar's two-digit
// level field fixes it at parser.MaxNestingDepth-1 (99).
type DecodeOptions struct {
	// Context allows cancellation and timeout control. It is checked before
	// the decode starts, on every read of the input and before each record's
	// entity is built, so a cancelled or expired context stops the decode
	// within one read buffer or one record. The decode then returns the
	// context's error (match it with errors.Is against context.Canceled or
	// context.DeadlineExceeded) and no document. Nil means no cancellation.
	Context context.Context

	// StrictMode controls how parsing errors are handled. It has the same
	// meaning for [DecodeWithOptions] and [DecodeWithDiagnostics]; [Decode]
	// uses the default (false). The entry points differ only in what they
	// return: DecodeWithDiagnostics also returns the diagnostics.
	//
	// When StrictMode is true:
	//   - Parsing fails on the first syntax error that stands. It stops
	//     reading there, except that an XRef containing a space is decided
	//     only once the header is known: GEDCOM 5.5 and 5.5.1 allow one, so
	//     it is not an error in a document whose header declares either
	//     version, and the first such XRef is the error otherwise
	//   - A byte that is not valid UTF-8, in input read as UTF-8 (declared
	//     UTF-8 or ASCII, or no recognized CHAR), fails the decode: the
	//     error wraps a *charset.InvalidUTF8Error giving its line, column and
	//     value (spec-interpretation policy SI-014)
	//   - A level jump (e.g., `1 BIRT` then `4 DATE`) is kept as written and
	//     is not an error (SI-006)
	//   - A blank or whitespace-only line is an error (SI-013)
	//   - The error is returned with a nil document or result
	//   - Use for files that must be fully valid or rejected
	//
	// When StrictMode is false (default):
	//   - Parsing continues after encountering errors
	//   - Malformed lines are skipped; valid lines are preserved
	//   - Level-jump lines (e.g., `1 BIRT` then `4 DATE`) are clamped to
	//     prevLevel+1 and preserved as recovery, not skipped; a
	//     CodeBadLevelJump diagnostic is emitted (SeverityWarning) (SI-006)
	//   - An XRef containing a space (e.g. `0 @NoTe ref@ NOTE text`) in a
	//     document whose header does not declare GEDCOM 5.5 or 5.5.1, or a
	//     level-0 XRef with no closing `@` (e.g. `0 @I1 INDI`), is recovered
	//     verbatim and the record is preserved; a CodeInvalidXRef diagnostic
	//     is emitted (SeverityError, since the identifier itself is not
	//     spec-conformant). Verbatim means `@I1` is stored as `@I1`, which is
	//     not pointer-shaped, so `@I1@` references elsewhere in the file do
	//     not resolve to the recovered record. `0 @I1`, with no tag, is
	//     reported but not recovered: it keeps its pre-existing parse, with
	//     the identifier as the tag
	//   - An XRef on a level-0 HEAD or TRLR line (e.g. `0 @X1@ HEAD`, or a
	//     recovered `0 @I1 HEAD`) is not the document's header or trailer —
	//     the GEDCOM grammar gives neither tag an identifier — so the line
	//     becomes an ordinary record with Type "HEAD"/"TRLR", keeping its
	//     subordinate lines; a CodeInvalidXRef diagnostic is emitted
	//     (SeverityError), in addition to the one for a malformed identifier
	//   - A byte that is not valid UTF-8, in input read as UTF-8 (declared
	//     UTF-8 or ASCII, or no recognized CHAR), is replaced with U+FFFD and
	//     decoding continues, so a stray Windows-1252 byte costs one character
	//     rather than the rest of the file; a CodeInvalidEncoding diagnostic
	//     (SeverityError) is emitted per byte, at its line, with its column in
	//     the message, up to [MaxInvalidEncodingDiagnostics]; one further
	//     diagnostic counts the bytes past that (SI-014)
	//   - A blank or whitespace-only line is skipped; a CodeEmptyLine
	//     diagnostic (SeverityWarning, since nothing is lost) is emitted per
	//     line up to [MaxEmptyLineDiagnostics]; one further diagnostic counts
	//     the blank lines past that (SI-013)
	//   - Diagnostics are collected for all issues encountered, up to
	//     MaxDiagnostics
	//   - Use [DecodeWithDiagnostics] to access diagnostics
	//   - A partial document is returned if any valid records exist
	//
	// Lenient mode (StrictMode=false) is recommended for importing vendor
	// GEDCOMs, which often contain non-standard extensions or formatting quirks.
	StrictMode bool

	// OnProgress is called periodically during parsing to report progress.
	// If nil, no progress reporting occurs (zero overhead).
	OnProgress ProgressCallback

	// TotalSize is the expected total size of the input in bytes.
	// Set to 0 (default) if unknown; will be reported as -1 to the callback.
	TotalSize int64

	// MaxDiagnostics bounds the diagnostics a lenient decode reports, so that
	// input which is mostly malformed cannot make them, and the memory they
	// hold, grow with the file (#744). Zero means [DefaultMaxDiagnostics];
	// [UnlimitedDiagnostics] (any negative value) removes the bound.
	//
	// The first MaxDiagnostics diagnostics, in the order they are reported,
	// are kept. When any are left out, one CodeDiagnosticsTruncated
	// diagnostic is appended after them, counting those left out, so the
	// result holds at most MaxDiagnostics+1 entries. The document is the same
	// whatever the bound: it limits only what is reported. It has no effect
	// in strict mode, which reports no diagnostics.
	MaxDiagnostics int

	// ANSIEncoding is the code page a header declaring CHAR ANSI is decoded
	// as. ANSI names no code page of its own: Central European producers
	// (Geneanet, Family Historian, Brother's Keeper) write it over
	// Windows-1250 bytes, which read as Windows-1252 turn "č", "Č", "ć"
	// and "đ" into "è", "È", "æ" and "ð". Set charset.EncodingWindows1250 for
	// such files. The zero value, charset.EncodingUnknown, reads ANSI as
	// Windows-1252 and, in lenient mode, emits one CodeAmbiguousCodePage
	// warning at the first byte that would read differently as Windows-1250;
	// setting charset.EncodingLATIN1 reads it as Windows-1252 without that
	// warning. See [charset.ReaderOptions.ANSI] for the code pages accepted; any
	// other value is treated as the zero value. No
	// other CHAR value is affected.
	ANSIEncoding charset.Encoding

	// PreserveLayout records the input's physical layout in
	// [gedcom.Document].Layout: its UTF-8 byte order mark, and each line's
	// indentation, terminator and the blank or skipped lines before it. With
	// encoder.EncodeOptions.PreserveLayout, the encoder then writes every line
	// the caller did not change exactly as it was read. The zero value records
	// nothing and leaves Layout nil.
	//
	// It keeps a second copy of the decoded input and a record per line, so
	// it costs memory: decoding a 2.4 MB export took 38 MB rather than 25 MB.
	// Set it for a document that will be written back. Text is recorded as
	// decoded: for a source that is not UTF-8 it is the UTF-8 the encoder
	// writes, not the original bytes.
	PreserveLayout bool

	// MaxValues stops a decode once it has built more than this many typed
	// values, and returns an error wrapping [ErrTooManyValues] with no
	// document, in strict and lenient mode alike. Zero means no limit. A
	// negative value is treated as zero.
	//
	// It counts the typed structs built from lines: each record, event,
	// attribute, personal name, family link, source citation, association
	// and LDS ordinance. It does not count notes, media links, addresses or
	// other values inside those. A file of short lines each of which becomes
	// a typed value ("1 CHR", "1 SSN", "0 FAM") costs the most memory per
	// input byte; this bound lets an operator set the input limit for
	// ordinary files and reject hostile ones. See docs/guides/untrusted-input.md.
	//
	// The count is per call for [Decode], [DecodeWithOptions],
	// [DecodeWithDiagnostics] and [DecodeRecords], and per record for
	// [DecodeRecord] and [DecodeStream], which hold one record at a time. The
	// decode stops building as soon as it passes the limit: every loop over a
	// record's or value's child lines checks it, so one record cannot build more.
	MaxValues int
}

// DefaultMaxDiagnostics is the number of diagnostics a lenient decode reports
// when [DecodeOptions.MaxDiagnostics] is zero.
//
// Real exports can report many: testdata/edge-cases/mhftb8-export.ged, a
// 2.4 MB MyHeritage file, reports 14,597, nearly all UNKNOWN_TAG and MISPLACED_TAG
// warnings for vendor tags, so the bound is set well above that. It still caps the memory
// diagnostics hold at a few tens of megabytes whatever the input: 18 MB of
// garbage lines, which gave 1,000,000 diagnostics and about 400 MB of memory
// unbounded, decodes in about 60 MB.
const DefaultMaxDiagnostics = 100000

// UnlimitedDiagnostics removes the diagnostics bound when assigned to
// [DecodeOptions.MaxDiagnostics]. It exists because the field's zero value
// means "use DefaultMaxDiagnostics", not "no limit", so opting out has to be
// explicit. Only use it on input you control: on hostile input the
// diagnostics grow with the file.
const UnlimitedDiagnostics = -1

// diagnosticsLimit resolves MaxDiagnostics: the bound to apply, or a negative
// value for none.
func (o *DecodeOptions) diagnosticsLimit() int {
	if o.MaxDiagnostics == 0 {
		return DefaultMaxDiagnostics
	}
	return o.MaxDiagnostics
}

// DefaultOptions returns the default decoding options.
func DefaultOptions() *DecodeOptions {
	return &DecodeOptions{
		Context:    context.Background(),
		StrictMode: false,
	}
}

// ErrTooManyValues is wrapped by the error a decode returns when it builds
// more typed values than [DecodeOptions.MaxValues] allows. Match it with
// errors.Is.
var ErrTooManyValues = errors.New("too many typed values")
