package gedcomgo

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/converter"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Whole-document version round trip (#1089): a 5.5.1 file converted to 7.0
// and back to 5.5.1 (and a 5.5 file to 7.0 and back to 5.5) keeps its typed
// model, except where a conversion report says it changed. Each existing
// round-trip test covers one feature; this one runs every fixture through
// both legs, so a structure one leg builds and the other cannot read back
// (#1041's class) shows up as a record the round trip changed.
//
// The unit is the record: a record whose typed model changed is explained when
// a Dropped, Normalized or Approximated note of either leg names it, since a
// note's path names the record but not the typed field it lands in. Finer than
// that, one more rule catches #1041's class directly: a structure the 7.0 ->
// 5.x leg drops must be one the source itself carried. The 5.x -> 7.0 leg keeps
// a structure the source has outside its own version's grammar when 7.0
// defines it, and the downgrade holds output to the target grammar, so that
// drop is intended; a structure the upgrade built from source content and the
// downgrade then drops is a round-trip loss.

// roundTripCase is a record, or a structure the downgrade dropped, that the
// round trip changed with nothing in the reports to explain it.
type roundTripCase struct {
	path   string // fixture
	record string // XRef, or "HEAD"
	detail string
}

var roundTripKnownDifferences = newAllowlist(
	knownDifference[roundTripCase]{
		reason: "an empty SOUR is no 5.x citation (the inline form needs its description): the upgrade " +
			"points it at @VOID@ and the downgrade, which has no null pointer, drops it as reported data loss",
		applies: func(c roundTripCase) bool { return strings.Contains(c.detail, `> SOUR "@VOID@"`) },
	},
	knownDifference[roundTripCase]{
		reason: "a 7.0 TRAN is not mapped back to FONE or ROMN on a downgrade, since its LANG names no " +
			"scheme (docs/guides/converter.md, Name variations); the upgrade made it from one, and the drop is reported",
		applies: func(c roundTripCase) bool { return strings.Contains(c.detail, "> TRAN ") },
	},
	knownDifference[roundTripCase]{
		reason: "#1096: the upgrade writes a 5.x media type 7.0 lacks as MEDI OTHER + PHRASE, and the " +
			"downgrade drops both (5.x has no OTHER), so the source's TYPE value is lost",
		applies: func(c roundTripCase) bool { return strings.Contains(c.detail, `> MEDI "OTHER"`) },
	},
)

// isXRef reports whether s has the shape of an XRef: text between two "@".
func isXRef(s string) bool {
	return len(s) > 2 && s[0] == '@' && s[len(s)-1] == '@'
}

// notedRecord returns the XRef of the record a note's path names ("Individual
// @I1@ > BIRT" names @I1@, "Pointer @X@" names @X@), or "" for the header and
// paths that name none. The record's label is one word, and its XRef the rest
// of the path's first segment, so a spaced or malformed XRef is kept whole.
func notedRecord(path string) string {
	first, _, _ := strings.Cut(path, " > ")
	if _, xref, ok := strings.Cut(first, " "); ok && strings.HasPrefix(xref, "@") {
		return xref
	}
	return ""
}

// explainedRecords returns the XRefs of the records the reports' Dropped,
// Normalized and Approximated notes name, with the header as "HEAD", and every
// XRef a note gives as its Original or Result, so a record a conversion made
// or renamed is named too.
func explainedRecords(reports ...*gedcom.ConversionReport) map[string]bool {
	named := map[string]bool{}
	for _, r := range reports {
		for _, notes := range [][]gedcom.ConversionNote{r.Dropped, r.Normalized, r.Approximated} {
			for _, n := range notes {
				if xref := notedRecord(n.Path); xref != "" {
					named[xref] = true
				} else if strings.HasPrefix(n.Path, "Header") {
					named["HEAD"] = true
				}
				for _, v := range strings.Fields(n.Original + " " + n.Result) {
					if isXRef(v) {
						named[v] = true
					}
				}
			}
		}
	}
	return named
}

