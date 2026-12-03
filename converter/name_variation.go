package converter

import (
	"slices"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// nameVariationTags are the GEDCOM 5.5.1 phonetic and romanized variations
// (under NAME and PLAC) that neither 5.5 nor 7.0 defines, in the order they
// are reported. 7.0 replaced both with TRAN, which names a language (LANG)
// rather than the scheme FONE/ROMN record in TYPE.
var nameVariationTags = []string{"FONE", "ROMN"}

// droppedNameVariations holds, per tag (FONE, ROMN), the records that
// removeNameVariations took it from. Records rather than XRefs are kept, so
// a report made after XRef normalization names them by their new XRefs.
type droppedNameVariations map[string][]*gedcom.Record

// dropNameVariations removes and reports every FONE and ROMN tag in one step,
// for a conversion with no later XRef normalization.
func dropNameVariations(doc *gedcom.Document, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	removeNameVariations(doc).report(doc, report, targetVersion)
}

// removeNameVariations removes every FONE and ROMN tag, at any level and
// together with its subordinate block, from each record's Tags on a
// conversion to a version without them (5.5 or 7.0), and returns the records
// it removed them from, for report (issue #694). They are dropped rather than
// mapped to 7.0's TRAN, as dropV7OnlyTags drops TRAN going the other way and
// as the encoder drops them from typed names (#692): TRAN has no slot for the
// TYPE scheme.
//
// The typed PersonalName.Phonetic and Romanized of an individual, and
// PlaceDetail.Phonetic and Romanized of each event, attribute and LDS
// ordinance place, are cleared too, so the two representations agree and the encoder cannot write them back
// for a record without Tags. Such a record is reported from its entity.
//
// A conversion runs it before any transform that reports changes to text or
// pointers, so none reports a change inside a removed block.
func removeNameVariations(doc *gedcom.Document) droppedNameVariations {
	found := make(droppedNameVariations)
	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		hadTags := len(record.Tags) > 0
		removed := dropTagBlocks(record, func(tag *gedcom.Tag) bool {
			return slices.Contains(nameVariationTags, tag.Tag)
		})
		cleared := clearNameVariations(record.Entity)
		if !hadTags {
			removed = cleared
		}
		for _, tag := range nameVariationTags {
			if removed[tag] {
				found[tag] = append(found[tag], record)
			}
		}
	}
	return found
}

// report records each removed tag as data loss, naming each record by its
// current XRef.
func (found droppedNameVariations) report(doc *gedcom.Document, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	xrefs := make(map[string][]string, len(found))
	for tag, records := range found {
		for _, record := range records {
			xrefs[tag] = append(xrefs[tag], record.XRef)
		}
	}
	reportDroppedTags(doc, report, nameVariationTags, xrefs, targetVersion)
}

// clearNameVariations clears Phonetic and Romanized on every name of an
// individual entity and on every place of an individual or family entity, and
// returns the tags (FONE, ROMN) whose fields held data.
func clearNameVariations(entity any) map[string]bool {
	cleared := make(map[string]bool)
	if indi, ok := entity.(*gedcom.Individual); ok && indi != nil {
		for _, name := range indi.Names {
			if name == nil {
				continue
			}
			if len(name.Phonetic) > 0 {
				cleared["FONE"] = true
				name.Phonetic = nil
			}
			if len(name.Romanized) > 0 {
				cleared["ROMN"] = true
				name.Romanized = nil
			}
		}
	}
	for _, place := range entityPlaces(entity) {
		if len(place.Phonetic) > 0 {
			cleared["FONE"] = true
			place.Phonetic = nil
		}
		if len(place.Romanized) > 0 {
			cleared["ROMN"] = true
			place.Romanized = nil
		}
	}
	return cleared
}

// entityPlaces returns the non-nil places of an individual or family
// entity's events, attributes and LDS ordinances, the positions GEDCOM 5.5.1
// gives a PLACE_STRUCTURE. Any other entity has none.
func entityPlaces(entity any) []*gedcom.PlaceDetail {
	var events []*gedcom.Event
	var attributes []*gedcom.Attribute
	var ordinances []*gedcom.LDSOrdinance
	switch e := entity.(type) {
	case *gedcom.Individual:
		if e == nil {
			return nil
		}
		events, attributes, ordinances = e.Events, e.Attributes, e.LDSOrdinances
	case *gedcom.Family:
		if e == nil {
			return nil
		}
		events, attributes, ordinances = e.Events, e.Attributes, e.LDSOrdinances
	default:
		return nil
	}
	var places []*gedcom.PlaceDetail
	for _, ev := range events {
		if ev != nil && ev.PlaceDetail != nil {
			places = append(places, ev.PlaceDetail)
		}
	}
	for _, at := range attributes {
		if at != nil && at.PlaceDetail != nil {
			places = append(places, at.PlaceDetail)
		}
	}
	for _, o := range ordinances {
		if o != nil && o.PlaceDetail != nil {
			places = append(places, o.PlaceDetail)
		}
	}
	return places
}
