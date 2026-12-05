package gedcomgo

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cacack/gedcom-go/v3/converter"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/parser"
)

// Parity tests (#1089): pairs of APIs that answer the same question must give
// the same answer. Several bugs went unseen because the two sides of such a
// pair were each tested alone. These are pairs, not structures, so the
// spec-generated harness (#1079) does not reach them.
//
// The pairs and where each is checked:
//
//   - Parser.Parse vs Records vs LazyParser: TestParity_LineReaders
//   - Date.ToTime vs Date.Bounds: TestParity_DateToTimeWithinBounds
//   - Date.Validate vs Date.Bounds: TestParity_DateValidateBounds
//   - Date.Compare within one calendar vs across calendars:
//     TestParity_DateCompareAcrossCalendars
//   - converter.Convert vs EncodeOptions.TargetVersion on the GEDC header:
//     TestParity_ConvertedAndRetargetedGEDC
//   - Decode vs the streaming decode (parser.Records -> decoder.DecodeRecord):
//     decoder.TestDecodeRecord_MatchesDecodeOnTestdata, which stays in package
//     decoder beside the streamDecode helper it shares with nothing here.
//   - ValidateAll vs StreamingValidator: validator's
//     TestStreamingValidator_ParityWithValidateAll, which stays in package
//     validator because its allowlist (inMemoryOnlyCodes, streamingOnlyCodes)
//     is shared with three other validator tests.
//
// Each intended difference is a knownDifference with its reason: the
// documented contract that makes it intended, or the issue that tracks it as
// a defect. The lists are self-cleaning: a difference no entry explains fails
// the test, and so does an entry no case needs, so fixing a defect fails the
// test until its entry is removed.

// knownDifference is one allowlist entry: the cases it explains, and why they
// differ.
type knownDifference[T any] struct {
	reason  string
	applies func(T) bool
}

// allowlist checks disagreements against its entries and remembers which
// entries were needed. It is not safe for concurrent use.
type allowlist[T any] struct {
	entries []knownDifference[T]
	used    []bool
}

func newAllowlist[T any](entries ...knownDifference[T]) *allowlist[T] {
	return &allowlist[T]{entries: entries, used: make([]bool, len(entries))}
}

// excused reports whether an entry explains c, marking each that does.
func (a *allowlist[T]) excused(c T) bool {
	found := false
	for i, e := range a.entries {
		if e.applies(c) {
			a.used[i], found = true, true
		}
	}
	return found
}

// checkStale fails t for each entry no case needed. Call it only after every
// case ran: a filtered run (-run on a subtest) leaves entries unused.
func (a *allowlist[T]) checkStale(t *testing.T) {
	t.Helper()
	for i, e := range a.entries {
		if !a.used[i] {
			t.Errorf("allowlist entry no longer needed; remove it: %s", e.reason)
		}
	}
}

// utf8BOM is the byte order mark a UTF-8 file may start with.
const utf8BOM = "\xEF\xBB\xBF"

// lineReadCase is a fixture on which one line reader disagrees with the other
// two: odd names it.
type lineReadCase struct {
	data []byte
	odd  string
}

var lineReadKnownDifferences = newAllowlist(
	knownDifference[lineReadCase]{
		reason: "LazyParser reads UTF-8 files only and fails on any other line (NewLazyParser's contract); " +
			"Parse and Records read bytes, normally charset.NewReader's UTF-8 output",
		applies: func(c lineReadCase) bool {
			return strings.HasPrefix(c.odd, "LazyParser") && !utf8.Valid(bytes.TrimPrefix(c.data, []byte(utf8BOM)))
		},
	},
)

// lineKey is everything a line reader reports for a line.
func lineKey(l *parser.Line) string {
	return fmt.Sprintf("%d|%s|%s|%q|%d", l.Level, l.XRef, l.Tag, l.Value, l.LineNumber)
}

// readResult renders what a reader gave: its lines, or that it failed. Two
// readers agree when both fail, whatever their messages.
func readResult(lines []string, err error) string {
	if err != nil {
		return "error"
	}
	return strings.Join(lines, "\n")
}

// recordLines returns the lines seq yields, and each record by its XRef, nil
// for an XRef more than one record carries.
func recordLines(seq func(func(*parser.RawRecord, error) bool)) (lines []string, byXRef map[string]*parser.RawRecord, err error) {
	byXRef = map[string]*parser.RawRecord{}
	for rec, err := range seq {
		if err != nil {
			return nil, nil, err
		}
		for _, l := range rec.Lines {
			lines = append(lines, lineKey(l))
		}
		if rec.XRef != "" {
			if _, dup := byXRef[rec.XRef]; dup {
				byXRef[rec.XRef] = nil // a duplicate XRef names no one record
			} else {
				byXRef[rec.XRef] = rec
			}
		}
	}
	return lines, byXRef, nil
}

