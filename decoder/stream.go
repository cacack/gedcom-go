package decoder

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"strings"

	"github.com/cacack/gedcom-go/v3/charset"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/ctxcheck"
	"github.com/cacack/gedcom-go/v3/parser"
	"github.com/cacack/gedcom-go/v3/version"
)

// StreamItem is one step of a [DecodeStream]: a record read from the file with
// the diagnostics its decoding raised.
type StreamItem struct {
	// Record is the record read, in file order, typed as [DecodeRecord] types
	// it. It is nil only on the last item, which carries the diagnostics that
	// concern the file as a whole.
	//
	// Unlike Document.Records, the stream includes the HEAD and TRLR records,
	// as [parser.Records] yields them: Type "HEAD" or "TRLR", their Tags, no
	// Entity.
	Record *gedcom.Record

	// Header is set on the item whose Record is the HEAD, and only there. It is
	// the header as [Decode] builds it: Version, DeclaredVersion, Encoding,
	// DetectedEncoding and the other typed fields. A caller that wants the file's
	// version or encoding reads it here and needs no logic of its own.
	Header *gedcom.Header

	// Diagnostics are the findings [DecodeWithDiagnostics] reports for this
	// record, with the XRef and Path it sets, and those for the lines that were
	// rejected, skipped or dropped just before it: a line that could not be
	// parsed, a level jump, a duplicate XRef, an unknown record type, an unknown
	// tag, an encoding repair, a charset mismatch. They follow the
	// [DecodeOptions.MaxDiagnostics] bound for the whole stream, not per record.
	// Empty in strict mode.
	Diagnostics Diagnostics
}

// DecodeStream decodes a GEDCOM file one record at a time, so memory stays in
// proportion to one record rather than the whole document. It reads leniently,
// as [DecodeWithDiagnostics] does: a line it cannot parse is reported as a
// diagnostic and the next line is read, where [parser.Records] stops with an
// error. The same file read either way reports the same findings.
//
// It yields a [StreamItem] per record, in file order, the HEAD first when the
// file has one. Each item holds the typed record and its diagnostics, so
// nothing needs to be assembled across items. When the file ends, one last item
// with a nil Record carries the diagnostics that belong to no record: a missing
// HEAD or TRLR, a counted summary of repeated unknown tags, and the
// [CodeDiagnosticsTruncated] notice. Its diagnostics have no XRef or Path set.
// A caller that wants the diagnostics of the file as a whole collects the
// Diagnostics of every item.
//
// The header is handled as [Decode] handles it. The encoding comes from the CHAR
// line (and a byte order mark); the item for the HEAD carries the [gedcom.Header]
// with its declared version and DetectedEncoding; and the declared version is
// applied to every later record, for the identifier grammar and for "@@"
// unescaping.
//
// A stream cannot look ahead in the file, so it differs from [Decode] where
// [Decode] does. When the header declares no recognized version, [Decode] may
// guess one from tags anywhere in the file; the stream guesses from the header's
// own tags and otherwise reads as GEDCOM 5.5, as [DecodeRecord] does. The
// records before a HEAD that is not the file's first record are read as having
// no declared version. A second HEAD is reported as DUPLICATE_HEAD and yields its
// own item with its own Header, where [Decode] merges its lines into one.
//
// Diagnostics that need the whole file are kept exactly. A DUPLICATE_XREF is
// found by holding every XRef seen so far, which costs the XRef's bytes, a line
// number and a map slot for each, so memory grows with the number of records
// by a few dozen bytes each (see docs/guides/untrusted-input.md). The caps that
// bound a lenient decode apply to the stream as a whole: [DecodeOptions.MaxDiagnostics],
// [MaxUnknownTagDiagnosticsPerTag], [MaxEmptyLineDiagnostics] and
// [MaxInvalidEncodingDiagnostics].
//
// opts is read for StrictMode, Context, MaxDiagnostics, ANSIEncoding,
// OnProgress, TotalSize and MaxValues; PreserveLayout is ignored. nil means
// [DefaultOptions]. MaxValues bounds each record, not the stream: in strict and
// lenient mode alike, a record with more typed values yields an error wrapping
// [ErrTooManyValues] with a nil item, after which the stream ends. In strict mode no diagnostics are reported, levels are kept
// as written, and the first syntax error that stands is yielded as an error with
// a nil item, after which the stream ends, as it is for a read failure, a line
// longer than [parser.MaxLineBytes] and a done context (the context's own
// error). An error that ends the stream is always the last thing yielded. In
// lenient mode only reading failures, a done context and a record over MaxValues
// end it; the records before one are yielded first.
//
//	for item, err := range decoder.DecodeStream(r, nil) {
//	    if err != nil {
//	        return err
//	    }
//	    for _, d := range item.Diagnostics {
//	        report(d)
//	    }
//	    if item.Record != nil {
//	        store(item.Record)
//	    }
//	}
//
// Breaking out of the loop stops the read.
func DecodeStream(r io.Reader, opts *DecodeOptions) iter.Seq2[*StreamItem, error] {
	return func(yield func(*StreamItem, error) bool) {
		if opts == nil {
			opts = DefaultOptions()
		}
		if err := ctxcheck.Err(opts.Context); err != nil {
			yield(nil, err)
			return
		}
		s := newRecordStream(r, opts)
		s.run(yield)
	}
}

