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
// the path its TYPE belongs. A record with no Tags is written from its
// entity, so its typed events and attributes are read instead.
func reportMissingTypes(doc *gedcom.Document, report *gedcom.ConversionReport) {
	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		required := typeRequired70[record.Type]
		if len(record.Tags) == 0 {
			for _, tag := range entityMissingTypes(record.Entity, required) {
				reportMissingType(record, tag, report)
			}
			continue
		}
		for i, tag := range record.Tags {
			if tag == nil || tag.Level != 1 || !required[tag.Tag] || hasDirectChild(record.Tags, i, "TYPE") {
				continue
			}
			reportMissingType(record, tag.Tag, report)
		}
	}
}

func reportMissingType(record *gedcom.Record, tag string, report *gedcom.ConversionReport) {
	report.AddPreserved(gedcom.ConversionNote{
		Path:   BuildNestedPath(string(record.Type), record.XRef, tag, "TYPE"),
		Reason: "GEDCOM 7.0 requires a TYPE under " + tag + " and the source has none to give; kept without one and not valid 7.0",
	})
}

// entityMissingTypes lists, in order, the tags of a record entity's typed
// events and attributes that required names and that have no TYPE.
func entityMissingTypes(entity interface{}, required map[string]bool) []string {
	var events []*gedcom.Event
	var attributes []*gedcom.Attribute
	switch e := entity.(type) {
	case *gedcom.Individual:
		if e != nil {
			events, attributes = e.Events, e.Attributes
		}
	case *gedcom.Family:
		if e != nil {
			events, attributes = e.Events, e.Attributes
		}
	}
	var tags []string
	for _, event := range events {
		if event != nil && required[string(event.Type)] && event.EventTypeDetail == "" {
			tags = append(tags, string(event.Type))
		}
	}
	for _, attr := range attributes {
		if attr != nil && required[string(attr.Type)] && attr.TypeDetail == "" {
			tags = append(tags, string(attr.Type))
		}
	}
	return tags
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
