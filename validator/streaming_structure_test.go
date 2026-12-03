package validator

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/parser"
)

// streamStructureKeys streams text through parser.Records, DecodeRecord and
// a StreamingValidator, and returns its file-structure issues as
// "CODE Lline".
func streamStructureKeys(t *testing.T, text string, opts StreamingOptions) []string {
	t.Helper()
	sv := NewStreamingValidator(opts)
	var issues []Issue
	for raw, err := range parser.Records(strings.NewReader(text)) {
		if err != nil {
			t.Fatal(err)
		}
		rec, err := decoder.DecodeRecord(raw, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		issues = append(issues, sv.ValidateRecord(rec)...)
	}
	issues = append(issues, sv.Finalize()...)
	var keys []string
	for _, issue := range issues {
		switch issue.Code {
		case CodeMissingHEAD, CodeDuplicateHEAD, CodeMissingTRLR, CodeContentAfterTRLR:
			if issue.Severity != SeverityError {
				t.Errorf("%s severity = %v, want error", issue.Code, issue.Severity)
			}
			keys = append(keys, issue.Code+" L"+strconv.Itoa(issue.LineNumber))
		}
	}
	return keys
}

// TestStreamingValidator_FileStructure pins #1027 for streamed files: the
// cases the decoder reports for a whole file, as far as a stream can tell.
func TestStreamingValidator_FileStructure(t *testing.T) {
	const head = "0 HEAD\n1 GEDC\n2 VERS 7.0\n"
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"well formed", head + "0 @I1@ INDI\n0 TRLR\n", nil},
		{"truncated", head + "0 @I1@ INDI\n1 BIRT\n2 DATE 1 JAN 19", []string{"MISSING_TRLR L0"}},
		{"headerless", "0 @I1@ INDI\n0 TRLR\n", []string{"MISSING_HEAD L0"}},
		{"duplicate HEAD", head + "0 @I1@ INDI\n0 HEAD\n0 TRLR\n", []string{"DUPLICATE_HEAD L5"}},
		{"record after TRLR", head + "0 TRLR\n0 @I1@ INDI\n0 @I2@ INDI\n", []string{"CONTENT_AFTER_TRLR L5"}},
		{"line under TRLR", head + "0 TRLR\n1 NOTE x\n0 @I1@ INDI\n", []string{"CONTENT_AFTER_TRLR L5"}},
		// Records alone, as from a Document's Records, draw nothing.
		{"records alone", "0 @I1@ INDI\n0 @I2@ INDI\n", nil},
		{"xref HEAD and TRLR", "0 @X1@ HEAD\n0 @X2@ TRLR\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := streamStructureKeys(t, tt.input, StreamingOptions{}); !slices.Equal(got, tt.want) {
				t.Errorf("issues = %q, want %q", got, tt.want)
			}
		})
	}

	// Errors survive the Relaxed filter.
	got := streamStructureKeys(t, head+"0 @I1@ INDI\n", StreamingOptions{Strictness: StrictnessRelaxed})
	if !slices.Equal(got, []string{"MISSING_TRLR L0"}) {
		t.Errorf("Relaxed issues = %q, want [MISSING_TRLR L0]", got)
	}
}

// TestStreamingValidator_FileStructureReset pins that Reset forgets the
// HEAD and TRLR seen.
func TestStreamingValidator_FileStructureReset(t *testing.T) {
	sv := NewStreamingValidator(StreamingOptions{})
	sv.ValidateRecord(&gedcom.Record{Type: "HEAD", LineNumber: 1})
	sv.ValidateRecord(&gedcom.Record{Type: "TRLR", LineNumber: 2})
	sv.Reset()
	if issues := sv.ValidateRecord(&gedcom.Record{Type: "HEAD", LineNumber: 1}); len(issues) != 0 {
		t.Errorf("HEAD after Reset = %v, want no issues", issues)
	}
	if issues := sv.Finalize(); len(FilterByCode(issues, CodeMissingTRLR)) != 1 {
		t.Errorf("Finalize after Reset = %v, want %s", issues, CodeMissingTRLR)
	}
}

// TestValidateAll_NoSUBMRuleForUndeclaredVersion pins #1027: a decoded file
// that declares no version, whether empty, headerless or with a HEAD and no
// GEDC.VERS, draws no MISSING_SUBM, as its Version is only the decoder's
// guess. A file declaring 5.5.1 and a header built in memory still do.
func TestValidateAll_NoSUBMRuleForUndeclaredVersion(t *testing.T) {
	for name, tc := range map[string]struct {
		input string
		want  bool
	}{
		"empty":           {"", false},
		"headerless":      {"0 @I1@ INDI\n1 NAME A /B/\n0 TRLR\n", false},
		"no GEDC.VERS":    {"0 HEAD\n1 CHAR UTF-8\n0 @I1@ INDI\n1 NAME A /B/\n0 TRLR\n", false},
		"declares 5.5.1":  {"0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n1 NAME A /B/\n0 TRLR\n", true},
		"declares 7.0":    {"0 HEAD\n1 GEDC\n2 VERS 7.0\n0 TRLR\n", false},
		"unknown version": {"0 HEAD\n1 GEDC\n2 VERS 9.9\n0 TRLR\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			doc, err := decoder.Decode(strings.NewReader(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			got := len(FilterByCode(New().ValidateAll(doc), CodeMissingSUBM)) > 0
			if got != tc.want {
				t.Errorf("MISSING_SUBM reported = %v, want %v (Version %q, DeclaredVersion %q)",
					got, tc.want, doc.Header.Version, doc.Header.DeclaredVersion)
			}
		})
	}

	doc := &gedcom.Document{Header: &gedcom.Header{Version: gedcom.Version55}}
	if len(FilterByCode(New().ValidateAll(doc), CodeMissingSUBM)) != 1 {
		t.Error("a 5.5 header built in memory with no SUBM: want MISSING_SUBM")
	}

	// A decoded header that declares a version is held to Version, so a
	// caller who sets it by hand gets the rule of the version it set.
	edited, err := decoder.Decode(strings.NewReader("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 TRLR\n"))
	if err != nil {
		t.Fatal(err)
	}
	edited.Header.Version = gedcom.Version70
	if n := len(FilterByCode(New().ValidateAll(edited), CodeMissingSUBM)); n != 0 {
		t.Errorf("decoded 5.5.1 header with Version set to 7.0: got %d MISSING_SUBM, want none", n)
	}
}
