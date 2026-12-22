package validator

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cacack/gedcom-go/v3/charset"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/parser"
	"github.com/cacack/gedcom-go/v3/version"
)

// Issue #1028: for the checks both validators run, the streaming pipeline
// (parser.Records -> decoder.DecodeRecord -> ValidateRecord, Finalize) and
// ValidateAll report the same issues on the same file.

// inMemoryOnlyCodes lists the codes ValidateAll reports and the
// StreamingValidator does not, because the check needs more than one record
// at a time (the header, the record a pointer names, every record) or is not
// a per-record conformance check. It is the list on
// [StreamingValidator.ValidateRecord]; keep the two in step.
var inMemoryOnlyCodes = codeSet(
	// The header and encoding checks: the streaming validator never sees a
	// decoded header.
	CodeMissingSUBM, CodeInvalidEncodingForVersion, CodeBannedControlCharacter,
	// Date logic across records.
	CodeChildBeforeParent, CodeMarriageBeforeBirth, CodeUnreasonableParentAge,
	CodeMarriageAfterDeath, CodeBirthAfterParentDeath, CodeAncestryCycle,
	// The other side of a family link.
	CodeUnreciprocatedFAMC, CodeUnreciprocatedFAMS, CodeUnreciprocatedHUSB,
	CodeUnreciprocatedWIFE, CodeUnreciprocatedCHIL,
	// Record checks ValidateAll runs that ValidateRecord does not.
	CodeMissingName, CodeEmptyFamily, CodeXRefTooLong, CodeOverlappingNotePointers, CodeNilElement,
	CodeUnpairedTextTags, CodeUnpairedTags,
	// Duplicate detection.
	CodePotentialDuplicate, CodeDuplicateDetectionLimited,
)

// streamingOnlyCodes lists the codes the StreamingValidator reports and
// ValidateAll does not: the file-structure checks the decoder makes for a
// decoded Document instead (#1027).
var streamingOnlyCodes = codeSet(CodeDuplicateHEAD, CodeContentAfterTRLR, CodeMissingTRLR, CodeMissingHEAD)

func codeSet(codes ...string) map[string]bool {
	set := make(map[string]bool, len(codes))
	for _, c := range codes {
		set[c] = true
	}
	return set
}

// parityKey is what makes two issues the same finding in the parity test.
func parityKey(i *Issue) string {
	return fmt.Sprintf("%s %s %s -> %s line %d", i.Severity, i.Code, i.RecordXRef, i.RelatedXRef, i.LineNumber)
}

// streamIssues runs the streaming pipeline over r at strict strictness. It
// returns ok false when the file does not parse or a record does not decode.
func streamIssues(r io.Reader, cross bool) (issues []Issue, ok bool) {
	var sv *StreamingValidator
	for raw, err := range parser.Records(charset.NewReader(r)) {
		if err != nil {
			return nil, false
		}
		var ver gedcom.Version
		if sv == nil {
			if raw.Type == "HEAD" {
				ver = version.DeclaredVersion(raw.Lines)
			}
			sv = NewStreamingValidator(StreamingOptions{Version: ver, Strictness: StrictnessStrict, CrossRecordChecks: cross})
		}
		rec, err := decoder.DecodeRecord(raw, ver, nil)
		if err != nil {
			return nil, false
		}
		issues = append(issues, sv.ValidateRecord(rec)...)
	}
	if sv == nil {
		return nil, false
	}
	return append(issues, sv.Finalize()...), true
}

// TestStreamingValidator_ParityWithValidateAll walks the testdata corpus and
// fails on any issue one validator reports and the other does not, outside
// the codes listed as one validator's alone.
func TestStreamingValidator_ParityWithValidateAll(t *testing.T) {
	t.Parallel()
	t.Run("default", func(t *testing.T) { checkParity(t, false, inMemoryOnlyCodes) })
	t.Run("cross-record", func(t *testing.T) { checkParity(t, true, inMemoryOnlyCodesWithCrossRecord) })
}

// checkParity compares the two validators over the corpus, leaving out the
// codes in skip from ValidateAll's side.
func checkParity(t *testing.T, cross bool, skip map[string]bool) {
	t.Parallel() // #846: overlaps the other corpus-wide walks
	if testing.Short() {
		t.Skip("skipping full-corpus scan in -short mode")
	}

	var files []string
	err := filepath.Walk("../testdata", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".ged") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking testdata: %v", err)
	}

	var compared, shared atomic.Int64
	t.Run("fixtures", func(t *testing.T) {
		for _, path := range files {
			t.Run(strings.TrimPrefix(filepath.ToSlash(path), "../testdata/"), func(t *testing.T) {
				t.Parallel()
				if raceDetectorEnabled && filepath.Base(path) == "longsword.ged" {
					t.Skip("skipping scale fixture under the race detector (memory amplification)")
				}
				data, err := os.ReadFile(path) // #nosec G304 -- path comes from walking the repo's own testdata
				if err != nil {
					t.Fatal(err)
				}
				doc, err := decoder.Decode(strings.NewReader(string(data)))
				if err != nil {
					return // malformed fixtures exercise the decoder, not this
				}
				streamed, ok := streamIssues(strings.NewReader(string(data)), cross)
				if !ok {
					return
				}
				batch := NewWithOptions(&ValidateOptions{
					Strictness:             StrictnessStrict,
					SkipDuplicateDetection: true,
				}).ValidateAll(doc)

				count := map[string]int{}
				for i := range batch {
					if !skip[batch[i].Code] {
						count[parityKey(&batch[i])]++
						shared.Add(1)
					}
				}
				for i := range streamed {
					if !streamingOnlyCodes[streamed[i].Code] {
						count[parityKey(&streamed[i])]--
					}
				}
				var diffs []string
				for k, n := range count {
					switch {
					case n > 0:
						diffs = append(diffs, fmt.Sprintf("ValidateAll only (x%d): %s", n, k))
					case n < 0:
						diffs = append(diffs, fmt.Sprintf("streaming only (x%d): %s", -n, k))
					}
				}
				compared.Add(1)
				if len(diffs) > 0 {
					sort.Strings(diffs)
					if len(diffs) > 20 {
						diffs = append(diffs[:20], fmt.Sprintf("... and %d more", len(diffs)-20))
					}
					t.Errorf("validators disagree:\n  %s", strings.Join(diffs, "\n  "))
				}
			})
		}
	})
	if compared.Load() == 0 || shared.Load() == 0 {
		t.Fatal("no issue was compared; the test would prove nothing")
	}
	t.Logf("compared %d issues across %d of %d fixtures", shared.Load(), compared.Load(), len(files))
}

// crossRecordCodes are the codes StreamingOptions.CrossRecordChecks adds.
var crossRecordCodes = []string{
	CodeChildBeforeParent, CodeMarriageBeforeBirth, CodeUnreasonableParentAge,
	CodeMarriageAfterDeath, CodeBirthAfterParentDeath, CodeAncestryCycle,
	CodeUnreciprocatedFAMC, CodeUnreciprocatedFAMS, CodeUnreciprocatedHUSB,
	CodeUnreciprocatedWIFE, CodeUnreciprocatedCHIL,
}

// inMemoryOnlyCodesWithCrossRecord is inMemoryOnlyCodes less the codes the
// option covers.
var inMemoryOnlyCodesWithCrossRecord = func() map[string]bool {
	set := map[string]bool{}
	for code := range inMemoryOnlyCodes {
		set[code] = true
	}
	for _, code := range crossRecordCodes {
		delete(set, code)
	}
	return set
}()
