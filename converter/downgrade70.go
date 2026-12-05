package converter

import (
	"slices"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// v7OnlyTags are the GEDCOM 7.0 structures with no GEDCOM 5.5/5.5.1 form that
// dropV7OnlyTags removes on a downgrade, in the order they are reported. NO
// (dropNegativeAssertions), SNOTE (downgradeSharedNotes) and UID
// (transformUIDTags) are handled separately: NO is dropped by its own pass,
// and SNOTE and UID have 5.x forms, NOTE and the vendor tag _UID.
var v7OnlyTags = []string{"EXID", "TRAN", "PHRASE", "CREA"}

// dropV7OnlyTags removes every v7OnlyTags tag, at any level and together with
// its subordinate block, from each record's Tags on a 7.0 -> 5.5/5.5.1
// downgrade, and reports each as data loss: a DataLoss item per tag naming
// the records, and a Dropped note per removed block. Before issue #570 these
// were reported as dropped but left in record.Tags, so the encoder wrote them
// into a 5.x file that does not define them.
//
// A matching tag nested inside a removed block goes with it and is covered by
// the outer tag's entry. It runs after dropNegativeAssertions, so tags under a
// dropped NO are not reported twice, and after transformEXIDToVendorTags, so an
// EXID mapped to _FSFTID is not reported as dropped.
//
// The typed entity's record-level fields for these tags are cleared too
// (clearV7OnlyEntityFields), so the two representations agree. That matters
// to the output: the encoder writes a record whose Tags are empty from its
// entity, which would put a dropped UID or CREA back into a record left with
// no other tags, or into a record built in code. A record without Tags is
// reported from its entity, since the entity is what the encoder writes.
func dropV7OnlyTags(doc *gedcom.Document, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	reason := "Tag not supported in GEDCOM " + targetVersion.String()
	found := make(map[string][]string)
	notes := make(map[string][]gedcom.ConversionNote)
	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		hadTags := len(record.Tags) > 0
		removed := dropTagBlocks(record, func(tag *gedcom.Tag) bool {
			return slices.Contains(v7OnlyTags, tag.Tag)
		})
		cleared := clearV7OnlyEntityFields(record)
		if !hadTags {
			for _, tag := range v7OnlyTags {
				if cleared[tag] {
					removed = append(removed, removedBlock{path: []string{tag}})
				}
			}
		}
		var listed []string // the tags this record is already listed for
		for _, b := range removed {
			tag := b.tag()
			if !slices.Contains(listed, tag) {
				listed = append(listed, tag)
				found[tag] = append(found[tag], record.XRef)
			}
			notes[tag] = append(notes[tag], b.droppedNote(string(record.Type), record.XRef, tag, reason))
		}
	}

	for _, tag := range v7OnlyTags {
		if len(notes[tag]) == 0 {
			continue
		}
		report.AddDataLoss(gedcom.DataLossItem{
			Feature:         tag + " tags",
			Reason:          reason,
			AffectedRecords: found[tag],
		})
		for _, note := range notes[tag] {
			report.AddDropped(note)
		}
	}
}

// clearV7OnlyEntityFields clears the record-level fields of record's typed
// entity that the encoder writes as a v7OnlyTags tag (CreationDate as CREA,
// ExternalIDs as EXID, a shared note's Translations as TRAN, a family's
// HusbandPhrase and WifePhrase as PHRASE) and returns the tags whose fields
// held data. UIDs are kept: the encoder writes them as _UID for a 5.5.x
// target (#715). Nested fields are not reached; they are written only for a
// record without Tags. The one exception is the
// DATE PHRASE on events, attributes and LDS ordinances (clearV7OnlyDatePhrases):
// gedcom.Document.RequiresGEDCOM7 reads it, so a downgraded document that kept
// it would report itself as still needing 7.0.
func clearV7OnlyEntityFields(record *gedcom.Record) map[string]bool {
	fields := v7OnlyEntityFields(record.Entity)
	crea, exids, trans := fields.crea, fields.exids, fields.trans
	cleared := make(map[string]bool)
	if f, ok := record.Entity.(*gedcom.Family); ok && f != nil && (f.HusbandPhrase != "" || f.WifePhrase != "") {
		cleared["PHRASE"] = true
		f.HusbandPhrase, f.WifePhrase = "", ""
	}
	if clearV7OnlyDatePhrases(record.Entity) {
		cleared["PHRASE"] = true
	}
	if crea != nil && *crea != nil {
		cleared["CREA"] = true
		*crea = nil
	}
	if exids != nil && len(*exids) > 0 {
		cleared["EXID"] = true
		*exids, *fields.exidTags = nil, nil
	}
	if trans != nil && len(*trans) > 0 {
		cleared["TRAN"] = true
		*trans, *fields.transTags = nil, nil
	}
	return cleared
}

