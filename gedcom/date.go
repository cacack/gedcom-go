package gedcom

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/cacack/gedcom-go/v3/internal/errmark"
)

// Calendar represents the calendar system used for a date.
type Calendar int

const (
	// CalendarGregorian is the default Gregorian calendar
	CalendarGregorian Calendar = iota
	// CalendarJulian is the Julian calendar
	CalendarJulian
	// CalendarHebrew is the Hebrew calendar
	CalendarHebrew
	// CalendarFrenchRepublican is the French Republican calendar
	CalendarFrenchRepublican
	// CalendarExtension is a GEDCOM 7.0 extension calendar, whose tag is in
	// Date.CalendarTag (ADR 0014)
	CalendarExtension
)

// String returns the string representation of the calendar.
func (c Calendar) String() string {
	switch c {
	case CalendarGregorian:
		return "Gregorian"
	case CalendarJulian:
		return "Julian"
	case CalendarHebrew:
		return "Hebrew"
	case CalendarFrenchRepublican:
		return "French Republican"
	case CalendarExtension:
		return "Extension"
	default:
		return "Unknown"
	}
}

// DateModifier represents modifiers for date precision and ranges.
type DateModifier int

const (
	// ModifierNone indicates an exact date with no modifier
	ModifierNone DateModifier = iota
	// ModifierAbout indicates an approximate date (ABT)
	ModifierAbout
	// ModifierCalculated indicates a calculated date (CAL)
	ModifierCalculated
	// ModifierEstimated indicates an estimated date (EST)
	ModifierEstimated
	// ModifierBefore indicates a date before the specified date (BEF)
	ModifierBefore
	// ModifierAfter indicates a date after the specified date (AFT)
	ModifierAfter
	// ModifierBetween indicates a date range (BET...AND)
	ModifierBetween
	// ModifierFrom indicates a period starting from a date (FROM)
	ModifierFrom
	// ModifierTo indicates a period ending at a date (TO)
	ModifierTo
	// ModifierFromTo indicates a period with start and end dates (FROM...TO)
	ModifierFromTo
	// ModifierInterpreted indicates an interpreted date where the user has clarified
	// an ambiguous original phrase (INT). The original phrase is stored in InterpretedFrom.
	ModifierInterpreted
)

// String returns the string representation of the date modifier.
func (m DateModifier) String() string {
	switch m {
	case ModifierNone:
		return ""
	case ModifierAbout:
		return "ABT"
	case ModifierCalculated:
		return "CAL"
	case ModifierEstimated:
		return "EST"
	case ModifierBefore:
		return "BEF"
	case ModifierAfter:
		return "AFT"
	case ModifierBetween:
		return "BET"
	case ModifierFrom:
		return "FROM"
	case ModifierTo:
		return "TO"
	case ModifierFromTo:
		return "FROM TO"
	case ModifierInterpreted:
		return "INT"
	default:
		return "Unknown"
	}
}

// Date represents a parsed GEDCOM date with support for multiple calendar systems,
// modifiers, and date ranges/periods.
type Date struct {
	// Original is the raw GEDCOM date string (preserved for round-trip)
	Original string `json:",omitempty"`

	// Day is the day of the month (0 if unknown, 1-31)
	Day int `json:",omitempty"`

	// Month is the month (0 if unknown, 1-12)
	Month int `json:",omitempty"`

	// Year is the year (0 if unknown)
	Year int `json:",omitempty"`

	// Modifier indicates the type of date (exact, approximate, range, etc.)
	Modifier DateModifier

	// EndDate is populated for ranges (BET...AND) and periods (FROM...TO)
	EndDate *Date `json:",omitempty"`

	// Calendar indicates the calendar system (Gregorian, Julian, Hebrew,
	// French Republican, or an extension calendar named by CalendarTag)
	Calendar Calendar

	// CalendarTag is the GEDCOM 7.0 extension calendar as written ("_MAYAN"),
	// set when Calendar is CalendarExtension; ParseDate does not resolve it
	// through a SCHMA. See HasExtension.
	CalendarTag string `json:",omitempty"`

	// MonthTag is the month as written when the library cannot number it:
	// an extension month on any calendar ("_JOUR"), or any month on an
	// extension calendar ("COMP" in "_CALENDRIER 4 COMP 8"). Month is 0 when
	// it is set. See HasExtension.
	MonthTag string `json:",omitempty"`

	// EpochTag is the epoch as written when it is an extension epoch
	// ("_AD"), or any epoch on an extension calendar ("BCE"); IsBC is false
	// when it is set. See HasExtension.
	EpochTag string `json:",omitempty"`

	// IsBC is true for B.C./BCE dates
	IsBC bool `json:",omitempty"`

	// DualYear is the second year for dual dating (e.g., 1751 from "1750/51"),
	// or 0 if none. A one- or two-digit suffix gives the last digits of the year
	// that follows Year: "1699/00" is 1700, and on a B.C. date, where the following
	// year is the smaller number, "100/99 BC" is 99. A longer suffix is taken as
	// written. ParseDate accepts a suffix that is not the following year (e.g.
	// "1750/53" gives 1753, "1750/50" gives 1850, "1750/1749" gives 1749) so the
	// value is preserved; Validate reports it. A B.C. dual year of 0 ("1/0 BC")
	// cannot be represented and reads as no dual year. ToGregorian clears it
	// on a non-Gregorian date, converting from the New Style year.
	DualYear int `json:",omitempty"`

	// Phrase contains the text for date phrases (e.g., "unknown" from "(unknown)")
	// or the GEDCOM 7.0 PHRASE under the DATE. A PHRASE is free text and may
	// contain "\n", where the file continued it on a CONT line; see
	// "Multi-line Text" in the package documentation and FEATURES.md.
	Phrase string `json:",omitempty"`

	// IsPhrase is true when the date is a phrase, not a parseable date. The
	// decoder also sets it for a DATE whose value is empty or does not parse
	// but has a PHRASE substructure (a GEDCOM 7.0 construct, though the decoder
	// does this whatever the file's version): Phrase holds the PHRASE,
	// Original the raw value, and no other field claims a parsed date (Day,
	// Month and Year are 0, Modifier is none, Calendar is Gregorian).
	IsPhrase bool `json:",omitempty"`

	// IsInterpreted is true when the date uses the INT modifier, indicating
	// the user has interpreted an ambiguous original phrase
	IsInterpreted bool `json:",omitempty"`

	// InterpretedFrom contains the original phrase that was interpreted,
	// without the surrounding parentheses (e.g., "about eighteen fifty" from
	// "INT 1850 (about eighteen fifty)")
	InterpretedFrom string `json:",omitempty"`
}

// monthNames maps three-letter month abbreviations to month numbers.
// Case-insensitive matching is handled by converting input to uppercase.
var monthNames = map[string]int{
	"JAN": 1, "FEB": 2, "MAR": 3, "APR": 4,
	"MAY": 5, "JUN": 6, "JUL": 7, "AUG": 8,
	"SEP": 9, "OCT": 10, "NOV": 11, "DEC": 12,
}

// hebrewMonthNames maps Hebrew month codes to month numbers.
// The Hebrew calendar has 13 months (Adar II only in leap years).
var hebrewMonthNames = map[string]int{
	"TSH": 1,  // Tishrei
	"CSH": 2,  // Cheshvan
	"KSL": 3,  // Kislev
	"TVT": 4,  // Tevet
	"SHV": 5,  // Shevat
	"ADR": 6,  // Adar
	"ADS": 7,  // Adar II (leap years only)
	"NSN": 8,  // Nisan
	"IYR": 9,  // Iyar
	"SVN": 10, // Sivan
	"TMZ": 11, // Tammuz
	"AAV": 12, // Av
	"ELL": 13, // Elul
}

// frenchMonthNames maps French Republican month codes to month numbers.
// The French Republican calendar has 12 months of 30 days plus complementary days.
//
//nolint:misspell // THER is the GEDCOM code for Thermidor, not a misspelling of "there"
var frenchMonthNames = map[string]int{
	"VEND": 1,  // Vendémiaire
	"BRUM": 2,  // Brumaire
	"FRIM": 3,  // Frimaire
	"NIVO": 4,  // Nivôse
	"PLUV": 5,  // Pluviôse
	"VENT": 6,  // Ventôse
	"GERM": 7,  // Germinal
	"FLOR": 8,  // Floréal
	"PRAI": 9,  // Prairial
	"MESS": 10, // Messidor
	"THER": 11, // Thermidor
	"FRUC": 12, // Fructidor
	"COMP": 13, // Complementary days (Sans-culottides)
}

