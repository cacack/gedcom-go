package integration

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	gedcomgo "github.com/cacack/gedcom-go/v3"
	"github.com/cacack/gedcom-go/v3/internal/testcorpus"
)

// Byte-level round-trip: compare the bytes we write against the bytes we read,
// rather than comparing two decoded documents.
//
// TestRoundTrip and gedcomtesting.AssertRoundTrip compare decode(input) against
// decode(encode(decode(input))). That is a fixpoint check: anything both decode
// passes lose identically is invisible to it. Header collapse (#429), CONC
// leading spaces (#426) and charset mismatch (#425) all survived that check for
// exactly this reason — the loss happens before the comparison, symmetrically.
//
// Comparing against the original bytes has no such blind spot. The cost is that
// it also sees legitimate normalization, so the small set of differences we
// accept is enumerated in normalizeGEDCOM below and nowhere else.
//
// The known-bad lists, in internal/testcorpus, are self-cleaning: a fixture that starts passing fails the
// test asking to be promoted, and a fixture that starts failing fails the test
// as a regression. Fixing an issue deletes entries; nothing goes stale quietly.

// valuelessLine matches a line carrying no value: "1 CONT", "0 @I1@ INDI".
// GEDCOM makes the delimiter space optional when the value is empty, so
// "1 CONT " and "1 CONT" denote the same thing and the encoder writes the
// shorter form.
//
// It also matches a line whose value is nothing but spaces ("2 CONT" followed
// by four spaces), and that is deliberate (#876): the parser reads a
// whitespace-only value as no value at all (parser.trimDelimiter), so the
// document holds an empty value and the encoder writes a bare "2 CONT". A
// space followed by anything other than spaces is payload, and its loss is
// #426. To keep such a line's bytes, encode with PreserveLayout, which writes
// an unchanged line exactly as it was read (see layout_roundtrip_test.go).
var valuelessLine = regexp.MustCompile(`^\d+ (@[^@]+@ )?[A-Za-z_][A-Za-z0-9_]* +$`)

// charLine matches the level-1 CHAR declaration.
var charLine = regexp.MustCompile(`^1 CHAR .+$`)

// normalizeGEDCOM applies the differences we accept, and only those:
// a UTF-8 BOM, the choice of line terminator, a trailing delimiter space on a
// valueless line, a trailing blank line at end of file, and the charset the
// CHAR line declares.
//
// CHAR is accepted because the encoder writes UTF-8 whatever it read and now
// declares that (#425) -- a file that says ANSEL over UTF-8 bytes is one this
// library cannot re-read. The declaration is normalized on both sides rather
// than skipped, so a missing CHAR line is still a difference; only its value is
// exempt. compatibility.md records the same normalization.
//
// Note this does not make a non-UTF-8 fixture comparable: its *payload* bytes
// are still ANSEL or UTF-16 in the original and UTF-8 in the output. Those
// fixtures are listed in testcorpus.HeaderKnownBad and BodyKnownBad with that as the
// reason.
func normalizeGEDCOM(b []byte) string {
	b = bytes.TrimPrefix(b, []byte("\xEF\xBB\xBF"))
	s := string(b)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")

	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, l := range lines {
		if valuelessLine.MatchString(l) {
			lines[i] = strings.TrimRight(l, " ")
		}
		if charLine.MatchString(lines[i]) {
			lines[i] = "1 CHAR <normalized>"
		}
	}
	return strings.Join(lines, "\n")
}

// splitHeader returns the HEAD block and everything from the first non-HEAD
// level-0 line onward, so the two can be asserted independently. The split
// existed because header collapse (#429) would otherwise have masked every body
// difference; it stays because the two have genuinely different failure modes --
// a header can be synthesized where none existed, which no record can.
func splitHeader(s string) (header, body string) {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if i == 0 {
			continue
		}
		if strings.HasPrefix(l, "0 ") && !strings.HasPrefix(l, "0 HEAD") {
			return strings.Join(lines[:i], "\n"), strings.Join(lines[i:], "\n")
		}
	}
	return s, ""
}

func TestByteRoundTrip(t *testing.T) {
	for _, path := range testcorpus.Fixtures(t) {
		t.Run(path, func(t *testing.T) {
			orig, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}

			doc, decErr := gedcomgo.Decode(bytes.NewReader(orig))
			var buf bytes.Buffer
			encErr := error(nil)
			if decErr == nil {
				encErr = gedcomgo.Encode(&buf, doc)
			}

			reason, expectedBad := testcorpus.Undecodable[path]
			switch {
			case decErr == nil && encErr == nil && expectedBad:
				t.Fatalf("fixture now round-trips but is listed as undecodable (%s); remove it from testcorpus.Undecodable", reason)
			case decErr != nil && !expectedBad:
				t.Fatalf("decode failed and the fixture is not listed as testcorpus.Undecodable: %v", decErr)
			case encErr != nil && !expectedBad:
				t.Fatalf("encode failed and the fixture is not listed as testcorpus.Undecodable: %v", encErr)
			case expectedBad:
				return
			}

			wantHeader, wantBody := splitHeader(normalizeGEDCOM(orig))
			gotHeader, gotBody := splitHeader(normalizeGEDCOM(buf.Bytes()))

			t.Run("header", func(t *testing.T) {
				match := wantHeader == gotHeader
				reason, known := testcorpus.HeaderKnownBad[path]
				switch {
				case match && known:
					t.Errorf("header now round-trips; remove %q from testcorpus.HeaderKnownBad (was: %s)", path, reason)
				case !match && !known:
					t.Errorf("header does not round-trip:\n%s", firstDiff(wantHeader, gotHeader))
				}
			})

			t.Run("body", func(t *testing.T) {
				match := wantBody == gotBody
				reason, known := testcorpus.BodyKnownBad[path]
				switch {
				case match && known:
					t.Errorf("body now round-trips; remove %q from testcorpus.BodyKnownBad (was: %s)", path, reason)
				case !match && !known:
					t.Errorf("body does not round-trip:\n%s", firstDiff(wantBody, gotBody))
				}
			})
		})
	}
}

// firstDiff reports the first differing line with a little context, which is
// far more useful than a full dump of two multi-thousand-line documents.
func firstDiff(want, got string) string {
	w := strings.Split(want, "\n")
	g := strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		var a, b string
		if i < len(w) {
			a = w[i]
		}
		if i < len(g) {
			b = g[i]
		}
		if a != b {
			return fmt.Sprintf("  line %d\n  want: %q\n  got:  %q", i+1, a, b)
		}
	}
	return fmt.Sprintf("  (no differing line; %d lines vs %d)", len(w), len(g))
}
