package decoder

import (
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestMaxValuesStopsChildLoops runs every child-tag parser with a collector
// already over its limit. Each must stop at its first child instead of
// building from it.
func TestMaxValuesStopsChildLoops(t *testing.T) {
	over := func() *diagnosticCollector {
		return &diagnosticCollector{discard: true, maxValues: 1, values: 2, over: true}
	}
	// A parent at level 1 followed by one child at level 2.
	sub := func(parent, child string) []*gedcom.Tag {
		return []*gedcom.Tag{
			{Level: 1, Tag: parent, Value: "v"},
			{Level: 2, Tag: child, Value: "c"},
		}
	}
	// A record whose first child is at level 1.
	rec := func(child string) *gedcom.Record {
		return &gedcom.Record{Type: gedcom.RecordTypeNote, Tags: []*gedcom.Tag{{Level: 1, Tag: child, Value: "c"}}}
	}

	calls := map[string]func(c *diagnosticCollector){
		"NameTransliteration": func(c *diagnosticCollector) { parseNameTransliteration(sub("TRAN", "GIVN"), 0, c) },
		"NameVariation":       func(c *diagnosticCollector) { parseNameVariation(sub("FONE", "GIVN"), 0, c) },
		"Association":         func(c *diagnosticCollector) { parseAssociation(sub("ASSO", "RELA"), 0, c) },
		"ExternalID":          func(c *diagnosticCollector) { parseExternalID(sub("EXID", "TYPE"), 0, c) },
		"SourceCitationEvent": func(c *diagnosticCollector) { parseSourceCitationEvent(sub("EVEN", "ROLE"), 0, c) },
		"SourceCitationData":  func(c *diagnosticCollector) { parseSourceCitationData(sub("DATA", "DATE"), 0, 1, c) },
		"EventAddress":        func(c *diagnosticCollector) { parseEventAddress(sub("ADDR", "CITY"), 0, 1, c) },
		"PlaceDetail":         func(c *diagnosticCollector) { parsePlaceDetail(sub("PLAC", "MAP"), 0, 1, c) },
		"Coordinates":         func(c *diagnosticCollector) { parseCoordinates(sub("MAP", "LATI"), 0, 1, c) },
		"TextQualifiers":      func(c *diagnosticCollector) { parseTextQualifiers(sub("TEXT", "MIME"), 0, c) },
		"SourceData":          func(c *diagnosticCollector) { parseSourceData(sub("DATA", "AGNC"), 0, c) },
		"SourceDataEvent":     func(c *diagnosticCollector) { parseSourceDataEvent(sub("EVEN", "DATE"), 0, c) },
		"SourceRepoLink":      func(c *diagnosticCollector) { parseSourceRepositoryLink(sub("REPO", "CALN"), 0, c) },
		"ChangeDate":          func(c *diagnosticCollector) { parseChangeDate(sub("CHAN", "DATE"), 0, c) },
		"SharedNoteTran":      func(c *diagnosticCollector) { parseSharedNoteTranslation(sub("TRAN", "MIME"), 0, c) },
		"MediaFile":           func(c *diagnosticCollector) { parseMediaFile(sub("FILE", "FORM"), 0, 1, c) },
		"MediaTranslation":    func(c *diagnosticCollector) { parseMediaTranslation(sub("TRAN", "FORM"), 0, 1, c) },
		"MediaLink":           func(c *diagnosticCollector) { parseMediaLink(sub("OBJE", "TITL"), 0, 1, c) },
		"CropRegion":          func(c *diagnosticCollector) { parseCropRegion(sub("CROP", "TOP"), 0, 1, c) },
		"Source":              func(c *diagnosticCollector) { parseSource(rec("TITL"), c) },
		"Submitter":           func(c *diagnosticCollector) { parseSubmitter(rec("NAME"), c) },
		"Submission":          func(c *diagnosticCollector) { parseSubmission(rec("FAMF"), c) },
		"Repository":          func(c *diagnosticCollector) { parseRepository(rec("NAME"), c) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			c := over()
			call(c)
			if c.values > 3 { // a parser may count itself once
				t.Errorf("values = %d: the parser counted a child after the limit", c.values)
			}
		})
	}
}
