// Package integration holds test-only checks of how the library packages work
// together: round trips and cross-package guards. Tests of the gedcomgo facade
// stay in the root package.
package integration

import (
	"fmt"
	"os"
	"testing"

	"github.com/cacack/gedcom-go/v3/internal/testcorpus"
)

// TestMain moves the working directory to the module root, so tests here open
// testdata/, README.md and the library's source by repo-relative path.
func TestMain(m *testing.M) {
	if err := testcorpus.ChdirModuleRoot(); err != nil {
		fmt.Fprintln(os.Stderr, "integration:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