// ParseDate parses a GEDCOM date string into a Date struct.
// Supports exact dates, partial dates, modifiers, ranges, periods, dual dating,
// B.C. dates, and date phrases.
//
// Examples:
//   - "25 DEC 2020" -> exact date
//   - "JAN 1900" -> partial date (month and year)
//   - "1850" -> partial date (year only)
//   - "ABT 1850" -> approximate date
//   - "BET 1850 AND 1860" -> date range
//   - "FROM 1880 TO 1920" -> date period
//   - "21 FEB 1750/51" -> dual dating
//   - "44 BC" -> B.C. date
//   - "@#DJULIAN@ 1 JAN 1750" or "JULIAN 1 JAN 1750" -> Julian calendar (5.5.x escape or 7.0 keyword)
//   - "(unknown)" -> date phrase
//
// Both calendar forms are accepted regardless of the document's GEDCOM version;
// ParseDate does not check version conformance (spec-interpretation policy
// SI-002), and reads the 5.5.x phrase, INT, dual-year and B.C. forms that 7.0
// removed in every version (SI-015). Month codes, modifiers and calendar names
// are read in any case, in every version (SI-003), and whitespace around a
// date or between its words in any amount (SI-016).
//
// A day or year is unsigned decimal digits: a sign ("-1850", "+5 JAN 1850")
// is an error naming the component, as is a day or year written as 0, which
// no calendar has (0 is the "absent" value of Day and Year). Leading zeros
// are read in every version ("07 JUN 0882" is 7 JUN 882); Date.WrittenForm
// drops them for GEDCOM 7.0 (SI-025). A B.C. year takes
// a BC suffix, which only the Gregorian and Julian calendars have. A day past
// its month's length ("31 FEB 2000") and a reversed range such as "BET 1860
// AND 1850" parse; Validate reports them (SI-017). A day or year too large
// for an int is an error (SI-021).
//
// A GEDCOM 7.0 extension calendar, month or epoch ("_MAYAN 5 _KIN 2000",
// "FRENCH_R 2 _JOUR 8", "1 JAN 2000 _AD") is kept as written in CalendarTag,
// MonthTag and EpochTag, with no SCHMA consulted, and the date has no place in
// time (see HasExtension and ADR 0014). A leading extension tag followed by
// more of the date is the calendar; every month and epoch of an extension
// calendar is a tag, BCE included. A day or year of 0 is an error there too
// (SI-018). In a range or period, a calendar applies only to the
// date it precedes, so "BET JULIAN 1 JAN 1700 AND 1 JAN 1800" ends on a
// Gregorian date. An escape written ahead of the modifier ("@#DJULIAN@ BET
// 1700 AND 1750") is the default for both dates.
//
// Every error wraps ErrEmptyDate when s is empty or only whitespace, and
// ErrInvalidDate otherwise; match them with errors.Is.
func ParseDate(s string) (*Date, error) {
	date, err := parseDate(s)
	if err != nil {
		// "Empty" is a property of the whole input, decided here rather than
		// at the error site: an empty component inside a non-blank date
		// ("ABT", "BC") is an invalid date, not an empty one.
		if strings.TrimSpace(s) == "" {
			return nil, errmark.Mark(ErrEmptyDate, err)
		}
		return nil, errmark.Mark(ErrInvalidDate, err)
	}
	return date, nil
}

// ParseDateLenient parses a date as ParseDate does and, when ParseDate rejects
// it, retries with a fixed list of English spellings rewritten to the GEDCOM
// keywords they stand for. Exporters that pass a date through as typed
// (Ancestry) write "June 1880" and "about 1873" where GEDCOM has "JUN 1880"
// and "ABT 1873".
//
// readAs is "" when s is a date ParseDate accepts. Otherwise it is the GEDCOM
// form s was read as ("JUN 1880", "ABT 1873", "BET 1880 AND 1885"), and
// date.Original is still s as given, so the value is written back unchanged.
//
// The spellings, matched case-insensitively on whitespace-separated words:
//   - a full English month name ("June", "december"), or a three-letter
//     month code with a trailing period ("Jan.")
//   - as the first word, "about", "before", "after" or "between" (with "and"
//     between the two dates), or one of ABT, BEF, AFT, EST, CAL and BET with a
//     trailing period ("abt.")
//
// It never accepts more than ParseDate plus that list: no "1935-1993", no
// "December 12, 1846", no "circa". A value with a parenthesis, or one naming
// the Hebrew or French Republican calendar, is left to ParseDate alone.
//
// When s is not recovered, the error is the one ParseDate(s) returns.
//
// Only the decoder reads dates this way; every other package uses ParseDate
// (spec-interpretation policy SI-001).
func ParseDateLenient(s string) (date *Date, readAs string, err error) {
	date, err = ParseDate(s)
	if err == nil {
		return date, "", nil
	}
	normalized, changed := normalizeEnglishDate(s)
	if !changed {
		return nil, "", err
	}
	date, lenientErr := ParseDate(normalized)
	if lenientErr != nil {
		return nil, "", err
	}
	date.Original = s
	return date, normalized, nil
}

// englishMonthNames maps full English month names, in upper case, to the
// GEDCOM month codes. MAY is its own code.
var englishMonthNames = map[string]string{
	"JANUARY": "JAN", "FEBRUARY": "FEB", "MARCH": "MAR", "APRIL": "APR",
	"JUNE": "JUN", "JULY": "JUL", "AUGUST": "AUG", "SEPTEMBER": "SEP",
	"OCTOBER": "OCT", "NOVEMBER": "NOV", "DECEMBER": "DEC",
}

// englishModifiers maps English modifier words, in upper case, to the GEDCOM
// keywords.
var englishModifiers = map[string]string{
	"ABOUT": "ABT", "BEFORE": "BEF", "AFTER": "AFT", "BETWEEN": "BET",
}

// dottedModifiers holds the GEDCOM modifier keywords read with a trailing
// period.
var dottedModifiers = map[string]bool{
	"ABT": true, "BEF": true, "AFT": true, "EST": true, "CAL": true, "BET": true,
}

// normalizeEnglishDate returns s with the spellings ParseDateLenient lists
// rewritten to GEDCOM keywords, its words joined by single spaces, and reports
// whether any word was rewritten.
func normalizeEnglishDate(s string) (string, bool) {
	// A parenthesis opens a date phrase, whose words are not date keywords.
	if strings.Contains(s, "(") {
		return s, false
	}
	upper := strings.ToUpper(s)
	if strings.Contains(upper, "HEBREW") || strings.Contains(upper, "FRENCH") {
		return s, false
	}

	fields := strings.Fields(s)
	changed := false
	isRange := false
	for i, field := range fields {
		keyword := englishDateKeyword(field, i == 0, isRange)
		if i == 0 {
			isRange = keyword == "BET"
		}
		if keyword != "" {
			fields[i] = keyword
			changed = true
		}
	}
	return strings.Join(fields, " "), changed
}

// englishDateKeyword returns the GEDCOM keyword field is rewritten to, or ""
// when it is kept as written. A modifier is read only as the first word of a
// date, and "and" only inside a range opened by "between" or "bet.".
func englishDateKeyword(field string, first, inRange bool) string {
	word := strings.ToUpper(field)
	bare, dotted := strings.CutSuffix(word, ".")
	if first {
		if keyword := englishModifiers[word]; keyword != "" {
			return keyword
		}
		if dotted && dottedModifiers[bare] {
			return bare
		}
	}
	if keyword := englishMonthNames[word]; keyword != "" {
		return keyword
	}
	if dotted && monthNames[bare] != 0 {
		return bare
	}
	if inRange && word == "AND" && field != word {
		return word
	}
	return ""
}

// parseDate is ParseDate without the sentinel classification of its errors.
func parseDate(s string) (*Date, error) {
	if s == "" {
		return nil, fmt.Errorf("empty date string")
	}

	// Preserve original string
	original := s

	// Trim and normalize whitespace
	s = strings.TrimSpace(s)
	s = normalizeWhitespace(s)

	// Create date with original string
	date := &Date{
		Original: original,
		Calendar: CalendarGregorian, // Default calendar
	}

	// Check for date phrase first (starts with '(')
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		date.IsPhrase = true
		date.Phrase = s[1 : len(s)-1] // Remove parentheses
		return date, nil
	}

	if escape := uninterpretedCalendarEscape(s); escape != "" {
		return nil, fmt.Errorf("%w: %s", ErrUninterpretedCalendar, escape)
	}

	// Check for a leading calendar escape sequence. The grammar puts the escape
	// inside each <date> production, so this only seeds the default calendar for
	// the components below; parseDateComponents strips a per-component escape of
	// its own and overrides the seed. A seeded calendar is named, so a
	// leading extension tag after it is a month, not a calendar.
	calendar, rest, calendarFound := parseCalendarEscape(s)
	if calendarFound {
		date.Calendar = calendar
		s = rest
	}

	// Check for date modifier
	modifier, rest, found := parseModifier(s)
	if found {
		date.Modifier = modifier
		s = rest

		// Handle range and period modifiers
		switch modifier {
		case ModifierBetween:
			// BET date1 AND date2
			return parseDateRange(s, original, date.Calendar, calendarFound)
		case ModifierFrom, ModifierTo, ModifierFromTo:
			// FROM date, TO date, or FROM date TO date
			return parseDatePeriod(s, original, modifier, date.Calendar, calendarFound)
		case ModifierInterpreted:
			// INT date (original phrase)
			return parseInterpretedDate(s, original, date.Calendar, calendarFound)
		}
	}

	// Parse the date components (day, month, year, BC, dual year)
	if err := parseDateComponents(s, date, calendarFound); err != nil {
		return nil, err
	}

	return date, nil
}

// gedcom7Calendars maps the GEDCOM 7 calendar keywords to calendars. The 7.0
// grammar spells them case-sensitively, so lookups use the field as written.
// Extension calendars (_XXX) are read by parseDateComponents.
var gedcom7Calendars = map[string]Calendar{
	"GREGORIAN": CalendarGregorian,
	"JULIAN":    CalendarJulian,
	"HEBREW":    CalendarHebrew,
	"FRENCH_R":  CalendarFrenchRepublican,
}

// uninterpretedCalendarEscape returns @#DROMAN@ or @#DUNKNOWN@ when the date
// components of s hold that escape, in any case (SI-003), or "" when they hold
// neither. GEDCOM 5.5 and 5.5.1 define both calendars but give neither a date
// structure, so the library does not interpret a date in one
// (ErrUninterpretedCalendar). Text from the first "(" on is an INT phrase, not
// a date component, so an escape named there does not count.
func uninterpretedCalendarEscape(s string) string {
	components, _, _ := strings.Cut(s, "(")
	upper := strings.ToUpper(components)
	for _, escape := range []string{"@#DROMAN@", "@#DUNKNOWN@"} {
		if strings.Contains(upper, escape) {
			return escape
		}
	}
	return ""
}

