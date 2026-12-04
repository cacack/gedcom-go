package parser

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"unicode/utf8"
)

// ErrNoIndex is returned when attempting to use indexed operations without an index.
var ErrNoIndex = errors.New("no index available: call BuildIndex or LoadIndex first")

// ErrRecordNotFound is returned when a record cannot be found.
var ErrRecordNotFound = errors.New("record not found")

// ErrNotUTF8 is wrapped by the error a [LazyParser] returns for a record line
// that is not valid UTF-8: the file is in another encoding, such as ANSEL,
// UTF-16 or a code page, which LazyParser does not decode.
var ErrNotUTF8 = errors.New("line is not valid UTF-8")

// checkUTF8 returns an error wrapping ErrNotUTF8 unless text, the line
// starting at byte offset start, is valid UTF-8.
func checkUTF8(text string, start int64) error {
	if utf8.ValidString(text) {
		return nil
	}
	return fmt.Errorf("line at byte offset %d: %w; LazyParser reads UTF-8 (and ASCII) files only: decode an ANSEL, UTF-16 or code-page file with the decoder package", start, ErrNotUTF8)
}

// LazyParser provides lazy/incremental parsing of GEDCOM files.
// It combines streaming iteration with indexed random access for efficient
// partial file processing. Create one with [NewLazyParser]; one with no
// reader, such as the zero value, reports [ErrNoReader] wherever it would read.
type LazyParser struct {
	rs    io.ReadSeeker
	index *RecordIndex
}

// NewLazyParser creates a new LazyParser from an io.ReadSeeker.
// The reader must support seeking for indexed access operations and for
// [LazyParser.IterateFrom], [LazyParser.RecordsFrom] and their *All forms.
// [LazyParser.Iterate] and [LazyParser.Records] also stream from readers that
// cannot seek, such as a pipe.
//
// LazyParser reads the file's bytes directly, so it cannot sit behind
// charset.NewReader; it skips a UTF-8 BOM at offset 0 itself, and record
// offsets still count it. It reads UTF-8 only, ASCII included, and does not
// transcode: the methods that return records (FindRecord, FindRecordByType
// and every iterator) fail with an error wrapping [ErrNotUTF8] at the first
// line that is not valid UTF-8, so a file in ANSEL, UTF-16 or a code page
// fails rather than yield undecoded bytes. One of those whose lines are all
// ASCII reads as it decodes. Use the decoder package for any other encoding.
// BuildIndex records only offsets, XRefs and types and does not check.
func NewLazyParser(rs io.ReadSeeker) *LazyParser {
	return &LazyParser{
		rs: rs,
	}
}

// BuildIndex scans the entire file to build an index for O(1) record lookup.
// After calling BuildIndex, use FindRecord for efficient random access.
// The reader is rewound to the beginning after building the index.
func (p *LazyParser) BuildIndex() error {
	return p.BuildIndexContext(context.Background())
}

// BuildIndexContext is [LazyParser.BuildIndex] under a context: it checks ctx
// before each record it indexes and, once ctx is done, stops and returns ctx's
// error wrapped (errors.Is matches context.Canceled or
// context.DeadlineExceeded). A cancelled build leaves the parser's index as it
// was, and the reader where the scan stopped. A nil ctx is never cancelled.
func (p *LazyParser) BuildIndexContext(ctx context.Context) error {
	if p.rs == nil {
		return ErrNoReader
	}

	// Seek to beginning
	if _, err := p.rs.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("seeking to start: %w", err)
	}

	// Build index
	idx, err := buildIndex(ctx, p.rs)
	if err != nil {
		return err
	}

	p.index = idx

	// Rewind for subsequent operations
	if _, err := p.rs.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("rewinding after index build: %w", err)
	}

	return nil
}

// LoadIndex loads a pre-built index from the given reader.
// Using a pre-built index avoids the O(n) scan of BuildIndex.
func (p *LazyParser) LoadIndex(r io.Reader) error {
	idx, err := LoadIndex(r)
	if err != nil {
		return err
	}

	p.index = idx
	return nil
}

