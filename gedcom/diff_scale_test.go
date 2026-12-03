package gedcom_test

import (
	"fmt"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/scalecheck"
)

// TestDiff_LinearInScale guards that Diff stays linear in each dimension an
// untrusted document can grow (#1052). Each case builds two documents of
// size n that differ in a known way and checks the diff found it.
func TestDiff_LinearInScale(t *testing.T) {
	tests := []struct {
		name string
		// docs returns the old and new documents of size n.
		docs func(n int) (oldDoc, newDoc *gedcom.Document)
		// check verifies the diff of the documents of size n.
		check func(t *testing.T, n int, d *gedcom.DocumentDiff)
	}{
		{
			// Records sharing a type and XRef (here none) are matched by
			// occurrence; finding each one's occurrence once took a probe
			// per earlier record.
			name: "records sharing a key",
			docs: func(n int) (oldDoc, newDoc *gedcom.Document) {
				oldDoc, newDoc = &gedcom.Document{}, &gedcom.Document{}
				for i := range n {
					oldDoc.Records = append(oldDoc.Records, &gedcom.Record{Type: gedcom.RecordTypeNote, Value: fmt.Sprint("old ", i)})
					newDoc.Records = append(newDoc.Records, &gedcom.Record{Type: gedcom.RecordTypeNote, Value: fmt.Sprint("new ", i)})
				}
				return oldDoc, newDoc
			},
			check: func(t *testing.T, n int, d *gedcom.DocumentDiff) {
				if len(d.Modified) != n || len(d.Added) != 0 || len(d.Removed) != 0 {
					t.Fatalf("got %d modified, %d added, %d removed; want %d, 0, 0", len(d.Modified), len(d.Added), len(d.Removed), n)
				}
				if last := d.Modified[n-1]; last.Old.Value != fmt.Sprint("old ", n-1) || last.New.Value != fmt.Sprint("new ", n-1) {
					t.Fatalf("last pair = %q, %q", last.Old.Value, last.New.Value)
				}
			},
		},
		{
			// A value continued over a long CONT/CONC chain was joined by
			// repeated concatenation.
			name: "continuation chain",
			docs: func(n int) (oldDoc, newDoc *gedcom.Document) {
				chain := func(last string) *gedcom.Document {
					tags := make([]*gedcom.Tag, 0, n)
					for i := range n - 1 {
						tag := "CONT"
						if i%2 == 1 {
							tag = "CONC"
						}
						tags = append(tags, &gedcom.Tag{Level: 1, Tag: tag, Value: "text"})
					}
					tags = append(tags, &gedcom.Tag{Level: 1, Tag: "CONT", Value: last})
					return &gedcom.Document{Records: []*gedcom.Record{{XRef: "@N1@", Type: gedcom.RecordTypeNote, Value: "start", Tags: tags}}}
				}
				return chain("old"), chain("new")
			},
			check: func(t *testing.T, n int, d *gedcom.DocumentDiff) {
				if len(d.Modified) != 1 || len(d.Modified[0].Changes) != 1 {
					t.Fatalf("got %+v, want one record with one change", d)
				}
				if c := d.Modified[0].Changes[0]; len(c.Removed) != n+1 || len(c.Added) != n+1 {
					t.Fatalf("change has %d removed and %d added lines, want %d each", len(c.Removed), len(c.Added), n+1)
				}
			},
		},
		{
			// Substructures were grouped by tag with a scan of every child
			// per distinct tag.
			name: "distinct substructure tags",
			docs: func(n int) (oldDoc, newDoc *gedcom.Document) {
				record := func(last string) *gedcom.Document {
					tags := make([]*gedcom.Tag, 0, n)
					for i := range n {
						value := "same"
						if i == n-1 {
							value = last
						}
						tags = append(tags, &gedcom.Tag{Level: 1, Tag: fmt.Sprintf("_T%d", i), Value: value})
					}
					return &gedcom.Document{Records: []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Tags: tags}}}
				}
				return record("old"), record("new")
			},
			check: func(t *testing.T, n int, d *gedcom.DocumentDiff) {
				if len(d.Modified) != 1 || len(d.Modified[0].Changes) != 1 {
					t.Fatalf("got %+v, want one record with one change", d)
				}
				if got, want := renderChange(d.Modified[0].Changes[0]), fmt.Sprintf(": -1 _T%d old | +1 _T%d new", n-1, n-1); got != want {
					t.Fatalf("change = %q, want %q", got, want)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scalecheck.Linear(t, "Diff", 6250, 100000, func(n int) func() {
				oldDoc, newDoc := tt.docs(n)
				return func() { tt.check(t, n, gedcom.Diff(oldDoc, newDoc, nil)) }
			})
		})
	}
}
