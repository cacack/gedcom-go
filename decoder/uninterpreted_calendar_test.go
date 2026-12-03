package decoder

import (
	"strings"
	"testing"
)

// TestDecodeUninterpretedCalendar covers issue #1032: a 5.5.1 date in the
// @#DROMAN@ or @#DUNKNOWN@ calendar is valid, so it draws no INVALID_VALUE
// and is kept as written. A 7.0 document has no such escape and reports it.
func TestDecodeUninterpretedCalendar(t *testing.T) {
	body := "0 @I1@ INDI\n1 PROB\n2 DATE @#DUNKNOWN@ 1871\n1 WILL\n2 DATE @#DROMAN@ 1860\n0 TRLR\n"
	tests := []struct {
		version   string
		wantDiags int
	}{
		{"5.5.1", 0},
		{"5.5", 0},
		{"7.0", 2},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			input := "0 HEAD\n1 GEDC\n2 VERS " + tt.version + "\n1 CHAR UTF-8\n" + body
			result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
			if err != nil {
				t.Fatalf("DecodeWithDiagnostics() error = %v", err)
			}
			var diags []Diagnostic
			for _, d := range result.Diagnostics {
				if d.Code == CodeInvalidValue {
					diags = append(diags, d)
				}
			}
			if len(diags) != tt.wantDiags {
				t.Errorf("INVALID_VALUE diagnostics = %v, want %d", diags, tt.wantDiags)
			}
			events := result.Document.GetIndividual("@I1@").Events
			if len(events) != 2 || events[0].Date != "@#DUNKNOWN@ 1871" || events[1].Date != "@#DROMAN@ 1860" {
				t.Errorf("events = %+v, want both dates as written", events)
			}
		})
	}
}
