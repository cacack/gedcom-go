package converter

import "github.com/cacack/gedcom-go/v3/gedcom"

// reportMissingRequired reports, on an upgrade to target, each structure 5.5
// leaves optional that 5.5.1 and 7.0 require (#1091): a REPO record's NAME,
// an OBJE record's FILE (a 5.5 record embeds a BLOB instead, which neither
// defines) and the DATE beneath an LDS ordinance's STAT. Nothing in the
// source says what it would be, so the structure is kept without it, not
// valid in target, and is a Preserved note at the path the missing structure
// belongs (Repository @R1@ > NAME), as reportMissingTypes does for a TYPE. A
// record with no Tags is written from its entity, so its typed fields are
// read instead.
func reportMissingRequired(doc *gedcom.Document, report *gedcom.ConversionReport, target gedcom.Version) {
	add := func(record *gedcom.Record, path ...string) {
		report.AddPreserved(gedcom.ConversionNote{
			Path: BuildNestedPath(string(record.Type), record.XRef, path...),
			Reason: "GEDCOM " + target.String() + " requires " + path[len(path)-1] + " here and the source has none to give; " +
				"kept without one and not valid " + target.String(),
		})
	}
	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		if len(record.Tags) == 0 {
			for _, path := range entityMissingRequired(record) {
				add(record, path...)
			}
			continue
		}
		switch record.Type {
		case gedcom.RecordTypeRepository:
			if !hasLevel1(record.Tags, "NAME") {
				add(record, "NAME")
			}
		case gedcom.RecordTypeMedia:
			if !hasLevel1(record.Tags, "FILE") {
				add(record, "FILE")
			}
		}
		for i, tag := range record.Tags {
			if tag == nil || tag.Level != 2 || tag.Tag != "STAT" {
				continue
			}
			ordinance := ordinanceAbove(record.Tags, i)
			if ordinanceTags[ordinance] && !hasDirectChild(record.Tags, i, "DATE") {
				add(record, ordinance, "STAT", "DATE")
			}
		}
	}
}

// entityMissingRequired lists, in order, the paths of the structures
// reportMissingRequired reports that a record entity lacks.
func entityMissingRequired(record *gedcom.Record) [][]string {
	var paths [][]string
	switch e := record.Entity.(type) {
	case *gedcom.Repository:
		if e != nil && e.Name == "" {
			paths = append(paths, []string{"NAME"})
		}
	case *gedcom.MediaObject:
		if e != nil && len(e.Files) == 0 {
			paths = append(paths, []string{"FILE"})
		}
	}
	_, _, ordinances := entityFacts(record.Entity)
	for _, o := range ordinances {
		if o != nil && o.Status != "" && o.StatusDate == "" {
			paths = append(paths, []string{string(o.Type), "STAT", "DATE"})
		}
	}
	return paths
}

// hasLevel1 reports whether tags has a level-1 tag named tag.
func hasLevel1(tags []*gedcom.Tag, tag string) bool {
	for _, t := range tags {
		if t != nil && t.Level == 1 && t.Tag == tag {
			return true
		}
	}
	return false
}

// ordinanceAbove returns the tag of the level-1 line tags[i] (a level-2 line)
// is beneath, or "" when there is none.
func ordinanceAbove(tags []*gedcom.Tag, i int) string {
	for j := i - 1; j >= 0; j-- {
		if tags[j] != nil && tags[j].Level == 1 {
			return tags[j].Tag
		}
	}
	return ""
}
