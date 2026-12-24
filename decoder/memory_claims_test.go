package decoder

import (
	"bytes"
	"math"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/parser"
)

// untrustedInputGuide states, in its "Sizing io.LimitReader" table, the worst
// memory each API was measured to need per input byte. SECURITY.md makes
// memory beyond those figures a vulnerability, so the tests below hold the
// decoder to them.
const untrustedInputGuide = "../docs/guides/untrusted-input.md"

// memoryClaimBytes is the size of each generated input. The multipliers do
// not change with size (checked at 8 MiB, 20 MB and 40 MB), so a small input
// keeps the test's own memory near 200 MB.
const memoryClaimBytes = 1 << 20

// hostileShapes are inputs of one short line repeated, each the most
// expensive found for a kind of typed value: a 6- or 7-byte line that makes
// the decoder build a whole struct. The first is the worst of about 3,400
// one-line shapes swept on 2026-12-21.
var hostileShapes = []struct {
	name   string
	prefix string // the record the lines sit in, or "" for level-0 lines
	line   string
}{
	{"events in one individual", "0 @I1@ INDI\n", "1 CHR\n"},
	{"events in one family", "0 @F1@ FAM\n", "1 DIV\n"},
	{"attributes in one individual", "0 @I1@ INDI\n", "1 SSN\n"},
	{"names in one individual", "0 @I1@ INDI\n", "1 NAME\n"},
	{"family links in one individual", "0 @I1@ INDI\n", "1 FAMC\n"},
	{"citations in one individual", "0 @I1@ INDI\n", "1 SOUR\n"},
	{"family records", "", "0 FAM\n"},
	{"individual records", "", "0 INDI\n"},
	{"unknown lines in one individual", "0 @I1@ INDI\n", "1 A\n"},
}

// repeatedLineFile returns a GEDCOM 5.5.1 file of about size bytes: prefix,
// then line repeated.
func repeatedLineFile(prefix, line string, size int) []byte {
	var buf bytes.Buffer
	buf.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n")
	buf.WriteString(prefix)
	for buf.Len() < size {
		buf.WriteString(line)
	}
	buf.WriteString("0 TRLR\n")
	return buf.Bytes()
}

// heapCost runs hold and returns the heap it needed, in bytes: retained is
// what its result still holds after a collection, peak the highest in-use
// heap sampled while it ran. Peak includes garbage not yet collected, so it
// varies from run to run; retained does not.
func heapCost(hold func() any) (retained, peak float64) {
	runtime.GC()
	runtime.GC() // a second cycle frees what the first only made unreachable
	var before runtime.MemStats
	runtime.ReadMemStats(&before)

	var highest atomic.Uint64
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		var m runtime.MemStats
		for {
			runtime.ReadMemStats(&m)
			if m.HeapAlloc > highest.Load() {
				highest.Store(m.HeapAlloc)
			}
			select {
			case <-stop:
				return
			case <-time.After(200 * time.Microsecond):
			}
		}
	}()
	held := hold()
	close(stop)
	<-stopped

	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(held)
	return float64(after.HeapAlloc) - float64(before.HeapAlloc),
		float64(highest.Load()) - float64(before.HeapAlloc)
}

// memoryClaim is one row of the guide's sizing table: the worst case it
// states for an API, and the divisor of its input-limit rule.
type memoryClaim struct {
	peak, retained, divisor float64
}

// readMemoryClaim returns the sizing-table row whose first cell starts with
// api, written as "| `api`… | … | 200× peak, 185× retained | *M* / 225 |".
func readMemoryClaim(t *testing.T, api string) memoryClaim {
	t.Helper()
	guide, err := os.ReadFile(untrustedInputGuide)
	if err != nil {
		t.Fatalf("reading the guide: %v", err)
	}
	row := regexp.MustCompile(`(?m)^\| ` + regexp.QuoteMeta(api) +
		`[^\n]*\| (\d+)× peak, (\d+)× retained \| \*M\* / (\d+) \|$`).FindSubmatch(guide)
	if row == nil {
		t.Fatalf("%s has no sizing row for %s stating \"N× peak, N× retained | *M* / N\"", untrustedInputGuide, api)
	}
	number := func(b []byte) float64 {
		n, err := strconv.ParseFloat(string(b), 64)
		if err != nil {
			t.Fatalf("parsing %q: %v", b, err)
		}
		return n
	}
	return memoryClaim{peak: number(row[1]), retained: number(row[2]), divisor: number(row[3])}
}

