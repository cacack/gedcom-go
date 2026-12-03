package merge_test

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/merge"
	"github.com/cacack/gedcom-go/v3/validator"
)

// TestCombine_TestdataPairs_KeepReferenceIssues pins #1036 on the testdata
// corpus, malformed files with dangling pointers included. For every ordered
// pair of files (a file with itself included) that Combine accepts, the
// combined document's reference issues, counted by code, equal the sum of the
// two inputs', so no dangling pointer of one is satisfied by a record of the
// other. Under PrefixDoc2, RenumberDoc2 and PrefixAllDoc2 this must hold and
// BoundDanglingXRefs must be empty. Under ErrorOnCollision, which renames
// nothing, it must hold whenever BoundDanglingXRefs is empty; a pair it lists
// is bound by design and skipped. ZipSharedXRefs binds a shared XRef by
// design and is left out.
func TestCombine_TestdataPairs_KeepReferenceIssues(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping corpus walk in -short mode")
	}
	// The walk combines every ordered pair under four strategies, so its cost
	// grows with the square of the file count; the cap keeps it to the small
	// hand-written fixtures, which carry the dangling-pointer cases.
	const maxSize = 16 << 10
	var docs []*gedcom.Document
	var names []string
	skipped := 0
	err := filepath.Walk("../testdata", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".ged") || info.Size() > maxSize {
			return nil
		}
		f, err := os.Open(path) // #nosec G304 -- path comes from walking the repo's own testdata
		if err != nil {
			return err
		}
		defer f.Close()
		if doc, err := decoder.Decode(f); err == nil {
			docs = append(docs, doc)
			names = append(names, strings.TrimPrefix(filepath.ToSlash(path), "../testdata/"))
		} else {
			skipped++
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking testdata: %v", err)
	}

	strategies := []struct {
		name string
		opts merge.CombineOptions
	}{
		{"ErrorOnCollision", merge.CombineOptions{CollisionStrategy: merge.ErrorOnCollision}},
		{"PrefixDoc2", merge.CombineOptions{CollisionStrategy: merge.PrefixDoc2, Prefix: "B_"}},
		{"RenumberDoc2", merge.CombineOptions{CollisionStrategy: merge.RenumberDoc2}},
		{"PrefixAllDoc2", merge.CombineOptions{CollisionStrategy: merge.PrefixAllDoc2, Prefix: "B_"}},
	}
	issues := make([]map[string]int, len(docs))
	for i, doc := range docs {
		issues[i] = referenceIssues(doc)
	}
	combined, refused, bound := 0, 0, 0
	for i, doc1 := range docs {
		for j, doc2 := range docs {
			want := maps.Clone(issues[i])
			for code, n := range issues[j] {
				want[code] += n
			}
			for _, s := range strategies {
				out, report, err := merge.Combine(doc1, doc2, s.opts)
				if err != nil {
					refused++ // incompatible headers, or a collision the strategy refuses
					continue
				}
				combined++
				if len(report.BoundDanglingXRefs) > 0 {
					if s.opts.CollisionStrategy != merge.ErrorOnCollision {
						t.Errorf("%s + %s, %s: BoundDanglingXRefs = %v, want none",
							names[i], names[j], s.name, report.BoundDanglingXRefs)
					}
					bound++
					continue
				}
				if got := referenceIssues(out); !maps.Equal(got, want) {
					t.Errorf("%s + %s, %s: reference issues = %v, want %v",
						names[i], names[j], s.name, got, want)
				}
			}
		}
	}
	if combined == 0 {
		t.Fatal("no testdata pair was combined")
	}
	t.Logf("%d testdata files (%d failed to decode): %d combines, %d refused, %d skipped as bound",
		len(docs), skipped, combined, refused, bound)
}

// referenceIssues counts doc's reference issues by code.
func referenceIssues(doc *gedcom.Document) map[string]int {
	counts := make(map[string]int)
	for _, issue := range validator.NewReferenceValidator().Validate(doc) {
		counts[issue.Code]++
	}
	return counts
}