// SaveIndex writes the current index to the given writer.
// Returns ErrNoIndex if no index has been built or loaded.
func (p *LazyParser) SaveIndex(w io.Writer) error {
	if p.index == nil {
		return ErrNoIndex
	}

	return p.index.Save(w)
}

// HasIndex returns true if an index is available.
func (p *LazyParser) HasIndex() bool {
	return p.index != nil
}

// Index returns the current index, or nil if none is loaded.
func (p *LazyParser) Index() *RecordIndex {
	return p.index
}

// FindRecord locates and parses a specific record by XRef.
// Requires an index to be built or loaded first.
// Returns ErrNoIndex if no index is available.
// Returns ErrRecordNotFound if the XRef is not in the index.
//
// The index holds byte offsets, not line numbers, so the record's lines are
// numbered from 1 at its level-0 line: Line.LineNumber is the line's position
// in the record, not in the file as the iterators report it. The same holds
// for [LazyParser.FindRecordByType].
func (p *LazyParser) FindRecord(xref string) (*RawRecord, error) {
	if p.index == nil {
		return nil, ErrNoIndex
	}

	entry, ok := p.index.Lookup(xref)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrRecordNotFound, xref)
	}

	return p.readRecordAt(entry)
}

// FindRecordByType locates and parses a record by type (for records without XRef).
// This is useful for finding HEAD or TRLR records.
// Requires an index to be built or loaded first.
func (p *LazyParser) FindRecordByType(recordType string) (*RawRecord, error) {
	if p.index == nil {
		return nil, ErrNoIndex
	}

	entry, ok := p.index.LookupByType(recordType)
	if !ok {
		return nil, fmt.Errorf("%w: type %s", ErrRecordNotFound, recordType)
	}

	return p.readRecordAt(entry)
}

// readRecordAt seeks to the given entry and parses the record.
func (p *LazyParser) readRecordAt(entry IndexEntry) (*RawRecord, error) {
	if p.rs == nil {
		return nil, ErrNoReader
	}

	// Seek to record position
	if _, err := p.rs.Seek(entry.ByteOffset, io.SeekStart); err != nil {
		return nil, fmt.Errorf("seeking to record: %w", err)
	}

	// Read exactly the bytes for this record
	limitedReader := io.LimitReader(p.rs, entry.ByteLength)

	// Parse the record
	record := &RawRecord{
		ByteOffset: entry.ByteOffset,
		ByteLength: entry.ByteLength,
	}

	parser := NewParser()
	scanner := newLineScanner(limitedReader)
	lineStart := entry.ByteOffset

	for scanner.Scan() {
		if scanner.Truncated() {
			// Not a line — the head of one the reader cut short. Drop it and
			// let the reader error below be the failure that is reported.
			break
		}
		if err := checkUTF8(scanner.Text(), lineStart); err != nil {
			return nil, err
		}
		lineStart += int64(scanner.Consumed())
		line, err := parser.ParseLine(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("parsing line: %w", err)
		}

		if len(record.Lines) == 0 {
			record.XRef = line.XRef
			record.Type = line.Tag
		}

		record.Lines = append(record.Lines, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning record: %w", err)
	}

	return record, nil
}

// Iterate returns a RecordIterator for streaming through records.
// The iterator starts from the current position of the reader.
// For full file iteration, seek to the beginning first.
//
// Record ByteOffset values are absolute offsets in the file, measured from the
// reader's position when Iterate is called; don't move the reader (for
// example with FindRecord) before iteration finishes. If the reader cannot
// report its position, offsets are relative to where reading starts.
func (p *LazyParser) Iterate() *RecordIterator {
	if p.rs == nil {
		return &RecordIterator{err: ErrNoReader}
	}
	it := newRecordIteratorAt(p.rs, p.streamBase())
	it.utf8Only = true
	return it
}

// streamBase returns the reader's current position as the base for absolute
// offsets, or 0 when the reader cannot report it (a pipe, for example), in
// which case offsets are relative to where reading starts.
func (p *LazyParser) streamBase() int64 {
	pos, err := p.rs.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0
	}
	return pos
}

