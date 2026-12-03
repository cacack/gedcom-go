package decoder

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/cacack/gedcom-go/v3/charset"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/parser"
)

// ErrNotRecords is wrapped by the DecodeRecords error for input that is not
// records only: its first line is not level 0, or it holds a HEAD or TRLR
// line. The error's message gives the line.
var ErrNotRecords = errors.New("not a records-only fragment")

// DecodeRecords decodes a fragment of GEDCOM text holding only level-0
// records, with no HEAD and no TRLR, as if its lines were records of doc: the
// way to turn edited text back into records for Document.ReplaceRecord or
// Document.AddRecord. The records are not added to doc; doc is only read.
//
// The fragment is read under doc's GEDCOM version (Header.Version, or 5.5 when
// it has none) and identifier grammar (Header.DeclaredVersion), so a record
// decodes to the same Tags and Entity [Decode] gives the same lines in a whole
// file declaring that version. Its encoding is doc's (Header.DetectedEncoding)
// as a whole file's CHAR declaration would apply it, with UTF-8 winning: the
// fragment is read as UTF-8 when it is valid UTF-8 (the encoder writes UTF-8,
// so text printed from doc always is), and in doc's single-byte encoding, such
// as ANSEL, only when it is not. To choose, a fragment for a doc in such an
// encoding is read into memory first; the read stops at a line that could
// not fit [parser.MaxLineBytes] in any encoding (twice the limit in bytes),
// which is reported as [Decode] reports a line over the limit, and the
// decoded lines are held to the limit as [Decode] holds them.
//
// Diagnostics are reported as [DecodeWithDiagnostics] reports them, with line
// numbers counted from the fragment's first line, and opts means what it
// means there, except that PreserveLayout is ignored. A record redefining an
// XRef earlier in the fragment is reported and kept; one redefining an XRef
// of doc is not this function's to judge, and AddRecord rejects it.
//
// The records are new to doc: their LineNumber, and that of every tag, event
// and attribute, is 0, as for a record built in code. Fragment line numbers would otherwise name
// lines of doc's source, and an encode preserving doc's layout
// (encoder.EncodeOptions.PreserveLayout) would borrow those lines' layout
// for the new records and take it from the records that own them.
//
// An empty fragment decodes to no records. An error wrapping ErrNotRecords
// is returned when the fragment's first line is not level 0 or it holds a
// HEAD or TRLR line, and an error when doc is nil. Other errors are those of
// [DecodeWithDiagnostics]: a lenient decode interrupted by an I/O failure
// returns the records read so far with the error.
func DecodeRecords(r io.Reader, doc *gedcom.Document, opts *DecodeOptions) ([]*gedcom.Record, Diagnostics, error) {
	if doc == nil {
		return nil, nil, errors.New("decode records: target document is nil")
	}
	res, err := decode(r, opts, true, doc, checkRecordsOnly)
	if res == nil {
		return nil, nil, err
	}
	records := res.Document.Records
	for _, record := range records {
		record.LineNumber = 0
		for _, tag := range record.Tags {
			tag.LineNumber = 0
		}
		clearEntityLineNumbers(record.Entity)
	}
	return records, res.Diagnostics, err
}

// clearEntityLineNumbers sets to 0 the LineNumber of each event and
// attribute of an individual or family entity, as DecodeRecords does for
// its records' tags.
func clearEntityLineNumbers(entity any) {
	var events []*gedcom.Event
	var attributes []*gedcom.Attribute
	switch e := entity.(type) {
	case *gedcom.Individual:
		events, attributes = e.Events, e.Attributes
	case *gedcom.Family:
		events, attributes = e.Events, e.Attributes
	}
	for _, event := range events {
		event.LineNumber = 0
	}
	for _, attr := range attributes {
		attr.LineNumber = 0
	}
}

