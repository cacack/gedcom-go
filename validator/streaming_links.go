// streaming_links.go holds the StreamingValidator's opt-in checks across
// records (StreamingOptions.CrossRecordChecks): the date logic that compares
// two people or a person and a family, ancestry cycles, and family links only
// one side records.
//
// ValidateRecord keeps a small summary of each individual and family, never
// the decoded record, and Finalize runs the checks ValidateAll runs over a
// Document built from the summaries. The summaries are ordinary gedcom
// records holding only what those checks read, so the rules are the batch
// validator's own and cannot drift from them, and the findings do not depend
// on whether a family arrives before or after its people.

package validator

import (
	"context"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// linkPointerTags are the level-1 tags a summary keeps for their line
// numbers: the family-link pointers the Unreciprocated* codes report.
var linkPointerTags = map[string]bool{"FAMC": true, "FAMS": true, "HUSB": true, "WIFE": true, "CHIL": true}

// summarize returns the summary of record, or nil when record is neither an
// individual nor a family. It copies what it keeps and holds no pointer into
// record except the parsed dates, which are small and shared, so the decoded
// record can be freed once ValidateRecord returns.
func summarize(record *gedcom.Record) *gedcom.Record {
	var entity any
	var recordType gedcom.RecordType
	if ind, ok := record.GetIndividual(); ok {
		recordType, entity = gedcom.RecordTypeIndividual, summarizeIndividual(ind)
	} else if fam, ok := record.GetFamily(); ok {
		recordType, entity = gedcom.RecordTypeFamily, summarizeFamily(fam)
	} else {
		return nil
	}
	sum := &gedcom.Record{XRef: record.XRef, Type: recordType, LineNumber: record.LineNumber, Entity: entity}
	for _, tag := range record.Tags {
		if tag != nil && tag.Level == 1 && linkPointerTags[tag.Tag] {
			sum.Tags = append(sum.Tags, &gedcom.Tag{Level: 1, Tag: tag.Tag, Value: tag.Value, LineNumber: tag.LineNumber})
		}
	}
	return sum
}

// summarizeIndividual keeps ind's sex, first birth and first death (the
// events BirthDate and DeathDate read, with the line each issue reports) and
// its family links with their pedigree.
func summarizeIndividual(ind *gedcom.Individual) *gedcom.Individual {
	sum := &gedcom.Individual{XRef: ind.XRef, Sex: ind.Sex}
	for _, event := range []*gedcom.Event{ind.BirthEvent(), ind.DeathEvent()} {
		if event != nil {
			sum.Events = append(sum.Events, summarizeEvent(event))
		}
	}
	if n := len(ind.ChildInFamilies); n > 0 {
		sum.ChildInFamilies = make([]gedcom.FamilyLink, n)
		for i, link := range ind.ChildInFamilies {
			sum.ChildInFamilies[i] = gedcom.FamilyLink{FamilyXRef: link.FamilyXRef, Pedigree: link.Pedigree}
		}
	}
	if n := len(ind.SpouseInFamilies); n > 0 {
		sum.SpouseInFamilies = make([]gedcom.FamilyLink, n)
		for i, link := range ind.SpouseInFamilies {
			sum.SpouseInFamilies[i] = gedcom.FamilyLink{FamilyXRef: link.FamilyXRef}
		}
	}
	return sum
}

// summarizeFamily keeps fam's partners, children and every marriage that
// occurred.
func summarizeFamily(fam *gedcom.Family) *gedcom.Family {
	sum := &gedcom.Family{XRef: fam.XRef, Husband: fam.Husband, Wife: fam.Wife}
	if len(fam.Children) > 0 {
		sum.Children = append([]string(nil), fam.Children...)
	}
	for _, event := range fam.OccurredEvents() {
		if event.Type == gedcom.EventMarriage {
			sum.Events = append(sum.Events, summarizeEvent(event))
		}
	}
	return sum
}

// summarizeEvent keeps the type, parsed date and line of event.
func summarizeEvent(event *gedcom.Event) *gedcom.Event {
	return &gedcom.Event{Type: event.Type, ParsedDate: event.ParsedDate, LineNumber: event.LineNumber}
}

// crossRecordIssues runs the checks across records over the summaries kept
// by ValidateRecord, in the order the records arrived. The orphaned pointers
// the reference check also finds are dropped: the typed pointers are already
// reported by Finalize, and the summaries hold no other kind of record.
func (sv *StreamingValidator) crossRecordIssues() []Issue {
	doc := &gedcom.Document{Header: sv.nullScope.Header, Records: sv.summaries, XRefMap: make(map[string]*gedcom.Record, len(sv.summaries))}
	for _, record := range sv.summaries {
		if _, taken := doc.XRefMap[record.XRef]; !taken && record.XRef != "" {
			doc.XRefMap[record.XRef] = record
		}
	}

	var issues []Issue
	for _, ind := range doc.Individuals() {
		issues = append(issues, sv.dateLogic.checkChildBeforeParent(doc, ind)...)
		issues = append(issues, sv.dateLogic.checkMarriageBeforeBirth(doc, ind)...)
		issues = append(issues, sv.dateLogic.checkReasonableParentAge(doc, ind)...)
		issues = append(issues, sv.dateLogic.checkMarriageAfterDeath(doc, ind)...)
		issues = append(issues, sv.dateLogic.checkBirthAfterParentDeath(doc, ind)...)
	}
	issues = append(issues, checkAncestryCycles(context.Background(), doc)...)
	for _, issue := range NewReferenceValidator().Validate(doc) {
		switch issue.Code {
		case CodeUnreciprocatedFAMC, CodeUnreciprocatedFAMS, CodeUnreciprocatedHUSB,
			CodeUnreciprocatedWIFE, CodeUnreciprocatedCHIL:
			issues = append(issues, issue)
		}
	}
	return issues
}
