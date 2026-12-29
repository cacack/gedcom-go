// Package testcorpus holds the test helpers shared by the root package's tests,
// internal/integration and internal/docclaims: the fixture walk, the round-trip
// known-bad lists and the self-cleaning allowlist. Only tests import it.
package testcorpus

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ChdirModuleRoot moves the working directory to the module root, so a test
// package below it can open testdata/, docs/ and README.md by repo-relative
// path. Call it from TestMain.
func ChdirModuleRoot() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return os.Chdir(dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return errors.New("no go.mod found above the test directory")
		}
		dir = parent
	}
}

// Fixtures lists the .ged files under testdata in the working directory, which
// must be the module root.
func Fixtures(t testing.TB) []string {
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

// HeaderKnownBad lists the fixtures whose HEAD block still does not survive a
// round-trip byte for byte, with the defect responsible.
// TestByteRoundTrip in internal/integration keeps it, BodyKnownBad and
// Undecodable self-cleaning.
//
// This was an allow-list of the 13 fixtures out of 96 that happened to survive,
// because the encoder rebuilt HEAD from four scalar fields and discarded
// Header.Tags. #429 fixed that, so it inverted into a deny-list as the comment
// here promised: every decodable fixture's header must now match, and anything
// that does not is named with its cause.
//
// An allow-list could not see a fixture that was failing and unlisted; a
// deny-list fails on exactly that case.
//
// Unlike BodyKnownBad, not every entry here is a bug. The first group is a
// limit of byte comparison itself; the second is deliberate behaviour whose
// desirability is an open question, recorded so the choice is visible rather
// than assumed.
var HeaderKnownBad = map[string]string{
	// The source is not UTF-8, so its header payload bytes are ANSEL or UTF-16
	// while the output's are UTF-8 (TGC's "1 COPR © 1997..." is the ANSEL
	// copyright sign; the UTF-16 files differ from the BOM onward). The CHAR
	// declaration is normalized, but the text it describes cannot be, so a
	// byte-for-byte comparison against the original can never match. These same
	// fixtures are on BodyKnownBad for the same reason.
	"testdata/encoding/utf16be.ged":                 "non-UTF-8 source; payload transcoded",
	"testdata/encoding/utf16le.ged":                 "non-UTF-8 source; payload transcoded",
	"testdata/gedcom-5.5/torture-test/TGC551.ged":   "non-UTF-8 source; payload transcoded",
	"testdata/gedcom-5.5/torture-test/TGC551LF.ged": "non-UTF-8 source; payload transcoded",
	"testdata/gedcom-5.5/torture-test/TGC55C.ged":   "non-UTF-8 source; payload transcoded",
	"testdata/gedcom-5.5/torture-test/TGC55CLF.ged": "non-UTF-8 source; payload transcoded",
	"testdata/gedcom7code/5/char_utf16be-1.ged":     "non-UTF-8 source; payload transcoded",
	"testdata/gedcom7code/5/char_utf16be-2.ged":     "non-UTF-8 source; payload transcoded",
	"testdata/gedcom7code/5/char_utf16le-1.ged":     "non-UTF-8 source; payload transcoded",
	"testdata/gedcom7code/5/char_utf16le-2.ged":     "non-UTF-8 source; payload transcoded",

	// The encoder synthesizes what a header must have when the source has no
	// header at all, or an empty one: "0 HEAD" for the first, "1 GEDC / 2 VERS"
	// from the detected version for the second. Both produce a more valid file
	// than the input, and both are additions the input did not contain. The
	// allow-list could not see either, because neither fixture was on it.
	"testdata/malformed/missing-header.ged":          "encoder writes 0 HEAD for a headerless file",
	"testdata/edge-cases/bare-header-geo-coords.ged": "encoder writes GEDC.VERS for an empty header",
	"testdata/gedcom7code/5/tiny-1.ged":              "encoder writes GEDC.VERS for an empty header",
}

// BodyKnownBad lists fixtures whose records do not survive a round-trip, with
// the defect responsible. Every entry is a live bug; none is an accepted
// difference. Delete an entry when its issue is fixed.
var BodyKnownBad = map[string]string{
	// Not a bug: these sources are not UTF-8, so their record bytes are ANSEL,
	// CP1252, CP437 or UTF-16 in the original and UTF-8 in the output. Byte comparison
	// against an untranscoded original cannot match, whatever the encoder does.
	//
	// They were attributed to #425 while the output also declared the source
	// charset -- which made them genuinely unreadable, not merely incomparable.
	// That is fixed; these fixtures now decode, re-encode and re-decode
	// cleanly, and TestRoundTrip covers them. Only the byte-level comparison
	// still cannot see it.
	"testdata/encoding/ansel-lf.ged":                    "non-UTF-8 source; payload transcoded",
	"testdata/encoding/ansel-trailing-combining.ged":    "non-UTF-8 source; payload transcoded",
	"testdata/encoding/ansi-cp1252-c1-range.ged":        "non-UTF-8 source; payload transcoded",
	"testdata/encoding/ansi-cp1252-ftm17.ged":           "non-UTF-8 source; payload transcoded",
	"testdata/encoding/brotherskeeper-5.5.1-w1250.ged":  "non-UTF-8 source; payload transcoded",
	"testdata/encoding/familyhistorian-5.5.1-w1250.ged": "non-UTF-8 source; payload transcoded",
	"testdata/encoding/geneanet-5.5.1-w1250.ged":        "non-UTF-8 source; payload transcoded",
	"testdata/encoding/ibmpc-cp437-broskeep.ged":        "non-UTF-8 source; payload transcoded",
	"testdata/encoding/utf16be.ged":                     "non-UTF-8 source; payload transcoded",
	"testdata/encoding/utf16le.ged":                     "non-UTF-8 source; payload transcoded",
	"testdata/gedcom-5.5/torture-test/TGC551.ged":       "non-UTF-8 source; payload transcoded",
	"testdata/gedcom-5.5/torture-test/TGC551LF.ged":     "non-UTF-8 source; payload transcoded",
	"testdata/gedcom-5.5/torture-test/TGC55C.ged":       "non-UTF-8 source; payload transcoded",
	"testdata/gedcom-5.5/torture-test/TGC55CLF.ged":     "non-UTF-8 source; payload transcoded",
	"testdata/gedcom7code/5/char_utf16be-1.ged":         "non-UTF-8 source; payload transcoded",
	"testdata/gedcom7code/5/char_utf16be-2.ged":         "non-UTF-8 source; payload transcoded",
	"testdata/gedcom7code/5/char_utf16le-1.ged":         "non-UTF-8 source; payload transcoded",
	"testdata/gedcom7code/5/char_utf16le-2.ged":         "non-UTF-8 source; payload transcoded",

	// Lenient recovery rewrites the line rather than preserving it. Arguably
	// correct — the input is malformed — but it is a real byte difference and
	// belongs on the list rather than in the accepted-normalization set, so
	// that a decision to keep it is made explicitly.
	"testdata/edge-cases/indented-lines.ged": "leading whitespace on the line is stripped by recovery",
	"testdata/edge-cases/mhftb8-export.ged":  "double space after level is normalized by recovery",
	"testdata/malformed/missing-header.ged":  "synthesized header shifts the record block",

	// Recovered rather than rejected since Decode honours StrictMode's lenient
	// default (#490). Each line below is rewritten or dropped by that recovery.
	"testdata/malformed/blank-lines.ged":            "empty line is skipped by recovery",
	"testdata/malformed/invalid-level.ged":          "over-jumped level is clamped by recovery",
	"testdata/malformed/level-jump-skip.ged":        "over-jumped level is clamped by recovery",
	"testdata/malformed/level-jump-subordinate.ged": "over-jumped level is clamped by recovery",
	"testdata/malformed/level-over-99.ged":          "level 100 line is skipped by recovery",
}

// Undecodable lists fixtures that do not survive decode or encode at all, so
// there are no bytes to compare. Kept explicit so the count cannot drift.
var Undecodable = map[string]string{}

// KnownDifference is one allowlist entry: the cases it explains, and why they
// differ.
type KnownDifference[T any] struct {
	Reason  string
	Applies func(T) bool
}

// Allowlist checks disagreements against its entries and remembers which
// entries were needed. It is not safe for concurrent use.
type Allowlist[T any] struct {
	entries []KnownDifference[T]
	used    []bool
}

// NewAllowlist returns an Allowlist of entries, none yet needed.
func NewAllowlist[T any](entries ...KnownDifference[T]) *Allowlist[T] {
	return &Allowlist[T]{entries: entries, used: make([]bool, len(entries))}
}

// Excused reports whether an entry explains c, marking each that does.
func (a *Allowlist[T]) Excused(c T) bool {
	found := false
	for i, e := range a.entries {
		if e.Applies(c) {
			a.used[i], found = true, true
		}
	}
	return found
}

// CheckStale fails t for each entry no case needed. Call it only after every
// case ran: a filtered run (-run on a subtest) leaves entries unused.
func (a *Allowlist[T]) CheckStale(t testing.TB) {
	t.Helper()
	for i, e := range a.entries {
		if !a.used[i] {
			t.Errorf("allowlist entry no longer needed; remove it: %s", e.Reason)
		}
	}
}
