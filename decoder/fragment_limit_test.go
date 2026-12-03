package decoder

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/parser"
)

// endlessLine yields its prefix and then 'x' forever, counting the
// bytes read from it.
type endlessLine struct {
	prefix string
	read   int
}

func (e *endlessLine) Read(p []byte) (int, error) {
	n := copy(p, e.prefix)
	e.prefix = e.prefix[n:]
	for i := n; i < len(p); i++ {
		p[i] = 'x'
	}
	e.read += len(p)
	return len(p), nil
}

// TestFragment_EndlessLine pins that DecodeRecords and DecodeHeader abandon a
// line that never ends, as Decode does, rather than read it whole (#1054):
// for a UTF-8 document the fragment is streamed through the parser's line
// limit, and for a single-byte one the buffered read stops at
// maxFragmentLineBytes.
func TestFragment_EndlessLine(t *testing.T) {
	ansel, err := Decode(strings.NewReader(wholeFile("5.5", "ANSEL", "")))
	if err != nil {
		t.Fatal(err)
	}
	targets := map[string]*gedcom.Document{
		"UTF-8": gedcom.NewDocument(gedcom.Version70),
		"ANSEL": ansel,
	}
	decoders := map[string]func(io.Reader, *gedcom.Document) error{
		"DecodeRecords": func(r io.Reader, doc *gedcom.Document) error {
			_, _, err := DecodeRecords(r, doc, nil)
			return err
		},
		"DecodeHeader": func(r io.Reader, doc *gedcom.Document) error {
			_, _, err := DecodeHeader(r, doc, nil)
			return err
		},
	}
	// The most read past the limit: one read of readFragment, or one buffer
	// of the charset reader and the parser's scanner (well under 128 KiB).
	const slack = max(fragmentReadBytes, 128<<10)
	for tname, target := range targets {
		for dname, decode := range decoders {
			r := &endlessLine{prefix: "0 @N1@ NOTE "}
			err := decode(r, target)
			if !errors.Is(err, bufio.ErrTooLong) {
				t.Errorf("%s, %s: error = %v, want bufio.ErrTooLong", dname, tname, err)
			}
			if r.read > maxFragmentLineBytes+slack {
				t.Errorf("%s, %s: read %d bytes, want at most %d", dname, tname, r.read, maxFragmentLineBytes+slack)
			}
		}
	}
}

// TestFragment_LineAtLimit pins that a fragment for a single-byte document
// still takes a line of parser.MaxLineBytes, and is held to that limit after
// decoding, as Decode holds a whole file.
func TestFragment_LineAtLimit(t *testing.T) {
	ansel, err := Decode(strings.NewReader(wholeFile("5.5", "ANSEL", "")))
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "0 @N1@ NOTE "
	tests := []struct {
		name    string
		n       int
		wantErr bool
	}{
		{"at the limit", parser.MaxLineBytes - len(prefix), false},
		{"one byte over", parser.MaxLineBytes - len(prefix) + 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fragment := prefix + strings.Repeat("x", tt.n) + "\n"
			records, _, err := DecodeRecords(strings.NewReader(fragment), ansel, nil)
			if tt.wantErr {
				if !errors.Is(err, bufio.ErrTooLong) {
					t.Errorf("error = %v, want bufio.ErrTooLong", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("DecodeRecords: %v", err)
			}
			if len(records) != 1 || len(records[0].Value) != tt.n {
				t.Errorf("got %d records, want one with a %d-byte value", len(records), tt.n)
			}
		})
	}
}

// TestFragment_ReadErrorSingleByte pins that a read error while buffering a
// fragment for a single-byte document is returned.
func TestFragment_ReadErrorSingleByte(t *testing.T) {
	ansel, err := Decode(strings.NewReader(wholeFile("5.5", "ANSEL", "")))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := DecodeRecords(failingReader{}, ansel, nil); !errors.Is(err, errReadFailed) {
		t.Errorf("error = %v, want the read error", err)
	}
}

// TestFragment_ReadErrorAfterRecords pins that a streamed fragment interrupted
// by a read error returns, in lenient mode, the records read before it with
// an error wrapping the reader's, as Decode does.
func TestFragment_ReadErrorAfterRecords(t *testing.T) {
	r := io.MultiReader(strings.NewReader("0 @I1@ INDI\n1 NAME Ann /Example/\n0 @I2@ INDI\n"), failingReader{})
	records, _, err := DecodeRecords(r, gedcom.NewDocument(gedcom.Version70), nil)
	if !errors.Is(err, errReadFailed) {
		t.Errorf("error = %v, want the read error", err)
	}
	if len(records) == 0 || records[0].XRef != "@I1@" {
		t.Errorf("records = %v, want those read before the error", records)
	}
}

// TestFragment_EndlessLineAfterRecords pins that a line too long for a
// fragment of a single-byte document is reported as for a streamed one, a
// *parser.ParseError at the same line, and that a lenient decode keeps
// the records before it, as it does for a streamed fragment.
func TestFragment_EndlessLineAfterRecords(t *testing.T) {
	ansel, err := Decode(strings.NewReader(wholeFile("5.5", "ANSEL", "")))
	if err != nil {
		t.Fatal(err)
	}
	targets := map[string]*gedcom.Document{
		"UTF-8": gedcom.NewDocument(gedcom.Version70),
		"ANSEL": ansel,
	}
	lines := map[string]int{}
	for name, target := range targets {
		r := &endlessLine{prefix: "0 @I1@ INDI\n1 NAME Ann /Example/\n0 @N1@ NOTE "}
		records, _, err := DecodeRecords(r, target, nil)
		if !errors.Is(err, bufio.ErrTooLong) {
			t.Errorf("%s: error = %v, want bufio.ErrTooLong", name, err)
		}
		var pe *parser.ParseError
		if !errors.As(err, &pe) {
			t.Errorf("%s: error = %v, want a *parser.ParseError", name, err)
		} else {
			lines[name] = pe.Line
		}
		if len(records) != 1 || records[0].XRef != "@I1@" {
			t.Errorf("%s: records = %v, want the one before the long line", name, records)
		}
	}
	if lines["ANSEL"] != lines["UTF-8"] {
		t.Errorf("error line = %d for ANSEL, %d for UTF-8; want the same", lines["ANSEL"], lines["UTF-8"])
	}
}
