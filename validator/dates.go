// dates.go reports dates that do not exist on their calendar, such as
// 31 FEB 1900, ranges that end before they start, and values that are not
// GEDCOM dates at all, such as FOO BAR, as CodeInvalidDate. In a GEDCOM 7.0
// document it also reports a date that parses but is not in its written
// form: CodeDateCase for one not in capitals (abt 1923) and
// CodeDateLeadingZero for a day or year with a leading zero (07 JUN 1882),
// and CodeDateV5Form for a date holding a form 7.0 removed (44 BC).
//
// The decoder parses an impossible date without complaint -- its grammar is
// valid -- so gedcom.Date.Validate, which checks the day against the month and
// year, is the only thing that catches it. This check runs Validate on every
// DATE in the document, including the end date of a range or period, and
// reports every DATE that gedcom.ParseDate rejects.

package validator

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// validateDates reports every date in doc that gedcom.Date.Validate rejects,
// as a CodeInvalidDate warning, on every calendar Validate checks: Gregorian,
// Julian, Hebrew and French Republican. Dates Validate skips by design --
// partial dates such as "FEB 1900" or "ABT 1900" -- are not reported, nor a
// leap day on a dual-dated (Old Style) endpoint such as "29 FEB 1723/24".
// A non-empty value gedcom.ParseDate rejects, such as "FOO BAR", is reported
// as a CodeInvalidDate warning too, including a date the decoder read from
// English (spec-interpretation policy SI-001); the decoder also reports it,
// as a diagnostic. An empty or all-space value, which 7.0 permits beside a
// PHRASE, is not reported, nor, outside a 7.0 document, a date in the
// @#DROMAN@ or @#DUNKNOWN@ calendar, valid 5.5/5.5.1 the library does not
// interpret (gedcom.ErrUninterpretedCalendar).
//
// In a GEDCOM 7.0 document (by grammarVersion), a date that parses and is
// not reported as CodeInvalidDate is compared with gedcom.Date.WrittenForm:
// one whose letters are not in capitals is reported as a CodeDateCase
// warning, and one whose day or year has a leading zero as a
// CodeDateLeadingZero info, each with Details["written"] holding the written
// form. Neither is reported in a 5.5, 5.5.1 or unknown-version document:
// 5.5.1 is silent on case (SI-003) and fixes its YEAR at 3-4 digits. Such a
// 7.0 date is also reported as a CodeDateV5Form warning when it holds a
// 5.5/5.5.1 form 7.0 removed (SI-002, SI-015), with Details["v7"] holding
// its 7.0 form where one exists; again 5.5, 5.5.1 and unknown-version
// documents are not checked.
//
// Raw tags are walked where a record has them, so every DATE is checked --
// events, attributes, LDS ordinances, citations, CHAN -- and the issue
// carries the DATE line. Details["tag"] is the tag holding the date (e.g.
// "BIRT") and Details["path"] the tag path below the record (e.g.
// "BIRT.SOUR.DATA.DATE"). A record with no Tags, built in code, is checked
// through its typed entity's event, attribute and LDS ordinance ParsedDates
// instead, mirroring how the encoder writes such a record from the entity;
// those issues carry LineNumber 0 and a path of just "<TYPE>.DATE". A nil
// ParsedDate is read from the Date string, which is what the encoder writes.
// Raw tags are authoritative where present, as the encoder writes them
// verbatim. The header is checked the same way, with an empty RecordXRef.
//
// A DATE in an extension record (an underscore-prefixed record type such as
// RootsMagic's _EVDEF) or below an extension structure (an
// underscore-prefixed tag on its path) is not checked: its extension defines
// its payload, which need not be a GEDCOM date, as the grammar check skips
// extension subtrees too.
func validateDates(doc *gedcom.Document) []Issue {
	var issues []Issue
	var version gedcom.Version
	if doc.Header != nil {
		version = grammarVersion(doc.Header)
		if len(doc.Header.Tags) > 0 {
			issues = appendRawDateIssues(issues, version, "", "HEAD", doc.Header.Tags)
		} else {
			issues = appendDateValueIssue(issues, version, "", "HEAD", "DATE", true, nil, doc.Header.Date, 0)
		}
	}
	for _, record := range doc.Records {
		issues = appendRecordDateIssues(issues, version, record)
	}
	return issues
}