// parseCalendarEscape parses a leading calendar marker and returns the calendar
// type and the remaining string. It accepts both the GEDCOM 5.5.x escape form
// (e.g. @#DJULIAN@) and the GEDCOM 7 keyword form (e.g. JULIAN).
func parseCalendarEscape(s string) (Calendar, string, bool) {
	if first, rest, _ := strings.Cut(s, " "); first != "" {
		if calendar, ok := gedcom7Calendars[first]; ok {
			return calendar, strings.TrimSpace(rest), true
		}
	}

	if !strings.HasPrefix(s, "@#D") {
		return CalendarGregorian, s, false
	}

	// Find the closing @
	end := strings.Index(s[3:], "@")
	if end == -1 {
		return CalendarGregorian, s, false
	}

	calendarName := s[3 : 3+end]
	rest := strings.TrimSpace(s[3+end+1:])

	var calendar Calendar
	switch strings.ToUpper(calendarName) {
	case "GREGORIAN":
		calendar = CalendarGregorian
	case "JULIAN":
		calendar = CalendarJulian
	case "HEBREW":
		calendar = CalendarHebrew
	case "FRENCH R":
		calendar = CalendarFrenchRepublican
	default:
		return CalendarGregorian, s, false
	}

	return calendar, rest, true
}

// parseModifier parses a date modifier keyword and returns the modifier type
// and the remaining string.
func parseModifier(s string) (DateModifier, string, bool) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ModifierNone, s, false
	}

	firstWord := strings.ToUpper(fields[0])
	var modifier DateModifier
	var found bool

	switch firstWord {
	case "ABT":
		modifier = ModifierAbout
		found = true
	case "CAL":
		modifier = ModifierCalculated
		found = true
	case "EST":
		modifier = ModifierEstimated
		found = true
	case "BEF":
		modifier = ModifierBefore
		found = true
	case "AFT":
		modifier = ModifierAfter
		found = true
	case "BET":
		modifier = ModifierBetween
		found = true
	case "FROM":
		modifier = ModifierFrom
		found = true
	case "TO":
		modifier = ModifierTo
		found = true
	case "INT":
		modifier = ModifierInterpreted
		found = true
	default:
		return ModifierNone, s, false
	}

	// Return the rest of the string after the modifier
	rest := strings.TrimSpace(strings.TrimPrefix(s, fields[0]))
	return modifier, rest, found
}

// parseDateRange parses a date range in the format "date1 AND date2".
// defaultCal is the calendar each date starts from; either date may override it
// with a calendar escape of its own. named is whether a calendar was written
// ahead of the modifier (see parseDateComponents).
func parseDateRange(s, original string, defaultCal Calendar, named bool) (*Date, error) {
	// Find the AND keyword (case-insensitive, byte-safe)
	andIndex := indexFoldASCII(s, " AND ")
	if andIndex == -1 {
		return nil, fmt.Errorf("invalid date range: missing AND keyword in '%s'", original)
	}

	// Parse the first date
	date1Str := strings.TrimSpace(s[:andIndex])
	date1 := &Date{Original: original, Calendar: defaultCal, Modifier: ModifierBetween}
	if err := parseDateComponents(date1Str, date1, named); err != nil {
		return nil, fmt.Errorf("invalid start date in range: %w", err)
	}

	// Parse the second date. A calendar applies only to the date it precedes,
	// so the first date's does not carry over.
	date2Str := strings.TrimSpace(s[andIndex+5:]) // Skip " AND "
	date2 := &Date{Original: "", Calendar: defaultCal}
	if err := parseDateComponents(date2Str, date2, named); err != nil {
		return nil, fmt.Errorf("invalid end date in range: %w", err)
	}

	date1.EndDate = date2
	return date1, nil
}

// parseDatePeriod parses a date period (FROM, TO, or FROM...TO).
// defaultCal is the calendar each date starts from; either date may override it
// with a calendar escape of its own. named is whether a calendar was written
// ahead of the modifier (see parseDateComponents).
func parseDatePeriod(s, original string, modifier DateModifier, defaultCal Calendar, named bool) (*Date, error) {
	// Check if there's a TO keyword for FROM...TO format (case-insensitive, byte-safe)
	toIndex := indexFoldASCII(s, " TO ")

	if modifier == ModifierFrom && toIndex != -1 {
		// FROM date1 TO date2
		date1Str := strings.TrimSpace(s[:toIndex])
		date1 := &Date{Original: original, Calendar: defaultCal, Modifier: ModifierFromTo}
		if err := parseDateComponents(date1Str, date1, named); err != nil {
			return nil, fmt.Errorf("invalid start date in period: %w", err)
		}

		// Parse the second date. A calendar applies only to the date it
		// precedes, so the first date's does not carry over.
		date2Str := strings.TrimSpace(s[toIndex+4:]) // Skip " TO "
		date2 := &Date{Original: "", Calendar: defaultCal}
		if err := parseDateComponents(date2Str, date2, named); err != nil {
			return nil, fmt.Errorf("invalid end date in period: %w", err)
		}

		date1.EndDate = date2
		return date1, nil
	}

	// Simple FROM or TO
	date := &Date{Original: original, Calendar: defaultCal, Modifier: modifier}
	if err := parseDateComponents(s, date, named); err != nil {
		return nil, err
	}
	return date, nil
}

// parseInterpretedDate parses an interpreted date in the format "date (original phrase)".
// The date portion is parsed normally, and the phrase is stored in InterpretedFrom.
// Examples:
//   - "1850 (about eighteen fifty)" -> Year=1850, InterpretedFrom="about eighteen fifty"
//   - "25 DEC 1850 (Christmas day)" -> Day=25, Month=12, Year=1850, InterpretedFrom="Christmas day"
//   - "1850" -> Year=1850, InterpretedFrom="" (no phrase is valid)
//
// defaultCal is the calendar the date starts from; the date may override it with
// a calendar escape of its own. named is whether a calendar was written ahead
// of the modifier (see parseDateComponents).
func parseInterpretedDate(s, original string, defaultCal Calendar, named bool) (*Date, error) {
	date := &Date{
		Original:      original,
		Calendar:      defaultCal,
		Modifier:      ModifierInterpreted,
		IsInterpreted: true,
	}

	// Find the opening parenthesis to separate date from phrase
	parenIndex := strings.Index(s, "(")
	if parenIndex == -1 {
		// No parenthetical phrase - just parse the date
		if err := parseDateComponents(s, date, named); err != nil {
			return nil, err
		}
		return date, nil
	}

	// Extract the date portion (before the opening paren)
	dateStr := strings.TrimSpace(s[:parenIndex])
	if dateStr == "" {
		return nil, fmt.Errorf("empty date in interpreted date: '%s'", original)
	}

	// Parse the date portion
	if err := parseDateComponents(dateStr, date, named); err != nil {
		return nil, err
	}

	// Extract the phrase between parentheses
	// Find the last closing paren to handle nested parens
	phraseStart := parenIndex + 1
	lastParen := strings.LastIndex(s, ")")
	if lastParen == -1 {
		// No closing paren - treat rest of string as phrase
		date.InterpretedFrom = s[phraseStart:]
	} else {
		date.InterpretedFrom = s[phraseStart:lastParen]
	}

	return date, nil
}

// isBCSuffix checks if a string is a B.C./BCE suffix.
func isBCSuffix(s string) bool {
	upper := strings.ToUpper(s)
	return upper == "BC" || upper == "B.C." || upper == "BCE" || upper == "B.C.E."
}

// parseDateComponents parses the date components (day, month, year, BC, dual year) from a string.
// A calendar escape belongs to the <date> production, so one may appear here even after a
// modifier keyword has been consumed (e.g. "ABT @#DJULIAN@ MAR 1066"); it overrides the
// calendar the caller seeded on date. The strip must precede tokenization because
// "@#DFRENCH R@" contains a space that strings.Fields would split.
//
// A 7.0 extension calendar, month or epoch is kept as written (ADR 0014): a
// leading extension tag followed by more of the date is the calendar, unless
// named says a calendar was written ahead of the modifier, and a final
// extension tag is the epoch.
func parseDateComponents(s string, date *Date, named bool) error {
	calendar, rest, found := parseCalendarEscape(strings.TrimSpace(s))
	if found {
		date.Calendar = calendar
		s = rest
	}

	fields := strings.Fields(s)
	if len(fields) == 0 {
		return fmt.Errorf("empty date")
	}
	if !found && !named && len(fields) > 1 && isExtensionTag(fields[0]) {
		date.Calendar, date.CalendarTag = CalendarExtension, fields[0]
		fields = fields[1:]
	}

	fields, err := cutEpoch(fields, date)
	if err != nil {
		return err
	}
	return parseDateFields(fields, date)
}

// cutEpoch sets date's epoch from the last of fields, when it is one, and
// returns the fields before it: an extension epoch, any epoch of an
// extension calendar, or a B.C./BCE suffix.
func cutEpoch(fields []string, date *Date) ([]string, error) {
	last := fields[len(fields)-1]
	if len(fields) > 1 && (isExtensionTag(last) || date.Calendar == CalendarExtension && last == "BCE") {
		date.EpochTag = last
		return fields[:len(fields)-1], nil
	}
	if !isBCSuffix(last) {
		return fields, nil
	}
	if date.Calendar == CalendarExtension {
		return nil, fmt.Errorf("invalid epoch %s: an extension calendar's epoch is BCE or an extension tag", last)
	}
	date.IsBC = true
	fields = fields[:len(fields)-1] // Remove BC suffix
	if len(fields) == 0 {
		return nil, fmt.Errorf("empty date after BC suffix")
	}
	// Only the Gregorian and Julian calendars have an epoch: 7.0
	// Appendix A, and 5.5.1's DATE_HEBR and DATE_FREN, which have no
	// B.C.
	if date.Calendar == CalendarHebrew || date.Calendar == CalendarFrenchRepublican {
		return nil, fmt.Errorf("the %s calendar has no B.C. epoch", date.Calendar)
	}
	return fields, nil
}

// parseDateFields parses date fields after BC suffix has been handled.
func parseDateFields(fields []string, date *Date) error {
	switch len(fields) {
	case 1:
		return parseYearOnly(fields[0], date)
	case 2:
		return parseMonthYear(fields, date)
	case 3:
		return parseDayMonthYear(fields, date)
	default:
		return fmt.Errorf("invalid date format: too many components in '%s'", strings.Join(fields, " "))
	}
}