// clearV7OnlyDatePhrases clears the 7.0 DATE PHRASE
// (gedcom.Date.PhraseSubstructure) from every event, attribute and LDS
// ordinance date of an individual or family entity, and reports whether any
// was set. A phrase-only date (an empty DATE value, or one that does not
// parse) has nothing left once the phrase goes, so its ParsedDate becomes
// nil, as decoding that 5.x DATE gives. A 5.5.1 "(text)" phrase is part of
// the value and is kept.
func clearV7OnlyDatePhrases(entity any) bool {
	events, attributes, ordinances := entityFacts(entity)
	cleared := false
	for _, ev := range events {
		if ev != nil && clearDatePhrase(ev.Date, &ev.ParsedDate) {
			cleared = true
		}
	}
	for _, at := range attributes {
		if at != nil && clearDatePhrase(at.Date, &at.ParsedDate) {
			cleared = true
		}
	}
	for _, o := range ordinances {
		if o != nil && clearDatePhrase(o.Date, &o.ParsedDate) {
			cleared = true
		}
	}
	return cleared
}

// entityFacts returns the events, attributes and LDS ordinances of an
// individual or family entity; any other entity, or a nil one, has none.
func entityFacts(entity any) (events []*gedcom.Event, attributes []*gedcom.Attribute, ordinances []*gedcom.LDSOrdinance) {
	switch e := entity.(type) {
	case *gedcom.Individual:
		if e != nil {
			return e.Events, e.Attributes, e.LDSOrdinances
		}
	case *gedcom.Family:
		if e != nil {
			return e.Events, e.Attributes, e.LDSOrdinances
		}
	}
	return nil, nil, nil
}

// clearDatePhrase clears the 7.0 PHRASE from the parsed form of a DATE whose
// value is date, and reports whether there was one.
func clearDatePhrase(date string, parsed **gedcom.Date) bool {
	if (*parsed).PhraseSubstructure(date) == "" {
		return false
	}
	if _, err := gedcom.ParseDate(date); err != nil {
		*parsed = nil
		return true
	}
	(*parsed).Phrase = ""
	return true
}

// v7OnlyFields points at the fields clearV7OnlyEntityFields clears on an
// entity, each nil when its type (or a nil entity) does not have it. Each
// holder is the index-aligned holder of its slice's extension subtags
// (#1111), cleared with it.
type v7OnlyFields struct {
	crea      **gedcom.ChangeDate
	exids     *[]*gedcom.ExternalID
	exidTags  *[][]*gedcom.Tag
	trans     *[]*gedcom.SharedNoteTranslation
	transTags *[][]*gedcom.Tag
}

// v7OnlyEntityFields returns pointers to the fields clearV7OnlyEntityFields
// clears on entity.
func v7OnlyEntityFields(entity any) v7OnlyFields {
	switch e := entity.(type) {
	case *gedcom.Individual:
		if e != nil {
			return v7OnlyFields{crea: &e.CreationDate, exids: &e.ExternalIDs, exidTags: &e.ExternalIDTags}
		}
	case *gedcom.Family:
		if e != nil {
			return v7OnlyFields{crea: &e.CreationDate, exids: &e.ExternalIDs, exidTags: &e.ExternalIDTags}
		}
	case *gedcom.Source:
		if e != nil {
			return v7OnlyFields{crea: &e.CreationDate, exids: &e.ExternalIDs, exidTags: &e.ExternalIDTags}
		}
	case *gedcom.MediaObject:
		if e != nil {
			return v7OnlyFields{crea: &e.CreationDate, exids: &e.ExternalIDs, exidTags: &e.ExternalIDTags}
		}
	case *gedcom.Submitter:
		if e != nil {
			return v7OnlyFields{crea: &e.CreationDate, exids: &e.ExternalIDs, exidTags: &e.ExternalIDTags}
		}
	case *gedcom.Repository:
		if e != nil {
			return v7OnlyFields{crea: &e.CreationDate, exids: &e.ExternalIDs, exidTags: &e.ExternalIDTags}
		}
	case *gedcom.SharedNote:
		if e != nil {
			return v7OnlyFields{crea: &e.CreationDate, exids: &e.ExternalIDs, exidTags: &e.ExternalIDTags,
				trans: &e.Translations, transTags: &e.TranslationTags}
		}
	}
	return v7OnlyFields{}
}