// TestParity_LineReaders reads each fixture's raw bytes with Parser.Parse,
// parser.Records and LazyParser.AllRecords, which must give the same lines or
// all fail, and checks that LazyParser.FindRecord gives each record the lines
// Records gives it.
func TestParity_LineReaders(t *testing.T) {
	compared := 0
	for _, path := range gedcomFixtures(t) {
		data, err := os.ReadFile(path) // #nosec G304 -- paths come from the repo's own testdata
		if err != nil {
			t.Fatal(err)
		}

		parsed, parseErr := parser.NewParser().Parse(bytes.NewReader(data))
		var parseLines []string
		for _, l := range parsed {
			parseLines = append(parseLines, lineKey(l))
		}
		streamed, byXRef, recordsErr := recordLines(parser.Records(bytes.NewReader(data)))
		lp := parser.NewLazyParser(bytes.NewReader(data))
		lazy, _, lazyErr := recordLines(lp.AllRecords())

		p, r, l := readResult(parseLines, parseErr), readResult(streamed, recordsErr), readResult(lazy, lazyErr)
		odd := ""
		switch {
		case p == r && r == l:
		case r == l:
			odd = "Parse"
		case p == l:
			odd = "Records"
		case p == r:
			odd = "LazyParser"
		default:
			odd = "all three"
		}
		if odd != "" && !lineReadKnownDifferences.excused(lineReadCase{data, odd}) {
			t.Errorf("%s: %s disagrees (Parse err %v, Records err %v, LazyParser err %v)",
				path, odd, parseErr, recordsErr, lazyErr)
		}
		compared++

		if recordsErr != nil || lp.BuildIndex() != nil {
			continue
		}
		for _, xref := range lp.XRefs() {
			want := byXRef[xref]
			if want == nil {
				continue
			}
			rec, err := lp.FindRecord(xref)
			var got, wantLines []string
			for _, l := range want.Lines {
				wantLines = append(wantLines, lineKey(l))
			}
			if err == nil {
				// FindRecord numbers a record's lines from 1 (its documented
				// contract): shift them to where Records numbers them.
				for _, l := range rec.Lines {
					shifted := *l
					shifted.LineNumber += want.Lines[0].LineNumber - 1
					got = append(got, lineKey(&shifted))
				}
			}
			if readResult(got, err) != strings.Join(wantLines, "\n") &&
				!lineReadKnownDifferences.excused(lineReadCase{data, "LazyParser.FindRecord"}) {
				t.Errorf("%s: LazyParser.FindRecord(%s) disagrees with Records (err %v)", path, xref, err)
			}
		}
	}
	if compared == 0 {
		t.Fatal("no fixture was compared")
	}
	lineReadKnownDifferences.checkStale(t)
}

// generatedDates returns date values across the forms Bounds distinguishes:
// partial and complete dates, invalid days, dual years, B.C., modifiers,
// ranges and periods, in the Gregorian and Julian calendars, plus a few in
// the Hebrew and French Republican calendars, among them Adar (ADR) and
// Adar II (ADS), which exists only in a leap year, in leap year 5660 and
// common year 5661, with and without a day.
func generatedDates() []string {
	var singles []string
	for _, year := range []string{"1", "4 B.C.", "44 B.C.", "1582", "1700", "1731/32", "1899/00", "1900", "2000"} {
		singles = append(singles, year)
		for _, month := range []string{"JAN", "FEB", "MAR", "APR", "DEC"} {
			singles = append(singles, month+" "+year)
			for _, day := range []string{"1", "15", "24", "25", "28", "29", "30", "31"} {
				singles = append(singles, day+" "+month+" "+year)
			}
		}
	}
	var out []string
	for _, calendar := range []string{"", "@#DJULIAN@ "} {
		for _, s := range singles {
			s = calendar + s
			out = append(out, s, "ABT "+s, "BEF "+s, "AFT "+s, "BET "+s+" AND 2001", "FROM 1 JAN 1 TO "+s)
		}
	}
	return append(out,
		"@#DHEBREW@ 5660", "@#DHEBREW@ TSH 5660", "@#DHEBREW@ 1 TSH 5660", "@#DHEBREW@ 1 TSH 5660/61",
		"@#DHEBREW@ ADR 5660", "@#DHEBREW@ ADS 5660", "@#DHEBREW@ 1 ADS 5660",
		"@#DHEBREW@ ADR 5661", "@#DHEBREW@ ADS 5661", "@#DHEBREW@ 1 ADS 5661",
		"BET @#DHEBREW@ ADS 5661 AND 2001", "BET 1 JAN 1 AND @#DHEBREW@ ADS 5661",
		"@#DFRENCH R@ 8", "@#DFRENCH R@ VEND 8", "@#DFRENCH R@ 1 VEND 8",
	)
}

