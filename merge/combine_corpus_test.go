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
// corpus, malformed files with dangling pointers included: combining any two
// files (a file with itself included) under each
// strategy that renames doc2 adds or removes no reference issue relative to
// the two inputs, so no dangling pointer of one is satisfied by a record of
// the other. Under ErrorOnCollision that holds whenever the report lists no
// BoundDanglingXRefs. ZipSharedXRefs binds a shared XRef by design and is
// left out.
func TestCombine_TestdataPairs_KeepReferenceIssues(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping corpus walk in -short mode")
	}
	const maxSize = 16 << 10
	var docs []*gedcom.Document
	var names []string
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
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking testdata: %v", err)
	}

	strategies := []merge.CombineOptions{
		{CollisionStrategy: merge.ErrorOnCollision},
		{CollisionStrategy: merge.PrefixDoc2, Prefix: "B_"},
		{CollisionStrategy: merge.RenumberDoc2},
		{CollisionStrategy: merge.PrefixAllDoc2, Prefix: "B_"},
	}
	issues := make([]map[string]int, len(docs))
	for i, doc := range docs {
		issues[i] = referenceIssues(doc)
	}
	combined := 0
	for i, doc1 := range docs {
		for j, doc2 := range docs {
			want := maps.Clone(issues[i])
			for code, n := range issues[j] {
				want[code] += n
			}
			for _, opts := range strategies {
				out, report, err := merge.Combine(doc1, doc2, opts)
				if err != nil {
					continue // incompatible headers, or a collision the strategy refuses
				}
				combined++
				if len(report.BoundDanglingXRefs) > 0 {
					if opts.CollisionStrategy != merge.ErrorOnCollision {
						t.Errorf("%s + %s, strategy %d: BoundDanglingXRefs = %v, want none",
							names[i], names[j], opts.CollisionStrategy, report.BoundDanglingXRefs)
					}
					continue
				}
				if got := referenceIssues(out); !maps.Equal(got, want) {
					t.Errorf("%s + %s, strategy %d: reference issues = %v, want %v",
						names[i], names[j], opts.CollisionStrategy, got, want)
				}
			}
		}
	}
	if combined == 0 {
		t.Fatal("no testdata pair was combined")
	}
	t.Logf("combined %d pairs of %d testdata files", combined, len(docs))
}

// referenceIssues counts doc's reference issues by code.
func referenceIssues(doc *gedcom.Document) map[string]int {
	counts := make(map[string]int)
	for _, issue := range validator.NewReferenceValidator().Validate(doc) {
		counts[issue.Code]++
	}
	return counts
}