// dropTagBlocks removes each tag drop matches, with its subordinate block,
// from record.Tags and returns the blocks it removed, in document order. It
// leaves record.Tags untouched (and allocates nothing) when nothing matches.
// A nil tag has no level to compare and is kept, as the caller's element;
// drop is never called with nil.
func dropTagBlocks(record *gedcom.Record, drop func(*gedcom.Tag) bool) []removedBlock {
	var removed []removedBlock
	record.Tags, removed = dropTagBlocksIn(record.Tags, drop)
	return removed
}

// dropTagBlocksIn is dropTagBlocks on a tag slice: it returns tags without
// each block drop matches (tags itself when nothing matches) and the blocks
// it removed, each with its path from the slice's top-level structure.
func dropTagBlocksIn(tags []*gedcom.Tag, drop func(*gedcom.Tag) bool) (kept []*gedcom.Tag, removed []removedBlock) {
	var out []*gedcom.Tag
	var ancestors []*gedcom.Tag
	for i := 0; i < len(tags); i++ {
		tag := tags[i]
		if tag == nil {
			if out != nil {
				out = append(out, tag)
			}
			continue
		}
		ancestors = popAncestors(ancestors, tag.Level)
		if !drop(tag) {
			if out != nil {
				out = append(out, tag)
			}
			ancestors = append(ancestors, tag)
			continue
		}
		if out == nil {
			out = append(make([]*gedcom.Tag, 0, len(tags)), tags[:i]...)
		}
		path := make([]string, 0, len(ancestors)+1)
		for _, a := range ancestors {
			path = append(path, a.Tag)
		}
		var end int
		var lines []*gedcom.Tag
		end, out, lines = skipBlock(tags, i, out)
		removed = append(removed, removedBlock{path: append(path, tag.Tag), lines: lines})
		i = end - 1
	}
	if out == nil {
		return tags, nil
	}
	return out, removed
}

// popAncestors returns ancestors without the tags at level or deeper, which
// cannot hold a tag at level.
func popAncestors(ancestors []*gedcom.Tag, level int) []*gedcom.Tag {
	for len(ancestors) > 0 && ancestors[len(ancestors)-1].Level >= level {
		ancestors = ancestors[:len(ancestors)-1]
	}
	return ancestors
}

// sharedNoteOnlyTags are the level-1 substructures of a 7.0 shared note record
// that a 5.x NOTE record does not define, in the order they are reported.
var sharedNoteOnlyTags = []string{"MIME", "LANG"}

// downgradeSharedNotes turns every GEDCOM 7.0 SNOTE record into a GEDCOM
// 5.5/5.5.1 NOTE record, and every SNOTE tag into a NOTE tag, on a downgrade:
// the reverse of upgradeNoteRecordsForV7. 5.x has no SNOTE, and its NOTE
// record and "NOTE @N1@" pointer carry the same shared note, so the note
// survives instead of being written as an SNOTE the target does not define
// (issue #570).
//
// Both representations are rewritten: the record's Type and Entity (a
// SharedNote becomes a Note with the same XRef, Text, SourceCitations,
// ChangeDate, RefNumbers with their RefNumberTags, UIDs and Tags), and each
// SNOTE tag in record.Tags and doc.Header.Tags. The record's level-1 MIME and
// LANG, which a 5.x NOTE record does not define, are removed from its Tags
// and reported as data loss (from the entity's MIME and Language for a record
// without Tags); its CREA, TRAN and EXID went with dropV7OnlyTags, which runs
// first, so the Note shares the record's final tags.
func downgradeSharedNotes(doc *gedcom.Document, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	records := 0
	lost := make(map[string][]string)
	for _, record := range doc.Records {
		if record == nil || record.Type != gedcom.RecordTypeSharedNote {
			continue
		}
		note, _ := record.Entity.(*gedcom.SharedNote)
		var listed []string // the tags this record is already listed for
		for _, b := range dropSharedNoteOnlyTags(record, note) {
			tag := b.tag()
			if !slices.Contains(listed, tag) {
				listed = append(listed, tag)
				lost[tag] = append(lost[tag], record.XRef)
			}
			report.AddDropped(b.droppedNote(string(record.Type), record.XRef, tag,
				"GEDCOM "+targetVersion.String()+" NOTE records have no "+tag))
		}

		report.AddNormalized(gedcom.ConversionNote{
			Path:     BuildRecordPath(string(record.Type), record.XRef),
			Original: string(gedcom.RecordTypeSharedNote),
			Result:   string(gedcom.RecordTypeNote),
			Reason:   "GEDCOM 5.5/5.5.1 has no SNOTE (shared note) record; NOTE records carry shared notes",
		})
		record.Type = gedcom.RecordTypeNote
		if note != nil {
			record.Entity = &gedcom.Note{
				XRef:            note.XRef,
				Text:            note.Text,
				SourceCitations: note.SourceCitations,
				ChangeDate:      note.ChangeDate,
				RefNumbers:      note.RefNumbers,
				RefNumberTags:   note.RefNumberTags,
				UIDs:            note.UIDs,
				Tags:            record.Tags,
			}
		}
		records++
	}
	for _, tag := range sharedNoteOnlyTags {
		if xrefs := lost[tag]; len(xrefs) > 0 {
			report.AddDataLoss(gedcom.DataLossItem{
				Feature:         "Shared note " + tag,
				Reason:          "GEDCOM " + targetVersion.String() + " NOTE records have no " + tag,
				AffectedRecords: xrefs,
			})
		}
	}

	pointers := 0
	if doc.Header != nil {
		pointers += retagSharedNoteTags(doc.Header.Tags)
	}
	for _, record := range doc.Records {
		if record != nil {
			pointers += retagSharedNoteTags(record.Tags)
		}
	}

	if records > 0 {
		report.AddTransformation(gedcom.Transformation{
			Type:        "SNOTE_RECORD_TO_NOTE",
			Description: "Converted SNOTE records to NOTE records",
			Count:       records,
		})
	}
	if pointers > 0 {
		report.AddTransformation(gedcom.Transformation{
			Type:        "SNOTE_POINTER_TO_NOTE",
			Description: "Converted SNOTE pointers into NOTE pointers",
			Count:       pointers,
		})
	}
}