// renamedXRefs returns the XRef renames a report's notes record: each note
// whose Original is the XRef its path names and whose Result differs.
func renamedXRefs(r *gedcom.ConversionReport) map[string]string {
	renamed := map[string]string{}
	for _, n := range r.Normalized {
		if n.Original != n.Result && n.Original == notedRecord(n.Path) {
			renamed[n.Original] = n.Result
		}
	}
	return renamed
}

// recordKeys keys each record by XRef and its occurrence of that XRef, so a
// document that repeats an XRef still pairs its records in order.
func recordKeys(doc *gedcom.Document) map[string]*gedcom.Record {
	keyed := map[string]*gedcom.Record{}
	seen := map[string]int{}
	for _, rec := range doc.Records {
		seen[rec.XRef]++
		keyed[fmt.Sprintf("%s#%d", rec.XRef, seen[rec.XRef])] = rec
	}
	return keyed
}

// carriedLine is how sourceLines keys a line: its tag and value, up to the
// "@" escaping and the letter case of an enumeration value, which the two
// legs rewrite ("RESN locked" goes up as "RESN LOCKED").
func carriedLine(tag, value string) string {
	return tag + " " + strings.ToUpper(strings.ReplaceAll(value, "@@", "@"))
}

// sourceLines returns every line of the document's header and records, each
// record's level-0 line included, as carriedLine keys them: the structures a
// source can be said to carry.
func sourceLines(doc *gedcom.Document) map[string]bool {
	lines := map[string]bool{}
	add := func(tags []*gedcom.Tag) {
		for _, tag := range tags {
			if tag != nil {
				lines[carriedLine(tag.Tag, tag.Value)] = true
			}
		}
	}
	add(doc.Header.Tags)
	for _, rec := range doc.Records {
		lines[carriedLine(string(rec.Type), rec.Value)] = true
		add(rec.Tags)
	}
	return lines
}

// headerFieldTransformations names, for each typed header field a conversion
// fills in or rewrites, the Transformation that reports it. A header field
// that changed is explained when either leg reports its transformation, or a
// note names the header.
var headerFieldTransformations = map[string]string{
	"Header.Encoding":        "ENCODING_UPDATED", // 7.0 is UTF-8 only
	"Header.Submitter":       "HEAD_SUBM_ADDED",  // 5.x requires HEAD.SUBM
	"Header.SourceSystem":    "HEAD_SOUR_ADDED",  // 5.x requires HEAD.SOUR
	"Header.DeclaredVersion": "VERSION_DOWNGRADE",
}

// transformed reports whether a report holds a Transformation of type typ.
func transformed(typ string, reports ...*gedcom.ConversionReport) bool {
	for _, r := range reports {
		for _, tr := range r.Transformations {
			if tr.Type == typ {
				return true
			}
		}
	}
	return false
}

// typedDiffs returns the paths at which two typed values differ, ignoring
// every raw Tags field and every LineNumber: those hold lines and positions a
// conversion rewrites. It is encoder's helper of the same name, repeated
// because test helpers do not cross packages.
func typedDiffs(a, b reflect.Value, path string) []string {
	if !a.IsValid() || !b.IsValid() {
		if a.IsValid() != b.IsValid() {
			return []string{path}
		}
		return nil
	}
	if a.Kind() != b.Kind() {
		return []string{path}
	}
	switch a.Kind() {
	case reflect.Pointer, reflect.Interface:
		if a.IsNil() || b.IsNil() {
			if a.IsNil() != b.IsNil() {
				return []string{path}
			}
			return nil
		}
		return typedDiffs(a.Elem(), b.Elem(), path)
	case reflect.Struct:
		var out []string
		for i := 0; i < a.NumField(); i++ {
			if name := a.Type().Field(i).Name; name != "Tags" && name != "LineNumber" {
				out = append(out, typedDiffs(a.Field(i), b.Field(i), path+"."+name)...)
			}
		}
		return out
	case reflect.Slice:
		if a.Len() != b.Len() {
			return []string{fmt.Sprintf("%s (len %d, want %d)", path, b.Len(), a.Len())}
		}
		var out []string
		for i := 0; i < a.Len(); i++ {
			out = append(out, typedDiffs(a.Index(i), b.Index(i), fmt.Sprintf("%s[%d]", path, i))...)
		}
		return out
	default:
		if !reflect.DeepEqual(a.Interface(), b.Interface()) {
			return []string{path}
		}
	}
	return nil
}

