package gedcom

import "testing"

// TestRequiresGEDCOM7_1076InlineNoteDetails: an inline note's MIME, LANG,
// TRAN or SOUR needs 7.0 under every owner that types it (#1076), and an
// empty detail does not.
func TestRequiresGEDCOM7_1076InlineNoteDetails(t *testing.T) {
	lang := func() []*InlineNoteDetail { return []*InlineNoteDetail{nil, {Language: "en"}} }
	rec := func(typ RecordType, e any) *Document { return &Document{Records: []*Record{{Type: typ, Entity: e}}} }
	tests := []struct {
		name string
		doc  *Document
	}{
		{"name", indiDoc(&Individual{Names: []*PersonalName{{Full: "A", InlineNoteDetails: lang()}}})},
		{"event", indiDoc(&Individual{Events: []*Event{{Type: EventBirth, InlineNoteDetails: lang()}}})},
		{"attribute", indiDoc(&Individual{Attributes: []*Attribute{{Type: AttributeOccupation, InlineNoteDetails: lang()}}})},
		{"family event", rec(RecordTypeFamily, &Family{Events: []*Event{{Type: EventMarriage, InlineNoteDetails: lang()}}})},
		{"FAMC", indiDoc(&Individual{ChildInFamilies: []FamilyLink{{FamilyXRef: "@F1@", InlineNoteDetails: lang()}}})},
		{"FAMS", indiDoc(&Individual{SpouseInFamilies: []FamilyLink{{FamilyXRef: "@F1@", InlineNoteDetails: lang()}}})},
		{"ASSO", indiDoc(&Individual{Associations: []*Association{{IndividualXRef: "@I2@", InlineNoteDetails: lang()}}})},
		{"ordinance", indiDoc(&Individual{LDSOrdinances: []*LDSOrdinance{{Type: LDSBaptism, InlineNoteDetails: lang()}}})},
		{"PLAC", indiDoc(&Individual{Events: []*Event{{Type: EventBirth,
			PlaceDetail: &PlaceDetail{Name: "x", InlineNoteDetails: lang()}}}})},
		{"citation", indiDoc(&Individual{SourceCitations: []*SourceCitation{{SourceXRef: "@S1@", InlineNoteDetails: lang()}}})},
		{"media link", indiDoc(&Individual{Media: []*MediaLink{{MediaXRef: "@O1@", InlineNoteDetails: lang()}}})},
		{"individual CHAN", indiDoc(&Individual{ChangeDate: &ChangeDate{InlineNoteDetails: lang()}})},
		{"family CHAN", rec(RecordTypeFamily, &Family{ChangeDate: &ChangeDate{InlineNoteDetails: lang()}})},
		{"source", rec(RecordTypeSource, &Source{InlineNoteDetails: lang()})},
		{"source DATA", rec(RecordTypeSource, &Source{Data: &SourceData{InlineNoteDetails: lang()}})},
		{"source REPO link", rec(RecordTypeSource, &Source{RepositoryLinks: []*SourceRepositoryLink{nil, {XRef: "@R1@", InlineNoteDetails: lang()}}})},
		{"source CHAN", rec(RecordTypeSource, &Source{ChangeDate: &ChangeDate{InlineNoteDetails: lang()}})},
		{"repository", rec(RecordTypeRepository, &Repository{InlineNoteDetails: lang()})},
		{"repository CHAN", rec(RecordTypeRepository, &Repository{ChangeDate: &ChangeDate{InlineNoteDetails: lang()}})},
		{"media object", rec(RecordTypeMedia, &MediaObject{InlineNoteDetails: lang()})},
		{"media object CHAN", rec(RecordTypeMedia, &MediaObject{ChangeDate: &ChangeDate{InlineNoteDetails: lang()}})},
		{"submitter", rec(RecordTypeSubmitter, &Submitter{InlineNoteDetails: lang()})},
		{"submitter CHAN", rec(RecordTypeSubmitter, &Submitter{ChangeDate: &ChangeDate{InlineNoteDetails: lang()}})},
		{"note record CHAN", rec(RecordTypeNote, &Note{ChangeDate: &ChangeDate{InlineNoteDetails: lang()}})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.doc.RequiresGEDCOM7() {
				t.Error("RequiresGEDCOM7() = false, want true")
			}
		})
	}

	empty := indiDoc(&Individual{Events: []*Event{{Type: EventBirth, InlineNotes: []string{"n"},
		InlineNoteDetails: []*InlineNoteDetail{nil, {}}}}})
	if empty.RequiresGEDCOM7() {
		t.Error("RequiresGEDCOM7() = true for an empty inline-note detail, want false")
	}
}