// appendRecordDateIssues checks every DATE in one record, as validateDates
// does, under the document's version; a nil record is skipped. The
// StreamingValidator calls it per record, with StreamingOptions.Version.
func appendRecordDateIssues(issues []Issue, version gedcom.Version, record *gedcom.Record) []Issue {
	if record == nil || isExtensionTag(string(record.Type)) {
		return issues
	}
	if len(record.Tags) > 0 {
		return appendRawDateIssues(issues, version, record.XRef, string(record.Type), record.Tags)
	}
	return appendTypedDateIssues(issues, version, record)
}

// appendRawDateIssues checks every DATE tag in tags, tracking the path of
// enclosing tags so the issue can name the tag that holds the date. holder
// is the tag reported for a level-1 DATE: the record type, or HEAD. A DATE
// with an extension tag on its path is skipped.
func appendRawDateIssues(issues []Issue, version gedcom.Version, recordXRef, holder string, tags []*gedcom.Tag) []Issue {
	var path []string
	for _, tag := range tags {
		if tag == nil || tag.Level < 1 {
			continue
		}
		if len(path) >= tag.Level {
			path = path[:tag.Level-1]
		}
		path = append(path, tag.Tag)
		if tag.Tag != "DATE" || slices.ContainsFunc(path, isExtensionTag) {
			continue
		}
		tagHolder := holder
		if len(path) >= 2 {
			tagHolder = path[len(path)-2]
		}
		exact := isExactDateSlot(holder == "HEAD", path)
		issues = appendDateValueIssue(issues, version, recordXRef, tagHolder, strings.Join(path, "."), exact, nil, tag.Value, tag.LineNumber)
	}
	return issues
}

// appendTypedDateIssues checks the ParsedDates of an individual's or
// family's events, attributes and LDS ordinances, skipping one whose type is
// an extension tag, as appendRawDateIssues skips its subtree. A negative
// event is still checked: it is written as a standard NO structure whose
// payload names the type, so its DATE is not below an extension tag.
func appendTypedDateIssues(issues []Issue, version gedcom.Version, record *gedcom.Record) []Issue {
	var events []*gedcom.Event
	var attributes []*gedcom.Attribute
	var ordinances []*gedcom.LDSOrdinance
	if ind, ok := record.GetIndividual(); ok {
		events, attributes, ordinances = ind.Events, ind.Attributes, ind.LDSOrdinances
	} else if fam, ok := record.GetFamily(); ok {
		events, attributes, ordinances = fam.Events, fam.Attributes, fam.LDSOrdinances
	}
	for _, e := range events {
		if e != nil && (e.IsNegative || !isExtensionTag(string(e.Type))) {
			issues = appendDateValueIssue(issues, version, record.XRef, string(e.Type), string(e.Type)+".DATE", false, e.ParsedDate, e.Date, 0)
		}
	}
	for _, a := range attributes {
		if a != nil && !isExtensionTag(string(a.Type)) {
			issues = appendDateValueIssue(issues, version, record.XRef, string(a.Type), string(a.Type)+".DATE", false, a.ParsedDate, a.Date, 0)
		}
	}
	for _, o := range ordinances {
		if o != nil && !isExtensionTag(string(o.Type)) {
			issues = appendDateValueIssue(issues, version, record.XRef, string(o.Type), string(o.Type)+".DATE", false, o.ParsedDate, o.Date, 0)
		}
	}
	return issues
}

