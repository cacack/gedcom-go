package decoder

import (
	"bytes"
	"math"
	"os"
	"regexp"
	"runtime"
	"strconv"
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
// input-limit rule does not cover its own peak figure.
func checkMemoryClaim(t *testing.T, claim memoryClaim, hold func(data []byte) any) {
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

// maxValuesRow reads the guide's row for decodes with MaxValues set, written
// as "| With `MaxValues` set to *M* / N, … | … | N× peak, N× retained on an
// error | *M* / N |": the divisors of its two rules and its peak figure.
func maxValuesRow(t *testing.T) (valuesDivisor, inputDivisor, peak float64) {
	t.Helper()
	guide, err := os.ReadFile(untrustedInputGuide)
	if err != nil {
		t.Fatalf("reading the guide: %v", err)
	}
	row := regexp.MustCompile("(?m)^\\| With `MaxValues` set to \\*M\\* / (\\d+),[^\\n]*\\| (\\d+)× peak, 0× retained on an error \\| \\*M\\* / (\\d+) \\|$").FindSubmatch(guide)
	if row == nil {
		t.Fatalf("%s has no sizing row for MaxValues stating \"With `MaxValues` set to *M* / N, … | N× peak, 0× retained on an error | *M* / N\"", untrustedInputGuide)
	}
	number := func(b []byte) float64 {
		n, err := strconv.ParseFloat(string(b), 64)
		if err != nil {
			t.Fatalf("parsing %q: %v", b, err)
		}
		return n
	}
	return number(row[1]), number(row[3]), number(row[2])
}

// TestMaxValuesMemoryWithinDocumentedRule holds a decode with MaxValues to
// the guide's rule: a budget M, an input of M / input divisor bytes and
// MaxValues of M / values divisor. Each hostile shape, at exactly the input
// limit, must peak under M and, as it is rejected, retain nothing.
func TestMaxValuesMemoryWithinDocumentedRule(t *testing.T) {
	skipMemoryClaims(t)
	valuesDivisor, inputDivisor, peakClaim := maxValuesRow(t)
	if inputDivisor < peakClaim {
		t.Errorf("the guide's input rule M / %.0f does not cover its stated peak of %.0f×", inputDivisor, peakClaim)
	}
	budget := float64(memoryClaimBytes) * inputDivisor
	maxValues := int(budget / valuesDivisor)
	decodeRecord := func(data []byte) any {
		for raw, err := range parser.Records(bytes.NewReader(data)) {
			if err != nil {
				t.Fatal(err)
			}
			if _, err := DecodeRecord(raw, gedcom.Version551, &DecodeOptions{MaxValues: maxValues}); err != nil {
				return err
			}
		}
		return nil
	}
	decode := func(data []byte) any {
		doc, err := DecodeWithOptions(bytes.NewReader(data), &DecodeOptions{MaxValues: maxValues})
		if doc != nil {
			return doc
		}
		return err
	}
	decodeStream := func(data []byte) any {
		for _, err := range DecodeStream(bytes.NewReader(data), &DecodeOptions{MaxValues: maxValues}) {
			if err != nil {
				return err
			}
		}
		return nil
	}
	shapes := append([]struct{ name, prefix, line string }{}, nestedShapes...)
	for _, s := range hostileShapes {
		shapes = append(shapes, struct{ name, prefix, line string }{s.name, s.prefix, s.line})
	}
	for _, shape := range shapes {
		data := repeatedLineFile(shape.prefix, shape.line, memoryClaimBytes)
		for name, hold := range map[string]func([]byte) any{"Decode": decode, "DecodeRecord": decodeRecord, "DecodeStream": decodeStream} {
			var held any
			retained, peak := heapCost(func() any { held = hold(data); return held })
			t.Logf("%-32s %-12s retained %6.0f bytes, peak %5.1f× the input", shape.name, name, retained, peak/float64(len(data)))
			if peak > peakClaim*float64(len(data)) {
				t.Errorf("%s via %s peaked at %.1f× the input; the guide states %.0f×", shape.name, name, peak/float64(len(data)), peakClaim)
			}
			if _, rejected := held.(error); rejected && retained > float64(len(data))/10 {
				t.Errorf("%s via %s retained %.0f bytes after its error", shape.name, name, retained)
			}
		}
	}
}
