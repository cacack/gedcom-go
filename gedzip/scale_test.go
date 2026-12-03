package gedzip

import (
	"io/fs"
	"path"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/internal/scalecheck"
)

// TestReaderFS_LinearInNameLength guards that FS stays linear in the length
// of the entry names (#1053): it once walked a name up with path.Dir, keying
// every ancestor by its full path, which is quadratic in a name's depth. The
// input is one media entry whose name of about n bytes nests n/2 deep, read
// with no name limit.
func TestReaderFS_LinearInNameLength(t *testing.T) {
	scalecheck.Linear(t, "FS", 3750, 60000, func(n int) func() {
		name := strings.Repeat("d/", n/2-1) + "f"
		archive := buildZip(t, file("gedcom.ged", minimalGED), file(name, "x"))
		r := mustReader(t, archive, &ReadOptions{MaxNameBytes: -1})
		deepest := path.Dir(name)
		if list, err := fs.ReadDir(r.FS(), deepest); err != nil || len(list) != 1 || list[0].Name() != "f" {
			t.Fatalf("ReadDir(deepest) = %v, %v; want the single file f", list, err)
		}
		return func() { r.FS() }
	})
}