// appendDateValueIssue appends a CodeInvalidDate issue when date fails
// dateError. A nil date is parsed from value: an empty or all-space value is
// skipped, and one gedcom.ParseDate rejects is reported as not a date. A
// date with neither finding has value checked against its written form
// (appendWrittenFormIssues) and for 5.5-only forms (appendV5FormIssue);
// exact reports whether path is a DateExact slot (isExactDateSlot).
func appendDateValueIssue(issues []Issue, version gedcom.Version, recordXRef, holder, path string, exact bool, date *gedcom.Date, value string, line int) []Issue {
	var message string
	if date == nil {
		if strings.TrimSpace(value) == "" {
			return issues
		}
		parsed, err := gedcom.ParseDate(value)
		if errors.Is(err, gedcom.ErrUninterpretedCalendar) && version != gedcom.Version70 {
			return issues
		}
		if err != nil {
			message = fmt.Sprintf("%s date %q is not a GEDCOM date: %v", holder, value, err)
		}
		date = parsed
	}
	if date != nil {
		err := dateError(date)
		if err == nil {
			issues = appendWrittenFormIssues(issues, version, recordXRef, holder, path, value, line)
			return appendV5FormIssue(issues, version, recordXRef, holder, path, exact, value, line)
		}
		if date.Original != "" {
			value = date.Original
		}
		message = fmt.Sprintf("%s date %q does not exist: %v", holder, value, err)
	}
	return append(issues, NewIssue(SeverityWarning, CodeInvalidDate, message, recordXRef).
		WithLineNumber(line).
		WithDetail("tag", holder).
		WithDetail("path", path).
		WithDetail("value", value))
}

// appendWrittenFormIssues reports value, a DATE value that parsed and exists,
// when it is not in its GEDCOM 7.0 written form: CodeDateCase when its
// letters differ from the written form's (WrittenForm changes only their
// case), and CodeDateLeadingZero when the written form is shorter (only a
// stripped leading zero shortens it). value is the value as it is or will be
// written -- a DATE tag's value, or the typed entity's Date string the
// encoder writes -- so it is spelled from value, not from a ParsedDate's
// Original. Nothing is reported for a version other than 7.0, nor for a
// value ParseDate rejects, which WrittenForm returns unchanged.
func appendWrittenFormIssues(issues []Issue, version gedcom.Version, recordXRef, holder, path, value string, line int) []Issue {
	if version != gedcom.Version70 {
		return issues
	}
	written := (&gedcom.Date{Original: value}).WrittenForm(gedcom.Version70)
	report := func(severity Severity, code, message string) {
		issues = append(issues, NewIssue(severity, code, message, recordXRef).
			WithLineNumber(line).
			WithDetail("tag", holder).
			WithDetail("path", path).
			WithDetail("value", value).
			WithDetail("written", written))
	}
	if asciiLetters(value) != asciiLetters(written) {
		report(SeverityWarning, CodeDateCase,
			fmt.Sprintf("%s date %q is not in capitals as GEDCOM 7.0 writes it: %q", holder, value, written))
	}
	if len(written) < len(value) {
		report(SeverityInfo, CodeDateLeadingZero,
			fmt.Sprintf("%s date %q has a leading zero GEDCOM 7.0 omits: %q", holder, value, written))
	}
	return issues
}

// isExactDateSlot reports whether the DATE at path, its tags below the
// record (or the header, when header is true), is one GEDCOM 7.0 types as
// DateExact: HEAD.DATE, HEAD.SOUR.DATA.DATE, or the DATE of a CHAN or CREA.
// DateExact is a Gregorian day, month and year, with no calendar, epoch,
// modifier or PHRASE.
func isExactDateSlot(header bool, path []string) bool {
	joined := strings.Join(path, ".")
	if header && (joined == "DATE" || joined == "SOUR.DATA.DATE") {
		return true
	}
	n := len(path)
	return n >= 2 && (path[n-2] == "CHAN" || path[n-2] == "CREA")
}

// v7CalendarKeywords rewrites each standard 5.5/5.5.1 calendar escape, in
// capitals, as its GEDCOM 7.0 keyword and a space, as ParseDate reads an
// escape written against its date. They are the only escapes
// gedcom.ParseDate reads.
var v7CalendarKeywords = strings.NewReplacer(
	"@#DGREGORIAN@", "GREGORIAN ",
	"@#DJULIAN@", "JULIAN ",
	"@#DHEBREW@", "HEBREW ",
	"@#DFRENCH R@", "FRENCH_R ",
)

