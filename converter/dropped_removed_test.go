package converter_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/converter"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// droppedLines renders each Dropped note as its path and the lines it
// removed, one "level tag value" each.
func droppedLines(report *gedcom.ConversionReport) []string {
	var out []string
	for _, n := range report.Dropped {
		var lines []string
		if n.Removed == nil {
			out = append(out, n.Path+": <nil>")
			continue
		}
		for _, l := range n.Removed.Lines {
			line := fmt.Sprintf("%d %s", l.Level, l.Tag)
			if l.XRef != "" {
				line = fmt.Sprintf("%d %s %s", l.Level, l.XRef, l.Tag)
			}
			if l.Value != "" {
				line += " " + l.Value
			}
			lines = append(lines, line)
		}
		out = append(out, n.Path+": "+strings.Join(lines, " / "))
	}
	return out
}

// TestDroppedNotesCarryRemovedLines pins #1043: each structure a conversion
// removes is its own Dropped note, at its full path, carrying the lines it
// removed, so a caller can show or keep what was lost.
func TestDroppedNotesCarryRemovedLines(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		target gedcom.Version
		want   []string
	}{
		{
			name: "two PHRASEs in one record are two notes",
			input: `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 BIRT
2 AGE 0y
3 PHRASE newborn
1 DEAT
2 AGE 80y
3 PHRASE about eighty
0 TRLR
`,
			target: gedcom.Version551,
			want: []string{
				"Individual @I1@ > BIRT > AGE > PHRASE: 3 PHRASE newborn",
				"Individual @I1@ > DEAT > AGE > PHRASE: 3 PHRASE about eighty",
			},
		},
		{
			name: "each NO is a note with its subordinate lines",
			input: `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NO DEAT
2 DATE FROM 1900 TO 1910
2 NOTE Checked the parish burials
1 NO BURI
0 TRLR
`,
			target: gedcom.Version551,
			want: []string{
				"Individual @I1@ > NO: 1 NO DEAT / 2 DATE FROM 1900 TO 1910 / 2 NOTE Checked the parish burials",
				"Individual @I1@ > NO: 1 NO BURI",
			},
		},
		{
			name: "a version-foreign structure keeps its citation",
			input: `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 DEAT Y
2 SDATE 1 JAN 1900
3 TIME 12:00
0 TRLR
`,
			target: gedcom.Version551,
			want: []string{
				"Individual @I1@ > DEAT > SDATE: 2 SDATE 1 JAN 1900 / 3 TIME 12:00",
			},
		},
		{
			name: "each @VOID@ pointer is a note at its own path",
			input: `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 FAMC @VOID@
2 PHRASE adopted
1 BIRT
2 SOUR @VOID@
3 PAGE p. 4
1 DEAT
2 SOUR @VOID@
0 TRLR
`,
			target: gedcom.Version551,
			want: []string{
				"Individual @I1@ > FAMC: 1 FAMC @VOID@ / 2 PHRASE adopted",
				"Individual @I1@ > BIRT > SOUR: 2 SOUR @VOID@ / 3 PAGE p. 4",
				"Individual @I1@ > DEAT > SOUR: 2 SOUR @VOID@",
			},
		},
		{
			name: "shared note MIME and LANG",
			input: `0 HEAD
1 GEDC
2 VERS 7.0
0 @N1@ SNOTE Hello
1 MIME text/plain
1 LANG en
0 TRLR
`,
			target: gedcom.Version551,
			want: []string{
				"SNOTE @N1@ > MIME: 1 MIME text/plain",
				"SNOTE @N1@ > LANG: 1 LANG en",
			},
		},
		{
			name: "a submission record and its header pointer",
			input: `0 HEAD
1 GEDC
2 VERS 5.5.1
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
1 SUBN @SN1@
0 @SN1@ SUBN
1 FAMF Smith family
0 TRLR
`,
			target: gedcom.Version70,
			want: []string{
				"Submission @SN1@: 0 @SN1@ SUBN / 1 FAMF Smith family",
				"Header > SUBN: 1 SUBN @SN1@",
			},
		},
		{
			name: "a name variation removed on a conversion to 5.5",
			input: `0 HEAD
1 GEDC
2 VERS 5.5.1
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
0 @I1@ INDI
1 NAME Wang /Xiaoming/
2 ROMN Wang /Xiaoming/
3 TYPE pinyin
0 TRLR
`,
			target: gedcom.Version55,
			want: []string{
				"Individual @I1@ > NAME > ROMN: 2 ROMN Wang /Xiaoming/ / 3 TYPE pinyin",
			},
		},
		{
			name: "name variations under a NAME and a PLAC are at their own paths",
			input: `0 HEAD
1 GEDC
2 VERS 5.5.1
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
0 @I1@ INDI
1 NAME Wang /Xiaoming/
2 ROMN Wang /Xiaoming/
3 TYPE pinyin
1 BIRT
2 PLAC Beijing
3 ROMN Beijing
4 TYPE pinyin
0 TRLR
`,
			target: gedcom.Version55,
			want: []string{
				"Individual @I1@ > NAME > ROMN: 2 ROMN Wang /Xiaoming/ / 3 TYPE pinyin",
				"Individual @I1@ > BIRT > PLAC > ROMN: 3 ROMN Beijing / 4 TYPE pinyin",
			},
		},
		{
			name: "kept 5.5.1 tags on a conversion to 5.5, in tag then record order",
			input: `0 HEAD
1 GEDC
2 VERS 5.5.1
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
0 @I1@ INDI
1 WWW https://example.com
0 @I2@ INDI
1 EMAIL a@example.com
1 EMAIL b@example.com
0 TRLR
`,
			target: gedcom.Version55,
			want: []string{
				"Individual @I2@ > EMAIL: <nil>",
				"Individual @I1@ > WWW: <nil>",
			},
		},
		{
			name: "the header SCHMA removed on a downgrade from 7.0",
			input: `0 HEAD
1 GEDC
2 VERS 7.0
1 SCHMA
2 TAG _SKYPEID http://xmlns.com/foaf/0.1/skypeID
0 @I1@ INDI
1 NAME John /Doe/
0 TRLR
`,
			target: gedcom.Version551,
			want: []string{
				"Header > SCHMA: 1 SCHMA / 2 TAG _SKYPEID http://xmlns.com/foaf/0.1/skypeID",
			},
		},
		{
			name: "a name variation's NOTE removed on a conversion to 7.0",
			input: `0 HEAD
1 GEDC
2 VERS 5.5.1
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
0 @I1@ INDI
1 NAME Wang /Xiaoming/
2 ROMN Wang /Xiaoming/
3 TYPE pinyin
3 NOTE From the census
0 TRLR
`,
			target: gedcom.Version70,
			want: []string{
				"Individual @I1@ > NAME > ROMN > NOTE: 3 NOTE From the census",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, report, err := converter.Convert(decodeString(t, tt.input), tt.target)
			if err != nil {
				t.Fatalf("Convert: %v", err)
			}
			got := droppedLines(report)
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("Dropped notes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

// TestDroppedNotesMatchRemovedStructures_Maximal70 pins #1043 on the
// specification's maximal file: downgraded, each Dropped note carries the
// lines of exactly one removed structure, no line is in two notes, and none
// is left in the converted document.
func TestDroppedNotesMatchRemovedStructures_Maximal70(t *testing.T) {
	data, err := os.ReadFile("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatalf("read maximal70.ged: %v", err)
	}
	for _, tt := range []struct {
		target gedcom.Version
		want   int // -1 checks only the invariants below
	}{
		// A regression pin on maximal70.ged: 96 notes before #1043, which
		// folded the repeats of a tag in a record into one note and did not
		// report the header SCHMA.
		{gedcom.Version551, 149},
		{gedcom.Version55, -1},
	} {
		t.Run(tt.target.String(), func(t *testing.T) {
			converted, report, err := converter.Convert(decodeString(t, string(data)), tt.target)
			if err != nil {
				t.Fatalf("Convert: %v", err)
			}
			if tt.want >= 0 && len(report.Dropped) != tt.want {
				t.Errorf("len(Dropped) = %d, want %d:\n%s", len(report.Dropped), tt.want, strings.Join(droppedLines(report), "\n"))
			}

			kept := map[*gedcom.Tag]bool{}
			if converted.Header != nil {
				for _, tag := range converted.Header.Tags {
					kept[tag] = true
				}
			}
			for _, r := range converted.Records {
				for _, tag := range r.Tags {
					kept[tag] = true
				}
			}
			seen := map[*gedcom.Tag]string{}
			for _, n := range report.Dropped {
				if n.Removed == nil || len(n.Removed.Lines) == 0 {
					t.Errorf("%s: no Removed lines", n.Path)
					continue
				}
				head := n.Removed.Lines[0]
				if !strings.HasSuffix(n.Path, " "+head.Tag) {
					t.Errorf("%s: Removed starts with %s", n.Path, head.Tag)
				}
				for _, l := range n.Removed.Lines {
					if l == nil {
						t.Errorf("%s: nil Removed line", n.Path)
						continue
					}
					if l != head && l.Level <= head.Level {
						t.Errorf("%s: line %d %s is not beneath %d %s", n.Path, l.Level, l.Tag, head.Level, head.Tag)
					}
					if kept[l] {
						t.Errorf("%s: removed line %d %s is still in the document", n.Path, l.Level, l.Tag)
					}
					if other, ok := seen[l]; ok {
						t.Errorf("line %d %s is in both %s and %s", l.Level, l.Tag, other, n.Path)
					}
					seen[l] = n.Path
				}
			}
		})
	}
}
