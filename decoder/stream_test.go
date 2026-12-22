package decoder

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/parser"
)

const streamIssueFile = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n1 NAME A /B/\nthis is not a line\n0 @I2@ INDI\n1 NAME C /D/\n0 TRLR\n"

// streamFile is a file with several kinds of defect.
const streamDefectFile = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n1 _X y\n1 BOGUS z\n" +
	"0 @I1@ INDI\n1 NAME A /B/\n1 BIRT\n4 DATE 1 JAN 1900\n1 ODDTAG x\n1 ODDTAG y\n" +
	"this is not a line\n" +
	"\n" +
	"0 @I1@ INDI\n1 NAME Dup /Licate/\n" +
	"0 @I3@ indi\n1 NAME Lower /Case/\n" +
	"0 @F1@ FAM\n1 HUSB @I1@\n" +
	"0 @I 4@ INDI\n1 NAME Spaced /Xref/\n" +
	"0 @I5 INDI\n1 NAME Open /Xref/\n" +
	"x0 @I6@ INDI\n1 NAME Skipped /Record/\n" +
	"0 @I7@ INDI\n1 NAME Seven /Seven/\n1 NOTE a @@ b\n" +
	"0 TRLR\n" +
	"0 @I8@ INDI\n1 NAME After /Trailer/\n"

// streamCollect reads every item of DecodeStream.
func streamCollect(t *testing.T, input string, opts *DecodeOptions) (items []*StreamItem, err error) {
	t.Helper()
	for item, e := range DecodeStream(strings.NewReader(input), opts) {
		if e != nil {
			return items, e
		}
		items = append(items, item)
	}
	return items, nil
}

func sortedDiagnostics(ds Diagnostics) []string {
	out := make([]string, len(ds))
	for i, d := range ds {
		out[i] = fmt.Sprintf("%06d|%s|%s|%s|%d|%s|%s|%q", d.Line, d.Code, d.Message, d.Severity, d.Severity, d.XRef, d.Path, d.Context)
	}
	sort.Strings(out)
	return out
}

// assertStreamMatchesBatch checks that DecodeStream gives the records, header
// and diagnostics DecodeWithDiagnostics gives.
func assertStreamMatchesBatch(t *testing.T, input string, opts *DecodeOptions) {
	t.Helper()
	res, err := DecodeWithDiagnostics(strings.NewReader(input), opts)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics: %v", err)
	}
	items, err := streamCollect(t, input, opts)
	if err != nil {
		t.Fatalf("DecodeStream: %v", err)
	}

	var records []*gedcom.Record
	var header *gedcom.Header
	var diags Diagnostics
	for _, item := range items {
		diags = append(diags, item.Diagnostics...)
		if item.Header != nil && header == nil {
			header = item.Header
		}
		if r := item.Record; r != nil && r.Type != "HEAD" && r.Type != "TRLR" {
			records = append(records, r)
		}
	}
	// A HEAD or TRLR with an XRef is an ordinary record in both.
	for _, item := range items {
		if r := item.Record; r != nil && (r.Type == "HEAD" || r.Type == "TRLR") && r.XRef != "" {
			records = append(records, r)
		}
	}
	sort.SliceStable(records, func(i, j int) bool { return records[i].LineNumber < records[j].LineNumber })

	if len(records) != len(res.Document.Records) {
		t.Fatalf("records: stream %d, batch %d", len(records), len(res.Document.Records))
	}
	for i, want := range res.Document.Records {
		if !reflect.DeepEqual(records[i], want) {
			t.Errorf("record %d (%s %s) differs:\nstream %+v\nbatch  %+v", i, want.XRef, want.Type, records[i], want)
		}
	}
	if header == nil {
		t.Fatal("no header item")
	}
	if !reflect.DeepEqual(header, res.Document.Header) {
		t.Errorf("header differs:\nstream %+v\nbatch  %+v", header, res.Document.Header)
	}
	got, want := sortedDiagnostics(diags), sortedDiagnostics(res.Diagnostics)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("diagnostics differ:\nstream:\n  %s\nbatch:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestDecodeStream_IssueReproduction(t *testing.T) {
	items, err := streamCollect(t, streamIssueFile, nil)
	if err != nil {
		t.Fatalf("DecodeStream: %v", err)
	}
	var xrefs []string
	var diags Diagnostics
	for _, item := range items {
		if item.Record != nil && item.Record.XRef != "" {
			xrefs = append(xrefs, item.Record.XRef)
		}
		diags = append(diags, item.Diagnostics...)
	}
	if !reflect.DeepEqual(xrefs, []string{"@I1@", "@I2@"}) {
		t.Errorf("records = %v, want I1 and I2", xrefs)
	}
	if len(diags) != 1 || diags[0].Line != 6 || diags[0].Code != CodeInvalidLevel || diags[0].Severity != SeverityError {
		t.Errorf("diagnostics = %v, want one INVALID_LEVEL error at line 6", diags)
	}
	// The diagnostic is on the record it was found in.
	for _, item := range items {
		if len(item.Diagnostics) > 0 && (item.Record == nil || item.Record.XRef != "@I1@") {
			t.Errorf("diagnostic attached to %+v, want the record @I1@", item.Record)
		}
	}
}

