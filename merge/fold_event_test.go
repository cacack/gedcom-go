package merge_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/merge"
)

// twoBirthsSource holds two births of one person that differ in PLAC, in a
// layout a normalized encode would rewrite. The second repeats the first's
// DATE and its @S1@ citation, and adds a second citation, a note and a
// media link.
const twoBirthsSource = "0 HEAD\r\n" +
	"  1 GEDC\r\n" +
	"    2 VERS 5.5.1\r\n" +
	"0 @S1@ SOUR\r\n" +
	"  1 TITL Census\r\n" +
	"0 @S2@ SOUR\r\n" +
	"  1 TITL Bible\r\n" +
	"0 @O1@ OBJE\r\n" +
	"  1 FILE photo.jpg\r\n" +
	"    2 FORM jpg\r\n" +
	"0 @I1@ INDI\r\n" +
	"  1 NAME Ann /Example/\r\n" +
	"  1 BIRT\r\n" +
	"    2 DATE 1 JAN 1900\r\n" +
	"    2 PLAC Boston\r\n" +
	"    2 SOUR @S1@\r\n" +
	"  1 SEX F\r\n" +
	"  1 BIRT\r\n" +
	"    2 DATE 1 JAN 1900\r\n" +
	"    2 PLAC Salem\r\n" +
	"    2 SOUR @S1@\r\n" +
	"    2 SOUR @S2@\r\n" +
	"    2 NOTE Midwife's record\r\n" +
	"    2 OBJE @O1@\r\n" +
	"0 TRLR\r\n"

