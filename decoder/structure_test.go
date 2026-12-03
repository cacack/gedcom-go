package decoder

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// structureCodes are the file-structure diagnostics (#1027).
var structureCodes = []string{CodeMissingHEAD, CodeDuplicateHEAD, CodeMissingTRLR, CodeContentAfterTRLR}

// structureKeys decodes input leniently and returns its file-structure
// diagnostics as "CODE Lline XRef Path".
func structureKeys(t *testing.T, input string) []string {
	t.Helper()
	result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}
	var keys []string
	for _, d := range result.Diagnostics {
		if !slices.Contains(structureCodes, d.Code) {
			continue
		}
		if d.Severity != SeverityError {
			t.Errorf("%s severity = %v, want ERROR", d.Code, d.Severity)
		}
		keys = append(keys, strings.Join(strings.Fields(d.Code+" L"+strconv.Itoa(d.Line)+" "+d.XRef+" "+d.Path), " "))
	}
	return keys
}

func TestStructureDiagnostics(t *testing.T) {
	const head = "0 HEAD\n1 GEDC\n2 VERS 7.0\n"
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"well formed", head + "0 @I1@ INDI\n0 TRLR\n", nil},
		// The input from #1027: no TRLR, cut mid-line.
		{"truncated", head + "0 @I1@ INDI\n1 BIRT\n2 DATE 1 JAN 19", []string{"MISSING_TRLR L0"}},
		{"empty", "", []string{"MISSING_HEAD L0", "MISSING_TRLR L0"}},
		{"headerless", "0 @I1@ INDI\n1 NAME A /B/\n0 TRLR\n", []string{"MISSING_HEAD L0"}},
		{"duplicate HEAD", head + "0 @I1@ INDI\n0 HEAD\n1 NOTE x\n0 TRLR\n", []string{"DUPLICATE_HEAD L5 HEAD"}},
		{"record after TRLR", head + "0 TRLR\n0 @I1@ INDI\n0 @I2@ INDI\n", []string{"CONTENT_AFTER_TRLR L5 @I1@ INDI"}},
		{"line under TRLR", head + "0 TRLR\n1 NOTE x\n", []string{"CONTENT_AFTER_TRLR L5 TRLR.NOTE"}},
		{"second TRLR", head + "0 TRLR\n0 TRLR\n", []string{"CONTENT_AFTER_TRLR L5 TRLR"}},
		// HEAD and TRLR with an XRef are records, not the header or trailer.
		{"xref HEAD and TRLR", "0 @X1@ HEAD\n0 @I1@ INDI\n0 @X2@ TRLR\n", []string{"MISSING_HEAD L0", "MISSING_TRLR L0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := structureKeys(t, tt.input); !slices.Equal(got, tt.want) {
				t.Errorf("diagnostics = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestStructureDiagnostics_MessageNamesLines pins what each message names.
func TestStructureDiagnostics_MessageNamesLines(t *testing.T) {
	result, err := DecodeWithDiagnostics(strings.NewReader("0 HEAD\n0 HEAD\n0 @I1@ INDI\n1 BIRT\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"header starts at line 1", "file ends at line 4"} {
		found := false
		for _, d := range result.Diagnostics {
			found = found || strings.Contains(d.Message, want)
		}
		if !found {
			t.Errorf("no diagnostic message contains %q: %v", want, result.Diagnostics)
		}
	}
}

// TestStructureDiagnostics_NotReported pins where they are not reported:
// strict mode, which reports no diagnostics; a decode that discards them; a
// fragment, which has no header or trailer by design; and a file whose every
// line was rejected, which those lines' diagnostics report.
func TestStructureDiagnostics_NotReported(t *testing.T) {
	const truncated = "0 @I1@ INDI\n1 NAME A /B/\n"

	strict := DefaultOptions()
	strict.StrictMode = true
	result, err := DecodeWithDiagnostics(strings.NewReader(truncated), strict)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Diagnostics) != 0 {
		t.Errorf("strict mode diagnostics = %v, want none", result.Diagnostics)
	}

	doc, err := DecodeWithOptions(strings.NewReader(truncated), nil)
	if err != nil || len(doc.Records) != 1 {
		t.Errorf("DecodeWithOptions() = %d records, %v; want 1, nil", len(doc.Records), err)
	}

	target, err := Decode(strings.NewReader("0 HEAD\n1 GEDC\n2 VERS 7.0\n0 TRLR\n"))
	if err != nil {
		t.Fatal(err)
	}
	_, diags, err := DecodeRecords(strings.NewReader(truncated), target, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range diags {
		if slices.Contains(structureCodes, d.Code) {
			t.Errorf("DecodeRecords reported %v", d)
		}
	}

	result, err = DecodeWithDiagnostics(strings.NewReader("invalid1\ninvalid2\n"), nil)
	if err == nil {
		t.Fatal("all-invalid input: want an error")
	}
	for _, d := range result.Diagnostics {
		if slices.Contains(structureCodes, d.Code) {
			t.Errorf("all-invalid input reported %v", d)
		}
	}
}

// TestStructureDiagnostics_Corpus pins that no testdata file outside
// malformed/ draws a file-structure diagnostic, and that the one malformed
// file with no header does.
func TestStructureDiagnostics_Corpus(t *testing.T) {
	root := filepath.Join("..", "testdata")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".ged") {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		result, err := DecodeWithDiagnostics(f, nil)
		if result == nil {
			t.Logf("%s: %v", path, err)
			return nil
		}
		var got []string
		for _, diag := range result.Diagnostics {
			if slices.Contains(structureCodes, diag.Code) {
				got = append(got, diag.Code)
			}
		}
		rel, _ := filepath.Rel(root, path)
		switch {
		case filepath.ToSlash(rel) == "malformed/missing-header.ged":
			if !slices.Equal(got, []string{CodeMissingHEAD}) {
				t.Errorf("%s: structure diagnostics = %v, want [%s]", rel, got, CodeMissingHEAD)
			}
		case !strings.HasPrefix(filepath.ToSlash(rel), "malformed/") && len(got) > 0:
			t.Errorf("%s: structure diagnostics = %v, want none", rel, got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestHeaderLineNumber pins Header.LineNumber: the "0 HEAD" line, the first
// one's when a file has two, and 0 when the file has none.
func TestHeaderLineNumber(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"first line", "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 TRLR\n", 1},
		{"second HEAD", "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @I1@ INDI\n0 HEAD\n1 NOTE x\n0 TRLR\n", 1},
		{"after a record", "0 @I1@ INDI\n0 HEAD\n1 GEDC\n2 VERS 7.0\n0 TRLR\n", 2},
		{"no HEAD", "0 @I1@ INDI\n0 TRLR\n", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := DecodeWithDiagnostics(strings.NewReader(tt.input), nil)
			if err != nil {
				t.Fatalf("DecodeWithDiagnostics() error = %v", err)
			}
			if got := result.Document.Header.LineNumber; got != tt.want {
				t.Errorf("Header.LineNumber = %d, want %d", got, tt.want)
			}
		})
	}
}