// checkMemoryClaim fails if any shape retained more than the guide states, if
// the guide states more than a tenth above the worst shape, or if its
// input-limit rule does not cover its own peak figure. It returns the highest
// peak of any shape, in bytes per input byte.
func checkMemoryClaim(t *testing.T, claim memoryClaim, hold func(data []byte) any) (worstPeak float64) {
	t.Helper()
	if claim.divisor <= claim.peak {
		t.Errorf("the guide's rule M / %.0f does not cover its stated peak of %.0f×", claim.divisor, claim.peak)
	}
	worst := 0.0
	for _, shape := range hostileShapes {
		data := repeatedLineFile(shape.prefix, shape.line, memoryClaimBytes)
		retained, peak := heapCost(func() any { return hold(data) })
		retained, peak = retained/float64(len(data)), peak/float64(len(data))
		t.Logf("%-32s retained %6.1f×, peak %6.1f×", shape.name, retained, peak)
		worst = math.Max(worst, retained)
		worstPeak = math.Max(worstPeak, peak)
		if math.Round(retained) > claim.retained {
			t.Errorf("%s (%q repeated) retained %.1f× the input; the guide states a worst case of %.0f×. "+
				"Lower the memory, or raise the figures and the rule in %s: SECURITY.md makes memory beyond them a vulnerability",
				shape.name, shape.line, retained, claim.retained, untrustedInputGuide)
		}
	}
	if worst < 0.9*claim.retained {
		t.Errorf("the worst shape retained %.1f×, well under the %.0f× the guide states: lower the guide's figures and rule",
			worst, claim.retained)
	}
	return worstPeak
}

// skipMemoryClaims skips where the heap figures would not be the documented
// ones, or the test's memory is unwelcome.
func skipMemoryClaims(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("Skipping memory claims test in short mode")
	}
	if raceDetectorEnabled {
		t.Skip("Skipping memory claims test under the race detector (memory amplification)")
	}
}

// TestDecodeMemoryWithinDocumentedWorstCase holds Decode to the worst case
// the guide states for it.
func TestDecodeMemoryWithinDocumentedWorstCase(t *testing.T) {
	skipMemoryClaims(t)
	claim := readMemoryClaim(t, "`decoder.Decode`")
	checkMemoryClaim(t, claim, func(data []byte) any {
		doc, err := Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return doc
	})
}

// TestDecodeRecordMemoryWithinDocumentedWorstCase does the same for the
// streaming path: parser.Records with each record passed to DecodeRecord. A
// caller holds one raw record and its typed form at a time, and here one
// record is nearly the whole input.
func TestDecodeRecordMemoryWithinDocumentedWorstCase(t *testing.T) {
	skipMemoryClaims(t)
	claim := readMemoryClaim(t, "The same, each record passed to `decoder.DecodeRecord`")
	checkMemoryClaim(t, claim, func(data []byte) any {
		type pair struct {
			raw    *parser.RawRecord
			record *gedcom.Record
		}
		var largest pair
		for raw, err := range parser.Records(bytes.NewReader(data)) {
			if err != nil {
				t.Fatal(err)
			}
			record, err := DecodeRecord(raw, gedcom.Version551, nil)
			if err != nil {
				t.Fatal(err)
			}
			if largest.raw == nil || len(raw.Lines) > len(largest.raw.Lines) {
				largest = pair{raw, record}
			}
		}
		return largest
	})
}

// TestDecodeRecordsMemoryWithinDocumentedWorstCase does the same for
// DecodeRecords. It builds each entity twice, so its peak, not what it
// retains, sets its rule; the peak is held to that rule.
func TestDecodeRecordsMemoryWithinDocumentedWorstCase(t *testing.T) {
	skipMemoryClaims(t)
	claim := readMemoryClaim(t, "`decoder.DecodeRecords`")
	peak := checkMemoryClaim(t, claim, func(data []byte) any {
		records, _, err := DecodeRecords(bytes.NewReader(recordsOnly(data)), fragmentTarget(), nil)
		if err != nil {
			t.Fatal(err)
		}
		return records
	})
	if peak > claim.divisor {
		t.Errorf("DecodeRecords peaked at %.0f× the input, over the guide's rule M / %.0f", peak, claim.divisor)
	}
}

