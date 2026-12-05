package converter

import "github.com/cacack/gedcom-go/v3/gedcom"

// typeRequired70 lists, by record type, the level-1 structures GEDCOM 7.0
// requires a TYPE beneath (INDI-EVEN, INDI-FACT, IDNO, FAM-EVEN and
// FAM-FACT) and 5.x does not.
var typeRequired70 = map[gedcom.RecordType]map[string]bool{
	gedcom.RecordTypeIndividual: {"EVEN": true, "FACT": true, "IDNO": true},
	gedcom.RecordTypeFamily:     {"EVEN": true, "FACT": true},
}

// reportMissingTypes reports, on an upgrade to 7.0, each EVEN, FACT or IDNO
// with no TYPE (#1093). 7.0 requires one; 5.5.1 asks for one under FACT and
// IDNO in prose only, and nothing in the source says what it would be, so the
// structure is kept as written, not valid 7.0, and is a Preserved note at
// the path its TYPE belongs.
func reportMissingTypes(doc *gedcom.Document, report *gedcom.ConversionReport) {
	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		required := typeRequired70[record.Type]
		for i, tag := range record.Tags {
			if tag == nil || tag.Level != 1 || !required[tag.Tag] || hasDirectChild(record.Tags, i, "TYPE") {
				continue
			}
			report.AddPreserved(gedcom.ConversionNote{
				Path:   BuildNestedPath(string(record.Type), record.XRef, tag.Tag, "TYPE"),
				Reason: "GEDCOM 7.0 requires a TYPE under " + tag.Tag + " and the source has none to give; kept without one and not valid 7.0",
			})
		}
	}
}

// hasDirectChild reports whether tags[i] has a direct subordinate named tag.
func hasDirectChild(tags []*gedcom.Tag, i int, tag string) bool {
	for _, t := range tags[i+1:] {
		if t == nil {
			continue
		}
		if t.Level <= tags[i].Level {
			return false
		}
		if t.Level == tags[i].Level+1 && t.Tag == tag {
			return true
		}
	}
	return false
}