func TestDecodeStream_MatchesDecodeWithDiagnostics(t *testing.T) {
	cases := map[string]string{
		"issue file":     streamIssueFile,
		"several defect": streamDefectFile,
		"clean": "0 HEAD\n1 GEDC\n2 VERS 7.0\n1 CHAR UTF-8\n0 @I1@ INDI\n1 NAME A /B/\n1 BIRT\n2 DATE 1 JAN 1900\n" +
			"0 @F1@ FAM\n1 HUSB @I1@\n0 TRLR\n",
		"7.0 xref with space": "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @I 1@ INDI\n1 NAME A /B/\n0 TRLR\n",
		"charset mismatch":    "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR ASCII\n0 @I1@ INDI\n1 NAME Jürgen /B/\n0 TRLR\n",
		"invalid utf-8":       "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n0 @I1@ INDI\n1 NAME J\xfcrgen /B/\n0 TRLR\n",
		"ansi":                "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR ANSI\n0 @I1@ INDI\n1 NAME \xe8 /B/\n0 TRLR\n",
		"orphan lines first":  "3 JUNK x\n0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 TRLR\n",
		"no trailer":          "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n",
		"second head":         "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 HEAD\n0 TRLR\n",
		"xref on structural":  "0 @X1@ HEAD\n0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @X2@ TRLR\n0 TRLR\n",
		"crlf and cr":         "0 HEAD\r\n1 GEDC\r\n2 VERS 5.5.1\r0 @I1@ INDI\r\n1 NAME A /B/\r0 TRLR\r\n",
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			assertStreamMatchesBatch(t, input, nil)
		})
	}
}

func TestDecodeStream_MatchesOnTestdata(t *testing.T) {
	files, _ := filepath.Glob("../testdata/*/*.ged")
	if len(files) == 0 {
		t.Skip("no testdata")
	}
	checked := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil || len(data) > 1<<20 {
			continue
		}
		input := string(data)
		res, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
		if err != nil || res.Document.Header.DeclaredVersion == "" || len(res.Diagnostics) > 500 {
			// Undeclared versions are read differently, by design; large
			// diagnostic sets hit the per-stream caps in a different order.
			continue
		}
		checked++
		t.Run(filepath.Base(filepath.Dir(f))+"/"+filepath.Base(f), func(t *testing.T) {
			items, err := streamCollect(t, input, nil)
			if err != nil {
				t.Fatalf("DecodeStream: %v", err)
			}
			var diags Diagnostics
			n := 0
			for _, item := range items {
				diags = append(diags, item.Diagnostics...)
				if r := item.Record; r != nil && r.Type != "HEAD" && r.Type != "TRLR" {
					n++
				}
			}
			if n != len(res.Document.Records) {
				t.Errorf("records: stream %d, batch %d", n, len(res.Document.Records))
			}
			// Summaries have no location in a stream, and the unknown-tag counts
			// are equal; compare the rest in full and the summaries by code and line.
			norm := func(ds Diagnostics) []string {
				out := sortedDiagnostics(ds)
				return out
			}
			stripSummaryLocation(diags)
			stripSummaryLocation(res.Diagnostics)
			if got, want := norm(diags), norm(res.Diagnostics); !reflect.DeepEqual(got, want) {
				t.Errorf("diagnostics differ: stream %d, batch %d\nfirst stream-only/batch-only: %s", len(got), len(want), firstDifference(got, want))
			}
		})
	}
	if checked == 0 {
		t.Skip("no file with a declared version")
	}
}

// stripSummaryLocation clears XRef and Path of the diagnostics that count lines
// not reported individually, which a stream cannot locate.
func stripSummaryLocation(ds Diagnostics) {
	for i := range ds {
		if strings.Contains(ds[i].Message, "not reported individually") {
			ds[i].XRef, ds[i].Path = "", ""
		}
	}
}

