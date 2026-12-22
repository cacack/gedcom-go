package parser

import "io"

// LineReader reads a GEDCOM file one line at a time, leniently: a line it
// cannot parse is reported and reading goes on with the next, as
// [Parser.ParseWithOptions] does in lenient mode, but without holding the
// lines read so far. Memory stays in proportion to one line, however long the
// file. Create one with [NewLineReader]; on a zero value Next returns false
// and Err reports [ErrNoReader].
//
// It reads lines as [Parser.ParseWithOptions] does: a UTF-8 BOM at the start of
// the input is skipped; LF, CRLF and CR end a line; a line longer than
// [MaxLineBytes] fails the read with [bufio.ErrTooLong]; and the head of a line
// a failing reader cut short is dropped, so the reader's error is reported
// rather than a line the input never held. The reader should already be
// wrapped with charset.NewReader for encoding normalization.
//
//	lr := parser.NewLineReader(r)
//	for lr.Next() {
//	    if err := lr.LineErr(); err != nil {
//	        // report err; lr.Line() is nil, or the line recovered from it
//	    }
//	    if line := lr.Line(); line != nil {
//	        // use line
//	    }
//	}
//	if err := lr.Err(); err != nil {
//	    // the input could not be read to its end
//	}
type LineReader struct {
	scanner *lineScanner
	parser  *Parser
	line    *Line
	lineErr *ParseError
	text    string
	err     error
	done    bool
}

// NewLineReader returns a LineReader that reads from r.
func NewLineReader(r io.Reader) *LineReader {
	br, _ := skipUTF8BOM(r)
	return &LineReader{scanner: newLineScanner(br), parser: NewParser()}
}

// Next reads the next line of the input and reports whether there was one. It
// returns false at the end of the input and when the input cannot be read;
// [LineReader.Err] tells which. A line that failed to parse still counts: Next
// returns true and [LineReader.LineErr] reports the failure.
func (lr *LineReader) Next() bool {
	lr.line, lr.lineErr, lr.text = nil, nil, ""
	if lr.done {
		return false
	}
	if lr.scanner == nil {
		lr.done, lr.err = true, ErrNoReader
		return false
	}
	// Truncated: not a line, the head of one the reader cut short. Drop it and
	// let the reader's error be the failure that is reported.
	if !lr.scanner.Scan() || lr.scanner.Truncated() {
		lr.done = true
		if err := lr.scanner.Err(); err != nil {
			lr.err = wrapParseError(readErrorLine(err, lr.parser.lineNumber), "error reading input", "", err)
		}
		return false
	}
	lr.text = lr.scanner.Text()
	line, err := lr.parser.ParseLine(lr.text)
	lr.line = line
	if err != nil {
		lr.lineErr = lr.parser.asParseError(err, lr.text)
	}
	return true
}

// Line returns the line [LineReader.Next] just read. It is nil when the line
// could not be parsed and nothing could be recovered from it. When
// [LineReader.LineErr] is not nil, a non-nil Line is the one recovered from the
// error (see [Parser.ParseLine]), which the caller may keep.
func (lr *LineReader) Line() *Line {
	return lr.line
}

// LineErr returns the syntax error of the line [LineReader.Next] just read, or
// nil when it parsed cleanly. Its Line is the line's number in the input. It is a
// *[ParseError], and a nil error interface when there is none, so errors.Is and
// errors.As are safe on it.
func (lr *LineReader) LineErr() error {
	if lr.lineErr == nil {
		return nil
	}
	return lr.lineErr
}

// Text returns the text of the line [LineReader.Next] just read, without its
// terminator, as the parser saw it. It is valid until the next call to Next.
func (lr *LineReader) Text() string {
	return lr.text
}

// Err returns the error that stopped the reading, after [LineReader.Next]
// returned false: a failure of the underlying reader, or a line longer than
// [MaxLineBytes]. It is nil at the end of the input. A syntax error in a line
// is not one; see [LineReader.LineErr].
func (lr *LineReader) Err() error {
	return lr.err
}
