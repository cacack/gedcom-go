package validator

import (
	"fmt"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// linksFile holds each of the eleven codes StreamingOptions.CrossRecordChecks
// adds, as separate 0-level records in a fixed order. Individuals come before
// families when people is true and after them otherwise.
func linksFile(peopleFirst bool) string {
	people := strings.Join([]string{
		// @I1@ is born after her child @I2@ and dies before @I3@ is born.
		"0 @I1@ INDI\n1 NAME Ann /Old/\n1 SEX F\n1 BIRT\n2 DATE 1900\n1 DEAT\n2 DATE 1910\n1 FAMS @F1@\n1 FAMS @F5@\n1 FAMC @F9@",
		"0 @I2@ INDI\n1 NAME Bob /Old/\n1 SEX M\n1 BIRT\n2 DATE 1 JAN 1850\n1 FAMC @F1@\n1 FAMS @F2@",
		"0 @I3@ INDI\n1 NAME Cy /Old/\n1 BIRT\n2 DATE 1920\n1 FAMC @F1@\n1 FAMC @F3@",
		// @I4@ is married before birth and after death, and is a parent at 5.
		"0 @I4@ INDI\n1 NAME Di /Young/\n1 SEX F\n1 BIRT\n2 DATE 1 JAN 1950\n1 DEAT\n2 DATE 1 JAN 1960\n1 FAMS @F2@\n1 FAMS @F4@",
		"0 @I5@ INDI\n1 NAME Ed /Young/\n1 BIRT\n2 DATE 1 JAN 1953\n1 FAMC @F4@",
		// @I6@ and @I7@ are each other's parent.
		"0 @I6@ INDI\n1 NAME Fay /Loop/\n1 FAMC @F6@\n1 FAMS @F7@",
		"0 @I7@ INDI\n1 NAME Gus /Loop/\n1 FAMC @F7@\n1 FAMS @F6@",
		// One-sided links.
		"0 @I8@ INDI\n1 NAME Hal /Link/\n1 FAMS @F8@\n1 FAMC @F8@",
		"0 @I9@ INDI\n1 NAME Ivy /Link/",
	}, "\n")
	families := strings.Join([]string{
		"0 @F1@ FAM\n1 WIFE @I1@\n1 CHIL @I2@\n1 CHIL @I3@\n1 MARR\n2 DATE 1 JAN 1949",
		"0 @F2@ FAM\n1 HUSB @I2@\n1 WIFE @I4@\n1 MARR\n2 DATE 1 JAN 1940",
		"0 @F3@ FAM\n1 WIFE @I9@\n1 CHIL @I3@",
		"0 @F4@ FAM\n1 WIFE @I4@\n1 CHIL @I5@\n1 MARR\n2 DATE 1 JAN 1965",
		"0 @F5@ FAM\n1 NOTE no partners",
		"0 @F6@ FAM\n1 HUSB @I7@\n1 CHIL @I6@",
		"0 @F7@ FAM\n1 HUSB @I6@\n1 CHIL @I7@",
		"0 @F8@ FAM\n1 HUSB @I9@\n1 WIFE @I8@\n1 CHIL @I9@",
		"0 @F9@ FAM\n1 CHIL @I1@\n1 HUSB @I8@",
	}, "\n")
	body := people + "\n" + families
	if !peopleFirst {
		body = families + "\n" + people
	}
	return "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n" + body + "\n0 TRLR\n"
}

func linkKeys(issues []Issue, codes []string) []string {
	want := codeSet(codes...)
	var keys []string
	for i := range issues {
		if want[issues[i].Code] {
			keys = append(keys, parityKey(&issues[i]))
		}
	}
	sort.Strings(keys)
	return keys
}

// TestStreamingValidator_CrossRecordChecks runs one file in both record
// orders and compares the findings with ValidateAll's, for each of the eleven
// codes.
func TestStreamingValidator_CrossRecordChecks(t *testing.T) {
	t.Parallel()
	var first []string
	for _, peopleFirst := range []bool{true, false} {
		text := linksFile(peopleFirst)
		doc, err := decoder.Decode(strings.NewReader(text))
		if err != nil {
			t.Fatal(err)
		}
		batch := linkKeys(NewWithOptions(&ValidateOptions{Strictness: StrictnessStrict, SkipDuplicateDetection: true}).ValidateAll(doc), crossRecordCodes)
		streamed, ok := streamIssues(strings.NewReader(text), true)
		if !ok {
			t.Fatal("stream failed")
		}
		got := linkKeys(streamed, crossRecordCodes)

		if strings.Join(got, "\n") != strings.Join(batch, "\n") {
			t.Errorf("peopleFirst=%v: streaming and ValidateAll disagree\nstreaming:\n  %s\nValidateAll:\n  %s",
				peopleFirst, strings.Join(got, "\n  "), strings.Join(batch, "\n  "))
		}
		seen := map[string]bool{}
		for _, k := range got {
			seen[strings.Fields(k)[1]] = true
		}
		for _, code := range crossRecordCodes {
			if !seen[code] {
				t.Errorf("peopleFirst=%v: the file draws no %s", peopleFirst, code)
			}
		}
		// Line numbers differ between the orders; compare codes and records.
		var shape []string
		for _, k := range got {
			f := strings.Fields(k)
			shape = append(shape, strings.Join(f[:5], " "))
		}
		sort.Strings(shape)
		if first == nil {
			first = shape
		} else if strings.Join(first, "\n") != strings.Join(shape, "\n") {
			t.Errorf("findings differ with the record order:\n%s\nvs\n%s", strings.Join(first, "\n"), strings.Join(shape, "\n"))
		}
	}
}

// TestStreamingValidator_CrossRecordChecksOffByDefault holds the option off:
// no cross-record finding and no summary kept.
func TestStreamingValidator_CrossRecordChecksOffByDefault(t *testing.T) {
	t.Parallel()
	text := linksFile(true)
	issues, ok := streamIssues(strings.NewReader(text), false)
	if !ok {
		t.Fatal("stream failed")
	}
	if got := linkKeys(issues, crossRecordCodes); len(got) != 0 {
		t.Errorf("option off reported %v", got)
	}
	sv := NewStreamingValidator(StreamingOptions{})
	doc, err := decoder.Decode(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range doc.Records {
		sv.ValidateRecord(r)
	}
	if sv.cross.order.len() != 0 {
		t.Errorf("option off kept %d summaries", sv.cross.order.len())
	}
}

// TestStreamingValidator_CrossRecordChecksKeepNoRecord checks the summaries
// share no date with the decoded records they came from, and that Reset
// drops them.
func TestStreamingValidator_CrossRecordChecksKeepNoRecord(t *testing.T) {
	t.Parallel()
	doc, err := decoder.Decode(strings.NewReader(linksFile(true)))
	if err != nil {
		t.Fatal(err)
	}
	sv := NewStreamingValidator(StreamingOptions{CrossRecordChecks: true})
	for _, r := range doc.Records {
		sv.ValidateRecord(r)
	}
	if got := sv.cross.order.len(); got != 18 {
		t.Fatalf("kept %d summaries, want 18", got)
	}
	decoded := map[*gedcom.Date]bool{}
	for _, ind := range doc.Individuals() {
		for _, event := range ind.Events {
			decoded[event.ParsedDate] = true
		}
	}
	for _, fam := range doc.Families() {
		for _, event := range fam.Events {
			decoded[event.ParsedDate] = true
		}
	}
	var kept []*gedcom.Date
	for i := range sv.cross.people.len() {
		kept = append(kept, sv.cross.people.at(i).birth, sv.cross.people.at(i).death)
	}
	for i := range sv.cross.families.len() {
		for _, m := range sv.cross.families.at(i).marriages {
			kept = append(kept, m.date)
		}
	}
	dates := 0
	for _, date := range kept {
		if date == nil {
			continue
		}
		dates++
		if decoded[date] {
			t.Errorf("a summary shares the decoded date %q", date.Original)
		}
	}
	if dates != 10 {
		t.Errorf("summaries keep %d dates, want 10: 5 births, 2 deaths and 3 marriages", dates)
	}
	sv.Reset()
	if sv.cross.order.len() != 0 {
		t.Error("Reset kept summaries")
	}
}

// TestStreamingValidator_CrossRecordChecksDuplicateXRef checks a reused XRef
// reads as ValidateAll reads it: the first record of the XRef is the one
// links resolve to, whatever its kind.
func TestStreamingValidator_CrossRecordChecksDuplicateXRef(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"source then person":             "0 @I1@ INDI\n1 FAMC @S1@\n0 @S1@ SOUR\n1 TITL t\n0 @S1@ FAM\n1 CHIL @I1@\n",
		"person then person":             "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n1 FAMS @F1@\n0 @F1@ FAM\n1 HUSB @I1@\n0 @I1@ INDI\n1 FAMS @F1@\n1 BIRT\n2 DATE 1800\n",
		"family then person":             "0 @F1@ FAM\n1 CHIL @I1@\n0 @F1@ INDI\n1 FAMC @F1@\n",
		"child and spouse of one family": "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n1 FAMC @F1@\n1 FAMS @F1@\n0 @I2@ INDI\n1 BIRT\n2 DATE 1905\n1 FAMC @F1@\n0 @F1@ FAM\n1 HUSB @I1@\n1 CHIL @I1@\n1 CHIL @I2@\n",
	} {
		text := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n" + body + "0 TRLR\n"
		doc, err := decoder.Decode(strings.NewReader(text))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		batch := linkKeys(NewWithOptions(&ValidateOptions{Strictness: StrictnessStrict, SkipDuplicateDetection: true}).ValidateAll(doc), crossRecordCodes)
		streamed, ok := streamIssues(strings.NewReader(text), true)
		if !ok {
			t.Fatalf("%s: stream failed", name)
		}
		if name == "child and spouse of one family" && len(batch) == 0 {
			t.Errorf("%s: ValidateAll reports nothing, so the case tests nothing", name)
		}
		if got := linkKeys(streamed, crossRecordCodes); strings.Join(got, "\n") != strings.Join(batch, "\n") {
			t.Errorf("%s: streaming %v, ValidateAll %v", name, got, batch)
		}
	}
}

// TestStreamingValidator_CrossRecordChecksLargeFamily checks one family of
// many children, each with a FAMS to it that the family does not return,
// finishes in time: the checks read a family's children only for its spouses.
func TestStreamingValidator_CrossRecordChecksLargeFamily(t *testing.T) {
	t.Parallel()
	const kids = 20000
	var b strings.Builder
	b.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n0 @I0@ INDI\n1 SEX M\n1 BIRT\n2 DATE 1800\n1 FAMS @F@\n0 @F@ FAM\n1 HUSB @I0@\n")
	for i := 1; i <= kids; i++ {
		fmt.Fprintf(&b, "1 CHIL @I%d@\n", i)
	}
	for i := 1; i <= kids; i++ {
		fmt.Fprintf(&b, "0 @I%d@ INDI\n1 BIRT\n2 DATE 1830\n1 FAMC @F@\n1 FAMS @F@\n", i)
	}
	b.WriteString("0 TRLR\n")
	issues, ok := streamIssues(strings.NewReader(b.String()), true)
	if !ok {
		t.Fatal("stream failed")
	}
	if got := linkKeys(issues, crossRecordCodes); len(got) != kids {
		t.Errorf("reported %d findings, want one stray FAMS each (%d)", len(got), kids)
	}
}

// crossMemoryFile returns n people in n families: each person has a birth,
// a death, a FAMC and a FAMS, each family two partners, two children and a
// marriage.
func crossMemoryFile(n int) string {
	var b strings.Builder
	b.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "0 @I%d@ INDI\n1 NAME A /B/\n1 SEX M\n1 BIRT\n2 DATE 1 JAN 1800\n1 DEAT\n2 DATE 1 JAN 1870\n1 FAMC @F%d@\n1 FAMS @F%d@\n", i, (i+n-1)%n, i)
	}
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "0 @F%d@ FAM\n1 HUSB @I%d@\n1 WIFE @I%d@\n1 CHIL @I%d@\n1 CHIL @I%d@\n1 MARR\n2 DATE 1 JAN 1820\n", i, i, (i+1)%n, (i+2)%n, (i+3)%n)
	}
	return b.String()
}