// fragmentTarget returns the document the memory tests decode fragments for.
func fragmentTarget() *gedcom.Document {
	return &gedcom.Document{Header: &gedcom.Header{Version: gedcom.Version551, DeclaredVersion: gedcom.Version551}}
}

// recordsOnly returns the lines of a repeatedLineFile between its header and
// trailer: the fragment DecodeRecords takes.
func recordsOnly(data []byte) []byte {
	const headEnd = "1 CHAR UTF-8\n"
	return bytes.TrimSuffix(data[bytes.Index(data, []byte(headEnd))+len(headEnd):], []byte("0 TRLR\n"))
}

// maxValuesClaim is one of the guide's rows for decodes with MaxValues set.
type maxValuesClaim struct {
	valuesDivisor, maxDiagnostics float64 // the settings the row asks for
	memoryClaim
}

// readMaxValuesClaim returns the guide's MaxValues row for api, written as
// "| With `MaxValues` set to *M* / N and `MaxDiagnostics` to N: api… | … |
// N× peak, N× retained, 0× after an error | *M* / N |".
func readMaxValuesClaim(t *testing.T, api string) maxValuesClaim {
	t.Helper()
	guide, err := os.ReadFile(untrustedInputGuide)
	if err != nil {
		t.Fatalf("reading the guide: %v", err)
	}
	row := regexp.MustCompile("(?m)^\\| With `MaxValues` set to \\*M\\* / (\\d+) and `MaxDiagnostics` to (\\d+): " + regexp.QuoteMeta(api) +
		"[^\\n]*\\| (\\d+)× peak, (\\d+)× retained, 0× after an error \\| \\*M\\* / (\\d+) \\|$").FindSubmatch(guide)
	if row == nil {
		t.Fatalf("%s has no MaxValues sizing row for %s", untrustedInputGuide, api)
	}
	var n [5]float64
	for i := range n {
		if n[i], err = strconv.ParseFloat(string(row[i+1]), 64); err != nil {
			t.Fatalf("parsing %q: %v", row[i+1], err)
		}
	}
	return maxValuesClaim{n[0], n[1], memoryClaim{peak: n[2], retained: n[3], divisor: n[4]}}
}

// mixedShapes spend the whole of MaxValues on counted lines and the rest of
// the input on the costliest lines it does not count, so the decode is
// accepted: the worst case with the option set, where a file of counted lines
// alone is rejected.
var mixedShapes = []struct{ name, counted, filler string }{
	{"events, then unknown lines", "1 CHR\n", "1 A\n"},
	{"events, then media links", "1 CHR\n", "1 OBJE\n"},
	{"events, then lines each with a diagnostic", "1 CHR\n", "1 NO\n"},
	{"events with places, then unknown lines", "1 CHR\n2 ADDR\n2 PLAC\n", "1 A\n"},
	{"events with places, then places", "1 CHR\n2 ADDR\n2 PLAC\n", "2 PLAC\n"},
	{"events with places, then media links", "1 CHR\n2 ADDR\n2 PLAC\n", "1 OBJE\n"},
}

// maxValuesInputs returns the inputs for a limit of maxValues: each hostile
// and nested shape, and each mixed shape up to exactly the limit.
func maxValuesInputs(maxValues int) map[string][]byte {
	inputs := make(map[string][]byte)
	for _, s := range hostileShapes {
		inputs[s.name] = repeatedLineFile(s.prefix, s.line, memoryClaimBytes)
	}
	for _, s := range nestedShapes {
		inputs[s.name] = repeatedLineFile(s.prefix, s.line, memoryClaimBytes)
	}
	for _, s := range mixedShapes {
		// The individual is itself one value.
		events := min(maxValues-1, memoryClaimBytes/len(s.counted))
		inputs[s.name] = repeatedLineFile("0 @I1@ INDI\n"+strings.Repeat(s.counted, events), s.filler, memoryClaimBytes)
	}
	return inputs
}

