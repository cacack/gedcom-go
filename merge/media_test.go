package merge_test

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/merge"
)

// mediaTree holds one picture twice, as @O1@ and @O2@: @I1@ links only
// @O2@, from the record and from a citation; @I2@ links both, side by side.
const mediaTree = sourceHead + `0 @I1@ INDI
1 NAME Ada /Example/
1 OBJE @O2@
1 SOUR @S1@
2 PAGE p. 4
2 OBJE @O2@
0 @I2@ INDI
1 NAME Ben /Example/
1 OBJE @O1@
2 _PRIM Y
1 OBJE @O2@
2 _CROP top
2 _PRIM Y
1 BIRT
2 DATE 1900
2 OBJE @O2@
2 OBJE @O1@
0 @S1@ SOUR
1 TITL Register
0 @O1@ OBJE
1 FILE photos/ada.jpg
2 FORM jpg
1 NOTE Shared.
0 @O2@ OBJE
1 FILE photos/ada.jpg
2 FORM jpg
1 NOTE Shared.
1 REFN 42
0 TRLR
`

func TestMedia(t *testing.T) {
	doc := decodeZip(t, mediaTree)
	before := doc.Clone()

	out, report := mustMerge(t, merge.Media, doc, "@O1@", "@O2@")
	if !reflect.DeepEqual(doc, before) {
		t.Fatal("Media modified its input")
	}

	var buf bytes.Buffer
	if err := encoder.Encode(&buf, out); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if strings.Contains(buf.String(), "@O2@") {
		t.Errorf("merged document still names @O2@:\n%s", buf.String())
	}

	// @I1@'s two links name @O1@, and every line but those of @I2@, which
	// held both, is as it was with @O2@ read as @O1@.
	checkOnlyPointersChanged(t, doc, out, "@O1@", "@O2@", "@O1@", "@I2@")
	var repointed []string
	for _, ref := range report.Repointed {
		repointed = append(repointed, ref.XRef+" "+strings.Join(ref.Path, "."))
	}
	if want := []string{"@I1@ INDI.OBJE", "@I1@ INDI.SOUR.OBJE"}; !reflect.DeepEqual(repointed, want) {
		t.Errorf("Repointed = %q, want %q", repointed, want)
	}

	// A link to @O2@ beside one to @O1@ is folded into it, at any level,
	// whichever comes first.
	wantI2 := []string{
		"1 NAME Ben /Example/", "1 OBJE @O1@", "2 _PRIM Y", "2 _CROP top",
		"1 BIRT", "2 DATE 1900", "2 OBJE @O1@",
	}
	if got := recordLines(t, out, "@I2@"); !reflect.DeepEqual(got, wantI2) {
		t.Errorf("@I2@ lines =\n%q\nwant\n%q", got, wantI2)
	}
	wantCollapsed := []gedcom.Reference{
		{XRef: "@I2@", Path: []string{"INDI", "OBJE"}},
		{XRef: "@I2@", Path: []string{"INDI", "BIRT", "OBJE"}},
	}
	if !reflect.DeepEqual(report.Collapsed, wantCollapsed) {
		t.Errorf("Collapsed = %v, want %v", report.Collapsed, wantCollapsed)
	}
	if links := out.GetIndividual("@I2@").Media; len(links) != 1 || links[0].MediaXRef != "@O1@" {
		t.Errorf("typed @I2@ media = %+v, want one link to @O1@", links)
	}

	wantO1 := []string{"1 FILE photos/ada.jpg", "2 FORM jpg", "1 NOTE Shared.", "1 REFN 42"}
	if got := recordLines(t, out, "@O1@"); !reflect.DeepEqual(got, wantO1) {
		t.Errorf("@O1@ lines =\n%q\nwant\n%q", got, wantO1)
	}
	if got, want := firstTags(report.Moved), []string{"REFN"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Moved = %v, want %v", got, want)
	}
	if got, want := firstTags(report.Deduplicated), []string{"FILE", "NOTE"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Deduplicated = %v, want %v", got, want)
	}
	if len(report.Conflicts) != 0 {
		t.Errorf("Conflicts = %+v, want none", report.Conflicts)
	}
	checkNoNewErrors(t, doc, out)
}