// TestVersionRoundTrip converts every 5.5 and 5.5.1 fixture to 7.0 and back,
// and fails on a typed change no report explains.
func TestVersionRoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping corpus walk in -short mode")
	}
	tripped := map[gedcom.Version]int{}
	for _, path := range gedcomFixtures(t) {
		data, err := os.ReadFile(path) // #nosec G304 -- paths come from the repo's own testdata
		if err != nil {
			t.Fatal(err)
		}
		doc, err := decoder.Decode(bytes.NewReader(data))
		if err != nil {
			continue // malformed fixtures exercise the decoder, not this
		}
		source := doc.Header.Version
		if source != gedcom.Version55 && source != gedcom.Version551 {
			continue
		}
		up, toV7, err := converter.Convert(doc, gedcom.Version70)
		if err != nil {
			t.Errorf("%s: Convert to 7.0: %v", path, err)
			continue
		}
		back, toSource, err := converter.Convert(up, source)
		if err != nil {
			t.Errorf("%s: Convert back to %s: %v", path, source, err)
			continue
		}
		tripped[source]++

		var unexplained []roundTripCase
		report := func(record, detail string) {
			unexplained = append(unexplained, roundTripCase{path, record, detail})
		}

		// The 7.0 leg's XRef renames stand: the downgrade has no reason to
		// undo them, and the reports name them.
		want := doc
		if renamed := renamedXRefs(toV7); len(renamed) > 0 {
			want = doc.Clone()
			gedcom.Apply(want, renamed)
		}

		explained := explainedRecords(toV7, toSource)
		if !explained["HEAD"] {
			for _, field := range typedDiffs(reflect.ValueOf(*want.Header), reflect.ValueOf(*back.Header), "Header") {
				if !transformed(headerFieldTransformations[field], toV7, toSource) {
					report("HEAD", field)
				}
			}
		}
		wantKeyed, got := recordKeys(want), recordKeys(back)
		for key, rec := range wantKeyed {
			if explained[rec.XRef] {
				continue
			}
			other, ok := got[key]
			switch {
			case !ok:
				report(rec.XRef, "missing after the round trip")
			default:
				if d := typedDiffs(reflect.ValueOf(rec.Entity), reflect.ValueOf(other.Entity), string(rec.Type)); len(d) > 0 {
					report(rec.XRef, strings.Join(d, ", "))
				}
			}
		}
		for key, rec := range got {
			added := rec.Type == gedcom.RecordTypeSubmitter && transformed("SUBM_RECORD_ADDED", toSource)
			if _, ok := wantKeyed[key]; !ok && !explained[rec.XRef] && !added {
				report(rec.XRef, "added by the round trip")
			}
		}

		carried := sourceLines(doc)
		for _, n := range toSource.Dropped {
			if n.Removed == nil || len(n.Removed.Lines) == 0 {
				continue
			}
			first := n.Removed.Lines[0]
			if !carried[carriedLine(first.Tag, first.Value)] {
				report(notedRecord(n.Path), fmt.Sprintf("the downgrade dropped %s %q, which the source did not carry (%s)", n.Path, first.Value, n.Reason))
			}
		}

		for _, c := range unexplained {
			if !roundTripKnownDifferences.excused(c) {
				t.Errorf("%s (%s -> 7.0 -> %s): %s: %s", c.path, source, source, c.record, c.detail)
			}
		}
	}
	for _, v := range []gedcom.Version{gedcom.Version55, gedcom.Version551} {
		if tripped[v] == 0 {
			t.Errorf("no %s fixture made the round trip", v)
		}
	}
	t.Logf("round-tripped %d 5.5 and %d 5.5.1 fixtures", tripped[gedcom.Version55], tripped[gedcom.Version551])
	roundTripKnownDifferences.checkStale(t)
}