// parseYearOnly parses a year-only date (possibly with dual year).
func parseYearOnly(yearStr string, date *Date) error {
	year, dualYear, err := parseYearWithDual(yearStr, date.IsBC)
	if err != nil {
		return err
	}
	date.Year = year
	date.DualYear = dualYear
	return nil
}

// parseMonthYear parses a month-year date (no day).
func parseMonthYear(fields []string, date *Date) error {
	if err := parseMonth(fields[0], date); err != nil {
		return err
	}
	year, dualYear, err := parseYearWithDual(fields[1], date.IsBC)
	if err != nil {
		return err
	}
	date.Year = year
	date.DualYear = dualYear
	return nil
}

// parseDayMonthYear parses a full day-month-year date.
func parseDayMonthYear(fields []string, date *Date) error {
	day, err := parseDateNumber("day", fields[0])
	if err != nil {
		return err
	}
	if day == 0 {
		return fmt.Errorf("invalid day: %s (a day of the month is 1-31)", fields[0])
	}
	if err := parseMonth(fields[1], date); err != nil {
		return err
	}
	year, dualYear, err := parseYearWithDual(fields[2], date.IsBC)
	if err != nil {
		return err
	}
	date.Day = day
	date.Year = year
	date.DualYear = dualYear
	return nil
}

// parseMonth sets date's Month from the month field s, or its MonthTag when
// s is an extension month or date is on an extension calendar, whose months
// the library cannot number (ADR 0014).
func parseMonth(s string, date *Date) error {
	if isExtensionTag(s) || date.Calendar == CalendarExtension {
		if !isTag(s) {
			return fmt.Errorf("invalid month '%s' for extension calendar %s (a month is a tag)", s, date.CalendarTag)
		}
		date.MonthTag = s
		return nil
	}
	month, err := parseMonthForCalendar(s, date.Calendar)
	if err != nil {
		return err
	}
	date.Month = month
	return nil
}