// streamErrors is the parser.ErrorFilter of a lenient stream. It counts each
// parse error against the stream's budget as it is read, so a hostile file of
// bad lines cannot grow the errors held for a record without bound. An XRef
// with a space is kept whatever the budget, as the batch decoder keeps it: its
// line is held anyway, so these errors grow with the record, not beyond it.
type streamErrors struct{ budget *diagnosticBudget }

// KeepError implements parser.ErrorFilter.
func (f streamErrors) KeepError(pe *parser.ParseError, _ string) bool {
	if errors.Is(pe, parser.ErrXRefContainsSpace) {
		return true
	}
	return f.budget.keepParseError(pe)
}

type blockKind int

const (
	// blockPreamble is the lines before the file's first level-0 line.
	blockPreamble blockKind = iota
	// blockRecord is a level-0 line and its subordinate lines.
	blockRecord
	// blockSkipped is a level-0 line the parser rejected and the lines under it.
	blockSkipped
)

// streamBlock is the lines DecodeStream holds while it reads one record.
type streamBlock struct {
	kind  blockKind
	lines []*parser.Line // not kept for a skipped block
	errs  []blockError
	// hasHardErr is set in strict mode once errs holds an error no version excuses.
	hasHardErr bool

	// first is the line number of a skipped block's rejected level-0 line,
	// skipLast the last kept line number beneath it, and context the text of
	// the rejected line.
	first, skipLast int
	context         string

	// last is the highest line number read into the block, kept or rejected.
	last int
}

// blockError is a line error and the line the parser recovered from it, if any.
type blockError struct {
	err       *parser.ParseError
	recovered *parser.Line
}

// recordStream is the state of one DecodeStream.
type recordStream struct {
	opts    *DecodeOptions
	strict  bool
	reader  *parser.LineReader
	detect  charset.Detection
	budget  *diagnosticBudget
	emitted int

	// collector holds the entity-level state of the whole stream: the versions
	// and the per-tag tallies behind MaxUnknownTagDiagnosticsPerTag.
	collector  *diagnosticCollector
	blankLines *emptyLines
	structure  structureTracker

	// readerDiags are the findings the charset reader reported as it read,
	// not yet given to a record; invalidKept and the rest bound them as
	// invalidUTF8Diagnostics does.
	readerDiags      Diagnostics
	invalidKept      int
	invalidSuppress  int
	invalidFirstOver int

	cur *streamBlock

	// carry holds diagnostics of blocks that yield no record, for the next item.
	carry Diagnostics

	sawHead     bool
	declared    gedcom.Version
	textVersion gedcom.Version
	sawParseErr bool

	// mismatchDone is set once the charset mismatch is reported, on the first HEAD.
	mismatchDone bool

	// xrefs maps each XRef defined so far to the line that first defined it.
	xrefs map[string]int
}

