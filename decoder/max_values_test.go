package decoder

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/parser"
)

func TestMaxValuesRejectsHostileShapes(t *testing.T) {
	for _, shape := range hostileShapes {
		if strings.HasPrefix(shape.name, "unknown lines") {
			continue // raw tags, not typed values: MaxValues does not count them
		}
		for _, strict := range []bool{false, true} {
			data := repeatedLineFile(shape.prefix, shape.line, 64<<10)
			opts := &DecodeOptions{MaxValues: 100, StrictMode: strict}
			doc, err := DecodeWithOptions(bytes.NewReader(data), opts)
			if !errors.Is(err, ErrTooManyValues) {
				t.Errorf("%s strict=%v: err = %v, want ErrTooManyValues", shape.name, strict, err)
			}
			if doc != nil {
				t.Errorf("%s strict=%v: document returned with the error", shape.name, strict)
			}
		}
	}
}

func TestMaxValuesBoundary(t *testing.T) {
	// One INDI record plus n events is n+1 values.
	file := func(n int) []byte {
		return []byte("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n" + strings.Repeat("1 CHR\n", n) + "0 TRLR\n")
	}
	if _, err := DecodeWithOptions(bytes.NewReader(file(9)), &DecodeOptions{MaxValues: 10}); err != nil {
		t.Errorf("exactly at the limit: %v", err)
	}
	_, err := DecodeWithOptions(bytes.NewReader(file(10)), &DecodeOptions{MaxValues: 10})
	if !errors.Is(err, ErrTooManyValues) {
		t.Errorf("one over the limit: err = %v, want ErrTooManyValues", err)
	}
	res, err := DecodeWithDiagnostics(bytes.NewReader(file(10)), &DecodeOptions{MaxValues: 10})
	if !errors.Is(err, ErrTooManyValues) || res != nil {
		t.Errorf("DecodeWithDiagnostics: res = %v, err = %v", res, err)
	}
}

func TestMaxValuesUnsetIsUnchanged(t *testing.T) {
	data := repeatedLineFile("0 @I1@ INDI\n", "1 CHR\n", 64<<10)
	for _, limit := range []int{0, -5} {
		doc, err := DecodeWithOptions(bytes.NewReader(data), &DecodeOptions{MaxValues: limit})
		if err != nil {
			t.Fatalf("MaxValues %d: %v", limit, err)
		}
		if got := len(doc.Records); got != 1 {
			t.Errorf("MaxValues %d: %d records", limit, got)
		}
	}
}

func TestMaxValuesStopsBuildingWithinRecord(t *testing.T) {
	// A DecodeRecord over the limit stops building: it counts at most one
	// value past it, not every line of the record.
	data := repeatedLineFile("0 @I1@ INDI\n", "1 CHR\n", 1<<20)
	var big *parser.RawRecord
	for raw, err := range parser.Records(bytes.NewReader(data)) {
		if err != nil {
			t.Fatal(err)
		}
		if big == nil || len(raw.Lines) > len(big.Lines) {
			big = raw
		}
	}
	record := newRecord(big.Lines[0])
	for _, line := range big.Lines[1:] {
		record.Tags = append(record.Tags, newTag(line))
	}
	c := &diagnosticCollector{discard: true, maxValues: 50}
	populateRecordEntity(record, c)
	if c.values > 52 {
		t.Errorf("built %d values past a limit of 50", c.values)
	}
	if !c.exceeded() {
		t.Error("limit not reported exceeded")
	}
}

func TestMaxValuesDecodeRecord(t *testing.T) {
	data := repeatedLineFile("0 @I1@ INDI\n", "1 SSN\n", 64<<10)
	var big *parser.RawRecord
	for raw, err := range parser.Records(bytes.NewReader(data)) {
		if err != nil {
			t.Fatal(err)
		}
		if big == nil || len(raw.Lines) > len(big.Lines) {
			big = raw
		}
	}
	rec, err := DecodeRecord(big, gedcom.Version551, &DecodeOptions{MaxValues: 100})
	if !errors.Is(err, ErrTooManyValues) || rec != nil {
		t.Fatalf("DecodeRecord over the limit: rec = %v, err = %v", rec, err)
	}
	// The limit is per record: a small record under it still decodes.
	small := &parser.RawRecord{Lines: big.Lines[:11]}
	if _, err := DecodeRecord(small, gedcom.Version551, &DecodeOptions{MaxValues: 100}); err != nil {
		t.Errorf("DecodeRecord under the limit: %v", err)
	}
}

func TestMaxValuesDecodeRecords(t *testing.T) {
	doc := &gedcom.Document{Header: &gedcom.Header{Version: gedcom.Version551}}
	frag := strings.Repeat("0 FAM\n", 1000)
	_, _, err := DecodeRecords(strings.NewReader(frag), doc, &DecodeOptions{MaxValues: 100})
	if !errors.Is(err, ErrTooManyValues) {
		t.Errorf("DecodeRecords: err = %v, want ErrTooManyValues", err)
	}
	recs, _, err := DecodeRecords(strings.NewReader(frag), doc, &DecodeOptions{MaxValues: 1000})
	if err != nil || len(recs) != 1000 {
		t.Errorf("at the limit: %d records, err = %v", len(recs), err)
	}
}

