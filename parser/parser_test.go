package parser

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

// T026: Write table-driven tests for line parsing (valid lines, edge cases, line endings)
func TestParseLine(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantLevel   int
		wantTag     string
		wantValue   string
		wantXRef    string
		wantErr     bool
		description string
	}{
		{
			name:        "simple level 0 tag",
			input:       "0 HEAD",
			wantLevel:   0,
			wantTag:     "HEAD",
			wantValue:   "",
			wantXRef:    "",
			wantErr:     false,
			description: "Basic header tag",
		},
		{
			name:        "level 0 with xref",
			input:       "0 @I1@ INDI",
			wantLevel:   0,
			wantTag:     "INDI",
			wantValue:   "",
			wantXRef:    "@I1@",
			wantErr:     false,
			description: "Individual record with cross-reference",
		},
		{
			name:        "xref containing the tag name",
			input:       "1 @NOTE1@ NOTE See page 5",
			wantLevel:   1,
			wantTag:     "NOTE",
			wantValue:   "See page 5",
			wantXRef:    "@NOTE1@",
			wantErr:     false,
			description: "The value search must start after the identifier: @NOTE1@ contains NOTE, and matching there slices the value out of the middle of the identifier",
		},
		{
			name:        "level 0 xref containing the tag name",
			input:       "0 @NOTE@ NOTE hello",
			wantLevel:   0,
			wantTag:     "NOTE",
			wantValue:   "hello",
			wantXRef:    "@NOTE@",
			wantErr:     false,
			description: "Same slicing hazard at level 0, where the identifier is exactly the tag wrapped in @",
		},
		{
			name:        "digit tag equal to the level",
			input:       "1 1 x",
			wantLevel:   1,
			wantTag:     "1",
			wantValue:   "x",
			wantXRef:    "",
			wantErr:     false,
			description: "The value search must start after the level field: an all-digit tag would otherwise match inside the level (#851)",
		},
		{
			name:        "level 0 digit tag with digit value",
			input:       "0 0 000000",
			wantLevel:   0,
			wantTag:     "0",
			wantValue:   "000000",
			wantXRef:    "",
			wantErr:     false,
			description: "Fuzz-minimized #851 input that grew by one field per round trip",
		},
		{
			name:        "sign tag on a signed level",
			input:       "+1 + x",
			wantLevel:   1,
			wantTag:     "+",
			wantValue:   "x",
			wantXRef:    "",
			wantErr:     false,
			description: "Any tag whose text appears in the level field, not only digits, must be found after it (#851)",
		},
		{
			name:        "level 1 with value",
			input:       "1 NAME John /Smith/",
			wantLevel:   1,
			wantTag:     "NAME",
			wantValue:   "John /Smith/",
			wantXRef:    "",
			wantErr:     false,
			description: "Name tag with value",
		},
		{
			name:        "level 2 with value",
			input:       "2 GIVN John",
			wantLevel:   2,
			wantTag:     "GIVN",
			wantValue:   "John",
			wantXRef:    "",
			wantErr:     false,
			description: "Given name tag",
		},
		{
			name:        "CRLF line ending",
			input:       "0 HEAD\r\n",
			wantLevel:   0,
			wantTag:     "HEAD",
			wantValue:   "",
			wantXRef:    "",
			wantErr:     false,
			description: "Windows line ending",
		},
		{
			name:        "LF line ending",
			input:       "0 HEAD\n",
			wantLevel:   0,
			wantTag:     "HEAD",
			wantValue:   "",
			wantXRef:    "",
			wantErr:     false,
			description: "Unix line ending",
		},
		{
			name:        "CR line ending",
			input:       "0 HEAD\r",
			wantLevel:   0,
			wantTag:     "HEAD",
			wantValue:   "",
			wantXRef:    "",
			wantErr:     false,
			description: "Old Mac line ending",
		},
		{
			name:        "value with spaces",
			input:       "1 NOTE This is a note with spaces",
			wantLevel:   1,
			wantTag:     "NOTE",
			wantValue:   "This is a note with spaces",
			wantXRef:    "",
			wantErr:     false,
			description: "Note with multiple spaces",
		},
		{
			name:        "value with pointer",
			input:       "1 HUSB @I1@",
			wantLevel:   1,
			wantTag:     "HUSB",
			wantValue:   "@I1@",
			wantXRef:    "",
			wantErr:     false,
			description: "Pointer to husband",
		},
		{
			name:        "empty value",
			input:       "1 SEX",
			wantLevel:   1,
			wantTag:     "SEX",
			wantValue:   "",
			wantXRef:    "",
			wantErr:     false,
			description: "Tag with no value",
		},
		{
			name:        "invalid - no tag",
			input:       "0",
			wantErr:     true,
			description: "Missing tag",
		},
		{
			name:        "invalid - negative level",
			input:       "-1 HEAD",
			wantErr:     true,
			description: "Negative level number",
		},
		{
			name:        "invalid - non-numeric level",
			input:       "X HEAD",
			wantErr:     true,
			description: "Non-numeric level",
		},
		{
			name:        "empty line",
			input:       "",
			wantErr:     true,
			description: "Empty line should error",
		},
		{
			name:        "whitespace only",
			input:       "   ",
			wantErr:     true,
			description: "Whitespace only should error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser()
			line, err := p.ParseLine(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseLine() expected error but got none")
				}
				var parseErr *ParseError
				if !errors.As(err, &parseErr) {
					t.Fatalf("expected *ParseError, got %T", err)
				}
				// ParseLine operates on a single line, so ADR-007's
				// 1-based line number is always 1.
				if parseErr.Line != 1 {
					t.Errorf("ParseError.Line = %d, want 1", parseErr.Line)
				}
				return
			}

			if err != nil {
				t.Fatalf("ParseLine() unexpected error: %v", err)
			}

			if line.Level != tt.wantLevel {
				t.Errorf("Level = %d, want %d", line.Level, tt.wantLevel)
			}
			if line.Tag != tt.wantTag {
				t.Errorf("Tag = %q, want %q", line.Tag, tt.wantTag)
			}
			if line.Value != tt.wantValue {
				t.Errorf("Value = %q, want %q", line.Value, tt.wantValue)
			}
			if line.XRef != tt.wantXRef {
				t.Errorf("XRef = %q, want %q", line.XRef, tt.wantXRef)
			}
		})
	}
}

