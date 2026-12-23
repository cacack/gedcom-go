// Package docclaims holds test-only checks that the repository documentation
// (README, FEATURES, USAGE, SECURITY and others) still matches the code.
package docclaims

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain moves the working directory to the module root, so every claims
// test resolves README, FEATURES, USAGE, docs/, examples/ and testdata/ the
// way it did when these tests lived in the root package.
func TestMain(m *testing.M) {
	root, err := moduleRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "docclaims:", err)
		os.Exit(1)
	}
	if err := os.Chdir(root); err != nil {
		fmt.Fprintln(os.Stderr, "docclaims:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// moduleRoot walks up from the test's directory to the one holding go.mod.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above the test directory")
		}
		dir = parent
	}
}

// gedcomFixtures lists the .ged files under testdata, as the root package's
// helper of the same name does.
func gedcomFixtures(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.Walk("testdata", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if !strings.EqualFold(filepath.Ext(path), ".ged") {
			return nil
		}
		// The 46 MiB scale fixture is kept out of ordinary runs; see
		// decoder.TestScaleFixture.
		if filepath.Base(path) == "longsword.ged" {
			return nil
		}
		files = append(files, filepath.ToSlash(path))
		return nil
	})
	if err != nil {
		t.Fatalf("walk testdata: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no fixtures found under testdata")
	}
	return files
}

// roundTripTestFile holds the round-trip test's known-bad lists.
const roundTripTestFile = "byte_roundtrip_test.go"

// knownListSize counts the entries of a package-level map literal in
// roundTripTestFile. FEATURES.md states counts derived from the round-trip test's
// known-bad lists; reading them from source keeps one copy of each list.
func knownListSize(t *testing.T, name string) int {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), roundTripTestFile, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", roundTripTestFile, err)
	}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, id := range vs.Names {
				if id.Name != name || i >= len(vs.Values) {
					continue
				}
				if lit, ok := vs.Values[i].(*ast.CompositeLit); ok {
					return len(lit.Elts)
				}
			}
		}
	}
	t.Fatalf("%s has no map literal named %s; update this test if it moved", roundTripTestFile, name)
	return 0
}