func firstDifference(a, b []string) string {
	seen := map[string]int{}
	for _, s := range a {
		seen[s]++
	}
	for _, s := range b {
		seen[s]--
	}
	var diff []string
	for s, n := range seen {
		if n != 0 {
			diff = append(diff, fmt.Sprintf("%+d %s", n, s))
		}
	}
	sort.Strings(diff)
	if len(diff) > 3 {
		diff = diff[:3]
	}
	return strings.Join(diff, "\n")
}

func TestDecodeStream_Header(t *testing.T) {
	items, err := streamCollect(t, "0 HEAD\n1 GEDC\n2 VERS 7.0\n1 CHAR UTF-8\n0 @I1@ INDI\n1 NOTE @@b\n0 TRLR\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	h := items[0].Header
	if h == nil || items[0].Record == nil || items[0].Record.Type != "HEAD" {
		t.Fatalf("first item = %+v, want the HEAD with its Header", items[0])
	}
	if h.Version != gedcom.Version70 || h.DeclaredVersion != gedcom.Version70 || h.Encoding != "UTF-8" || h.DetectedEncoding != gedcom.EncodingUTF8 {
		t.Errorf("header = version %q declared %q encoding %q detected %q", h.Version, h.DeclaredVersion, h.Encoding, h.DetectedEncoding)
	}
	// 7.0 unescapes "@@" only at the start of a line: the declared version is applied.
	indi := items[1].Record.Entity.(*gedcom.Individual)
	if len(indi.InlineNotes) != 1 || indi.InlineNotes[0] != "@b" {
		t.Fatalf("inline notes = %+v, want one reading \"@b\"", indi.InlineNotes)
	}
	for _, it := range items[1:] {
		if it.Header != nil {
			t.Errorf("Header set on a record that is not the HEAD: %+v", it.Record)
		}
	}
}

func TestDecodeStream_HeaderEncodingFromCHAR(t *testing.T) {
	// ANSEL: 0xE2 0x65 is an acute accent over e.
	input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR ANSEL\n0 @I1@ INDI\n1 NAME Ren\xe2\x65 /B/\n0 TRLR\n"
	items, err := streamCollect(t, input, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := items[0].Header.DetectedEncoding; got != gedcom.EncodingANSEL {
		t.Errorf("DetectedEncoding = %q, want ANSEL", got)
	}
	indi := items[1].Record.Entity.(*gedcom.Individual)
	if got := indi.Names[0].Full; got != "Rene\u0301 /B/" {
		t.Errorf("name = %q (% x), want the ANSEL accent decoded", got, got)
	}
}

func TestDecodeStream_NoHeaderReadsAs55(t *testing.T) {
	items, err := streamCollect(t, "0 @I1@ INDI\n1 NAME A /B/\n0 TRLR\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, it := range items {
		for _, d := range it.Diagnostics {
			codes = append(codes, d.Code)
		}
	}
	if !reflect.DeepEqual(codes, []string{CodeMissingHEAD}) {
		t.Errorf("codes = %v, want only MISSING_HEAD", codes)
	}
	if last := items[len(items)-1]; last.Record != nil {
		t.Errorf("last item has a record: the file-level diagnostic belongs on a record-less item")
	}
}

func TestDecodeStream_EmptyInput(t *testing.T) {
	items, err := streamCollect(t, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Record != nil || len(items[0].Diagnostics) != 2 {
		t.Fatalf("items = %+v, want one record-less item with MISSING_HEAD and MISSING_TRLR", items)
	}
}

func TestDecodeStream_StrictStopsAtFirstError(t *testing.T) {
	opts := DefaultOptions()
	opts.StrictMode = true
	items, err := streamCollect(t, streamIssueFile, opts)
	if err == nil {
		t.Fatal("no error for a malformed line in strict mode")
	}
	if !strings.Contains(err.Error(), "line 6") {
		t.Errorf("error = %v, want one naming line 6", err)
	}
	for _, it := range items {
		if len(it.Diagnostics) > 0 {
			t.Errorf("strict mode reported diagnostics: %v", it.Diagnostics)
		}
	}
	// A clean file streams in strict mode, with no diagnostics.
	items, err = streamCollect(t, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n1 NAME A /B/\n0 TRLR\n", opts)
	if err != nil || len(items) != 3 {
		t.Fatalf("clean strict stream: %d items, err %v", len(items), err)
	}
}

func TestDecodeStream_StrictAllowsSpacedXRefIn55(t *testing.T) {
	opts := DefaultOptions()
	opts.StrictMode = true
	items, err := streamCollect(t, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I 1@ INDI\n0 TRLR\n", opts)
	if err != nil || len(items) != 3 {
		t.Fatalf("items %d, err %v: a spaced XRef is valid in 5.5.1", len(items), err)
	}
	_, err = streamCollect(t, "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @I 1@ INDI\n0 TRLR\n", opts)
	if err == nil {
		t.Error("a spaced XRef in a 7.0 file passed strict mode")
	}
}

func TestDecodeStream_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	opts := DefaultOptions()
	opts.Context = ctx
	_, err := streamCollect(t, streamIssueFile, opts)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}

	// Cancelled while streaming: the next read fails with the context's error.
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	opts.Context = ctx
	n := 0
	var got error
	for _, e := range DecodeStream(strings.NewReader(streamIssueFile), opts) {
		if e != nil {
			got = e
			break
		}
		n++
		if n == 1 {
			cancel()
		}
	}
	if !errors.Is(got, context.Canceled) {
		t.Errorf("error after cancelling mid-stream = %v, want context.Canceled", got)
	}
}

type streamFailingReader struct {
	data string
	pos  int
}

func (f *streamFailingReader) Read(p []byte) (int, error) {
	if f.pos >= len(f.data) {
		return 0, errDiskOnFire
	}
	n := copy(p, f.data[f.pos:])
	f.pos += n
	return n, nil
}

func TestDecodeStream_ReadFailureEndsStreamAfterRecords(t *testing.T) {
	r := &streamFailingReader{data: "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n1 NAME A /B/\n"}
	var xrefs []string
	var last error
	for item, err := range DecodeStream(r, nil) {
		if err != nil {
			last = err
			continue
		}
		if item.Record != nil {
			xrefs = append(xrefs, item.Record.XRef)
		}
	}
	if !errors.Is(last, errDiskOnFire) {
		t.Errorf("error = %v, want the read failure", last)
	}
	if !reflect.DeepEqual(xrefs, []string{"", "@I1@"}) {
		t.Errorf("records before the failure = %v", xrefs)
	}
}

func TestDecodeStream_EarlyBreak(t *testing.T) {
	n := 0
	for range DecodeStream(strings.NewReader(streamDefectFile), nil) {
		n++
		break
	}
	if n != 1 {
		t.Errorf("iterations = %d, want 1", n)
	}
}

func TestDecodeStream_MaxDiagnosticsAppliesToWholeStream(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n")
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&sb, "0 @I%d@ INDI\nbad line %d\n", i, i)
		sb.WriteString("junk\n")
	}
	sb.WriteString("0 TRLR\n")
	opts := DefaultOptions()
	opts.MaxDiagnostics = 5
	items, err := streamCollect(t, sb.String(), opts)
	if err != nil {
		t.Fatal(err)
	}
	total, truncated := 0, 0
	for _, it := range items {
		total += len(it.Diagnostics)
		for _, d := range it.Diagnostics {
			if d.Code == CodeDiagnosticsTruncated {
				truncated++
			}
		}
	}
	if total != 6 || truncated != 1 {
		t.Errorf("diagnostics = %d with %d truncation notices, want 5 plus one notice", total, truncated)
	}
	last := items[len(items)-1]
	if last.Record != nil || last.Diagnostics[len(last.Diagnostics)-1].Code != CodeDiagnosticsTruncated {
		t.Errorf("the truncation notice is not the last diagnostic of the last item: %+v", last)
	}
}

func TestDecodeStream_UnknownTagCapIsPerStream(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n")
	for i := 0; i < 25; i++ {
		fmt.Fprintf(&sb, "0 @I%d@ INDI\n1 ZZZ x\n", i)
	}
	sb.WriteString("0 TRLR\n")
	items, err := streamCollect(t, sb.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var individual, summary int
	for _, it := range items {
		for _, d := range it.Diagnostics {
			if d.Code != CodeUnknownTag {
				continue
			}
			if strings.Contains(d.Message, "not reported individually") {
				summary++
				if !strings.Contains(d.Message, "15 more") {
					t.Errorf("summary = %q, want 15 more", d.Message)
				}
			} else {
				individual++
			}
		}
	}
	if individual != MaxUnknownTagDiagnosticsPerTag || summary != 1 {
		t.Errorf("unknown-tag diagnostics: %d individual, %d summaries", individual, summary)
	}
}

func TestDecodeStream_SkippedRecordDoesNotAttachToPrevious(t *testing.T) {
	input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n1 NAME A /B/\nx0 @I2@ INDI\n1 NAME C /D/\n0 TRLR\n"
	items, err := streamCollect(t, input, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if it.Record != nil && it.Record.XRef == "@I1@" && len(it.Record.Tags) != 1 {
			t.Errorf("I1 has %d tags, want 1: the skipped record's lines were attached to it", len(it.Record.Tags))
		}
	}
	assertStreamMatchesBatch(t, input, nil)
}

func TestDecodeStream_OneRecordAtATime(t *testing.T) {
	// The reader is not read past the record after the one being yielded.
	var sb strings.Builder
	sb.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n")
	for i := 0; i < 50000; i++ {
		fmt.Fprintf(&sb, "0 @I%d@ INDI\n1 NAME A /B/\n", i)
	}
	cr := &countingReader{r: strings.NewReader(sb.String())}
	for item, err := range DecodeStream(cr, nil) {
		if err != nil {
			t.Fatal(err)
		}
		if item.Record != nil && item.Record.XRef == "@I10@" {
			break
		}
	}
	if cr.n > 256*1024 {
		t.Errorf("read %d of %d bytes to reach the 11th record", cr.n, sb.Len())
	}
}

type countingReader struct {
	r interface{ Read([]byte) (int, error) }
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

var errDiskOnFire = errors.New("disk on fire")

func TestDecodeStream_ParseErrorsAreBoundedWhileRead(t *testing.T) {
	const limit = 5
	input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n1 NAME A /B/\n" +
		strings.Repeat("garbage line\n", 1000) +
		strings.Repeat("x0 @S1@ SOUR\n", 1000) +
		"0 TRLR\n"
	opts := DefaultOptions()
	opts.MaxDiagnostics = limit
	items, err := streamCollect(t, input, opts)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, it := range items {
		total += len(it.Diagnostics)
	}
	// The limit, plus the one DIAGNOSTICS_TRUNCATED notice.
	if total > limit+1 {
		t.Errorf("stream reported %d diagnostics, want at most %d", total, limit+1)
	}
	var truncated bool
	for _, it := range items {
		for _, d := range it.Diagnostics {
			truncated = truncated || d.Code == CodeDiagnosticsTruncated
		}
	}
	if !truncated {
		t.Error("no DIAGNOSTICS_TRUNCATED notice")
	}
}

func TestDecodeStream_MatchesBatchOnEncodingAndBlankLines(t *testing.T) {
	head := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n"
	assertStreamMatchesBatch(t, head+"0 @I1@ INDI\n1 NAME A\xff /B/\n\n\n0 TRLR\n", nil)
	// The summary of blank lines past the cap has no XRef or Path in a stream.
	input := head + "0 @I1@ INDI\n" + strings.Repeat("\n", 30) + "0 TRLR\n"
	res, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	items, err := streamCollect(t, input, nil)
	if err != nil {
		t.Fatal(err)
	}
	var diags Diagnostics
	for _, it := range items {
		diags = append(diags, it.Diagnostics...)
	}
	stripSummaryLocation(diags)
	stripSummaryLocation(res.Diagnostics)
	if got, want := sortedDiagnostics(diags), sortedDiagnostics(res.Diagnostics); !reflect.DeepEqual(got, want) {
		t.Errorf("diagnostics differ:\nstream %v\nbatch  %v", got, want)
	}
}

func TestDecodeStream_StrictHoldsOneErrorPerBlock(t *testing.T) {
	opts := DefaultOptions()
	opts.StrictMode = true
	input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n1 NAME A /B/\n" +
		strings.Repeat("garbage line\n", 1000) + "0 TRLR\n"
	s := newRecordStream(strings.NewReader(input), opts)
	s.cur = &streamBlock{kind: blockRecord}
	for s.reader.Next() {
		if pe, _ := s.reader.LineErr().(*parser.ParseError); pe != nil {
			s.holdError(pe, s.reader.Line(), s.reader.Text())
		}
	}
	if got := len(s.cur.errs); got != 1 {
		t.Errorf("strict block holds %d errors, want 1", got)
	}

	// The stream still stops with the first error.
	items, err := streamCollect(t, input, opts)
	if err == nil || !strings.Contains(err.Error(), "line 6") {
		t.Fatalf("error = %v, want one naming line 6", err)
	}
	if len(items) != 1 {
		t.Errorf("got %d items before the error, want 1 (the HEAD)", len(items))
	}
}