// liveHeap returns the heap in use after a full collection.
func liveHeap() int64 {
	for range 4 {
		runtime.GC()
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc) // #nosec G115 -- a heap size fits int64
}

// retainedPerRecord streams the records of text of one kind through a
// validator, decoding each from its own text and dropping it, as a streaming
// caller does, and returns the heap the validator's summaries hold per
// record: the heap with them less the heap after they are dropped, so the
// XRef table the validator keeps either way is not counted.
func retainedPerRecord(t *testing.T, text, kind string) (perRecord int64) {
	t.Helper()
	var records []string
	for _, chunk := range strings.Split(text, "\n0 ")[1:] {
		if strings.Contains(strings.SplitN(chunk, "\n", 2)[0], " "+kind) {
			records = append(records, "0 "+chunk)
		}
	}
	sv := NewStreamingValidator(StreamingOptions{CrossRecordChecks: true})
	for _, r := range records {
		doc, err := decoder.Decode(strings.NewReader("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n" + strings.TrimSuffix(r, "\n") + "\n0 TRLR\n"))
		if err != nil {
			t.Fatal(err)
		}
		for _, rec := range doc.Records {
			if string(rec.Type) == kind {
				sv.ValidateRecord(rec)
			}
		}
	}
	with := liveHeap()
	sv.cross = crossRecordState{}
	without := liveHeap()
	runtime.KeepAlive(sv)
	return (with - without) / int64(len(records))
}

