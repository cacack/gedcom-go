package merge_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/merge"
)

// TestIndividuals_FoldsOnceOnlyLine merges the two records of #980: one SEX F
// remains, with drop's citation under it, and the fold is reported.
func TestIndividuals_FoldsOnceOnlyLine(t *testing.T) {
	for _, vers := range []string{"5.5.1", "7.0"} {
		t.Run(vers, func(t *testing.T) {
			doc := decodeZip(t, "0 HEAD\n1 GEDC\n2 VERS "+vers+"\n0 @S1@ SOUR\n1 TITL Census\n"+
				"0 @I1@ INDI\n1 NAME Ann /Example/\n1 SEX F\n"+
				"0 @I2@ INDI\n1 NAME Ann /Exampel/\n1 SEX F\n2 SOUR @S1@\n0 TRLR\n")
			out, report := mustMerge(t, merge.Individuals, doc, "@I1@", "@I2@")

			want := []string{"1 NAME Ann /Example/", "1 NAME Ann /Exampel/", "1 SEX F", "2 SOUR @S1@"}
			if got := recordLines(t, out, "@I1@"); !reflect.DeepEqual(got, want) {
				t.Errorf("@I1@ = %q, want %q", got, want)
			}
			if len(report.Folded) != 1 {
				t.Fatalf("Folded = %+v, want one fold", report.Folded)
			}
			f := report.Folded[0]
			if want := []string{"1 SEX F", "2 SOUR @S1@"}; !reflect.DeepEqual(tagLines(f.Drop.Tags), want) || !reflect.DeepEqual(tagLines(f.Into.Tags), want) {
				t.Errorf("Folded = %q into %q, want %q into %q", tagLines(f.Drop.Tags), tagLines(f.Into.Tags), want, want)
			}
			if len(report.Moved) != 1 || report.Moved[0].Tags[0].Tag != "NAME" {
				t.Errorf("Moved = %+v, want the second NAME", report.Moved)
			}
			for _, is := range grammarErrors(out) {
				if is.Code == "CARDINALITY_EXCEEDED" {
					t.Errorf("merged record repeats a line: %s", is.Message)
				}
			}
			if got := out.GetIndividual("@I1@").Sex; got != "F" {
				t.Errorf("typed Sex = %q, want F", got)
			}
		})
	}
}

