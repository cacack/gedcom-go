package testcorpus

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if err := ChdirModuleRoot(); err != nil {
		fmt.Fprintln(os.Stderr, "testcorpus:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestChdirModuleRootOutsideModule(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := ChdirModuleRoot(); err == nil {
		t.Error("ChdirModuleRoot() = nil outside a module, want an error")
	}
}

// A list entry naming no fixture would excuse nothing and never be reported.
func TestKnownBadListsNameFixtures(t *testing.T) {
	fixtures := Fixtures(t)
	for name, list := range map[string]map[string]string{
		"HeaderKnownBad": HeaderKnownBad, "BodyKnownBad": BodyKnownBad, "Undecodable": Undecodable,
	} {
		for path := range list {
			if !slices.Contains(fixtures, path) {
				t.Errorf("%s names %s, which is not a fixture", name, path)
			}
		}
	}
}

// recorder captures the failures reported to it.
type recorder struct {
	testing.TB
	errors []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func TestAllowlistReportsStaleEntries(t *testing.T) {
	list := NewAllowlist(
		KnownDifference[int]{Reason: "needed", Applies: func(n int) bool { return n == 1 }},
		KnownDifference[int]{Reason: "stale", Applies: func(n int) bool { return n == 2 }},
	)
	if !list.Excused(1) {
		t.Error("Excused(1) = false, want true")
	}
	if list.Excused(3) {
		t.Error("Excused(3) = true, want false")
	}
	r := &recorder{TB: t}
	list.CheckStale(r)
	if len(r.errors) != 1 || !strings.HasSuffix(r.errors[0], ": stale") {
		t.Errorf("CheckStale reported %q, want only the stale entry", r.errors)
	}
}