// sliceValue's two "nothing follows the tag" guards are defensive: ParseLine
// only calls it when the split fields already show a value, so neither is
// reachable through ParseLine today. They are exercised directly because an
// unguarded slice would panic or return garbage if a future caller changed
// that assumption, and an untested guard is one nobody can safely rely on.
func TestSliceValue(t *testing.T) {
	tests := []struct {
		name string
		line string
		xref string
		tag  string
		want string
	}{
		{
			name: "value follows the tag",
			line: "1 NAME John /Smith/",
			tag:  "NAME",
			want: "John /Smith/",
		},
		{
			name: "search starts after the xref",
			line: "1 @NOTE1@ NOTE See page 5",
			xref: "@NOTE1@",
			tag:  "NOTE",
			want: "See page 5",
		},
		{
			name: "interior spacing is preserved",
			line: "1 NAME John   /Smith/",
			tag:  "NAME",
			want: "John   /Smith/",
		},
		{
			name: "tag ends the line",
			line: "1 @N1@ NOTE",
			xref: "@N1@",
			tag:  "NOTE",
			want: "",
		},
		{
			name: "tag absent after the xref",
			line: "1 @N1@ NOTE",
			xref: "@N1@",
			tag:  "MISSING",
			want: "",
		},
		{
			name: "digit tag equal to the level",
			line: "1 1 x",
			tag:  "1",
			want: "x",
		},
		{
			name: "digit tag with leading whitespace",
			line: " 1 1 x",
			tag:  "1",
			want: "x",
		},
		{
			name: "line is only the level field",
			line: "1",
			tag:  "1",
			want: "",
		},
		{
			name: "xref not present in the line",
			line: "1 NAME John",
			xref: "@NOPE@",
			tag:  "NAME",
			want: "John",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sliceValue(tt.line, tt.xref, tt.tag); got != tt.want {
				t.Errorf("sliceValue(%q, %q, %q) = %q, want %q",
					tt.line, tt.xref, tt.tag, got, tt.want)
			}
		})
	}
}

// T027-T029: Write tests for GEDCOM version parsing with sample files
func TestParseGEDCOM55(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME John /Smith/
0 TRLR`

	p := NewParser()
	lines, err := p.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(lines) == 0 {
		t.Fatal("Parse() returned no lines")
	}

	// Verify structure
	if lines[0].Level != 0 || lines[0].Tag != "HEAD" {
		t.Errorf("Expected HEAD tag, got level=%d tag=%s", lines[0].Level, lines[0].Tag)
	}
}

// assertParsedLines fails unless Parse(input) succeeds and yields exactly want,
// field by field.
func assertParsedLines(t *testing.T, input string, want []Line) {
	t.Helper()
	lines, err := NewParser().Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(lines) != len(want) {
		t.Fatalf("Parse() returned %d lines, want %d", len(lines), len(want))
	}
	for i, got := range lines {
		if *got != want[i] {
			t.Errorf("line %d = %+v, want %+v", i+1, *got, want[i])
		}
	}
}

// TestParseGEDCOM551 pins the 5.5.1-only constructs the parser must pass
// through for the decoder: CONC continuation (removed in 7.0), with the
// leading space of its value preserved, and CONT.
func TestParseGEDCOM551(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR ANSEL
0 @I1@ INDI
1 NAME Jane /Doe/
1 NOTE First half
2 CONC  second half
2 CONT next line
1 FAMC @F1@
0 TRLR`

	assertParsedLines(t, input, []Line{
		{Level: 0, Tag: "HEAD", LineNumber: 1},
		{Level: 1, Tag: "GEDC", LineNumber: 2},
		{Level: 2, Tag: "VERS", Value: "5.5.1", LineNumber: 3},
		{Level: 1, Tag: "CHAR", Value: "ANSEL", LineNumber: 4},
		{Level: 0, XRef: "@I1@", Tag: "INDI", LineNumber: 5},
		{Level: 1, Tag: "NAME", Value: "Jane /Doe/", LineNumber: 6},
		{Level: 1, Tag: "NOTE", Value: "First half", LineNumber: 7},
		{Level: 2, Tag: "CONC", Value: " second half", LineNumber: 8},
		{Level: 2, Tag: "CONT", Value: "next line", LineNumber: 9},
		{Level: 1, Tag: "FAMC", Value: "@F1@", LineNumber: 10},
		{Level: 0, Tag: "TRLR", LineNumber: 11},
	})
}

