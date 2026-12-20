package decoder

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// memoryBenchRecords is the number of individuals, and of families, in the
// generated file BenchmarkDecodeMemory decodes. 20,000 of each is about
// 4.4 MB and 270,000 lines: the shape of the file in issue #1139 at about an
// eighth of its size.
const memoryBenchRecords = 20000

// generateMemoryFixture returns a synthetic GEDCOM 5.5.1 file of n
// individuals and n families. Each individual has NAME, SEX, BIRT with DATE
// and PLAC, DEAT with DATE, a FAMC and a FAMS. Each family has HUSB and up to
// two CHIL.
func generateMemoryFixture(n int) []byte {
	var buf bytes.Buffer
	buf.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&buf, "0 @I%d@ INDI\n1 NAME Given%d /Surname%d/\n1 SEX M\n", i, i%500, i%1000)
		fmt.Fprintf(&buf, "1 BIRT\n2 DATE %d JAN %d\n2 PLAC Town%d, County, Country\n", 1+i%28, 1800+i%150, i%300)
		fmt.Fprintf(&buf, "1 DEAT\n2 DATE %d DEC %d\n", 1+i%28, 1860+i%150)
		fmt.Fprintf(&buf, "1 FAMC @F%d@\n1 FAMS @F%d@\n", i, i)
	}
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&buf, "0 @F%d@ FAM\n1 HUSB @I%d@\n", i, i)
		fmt.Fprintf(&buf, "1 CHIL @I%d@\n", i)
		if i%2 == 0 {
			fmt.Fprintf(&buf, "1 CHIL @I%d@\n", n+1-i)
		}
	}
	buf.WriteString("0 TRLR\n")
	return buf.Bytes()
}

// memoryBenchSink keeps the last decoded document reachable after the
// benchmark returns, so a -memprofile written at exit lists the document's
// holders under inuse_space.
var memoryBenchSink *gedcom.Document

// BenchmarkDecodeMemory decodes a generated file of memoryBenchRecords
// individuals and families and reports, beside B/op, two metrics per input
// byte: alloc-B/in-B (bytes allocated by one decode) and retained-B/in-B
// (heap still held after the decode returns, measured after a collection).
// Both are heap figures: peak resident memory is not reported. The figures
// as measured on 2026-12-20 are in
// docs/archive/decode-memory-1139.md. alloc-B/in-B uses process-wide TotalAlloc.
//
//	go test -bench BenchmarkDecodeMemory -run '^$' -benchmem ./decoder/
//	go test -bench BenchmarkDecodeMemory -run '^$' -benchtime 1x -memprofile mem.out -memprofilerate 1 ./decoder/
func BenchmarkDecodeMemory(b *testing.B) {
	if raceDetectorEnabled {
		b.Skip("Skipping memory benchmark under the race detector (memory amplification)")
	}
	data := generateMemoryFixture(memoryBenchRecords)
	inputBytes := float64(len(data))

	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	b.ResetTimer()

	var ms0, ms1 runtime.MemStats
	runtime.ReadMemStats(&ms0)
	for i := 0; i < b.N; i++ {
		if _, err := Decode(bytes.NewReader(data)); err != nil {
			b.Fatal(err)
		}
	}
	runtime.ReadMemStats(&ms1)
	b.StopTimer()
	b.ReportMetric(float64(ms1.TotalAlloc-ms0.TotalAlloc)/float64(b.N)/inputBytes, "alloc-B/in-B")

	// Retained: heap held by one live document, against a collected baseline.
	runtime.GC()
	runtime.ReadMemStats(&ms0)
	doc, err := Decode(bytes.NewReader(data))
	if err != nil {
		b.Fatal(err)
	}
	runtime.GC()
	runtime.ReadMemStats(&ms1)
	// Set the sink only after the measurement: the previous call's document is
	// still in the baseline above, and cancels out only while the sink is set last.
	memoryBenchSink = doc
	b.ReportMetric(float64(int64(ms1.HeapAlloc)-int64(ms0.HeapAlloc))/inputBytes, "retained-B/in-B")
}