// TestMedia_Files checks what becomes of drop's FILE lines and of the
// lines a media record may hold once.
func TestMedia_Files(t *testing.T) {
	const keep = `0 @O1@ OBJE
1 FILE a.jpg
2 FORM jpg
1 CHAN
2 DATE 1 JAN 2020
`
	tests := []struct {
		name      string
		drop      string
		want      []string
		moved     []string
		folded    []string
		conflicts [][2][]string
	}{
		{
			name: "different file",
			drop: "1 FILE b.jpg\n2 FORM jpg\n1 NOTE Only in drop.\n1 RIN 7\n1 CHAN\n2 DATE 2 FEB 2021\n",
			want: []string{
				"1 FILE a.jpg", "2 FORM jpg", "1 FILE b.jpg", "2 FORM jpg",
				"1 CHAN", "2 DATE 1 JAN 2020", "1 NOTE Only in drop.", "1 RIN 7",
			},
			moved: []string{"FILE", "NOTE", "RIN"},
			conflicts: [][2][]string{
				{{"1 FILE a.jpg", "2 FORM jpg"}, {"1 FILE b.jpg", "2 FORM jpg"}},
				{{"1 CHAN", "2 DATE 1 JAN 2020"}, {"1 CHAN", "2 DATE 2 FEB 2021"}},
			},
		},
		{
			name:   "same file with a title keep lacks",
			drop:   "1 FILE a.jpg\n2 FORM jpg\n2 TITL Portrait\n",
			want:   []string{"1 FILE a.jpg", "2 FORM jpg", "2 TITL Portrait", "1 CHAN", "2 DATE 1 JAN 2020"},
			folded: []string{"FILE"},
		},
		{
			name:  "same file in another form",
			drop:  "1 FILE a.jpg\n2 FORM png\n",
			want:  []string{"1 FILE a.jpg", "2 FORM jpg", "1 FILE a.jpg", "2 FORM png", "1 CHAN", "2 DATE 1 JAN 2020"},
			moved: []string{"FILE"},
			conflicts: [][2][]string{
				{{"1 FILE a.jpg", "2 FORM jpg"}, {"1 FILE a.jpg", "2 FORM png"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeZip(t, sourceHead+keep+"0 @O2@ OBJE\n"+tt.drop+"0 TRLR\n")
			out, report := mustMerge(t, merge.Media, doc, "@O1@", "@O2@")
			if got := recordLines(t, out, "@O1@"); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("@O1@ lines =\n%q\nwant\n%q", got, tt.want)
			}
			if got := firstTags(report.Moved); !reflect.DeepEqual(got, tt.moved) {
				t.Errorf("Moved = %v, want %v", got, tt.moved)
			}
			var folded []string
			for _, f := range report.Folded {
				folded = append(folded, f.Drop.Tags[0].Tag)
			}
			if !reflect.DeepEqual(folded, tt.folded) {
				t.Errorf("Folded = %v, want %v", folded, tt.folded)
			}
			var conflicts [][2][]string
			for _, c := range report.Conflicts {
				conflicts = append(conflicts, [2][]string{tagLines(c.Keep.Tags), tagLines(c.Drop.Tags)})
				if want := c.Drop.Tags[0].Tag == "FILE"; c.Carried != want {
					t.Errorf("Conflict %q Carried = %t, want %t", tagLines(c.Drop.Tags), c.Carried, want)
				}
				if !reflect.DeepEqual(c.Link, gedcom.Reference{}) {
					t.Errorf("Conflict %q Link = %+v, want zero", tagLines(c.Drop.Tags), c.Link)
				}
			}
			if !reflect.DeepEqual(conflicts, tt.conflicts) {
				t.Errorf("Conflicts = %q, want %q", conflicts, tt.conflicts)
			}
		})
	}
}

// TestMedia_FileFormWithLinesBeneath merges the records of #1011: drop's
// FILE folds into keep's when keep's FORM holds every line beneath drop's,
// and is a conflict when drop's FORM holds a line keep's holds differently.
func TestMedia_FileFormWithLinesBeneath(t *testing.T) {
	const keep = "0 @O1@ OBJE\n1 FILE photos/example.jpg\n2 FORM image/jpeg\n3 MEDI OTHER\n4 PHRASE image\n2 TITL Photo\n"
	keepLines := []string{"1 FILE photos/example.jpg", "2 FORM image/jpeg", "3 MEDI OTHER", "4 PHRASE image", "2 TITL Photo"}
	tests := []struct {
		name     string
		drop     string
		want     []string
		folded   int
		conflict bool
	}{
		{
			name:   "same form with nothing beneath",
			drop:   "1 FILE photos/example.jpg\n2 FORM image/jpeg\n",
			want:   keepLines,
			folded: 1,
		},
		{
			name:   "same form with the same lines beneath",
			drop:   "1 FILE photos/example.jpg\n2 FORM image/jpeg\n3 MEDI OTHER\n4 PHRASE image\n",
			want:   keepLines,
			folded: 1,
		},
		{
			name:     "same form with another medium",
			drop:     "1 FILE photos/example.jpg\n2 FORM image/jpeg\n3 MEDI PHOTO\n",
			want:     append(slices.Clone(keepLines), "1 FILE photos/example.jpg", "2 FORM image/jpeg", "3 MEDI PHOTO"),
			conflict: true,
		},
		{
			name:     "another form",
			drop:     "1 FILE photos/example.jpg\n2 FORM image/png\n",
			want:     append(slices.Clone(keepLines), "1 FILE photos/example.jpg", "2 FORM image/png"),
			conflict: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeZip(t, "0 HEAD\n1 GEDC\n2 VERS 7.0\n"+keep+"0 @O2@ OBJE\n"+tt.drop+
				"0 @I1@ INDI\n1 OBJE @O1@\n1 OBJE @O2@\n0 TRLR\n")
			out, report := mustMerge(t, merge.Media, doc, "@O1@", "@O2@")
			if got := recordLines(t, out, "@O1@"); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("@O1@ lines =\n%q\nwant\n%q", got, tt.want)
			}
			if len(report.Folded) != tt.folded {
				t.Errorf("Folded = %+v, want %d", report.Folded, tt.folded)
			}
			if got := len(report.Conflicts) == 1 && report.Conflicts[0].Drop.Tags[0].Tag == "FILE"; got != tt.conflict || (!tt.conflict && len(report.Conflicts) > 0) {
				t.Errorf("Conflicts = %+v, want FILE conflict %t", report.Conflicts, tt.conflict)
			}
		})
	}
}