// TestParseGEDCOM70 pins the 7.0-only constructs the parser must pass through
// verbatim for the decoder to interpret: SCHMA/TAG extension declarations, a
// documented extension tag, the @VOID@ null pointer, and an "@@" escaped
// value (the parser does not unescape it).
func TestParseGEDCOM70(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
1 SCHMA
2 TAG _SKYPEID http://xmlns.com/foaf/0.1/skypeID
0 @I1@ INDI
1 NAME John /Smith/
1 FAMC @VOID@
1 NOTE @@me on social
1 _SKYPEID john.smith
0 TRLR`

	assertParsedLines(t, input, []Line{
		{Level: 0, Tag: "HEAD", LineNumber: 1},
		{Level: 1, Tag: "GEDC", LineNumber: 2},
		{Level: 2, Tag: "VERS", Value: "7.0", LineNumber: 3},
		{Level: 1, Tag: "SCHMA", LineNumber: 4},
		{Level: 2, Tag: "TAG", Value: "_SKYPEID http://xmlns.com/foaf/0.1/skypeID", LineNumber: 5},
		{Level: 0, XRef: "@I1@", Tag: "INDI", LineNumber: 6},
		{Level: 1, Tag: "NAME", Value: "John /Smith/", LineNumber: 7},
		{Level: 1, Tag: "FAMC", Value: "@VOID@", LineNumber: 8},
		{Level: 1, Tag: "NOTE", Value: "@@me on social", LineNumber: 9},
		{Level: 1, Tag: "_SKYPEID", Value: "john.smith", LineNumber: 10},
		{Level: 0, Tag: "TRLR", LineNumber: 11},
	})
}

// Test line number tracking
func TestLineNumberTracking(t *testing.T) {
	input := `0 HEAD
1 SOUR Test
2 VERS 1.0
0 TRLR`

	p := NewParser()
	lines, err := p.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Verify line numbers are tracked correctly
	for i, line := range lines {
		expectedLineNum := i + 1
		if line.LineNumber != expectedLineNum {
			t.Errorf("Line %d: LineNumber = %d, want %d", i, line.LineNumber, expectedLineNum)
		}
	}
}

// Test nesting depth checking. The GEDCOM level field is at most two digits,
// so level MaxNestingDepth-1 (99) is the deepest the grammar allows and any
// deeper level is rejected.
func TestMaxNestingDepth(t *testing.T) {
	tests := []struct {
		level     int
		wantError bool
	}{
		{MaxNestingDepth - 2, false}, // 98
		{MaxNestingDepth - 1, false}, // 99: deepest valid level
		{MaxNestingDepth, true},      // 100: three digits, out of spec
		{MaxNestingDepth + 1, true},  // 101
	}

	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.level), func(t *testing.T) {
			p := NewParser()
			line, err := p.ParseLine(fmt.Sprintf("%d NOTE deep", tt.level))

			if !tt.wantError {
				if err != nil {
					t.Fatalf("ParseLine(level %d) error = %v, want success", tt.level, err)
				}
				if line.Level != tt.level {
					t.Errorf("Level = %d, want %d", line.Level, tt.level)
				}
				return
			}

			if err == nil {
				t.Fatalf("ParseLine(level %d) succeeded, want nesting depth error", tt.level)
			}
			if !strings.Contains(err.Error(), "exceeds maximum nesting depth") {
				t.Errorf("error = %v, want nesting depth message", err)
			}
		})
	}
}

// Test ParseLine with tag at end of line (no value)
func TestParseLineTagAtEnd(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"level and tag only", "0 HEAD"},
		{"with xref, tag at end", "0 @I1@ INDI"},
		{"level 1 tag only", "1 BIRT"},
	}

	p := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p.Reset()
			line, err := p.ParseLine(tt.input)
			if err != nil {
				t.Fatalf("ParseLine() error = %v", err)
			}
			if line.Value != "" {
				t.Errorf("Expected empty value, got %q", line.Value)
			}
		})
	}
}

// Test Parse with scanner error
func TestParseScannerError(t *testing.T) {
	// Use a reader that always returns an error
	testErr := fmt.Errorf("simulated read error")
	reader := iotest.ErrReader(testErr)

	p := NewParser()
	_, err := p.Parse(reader)

	// Should get an error from the scanner
	if err == nil {
		t.Fatal("Expected error from Parse with failing reader")
	}
	if !errors.Is(err, testErr) {
		t.Errorf("expected error to wrap simulated error, got %v", err)
	}
}

// Test ParseLine value preservation
func TestParseLineValueSpacing(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single space before value",
			input: "1 NAME John",
			want:  "John",
		},
		{
			// #426: one space is the delimiter, the other three are payload.
			name:  "multiple spaces before value",
			input: "1 NAME    John",
			want:  "   John",
		},
		{
			name:  "value with internal spaces",
			input: "1 NAME John  Smith",
			want:  "John  Smith",
		},
		{
			name:  "value with trailing spaces preserved",
			input: "1 NAME John  ",
			want:  "John  ",
		},
		{
			// #426: CONC adds no separator of its own, so this leading space
			// is the only thing keeping "hello" and "and" apart.
			name:  "CONC leading space is the word separator",
			input: "2 CONC  and then left",
			want:  " and then left",
		},
		{
			// #426: redundant with the /Surname/ convention, but still payload.
			name:  "NAME with empty given name",
			input: "1 NAME  /Mac Imair/",
			want:  " /Mac Imair/",
		},
		{
			// GEDCOM makes the delimiter optional when there is no value, so
			// "1 CONT " and "1 CONT" denote the same empty value.
			name:  "delimiter with no payload yields empty",
			input: "1 CONT ",
			want:  "",
		},
		{
			name:  "no delimiter at all yields empty",
			input: "1 CONT",
			want:  "",
		},
	}

	p := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p.Reset()
			line, err := p.ParseLine(tt.input)
			if err != nil {
				t.Fatalf("ParseLine() error = %v", err)
			}
			if line.Value != tt.want {
				t.Errorf("Value = %q, want %q", line.Value, tt.want)
			}
		})
	}
}

// Test edge cases in value extraction
func TestParseLineValueExtraction(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantTag   string
	}{
		{
			name:      "tag at exact end of line",
			input:     "0 HEAD",
			wantValue: "",
			wantTag:   "HEAD",
		},
		{
			name:      "single word becomes tag only",
			input:     "1 NAMEJOHN",
			wantValue: "",
			wantTag:   "NAMEJOHN",
		},
		{
			name:      "xref with value",
			input:     "0 @I1@ INDI",
			wantValue: "",
			wantTag:   "INDI",
		},
		{
			name:      "xref with tag and value",
			input:     "0 @I1@ NOTE This is a note",
			wantValue: "This is a note",
			wantTag:   "NOTE",
		},
	}

	p := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p.Reset()
			line, err := p.ParseLine(tt.input)
			if err != nil {
				t.Fatalf("ParseLine() error = %v", err)
			}
			if line.Value != tt.wantValue {
				t.Errorf("Value = %q, want %q", line.Value, tt.wantValue)
			}
			if line.Tag != tt.wantTag {
				t.Errorf("Tag = %q, want %q", line.Tag, tt.wantTag)
			}
		})
	}
}

// TestParseCROnlyLineEndings tests parsing of files with CR-only line endings (old Mac style)
func TestParseCROnlyLineEndings(t *testing.T) {
	p := NewParser()

	// CR-only line endings (old Macintosh style)
	input := "0 HEAD\r1 SOUR Test\r1 GEDC\r2 VERS 5.5\r0 TRLR\r"
	lines, err := p.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	expected := []struct {
		level int
		tag   string
	}{
		{0, "HEAD"},
		{1, "SOUR"},
		{1, "GEDC"},
		{2, "VERS"},
		{0, "TRLR"},
	}

	if len(lines) != len(expected) {
		t.Fatalf("Got %d lines, want %d", len(lines), len(expected))
	}

	for i, e := range expected {
		if lines[i].Level != e.level {
			t.Errorf("Line %d: Level = %d, want %d", i, lines[i].Level, e.level)
		}
		if lines[i].Tag != e.tag {
			t.Errorf("Line %d: Tag = %q, want %q", i, lines[i].Tag, e.tag)
		}
	}
}

// TestParseMixedLineEndings tests parsing of files with mixed line ending styles
func TestParseMixedLineEndings(t *testing.T) {
	p := NewParser()

	// Mixed: CRLF, LF, CR
	input := "0 HEAD\r\n1 SOUR Test\n1 GEDC\r2 VERS 5.5\r\n0 TRLR\n"
	lines, err := p.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(lines) != 5 {
		t.Fatalf("Got %d lines, want 5", len(lines))
	}

	tags := []string{"HEAD", "SOUR", "GEDC", "VERS", "TRLR"}
	for i, tag := range tags {
		if lines[i].Tag != tag {
			t.Errorf("Line %d: Tag = %q, want %q", i, lines[i].Tag, tag)
		}
	}
}

// TestParseCRAtEndNeedsMoreData tests the edge case where CR is at buffer boundary
func TestParseCRAtEndNeedsMoreData(t *testing.T) {
	p := NewParser()

	// This tests the case where CR might be at the end of a read buffer
	// and we need to determine if it's followed by LF
	input := "0 HEAD\r\n1 NAME Test\r\n0 TRLR\r\n"
	lines, err := p.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(lines) != 3 {
		t.Fatalf("Got %d lines, want 3", len(lines))
	}
}

// TestParseEmptyLines tests handling of empty input
func TestParseEmptyLines(t *testing.T) {
	p := NewParser()

	lines, err := p.Parse(strings.NewReader(""))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(lines) != 0 {
		t.Errorf("Got %d lines for empty input, want 0", len(lines))
	}
}

// TestParseFinalLineWithoutNewline tests file ending without newline
func TestParseFinalLineWithoutNewline(t *testing.T) {
	p := NewParser()

	// No newline at end
	input := "0 HEAD\n1 SOUR Test\n0 TRLR"
	lines, err := p.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(lines) != 3 {
		t.Fatalf("Got %d lines, want 3", len(lines))
	}

	if lines[2].Tag != "TRLR" {
		t.Errorf("Last line Tag = %q, want TRLR", lines[2].Tag)
	}
}

// Test XRef without tag error. At level 0 the line is reported but kept, with
// the identifier as its tag, so its subordinate lines still have an owner
// (#398); at a deeper level it is dropped.
func TestParseLineXRefWithoutTag(t *testing.T) {
	p := NewParser()

	tests := []struct {
		name     string
		input    string
		wantLine *Line
	}{
		{
			name:     "xref only",
			input:    "0 @I1@",
			wantLine: &Line{Level: 0, Tag: "@I1@", LineNumber: 1},
		},
		{
			name:     "xref with newline",
			input:    "0 @I1@\n",
			wantLine: &Line{Level: 0, Tag: "@I1@", LineNumber: 1},
		},
		{
			name:     "xref with trailing spaces",
			input:    "0 @I1@   ",
			wantLine: &Line{Level: 0, Tag: "@I1@", LineNumber: 1},
		},
		{
			name:     "spaced xref only",
			input:    "0 @I 1@",
			wantLine: &Line{Level: 0, Tag: "@I 1@", LineNumber: 1},
		},
		{
			name:  "xref only at level 1",
			input: "1 @I1@",
		},
		{
			name:  "spaced xref only at level 1",
			input: "1 @I 1@",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p.Reset()
			line, err := p.ParseLine(tt.input)
			switch {
			case tt.wantLine == nil && line != nil:
				t.Errorf("Expected no line, got %+v", *line)
			case tt.wantLine != nil && (line == nil || *line != *tt.wantLine):
				t.Errorf("Line = %+v, want %+v", line, *tt.wantLine)
			}
			if err == nil {
				t.Fatal("Expected error for xref without tag")
			}
			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("expected *ParseError, got %T", err)
			}
			if !strings.Contains(parseErr.Message, "xref must have a tag") {
				t.Errorf("expected 'xref must have a tag' in Message, got: %q", parseErr.Message)
			}
		})
	}
}

// TestParseLineXRefWithTab pins #979: an identifier holding a tab or other
// whitespace strings.Fields splits on is recovered like a spaced one, so the
// line reads the same before and after the encoder writes it back. It used to
// become a record of type "@0" whose re-encoded "0 @0 \t0@" read back as a
// spaced identifier.
func TestParseLineXRefWithTab(t *testing.T) {
	tests := []struct {
		input string
		want  Line
	}{
		{"0 @0\t0@", Line{Level: 0, Tag: "@0\t0@", LineNumber: 1}},
		{"0 @I\t1@ INDI", Line{Level: 0, XRef: "@I\t1@", Tag: "INDI", LineNumber: 1}},
		{"0 @I 1@\tNOTE x", Line{Level: 0, XRef: "@I 1@", Tag: "NOTE", Value: "x", LineNumber: 1}},
		{"1 @X\v1@ NOTE x", Line{Level: 1, XRef: "@X\v1@", Tag: "NOTE", Value: "x", LineNumber: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			line, err := NewParser().ParseLine(tt.input)
			if err == nil {
				t.Error("ParseLine() error = nil, want an error: no version allows a tab in an identifier")
			}
			if line == nil || *line != tt.want {
				t.Errorf("ParseLine() = %+v, want %+v", line, tt.want)
			}
		})
	}
}

// TestRecoveredXRefValueSpacing covers the two XRef-recovery paths, which reach
// trimDelimiter without the strings.Fields guard the well-formed path has. The
// one-delimiter rule from #426 applies to them, but a remainder of nothing but
// spaces is still no value — the same answer "1 CONT " gets.
func TestRecoveredXRefValueSpacing(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantTag   string
		wantValue string
	}{
		{
			name:      "no tag, only trailing spaces",
			input:     "0 @I1   ",
			wantTag:   "@I1",
			wantValue: "",
		},
		{
			name:      "recovered HEAD keeps padded value",
			input:     "0 @I1  HEAD  x",
			wantTag:   "HEAD",
			wantValue: " x",
		},
		{
			name:      "recovered tag, only trailing spaces after it",
			input:     "0 @I1 INDI   ",
			wantTag:   "INDI",
			wantValue: "",
		},
		{
			name:      "recovered tag keeps padded value",
			input:     "0 @I1 INDI  John",
			wantTag:   "INDI",
			wantValue: " John",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser()
			line, err := p.ParseLine(tt.input)
			// Every input here is malformed, so an error is expected alongside
			// the recovered line.
			if err == nil {
				t.Fatal("expected an error for a malformed xref")
			}
			if line == nil {
				t.Fatal("expected a recovered line alongside the error")
			}
			if line.Tag != tt.wantTag {
				t.Errorf("Tag = %q, want %q", line.Tag, tt.wantTag)
			}
			if line.Value != tt.wantValue {
				t.Errorf("Value = %q, want %q", line.Value, tt.wantValue)
			}
		})
	}
}

// --- ParseWithOptions Tests ---

// TestParseWithOptions_StrictMode verifies that strict mode (Lenient=false) behaves like Parse()
func TestParseWithOptions_StrictMode(t *testing.T) {
	p := NewParser()

	input := `0 HEAD
INVALID LINE
0 TRLR`

	// With nil options (defaults to strict)
	lines, parseErrors, fatalErr := p.ParseWithOptions(strings.NewReader(input), nil)
	if fatalErr == nil {
		t.Error("Expected fatal error in strict mode with nil options")
	}
	if len(lines) != 0 {
		t.Errorf("Expected no lines in strict mode with error, got %d", len(lines))
	}
	if len(parseErrors) != 0 {
		t.Errorf("Expected no parse errors slice in strict mode, got %d", len(parseErrors))
	}

	// With explicit Lenient=false
	p.Reset()
	opts := &ParseOptions{Lenient: false}
	lines, parseErrors, fatalErr = p.ParseWithOptions(strings.NewReader(input), opts)
	if fatalErr == nil {
		t.Error("Expected fatal error in strict mode")
	}
	if len(lines) != 0 {
		t.Errorf("Expected no lines in strict mode with error, got %d", len(lines))
	}
	if len(parseErrors) != 0 {
		t.Errorf("Expected no parse errors in strict mode, got %d", len(parseErrors))
	}
}

// TestParseWithOptions_LenientMode verifies that lenient mode collects errors and continues
func TestParseWithOptions_LenientMode(t *testing.T) {
	p := NewParser()

	input := `0 HEAD
1 SOUR Test
INVALID LINE
2 VERS 1.0
another bad line
0 TRLR`

	opts := &ParseOptions{Lenient: true}
	lines, parseErrors, fatalErr := p.ParseWithOptions(strings.NewReader(input), opts)

	// No fatal error
	if fatalErr != nil {
		t.Fatalf("Unexpected fatal error: %v", fatalErr)
	}

	// Should have 4 valid lines (HEAD, SOUR, VERS, TRLR)
	if len(lines) != 4 {
		t.Errorf("Expected 4 valid lines, got %d", len(lines))
	}

	// Should have 2 parse errors
	if len(parseErrors) != 2 {
		t.Errorf("Expected 2 parse errors, got %d", len(parseErrors))
	}

	// Verify line numbers in errors
	if len(parseErrors) >= 1 && parseErrors[0].Line != 3 {
		t.Errorf("First error should be at line 3, got line %d", parseErrors[0].Line)
	}
	if len(parseErrors) >= 2 && parseErrors[1].Line != 5 {
		t.Errorf("Second error should be at line 5, got line %d", parseErrors[1].Line)
	}

	// Verify the valid lines
	expectedTags := []string{"HEAD", "SOUR", "VERS", "TRLR"}
	for i, tag := range expectedTags {
		if lines[i].Tag != tag {
			t.Errorf("Line %d: expected tag %s, got %s", i, tag, lines[i].Tag)
		}
	}
}

// TestParseWithOptions_LenientKeepsRecoveredXRef verifies that a line whose
// XRef contains a space is reported but kept, so the record (and the lines
// subordinate to it) are not lost (issue #377).
func TestParseWithOptions_LenientKeepsRecoveredXRef(t *testing.T) {
	p := NewParser()

	input := `0 HEAD
0 @NoTe ref@ NOTE mixed case and space
1 CONT more text
0 TRLR`

	opts := &ParseOptions{Lenient: true}
	lines, parseErrors, fatalErr := p.ParseWithOptions(strings.NewReader(input), opts)

	if fatalErr != nil {
		t.Fatalf("Unexpected fatal error: %v", fatalErr)
	}
	if len(parseErrors) != 1 {
		t.Fatalf("Expected 1 parse error, got %d: %v", len(parseErrors), parseErrors)
	}
	if parseErrors[0].Line != 2 || !strings.Contains(parseErrors[0].Message, "xref contains a space") {
		t.Errorf("Parse error = %v, want a spaced-xref error on line 2", parseErrors[0])
	}
	if !errors.Is(parseErrors[0], ErrXRefContainsSpace) {
		t.Errorf("Parse error = %v, want it to wrap ErrXRefContainsSpace", parseErrors[0])
	}

	// All four lines survive, with the malformed record recovered in place so
	// the CONT line still attaches to it.
	if len(lines) != 4 {
		t.Fatalf("Expected 4 lines, got %d", len(lines))
	}
	got := lines[1]
	if got.XRef != "@NoTe ref@" || got.Tag != "NOTE" || got.Value != "mixed case and space" {
		t.Errorf("Recovered line = %+v, want xref @NoTe ref@, tag NOTE, value \"mixed case and space\"", *got)
	}
	if lines[2].Tag != "CONT" {
		t.Errorf("Line 3 tag = %s, want CONT", lines[2].Tag)
	}
}

// TestParseWithOptions_LenientKeepsUnterminatedXRef is the same guarantee for
// an XRef with no closing "@" (issue #385): the record survives in place, so
// its subordinate lines cannot be reparented onto the preceding record.
func TestParseWithOptions_LenientKeepsUnterminatedXRef(t *testing.T) {
	p := NewParser()

	input := `0 HEAD
0 @I1 INDI
1 NAME Broken /Xref/
0 TRLR`

	opts := &ParseOptions{Lenient: true}
	lines, parseErrors, fatalErr := p.ParseWithOptions(strings.NewReader(input), opts)

	if fatalErr != nil {
		t.Fatalf("Unexpected fatal error: %v", fatalErr)
	}
	if len(parseErrors) != 1 {
		t.Fatalf("Expected 1 parse error, got %d: %v", len(parseErrors), parseErrors)
	}
	if parseErrors[0].Line != 2 ||
		!strings.Contains(parseErrors[0].Message, "xref is missing its closing @") {
		t.Errorf("Parse error = %v, want an unterminated-xref error on line 2", parseErrors[0])
	}

	if len(lines) != 4 {
		t.Fatalf("Expected 4 lines, got %d", len(lines))
	}
	got := lines[1]
	if got.XRef != "@I1" || got.Tag != "INDI" {
		t.Errorf("Recovered line = %+v, want xref @I1 and tag INDI", *got)
	}
	if lines[2].Tag != "NAME" {
		t.Errorf("Line 3 tag = %s, want NAME", lines[2].Tag)
	}
}

// TestParseWithOptions_MaxErrors verifies that MaxErrors limit is respected
func TestParseWithOptions_MaxErrors(t *testing.T) {
	p := NewParser()

	// Input with 5 invalid lines
	input := `0 HEAD
invalid1
invalid2
invalid3
invalid4
invalid5
0 TRLR`

	opts := &ParseOptions{
		Lenient:   true,
		MaxErrors: 2,
	}
	lines, parseErrors, fatalErr := p.ParseWithOptions(strings.NewReader(input), opts)

	// No fatal error
	if fatalErr != nil {
		t.Fatalf("Unexpected fatal error: %v", fatalErr)
	}

	// Should only collect 2 errors (the limit)
	if len(parseErrors) != 2 {
		t.Errorf("Expected 2 parse errors (MaxErrors limit), got %d", len(parseErrors))
	}

	// Should still parse valid lines (HEAD and TRLR)
	if len(lines) != 2 {
		t.Errorf("Expected 2 valid lines, got %d", len(lines))
	}
}

// TestParseWithOptions_MaxErrorsZero verifies that MaxErrors=0 means unlimited
func TestParseWithOptions_MaxErrorsZero(t *testing.T) {
	p := NewParser()

	// Input with many invalid lines
	input := `0 HEAD
err1
err2
err3
err4
err5
err6
err7
err8
err9
err10
0 TRLR`

	opts := &ParseOptions{
		Lenient:   true,
		MaxErrors: 0, // Unlimited
	}
	lines, parseErrors, fatalErr := p.ParseWithOptions(strings.NewReader(input), opts)

	if fatalErr != nil {
		t.Fatalf("Unexpected fatal error: %v", fatalErr)
	}

	// Should collect all 10 errors
	if len(parseErrors) != 10 {
		t.Errorf("Expected 10 parse errors with unlimited, got %d", len(parseErrors))
	}

	// Should still parse valid lines
	if len(lines) != 2 {
		t.Errorf("Expected 2 valid lines, got %d", len(lines))
	}
}

// TestParseWithOptions_NegativeMaxErrors verifies that negative MaxErrors is treated as unlimited
func TestParseWithOptions_NegativeMaxErrors(t *testing.T) {
	p := NewParser()

	// Input with multiple invalid lines
	input := `0 HEAD
err1
err2
err3
0 TRLR`

	opts := &ParseOptions{
		Lenient:   true,
		MaxErrors: -5, // Negative should be normalized to unlimited
	}
	lines, parseErrors, fatalErr := p.ParseWithOptions(strings.NewReader(input), opts)

	if fatalErr != nil {
		t.Fatalf("Unexpected fatal error: %v", fatalErr)
	}

	// Should collect all 3 errors (negative treated as unlimited)
	if len(parseErrors) != 3 {
		t.Errorf("Expected 3 parse errors with negative MaxErrors (treated as unlimited), got %d", len(parseErrors))
	}

	// Should still parse valid lines
	if len(lines) != 2 {
		t.Errorf("Expected 2 valid lines, got %d", len(lines))
	}
}

// TestParseWithOptions_IOError verifies that I/O errors are returned as fatalErr
func TestParseWithOptions_IOError(t *testing.T) {
	p := NewParser()

	// Use a reader that always returns an error
	testErr := fmt.Errorf("simulated read error")
	reader := iotest.ErrReader(testErr)

	opts := &ParseOptions{Lenient: true}
	_, _, fatalErr := p.ParseWithOptions(reader, opts)

	// Should return fatal error for I/O issues
	if fatalErr == nil {
		t.Error("Expected fatal error for I/O failure")
	}
}

// TestParseWithOptions_ValidInput verifies behavior with completely valid input
func TestParseWithOptions_ValidInput(t *testing.T) {
	p := NewParser()

	input := `0 HEAD
1 GEDC
2 VERS 5.5
0 @I1@ INDI
1 NAME John /Smith/
0 TRLR`

	opts := &ParseOptions{Lenient: true}
	lines, parseErrors, fatalErr := p.ParseWithOptions(strings.NewReader(input), opts)

	if fatalErr != nil {
		t.Fatalf("Unexpected fatal error: %v", fatalErr)
	}

	if len(parseErrors) != 0 {
		t.Errorf("Expected no parse errors with valid input, got %d", len(parseErrors))
	}

	if len(lines) != 6 {
		t.Errorf("Expected 6 lines, got %d", len(lines))
	}
}

// TestParseWithOptions_EmptyInput verifies behavior with empty input
func TestParseWithOptions_EmptyInput(t *testing.T) {
	p := NewParser()

	opts := &ParseOptions{Lenient: true}
	lines, parseErrors, fatalErr := p.ParseWithOptions(strings.NewReader(""), opts)

	if fatalErr != nil {
		t.Fatalf("Unexpected fatal error: %v", fatalErr)
	}

	if len(parseErrors) != 0 {
		t.Errorf("Expected no parse errors with empty input, got %d", len(parseErrors))
	}

	if len(lines) != 0 {
		t.Errorf("Expected 0 lines, got %d", len(lines))
	}
}

// TestParseWithOptions_AllErrorTypes verifies all error types are collected
func TestParseWithOptions_AllErrorTypes(t *testing.T) {
	p := NewParser()

	// Each line triggers a different error type
	input := `0 HEAD

X INVALID_LEVEL
0

0 @I1@
0 TRLR`

	opts := &ParseOptions{Lenient: true}
	lines, parseErrors, fatalErr := p.ParseWithOptions(strings.NewReader(input), opts)

	if fatalErr != nil {
		t.Fatalf("Unexpected fatal error: %v", fatalErr)
	}

	// Should collect errors for:
	// 1. Empty line (line 2)
	// 2. Invalid level "X" (line 3)
	// 3. Missing tag (line 4) - "0" alone
	// 4. Whitespace only (line 5)
	// 5. XRef without tag (line 6)
	expectedErrors := 5
	if len(parseErrors) != expectedErrors {
		t.Errorf("Expected %d parse errors, got %d", expectedErrors, len(parseErrors))
		for i, e := range parseErrors {
			t.Logf("Error %d: line %d: %s", i, e.Line, e.Message)
		}
	}

	// Should still parse valid lines (HEAD and TRLR), plus the reported
	// "0 @I1@" line, kept so it owns any subordinate lines (#398)
	if len(lines) != 3 {
		t.Errorf("Expected 3 lines, got %d", len(lines))
	}
}

// TestParseWithOptions_ErrorDetails verifies that parse errors have correct details
func TestParseWithOptions_ErrorDetails(t *testing.T) {
	p := NewParser()

	input := `0 HEAD
BAD_LINE_HERE
0 TRLR`

	opts := &ParseOptions{Lenient: true}
	_, parseErrors, _ := p.ParseWithOptions(strings.NewReader(input), opts)

	if len(parseErrors) != 1 {
		t.Fatalf("Expected 1 parse error, got %d", len(parseErrors))
	}

	err := parseErrors[0]
	if err.Line != 2 {
		t.Errorf("Error line = %d, want 2", err.Line)
	}
	if err.Context != "BAD_LINE_HERE" {
		t.Errorf("Error context = %q, want %q", err.Context, "BAD_LINE_HERE")
	}
	if err.Message == "" {
		t.Error("Error message should not be empty")
	}
}

// TestParseWithOptions_MatchesParseBehavior verifies that strict mode matches Parse()
func TestParseWithOptions_MatchesParseBehavior(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5
0 TRLR`

	// Parse with regular Parse()
	p1 := NewParser()
	lines1, err1 := p1.Parse(strings.NewReader(input))

	// Parse with ParseWithOptions (strict mode)
	p2 := NewParser()
	lines2, parseErrors2, fatalErr2 := p2.ParseWithOptions(strings.NewReader(input), &ParseOptions{Lenient: false})

	// Both should succeed
	if err1 != nil {
		t.Fatalf("Parse() error: %v", err1)
	}
	if fatalErr2 != nil {
		t.Fatalf("ParseWithOptions() fatal error: %v", fatalErr2)
	}
	if len(parseErrors2) != 0 {
		t.Errorf("ParseWithOptions() should have no parse errors in strict mode")
	}

	// Should have same number of lines
	if len(lines1) != len(lines2) {
		t.Errorf("Parse() returned %d lines, ParseWithOptions() returned %d", len(lines1), len(lines2))
	}

	// Lines should match
	for i := range lines1 {
		if lines1[i].Level != lines2[i].Level ||
			lines1[i].Tag != lines2[i].Tag ||
			lines1[i].Value != lines2[i].Value ||
			lines1[i].XRef != lines2[i].XRef {
			t.Errorf("Line %d mismatch", i)
		}
	}
}