// isTag reports whether s is a GEDCOM 7.0 tag, standard or extension: an
// upper-case letter or underscore, then upper-case letters, digits and
// underscores (stdTag / extTag), at least two characters for an extension.
func isTag(s string) bool {
	if s == "" || s == "_" || s[0] != '_' && (s[0] < 'A' || s[0] > 'Z') {
		return false
	}
	for i := 1; i < len(s); i++ {
		if c := s[i]; c != '_' && (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// isExtensionTag reports whether s is a GEDCOM 7.0 extension tag (extTag):
// an underscore, then at least one upper-case letter, digit or underscore.
func isExtensionTag(s string) bool {
	return strings.HasPrefix(s, "_") && isTag(s)
}

// parseMonthForCalendar parses a month code for a specific calendar system.
// Returns the month number (1-13 depending on calendar) or an error if invalid.
// Month codes are case-insensitive.
func parseMonthForCalendar(s string, calendar Calendar) (int, error) {
	monthMap := calendarMonths(calendar)
	if monthMap == nil {
		return 0, fmt.Errorf("unsupported calendar type: %s", calendar)
	}

	month, ok := monthMap[strings.ToUpper(s)]
	if !ok {
		return 0, fmt.Errorf("invalid month code '%s' for %s calendar", s, calendar)
	}
	return month, nil
}

// calendarMonths returns the month codes of calendar, or nil for an unknown
// calendar.
func calendarMonths(calendar Calendar) map[string]int {
	switch calendar {
	case CalendarGregorian, CalendarJulian:
		return monthNames
	case CalendarHebrew:
		return hebrewMonthNames
	case CalendarFrenchRepublican:
		return frenchMonthNames
	}
	return nil
}

// monthCode returns the GEDCOM code of month on calendar (FEB, ADS, VEND),
// or the month number when calendar has no such month.
func monthCode(calendar Calendar, month int) string {
	for code, n := range calendarMonths(calendar) {
		if n == month {
			return code
		}
	}
	return strconv.Itoa(month)
}

// parseYearWithDual parses a year field that may contain dual dating (e.g., "1750/51" or "1750/1751").
// Returns the primary year and dual year (0 if no dual year). isBC selects the
// direction in which a short suffix resolves; see Date.DualYear.
func parseYearWithDual(s string, isBC bool) (primaryYear, dualYear int, err error) {
	// Check for dual year format (year/year)
	if strings.Contains(s, "/") {
		parts := strings.Split(s, "/")
		if len(parts) != 2 {
			return 0, 0, fmt.Errorf("invalid dual year format: %s", s)
		}

		primaryYear, err := parseDateNumber("primary year in dual date", parts[0])
		if err != nil {
			return 0, 0, err
		}
		if primaryYear == 0 {
			return 0, 0, errNoYearZero(parts[0])
		}

		// Parse secondary year - may be 2-digit or 4-digit
		secondaryStr := parts[1]
		secondaryYear, err := parseDateNumber("secondary year in dual date", secondaryStr)
		if err != nil {
			return 0, 0, err
		}

		switch len(secondaryStr) {
		case 1:
			secondaryYear = followingYearEndingIn(primaryYear, secondaryYear, 10, isBC)
		case 2:
			secondaryYear = followingYearEndingIn(primaryYear, secondaryYear, 100, isBC)
		default:
			// A longer dual year is a whole year, not a suffix, so it cannot be 0.
			if secondaryYear == 0 {
				return 0, 0, errNoYearZero(secondaryStr)
			}
		}

		return primaryYear, secondaryYear, nil
	}

	// No dual year
	year, err := parseDateNumber("year", s)
	if err != nil {
		return 0, 0, err
	}
	if year == 0 {
		return 0, 0, errNoYearZero(s)
	}
	return year, 0, nil
}

// parseDateNumber parses the day or year field s, which must be unsigned
// decimal digits: a B.C. year is written with a BC suffix, never a minus sign.
// component names the field in the error.
func parseDateNumber(component, s string) (int, error) {
	if s != "" && (s[0] == '-' || s[0] == '+') {
		return 0, fmt.Errorf("invalid %s: %s (a date number has no sign; write a B.C. year with a BC suffix)", component, s)
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %s", component, s)
	}
	return n, nil
}

// errNoYearZero reports a year written as 0: no supported calendar has one,
// and 1 B.C. is followed by A.D. 1.
func errNoYearZero(s string) error {
	return fmt.Errorf("invalid year: %s (there is no year 0; 1 BC is followed by AD 1)", s)
}

// followingYearEndingIn returns the nearest year after primary, in the
// direction years run (downward for B.C.), that is congruent to suffix modulo
// modulus (10 for a one-digit suffix, 100 for two). For example
// (1699, 0, 100) is 1700 and (100, 99, 100, B.C.) is 99.
// The result is not guaranteed to be the year following primary: "1750/53"
// gives 1753, and a B.C. suffix with no earlier year above 0, such as 45/46 BC
// or 100/00 BC, keeps primary's leading digits (46, 100). Validate reports
// such a dual year; the value is kept so nothing written is lost.
func followingYearEndingIn(primary, suffix, modulus int, isBC bool) int {
	year := primary - primary%modulus + suffix
	if !isBC && year <= primary {
		year += modulus
	}
	if isBC && year >= primary && year-modulus > 0 {
		year -= modulus
	}
	return year
}

// normalizeWhitespace normalizes multiple spaces/tabs to single spaces.
func normalizeWhitespace(s string) string {
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}

// indexFoldASCII returns the byte index of the first case-insensitive occurrence
// of the ASCII substr in s, or -1 if not found.
// Unlike strings.Index(strings.ToUpper(s), substr), this is safe for strings
// containing non-ASCII or invalid UTF-8 bytes because it does not change the
// byte length of s.
func indexFoldASCII(s, substr string) int {
	n := len(substr)
	if n == 0 {
		return 0
	}
	if n > len(s) {
		return -1
	}
	for i := 0; i <= len(s)-n; i++ {
		if strings.EqualFold(s[i:i+n], substr) {
			return i
		}
	}
	return -1
}

// Validate checks if the date is semantically valid (e.g., no day overflow like Feb 30).
// For ranges (BET...AND) and periods (FROM...TO), both the start date and EndDate
// are checked independently; the first error is returned, and an error in the end
// date is prefixed with "invalid end date". A partial endpoint's day is
// skipped without skipping the other one. When both endpoints pass, a range or
// period whose start is entirely after its end (BET 1860 AND 1850) is an error;
// endpoints of differing precision that overlap (BET JAN 1850 AND 1850) are not.
// It holds a date to its calendar, which ParseDate does not (spec-interpretation
// policy SI-017).
//
// Each endpoint gets three checks, in order: its year range, its dual year,
// then its day. The year-range check runs on every date: a Year beyond
// 1,000,000 either side of the epoch is an error. ParseDate rejects a written
// day or year of 0, so a 0 here always means absent.
// The dual-year check runs on every date, partial or not, on any calendar: a
// DualYear that is not the year following Year (e.g. "1750/53") is an error.
// The day check is skipped for partial dates (day, month, or year is 0),
// except that a Julian, Hebrew or French Republican month-only date is checked
// for a month its year does not have (@#DHEBREW@ ADS 5785, Adar II in a common
// year), as Bounds does. The validator package relies on Gregorian partial
// dates being skipped, clearing Day to check only a dual year, so keep them
// skipped.
// Julian, Hebrew and French Republican dates are checked with the bound
// Bounds uses, so a day or month the calendar does not have that year
// (@#DJULIAN@ 30 FEB 1700, @#DHEBREW@ 1 ADS 5785, @#DFRENCH R@ 6 COMP 5) is
// an error naming the date and calendar; a dual Julian date is checked in its
// New Style year (see Bounds). Until #720, 6 COMP of French Republican years
// III, VII and XI, the historical sextile years, is accepted.
// Gregorian dates are checked on the proleptic Gregorian calendar using astronomical
// years (1 BCE = year 0, a leap year), matching the calendar conversions; error
// messages report the era year as written. A dual Gregorian date is checked in
// its New Style year too, so 29 FEB 1723/24 is valid and 29 FEB 1722/23 is not.
// Uses stdlib time.Date() to detect invalid dates via normalization.
func (d *Date) Validate() error {
	if err := d.validateEndpoint(); err != nil {
		return err
	}
	if d.EndDate != nil {
		if err := d.EndDate.validateEndpoint(); err != nil {
			return fmt.Errorf("invalid end date: %w", err)
		}
	}
	return d.validateOrder()
}

// validateEndpoint checks a single date (ignoring EndDate): its year range,
// its dual year, then its day. The day of a date with an extension calendar,
// month or epoch is not checked, since its month's length is unknown.
func (d *Date) validateEndpoint() error {
	if err := d.validateYearRange(); err != nil {
		return err
	}
	if err := d.validateDualYear(); err != nil {
		return err
	}
	if d.HasExtension() {
		return nil
	}
	return d.validateDay()
}

// errExtension is the error of a conversion or count that needs to place d,
// which HasExtension reports, in time.
func (d *Date) errExtension(operation string) error {
	return fmt.Errorf("cannot %s: the date has an extension calendar, month or epoch (%s)", operation, d.extensionTags())
}

// extensionTags lists the extension tags d keeps, as written.
func (d *Date) extensionTags() string {
	var tags []string
	for _, tag := range []string{d.CalendarTag, d.MonthTag, d.EpochTag} {
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	if len(tags) == 0 {
		return "no tag recorded"
	}
	return strings.Join(tags, " ")
}

// extensionError is the error of an operation on two dates when either has an
// extension calendar, month or epoch, naming which; nil when neither has.
func extensionError(d1, d2 *Date, operation string) error {
	if d1.HasExtension() {
		return fmt.Errorf("first date: %w", d1.errExtension(operation))
	}
	if d2.HasExtension() {
		return fmt.Errorf("second date: %w", d2.errExtension(operation))
	}
	return nil
}

// HasExtension reports whether the date itself, not its EndDate, has a
// GEDCOM 7.0 extension calendar, month or epoch, kept in CalendarTag,
// MonthTag and EpochTag (spec-interpretation policy SI-018, ADR 0014). The
// library does not know such a calendar, month or epoch, so the date has no
// place in time: Bounds and AgeAt are not ok, ToGregorian, ToTime and
// YearsBetween return an error, IsBefore and IsAfter are false, Compare sorts
// it after every date without one, and Validate does not check its day.
func (d *Date) HasExtension() bool {
	return d != nil && (d.Calendar == CalendarExtension || d.MonthTag != "" || d.EpochTag != "")
}

// validateYearRange checks that Year is within maxBoundsYear of the epoch, so
// year arithmetic on the date (dual-year checks, Bounds) cannot overflow.
func (d *Date) validateYearRange() error {
	if d.Year < -maxBoundsYear || d.Year > maxBoundsYear {
		return fmt.Errorf("invalid date: year %d is beyond %d", d.Year, maxBoundsYear)
	}
	return nil
}

// validateOrder checks that a range or period does not end before it starts:
// the start's earliest day must not follow the end's latest day. Endpoints
// Bounds cannot place are not compared.
func (d *Date) validateOrder() error {
	if d.EndDate == nil {
		return nil
	}
	startEarliest, _, startOK := d.endpointBounds()
	_, endLatest, endOK := d.EndDate.endpointBounds()
	if !startOK || !endOK || startEarliest <= endLatest {
		return nil
	}
	if d.Original != "" {
		return fmt.Errorf("invalid date range %q: the end date is before the start date", d.Original)
	}
	return fmt.Errorf("invalid date range: the end date is before the start date")
}

// validateDualYear checks that a DualYear is the year following Year,
// which on a B.C. date is the smaller number.
func (d *Date) validateDualYear() error {
	if d.DualYear == 0 {
		return nil
	}
	following := d.Year + 1
	if d.IsBC {
		following = d.Year - 1
	}
	if d.DualYear != following {
		return fmt.Errorf("invalid date: dual year %d does not follow %d (a slash year is read as Old Style dual dating)", d.DualYear, d.Year)
	}
	return nil
}

// validateDay checks a single date (ignoring EndDate) for day overflow, and a
// non-Gregorian month-only date for a month its year does not have.
// ToTime also relies on it to reject dates that time.Date would roll over
// (e.g. 31 FEB 1900 becoming 3 MAR 1900), and ToGregorian to reject
// non-Gregorian days that the calendar arithmetic would roll over (30 FEB
// 1700 Julian becoming 12 MAR 1700), so loosening this check loosens both.
// ToTime deliberately does not check the dual year: a time.Time has no use for it.
// A dual date's day is checked in its New Style year when known, the year
// Bounds and ToTime place it in, so 29 FEB 1731/32 is 29 February 1732.
func (d *Date) validateDay() error {
	// Skip validation for partial dates, except that a non-Gregorian
	// month-only date is checked for a month the year lacks (ADS 5785)
	if d.Month == 0 || d.Year == 0 {
		return nil
	}
	if d.Calendar != CalendarGregorian {
		return d.validateCalendarDay()
	}
	if d.Day == 0 {
		return nil
	}
	d = d.inNewStyle()

	// Use time.Date to check if the date normalizes (indicating overflow)
	year := AstronomicalYear(d.Year, d.IsBC)
	t := time.Date(year, time.Month(d.Month), d.Day, 0, 0, 0, 0, time.UTC)

	// If the date normalized to a different day or month, it's invalid
	if t.Day() != d.Day || int(t.Month()) != d.Month {
		// Build informative error message using the era year as written
		monthName := getMonthName(d.Month)
		daysInMonth := getDaysInMonth(d.Month, year)
		eraYear := strconv.Itoa(d.Year)
		if d.IsBC {
			eraYear += " BCE"
		}

		if d.Day > daysInMonth {
			return fmt.Errorf("invalid date: %s has %d days in %s, got day %d", monthName, daysInMonth, eraYear, d.Day)
		}
		return fmt.Errorf("invalid date: %d %s %s", d.Day, monthName, eraYear)
	}

	return nil
}

// validateCalendarDay checks a non-Gregorian date's day and month, or its
// month alone when Day is 0, with the bound Bounds uses (boundsInYear), in
// the year ToGregorian converts from: a dual date's New Style year when
// known, else Year.
func (d *Date) validateCalendarDay() error {
	inYear := d.inNewStyle().Year
	if inYear < -maxBoundsYear || inYear > maxBoundsYear {
		return nil // beyond what Bounds places; Validate reports the year itself
	}
	if _, _, ok := d.boundsInYear(inYear); ok {
		return nil
	}
	if d.Calendar == CalendarFrenchRepublican && d.Month == 13 && d.Day == 6 &&
		(inYear == 3 || inYear == 7 || inYear == 11) {
		// The calendar in force had sextile years III, VII and XI, not the
		// Romme years calendarToJDN uses (#720); do not report a real day.
		return nil
	}
	var written string
	if d.Day != 0 {
		written = strconv.Itoa(d.Day) + " "
	}
	year := strconv.Itoa(d.Year)
	if d.DualYear != 0 {
		year += "/" + strconv.Itoa(d.DualYear)
	}
	if d.IsBC {
		year += " BCE"
	}
	return fmt.Errorf("invalid date: %s%s %s does not exist on the %s calendar", written, monthCode(d.Calendar, d.Month), year, d.Calendar)
}

// getMonthName returns the full month name for a month number (1-12).
func getMonthName(month int) string {
	monthNames := []string{
		"", "January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December",
	}
	if month < 1 || month > 12 {
		return "Unknown"
	}
	return monthNames[month]
}

// getDaysInMonth returns the number of days in a month for a given astronomical year.
func getDaysInMonth(month, year int) int {
	// Use time.Date with day 0 of next month to get last day of current month
	t := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC)
	return t.Day()
}

// compareInts returns -1 if a < b, 0 if a == b, 1 if a > b.
func compareInts(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// defaultToOne returns 1 if val is 0, otherwise returns val.
func defaultToOne(val int) int {
	if val == 0 {
		return 1
	}
	return val
}

// Compare compares two dates and returns -1 if d < other, 0 if d == other, 1 if d > other.
// For partial dates, missing components are treated as the earliest possible value
// (day=1, month=1). B.C. dates sort before all A.D. dates, and among B.C. dates,
// higher year numbers are earlier (100 BC < 200 BC).
//
// When comparing dates with different calendars, both dates are converted to JDN
// (Julian Day Number) for accurate cross-calendar comparison. A day or month
// the calendar does not have that year is not rolled over: 31 FEB 1900 sorts
// after 28 FEB 1900 and before 1 MAR 1900 against a date in any calendar, as
// it does within the Gregorian calendar.
//
// A dual date is read in New Style, as Bounds reads it: "11 FEB 1731/32"
// compares equal to 11 FEB 1732. A dual date whose New Style year is unknown
// is read in Year (for a DualYear that follows Year, its earliest reading):
// one that does not say which side of 25 March it falls on ("1731/32",
// "MAR 1731/32"), whose DualYear is not the following year, or that is not
// Gregorian or Julian. So "MAR 1731/32" sorts
// as March 1731 while "1 MAR 1731/32" sorts as March 1732.
//
// Compare ignores Modifier, so it gives a sort order, not proof that one date
// precedes another; see Bounds for that.
//
// A date that HasExtension reports cannot be placed in time, so it sorts
// after every date that can. Two such dates sort in byte order of Original,
// then of their calendar, year, month, day and epoch, so dates with no
// Original (a range's EndDate, a Date built in code) are equal only when
// those are: a stable order, not a chronological one.
func (d *Date) Compare(other *Date) int {
	if d == nil && other == nil {
		return 0
	}
	if d == nil {
		return -1
	}
	if other == nil {
		return 1
	}
	if cmp, ok := compareExtension(d, other); ok {
		return cmp
	}
	d, other = d.inNewStyle(), other.inNewStyle()

	// If calendars differ, place both in time for comparison
	if d.Calendar != other.Calendar {
		key1, ok1 := d.dayKey()
		key2, ok2 := other.dayKey()
		if ok1 && ok2 {
			return key1.compare(key2)
		}

		// If either cannot be placed (year=0, an unsupported calendar), fall
		// through to the same-calendar logic
	}

	// Same calendar (or cross-calendar conversion failed) - use original logic.
	// dayKey must order dates as these fields do within one calendar, or the
	// order over mixed calendars is not transitive; TestDate_Compare_TotalOrder
	// guards that.

	// Handle BC vs AD comparison
	if d.IsBC != other.IsBC {
		if d.IsBC {
			return -1 // BC dates come before AD dates
		}
		return 1 // AD dates come after BC dates
	}

	// Compare years (reversed for BC dates: 100 BC > 200 BC)
	y1, y2 := d.Year, other.Year
	if cmp := compareInts(y1, y2); cmp != 0 {
		if d.IsBC {
			return -cmp // Reverse for BC
		}
		return cmp
	}

	// Years are equal, compare months (treat 0 as 1)
	m1 := defaultToOne(d.Month)
	m2 := defaultToOne(other.Month)
	if cmp := compareInts(m1, m2); cmp != 0 {
		return cmp
	}

	// Months are equal, compare days (treat 0 as 1)
	d1 := defaultToOne(d.Day)
	d2 := defaultToOne(other.Day)
	return compareInts(d1, d2)
}

// dayKey is where Compare places a date across calendars, in an order that
// agrees with the field order Compare uses within one calendar.
type dayKey struct {
	// jdn is the Julian Day Number of the date's day or, for a day or month
	// the calendar does not have that year, of the last real day before it.
	jdn int
	// months and days say how far the written month and day run past jdn's
	// day: zero for a real day, so 31 FEB 1900 sorts after 28 FEB 1900 by
	// three days and before 1 MAR 1900, as it does against them in the
	// Gregorian calendar, rather than rolling over to 3 MAR 1900.
	months, days int
}

// compare returns -1, 0 or 1 as k is before, the same as or after other.
func (k dayKey) compare(other dayKey) int {
	if c := compareInts(k.jdn, other.jdn); c != 0 {
		return c
	}
	if c := compareInts(k.months, other.months); c != 0 {
		return c
	}
	return compareInts(k.days, other.days)
}

// dayKey places the date for Compare, reading a missing month or day as the
// first, as Compare does. ok is false for a date with no year, a negative
// month or day, or a calendar calendarToJDN does not support. Like toJDN, it
// ignores IsBC outside the Gregorian and Julian calendars.
func (d *Date) dayKey() (key dayKey, ok bool) {
	if d.Year == 0 || d.Month < 0 || d.Day < 0 {
		return dayKey{}, false
	}
	year, lastMonth := d.Year, 13 // Hebrew and French Republican
	if d.Calendar == CalendarGregorian || d.Calendar == CalendarJulian {
		year, lastMonth = AstronomicalYear(d.Year, d.IsBC), 12
	}
	month, day := defaultToOne(d.Month), defaultToOne(d.Day)
	// Walk back from the written month to the last month the year has
	for m := min(month, lastMonth); m >= 1; m-- {
		start, next, err := monthSpan(d.Calendar, year, m, lastMonth)
		if err != nil {
			return dayKey{}, false
		}
		length := next - start
		if length <= 0 {
			continue // a month the year does not have (ADS in a common year)
		}
		if m == month && day <= length {
			return dayKey{jdn: start + day - 1}, true
		}
		return dayKey{jdn: next - 1, months: month - m, days: day - length}, true
	}
	return dayKey{}, false
}

// monthSpan returns the Julian Day Numbers of the first day of month in year
// on cal and of the first day of the month after it; lastMonth is the
// calendar's last month number. year is as calendarToJDN takes it. A month
// the year does not have spans no days: next <= start.
func monthSpan(cal Calendar, year, month, lastMonth int) (start, next int, err error) {
	nextYear, nextMonth := year, month+1
	if nextMonth > lastMonth {
		nextYear, nextMonth = year+1, 1
	}
	start, err = calendarToJDN(cal, year, month, 1)
	if err != nil {
		return 0, 0, err
	}
	// next is the first day of a later month: if start converts, so does it
	next, _ = calendarToJDN(cal, nextYear, nextMonth, 1)
	return start, next, nil
}

// compareExtension is Compare when d or other has an extension calendar,
// month or epoch, and ok is false when neither has.
func compareExtension(d, other *Date) (order int, ok bool) {
	dExt, otherExt := d.HasExtension(), other.HasExtension()
	switch {
	case dExt && otherExt:
		for _, order := range []int{
			strings.Compare(d.Original, other.Original),
			strings.Compare(d.CalendarTag, other.CalendarTag),
			compareInts(int(d.Calendar), int(other.Calendar)),
			compareInts(d.Year, other.Year),
			compareInts(d.DualYear, other.DualYear),
			strings.Compare(d.MonthTag, other.MonthTag),
			compareInts(d.Month, other.Month),
			compareInts(d.Day, other.Day),
			strings.Compare(d.EpochTag, other.EpochTag),
		} {
			if order != 0 {
				return order, true
			}
		}
		return 0, true
	case dExt:
		return 1, true
	case otherExt:
		return -1, true
	}
	return 0, false
}

// Bounds returns the earliest and latest day the date can denote, as Julian
// Day Numbers (see GregorianToJDN), so bounds from any calendar compare
// directly. Unlike Compare, which reads a partial date as its first day and
// ignores modifiers, Bounds covers every reading of the date:
//   - A partial date spans its whole month or year: "1503" runs from
//     1 JAN 1503 to 31 DEC 1503.
//   - ABT, CAL, EST and INT dates are bounded by the period they name; Bounds
//     does not guess how far "about" reaches.
//   - BEF and TO have no earliest day and AFT and FROM no latest; the open end
//     is math.MinInt or math.MaxInt. The named date itself is included, so
//     "BEF 1850" ends on 31 DEC 1850.
//   - BET...AND and FROM...TO run from the earlier endpoint's earliest day to
//     the later endpoint's latest.
//   - A dual date is read in New Style: "11 FEB 1731/32" is 11 FEB 1732, since
//     DualYear applies from 1 January to 24 March and Year from 25 March. A
//     dual date that does not say which side of 25 March it falls on ("1731/32",
//     "MAR 1731/32"), whose DualYear is not the year following Year (see
//     Validate), or that is not Gregorian or Julian, spans both readings.
//
// ok is false when the date or a range's end date has no year, the date is a
// phrase, its calendar is unknown, either has an extension calendar, month or
// epoch (see HasExtension), it names a month or day the calendar does
// not have that year (31 FEB 1850, Adar II in a common Hebrew year), or its
// year is beyond 1,000,000. earliest and latest are meaningless when ok is
// false.
//
// The open ends math.MinInt and math.MaxInt are sentinels: compare them, but
// do not add to or subtract from them, which overflows.
//
// One date is provably before another when its latest day is before the
// other's earliest: aLatest < bEarliest holds on every reading of both.
// Compare and IsBefore can disagree with Bounds on partial, modified and dual
// dates; use Bounds when the question is what the dates prove.
func (d *Date) Bounds() (earliest, latest int, ok bool) {
	if d == nil || d.IsPhrase {
		return 0, 0, false
	}
	earliest, latest, ok = d.endpointBounds()
	if !ok {
		return 0, 0, false
	}
	switch d.Modifier {
	case ModifierBefore, ModifierTo:
		return math.MinInt, latest, true
	case ModifierAfter, ModifierFrom:
		return earliest, math.MaxInt, true
	case ModifierBetween, ModifierFromTo:
		if d.EndDate == nil {
			return 0, 0, false
		}
		endEarliest, endLatest, ok := d.EndDate.endpointBounds()
		if !ok {
			return 0, 0, false
		}
		return min(earliest, endEarliest), max(latest, endLatest), true
	}
	return earliest, latest, true
}

// endpointBounds bounds a single date, ignoring Modifier and EndDate. A dual
// date whose New Style year is unknown spans both of its years.
func (d *Date) endpointBounds() (earliest, latest int, ok bool) {
	if d.HasExtension() {
		return 0, 0, false
	}
	if d.DualYear == 0 {
		return d.boundsInYear(d.Year)
	}
	if year, known := d.newStyleYear(); known {
		return d.boundsInYear(year)
	}
	earliest, latest, ok = d.boundsInYear(d.Year)
	dualEarliest, dualLatest, dualOK := d.boundsInYear(d.DualYear)
	return min(earliest, dualEarliest), max(latest, dualLatest), ok && dualOK
}

// newStyleYear returns the year a dual date falls in when the year starts on
// 1 January: DualYear from 1 January to 24 March, Year from 25 March. known is
// false when the date does not say which side of 25 March it falls on, its
// DualYear is not the following year, or it is not Gregorian or Julian.
func (d *Date) newStyleYear() (year int, known bool) {
	if d.validateDualYear() != nil || (d.Calendar != CalendarGregorian && d.Calendar != CalendarJulian) {
		return 0, false
	}
	switch {
	case d.Month == 1 || d.Month == 2 || (d.Month == 3 && d.Day >= 1 && d.Day <= 24):
		return d.DualYear, true
	case d.Month > 3 || (d.Month == 3 && d.Day >= 25):
		return d.Year, true
	}
	return 0, false
}

// inNewStyle returns d with Year set to its New Style year and DualYear
// cleared, when d is a dual date whose New Style year is known (see
// newStyleYear); otherwise it returns d itself. Compare and YearsBetween read
// dates through it, so they order dual dates as Bounds does.
func (d *Date) inNewStyle() *Date {
	if d.DualYear == 0 {
		return d
	}
	year, known := d.newStyleYear()
	if !known {
		return d
	}
	result := *d
	result.Year, result.DualYear = year, 0
	return &result
}

// maxBoundsYear is the largest year, before or after the epoch, that Bounds
// places and Validate accepts. Larger years are not genealogical dates, and
// keeping them out keeps the day arithmetic from overflowing.
const maxBoundsYear = 1_000_000

// boundsInYear bounds the date's day and month, or its whole month or year
// when those are 0, within year on the date's calendar. ok is false for a
// month or day the calendar does not have that year, such as 31 FEB or Adar II
// in a common Hebrew year.
func (d *Date) boundsInYear(year int) (earliest, latest int, ok bool) {
	if year == 0 || year < -maxBoundsYear || year > maxBoundsYear || d.Month < 0 {
		return 0, 0, false
	}
	lastMonth := 13 // Hebrew and French Republican
	if d.Calendar == CalendarGregorian || d.Calendar == CalendarJulian {
		year = AstronomicalYear(year, d.IsBC)
		lastMonth = 12
	}

	var start, next int
	var err error
	if d.Month == 0 {
		start, err = calendarToJDN(d.Calendar, year, 1, 1)
		next, _ = calendarToJDN(d.Calendar, year+1, 1, 1)
	} else {
		start, next, err = monthSpan(d.Calendar, year, d.Month, lastMonth)
	}
	if err != nil {
		return 0, 0, false
	}
	if next <= start {
		return 0, 0, false // a month the year does not have
	}
	if d.Month == 0 || d.Day == 0 {
		return start, next - 1, true
	}
	day := start + d.Day - 1
	if d.Day < 1 || day >= next {
		return 0, 0, false // a day the month does not have
	}
	return day, day, true
}

// ToTime converts the date to a time.Time value.
// Returns an error if the date is incomplete (missing day, month, or year),
// if the calendar is not Gregorian, or if the day does not exist in that
// month and year (e.g. 31 FEB 1900, 29 FEB 1900), using the same rule as
// Validate; invalid dates are never rolled over into the following month.
// B.C. dates use astronomical year numbering via AstronomicalYear, so the
// result's Year() is 0 for 1 BCE and -43 for 44 BCE (proleptic Gregorian).
// A date with an extension calendar, month or epoch (see HasExtension) is an
// error. Modifier is ignored, and a range or period converts its first date:
// EndDate is not read. Bounds covers the whole date.
//
// A dual date is read in New Style, as Bounds reads it: "15 FEB 1731/32" is
// 15 February 1732. One whose DualYear is not the year following Year
// ("15 FEB 1750/53") converts in Year, its earliest reading, as Compare
// reads it.
func (d *Date) ToTime() (time.Time, error) {
	if d.HasExtension() {
		return time.Time{}, d.errExtension("convert date to time")
	}
	if d.Calendar != CalendarGregorian {
		return time.Time{}, fmt.Errorf("ToTime only supports Gregorian calendar, got %s", d.Calendar)
	}

	if d.Year == 0 {
		return time.Time{}, fmt.Errorf("incomplete date: year is missing")
	}
	if d.Month == 0 {
		return time.Time{}, fmt.Errorf("incomplete date: month is missing")
	}
	if d.Day == 0 {
		return time.Time{}, fmt.Errorf("incomplete date: day is missing")
	}
	if err := d.validateDay(); err != nil {
		return time.Time{}, err
	}

	d = d.inNewStyle()
	return time.Date(AstronomicalYear(d.Year, d.IsBC), time.Month(d.Month), d.Day, 0, 0, 0, 0, time.UTC), nil
}

// String returns the original GEDCOM date string. WrittenForm returns it
// spelled as a given version's grammar writes it.
func (d *Date) String() string {
	return d.Original
}

// WrittenForm returns d.Original spelled the way version v's grammar writes a
// DATE value. It changes spelling only, so ParseDate reads the result as the
// same date:
//   - ASCII letters are upper case. GEDCOM 7.0 writes its keywords, months,
//     calendars and epochs as case-sensitive tags (§1.3 stdTag, §2.4 "%s"
//     strings); ParseDate reads them in any case in every version (SI-003).
//   - For Version70 only, a day or primary year loses its leading zeros
//     ("07 JUN 1882" is "7 JUN 1882"): a 7.0 Integer's leading zeros have no
//     meaning and should be omitted (§2.2, SI-025). A dual-year suffix keeps
//     its digits, whose count carries meaning ("1699/00" is 1700), and 5.5
//     and 5.5.1 keep every digit as written.
//
// Phrase text is copied verbatim: an INT date's text from its first "(" on,
// and a date phrase such as "(unknown)", which comes back unchanged. So is
// everything else: whitespace (SI-016), the calendar's escape or keyword
// form (SI-002; the converter rewrites forms), and extension tags, which are
// upper case already. d.Original also comes back unchanged when ParseDate
// rejects it, as for a ParseDateLenient read such as "June 1880" or a PHRASE
// date the decoder built from an unparseable value; call ParseDate first to
// tell such a value from one already in written form. A nil d gives "".
//
// The result is never longer than d.Original: upper-casing keeps the length,
// and only a stripped leading zero shortens it. The validator's DATE_CASE and
// DATE_LEADING_ZERO checks rely on this. WrittenForm reads d.Original only;
// it does not format Day, Month and Year, so a Date built or edited in code
// gives "" or its stale Original.
func (d *Date) WrittenForm(v Version) string {
	if d == nil {
		return ""
	}
	parsed, err := ParseDate(d.Original)
	if err != nil || parsed.IsPhrase {
		return d.Original
	}
	datePart, tail := d.Original, ""
	if parsed.IsInterpreted {
		// The split parseInterpretedDate makes.
		if i := strings.IndexByte(datePart, '('); i >= 0 {
			datePart, tail = datePart[:i], datePart[i:]
		}
	}
	var b strings.Builder
	b.Grow(len(d.Original))
	for i := 0; i < len(datePart); i++ {
		c := datePart[i]
		if v == Version70 && c == '0' && startsField(datePart, i) {
			// Keep the last digit of an all-zero run: never strip to empty.
			for i+1 < len(datePart) && datePart[i] == '0' && isASCIIDigit(datePart[i+1]) {
				i++
			}
			c = datePart[i]
		}
		if 'a' <= c && c <= 'z' {
			c -= 'a' - 'A'
		}
		b.WriteByte(c)
	}
	b.WriteString(tail)
	return b.String()
}

// startsField reports whether byte i of s begins a whitespace-separated
// field, as strings.Fields splits s.
func startsField(s string, i int) bool {
	if i == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return unicode.IsSpace(r)
}

// isASCIIDigit reports whether c is a decimal digit.
func isASCIIDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

// PhraseSubstructure returns the GEDCOM 7.0 PHRASE that qualifies a DATE
// whose value is value and whose parsed form is d: Phrase when value does not
// itself carry it, "" otherwise. A 5.5/5.5.1 date phrase "(text)" is part of
// the value, so it returns "".
//
// value is the DATE payload as it is (or will be) written -- Event.Date,
// Attribute.Date or LDSOrdinance.Date -- not d.Original, so a Date built in
// code without Original is judged against the value that holds it. A 7.0
// DATE "(x)" with a PHRASE "x" reads as the value form; 7.0 does not permit a
// parenthesized date value, so only a malformed file can carry one.
func (d *Date) PhraseSubstructure(value string) string {
	if d == nil || d.Phrase == "" {
		return ""
	}
	if fromValue, err := ParseDate(value); err == nil && fromValue.Phrase == d.Phrase {
		return ""
	}
	return d.Phrase
}

// toJDN converts a Date to Julian Day Number.
// Returns error if date is too incomplete (year=0).
// For partial dates, uses day=1 and month=1 as defaults.
func (d *Date) toJDN() (int, error) {
	if d.Year == 0 {
		return 0, fmt.Errorf("cannot convert date to JDN: year is missing")
	}

	// Use defaults for partial dates
	day := d.Day
	if day == 0 {
		day = 1
	}
	month := d.Month
	if month == 0 {
		month = 1
	}

	// Gregorian and Julian dates count B.C. years astronomically
	year := d.Year
	if d.Calendar == CalendarGregorian || d.Calendar == CalendarJulian {
		year = AstronomicalYear(d.Year, d.IsBC)
	}
	return calendarToJDN(d.Calendar, year, month, day)
}

// calendarToJDN converts a day on cal to a Julian Day Number. year is
// astronomical for the Gregorian and Julian calendars (see AstronomicalYear)
// and as written for the others. Hebrew months use GEDCOM numbering.
func calendarToJDN(cal Calendar, year, month, day int) (int, error) {
	switch cal {
	case CalendarGregorian:
		return GregorianToJDN(year, month, day), nil
	case CalendarJulian:
		return JulianToJDN(year, month, day), nil
	case CalendarHebrew:
		return HebrewToJDN(year, month, day), nil
	case CalendarFrenchRepublican:
		return FrenchToJDN(year, month, day), nil
	default:
		return 0, fmt.Errorf("unsupported calendar: %s", cal)
	}
}

// ToGregorian converts the date to the Gregorian calendar.
// Returns a new Date with Calendar set to CalendarGregorian.
//
// For dates already in Gregorian calendar, returns a copy of self.
// For partial dates (missing day or month), converts available components.
// Returns error if year is 0 (date too incomplete to convert), or if a
// non-Gregorian date names a day or month its calendar does not have that
// year (@#DJULIAN@ 30 FEB 1700, @#DHEBREW@ 30 ADR 5785, and the month-only
// @#DHEBREW@ ADS 5785, which Validate also rejects); such a date is never
// rolled over into the following month. Until #720, the leap day 6 COMP of
// French Republican years III, VII and XI is accepted and converted with the
// Romme leap rule.
//
// Ranges and periods are converted as a unit: the EndDate is converted too,
// and a failure there fails the whole conversion rather than returning a
// range that silently lost its endpoint.
//
// All non-calendar fields (Original, Modifier, Phrase, IsPhrase,
// IsInterpreted, InterpretedFrom) are preserved from the source date.
//
// Original is the source text, not a rendering of the result: after
// conversion it no longer matches Year, Month, Day or DualYear.
//
// A dual date is converted from its New Style year, as Bounds reads it
// (@#DJULIAN@ 11 FEB 1731/32 is 11 FEB 1732 Julian, 22 FEB 1732 Gregorian),
// and DualYear is cleared: a proleptic Gregorian date has no Old Style year.
// When the New Style year is unknown, because the date does not say which
// side of 25 March it falls on (1731/32, MAR 1731/32), its DualYear is not
// the following year (1750/53), or it is not a Julian date
// (@#DHEBREW@ 1 TSH 5660/61), the result is converted from Year and DualYear
// is still cleared. Such a result covers only Year, not both years the
// source Bounds spans, and an invalid DualYear no longer fails Validate on
// it; validate the source to catch that. A Gregorian dual date is returned
// unchanged.
//
// A date, or range end, with an extension calendar, month or epoch (see
// HasExtension) is an error, even on the Gregorian calendar: the library
// cannot say what day it names.
func (d *Date) ToGregorian() (*Date, error) {
	result, err := d.toGregorianComponents()
	if err != nil {
		return nil, err
	}

	// A range or period is one value: its endpoint may carry its own calendar,
	// so it needs converting even when the start date is already Gregorian.
	if d.EndDate != nil {
		end, err := d.EndDate.ToGregorian()
		if err != nil {
			return nil, fmt.Errorf("cannot convert end date to Gregorian: %w", err)
		}
		result.EndDate = end
	}

	return result, nil
}

// toGregorianComponents converts the date's own calendar components, ignoring
// EndDate. ToGregorian handles the endpoint. It reads a dual date through
// inNewStyle itself, so callers need not.
func (d *Date) toGregorianComponents() (*Date, error) {
	if d.HasExtension() {
		return nil, d.errExtension("convert date to Gregorian")
	}
	// If already Gregorian, return a copy
	if d.Calendar == CalendarGregorian {
		result := *d
		return &result, nil
	}

	// Need at least a year to convert
	if d.Year == 0 {
		return nil, fmt.Errorf("cannot convert date to Gregorian: year is missing")
	}
	// A day the calendar does not have would roll over into the next month,
	// and so would a month-only date naming a month the year lacks (ADS 5785)
	if err := d.validateDay(); err != nil {
		return nil, fmt.Errorf("cannot convert date to Gregorian: %w", err)
	}

	// Convert to JDN first, reading a dual date in its New Style year
	jdn, err := d.inNewStyle().toJDN()
	if err != nil {
		return nil, err
	}

	// Convert JDN to Gregorian
	astroYear, month, day := JDNToGregorian(jdn)

	// Convert astronomical year back to GEDCOM format
	year, isBC := FromAstronomicalYear(astroYear)

	// Create new date with Gregorian calendar. Only the calendar-dependent
	// fields are recomputed and DualYear is dropped; everything else carries
	// over so the conversion stays lossless.
	result := &Date{
		Original:        d.Original, // Preserve original for lossless representation
		Year:            year,
		Calendar:        CalendarGregorian,
		IsBC:            isBC,
		Modifier:        d.Modifier,
		Phrase:          d.Phrase,
		IsPhrase:        d.IsPhrase,
		IsInterpreted:   d.IsInterpreted,
		InterpretedFrom: d.InterpretedFrom,
	}

	// For partial dates, preserve the precision level
	switch {
	case d.Month == 0:
		// Year-only: don't set month or day
		result.Month = 0
		result.Day = 0
	case d.Day == 0:
		// Month+Year: set month but not day
		result.Month = month
		result.Day = 0
	default:
		// Complete date: set both month and day
		result.Month = month
		result.Day = day
	}

	return result, nil
}

// IsAfter returns true if d is after other.
// Returns false if either date is nil or has an extension calendar, month or
// epoch (see HasExtension), which Compare does not place in time.
func (d *Date) IsAfter(other *Date) bool {
	if d == nil || other == nil || d.HasExtension() || other.HasExtension() {
		return false
	}
	return d.Compare(other) > 0
}

// IsBefore returns true if d is before other by Compare.
// Returns false if either date is nil or has an extension calendar, month or
// epoch (see HasExtension). It reads a partial date as its first day and
// ignores modifiers; see Bounds to test whether d is provably before other.
func (d *Date) IsBefore(other *Date) bool {
	if d == nil || other == nil || d.HasExtension() || other.HasExtension() {
		return false
	}
	return d.Compare(other) < 0
}

// IsEqual returns true if d is equal to other by Compare.
// Returns true if both dates are nil, false if only one is nil. Two dates
// that HasExtension reports are equal when their Original, calendar, year,
// month, day and epoch are; neither equals a date without an extension.
func (d *Date) IsEqual(other *Date) bool {
	if d == nil && other == nil {
		return true
	}
	if d == nil || other == nil {
		return false
	}
	return d.Compare(other) == 0
}

// YearsBetween calculates the number of years between two dates.
// For complete Gregorian dates, uses exact calculation via time.Time.
// For partial dates, non-Gregorian calendars, or dates ToTime rejects (such as
// a nonexistent day like 31 FEB), uses simple year subtraction.
// Dates in different calendars are both first converted to Gregorian through
// their Julian Day Number (see ToGregorian), so a Hebrew birth against a
// Gregorian death counts Gregorian years, exactly when both dates are complete.
// A year-only or month-only date is placed on the first day of its year or
// month, so Hebrew 5660 converts from 1 Tishrei 5660 and counts as Gregorian
// 1899, though most of that Hebrew year falls in 1900.
// Dates in the same calendar are counted in that calendar's years.
// Both paths count BCE years astronomically (see AstronomicalYear), so there is
// no year zero between 1 BCE and 1 CE.
// A dual date is first read in New Style, as Compare reads it, so
// "11 FEB 1731/32" counts from 1732; one whose New Style year is unknown
// counts from Year.
// Returns error if either date has no year (insufficient data), or if the
// dates are in different calendars and one cannot be converted to Gregorian;
// that error says which date failed. A date with an extension calendar,
// month or epoch (see HasExtension) is an error too, whatever the other's
// calendar.
// Always returns absolute value (no negative years).
func YearsBetween(d1, d2 *Date) (years int, exact bool, err error) {
	if err := yearsBetweenInputError(d1, d2); err != nil {
		return 0, false, err
	}
	d1, d2 = d1.inNewStyle(), d2.inNewStyle()

	// Dates in different calendars are counted on one scale: both in Gregorian,
	// converted through their Julian Day Number.
	if d1.Calendar != d2.Calendar {
		if d1, err = d1.toGregorianComponents(); err != nil {
			return 0, false, fmt.Errorf("first date: %w", err)
		}
		if d2, err = d2.toGregorianComponents(); err != nil {
			return 0, false, fmt.Errorf("second date: %w", err)
		}
	}

	// Try exact calculation for complete Gregorian dates
	t1, err1 := d1.ToTime()
	t2, err2 := d2.ToTime()
	if err1 == nil && err2 == nil {
		// Use time.Time for exact calculation
		// Calculate the difference in years, accounting for birthdays not yet reached
		var earlier, later time.Time
		if t1.Before(t2) {
			earlier = t1
			later = t2
		} else {
			earlier = t2
			later = t1
		}

		years = later.Year() - earlier.Year()
		// Adjust if birthday hasn't occurred yet this year
		if later.Month() < earlier.Month() ||
			(later.Month() == earlier.Month() && later.Day() < earlier.Day()) {
			years--
		}
		return years, true, nil
	}

	// Fall back to year subtraction for partial dates or non-Gregorian calendars
	yearDiff := AstronomicalYear(d1.Year, d1.IsBC) - AstronomicalYear(d2.Year, d2.IsBC)
	if yearDiff < 0 {
		yearDiff = -yearDiff
	}
	return yearDiff, false, nil
}

// yearsBetweenInputError is YearsBetween's error for dates it cannot count
// at all: a missing date or year, or an extension calendar, month or epoch.
func yearsBetweenInputError(d1, d2 *Date) error {
	if d1 == nil || d2 == nil || d1.Year == 0 || d2.Year == 0 {
		return fmt.Errorf("insufficient date information")
	}
	return extensionError(d1, d2, "count years")
}

// AgeAt returns the age, in completed years, of someone born on birth when
// event happened, as the range the two dates allow on Bounds semantics: a
// partial date spans its whole period, so a year-only birth of 1900 and a
// death in 1950 give youngest 49 and oldest 50. The age is exact when
// youngest equals oldest, as it is for two complete dates.
//
// Ages are counted in proleptic Gregorian years from the dates' Julian Day
// Numbers, whatever calendar either date is in; a birthday on 29 February is
// reached on 1 March in a common year. Like Bounds, AgeAt does not widen an
// ABT, CAL or EST date, so check Modifier when an approximate age matters.
//
// youngest is 0 when birth is AFT or FROM or event is BEF or TO, or when the
// event may fall before the birth; oldest is math.MaxInt when birth is BEF or
// TO or event is AFT or FROM. Ages are never negative.
//
// ok is false when either date has no Bounds, or the event is provably before
// the birth (its latest day is before birth's earliest). To tell the two
// apart, call Bounds on each date: if both succeed, the event is before the
// birth.
func AgeAt(birth, event *Date) (youngest, oldest int, ok bool) {
	birthEarliest, birthLatest, birthOK := birth.Bounds()
	eventEarliest, eventLatest, eventOK := event.Bounds()
	if !birthOK || !eventOK || eventLatest < birthEarliest {
		return 0, 0, false
	}

	oldest = math.MaxInt
	if birthEarliest != math.MinInt && eventLatest != math.MaxInt {
		oldest = completedYears(birthEarliest, eventLatest)
	}
	if birthLatest != math.MaxInt && eventEarliest != math.MinInt && eventEarliest >= birthLatest {
		youngest = completedYears(birthLatest, eventEarliest)
	}
	return youngest, oldest, true
}

// completedYears counts the Gregorian anniversaries of day from reached by day
// to, both Julian Day Numbers with from <= to.
func completedYears(from, to int) int {
	fromYear, fromMonth, fromDay := JDNToGregorian(from)
	toYear, toMonth, toDay := JDNToGregorian(to)
	years := toYear - fromYear
	if toMonth < fromMonth || (toMonth == fromMonth && toDay < fromDay) {
		years--
	}
	return years
}
