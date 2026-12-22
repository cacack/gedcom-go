package validator

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
)

// randomLinksFile returns a small file of people and families in random
// order, with links that may be one-sided, void, dangling or of the wrong
// kind, reused and missing XRefs, repeated events, and dates of every form.
func randomLinksFile(r *rand.Rand) string {
	dates := []string{"1800", "1 JAN 1820", "ABT 1830", "BEF 1840", "BET 1810 AND 1850", "FROM 1801 TO 1802", "garbage", "(phrase)", "INT 1815 (x)", "JAN 1825", "44 BC", "@#DJULIAN@ 1 JAN 1700/01", "@#DHEBREW@ 1 TSH 5600", "1905", "1950"}
	pedi := []string{"", "", "birth", "adopted", "foster", "sealing", "weird"}
	np, nf := 1+r.Intn(8), 1+r.Intn(5)
	ref := func(p string, k int) string {
		switch r.Intn(25) {
		case 0:
			return "@VOID@"
		case 1:
			return "@X9@"
		case 2:
			return "@F1@"
		case 3:
			return "@I1@"
		}
		return fmt.Sprintf("@%s%d@", p, 1+r.Intn(k))
	}
	ev := func(tag string) string {
		s := "1 " + tag + "\n"
		if r.Intn(8) != 0 {
			s += "2 DATE " + dates[r.Intn(len(dates))] + "\n"
		}
		return s
	}
	var recs []string
	for i := 1; i <= np; i++ {
		id := i
		if r.Intn(12) == 0 {
			id = 1 + r.Intn(np)
		}
		x := fmt.Sprintf(" @I%d@", id)
		if r.Intn(30) == 0 {
			x = ""
		}
		s := "0" + x + " INDI\n"
		if r.Intn(3) != 0 {
			s += "1 SEX " + string("MFUX"[r.Intn(4)]) + "\n"
		}
		for k := r.Intn(3); k > 0; k-- {
			s += ev("BIRT")
		}
		for k := r.Intn(3); k > 0; k-- {
			s += ev("DEAT")
		}
		for k := r.Intn(3); k > 0; k-- {
			s += "1 FAMC " + ref("F", nf) + "\n"
			if p := pedi[r.Intn(len(pedi))]; p != "" {
				s += "2 PEDI " + p + "\n"
			}
		}
		for k := r.Intn(3); k > 0; k-- {
			s += "1 FAMS " + ref("F", nf) + "\n"
		}
		recs = append(recs, s)
	}
	for i := 1; i <= nf; i++ {
		id := i
		if r.Intn(12) == 0 {
			id = 1 + r.Intn(nf)
		}
		s := fmt.Sprintf("0 @F%d@ FAM\n", id)
		for _, tg := range []string{"HUSB", "WIFE"} {
			if r.Intn(4) != 0 {
				s += "1 " + tg + " " + ref("I", np) + "\n"
			}
		}
		for k := r.Intn(4); k > 0; k-- {
			s += "1 CHIL " + ref("I", np) + "\n"
		}
		for k := r.Intn(3); k > 0; k-- {
			s += ev("MARR")
		}
		if r.Intn(6) == 0 {
			s += "1 NO MARR\n2 DATE 1700\n"
		}
		recs = append(recs, s)
	}
	if r.Intn(6) == 0 {
		recs = append(recs, "0 @I1@ SOUR\n1 TITL t\n")
	}
	r.Shuffle(len(recs), func(a, b int) { recs[a], recs[b] = recs[b], recs[a] })
	version := []string{"5.5.1", "7.0"}[r.Intn(2)]
	return "0 HEAD\n1 GEDC\n2 VERS " + version + "\n1 CHAR UTF-8\n" + strings.Join(recs, "") + "0 TRLR\n"
}

// crossFindings returns every field of the cross-record findings in issues,
// sorted.
func crossFindings(issues []Issue) string {
	want := codeSet(crossRecordCodes...)
	var found []string
	for i := range issues {
		if want[issues[i].Code] {
			found = append(found, fmt.Sprintf("%+v", issues[i]))
		}
	}
	sort.Strings(found)
	return strings.Join(found, "\n")
}

// TestStreamingValidator_CrossRecordChecksRandom compares whole findings,
// messages and details included, with ValidateAll's over random files.
func TestStreamingValidator_CrossRecordChecksRandom(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(1149)) // #nosec G404 -- a repeatable test input
	var all strings.Builder
	for range 1500 {
		text := randomLinksFile(r)
		doc, err := decoder.Decode(strings.NewReader(text))
		if err != nil {
			t.Fatal(err)
		}
		batch := crossFindings(NewWithOptions(&ValidateOptions{Strictness: StrictnessStrict, SkipDuplicateDetection: true}).ValidateAll(doc))
		issues, ok := streamIssues(strings.NewReader(text), true)
		if !ok {
			t.Fatal("stream failed")
		}
		if got := crossFindings(issues); got != batch {
			t.Fatalf("streaming and ValidateAll disagree on\n%s\nstreaming:\n%s\nValidateAll:\n%s", text, got, batch)
		}
		all.WriteString(batch)
	}
	for _, code := range crossRecordCodes {
		if !strings.Contains(all.String(), code) {
			t.Errorf("no random file draws %s", code)
		}
	}
}

func TestU32(t *testing.T) {
	t.Parallel()
	for n, want := range map[int]uint32{-1: 0, 0: 0, 7: 7, math.MaxUint32: math.MaxUint32, math.MaxUint32 + 1: 0} {
		if got := u32(n); got != want {
			t.Errorf("u32(%d) = %d, want %d", n, got, want)
		}
	}
}