// Test lineScanner.Consumed reports each token's byte width, terminator
// included, so the widths sum to the input length (#502).
func TestLineScannerConsumed(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []int
	}{
		{name: "LF", input: "0 HEAD\n1 GEDC\n", want: []int{7, 7}},
		{name: "CRLF", input: "0 HEAD\r\n1 GEDC\r\n", want: []int{8, 8}},
		{name: "CR", input: "0 HEAD\r1 GEDC\r", want: []int{7, 7}},
		{name: "mixed", input: "0 HEAD\r\n1 GEDC\n2 VERS\r0 TRLR\r\n", want: []int{8, 7, 7, 8}},
		{name: "no trailing newline", input: "0 HEAD\n0 TRLR", want: []int{7, 6}},
		{name: "empty lines", input: "\n\r\n\r", want: []int{1, 2, 1}},
	}

	readers := []struct {
		name string
		wrap func(string) io.Reader
	}{
		{name: "whole", wrap: func(s string) io.Reader { return strings.NewReader(s) }},
		// One byte per read splits every CRLF pair across reads.
		{name: "one byte", wrap: func(s string) io.Reader { return iotest.OneByteReader(strings.NewReader(s)) }},
	}

	for _, tt := range tests {
		for _, r := range readers {
			t.Run(tt.name+"/"+r.name, func(t *testing.T) {
				s := newLineScanner(r.wrap(tt.input))
				var got []int
				sum := 0
				for s.Scan() {
					got = append(got, s.Consumed())
					sum += s.Consumed()
				}
				if err := s.Err(); err != nil {
					t.Fatalf("unexpected scan error: %v", err)
				}
				if sum != len(tt.input) {
					t.Errorf("sum of Consumed() = %d, want %d", sum, len(tt.input))
				}
				if fmt.Sprint(got) != fmt.Sprint(tt.want) {
					t.Errorf("Consumed() per token = %v, want %v", got, tt.want)
				}
				if c := s.Consumed(); c != 0 {
					t.Errorf("Consumed() after scan ended = %d, want 0", c)
				}
			})
		}
	}
}