func TestIndividuals_OnceOnlyLines(t *testing.T) {
	tests := []struct {
		name                   string
		keep, drop             string
		want                   []string
		folded, moved, deduped int
	}{
		{
			name:    "identical lines deduplicated",
			keep:    "1 SEX F\n2 SOUR @S1@\n",
			drop:    "1 SEX F\n2 SOUR @S1@\n",
			want:    []string{"1 SEX F", "2 SOUR @S1@"},
			deduped: 1,
		},
		{
			name:   "lines keep holds not doubled",
			keep:   "1 SEX F\n2 SOUR @S1@\n3 PAGE 4\n",
			drop:   "1 SEX F\n2 NOTE Seen.\n2 SOUR @S1@\n3 PAGE 4\n",
			want:   []string{"1 SEX F", "2 SOUR @S1@", "3 PAGE 4", "2 NOTE Seen."},
			folded: 1,
		},
		{
			name:  "differing values added beside",
			keep:  "1 SEX F\n",
			drop:  "1 SEX M\n2 SOUR @S1@\n",
			want:  []string{"1 SEX F", "1 SEX M", "2 SOUR @S1@"},
			moved: 1,
		},
		{
			name:   "record dates equal",
			keep:   "1 CHAN\n2 DATE 1 JAN 2000\n",
			drop:   "1 CHAN\n2 DATE 1 JAN 2000\n2 NOTE Imported.\n",
			want:   []string{"1 CHAN", "2 DATE 1 JAN 2000", "2 NOTE Imported."},
			folded: 1,
		},
		{
			name:  "line under it that may occur once differs",
			keep:  "1 CHAN\n2 DATE 1 JAN 2000\n",
			drop:  "1 CHAN\n2 DATE 2 JAN 2000\n2 NOTE Imported.\n",
			want:  []string{"1 CHAN", "2 DATE 1 JAN 2000", "1 CHAN", "2 DATE 2 JAN 2000", "2 NOTE Imported."},
			moved: 1,
		},
		{
			name:   "line under it that may occur once keep holds with more beneath it",
			keep:   "1 CHAN\n2 DATE 1 JAN 2000\n3 TIME 10:00\n",
			drop:   "1 CHAN\n2 DATE 1 JAN 2000\n2 NOTE Imported.\n",
			want:   []string{"1 CHAN", "2 DATE 1 JAN 2000", "3 TIME 10:00", "2 NOTE Imported."},
			folded: 1,
		},
		{
			name:   "line under it that may occur once only drop has",
			keep:   "1 CHAN\n2 NOTE Imported.\n",
			drop:   "1 CHAN\n2 DATE 2 JAN 2000\n",
			want:   []string{"1 CHAN", "2 NOTE Imported.", "2 DATE 2 JAN 2000"},
			folded: 1,
		},
		{
			name:   "note under it with a continuation keep lacks",
			keep:   "1 SEX F\n2 NOTE Baptismal reg\n",
			drop:   "1 SEX F\n2 NOTE Baptismal reg\n3 CONC ister says female\n",
			want:   []string{"1 SEX F", "2 NOTE Baptismal reg", "2 NOTE Baptismal reg", "3 CONC ister says female"},
			folded: 1,
		},
		{
			name:   "note under it lacking a continuation keep has",
			keep:   "1 SEX F\n2 NOTE Baptismal reg\n3 CONC ister says female\n",
			drop:   "1 SEX F\n2 NOTE Baptismal reg\n",
			want:   []string{"1 SEX F", "2 NOTE Baptismal reg", "3 CONC ister says female", "2 NOTE Baptismal reg"},
			folded: 1,
		},
		{
			name:   "record change note with fewer continuations",
			keep:   "1 CHAN\n2 DATE 1 JAN 2000\n2 NOTE Imported\n3 CONT from A\n3 CONT and B\n",
			drop:   "1 CHAN\n2 DATE 1 JAN 2000\n2 NOTE Imported\n3 CONT from A\n",
			want:   []string{"1 CHAN", "2 DATE 1 JAN 2000", "2 NOTE Imported", "3 CONT from A", "3 CONT and B", "2 NOTE Imported", "3 CONT from A"},
			folded: 1,
		},
		{
			name:   "note under it with the same continued value",
			keep:   "1 SEX F\n2 NOTE Baptismal reg\n3 CONC ister says female\n",
			drop:   "1 SEX F\n2 NOTE Baptismal reg\n3 CONC ister says female\n2 SOUR @S1@\n",
			want:   []string{"1 SEX F", "2 NOTE Baptismal reg", "3 CONC ister says female", "2 SOUR @S1@"},
			folded: 1,
		},
		{
			name:  "repeatable lines added beside",
			keep:  "1 NAME Ann /Example/\n1 NOTE Seen.\n1 OBJE @O1@\n1 BIRT\n2 DATE 1900\n",
			drop:  "1 NAME Ann /Example/\n2 SOUR @S1@\n1 NOTE Seen.\n2 SOUR @S1@\n1 OBJE @O1@\n2 _PRIM Y\n1 BIRT\n2 DATE 1900\n2 SOUR @S1@\n",
			want:  []string{"1 NAME Ann /Example/", "1 NAME Ann /Example/", "2 SOUR @S1@", "1 NOTE Seen.", "1 NOTE Seen.", "2 SOUR @S1@", "1 OBJE @O1@", "1 OBJE @O1@", "2 _PRIM Y", "1 BIRT", "2 DATE 1900", "1 BIRT", "2 DATE 1900", "2 SOUR @S1@"},
			moved: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeZip(t, foldTree(tt.keep, tt.drop))
			out, report := mustMerge(t, merge.Individuals, doc, "@I1@", "@I2@")
			if got := recordLines(t, out, "@I1@"); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("@I1@ =\n%q\nwant\n%q", got, tt.want)
			}
			if len(report.Folded) != tt.folded || len(report.Moved) != tt.moved || len(report.Deduplicated) != tt.deduped {
				t.Errorf("Folded, Moved, Deduplicated = %d, %d, %d; want %d, %d, %d",
					len(report.Folded), len(report.Moved), len(report.Deduplicated), tt.folded, tt.moved, tt.deduped)
			}
		})
	}
}