var toTimeBoundsKnownDifferences = newAllowlist(
	knownDifference[*gedcom.Date]{
		reason: "ToTime converts a range's or period's first date and does not read EndDate (its documented " +
			"contract); Bounds places no day for one whose EndDate names a day that does not exist",
		applies: func(d *gedcom.Date) bool { return d.EndDate != nil && d.EndDate.Validate() != nil },
	},
)

// TestParity_DateToTimeWithinBounds checks that the day ToTime gives is one
// Bounds allows, and that a Gregorian date Bounds pins to one day converts to
// that day.
func TestParity_DateToTimeWithinBounds(t *testing.T) {
	converted := 0
	for _, s := range generatedDates() {
		d, err := gedcom.ParseDate(s)
		if err != nil {
			t.Fatalf("ParseDate(%q): %v", s, err)
		}
		earliest, latest, ok := d.Bounds()
		tm, err := d.ToTime()

		var problem string
		switch {
		case err == nil && !ok:
			problem = fmt.Sprintf("ToTime gives %s, Bounds places no day", tm.Format("2006-01-02"))
		case err == nil:
			converted++
			day := gedcom.GregorianToJDN(tm.Year(), int(tm.Month()), tm.Day())
			if day < earliest || day > latest {
				problem = fmt.Sprintf("ToTime gives %s (JDN %d), outside Bounds [%d, %d]", tm.Format("2006-01-02"), day, earliest, latest)
			}
		case ok && earliest == latest && d.Calendar == gedcom.CalendarGregorian:
			problem = fmt.Sprintf("Bounds pins JDN %d, ToTime fails: %v", earliest, err)
		}
		if problem != "" && !toTimeBoundsKnownDifferences.excused(d) {
			t.Errorf("%q: %s", s, problem)
		}
	}
	if converted == 0 {
		t.Fatal("ToTime converted no date; the test proves nothing")
	}
	toTimeBoundsKnownDifferences.checkStale(t)
}

var validateBoundsKnownDifferences = newAllowlist[*gedcom.Date]()

// TestParity_DateValidateBounds checks that Validate accepts exactly the
// dates Bounds places: a date Validate accepts names days that exist, and one
// it rejects names none. Each endpoint of a range or period is checked alone,
// since Validate also rejects a range that ends before it starts, which
// Bounds still places.
func TestParity_DateValidateBounds(t *testing.T) {
	compared := 0
	for _, s := range generatedDates() {
		d, err := gedcom.ParseDate(s)
		if err != nil {
			t.Fatalf("ParseDate(%q): %v", s, err)
		}
		start := *d
		start.Modifier, start.EndDate = gedcom.ModifierNone, nil
		endpoints := []*gedcom.Date{&start}
		if d.EndDate != nil {
			endpoints = append(endpoints, d.EndDate)
		}
		for _, e := range endpoints {
			compared++
			_, _, ok := e.Bounds()
			err := e.Validate()
			if (err == nil) == ok || validateBoundsKnownDifferences.excused(e) {
				continue
			}
			if ok {
				t.Errorf("%q: Bounds places an endpoint Validate rejects: %v", s, err)
			} else {
				t.Errorf("%q: Validate accepts an endpoint Bounds places no day for", s)
			}
		}
	}
	if compared == 0 {
		t.Fatal("no date was compared")
	}
	validateBoundsKnownDifferences.checkStale(t)
}

// compareCase is a date x compared with one day written in the Gregorian
// calendar and in another calendar.
type compareCase struct {
	x, gregorian, other *gedcom.Date
}

var compareKnownDifferences = newAllowlist[compareCase]()

// sameDayIn writes the Gregorian day jdn in calendar cal.
func sameDayIn(cal gedcom.Calendar, jdn int) *gedcom.Date {
	var y, m, d int
	switch cal {
	case gedcom.CalendarJulian:
		y, m, d = gedcom.JDNToJulian(jdn)
	case gedcom.CalendarHebrew:
		y, m, d = gedcom.JDNToHebrew(jdn)
	case gedcom.CalendarFrenchRepublican:
		y, m, d = gedcom.JDNToFrench(jdn)
	}
	return &gedcom.Date{Calendar: cal, Year: y, Month: m, Day: d}
}

