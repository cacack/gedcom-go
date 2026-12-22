package parser

import (
	"errors"
	"strings"
	"testing"
)

type failAfter struct {
	data string
	done bool
}

var errLineReaderFail = errors.New("reader failed")

func (f *failAfter) Read(p []byte) (int, error) {
	if f.done {
		return 0, errLineReaderFail
	}
	f.done = true
	return copy(p, f.data), nil
}

func TestLineReader_KeepsGoingPastBadLines(t *testing.T) {
	lr := NewLineReader(strings.NewReader("0 HEAD\nnot a line\n\n0 @I1@ INDI\r\n1 NAME A\r2 GIVN A"))
	type got struct {
		num    int
		tag    string
		errMsg string
	}
	var out []got
	for lr.Next() {
		g := got{}
		if l := lr.Line(); l != nil {
			g.num, g.tag = l.LineNumber, l.Tag
		}
		if e, ok := lr.LineErr().(*ParseError); ok {
			g.num, g.errMsg = e.Line, e.Message
		}
		out = append(out, g)
	}
	if lr.Err() != nil {
		t.Fatalf("Err = %v", lr.Err())
	}
	want := []got{{1, "HEAD", ""}, {2, "", "invalid level number"}, {3, "", "empty line"}, {4, "INDI", ""}, {5, "NAME", ""}, {6, "GIVN", ""}}
	if len(out) != len(want) {
		t.Fatalf("read %d lines, want %d: %+v", len(out), len(want), out)
	}
	for i := range want {
		if out[i] != want[i] {
			t.Errorf("line %d = %+v, want %+v", i+1, out[i], want[i])
		}
	}
}

func TestLineReader_RecoveredLineHasBothLineAndError(t *testing.T) {
	lr := NewLineReader(strings.NewReader("0 @I 1@ INDI\n"))
	if !lr.Next() {
		t.Fatal("no line")
	}
	if lr.Line() == nil || lr.Line().XRef != "@I 1@" || !errors.Is(lr.LineErr(), ErrXRefContainsSpace) {
		t.Errorf("line %+v, err %v: want the recovered line with its error", lr.Line(), lr.LineErr())
	}
	if lr.Text() != "0 @I 1@ INDI" {
		t.Errorf("Text = %q", lr.Text())
	}
}

func TestLineReader_SkipsBOMAndDropsTruncatedLine(t *testing.T) {
	lr := NewLineReader(&failAfter{data: "\xEF\xBB\xBF0 HEAD\n1 NAME Fr"})
	n := 0
	for lr.Next() {
		n++
	}
	if n != 1 {
		t.Errorf("read %d lines, want 1: the cut-short line is not a line", n)
	}
	if !errors.Is(lr.Err(), errLineReaderFail) {
		t.Errorf("Err = %v, want the reader's failure", lr.Err())
	}
	if lr.Next() {
		t.Error("Next true after the end")
	}
}

func TestLineReader_LongLineEndsReading(t *testing.T) {
	lr := NewLineReader(strings.NewReader("0 HEAD\n1 NOTE " + strings.Repeat("x", MaxLineBytes+1) + "\n"))
	n := 0
	for lr.Next() {
		n++
	}
	if n != 1 || lr.Err() == nil {
		t.Errorf("read %d lines, err %v: want 1 line then an error", n, lr.Err())
	}
}

func TestLineReader_ZeroValue(t *testing.T) {
	var lr LineReader
	if lr.Next() || !errors.Is(lr.Err(), ErrNoReader) {
		t.Errorf("zero value: Err = %v, want ErrNoReader", lr.Err())
	}
}

func TestLineReader_LineErrNilIsSafeForErrorsIs(t *testing.T) {
	lr := NewLineReader(strings.NewReader("0 HEAD\n"))
	if !lr.Next() {
		t.Fatal("no line")
	}
	err := lr.LineErr()
	if err != nil {
		t.Fatalf("LineErr = %v, want a nil error", err)
	}
	if errors.Is(err, ErrXRefContainsSpace) {
		t.Error("errors.Is matched a nil error")
	}
}