func newRecordStream(r io.Reader, opts *DecodeOptions) *recordStream {
	s := &recordStream{
		opts:        opts,
		strict:      opts.StrictMode,
		budget:      newDiagnosticBudget(opts.diagnosticsLimit()),
		textVersion: gedcom.Version55,
	}
	s.blankLines = &emptyLines{next: streamErrors{budget: s.budget}}
	s.collector = &diagnosticCollector{textVersion: s.textVersion, discard: s.strict, maxValues: opts.MaxValues}
	if !s.strict {
		s.xrefs = make(map[string]int)
	}

	readerOpts := charset.ReaderOptions{ANSI: opts.ANSIEncoding}
	if !s.strict {
		readerOpts.OnInvalidUTF8 = s.onInvalidUTF8
		readerOpts.OnAmbiguousANSI = func(a *charset.AmbiguousANSI) {
			s.readerDiags = append(s.readerDiags, ambiguousANSIDiagnostic(a))
		}
	}
	var in io.Reader
	in, s.detect = charset.NewDetectingReader(r, readerOpts)
	if opts.OnProgress != nil {
		in = &progressReader{reader: in, totalSize: opts.TotalSize, callback: opts.OnProgress}
	}
	if opts.Context != nil {
		in = &contextReader{ctx: opts.Context, reader: in}
	}
	s.reader = parser.NewLineReader(in)
	return s
}

// onInvalidUTF8 is the charset reader's callback for a byte it replaced.
func (s *recordStream) onInvalidUTF8(e *charset.InvalidUTF8Error) {
	if s.invalidKept < MaxInvalidEncodingDiagnostics {
		s.invalidKept++
		s.readerDiags = append(s.readerDiags, invalidUTF8Diagnostic(e))
		return
	}
	if s.invalidSuppress == 0 {
		s.invalidFirstOver = e.Line
	}
	s.invalidSuppress++
}

// run reads the input, yielding an item for each record.
func (s *recordStream) run(yield func(*StreamItem, error) bool) {
	for s.reader.Next() {
		line, text := s.reader.Line(), s.reader.Text()
		pe, _ := s.reader.LineErr().(*parser.ParseError)
		if !s.startBlock(line, pe, text, yield) {
			return
		}
		s.addToBlock(line, pe, text)
	}

	// A done context stopped the read: report it, not the read error it caused.
	if err := ctxcheck.Err(s.opts.Context); err != nil {
		yield(nil, err)
		return
	}
	if !s.flush(yield) {
		return
	}
	if !s.finish(yield) {
		return
	}
	if err := s.reader.Err(); err != nil {
		yield(nil, err)
	}
}

// startBlock flushes the block being read and opens a new one when the line
// begins a record, or a skipped record, or when none is open. It reports false
// when the stream is to end.
func (s *recordStream) startBlock(line *parser.Line, pe *parser.ParseError, text string, yield func(*StreamItem, error) bool) bool {
	// A level-0 line begins a skipped record whether or not its error is
	// kept, as in a whole-file decode.
	droppedLevelZero := pe != nil && line == nil && isDroppedLevelZero(text)
	switch {
	case line != nil && line.Level == 0:
		if !s.flush(yield) {
			return false
		}
		s.cur = &streamBlock{kind: blockRecord}
	case droppedLevelZero:
		if !s.flush(yield) {
			return false
		}
		s.cur = &streamBlock{kind: blockSkipped, first: pe.Line, skipLast: pe.Line, context: pe.Context}
	case s.cur == nil:
		s.cur = &streamBlock{kind: blockPreamble}
	}
	return true
}

// addToBlock records the line and its error in the block being read.
func (s *recordStream) addToBlock(line *parser.Line, pe *parser.ParseError, text string) {
	if pe != nil {
		s.cur.last = max(s.cur.last, pe.Line)
		s.holdError(pe, line, text)
	}
	if line != nil {
		s.cur.last = max(s.cur.last, line.LineNumber)
		if s.cur.kind == blockSkipped {
			s.cur.skipLast = line.LineNumber
		} else {
			s.cur.lines = append(s.cur.lines, line)
		}
	}
}