// TestParity_DateCompareAcrossCalendars checks that Compare orders a date
// against a day the same way whether that day is written in the date's own
// calendar or in another: within one calendar Compare compares fields, across
// calendars it compares Julian Day Numbers, and the two must agree.
func TestParity_DateCompareAcrossCalendars(t *testing.T) {
	var xs []*gedcom.Date
	for _, year := range []int{1795, 1899, 1900, 1901} {
		for _, month := range []int{0, 1, 2, 3, 4, 12} {
			for _, day := range []int{0, 1, 2, 15, 28, 29, 30, 31} {
				if month == 0 && day != 0 {
					continue
				}
				xs = append(xs, &gedcom.Date{Calendar: gedcom.CalendarGregorian, Year: year, Month: month, Day: day})
			}
		}
	}

	compared := 0
	for _, y := range xs {
		if y.Day == 0 || y.Validate() != nil {
			continue // the other side is a whole, real day
		}
		jdn := gedcom.GregorianToJDN(y.Year, y.Month, y.Day)
		for _, cal := range []gedcom.Calendar{gedcom.CalendarJulian, gedcom.CalendarHebrew, gedcom.CalendarFrenchRepublican} {
			other := sameDayIn(cal, jdn)
			if earliest, latest, ok := other.Bounds(); !ok || earliest != jdn || latest != jdn {
				continue // a day that calendar cannot write
			}
			for _, x := range xs {
				compared++
				within, across := x.Compare(y), x.Compare(other)
				reverseWithin, reverseAcross := y.Compare(x), other.Compare(x)
				if within == across && reverseWithin == reverseAcross {
					continue
				}
				if !compareKnownDifferences.excused(compareCase{x, y, other}) {
					t.Errorf("Compare(%d-%02d-%02d, %d-%02d-%02d) = %d, but against the same day in %s (%d-%02d-%02d) = %d; reversed %d and %d",
						x.Year, x.Month, x.Day, y.Year, y.Month, y.Day, within,
						cal, other.Year, other.Month, other.Day, across, reverseWithin, reverseAcross)
				}
			}
		}
	}
	if compared == 0 {
		t.Fatal("no date was compared")
	}
	compareKnownDifferences.checkStale(t)
}

// gedcStructure returns the GEDC structure of the header in GEDCOM text: its
// lines, as level, tag and value. The text is read leniently, since a
// malformed fixture's records stay malformed when re-encoded; the header the
// encoder writes is never.
func gedcStructure(t *testing.T, text []byte) []string {
	t.Helper()
	lines, _, err := parser.NewParser().ParseWithOptions(bytes.NewReader(text), &parser.ParseOptions{Lenient: true})
	if err != nil {
		t.Fatalf("reading output: %v", err)
	}
	var out []string
	in := false
	for i, l := range lines {
		if l.Level == 0 && i > 0 {
			break // the end of HEAD
		}
		if l.Level <= 1 {
			in = l.Level == 1 && l.Tag == "GEDC"
		}
		if in {
			out = append(out, fmt.Sprintf("%d %s %s", l.Level, l.Tag, l.Value))
		}
	}
	return out
}

// headerCase is a fixture whose GEDC structure the converter and the encoder's
// retarget write differently for one target version.
type headerCase struct {
	path   string
	target gedcom.Version
}

var headerKnownDifferences = newAllowlist[headerCase]()

// TestParity_ConvertedAndRetargetedGEDC checks that converter.Convert and
// EncodeOptions.TargetVersion, which build the header's GEDC structure
// separately (#602, #615, #674), write the same one for every fixture and
// every other version.
func TestParity_ConvertedAndRetargetedGEDC(t *testing.T) {
	compared := 0
	for _, path := range gedcomFixtures(t) {
		data, err := os.ReadFile(path) // #nosec G304 -- paths come from the repo's own testdata
		if err != nil {
			t.Fatal(err)
		}
		doc, err := decoder.Decode(bytes.NewReader(data))
		if err != nil {
			continue // malformed fixtures exercise the decoder, not this
		}
		for _, target := range []gedcom.Version{gedcom.Version55, gedcom.Version551, gedcom.Version70} {
			if target == doc.Header.Version {
				continue
			}
			converted, _, err := converter.Convert(doc, target)
			if err != nil {
				t.Errorf("%s: Convert to %s: %v", path, target, err)
				continue
			}
			var viaConverter, viaEncoder bytes.Buffer
			if err := encoder.Encode(&viaConverter, converted); err != nil {
				t.Errorf("%s: encoding the %s conversion: %v", path, target, err)
				continue
			}
			if err := encoder.EncodeWithOptions(&viaEncoder, doc, &encoder.EncodeOptions{TargetVersion: target}); err != nil {
				t.Errorf("%s: encoding with TargetVersion %s: %v", path, target, err)
				continue
			}
			compared++
			got, want := gedcStructure(t, viaEncoder.Bytes()), gedcStructure(t, viaConverter.Bytes())
			if !slices.Equal(got, want) && !headerKnownDifferences.excused(headerCase{path, target}) {
				t.Errorf("%s to %s: TargetVersion writes GEDC\n  %s\nthe converter writes\n  %s",
					path, target, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
			}
		}
	}
	if compared == 0 {
		t.Fatal("no header was compared")
	}
	headerKnownDifferences.checkStale(t)
}
