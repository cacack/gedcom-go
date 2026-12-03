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
	"github.com/cacack/gedcom-go/v3/merge"
)

// repeatedTagDoc returns a document whose individual @I1@ holds n level-1
// substructures of one kind that never fold, each compared with every one
// before it: BIRT events of distinct dates, or NAMEs of distinct values.
func repeatedTagDoc(t *testing.T, names bool, n int) *gedcom.Document {
	t.Helper()
	var b strings.Builder
	b.WriteString(scaleHead + "0 @I1@ INDI\n")
	for i := range n {
		if names {
			fmt.Fprintf(&b, "1 NAME Given%d /Example/\n", i)
		} else {
			fmt.Fprintf(&b, "1 BIRT\n2 DATE %d\n", 1000+i)
		}
	}
	b.WriteString("0 TRLR\n")
	return decodeZip(t, b.String())
}

// foldCalls are the four context-taking fold searches, each run on doc and
// returning whether it produced a result and its error.
var foldCalls = []struct {
	name  string
	names bool
	run   func(ctx context.Context, doc *gedcom.Document) (bool, error)
}{
	{"FoldRepeatedEventsContext", false, func(ctx context.Context, doc *gedcom.Document) (bool, error) {
		out, report, err := merge.FoldRepeatedEventsContext(ctx, doc)
		return out != nil || report != nil, err
	}},
	{"RepeatedEventsContext", false, func(ctx context.Context, doc *gedcom.Document) (bool, error) {
		groups, err := merge.RepeatedEventsContext(ctx, doc)
		return groups != nil, err
	}},
	{"FoldRepeatedNamesContext", true, func(ctx context.Context, doc *gedcom.Document) (bool, error) {
		out, report, err := merge.FoldRepeatedNamesContext(ctx, doc)
		return out != nil || report != nil, err
	}},
	{"RepeatedNamesContext", true, func(ctx context.Context, doc *gedcom.Document) (bool, error) {
		groups, err := merge.RepeatedNamesContext(ctx, doc)
		return groups != nil, err
	}},
}

// TestFoldRepeated_DeadlineInLargeRecord: on one individual of 50,000 events
// (or names) that are compared pairwise, far longer than the deadline, each
// context-taking fold search stops within twice the deadline with the
// context's error and no result (#1071).
func TestFoldRepeated_DeadlineInLargeRecord(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping large-record deadline test in -short mode")
	}
	const n = 50000
	events, names := repeatedTagDoc(t, false, n), repeatedTagDoc(t, true, n)
	for _, c := range foldCalls {
		t.Run(c.name, func(t *testing.T) {
			doc := events
			if c.names {
				doc = names
			}
			const deadline = 500 * time.Millisecond
			ctx, cancel := context.WithTimeout(context.Background(), deadline)
			defer cancel()
			start := time.Now()
			got, err := c.run(ctx, doc)
			elapsed := time.Since(start)
			if !errors.Is(err, context.DeadlineExceeded) || got {
				t.Errorf("got a result %t and err %v; want none and context.DeadlineExceeded", got, err)
			}
			if elapsed > 2*deadline {
				t.Errorf("returned after %v, want within %v", elapsed, 2*deadline)
			}
		})
	}
}

// TestFoldRepeated_ContextCheckedPerSubstructure: each level-1 substructure
// adds a context check, and a search cancelled at any check, the last
// included, returns the context's error and no result (#1071).
func TestFoldRepeated_ContextCheckedPerSubstructure(t *testing.T) {
	for _, c := range foldCalls {
		t.Run(c.name, func(t *testing.T) {
			checksToComplete := func(n int) int {
				doc := repeatedTagDoc(t, c.names, n)
				for checks := 0; checks <= 1000; checks++ {
					got, err := c.run(ctxcheck.CancelAfter(int64(checks)), doc)
					if err == nil {
						return checks
					}
					if !errors.Is(err, context.Canceled) || got {
						t.Fatalf("cancelled at check %d: got a result %t and err %v; want none and context.Canceled", checks, got, err)
					}
				}
				t.Fatal("never completes")
				return 0
			}
			const extra = 5
			if per := (checksToComplete(1+extra) - checksToComplete(1)) / extra; per < 1 {
				t.Errorf("each substructure adds %d context checks, want at least 1", per)
			}
		})
	}
}

// TestFoldRepeated_NilContext: a nil context is never done, so the
// Context variants give what the plain calls give.
func TestFoldRepeated_NilContext(t *testing.T) {
	doc := decodeZip(t, scaleHead+"0 @I1@ INDI\n1 NAME A /B/\n1 NAME A /B/\n1 BIRT\n2 DATE 1900\n1 BIRT\n2 DATE 1900\n0 TRLR\n")
	//nolint:staticcheck // a nil Context is the case under test
	events, err := merge.RepeatedEventsContext(nil, doc)
	if err != nil || len(events) != 1 || len(merge.RepeatedEvents(doc)) != 1 {
		t.Errorf("RepeatedEventsContext(nil) = %d groups, %v; want 1, nil", len(events), err)
	}
	//nolint:staticcheck // a nil Context is the case under test
	names, err := merge.RepeatedNamesContext(nil, doc)
	if err != nil || len(names) != 1 || len(merge.RepeatedNames(doc)) != 1 {
		t.Errorf("RepeatedNamesContext(nil) = %d groups, %v; want 1, nil", len(names), err)
	}
	if groups, err := merge.RepeatedEventsContext(context.Background(), nil); groups != nil || err != nil {
		t.Errorf("RepeatedEventsContext(nil doc) = %v, %v; want nil, nil", groups, err)
	}
}