// nestedShapes put the repeated line under a value that is itself counted,
// so only a stop inside that value's own loop bounds them.
var nestedShapes = []struct{ name, prefix, line string }{
	{"citations in one name", "0 @I1@ INDI\n1 NAME\n", "2 SOUR\n"},
	{"citations in one attribute", "0 @I1@ INDI\n1 SSN\n", "2 SOUR\n"},
	{"citations in one ordinance", "0 @I1@ INDI\n1 BAPL\n", "2 SOUR\n"},
	{"citations in a note record", "0 @N1@ NOTE\n", "1 SOUR\n"},
	{"citations in a shared note", "0 @N1@ SNOTE\n", "1 SOUR\n"},
	{"citations in a media record", "0 @M1@ OBJE\n", "1 SOUR\n"},
}

func TestMaxValuesStopsInsideNestedValues(t *testing.T) {
	for _, shape := range nestedShapes {
		data := repeatedLineFile(shape.prefix, shape.line, 256<<10)
		_, err := DecodeWithOptions(bytes.NewReader(data), &DecodeOptions{MaxValues: 100})
		if !errors.Is(err, ErrTooManyValues) {
			t.Errorf("%s: err = %v, want ErrTooManyValues", shape.name, err)
		}
		var big *parser.RawRecord
		for raw, err := range parser.Records(bytes.NewReader(data)) {
			if err != nil {
				t.Fatal(err)
			}
			if big == nil || len(raw.Lines) > len(big.Lines) {
				big = raw
			}
		}
		record := newRecord(big.Lines[0])
		for _, line := range big.Lines[1:] {
			record.Tags = append(record.Tags, newTag(line))
		}
		c := &diagnosticCollector{discard: true, maxValues: 100, textVersion: gedcom.Version551}
		populateRecordEntity(record, c)
		// The value that crosses the limit may build one more value inside
		// itself before its loop checks, so allow a few past.
		if c.values > 110 {
			t.Errorf("%s: built %d values past a limit of 100", shape.name, c.values)
		}
	}
}

func TestMaxValuesDecodeStream(t *testing.T) {
	// One INDI record plus n events is n+1 values.
	indi := func(xref string, n int) string {
		return "0 " + xref + " INDI\n" + strings.Repeat("1 CHR\n", n)
	}
	const head = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n"
	for _, strict := range []bool{false, true} {
		opts := &DecodeOptions{MaxValues: 10, StrictMode: strict}

		// Each record is exactly at the limit; together they are far over it.
		input := head + indi("@I1@", 9) + indi("@I2@", 9) + indi("@I3@", 9) + "0 TRLR\n"
		items, err := streamCollect(t, input, opts)
		if err != nil {
			t.Errorf("strict=%v: records at the limit: %v", strict, err)
		}
		if len(items) != 5 {
			t.Errorf("strict=%v: %d items, want HEAD, 3 individuals and TRLR", strict, len(items))
		}

		// The record over the limit ends the stream, after the ones before it.
		input = head + indi("@I1@", 9) + indi("@I2@", 10) + indi("@I3@", 1) + "0 TRLR\n"
		var xrefs []string
		var errs []error
		for item, err := range DecodeStream(strings.NewReader(input), opts) {
			if err != nil {
				if item != nil {
					t.Errorf("strict=%v: item yielded with the error", strict)
				}
				errs = append(errs, err)
				continue
			}
			if len(errs) > 0 {
				t.Errorf("strict=%v: item yielded after the error", strict)
			}
			xrefs = append(xrefs, item.Record.XRef)
		}
		if len(errs) != 1 || !errors.Is(errs[0], ErrTooManyValues) {
			t.Errorf("strict=%v: errors = %v, want one ErrTooManyValues", strict, errs)
		}
		if got := strings.Join(xrefs, ","); got != ",@I1@" {
			t.Errorf("strict=%v: records before the error = %q, want HEAD and @I1@", strict, got)
		}
	}
}

func TestMaxValuesDecodeStreamRejectsHostileShapes(t *testing.T) {
	for _, shape := range hostileShapes {
		if shape.prefix == "" || strings.HasPrefix(shape.name, "unknown lines") {
			continue // many small records, or raw tags: no one record is over
		}
		for _, strict := range []bool{false, true} {
			data := repeatedLineFile(shape.prefix, shape.line, 64<<10)
			_, err := streamCollect(t, string(data), &DecodeOptions{MaxValues: 100, StrictMode: strict})
			if !errors.Is(err, ErrTooManyValues) {
				t.Errorf("%s strict=%v: err = %v, want ErrTooManyValues", shape.name, strict, err)
			}
		}
	}
}
