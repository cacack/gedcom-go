package converter

import (
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// stripTimeZones removes the trailing "Z" (UTC) that GEDCOM 7.0 allows on a
// TIME, and 5.5/5.5.1 does not, from every TIME left in the header's and
// each record's Tags on a 7.0 downgrade (#1044): 15:43:20.48Z becomes
// 15:43:20.48. 5.x says nothing of the time's zone, so each is an
// Approximated note. It runs after dropForeignStructures, so a TIME that pass
// removes (one beneath an event DATE) is not reported twice. A header with no
// Tags has its typed Time rewritten instead; a record with no Tags is written
// from its entity and is left alone, as transformEnumerations leaves it.
func stripTimeZones(doc *gedcom.Document, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	reason := "GEDCOM " + targetVersion.String() + " has no UTC marker on a TIME; the time is kept without it"
	if doc.Header != nil {
		if len(doc.Header.Tags) == 0 {
			if t, ok := withoutTimeZone(doc.Header.Time); ok {
				report.AddApproximated(gedcom.ConversionNote{Path: "Header > DATE > TIME", Original: doc.Header.Time, Result: t, Reason: reason})
				doc.Header.Time = t
			}
		}
		stripTagTimeZones(doc.Header.Tags, "HEAD", "", report, reason)
	}
	for _, record := range doc.Records {
		if record != nil {
			stripTagTimeZones(record.Tags, string(record.Type), record.XRef, report, reason)
		}
	}
}

// stripTagTimeZones rewrites each TIME in tags, reporting it at its path in
// the record (or header) recordType xref.
func stripTagTimeZones(tags []*gedcom.Tag, recordType, xref string, report *gedcom.ConversionReport, reason string) {
	var trail tagTrail
	for _, tag := range tags {
		trail.add(tag)
		if tag == nil || tag.Tag != "TIME" {
			continue
		}
		if t, ok := withoutTimeZone(tag.Value); ok {
			report.AddApproximated(gedcom.ConversionNote{
				Path:     BuildNestedPath(recordType, xref, trail.path(tag)...),
				Original: tag.Value,
				Result:   t,
				Reason:   reason,
			})
			tag.Value = t
		}
	}
}

// withoutTimeZone returns value without its trailing "Z", and whether it had
// one.
func withoutTimeZone(value string) (string, bool) {
	trimmed := strings.TrimSpace(value)
	if !strings.HasSuffix(trimmed, "Z") {
		return value, false
	}
	return strings.TrimSpace(strings.TrimSuffix(trimmed, "Z")), true
}
