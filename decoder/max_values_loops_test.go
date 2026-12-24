package decoder

import (
	"reflect"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestMaxValuesStopsChildLoops runs every child-tag parser with a collector
// already over its limit. Each must stop at its first child, so its result
// must lack what the same lines give without a limit.
func TestMaxValuesStopsChildLoops(t *testing.T) {
	over := func() *diagnosticCollector {
		return &diagnosticCollector{discard: true, maxValues: 1, values: 2, over: true}
	}
	// A parent at level 1 followed by one child at level 2.
	sub := func(parent, child string) []*gedcom.Tag {
		return []*gedcom.Tag{
			{Level: 1, Tag: parent, Value: "v"},
			{Level: 2, Tag: child, Value: "1"},
		}
	}
	// A record whose first child is at level 1.
	rec := func(child string) *gedcom.Record {
		return &gedcom.Record{Type: gedcom.RecordTypeNote, Tags: []*gedcom.Tag{{Level: 1, Tag: child, Value: "1"}}}
	}

	calls := map[string]func(c *diagnosticCollector) any{
		"NameTransliteration": func(c *diagnosticCollector) any { return parseNameTransliteration(sub("TRAN", "GIVN"), 0, c) },
		"NameVariation":       func(c *diagnosticCollector) any { return parseNameVariation(sub("FONE", "GIVN"), 0, c) },
		"Association":         func(c *diagnosticCollector) any { return parseAssociation(sub("ASSO", "RELA"), 0, c) },
		"ExternalID":          func(c *diagnosticCollector) any { return parseExternalID(sub("EXID", "TYPE"), 0, c) },
		"SourceCitationEvent": func(c *diagnosticCollector) any {
			v, _, _ := parseSourceCitationEvent(sub("EVEN", "ROLE"), 0, c)
			return v
		},
		"SourceCitationData": func(c *diagnosticCollector) any { return parseSourceCitationData(sub("DATA", "DATE"), 0, 1, c) },
		"EventAddress": func(c *diagnosticCollector) any {
			v, _ := parseEventAddress(sub("ADDR", "CITY"), 0, 1, c)
			return v
		},
		"PlaceDetail": func(c *diagnosticCollector) any { return parsePlaceDetail(sub("PLAC", "MAP"), 0, 1, c) },
		"Coordinates": func(c *diagnosticCollector) any { return parseCoordinates(sub("MAP", "LATI"), 0, 1, c) },
		"TextQualifiers": func(c *diagnosticCollector) any {
			mime, _, _ := parseTextQualifiers(sub("TEXT", "MIME"), 0, c)
			return mime
		},
		"SourceData": func(c *diagnosticCollector) any { return parseSourceData(sub("DATA", "AGNC"), 0, c) },
		"SourceDataEvent": func(c *diagnosticCollector) any {
			v, _ := parseSourceDataEvent(sub("EVEN", "DATE"), 0, c)
			return v
		},
		"SourceRepoLink":   func(c *diagnosticCollector) any { return parseSourceRepositoryLink(sub("REPO", "CALN"), 0, c) },
		"ChangeDate":       func(c *diagnosticCollector) any { return parseChangeDate(sub("CHAN", "DATE"), 0, c) },
		"SharedNoteTran":   func(c *diagnosticCollector) any { return parseSharedNoteTranslation(sub("TRAN", "MIME"), 0, c) },
		"MediaFile":        func(c *diagnosticCollector) any { return parseMediaFile(sub("FILE", "FORM"), 0, 1, c) },
		"MediaTranslation": func(c *diagnosticCollector) any { return parseMediaTranslation(sub("TRAN", "FORM"), 0, 1, c) },
		"MediaLink":        func(c *diagnosticCollector) any { return parseMediaLink(sub("OBJE", "TITL"), 0, 1, c) },
		"CropRegion":       func(c *diagnosticCollector) any { return parseCropRegion(sub("CROP", "TOP"), 0, 1, c) },
		"Source":           func(c *diagnosticCollector) any { return parseSource(rec("TITL"), c) },
		"Submitter":        func(c *diagnosticCollector) any { return parseSubmitter(rec("NAME"), c) },
		"Submission":       func(c *diagnosticCollector) any { return parseSubmission(rec("FAMF"), c) },
		"Repository":       func(c *diagnosticCollector) any { return parseRepository(rec("NAME"), c) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			unlimited := &diagnosticCollector{discard: true}
			if stopped, whole := call(over()), call(unlimited); reflect.DeepEqual(stopped, whole) {
				t.Errorf("the parser read a child after the limit: %+v", stopped)
			}
		})
	}
}