// TestMedia_ContinuedTitle merges the records of #1034 both ways: a FILE
// whose TITL continues further, or less far, than the other's is a
// conflict whichever record is kept, and one whose TITL continues the same
// way folds.
func TestMedia_ContinuedTitle(t *testing.T) {
	const file = "1 FILE a.jpg\n2 FORM image/jpeg\n"
	tests := []struct {
		name     string
		m1, m2   string
		conflict bool
	}{
		{
			name:     "one title continued",
			m1:       file + "2 TITL Wedding\n3 CONT of Ann and Bob, 1901\n",
			m2:       file + "2 TITL Wedding\n",
			conflict: true,
		},
		{
			name:     "titles continued differently",
			m1:       file + "2 TITL Wedding\n3 CONT of Ann and Bob, 1901\n",
			m2:       file + "2 TITL Wedding\n3 CONT of Ann\n",
			conflict: true,
		},
		{
			name: "titles continued the same",
			m1:   file + "2 TITL Wedding\n3 CONT of Ann and Bob, 1901\n",
			m2:   file + "2 TITL Wedding\n3 CONT of Ann and Bob, 1901\n2 _NOTE Scanned.\n",
		},
	}
	for _, tt := range tests {
		for _, dir := range [][2]string{{"@M1@", "@M2@"}, {"@M2@", "@M1@"}} {
			t.Run(tt.name+" "+dir[0]+" kept", func(t *testing.T) {
				doc := decodeZip(t, "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @M1@ OBJE\n"+tt.m1+"0 @M2@ OBJE\n"+tt.m2+"0 TRLR\n")
				out, report := mustMerge(t, merge.Media, doc, dir[0], dir[1])
				files := 0
				for _, l := range recordLines(t, out, dir[0]) {
					if strings.HasPrefix(l, "1 FILE ") {
						files++
					}
				}
				if tt.conflict {
					if len(report.Folded) != 0 || len(report.Conflicts) != 1 || !report.Conflicts[0].Carried || files != 2 {
						t.Errorf("Folded = %d, Conflicts = %+v, FILE lines = %d; want no fold, one carried FILE conflict, 2 FILE lines",
							len(report.Folded), report.Conflicts, files)
					}
					return
				}
				if len(report.Folded) != 1 || len(report.Conflicts) != 0 || files != 1 {
					t.Errorf("Folded = %d, Conflicts = %+v, FILE lines = %d; want one fold, no conflict, 1 FILE line",
						len(report.Folded), report.Conflicts, files)
				}
			})
		}
	}
}

