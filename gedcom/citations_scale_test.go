package gedcom_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/internal/scalecheck"
)

// TestCitations_LinearInRecordSize guards that Document.Citations stays
// linear in the lines of one record (#1055): each citation's PAGE once had
// its continuation lines looked for from the start of the record. The
// individual holds n/2 citations of @S1@, each with a PAGE.
func TestCitations_LinearInRecordSize(t *testing.T) {
	scalecheck.Linear(t, "Citations", 6250, 100000, func(n int) func() {
		var b strings.Builder
		b.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n0 @S1@ SOUR\n0 @I1@ INDI\n")
		for i := range n / 2 {
			fmt.Fprintf(&b, "1 SOUR @S1@\n2 PAGE p. %d\n", i)
		}
		b.WriteString("0 TRLR\n")
		doc, err := decoder.Decode(strings.NewReader(b.String()))
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		return func() {
			if got := len(doc.Citations("@S1@")); got != n/2 {
				t.Fatalf("Citations returned %d, want %d", got, n/2)
			}
		}
	})
}