// TestStreamingValidator_CrossRecordMemory reports the heap each summary
// holds, the figures docs/guides/untrusted-input.md states, and fails if they
// grow past them.
func TestStreamingValidator_CrossRecordMemory(t *testing.T) {
	if testing.Short() || raceDetectorEnabled {
		t.Skip("heap measurement is not meaningful in -short mode or under the race detector")
	}
	text := crossMemoryFile(20000)
	ind := retainedPerRecord(t, text, "INDI")
	fam := retainedPerRecord(t, text, "FAM")
	t.Logf("%d bytes retained per individual, %d per family", ind, fam)
	if ind > 600 || fam > 400 {
		t.Errorf("summaries grew: %d bytes per individual, %d per family; update the guide", ind, fam)
	}
}

// TestStreamingValidator_CrossRecordFinalizeMemory bounds what Finalize holds
// above the summaries, per individual, the figure
// docs/guides/untrusted-input.md states. It adds the parent graph kept while
// records are checked to everything the cycle check allocates, so it samples
// no running heap and does not depend on the machine's speed.
func TestStreamingValidator_CrossRecordFinalizeMemory(t *testing.T) {
	if testing.Short() || raceDetectorEnabled {
		t.Skip("heap measurement is not meaningful in -short mode or under the race detector")
	}
	const n = 20000
	sv := NewStreamingValidator(StreamingOptions{CrossRecordChecks: true})
	doc, err := decoder.Decode(strings.NewReader(crossCleanFile(n)))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range doc.Records {
		sv.ValidateRecord(r)
	}
	doc = nil

	f := &crossFinalizer{sv: sv, st: &sv.cross}
	base := liveHeap()
	dates, links, graph := f.checkRecords()
	held := liveHeap() - base

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	cycles := graph.cycles(f)
	runtime.ReadMemStats(&after)
	held += int64(after.TotalAlloc - before.TotalAlloc) // #nosec G115 -- a small difference
	runtime.KeepAlive(sv)

	if found := len(dates) + len(links) + len(cycles); found != 0 {
		t.Errorf("the clean file drew %d findings", found)
	}
	per := held / n
	t.Logf("Finalize holds at most %d bytes per individual", per)
	if per > 150 {
		t.Errorf("Finalize holds %d bytes per individual; update the guide", per)
	}
}