// TestMaxValuesMemoryWithinDocumentedRule holds decodes with MaxValues to the
// guide's rules. For a budget M, each input is M / input divisor bytes and
// MaxValues and MaxDiagnostics are as the row says. Every input must peak
// under M, retain no more than the row states and, if rejected, nothing. The
// peak is held to M, not to the row's figure, as it varies between runs.
func TestMaxValuesMemoryWithinDocumentedRule(t *testing.T) {
	skipMemoryClaims(t)
	type api struct {
		name string
		hold func(data []byte, opts *DecodeOptions) (any, error)
	}
	rows := []struct {
		first string // the API the row names first
		apis  []api
	}{
		{"`decoder.DecodeWithOptions`", []api{
			{"DecodeWithOptions", func(data []byte, opts *DecodeOptions) (any, error) {
				return DecodeWithOptions(bytes.NewReader(data), opts)
			}},
			{"DecodeWithDiagnostics", func(data []byte, opts *DecodeOptions) (any, error) {
				return DecodeWithDiagnostics(bytes.NewReader(data), opts)
			}},
			{"DecodeRecord", holdLargestRecord},
		}},
		{"`decoder.DecodeRecords`", []api{
			{"DecodeRecords", func(data []byte, opts *DecodeOptions) (any, error) {
				records, _, err := DecodeRecords(bytes.NewReader(recordsOnly(data)), fragmentTarget(), opts)
				return records, err
			}},
			{"DecodeStream", holdLargestItem},
		}},
	}
	for _, row := range rows {
		claim := readMaxValuesClaim(t, row.first)
		if claim.divisor <= claim.peak {
			t.Errorf("the guide's rule M / %.0f does not cover its stated peak of %.0f×", claim.divisor, claim.peak)
		}
		opts := &DecodeOptions{
			MaxValues:      int(memoryClaimBytes * claim.divisor / claim.valuesDivisor),
			MaxDiagnostics: int(claim.maxDiagnostics),
		}
		inputs := maxValuesInputs(opts.MaxValues)
		worst := 0.0
		for _, api := range row.apis {
			for shape, data := range inputs {
				var err error
				retained, peak := heapCost(func() any {
					var held any
					held, err = api.hold(data, opts)
					return held
				})
				retained, peak = retained/float64(len(data)), peak/float64(len(data))
				t.Logf("%-42s %-22s retained %5.1f×, peak %5.1f×, err %v", shape, api.name, retained, peak, err)
				worst = math.Max(worst, retained)
				if peak > claim.divisor {
					t.Errorf("%s via %s peaked at %.0f× the input, over the guide's rule M / %.0f", shape, api.name, peak, claim.divisor)
				}
				if math.Round(retained) > claim.retained {
					t.Errorf("%s via %s retained %.1f× the input; the guide states %.0f×", shape, api.name, retained, claim.retained)
				}
				if err != nil && retained > 0.1 {
					t.Errorf("%s via %s retained %.1f× the input after its error", shape, api.name, retained)
				}
			}
		}
		if worst < 0.9*claim.retained {
			t.Errorf("the worst shape retained %.1f×, well under the %.0f× the guide states: lower the guide's figures", worst, claim.retained)
		}
	}
}

// holdLargestRecord passes each record of data to DecodeRecord and returns
// the largest, raw and typed.
func holdLargestRecord(data []byte, opts *DecodeOptions) (any, error) {
	type pair struct {
		raw    *parser.RawRecord
		record *gedcom.Record
	}
	var largest pair
	for raw, err := range parser.Records(bytes.NewReader(data)) {
		if err != nil {
			return nil, err
		}
		record, err := DecodeRecord(raw, gedcom.Version551, opts)
		if err != nil {
			return nil, err
		}
		if largest.raw == nil || len(raw.Lines) > len(largest.raw.Lines) {
			largest = pair{raw, record}
		}
	}
	return largest, nil
}

// holdLargestItem reads data with DecodeStream and returns its largest item.
func holdLargestItem(data []byte, opts *DecodeOptions) (any, error) {
	var largest *StreamItem
	for item, err := range DecodeStream(bytes.NewReader(data), opts) {
		if err != nil {
			return nil, err
		}
		if item.Record != nil && (largest == nil || len(item.Record.Tags) > len(largest.Record.Tags)) {
			largest = item
		}
	}
	return largest, nil
}