// holdError keeps a rejected line's error for the block. A rejected line is
// dropped silently, beyond the first MaxEmptyLineDiagnostics blank lines,
// which are only counted. In strict mode the first error that stands ends the
// stream, so once one is held no later error is kept: only an XRef with a
// space can be excused, and that is held with its recovered line.
func (s *recordStream) holdError(pe *parser.ParseError, line *parser.Line, text string) {
	if !s.strict && !s.blankLines.KeepError(pe, text) {
		return
	}
	if s.strict {
		if s.cur.hasHardErr {
			return
		}
		s.cur.hasHardErr = !isExcusableXRefSpace(pe, line)
	}
	s.cur.errs = append(s.cur.errs, blockError{err: pe, recovered: line})
}

// isExcusableXRefSpace reports whether the error is an XRef with a space, which
// a declared version may allow.
func isExcusableXRefSpace(pe *parser.ParseError, line *parser.Line) bool {
	return errors.Is(pe, parser.ErrXRefContainsSpace) && line != nil
}

// flush decodes the block being read and yields its record. It reports false
// when the stream is to end.
//
//nolint:gocyclo // One pass over the cases a block can be
func (s *recordStream) flush(yield func(*StreamItem, error) bool) bool {
	b := s.cur
	s.cur = nil
	if b == nil {
		return true
	}
	if err := ctxcheck.Err(s.opts.Context); err != nil {
		yield(nil, err)
		return false
	}

	lines := b.lines
	isHead := b.kind == blockRecord && lines[0].Tag == "HEAD" && lines[0].XRef == ""
	if isHead && !s.sawHead {
		s.sawHead = true
		s.declared = version.DeclaredVersion(lines)
		s.textVersion = version.DetectVersion(lines)
		s.collector.version, s.collector.textVersion = s.declared, s.textVersion
	}

	errs := s.standingErrors(b)
	if s.strict {
		if len(errs) > 0 {
			yield(nil, errs[0])
			return false
		}
		return s.flushRecord(b, nil, yield)
	}
	if len(errs) > 0 {
		s.sawParseErr = true
	}

	diags := s.takeReaderDiags(b.last)
	diags = append(diags, convertParseErrors(errs)...)
	s.collector.diagnostics = nil
	if b.kind == blockSkipped {
		s.collector.addSkippedRecord(b.first, b.skipLast, b.context)
	}
	// Lines are dropped before levels are normalized, so a skipped record's
	// lines raise no level jump, as in a whole-file decode.
	normalizeLevelJumps(lines, s.collector)
	for _, line := range lines {
		diags = append(diags, s.structure.add(line)...)
	}
	return s.flushRecord(b, diags, yield)
}

// standingErrors returns the line errors of b that are errors in the file's
// version: all but an XRef with a space that the declared version allows.
func (s *recordStream) standingErrors(b *streamBlock) []*parser.ParseError {
	var errs []*parser.ParseError
	for _, be := range b.errs {
		if errors.Is(be.err, parser.ErrXRefContainsSpace) && be.recovered != nil &&
			gedcom.IsPointerXRefForVersion(be.recovered.XRef, s.declared) {
			continue
		}
		errs = append(errs, be.err)
	}
	return errs
}

// flushRecord builds the record of b, adds the diagnostics decoding it raises to
// diags, and yields the item. A block with no record gives its diagnostics to
// the next item.
func (s *recordStream) flushRecord(b *streamBlock, diags Diagnostics, yield func(*StreamItem, error) bool) bool {
	var item *StreamItem
	if b.kind == blockRecord {
		item = s.build(b.lines)
		if err := s.collector.limitErr(); err != nil {
			yield(nil, err)
			return false
		}
	}
	diags = append(diags, s.collector.diagnostics...)
	s.collector.diagnostics = nil
	if len(diags) > 0 {
		var kept []*parser.Line
		var dropped []int
		if b.kind == blockSkipped {
			dropped = []int{b.first}
		} else {
			kept = b.lines
		}
		locateDiagnostics(diags, kept, dropped)
	}
	// The stream's budget applies as diagnostics are carried, so a run of
	// skipped records holds no more than the limit.
	s.carry = append(s.carry, s.limit(diags)...)
	if item == nil {
		return true
	}
	item.Diagnostics = s.carry
	s.carry = nil
	return yield(item, nil)
}