// isV7CalendarKeyword reports whether word is a standard 7.0 calendar keyword.
func isV7CalendarKeyword(word string) bool {
	switch word {
	case "GREGORIAN", "JULIAN", "HEBREW", "FRENCH_R":
		return true
	}
	return false
}

// isDateModifier reports whether word, in capitals, is a date modifier or
// range keyword, which a 7.0 calendar keyword follows.
func isDateModifier(word string) bool {
	switch word {
	case "ABT", "CAL", "EST", "BEF", "AFT", "BET", "AND", "FROM", "TO", "INT":
		return true
	}
	return false
}

// appendV5FormIssue reports value, a DATE value that parsed and exists, as
// one CodeDateV5Form warning when it holds a 5.5/5.5.1 form GEDCOM 7.0
// removed (v5DateForms), naming each form. As in appendWrittenFormIssues,
// value is judged, not a ParsedDate, and only a 7.0 document is checked. In
// an exact slot (isExactDateSlot) no 7.0 form is given: 7.0 takes only an
// exact Gregorian date there.
func appendV5FormIssue(issues []Issue, version gedcom.Version, recordXRef, holder, path string, exact bool, value string, line int) []Issue {
	if version != gedcom.Version70 {
		return issues
	}
	date, err := gedcom.ParseDate(value)
	if err != nil {
		return issues
	}
	forms, v7, phrase, hasV7 := v5DateForms(date)
	if len(forms) == 0 {
		return issues
	}
	hasV7 = hasV7 && !exact
	message := fmt.Sprintf("%s date %q uses a form GEDCOM 7.0 removed (%s); ", holder, value, strings.Join(forms, ", "))
	switch {
	case exact:
		message += "7.0 takes only an exact Gregorian date here"
	case !hasV7:
		message += "7.0 has no form for it"
	case v7 == "":
		message += fmt.Sprintf("7.0 writes an empty DATE with PHRASE %q", phrase)
	case phrase != "":
		message += fmt.Sprintf("7.0 writes %q with PHRASE %q", v7, phrase)
	default:
		message += fmt.Sprintf("7.0 writes %q", v7)
	}
	issue := NewIssue(SeverityWarning, CodeDateV5Form, message, recordXRef).
		WithLineNumber(line).
		WithDetail("tag", holder).
		WithDetail("path", path).
		WithDetail("value", value).
		WithDetail("forms", strings.Join(forms, ", "))
	if hasV7 {
		issue = issue.WithDetail("v7", v7)
		if phrase != "" {
			issue = issue.WithDetail("phrase", phrase)
		}
	}
	return append(issues, issue)
}

// v5DateForms returns the 5.5/5.5.1 forms GEDCOM 7.0 removed that date, a
// parsed DATE value, holds, and its 7.0 form: the DATE value v7 with the
// PHRASE beside it ("" for none), where hasV7 reports one exists. The
// phrase forms come from date's fields (IsPhrase, IsInterpreted); a Date
// does not record whether its calendar was an escape or a keyword, nor how
// its epoch was spelled, so those, and the dual year, are read from its
// written form outside any phrase. v7 is built from that written form, so
// it is in capitals and without leading zeros as well.
func v5DateForms(date *gedcom.Date) (forms []string, v7, phrase string, hasV7 bool) {
	datePart := date.WrittenForm(gedcom.Version70)
	switch {
	case date.IsPhrase:
		forms, phrase, datePart = append(forms, "date phrase"), date.Phrase, ""
	case date.IsInterpreted:
		forms, phrase = append(forms, "INT date"), date.InterpretedFrom
		datePart, _, _ = strings.Cut(datePart, "(")
	}
	// Only a dual year writes a slash in a date that parses.
	hasV7 = !strings.Contains(datePart, "/")
	if !hasV7 {
		forms = append(forms, "dual year")
	}
	if strings.Contains(datePart, "@#D") {
		forms = append(forms, "calendar escape")
		datePart = v7CalendarKeywords.Replace(datePart)
	}
	words := v7Words(strings.Fields(datePart))
	if date.IsInterpreted && len(words) > 0 && words[0] == "INT" {
		words = words[1:]
	}
	epoch := false
	for i, word := range words {
		// Under an extension calendar ParseDate takes only BCE or a tag, so
		// every other spelling is the standard epoch.
		if word == "BC" || word == "B.C." || word == "B.C.E." {
			words[i], epoch = "BCE", true
		}
	}
	if epoch {
		forms = append(forms, "B.C. epoch")
	}
	return forms, strings.Join(words, " "), phrase, hasV7
}

