package validator

import (
	"fmt"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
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
	if len(sv.summaries) != 0 {
		t.Errorf("option off kept %d summaries", len(sv.summaries))
	}
}

// TestStreamingValidator_CrossRecordChecksKeepNoRecord checks a summary holds
// no pointer to the decoded record it came from, and that Reset drops them.
func TestStreamingValidator_CrossRecordChecksKeepNoRecord(t *testing.T) {
	t.Parallel()
	doc, err := decoder.Decode(strings.NewReader(linksFile(true)))
	if err != nil {
		t.Fatal(err)
	}
	sv := NewStreamingValidator(StreamingOptions{CrossRecordChecks: true})
	for _, r := range doc.Records {
		sv.ValidateRecord(r)
		sum := sv.summaries[len(sv.summaries)-1]
		if sum.Entity == r.Entity {
			t.Fatalf("%s: summary is the decoded entity", r.XRef)
		}
	}
	if len(sv.summaries) != 18 {
		t.Fatalf("kept %d summaries, want 18", len(sv.summaries))
	}
	sv.Reset()
	if len(sv.summaries) != 0 {
		t.Error("Reset kept summaries")
	}
}

// TestStreamingValidator_CrossRecordMemory reports the heap each summary
// holds, the figure docs/guides/untrusted-input.md states, and fails if it
// grows well past it.
func TestStreamingValidator_CrossRecordMemory(t *testing.T) {
	if testing.Short() || raceDetectorEnabled {
		t.Skip("heap measurement is not meaningful in -short mode or under the race detector")
	}
	const n = 20000
	var b strings.Builder
	b.WriteString("0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "0 @I%d@ INDI\n1 NAME A /B/\n1 SEX M\n1 BIRT\n2 DATE 1 JAN 1800\n1 DEAT\n2 DATE 1 JAN 1870\n1 FAMC @FC%d@\n1 FAMS @F%d@\n", i, i, i)
	}
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "0 @F%d@ FAM\n1 HUSB @I%d@\n1 WIFE @I%d@\n1 CHIL @I%d@\n1 CHIL @I%d@\n1 MARR\n2 DATE 1 JAN 1820\n", i, i, (i+1)%n, (i+2)%n, (i+3)%n)
	}
	doc, err := decoder.Decode(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	heap := func() uint64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	var indSum, famSum uint64
	for _, kind := range []string{"INDI", "FAM"} {
		sv := NewStreamingValidator(StreamingOptions{CrossRecordChecks: true})
		before := heap()
		count := 0
		for _, r := range doc.Records {
			if string(r.Type) == kind {
				sv.ValidateRecord(r)
				count++
			}
		}
		after := heap()
		per := (after - before) / uint64(count)
		t.Logf("%s: %d bytes retained per record", kind, per)
		if kind == "INDI" {
			indSum = per
		} else {
			famSum = per
		}
		runtime.KeepAlive(sv)
	}
	// The figures in docs/guides/untrusted-input.md, with headroom for the
	// xref tracker both runs include.
	if indSum > 5000 || famSum > 4000 {
		t.Errorf("summaries grew: %d bytes per individual, %d per family; update the guide", indSum, famSum)
	}
}