// build decodes the lines of one record into an item, leaving its diagnostics
// in the collector. The lines' levels are already normalized.
func (s *recordStream) build(lines []*parser.Line) *StreamItem {
	c := s.collector
	c.resetCount() // MaxValues bounds each record, not the stream
	first := lines[0]
	record := recordFromLines(lines)
	item := &StreamItem{Record: record}

	if first.XRef == "" && (first.Tag == "HEAD" || first.Tag == "TRLR") {
		// Neither takes an identifier, so neither is checked or indexed, as in
		// buildRecords. The header is read as buildDocument reads it.
		if first.Tag == "HEAD" {
			doc := buildDocument(lines, s.textVersion, c)
			item.Header = doc.Header
			item.Header.DeclaredVersion = s.declared
			item.Header.DetectedEncoding = headerEncoding(s.detect.Applied)
			if s.detect.Mismatch() && !s.mismatchDone {
				s.mismatchDone = true
				c.addCharsetMismatch(lines, item.Header)
			}
		}
		return item
	}

	if first.Tag == "HEAD" || first.Tag == "TRLR" {
		c.addXRefOnStructuralLine(first)
	}
	checkRecordType(first, c)
	if first.XRef != "" && !s.strict {
		if firstLine, dup := s.xrefs[first.XRef]; dup {
			c.addDuplicateXRef(first, firstLine)
		} else {
			// Cloned: the identifier is a slice of its line, which may be long.
			s.xrefs[strings.Clone(first.XRef)] = first.LineNumber
		}
	}
	populateRecordEntity(record, c)
	return item
}

// takeReaderDiags removes and returns the reader's findings up to line upTo.
func (s *recordStream) takeReaderDiags(upTo int) Diagnostics {
	var taken Diagnostics
	rest := s.readerDiags[:0]
	for _, d := range s.readerDiags {
		if d.Line <= upTo {
			taken = append(taken, d)
		} else {
			rest = append(rest, d)
		}
	}
	s.readerDiags = rest
	return taken
}

// limit applies the stream's MaxDiagnostics bound to ds, counting what it
// leaves out.
func (s *recordStream) limit(ds Diagnostics) Diagnostics {
	if s.strict {
		return nil
	}
	var kept Diagnostics
	for _, d := range ds {
		if s.budget.keep(s.emitted, d.Severity) {
			s.emitted++
			kept = append(kept, d)
		}
	}
	return kept
}

// finish yields the last item, if any diagnostics are left: those of lines
// after the last record and those for the file as a whole.
func (s *recordStream) finish(yield func(*StreamItem, error) bool) bool {
	if s.strict {
		return true
	}
	var diags Diagnostics
	diags = append(diags, s.takeReaderDiags(int(^uint(0)>>1))...)
	// A file whose every line was rejected is reported by those lines'
	// diagnostics instead, as in a whole-file decode.
	if s.structure.lines > 0 || !s.sawParseErr {
		diags = append(diags, s.structure.finish()...)
	}
	diags = append(diags, s.collector.unknownTagSummaries()...)
	if s.invalidSuppress > 0 {
		diags = append(diags, NewParseError(s.invalidFirstOver, CodeInvalidEncoding,
			fmt.Sprintf("%d further invalid UTF-8 bytes, from this line on, replaced with U+FFFD and not reported individually", s.invalidSuppress), ""))
	}
	diags = append(diags, s.blankLines.summary()...)
	s.carry = append(s.carry, s.limit(diags)...)
	diags = s.budget.apply(s.carry)
	if len(diags) == 0 {
		return true
	}
	return yield(&StreamItem{Diagnostics: diags}, nil)
}
