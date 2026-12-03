package merge_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestZip_TestdataFiles pins the zip guarantee on every testdata file that
// decodes and cuts: the bounded subsets of two sets of its individuals that
// together hold everyone zip, in both orders and without a conflict, into
// the bounded subset of everyone. A record the cuts dropped a pointer from
// that is not Restorable may lose that line, so it is left out of the
// comparison.
func TestZip_TestdataFiles(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping corpus walk in -short mode")
	}
	const maxSize = 2 << 20
	var files []string
	err := filepath.Walk("../testdata", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".ged") && info.Size() <= maxSize &&
			!strings.Contains(filepath.ToSlash(path), "/malformed/") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking testdata: %v", err)
	}

	zipped := 0
	for _, path := range files {
		f, err := os.Open(path) // #nosec G304 -- path comes from walking the repo's own testdata
		if err != nil {
			t.Fatalf("open %s: %v", path, err)
		}
		doc, err := decoder.Decode(f)
		_ = f.Close()
		if err != nil {
			continue // a fixture the decoder rejects exercises it, not this
		}
		people := individualXRefs(doc)
		whole, _, err := doc.BoundedSubset(people)
		if len(people) < 2 || err != nil {
			continue // nothing to split, or a dangling pointer the cut rejects
		}
		zipped++
		t.Run(strings.TrimPrefix(filepath.ToSlash(path), "../testdata/"), func(t *testing.T) {
			for name, inFirst := range zipSplits(len(people)) {
				var s1, s2 []string
				for i, p := range people {
					if inFirst(i) {
						s1 = append(s1, p)
					} else {
						s2 = append(s2, p)
					}
				}
				a, droppedA := cutReport(t, doc, s1)
				b, droppedB := cutReport(t, doc, s2)
				lossy := lossyRecords(droppedA, droppedB)
				assertZipsBack(t, name+" a+b", zipPlaced(t, a, b, droppedB), whole, lossy)
				assertZipsBack(t, name+" b+a", zipPlaced(t, b, a, droppedA), whole, lossy)
			}
		})
	}
	if zipped == 0 {
		t.Fatal("no testdata file was zipped")
	}
	t.Logf("zipped %d of %d testdata files", zipped, len(files))
}

// zipSplits returns ways to split n individuals in two, each as whether
// individual i goes to the first set: each of the first three alone, the
// first half, and every other one.
func zipSplits(n int) map[string]func(i int) bool {
	splits := map[string]func(i int) bool{
		"halves":    func(i int) bool { return i < n/2 },
		"alternate": func(i int) bool { return i%2 == 0 },
	}
	for k := range min(n, 3) {
		splits[fmt.Sprintf("individual %d alone", k)] = func(i int) bool { return i == k }
	}
	return splits
}

func cutReport(t *testing.T, doc *gedcom.Document, set []string) (*gedcom.Document, []gedcom.DroppedPointer) {
	t.Helper()
	sub, dropped, err := doc.BoundedSubset(set)
	if err != nil {
		t.Fatalf("BoundedSubset(%v): %v", set, err)
	}
	return sub, dropped
}

// lossyRecords returns the XRefs of the records a cut dropped a pointer from
// that is not Restorable.
func lossyRecords(reports ...[]gedcom.DroppedPointer) map[string]bool {
	out := make(map[string]bool)
	for _, report := range reports {
		for _, d := range report {
			if !d.Restorable {
				out[d.XRef] = true
			}
		}
	}
	return out
}

// assertZipsBack fails unless got holds want's records, and each record not
// in lossy has want's lines in want's order and want's typed Entity.
func assertZipsBack(t *testing.T, label string, got, want *gedcom.Document, lossy map[string]bool) {
	t.Helper()
	gotX, wantX := recordXRefSet(got), recordXRefSet(want)
	if !slices.Equal(gotX, wantX) {
		t.Fatalf("%s: records = %v, want %v", label, gotX, wantX)
	}
	for _, xref := range wantX {
		if lossy[xref] {
			continue
		}
		g, w := got.GetRecord(xref), want.GetRecord(xref)
		if gl, wl := lines(g), lines(w); !slices.Equal(gl, wl) {
			t.Errorf("%s: %s lines = %q, want %q", label, xref, gl, wl)
			continue
		}
		if !reflect.DeepEqual(g.Entity, w.Entity) {
			t.Errorf("%s: %s typed entity differs", label, xref)
		}
	}
}
