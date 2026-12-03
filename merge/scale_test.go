package merge_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/ctxcheck"
	"github.com/cacack/gedcom-go/v3/internal/scalecheck"
	"github.com/cacack/gedcom-go/v3/merge"
)

const scaleHead = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n"

// TestZipSharedXRefs_LinearInRecordSize guards that zipping a shared family
// whose copies list distinct children stays linear in the family's size
// (#1051): each child line of doc2 was once looked for among all of doc1's.
// Each document lists half of n children, each with its own record.
func TestZipSharedXRefs_LinearInRecordSize(t *testing.T) {
	docs := func(n int) (doc1, doc2 *gedcom.Document) {
		var a, b, recs strings.Builder
		for i := range n / 2 {
			fmt.Fprintf(&a, "1 CHIL @I%d@\n", 2*i)
			fmt.Fprintf(&b, "1 CHIL @I%d@\n", 2*i+1)
			fmt.Fprintf(&recs, "0 @I%d@ INDI\n", 2*i)
		}
		text1 := scaleHead + "0 @F1@ FAM\n" + a.String() + recs.String() + "0 TRLR\n"
		recs.Reset()
		for i := range n / 2 {
			fmt.Fprintf(&recs, "0 @I%d@ INDI\n", 2*i+1)
		}
		text2 := scaleHead + "0 @F1@ FAM\n" + b.String() + recs.String() + "0 TRLR\n"
		return decodeZip(t, text1), decodeZip(t, text2)
	}
	scalecheck.Linear(t, "Combine", 6250, 100000, func(n int) func() {
		doc1, doc2 := docs(n)
		return func() {
			out, _, err := merge.Combine(doc1, doc2, merge.CombineOptions{CollisionStrategy: merge.ZipSharedXRefs})
			if err != nil {
				t.Fatalf("Combine: %v", err)
			}
			if got := len(out.GetFamily("@F1@").Children); got != n/2*2 {
				t.Fatalf("zipped family has %d children, want %d", got, n/2*2)
			}
		}
	})
}

// distinctNotesDoc returns a document with individuals @I1@ and @I2@, each
// holding n distinct NOTE substructures.
func distinctNotesDoc(t *testing.T, n int) *gedcom.Document {
	t.Helper()
	var b strings.Builder
	b.WriteString(scaleHead)
	for _, xref := range []string{"@I1@", "@I2@"} {
		fmt.Fprintf(&b, "0 %s INDI\n", xref)
		for i := range n {
			fmt.Fprintf(&b, "1 NOTE %s note %d\n", xref, i)
		}
	}
	b.WriteString("0 TRLR\n")
	return decodeZip(t, b.String())
}

// TestIndividuals_DeadlineInLargeRecord: merging two individuals of 50,000
// distinct substructures each compares every pair, far longer than the
// deadline, so the merge stops within twice the deadline with its error
// (#1051). It once ran on for seconds and returned no error.
func TestIndividuals_DeadlineInLargeRecord(t *testing.T) {
	doc := distinctNotesDoc(t, 50000)
	const deadline = 500 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), deadline)
	defer cancel()
	start := time.Now()
	out, report, err := merge.Individuals(doc, "@I1@", "@I2@", merge.RecordMergeOptions{Context: ctx})
	elapsed := time.Since(start)
	if !errors.Is(err, context.DeadlineExceeded) || out != nil || report != nil {
		t.Errorf("got a document %t, a report %t and err %v; want none, none and context.DeadlineExceeded", out != nil, report != nil, err)
	}
	if elapsed > 2*deadline {
		t.Errorf("Individuals returned after %v, want within %v", elapsed, 2*deadline)
	}
}

// TestIndividuals_ContextCheckedPerSubstructure: each substructure of drop
// adds a context check, and a merge cancelled at any check, the last
// included, returns the context's error and no document (#1051).
func TestIndividuals_ContextCheckedPerSubstructure(t *testing.T) {
	checksToComplete := func(t *testing.T, n int) int {
		t.Helper()
		doc := distinctNotesDoc(t, n)
		for checks := 0; checks <= 1000; checks++ {
			out, report, err := merge.Individuals(doc, "@I1@", "@I2@", merge.RecordMergeOptions{Context: ctxcheck.CancelAfter(int64(checks))})
			if err == nil {
				return checks
			}
			if !errors.Is(err, context.Canceled) || out != nil || report != nil {
				t.Fatalf("cancelled at check %d: got a document %t, a report %t and err %v; want none, none and context.Canceled", checks, out != nil, report != nil, err)
			}
		}
		t.Fatal("Individuals never completes")
		return 0
	}
	const extra = 5
	if perSub := (checksToComplete(t, 1+extra) - checksToComplete(t, 1)) / extra; perSub < 1 {
		t.Errorf("each substructure of drop adds %d context checks, want at least 1", perSub)
	}
}