// fragmentReader returns the reader DecodeRecords and DecodeHeader read a
// fragment through, decoding it as UTF-8 when it is valid UTF-8 and in
// target's detected single-byte encoding otherwise (see DecodeRecords).
//
// Only a target with a single-byte encoding needs the whole fragment before
// choosing; any other is streamed, so the parser's line limit applies as in
// [Decode]. A buffered fragment is read through readFragment, which stops at
// a line that cannot fit that limit in any encoding.
func fragmentReader(r io.Reader, target *gedcom.Document, opts charset.ReaderOptions) (io.Reader, error) {
	var detected gedcom.Encoding
	if target.Header != nil {
		detected = target.Header.DetectedEncoding
	}
	enc := singleByteEncoding(detected)
	if enc == charset.EncodingUnknown {
		// A headerless input is read as a whole file without a CHAR line is:
		// a byte order mark, UTF-16 recognized by its first line, or else
		// UTF-8.
		reader, _ := charset.NewDetectingReader(r, opts)
		return reader, nil
	}
	data, complete, err := readFragment(r)
	if err != nil && !errors.Is(err, bufio.ErrTooLong) {
		return nil, fmt.Errorf("decode fragment: %w", err)
	}
	var src io.Reader = bytes.NewReader(data)
	if err != nil {
		// Too long a line: the lines before it are decoded and the error is
		// reported where the parser reaches it, as a *parser.ParseError
		// with its line number, as Decode reports one, so a lenient decode
		// keeps the records before it. The encoding is chosen from those
		// lines, as the overlong one cannot be decoded in any.
		data = data[:complete]
		src = io.MultiReader(bytes.NewReader(data), errReader{err: err})
	}
	if !utf8.Valid(data) {
		return charset.NewReaderWithEncoding(src, enc), nil
	}
	reader, _ := charset.NewDetectingReader(src, opts)
	return reader, nil
}

// errReader is an io.Reader that always returns err.
type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }

// maxFragmentLineBytes is the most bytes readFragment reads of one line, its
// terminator excluded: the most a line within parser.MaxLineBytes takes in
// any encoding a fragment can be read in. UTF-16 takes two bytes for each
// byte of ASCII, and may start with a two-byte byte order mark; every other
// encoding takes no more bytes than UTF-8.
const maxFragmentLineBytes = 2 * (parser.MaxLineBytes + 1)

// readFragment reads r to its end, as io.ReadAll does, but stops with
// bufio.ErrTooLong once a line runs past maxFragmentLineBytes, so an endless
// line is not read in full; it then returns the bytes read and, as complete,
// the length of the lines before the overlong one. The parser still applies
// the exact limit to the decoded lines.
func readFragment(r io.Reader) (data []byte, complete int, err error) {
	buf := make([]byte, fragmentReadBytes)
	for {
		n, err := r.Read(buf)
		if i := bytes.LastIndexAny(buf[:n], "\r\n"); i >= 0 {
			complete = len(data) + i + 1
		}
		data = append(data, buf[:n]...)
		if len(data)-complete > maxFragmentLineBytes {
			return data, complete, bufio.ErrTooLong
		}
		if err == io.EOF {
			return data, len(data), nil
		}
		if err != nil {
			return nil, 0, err
		}
	}
}

// fragmentReadBytes is the size of each read readFragment makes, and so the
// most it reads past maxFragmentLineBytes.
const fragmentReadBytes = 32 * 1024

// singleByteEncoding returns the charset encoding of a single-byte
// Header.DetectedEncoding, or EncodingUnknown for any other value. ASCII is
// not one: it is read as UTF-8 is.
func singleByteEncoding(enc gedcom.Encoding) charset.Encoding {
	switch enc {
	case gedcom.EncodingANSEL:
		return charset.EncodingANSEL
	case gedcom.EncodingLATIN1:
		return charset.EncodingLATIN1
	case gedcom.EncodingWindows1250:
		return charset.EncodingWindows1250
	case gedcom.EncodingCP437:
		return charset.EncodingCP437
	case gedcom.EncodingCP850:
		return charset.EncodingCP850
	case gedcom.EncodingMacRoman:
		return charset.EncodingMacRoman
	default:
		return charset.EncodingUnknown
	}
}

// fragmentVersions returns the version a fragment of target is read as and the
// version whose identifier grammar it follows, as decode derives them from a
// whole file's header.
func fragmentVersions(target *gedcom.Document) (textVersion, xrefVersion gedcom.Version) {
	textVersion = gedcom.Version55
	if h := target.Header; h != nil {
		if h.Version != "" {
			textVersion = h.Version
		}
		xrefVersion = h.DeclaredVersion
	}
	return textVersion, xrefVersion
}

// checkRecordsOnly returns an error wrapping ErrNotRecords when lines are not
// those of level-0 records alone: the first is not level 0, or one is a HEAD
// or TRLR. A HEAD or TRLR carrying an XRef is not the header or trailer, and
// is kept as a record as decode keeps it.
func checkRecordsOnly(lines []*parser.Line) error {
	if len(lines) > 0 && lines[0].Level != 0 {
		return fmt.Errorf("decode records: line %d is level %d: %w", lines[0].LineNumber, lines[0].Level, ErrNotRecords)
	}
	for _, line := range lines {
		if line.Level == 0 && line.XRef == "" && (line.Tag == "HEAD" || line.Tag == "TRLR") {
			return fmt.Errorf("decode records: line %d is %s: %w", line.LineNumber, line.Tag, ErrNotRecords)
		}
	}
	return nil
}