// IterateFrom seeks to the given byte offset and returns an iterator.
// This allows resuming iteration from a known position.
// Record ByteOffset values are absolute offsets in the file.
func (p *LazyParser) IterateFrom(offset int64) (*RecordIterator, error) {
	if p.rs == nil {
		return nil, ErrNoReader
	}
	pos, err := p.rs.Seek(offset, io.SeekStart)
	if err != nil {
		return nil, fmt.Errorf("seeking to offset: %w", err)
	}

	it := newRecordIteratorAt(p.rs, pos)
	it.utf8Only = true
	return it, nil
}

// IterateAll seeks to the beginning and returns an iterator for all records.
// Record ByteOffset values are absolute offsets in the file.
func (p *LazyParser) IterateAll() (*RecordIterator, error) {
	return p.IterateFrom(0)
}

// Records returns an iterator over records from the current position using
// Go 1.23 range-over-func. This is the range-over-func equivalent of [Iterate].
//
// Record ByteOffset values are absolute offsets in the file, measured from the
// reader's position when iteration starts. If the reader cannot report its
// position, offsets are relative to where reading starts.
//
// Usage:
//
//	for record, err := range lp.Records() {
//	    if err != nil {
//	        return err
//	    }
//	    // process record
//	}
func (p *LazyParser) Records() iter.Seq2[*RawRecord, error] {
	return func(yield func(*RawRecord, error) bool) {
		if p.rs == nil {
			yield(nil, ErrNoReader)
			return
		}
		recordsAt(p.rs, p.streamBase(), true)(yield)
	}
}

// RecordsFrom seeks to the given byte offset and returns an iterator over
// records using Go 1.23 range-over-func. This is the range-over-func
// equivalent of [IterateFrom]. Record ByteOffset values are absolute offsets
// in the file.
//
// If seeking fails, the error is yielded as the first iteration result.
//
// Usage:
//
//	for record, err := range lp.RecordsFrom(offset) {
//	    if err != nil {
//	        return err
//	    }
//	    // process record
//	}
func (p *LazyParser) RecordsFrom(offset int64) iter.Seq2[*RawRecord, error] {
	return func(yield func(*RawRecord, error) bool) {
		if p.rs == nil {
			yield(nil, ErrNoReader)
			return
		}
		pos, err := p.rs.Seek(offset, io.SeekStart)
		if err != nil {
			yield(nil, fmt.Errorf("seeking to offset: %w", err))
			return
		}
		recordsAt(p.rs, pos, true)(yield)
	}
}

// AllRecords seeks to the beginning and returns an iterator over all records
// using Go 1.23 range-over-func. This is the range-over-func equivalent
// of [IterateAll]. Record ByteOffset values are absolute offsets in the file.
//
// Usage:
//
//	for record, err := range lp.AllRecords() {
//	    if err != nil {
//	        return err
//	    }
//	    // process record
//	}
func (p *LazyParser) AllRecords() iter.Seq2[*RawRecord, error] {
	return p.RecordsFrom(0)
}

// XRefs returns all XRefs in the index, in sorted lexicographic order for
// reproducibility. Each returned XRef is guaranteed resolvable via
// [LazyParser.FindRecord] as long as the underlying file has not been
// modified since the index was built (or loaded via [LazyParser.LoadIndex]).
// Returns nil if no index is available.
func (p *LazyParser) XRefs() []string {
	if p.index == nil {
		return nil
	}
	return p.index.XRefs()
}

// RecordCount returns the total number of indexed records.
// Returns 0 if no index is available.
func (p *LazyParser) RecordCount() int {
	if p.index == nil {
		return 0
	}
	return p.index.Len()
}
