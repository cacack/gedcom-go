package parser_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/parser"
)

// TestLazyParser_ReadsAsDecodeOrFails pins #1025: every record LazyParser
// reads from a testdata file, whatever its encoding, holds the text Decode
// gives it, or the read fails with ErrNotUTF8; it never returns undecoded
// bytes with a nil error. Each file that is not valid UTF-8 fails the
// whole-file iteration and FindRecord for at least one record; a UTF-16 file
// already fails BuildIndex, on its first line's level.
func TestLazyParser_ReadsAsDecodeOrFails(t *testing.T) {
	files, err := filepath.Glob("../testdata/encoding/*.ged")
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, "../testdata/gedcom-5.5/torture-test/TGC55C.ged", "../testdata/gedcom-5.5/royal92.ged")
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			wantFail := !utf8.Valid(data)

			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			lp := parser.NewLazyParser(f)

			var iterErr error
			for _, err := range lp.AllRecords() {
				if err != nil {
					iterErr = err
				}
			}
			if wantFail != errors.Is(iterErr, parser.ErrNotUTF8) {
				t.Errorf("AllRecords error = %v, want ErrNotUTF8: %v", iterErr, wantFail)
			}

			if err := lp.BuildIndex(); err != nil {
				if strings.HasPrefix(filepath.Base(path), "utf16") {
					return
				}
				t.Fatalf("BuildIndex() error = %v", err)
			}
			doc, err := decoder.Decode(strings.NewReader(string(data)))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			refused := 0
			for _, xref := range lp.XRefs() {
				raw, err := lp.FindRecord(xref)
				if errors.Is(err, parser.ErrNotUTF8) {
					refused++
					continue
				}
				if err != nil {
					t.Fatalf("FindRecord(%s) error = %v", xref, err)
				}
				rec := doc.XRefMap[xref]
				if rec == nil || len(raw.Lines)-1 != len(rec.Tags) {
					t.Fatalf("%s: lazy and Decode records differ in shape", xref)
				}
				for i, line := range raw.Lines[1:] {
					if tag := rec.Tags[i]; line.Tag != tag.Tag || line.Value != tag.Value {
						t.Errorf("%s line %d: %s %q, Decode %s %q", xref, i+1, line.Tag, line.Value, tag.Tag, tag.Value)
					}
				}
			}
			if wantFail && refused == 0 && len(lp.XRefs()) > 0 {
				t.Errorf("FindRecord refused no record of a non-UTF-8 file")
			}
		})
	}
}

// TestLazyParser_NotUTF8ErrorNamesOffset pins that the ErrNotUTF8 error from
// each kind of read gives the offending line's byte offset.
func TestLazyParser_NotUTF8ErrorNamesOffset(t *testing.T) {
	const text = "0 HEAD\n1 CHAR ANSI\n0 @I1@ INDI\n1 NAME Ren\xe9 /Smith/\n0 TRLR\n"
	const offset = "byte offset 31"
	lp := parser.NewLazyParser(strings.NewReader(text))

	it, err := lp.IterateAll()
	if err != nil {
		t.Fatal(err)
	}
	for it.Next() {
	}
	if err := it.Err(); !errors.Is(err, parser.ErrNotUTF8) || !strings.Contains(err.Error(), offset) {
		t.Errorf("IterateAll error = %v, want ErrNotUTF8 at %s", err, offset)
	}

	if err := lp.BuildIndex(); err != nil {
		t.Fatal(err)
	}
	if _, err := lp.FindRecord("@I1@"); !errors.Is(err, parser.ErrNotUTF8) || !strings.Contains(err.Error(), offset) {
		t.Errorf("FindRecord error = %v, want ErrNotUTF8 at %s", err, offset)
	}
	if _, err := lp.FindRecordByType("HEAD"); err != nil {
		t.Errorf("FindRecordByType(HEAD) error = %v, want nil: its lines are ASCII", err)
	}

	// A record whose first line is not UTF-8.
	lp = parser.NewLazyParser(strings.NewReader("0 HEAD\n0 @\xe9@ INDI\n0 TRLR\n"))
	for _, err := range lp.AllRecords() {
		if err != nil && !errors.Is(err, parser.ErrNotUTF8) {
			t.Errorf("AllRecords error = %v, want ErrNotUTF8", err)
		}
	}
}
