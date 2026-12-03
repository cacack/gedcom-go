package converter

import "github.com/cacack/gedcom-go/v3/gedcom"

// negativeAssertionTag is the GEDCOM 7.0 tag for a negative assertion
// (n NO <EVENT>), which has no GEDCOM 5.5/5.5.1 equivalent.
const negativeAssertionTag = "NO"

// dropNegativeAssertions removes GEDCOM 7.0 negative assertions from doc on a
// downgrade to 5.5/5.5.1, and reports them as data loss: one DataLoss item
// naming the affected records, and a Dropped note per removed NO.
//
// GEDCOM 5.x has no NO structure, so writing one would produce an invalid
// file. Both representations are cleared, so the result does not depend on
// which one the encoder writes from:
//   - record.Tags: every level-1 NO line together with its subordinate block
//     (DATE, NOTE, SOUR, ...), the form a decoded document carries;
//   - the entity: every event with IsNegative set in Individual.Events and
//     Family.Events, the form a document built in code carries.
//
// NO is therefore not in v7OnlyTags. Anything nested under a dropped NO (a
// SOUR pointer, a PHRASE, an SNOTE) goes with it and is covered by the NO
// entry; it runs before dropV7OnlyTags so that sweep does not also report
// those nested tags.
func dropNegativeAssertions(doc *gedcom.Document, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	reason := "Tag not supported in GEDCOM " + targetVersion.String()
	var affected []string
	var notes []gedcom.ConversionNote
	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		removed := dropTagBlocks(record, func(tag *gedcom.Tag) bool {
			return tag.Level == 1 && tag.Tag == negativeAssertionTag
		})
		negated := dropNegativeAssertionEvents(record)
		if len(removed) == 0 {
			// A record built in code, with no NO lines: one block, with no
			// lines, per negated event.
			for range negated {
				removed = append(removed, removedBlock{path: []string{negativeAssertionTag}})
			}
		}
		if len(removed) == 0 {
			continue
		}
		affected = append(affected, record.XRef)
		for _, b := range removed {
			notes = append(notes, b.droppedNote(string(record.Type), record.XRef, negativeAssertionTag, reason))
		}
	}
	if len(affected) == 0 {
		return
	}

	report.AddDataLoss(gedcom.DataLossItem{
		Feature:         negativeAssertionTag + " tags",
		Reason:          reason,
		AffectedRecords: affected,
	})
	for _, note := range notes {
		report.AddDropped(note)
	}
}

// dropNegativeAssertionEvents removes the negated events (IsNegative) from an
// individual's or family's Events and returns how many it removed. Nil
// entries are kept, as the caller's elements. Other record types carry no
// events and are left alone.
func dropNegativeAssertionEvents(record *gedcom.Record) int {
	var events *[]*gedcom.Event
	if ind, ok := record.GetIndividual(); ok {
		events = &ind.Events
	} else if fam, ok := record.GetFamily(); ok {
		events = &fam.Events
	} else {
		return 0
	}

	kept := make([]*gedcom.Event, 0, len(*events))
	for _, event := range *events {
		if event == nil || !event.IsNegative {
			kept = append(kept, event)
		}
	}
	removed := len(*events) - len(kept)
	if removed > 0 {
		*events = kept
	}
	return removed
}

// hasLevel1Tag reports whether tags include a level-1 tag with the given name.
func hasLevel1Tag(tags []*gedcom.Tag, name string) bool {
	for _, t := range tags {
		if t != nil && t.Level == 1 && t.Tag == name {
			return true
		}
	}
	return false
}
