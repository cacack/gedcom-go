package docclaims

// FEATURES.md claimed "Required tags present (HEAD, TRLR)" while a truncated,
// headerless or doubled-header file decoded and validated clean (#1027).
// This pins the claim that replaced it against the facade's behavior: each
// defect is a diagnostic of a lenient decode, and a file that declares no
// version draws no version-specific MISSING_SUBM.

import (
	"slices"
	"strings"
	"testing"

	gedcomgo "github.com/cacack/gedcom-go/v3"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/validator"
)

func TestFileStructureClaims(t *testing.T) {
	features := readFile(t, "FEATURES.md")
	if strings.Contains(features, "Required tags present (HEAD, TRLR)") {
		t.Error("FEATURES.md still states the old HEAD/TRLR claim")
	}
	for _, code := range []string{"MISSING_HEAD", "DUPLICATE_HEAD", "MISSING_TRLR", "CONTENT_AFTER_TRLR"} {
		if !strings.Contains(features, "| `"+code+"` |") {
			t.Errorf("FEATURES.md has no diagnostic row for %s", code)
		}
	}
	if !strings.Contains(features, "- Header and trailer present: one `0 HEAD` and one `0 TRLR`") {
		t.Error("FEATURES.md no longer states the header and trailer check under Structural Validation")
	}

	const head = "0 HEAD\n1 GEDC\n2 VERS 7.0\n"
	for _, tc := range []struct {
		name, input string
		want        []string
	}{
		// The input from #1027.
		{"truncated", head + "0 @I1@ INDI\n1 BIRT\n2 DATE 1 JAN 19", []string{decoder.CodeMissingTRLR}},
		{"empty", "", []string{decoder.CodeMissingHEAD, decoder.CodeMissingTRLR}},
		{"headerless", "0 @I1@ INDI\n1 NAME A /B/\n0 TRLR\n", []string{decoder.CodeMissingHEAD}},
		{"duplicate HEAD", head + "0 HEAD\n0 TRLR\n", []string{decoder.CodeDuplicateHEAD}},
		{"record after TRLR", head + "0 TRLR\n0 @I1@ INDI\n", []string{decoder.CodeContentAfterTRLR}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := gedcomgo.DecodeWithDiagnostics(strings.NewReader(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, d := range result.Diagnostics {
				if d.Severity == decoder.SeverityError {
					got = append(got, d.Code)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("error diagnostics = %q, want %q", got, tc.want)
			}
			if n := len(validator.FilterByCode(gedcomgo.ValidateAll(result.Document), validator.CodeMissingSUBM)); n != 0 {
				t.Errorf("ValidateAll reported %d MISSING_SUBM for a file declaring no 5.x version", n)
			}
		})
	}
}