// decodeLayout decodes src keeping its layout.
func decodeLayout(t *testing.T, src string) *gedcom.Document {
	t.Helper()
	doc, err := decoder.DecodeWithOptions(strings.NewReader(src), &decoder.DecodeOptions{PreserveLayout: true})
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// encodeLayout encodes doc keeping its layout.
func encodeLayout(t *testing.T, doc *gedcom.Document) string {
	t.Helper()
	var buf bytes.Buffer
	if err := encoder.EncodeWithOptions(&buf, doc, &encoder.EncodeOptions{PreserveLayout: true}); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// TestFoldEventConflictRefused folds two births whose PLAC differs with no
// prefix: the fold is refused, naming PLAC, and the document is unchanged.
func TestFoldEventConflictRefused(t *testing.T) {
	doc := decodeLayout(t, twoBirthsSource)
	births := doc.GetRecord("@I1@").FindAll("BIRT")

	out, report, err := merge.FoldEvent(doc, "@I1@", births[0], births[1], merge.FoldEventOptions{})
	if !errors.Is(err, merge.ErrInvalidMerge) || !strings.Contains(err.Error(), "PLAC") {
		t.Fatalf("FoldEvent error = %v, want ErrInvalidMerge naming PLAC", err)
	}
	if out != nil || report != nil {
		t.Error("FoldEvent returned a document or report with its error")
	}
	if got := encodeLayout(t, doc); got != twoBirthsSource {
		t.Errorf("doc changed:\n%s", got)
	}
}

// TestFoldEventNotesConflict folds the same births with a prefix: one BIRT
// holds the kept PLAC once and a note of the dropped one, the identical DATE
// and citation are kept once and not reported, the second citation, note and
// media link move, and a layout-preserving encode changes no other line.
func TestFoldEventNotesConflict(t *testing.T) {
	doc := decodeLayout(t, twoBirthsSource)
	births := doc.GetRecord("@I1@").FindAll("BIRT")

	out, report, err := merge.FoldEvent(doc, "@I1@", births[0], births[1], merge.FoldEventOptions{NotePrefix: "Alt: "})
	if err != nil {
		t.Fatal(err)
	}
	want := "0 HEAD\r\n" +
		"  1 GEDC\r\n" +
		"    2 VERS 5.5.1\r\n" +
		"0 @S1@ SOUR\r\n" +
		"  1 TITL Census\r\n" +
		"0 @S2@ SOUR\r\n" +
		"  1 TITL Bible\r\n" +
		"0 @O1@ OBJE\r\n" +
		"  1 FILE photo.jpg\r\n" +
		"    2 FORM jpg\r\n" +
		"0 @I1@ INDI\r\n" +
		"  1 NAME Ann /Example/\r\n" +
		"  1 BIRT\r\n" +
		"    2 DATE 1 JAN 1900\r\n" +
		"    2 PLAC Boston\r\n" +
		"    2 SOUR @S1@\r\n" +
		"    2 SOUR @S2@\r\n" +
		"    2 NOTE Midwife's record\r\n" +
		"2 NOTE Alt: PLAC Salem\r\n" +
		"    2 OBJE @O1@\r\n" +
		"  1 SEX F\r\n" +
		"0 TRLR\r\n"
	if got := encodeLayout(t, out); got != want {
		t.Errorf("encoded:\n%s\nwant:\n%s", got, want)
	}
	if got := encodeLayout(t, doc); got != twoBirthsSource {
		t.Errorf("input changed:\n%s", got)
	}

	if len(report.Conflicts) != 1 {
		t.Fatalf("%d conflicts, want PLAC alone", len(report.Conflicts))
	}
	c := report.Conflicts[0]
	if c.Keep.Tags[0].Value != "Boston" || c.Drop.Tags[0].Value != "Salem" {
		t.Errorf("conflict = %s / %s, want Boston / Salem", c.Keep.Tags[0].Value, c.Drop.Tags[0].Value)
	}
	if len(report.Folded) != 1 || report.Folded[0].XRef != "@I1@" || len(report.Folded[0].Drop.Tags) != 7 {
		t.Errorf("Folded = %+v, want drop's seven lines folded in @I1@", report.Folded)
	}
	indi := out.GetIndividual("@I1@")
	if len(indi.Events) != 1 || indi.Events[0].PlaceName() != "Boston" || len(indi.Events[0].InlineNotes) != 2 {
		t.Errorf("Entity not rebuilt: %d events", len(indi.Events))
	}
}

// foldEventCase decodes src, folds the first event with tag into the second
// with opts, and returns the folded record's lines and the report.
func foldEventCase(t *testing.T, src, tag string, opts merge.FoldEventOptions) ([]string, *merge.FoldReport) {
	t.Helper()
	doc, err := decoder.Decode(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	rec := doc.Records[len(doc.Records)-1]
	events := rec.FindAll(tag)
	out, report, err := merge.FoldEvent(doc, rec.XRef, events[0], events[1], opts)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range out.GetRecord(rec.XRef).Tags {
		lines = append(lines, strings.TrimSpace(strings.Join([]string{string(rune('0' + l.Level)), l.Tag, l.Value}, " ")))
	}
	return lines, report
}

func TestFoldEventLines(t *testing.T) {
	const head = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n"
	const head70 = "0 HEAD\n1 GEDC\n2 VERS 7.0\n"
	tests := []struct {
		name      string
		src, tag  string
		prefix    string
		want      []string
		conflicts []string // the tag of each conflict's dropped line
	}{
		{
			name: "a line keep lacks moves",
			src:  head + "0 @I1@ INDI\n1 DEAT\n2 DATE 1900\n1 DEAT\n2 DATE 1900\n2 CAUS Fever\n2 AGE 40y\n0 TRLR\n",
			tag:  "DEAT",
			want: []string{"1 DEAT", "2 DATE 1900", "2 CAUS Fever", "2 AGE 40y"},
		},
		{
			name: "equal lines are neither doubled nor reported",
			src:  head + "0 @I1@ INDI\n1 DEAT\n2 DATE 1900\n2 PLAC Boston\n1 DEAT\n2 DATE 1900\n2 PLAC Boston\n0 TRLR\n",
			tag:  "DEAT",
			want: []string{"1 DEAT", "2 DATE 1900", "2 PLAC Boston"},
		},
		{
			name:      "differing event values conflict",
			src:       head + "0 @I1@ INDI\n1 EVEN Fair\n2 TYPE Show\n1 EVEN Market\n2 TYPE Show\n0 TRLR\n",
			tag:       "EVEN",
			prefix:    "Alt: ",
			want:      []string{"1 EVEN Fair", "2 TYPE Show", "2 NOTE Alt: EVEN Market"},
			conflicts: []string{"EVEN"},
		},
		{
			name:      "a multi-line value is noted with its line breaks",
			src:       head + "0 @I1@ INDI\n1 EVEN Fair\n1 EVEN Market\n2 CONT day\n0 TRLR\n",
			tag:       "EVEN",
			prefix:    "Alt: ",
			want:      []string{"1 EVEN Fair", "2 NOTE Alt: EVEN Market", "3 CONT day"},
			conflicts: []string{"EVEN"},
		},
		{
			name:      "an empty dropped value is reported and not noted",
			src:       head + "0 @I1@ INDI\n1 EVEN Fair\n2 TYPE Show\n1 EVEN\n2 TYPE Show\n0 TRLR\n",
			tag:       "EVEN",
			prefix:    "Alt: ",
			want:      []string{"1 EVEN Fair", "2 TYPE Show"},
			conflicts: []string{"EVEN"},
		},
		{
			name: "Y and an empty value are the same",
			src:  head + "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n1 BIRT Y\n2 DATE 1900\n0 TRLR\n",
			tag:  "BIRT",
			want: []string{"1 BIRT", "2 DATE 1900"},
		},
		{
			name:      "a note keep holds is not written twice",
			src:       head + "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n2 NOTE Alt: DATE 1901\n1 BIRT\n2 DATE 1901\n0 TRLR\n",
			tag:       "BIRT",
			prefix:    "Alt: ",
			want:      []string{"1 BIRT", "2 DATE 1900", "2 NOTE Alt: DATE 1901"},
			conflicts: []string{"DATE"},
		},
		{
			name:      "several conflicts are listed in drop's order",
			src:       head + "0 @F1@ FAM\n1 MARR\n2 TYPE Civil\n2 PLAC Boston\n1 MARR\n2 PLAC Salem\n2 TYPE Church\n0 TRLR\n",
			tag:       "MARR",
			prefix:    "Alt: ",
			want:      []string{"1 MARR", "2 TYPE Civil", "2 PLAC Boston", "2 NOTE Alt: PLAC Salem", "2 NOTE Alt: TYPE Church"},
			conflicts: []string{"PLAC", "TYPE"},
		},
		{
			name:      "lines beneath a conflicting line are noted at their levels",
			src:       head + "0 @I1@ INDI\n1 BIRT\n2 PLAC Salem\n1 BIRT\n2 PLAC Salem\n3 MAP\n4 LATI N42.5\n0 TRLR\n",
			tag:       "BIRT",
			prefix:    "Alt: ",
			want:      []string{"1 BIRT", "2 PLAC Salem", "2 NOTE Alt: PLAC Salem", "3 CONT 1 MAP", "3 CONT 2 LATI N42.5"},
			conflicts: []string{"PLAC"},
		},
		{
			name:      "an empty dropped line with nothing beneath is not noted",
			src:       head + "0 @I1@ INDI\n1 BIRT\n2 PLAC Salem\n1 BIRT\n2 PLAC\n0 TRLR\n",
			tag:       "BIRT",
			prefix:    "Alt: ",
			want:      []string{"1 BIRT", "2 PLAC Salem"},
			conflicts: []string{"PLAC"},
		},
		{
			name: "a line the version allows repeated moves beside keep's",
			src:  head + "0 @I1@ INDI\n1 BIRT\n2 PHON 1\n1 BIRT\n2 PHON 2\n0 TRLR\n",
			tag:  "BIRT",
			want: []string{"1 BIRT", "2 PHON 1", "2 PHON 2"},
		},
		{
			name:      "the 7.0 grammar holds SDATE to once",
			src:       head70 + "0 @I1@ INDI\n1 BIRT\n2 SDATE 1900\n1 BIRT\n2 SDATE 1901\n0 TRLR\n",
			tag:       "BIRT",
			prefix:    "Alt: ",
			want:      []string{"1 BIRT", "2 SDATE 1900", "2 NOTE Alt: SDATE 1901"},
			conflicts: []string{"SDATE"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines, report := foldEventCase(t, tt.src, tt.tag, merge.FoldEventOptions{NotePrefix: tt.prefix})
			if strings.Join(lines, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("lines:\n%s\nwant:\n%s", strings.Join(lines, "\n"), strings.Join(tt.want, "\n"))
			}
			var conflicts []string
			for _, c := range report.Conflicts {
				conflicts = append(conflicts, c.Drop.Tags[0].Tag)
			}
			if strings.Join(conflicts, ",") != strings.Join(tt.conflicts, ",") {
				t.Errorf("conflicts = %v, want %v", conflicts, tt.conflicts)
			}
		})
	}
}

// TestFoldEventConflictNames checks that a refused fold names each
// conflicting line, and the events' own values as "event value".
func TestFoldEventConflictNames(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n" +
		"0 @I1@ INDI\n1 EVEN A\n2 PLAC Boston\n1 EVEN B\n2 PLAC Salem\n0 TRLR\n"))
	if err != nil {
		t.Fatal(err)
	}
	events := doc.GetRecord("@I1@").FindAll("EVEN")
	_, _, err = merge.FoldEvent(doc, "@I1@", events[0], events[1], merge.FoldEventOptions{})
	if !errors.Is(err, merge.ErrInvalidMerge) || !strings.Contains(err.Error(), "conflict in event value, PLAC:") {
		t.Errorf("FoldEvent error = %v, want one naming the event value and PLAC", err)
	}
}

func TestFoldEventRejects(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n" +
		"0 @S1@ SOUR\n1 TITL A\n" +
		"0 @I1@ INDI\n1 NAME Ann /Example/\n1 NAME Nan /Example/\n1 BIRT\n2 DATE 1900\n1 DEAT\n2 DATE 1950\n0 @I2@ INDI\n1 BIRT\n0 TRLR\n"))
	if err != nil {
		t.Fatal(err)
	}
	rec := doc.GetRecord("@I1@")
	names, birt, deat := rec.FindAll("NAME"), rec.FindAll("BIRT")[0], rec.FindAll("DEAT")[0]
	other := doc.GetRecord("@I2@").FindAll("BIRT")[0]
	tests := []struct {
		name       string
		doc        *gedcom.Document
		xref       string
		keep, drop *gedcom.Tag
		want       error
	}{
		{"nil doc", nil, "@I1@", birt, deat, merge.ErrNilDocument},
		{"unknown xref", doc, "@X@", birt, deat, gedcom.ErrUnknownXRef},
		{"not an individual or family", doc, "@S1@", birt, deat, merge.ErrInvalidMerge},
		{"tag of another record", doc, "@I1@", birt, other, merge.ErrInvalidMerge},
		{"not level 1", doc, "@I1@", birt, rec.FindAll("BIRT", "DATE")[0], merge.ErrInvalidMerge},
		{"nil tag", doc, "@I1@", birt, nil, merge.ErrInvalidMerge},
		{"into itself", doc, "@I1@", birt, birt, merge.ErrInvalidMerge},
		{"different tags", doc, "@I1@", birt, deat, merge.ErrInvalidMerge},
		{"not an event", doc, "@I1@", names[0], names[1], merge.ErrInvalidMerge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, report, err := merge.FoldEvent(tt.doc, tt.xref, tt.keep, tt.drop, merge.FoldEventOptions{})
			if !errors.Is(err, tt.want) || out != nil || report != nil {
				t.Errorf("FoldEvent = %v, %v, %v; want an error wrapping %v", out, report, err, tt.want)
			}
		})
	}
}