// TestFamilies_FoldsOnceOnlyLine checks Families folds a HUSB naming the same
// spouse, by the same rule, and adds a differing WIFE beside keep's.
func TestFamilies_FoldsOnceOnlyLine(t *testing.T) {
	doc := decodeZip(t, "0 HEAD\n1 GEDC\n2 VERS 7.0\n"+
		"0 @I1@ INDI\n1 FAMS @F1@\n1 FAMS @F2@\n0 @I2@ INDI\n1 FAMS @F1@\n0 @I3@ INDI\n1 FAMS @F2@\n"+
		"0 @F1@ FAM\n1 HUSB @I1@\n1 WIFE @I2@\n"+
		"0 @F2@ FAM\n1 HUSB @I1@\n2 PHRASE Groom\n1 WIFE @I3@\n0 TRLR\n")
	out, report := mustMerge(t, merge.Families, doc, "@F1@", "@F2@")
	want := []string{"1 HUSB @I1@", "2 PHRASE Groom", "1 WIFE @I2@", "1 WIFE @I3@"}
	if got := recordLines(t, out, "@F1@"); !reflect.DeepEqual(got, want) {
		t.Errorf("@F1@ = %q, want %q", got, want)
	}
	if len(report.Folded) != 1 || len(report.Moved) != 1 {
		t.Errorf("Folded = %d, Moved = %d; want 1 and 1", len(report.Folded), len(report.Moved))
	}
}

// TestIndividuals_FoldOnceKeepsLayoutAndInput checks a once-only fold leaves
// the input document as it was, and every line but drop's SEX keeps its
// layout under a layout-preserving encode.
func TestIndividuals_FoldOnceKeepsLayoutAndInput(t *testing.T) {
	src := "0 HEAD\r\n1 GEDC\r\n2 VERS 5.5.1\r\n0 @S1@ SOUR\r\n1 TITL  Census\r\n" +
		"0 @I1@ INDI\r\n1 NAME Ann /Example/\r\n\r\n1 SEX F\r\n" +
		"0 @I2@ INDI\r\n1 SEX F\r\n2 SOUR @S1@\r\n3 PAGE  p. 4\r\n0 TRLR\r\n"
	doc, err := decoder.DecodeWithOptions(strings.NewReader(src), &decoder.DecodeOptions{PreserveLayout: true})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	var before bytes.Buffer
	if err := encoder.EncodeWithOptions(&before, doc, &encoder.EncodeOptions{PreserveLayout: true}); err != nil {
		t.Fatalf("encode input: %v", err)
	}
	out, report := mustMerge(t, merge.Individuals, doc, "@I1@", "@I2@")
	if len(report.Folded) != 1 {
		t.Fatalf("Folded = %+v, want one fold", report.Folded)
	}

	var input, merged bytes.Buffer
	if err := encoder.EncodeWithOptions(&input, doc, &encoder.EncodeOptions{PreserveLayout: true}); err != nil {
		t.Fatalf("encode input: %v", err)
	}
	if input.String() != before.String() || input.String() != src {
		t.Errorf("input changed:\n%q\nwas\n%q", input.String(), src)
	}
	if err := encoder.EncodeWithOptions(&merged, out, &encoder.EncodeOptions{PreserveLayout: true}); err != nil {
		t.Fatalf("encode merged: %v", err)
	}
	want := "0 HEAD\r\n1 GEDC\r\n2 VERS 5.5.1\r\n0 @S1@ SOUR\r\n1 TITL  Census\r\n" +
		"0 @I1@ INDI\r\n1 NAME Ann /Example/\r\n\r\n1 SEX F\r\n2 SOUR @S1@\r\n3 PAGE  p. 4\r\n0 TRLR\r\n"
	if merged.String() != want {
		t.Errorf("merged =\n%q\nwant\n%q", merged.String(), want)
	}
}