// TestParseWithOptions_TolerateOnly verifies that lenient parsing stops after
// the first error not matching TolerateOnly, having collected the ones that do.
func TestParseWithOptions_TolerateOnly(t *testing.T) {
	input := "0 @I 1@ INDI\ninvalid1\ninvalid2\n0 TRLR\n"
	lines, parseErrors, fatalErr := NewParser().ParseWithOptions(strings.NewReader(input), &ParseOptions{
		Lenient:      true,
		TolerateOnly: ErrXRefContainsSpace,
	})
	if fatalErr != nil {
		t.Fatalf("unexpected fatal error: %v", fatalErr)
	}
	if len(parseErrors) != 2 || parseErrors[0].Line != 1 || parseErrors[1].Line != 2 {
		t.Fatalf("parseErrors = %v, want errors on lines 1 and 2", parseErrors)
	}
	if len(lines) != 1 || lines[0].XRef != "@I 1@" {
		t.Errorf("lines = %v, want only the recovered line 1", lines)
	}
}

// TestParseWithOptions_TolerateOnlyPastMaxErrors verifies that the error that
// stops parsing is returned even when MaxErrors is already reached, so the
// truncated lines never come back without a cause.
func TestParseWithOptions_TolerateOnlyPastMaxErrors(t *testing.T) {
	input := "0 @I 1@ INDI\ninvalid1\n0 TRLR\n"
	lines, parseErrors, fatalErr := NewParser().ParseWithOptions(strings.NewReader(input), &ParseOptions{
		Lenient:      true,
		MaxErrors:    1,
		TolerateOnly: ErrXRefContainsSpace,
	})
	if fatalErr != nil {
		t.Fatalf("unexpected fatal error: %v", fatalErr)
	}
	if len(parseErrors) != 2 || parseErrors[1].Line != 2 {
		t.Fatalf("parseErrors = %v, want the tolerated line 1 and the stopping line 2", parseErrors)
	}
	if len(lines) != 1 {
		t.Errorf("lines = %v, want only the recovered line 1", lines)
	}
}
