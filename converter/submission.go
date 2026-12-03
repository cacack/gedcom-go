package converter

import (
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// dropSubmissionRecords removes what GEDCOM 7.0 dropped from the 5.x
// submission mechanism: every SUBN record and the HEAD.SUBN pointer to it.
// 7.0 has no SUBN structure, so carrying either into 7.0 output writes lines a
// strict 7.0 reader rejects. The records' contents (FAMF, TEMP, ANCE, DESC,
// ORDI and the rest) have nowhere to go in 7.0, so each removed record is
// reported as data loss and as a Dropped note, as is the header pointer.
//
// It runs first on the upgrade paths, so no later transform reports a change
// to text inside a record that is then removed, and the XRef normalization
// that follows never renames an identifier that is about to disappear.
func dropSubmissionRecords(doc *gedcom.Document, report *gedcom.ConversionReport) {
	reason := "Submission records (SUBN) are not part of GEDCOM 7.0"

	var dropped []string
	var notes []gedcom.ConversionNote
	kept := doc.Records[:0:0]
	for _, record := range doc.Records {
		if record != nil && record.Type == gedcom.RecordTypeSubmission {
			dropped = append(dropped, record.XRef)
			if record.XRef != "" && doc.XRefMap != nil && doc.XRefMap[record.XRef] == record {
				delete(doc.XRefMap, record.XRef)
			}
			notes = append(notes, gedcom.ConversionNote{
				Path:     BuildRecordPath(string(gedcom.RecordTypeSubmission), record.XRef),
				Original: string(gedcom.RecordTypeSubmission),
				Reason:   reason,
				Removed:  removedStructure(recordLines(record)),
			})
			continue
		}
		kept = append(kept, record)
	}
	if len(dropped) > 0 {
		doc.Records = kept
		report.AddDataLoss(gedcom.DataLossItem{
			Feature:         "SUBN records",
			Reason:          reason,
			AffectedRecords: dropped,
		})
		for _, note := range notes {
			report.AddDropped(note)
		}
	}

	if doc.Header == nil {
		return
	}
	tags, removed := dropTagBlocksIn(doc.Header.Tags, func(tag *gedcom.Tag) bool {
		return tag.Level == 1 && tag.Tag == "SUBN"
	})
	doc.Header.Tags = tags
	for _, b := range removed {
		report.AddDropped(b.droppedNote("HEAD", "", b.lines[0].Value, reason))
	}
}

// recordLines returns record's lines: its level-0 line followed by its Tags.
// A record without Tags is written from its entity and has no lines to give,
// so it returns nil.
func recordLines(record *gedcom.Record) []*gedcom.Tag {
	if len(record.Tags) == 0 {
		return nil
	}
	lines := make([]*gedcom.Tag, 0, len(record.Tags)+1)
	lines = append(lines, &gedcom.Tag{Level: 0, XRef: record.XRef, Tag: string(record.Type), Value: record.Value})
	for _, tag := range record.Tags {
		if tag != nil {
			lines = append(lines, tag)
		}
	}
	return lines
}
