package converter

import (
	"cmp"
	"fmt"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/scalecheck"
)

// TestConvertLinearInRecordSize guards that a conversion stays linear in the
// lines of one record (#1051): the passes that rewrite a record's lines in
// place (inline citations, inline media links and AFN to EXID on an upgrade
// to 7.0, media pointers to inline links on a downgrade to 5.5) once spliced
// the record per rewrite. Each case is one individual of about n lines,
// converted from 5.5.1 unless it names another version.
func TestConvertLinearInRecordSize(t *testing.T) {
	for _, tc := range []struct {
		name string
		// lines returns the individual's lines for k rewrites.
		lines func(k int) string
		// per is the number of lines each rewrite takes.
		per int
		// from is the version converted from, and records the document's
		// other records; to is the target, 7.0 when empty.
		from, records string
		to            gedcom.Version
	}{
		{
			name: "inline citations",
			lines: func(k int) string {
				var b strings.Builder
				for i := range k {
					fmt.Fprintf(&b, "1 SOUR Register %d\n2 TEXT Entry %d\n", i, i)
				}
				return b.String()
			},
			per: 2,
		},
		{
			name: "inline citations under one event",
			lines: func(k int) string {
				var b strings.Builder
				b.WriteString("1 BIRT\n")
				for i := range k {
					fmt.Fprintf(&b, "2 SOUR Register %d\n3 PAGE %d\n", i, i)
				}
				return b.String()
			},
			per: 2,
		},
		{
			name: "inline media links",
			lines: func(k int) string {
				var b strings.Builder
				for i := range k {
					fmt.Fprintf(&b, "1 OBJE\n2 FILE photo%d.jpg\n3 FORM jpg\n", i)
				}
				return b.String()
			},
			per: 3,
		},
		{
			name: "identifiers",
			lines: func(k int) string {
				var b strings.Builder
				for i := range k {
					fmt.Fprintf(&b, "1 AFN %d\n", i)
				}
				return b.String()
			},
			per: 1,
		},
		{
			name: "media pointers",
			lines: func(k int) string {
				var b strings.Builder
				b.WriteString("1 BIRT\n")
				for range k {
					b.WriteString("2 OBJE @O1@\n")
				}
				return b.String()
			},
			per:     1,
			from:    "7.0",
			records: "0 @O1@ OBJE\n1 FILE photo.jpg\n2 FORM image/jpeg\n",
			to:      gedcom.Version55,
		},
		{
			// The individual points to @O1@, which follows it and holds
			// the k files, each becoming an inline link (#1055).
			name: "media record files",
			lines: func(k int) string {
				var b strings.Builder
				b.WriteString("1 OBJE @O1@\n0 @O1@ OBJE\n")
				for i := range k {
					fmt.Fprintf(&b, "1 FILE photo%d.jpg\n2 FORM image/jpeg\n3 MEDI PHOTO\n2 TITL Photo %d\n", i, i)
				}
				return b.String()
			},
			per:  4,
			from: "7.0",
			to:   gedcom.Version55,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, to := cmp.Or(tc.from, "5.5.1"), cmp.Or(tc.to, gedcom.Version70)
			scalecheck.Linear(t, "Convert", 6250, 100000, func(n int) func() {
				text := "0 HEAD\n1 GEDC\n2 VERS " + from + "\n1 CHAR UTF-8\n" +
					tc.records + "0 @I1@ INDI\n" + tc.lines(n/tc.per) + "0 TRLR\n"
				doc, err := decoder.Decode(strings.NewReader(text))
				if err != nil {
					t.Fatalf("decode: %v", err)
				}
				return func() {
					if _, _, err := Convert(doc, to); err != nil {
						t.Fatalf("Convert: %v", err)
					}
				}
			})
		})
	}
}

// TestTagTrailPath pins tagTrail.path to the walk it replaces: from each
// line back to its nearest earlier line of a lower level, and on up to one
// of level 1, skipping nil lines, with levels that skip and fall back.
func TestTagTrailPath(t *testing.T) {
	levels := []int{1, 2, 3, -1, 3, 5, 4, 2, 4, 1, 3, 0, 2}
	tags := make([]*gedcom.Tag, len(levels))
	for i, l := range levels {
		if l >= 0 {
			tags[i] = &gedcom.Tag{Level: l, Tag: fmt.Sprintf("T%d", i)}
		}
	}
	walk := func(i int) []string {
		path := []string{tags[i].Tag}
		level := tags[i].Level
		for j := i - 1; j >= 0 && level > 1; j-- {
			if tags[j] != nil && tags[j].Level < level {
				path = append([]string{tags[j].Tag}, path...)
				level = tags[j].Level
			}
		}
		return path
	}
	var trail tagTrail
	for i, tag := range tags {
		if tag != nil {
			if got, want := strings.Join(trail.path(tag), " "), strings.Join(walk(i), " "); got != want {
				t.Errorf("line %d as the next line: path = %q, want %q", i, got, want)
			}
		}
		trail.add(tag)
		if tag != nil {
			if got, want := strings.Join(trail.path(tag), " "), strings.Join(walk(i), " "); got != want {
				t.Errorf("line %d as the last line: path = %q, want %q", i, got, want)
			}
		}
	}
	if len(trail.tags) != len(tags) {
		t.Errorf("trail holds %d lines, want %d", len(trail.tags), len(tags))
	}
}