// v7Words returns words, a date value with its calendar escapes rewritten as
// keywords, with a calendar keyword written ahead of the modifier moved
// after it, and after an AND or TO with no calendar of its own: ParseDate
// reads such a calendar ("@#DJULIAN@ BET 1700 AND 1750") as that of both
// dates, and 7.0 gives each date its own.
func v7Words(words []string) []string {
	if len(words) < 2 || !isV7CalendarKeyword(words[0]) || !isDateModifier(words[1]) {
		return words
	}
	calendar, words := words[0], words[1:]
	out := make([]string, 0, len(words)+2)
	for i, word := range words {
		out = append(out, word)
		next := ""
		if i+1 < len(words) {
			next = words[i+1]
		}
		if (i == 0 || word == "AND" || word == "TO") && isDateModifier(word) && !isV7CalendarKeyword(next) {
			out = append(out, calendar)
		}
	}
	return out
}

// asciiLetters returns the ASCII letters of s, in order.
func asciiLetters(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if c := s[i]; ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// dateError is gedcom.Date.Validate, except that a dual-dated endpoint such
// as 29 FEB 1699/00 is checked only against the longest its month can be. A
// dual year is Old Style: its January to March fall in the second year, on the
// Julian calendar, so Validate's Gregorian check in that year would reject
// real Julian leap days (1700 is a Julian leap year, not a Gregorian one). A
// day no year allows, such as 30 FEB 1723/24, is
// still reported, as is a dual year that is not the following year. A range
// or period that ends before it starts is reported as Validate reports it.
func dateError(date *gedcom.Date) error {
	start := *date
	start.EndDate = nil
	if err := endpointError(&start); err != nil {
		return err
	}
	end := date.EndDate
	if end == nil {
		return nil
	}
	if err := endpointError(end); err != nil {
		return fmt.Errorf("invalid end date: %w", err)
	}
	// Validate's remaining check is the order. It is not called on the whole
	// range, which would recheck a dual-dated endpoint's day strictly, so the
	// endpoints are bounded alone, as Validate bounds them.
	endOnly := *end
	start.Modifier, endOnly.Modifier, endOnly.EndDate = gedcom.ModifierNone, gedcom.ModifierNone, nil
	startEarliest, _, startOK := start.Bounds()
	_, endLatest, endOK := endOnly.Bounds()
	if !startOK || !endOK || startEarliest <= endLatest {
		return nil
	}
	if date.Original != "" {
		return fmt.Errorf("invalid date range %q: the end date is before the start date", date.Original)
	}
	return fmt.Errorf("invalid date range: the end date is before the start date")
}

// maxDaysInMonth is the longest each month (1-12) can be in any year.
var maxDaysInMonth = [13]int{0, 31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// endpointError checks one date with no EndDate. A Gregorian dual-dated date
// has its dual year checked by Validate and its day checked against
// maxDaysInMonth; any other date goes to Validate, which skips partial dates
// (but not a month the year lacks, such as @#DHEBREW@ ADS 5785) and checks a
// dual Julian date's day in its New Style year.
func endpointError(d *gedcom.Date) error {
	if d.DualYear == 0 || d.Calendar != gedcom.CalendarGregorian {
		return d.Validate()
	}
	yearOnly := *d
	// Clearing Day makes a partial date, whose day Validate does not check
	// (a documented contract), so only the dual year is checked here.
	yearOnly.Day = 0
	if err := yearOnly.Validate(); err != nil {
		return err
	}
	if d.Month < 1 || d.Month > 12 || d.Day == 0 {
		return nil
	}
	if longest := maxDaysInMonth[d.Month]; d.Day > longest {
		return fmt.Errorf("invalid date: %s has at most %d days, got day %d", time.Month(d.Month), longest, d.Day)
	}
	return nil
}
