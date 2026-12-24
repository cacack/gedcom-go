// Package docclaims holds test-only checks that the repository documentation
// (README, FEATURES, USAGE, SECURITY and others) still matches the code.
package docclaims

import (
	"fmt"
	"os"
	"testing"

	"github.com/cacack/gedcom-go/v3/internal/testcorpus"
)

// TestMain moves the working directory to the module root, so every claims
// test resolves README, FEATURES, USAGE, docs/, examples/ and testdata/ the
// way it did when these tests lived in the root package.
func TestMain(m *testing.M) {
	if err := testcorpus.ChdirModuleRoot(); err != nil {
		fmt.Fprintln(os.Stderr, "docclaims:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