// crossCleanFile returns n people, as n/2 parents and n/2 children, and n/4
// families of two parents and two children, with nothing to report, so what
// Finalize holds is its working memory and not its findings.
func crossCleanFile(n int) string {
	var b strings.Builder
	b.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n")
	for i := 0; i < n/2; i++ {
		fmt.Fprintf(&b, "0 @I%d@ INDI\n1 NAME A /B/\n1 SEX M\n1 BIRT\n2 DATE 1 JAN 1800\n1 DEAT\n2 DATE 1 JAN 1870\n1 FAMS @F%d@\n", i, i/2)
	}
	for i := n / 2; i < n; i++ {
		fmt.Fprintf(&b, "0 @I%d@ INDI\n1 NAME A /B/\n1 SEX F\n1 BIRT\n2 DATE 1 JAN 1830\n1 DEAT\n2 DATE 1 JAN 1900\n1 FAMC @F%d@\n", i, (i-n/2)/2)
	}
	for f := 0; f < n/4; f++ {
		fmt.Fprintf(&b, "0 @F%d@ FAM\n1 HUSB @I%d@\n1 WIFE @I%d@\n1 CHIL @I%d@\n1 CHIL @I%d@\n1 MARR\n2 DATE 1 JAN 1825\n", f, 2*f, 2*f+1, n/2+2*f, n/2+2*f+1)
	}
	return b.String()
}