// TestMedia_LinkOnce checks that folding a link to drop into a link to
// keep never repeats a line the link may hold only once: one keep's link
// holds differently stays keep's and is a conflict, one it lacks is added.
func TestMedia_LinkOnce(t *testing.T) {
	doc := decodeZip(t, "0 HEAD\n1 GEDC\n2 VERS 7.0\n"+`0 @I1@ INDI
1 OBJE @O1@
2 TITL A
2 CROP
3 TOP 1
1 OBJE @O2@
2 TITL B
2 CROP
3 TOP 2
1 BIRT
2 OBJE @O1@
2 OBJE @O2@
3 TITL C
3 _PRIM Y
0 @O1@ OBJE
1 FILE a.jpg
2 FORM image/jpeg
0 @O2@ OBJE
1 FILE a.jpg
2 FORM image/jpeg
0 TRLR
`)
	out, report := mustMerge(t, merge.Media, doc, "@O1@", "@O2@")
	want := []string{
		"1 OBJE @O1@", "2 TITL A", "2 CROP", "3 TOP 1",
		"1 BIRT", "2 OBJE @O1@", "3 TITL C", "3 _PRIM Y",
	}
	if got := recordLines(t, out, "@I1@"); !reflect.DeepEqual(got, want) {
		t.Errorf("@I1@ lines =\n%q\nwant\n%q", got, want)
	}
	var conflicts [][2][]string
	for _, c := range report.Conflicts {
		conflicts = append(conflicts, [2][]string{tagLines(c.Keep.Tags), tagLines(c.Drop.Tags)})
		if c.Carried {
			t.Errorf("Conflict %q Carried = true, want false", tagLines(c.Drop.Tags))
		}
	}
	wantConflicts := [][2][]string{
		{{"2 TITL A"}, {"2 TITL B"}},
		{{"2 CROP", "3 TOP 1"}, {"2 CROP", "3 TOP 2"}},
	}
	if !reflect.DeepEqual(conflicts, wantConflicts) {
		t.Errorf("Conflicts = %q, want %q", conflicts, wantConflicts)
	}
	checkNoNewErrors(t, doc, out)
}

// TestMedia_LinkConflictReference checks that each conflict under a folded
// link names that link, when links collapse in two records.
func TestMedia_LinkConflictReference(t *testing.T) {
	doc := decodeZip(t, "0 HEAD\n1 GEDC\n2 VERS 7.0\n"+`0 @I1@ INDI
1 OBJE @O1@
2 TITL A
1 OBJE @O2@
2 TITL B
0 @I2@ INDI
1 BIRT
2 OBJE @O1@
3 CROP
4 TOP 1
2 OBJE @O2@
3 CROP
4 TOP 2
0 @O1@ OBJE
1 FILE a.jpg
2 FORM image/jpeg
0 @O2@ OBJE
1 FILE a.jpg
2 FORM image/jpeg
0 TRLR
`)
	_, report := mustMerge(t, merge.Media, doc, "@O1@", "@O2@")
	type link struct {
		Drop []string
		Link gedcom.Reference
	}
	var got []link
	for _, c := range report.Conflicts {
		got = append(got, link{tagLines(c.Drop.Tags), c.Link})
	}
	want := []link{
		{[]string{"2 TITL B"}, gedcom.Reference{XRef: "@I1@", Path: []string{"INDI", "OBJE"}}},
		{[]string{"3 CROP", "4 TOP 2"}, gedcom.Reference{XRef: "@I2@", Path: []string{"INDI", "BIRT", "OBJE"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Conflicts = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(report.Collapsed, []gedcom.Reference{want[0].Link, want[1].Link}) {
		t.Errorf("Collapsed = %+v, want the conflicts' links", report.Collapsed)
	}
	report.Collapsed[0].Path[0] = "X"
	if got := report.Conflicts[0].Link.Path[0]; got != "INDI" {
		t.Errorf("Conflict Link.Path[0] = %q after editing Collapsed, want INDI: the paths are shared", got)
	}
}

func TestMedia_Errors(t *testing.T) {
	tests := []struct {
		name       string
		keep, drop string
		unknown    bool
	}{
		{"into itself", "@O1@", "@O1@", false},
		{"missing drop", "@O1@", "@O9@", true},
		{"missing keep", "@O9@", "@O1@", true},
		{"individual as keep", "@I1@", "@O2@", false},
		{"source as drop", "@O1@", "@S1@", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeZip(t, mediaTree)
			before := doc.Clone()
			out, report, err := merge.Media(doc, tt.keep, tt.drop, merge.RecordMergeOptions{})
			if !errors.Is(err, merge.ErrInvalidMerge) {
				t.Fatalf("err = %v, want ErrInvalidMerge", err)
			}
			if got := errors.Is(err, gedcom.ErrUnknownXRef); got != tt.unknown {
				t.Errorf("errors.Is(err, ErrUnknownXRef) = %t, want %t", got, tt.unknown)
			}
			if out != nil || report != nil {
				t.Error("want nil document and report")
			}
			if !reflect.DeepEqual(doc, before) {
				t.Error("document modified")
			}
		})
	}

	if _, _, err := merge.Media(nil, "@O1@", "@O2@", merge.RecordMergeOptions{}); !errors.Is(err, merge.ErrNilDocument) {
		t.Errorf("nil doc: err = %v, want ErrNilDocument", err)
	}
}