// dropSharedNoteOnlyTags removes the level-1 sharedNoteOnlyTags blocks from a
// shared note record's Tags and returns the blocks removed. A record without
// Tags is written from its entity, so for one the blocks, with no lines, come
// from note's MIME and Language instead, which the Note that replaces it does
// not carry.
func dropSharedNoteOnlyTags(record *gedcom.Record, note *gedcom.SharedNote) []removedBlock {
	if len(record.Tags) == 0 {
		var removed []removedBlock
		if note != nil && note.MIME != "" {
			removed = append(removed, removedBlock{path: []string{"MIME"}})
		}
		if note != nil && note.Language != "" {
			removed = append(removed, removedBlock{path: []string{"LANG"}})
		}
		return removed
	}
	return dropTagBlocks(record, func(tag *gedcom.Tag) bool {
		return tag.Level == 1 && slices.Contains(sharedNoteOnlyTags, tag.Tag)
	})
}

// retagSharedNoteTags renames each SNOTE tag to NOTE and returns how many it
// renamed.
func retagSharedNoteTags(tags []*gedcom.Tag) int {
	count := 0
	for _, tag := range tags {
		if tag != nil && tag.Tag == "SNOTE" {
			tag.Tag = "NOTE"
			count++
		}
	}
	return count
}

// taggedRecords returns the records of doc that have Tags.
func taggedRecords(doc *gedcom.Document) map[*gedcom.Record]bool {
	tagged := make(map[*gedcom.Record]bool, len(doc.Records))
	for _, record := range doc.Records {
		if record != nil && len(record.Tags) > 0 {
			tagged[record] = true
		}
	}
	return tagged
}

// clearEmptiedEntities gives each record of doc that was in tagged and has no
// Tags left, every one removed by a pass before it, the entity a record with
// no tags decodes to: its XRef alone. The encoder writes a record with no Tags
// from its entity, which still holds what the removed tags held, so without
// this a structure reported dropped (a 7.0 NO, an INDI.FACT on a conversion
// to 5.5) was written back, and an OBJE record it pointed to was kept as
// pointed to (keepTypedPointerMediaRecords). A note record keeps its entity:
// its text is its own payload, not one of its Tags.
func clearEmptiedEntities(doc *gedcom.Document, tagged map[*gedcom.Record]bool) {
	for _, record := range doc.Records {
		if record == nil || !tagged[record] || len(record.Tags) > 0 {
			continue
		}
		switch record.Entity.(type) {
		case *gedcom.Individual:
			record.Entity = &gedcom.Individual{XRef: record.XRef}
		case *gedcom.Family:
			record.Entity = &gedcom.Family{XRef: record.XRef}
		case *gedcom.Source:
			record.Entity = &gedcom.Source{XRef: record.XRef}
		case *gedcom.Repository:
			record.Entity = &gedcom.Repository{XRef: record.XRef}
		case *gedcom.Submitter:
			record.Entity = &gedcom.Submitter{XRef: record.XRef}
		case *gedcom.MediaObject:
			record.Entity = &gedcom.MediaObject{XRef: record.XRef}
		}
	}
}
