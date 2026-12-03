package gedcom

import "testing"

// TestRequiresGEDCOM7_1066Fields pins which of the fields #1066 added make
// RequiresGEDCOM7 report true: the 7.0-only ones, and not those 5.5.1 has
// too.
func TestRequiresGEDCOM7_1066Fields(t *testing.T) {
	tests := []struct {
		name string
		doc  *Document
		want bool
	}{
		{"ALIA", indiDoc(&Individual{Aliases: []*Alias{{IndividualXRef: "@I2@"}}}), false},
		{"ALIA PHRASE", indiDoc(&Individual{Aliases: []*Alias{nil, {IndividualXRef: "@I2@", Phrase: "maybe"}}}), true},
		{"FAMC STAT", indiDoc(&Individual{ChildInFamilies: []FamilyLink{{FamilyXRef: "@F1@", Status: "proven"}}}), false},
		{"FAMC STAT PHRASE", indiDoc(&Individual{ChildInFamilies: []FamilyLink{{FamilyXRef: "@F1@", Status: "PROVEN", StatusPhrase: "DNA"}}}), true},
		{"INIL", indiDoc(&Individual{LDSOrdinances: []*LDSOrdinance{{Type: LDSInitiatory}}}), true},
		{"ordinance SOUR", indiDoc(&Individual{LDSOrdinances: []*LDSOrdinance{{Type: LDSBaptism,
			SourceCitations: []*SourceCitation{{SourceXRef: "@S1@"}}}}}), false},
		{"ordinance SOUR with a 7.0 citation", indiDoc(&Individual{LDSOrdinances: []*LDSOrdinance{{Type: LDSBaptism,
			SourceCitations: []*SourceCitation{{SourceXRef: "@S1@", Data: &SourceCitationData{Time: "10:00"}}}}}}), true},
		{"FAM ASSO", &Document{Records: []*Record{{Type: RecordTypeFamily,
			Entity: &Family{Associations: []*Association{{IndividualXRef: "@I1@"}}}}}}, true},
		{"SUBM FAX, WWW and OBJE", &Document{Records: []*Record{{Type: RecordTypeSubmitter,
			Entity: &Submitter{Fax: []string{"1"}, Website: []string{"w"}, Media: []*MediaLink{{MediaXRef: "@O1@"}}}}}}, false},
		{"SUBM OBJE with a CROP", &Document{Records: []*Record{{Type: RecordTypeSubmitter,
			Entity: &Submitter{Media: []*MediaLink{{MediaXRef: "@O1@", Crop: &CropRegion{Top: 1}}}}}}}, true},
		{"family inline NOTE LANG", &Document{Records: []*Record{{Type: RecordTypeFamily,
			Entity: &Family{InlineNotes: []string{"n"}, InlineNoteDetails: []*InlineNoteDetail{{Language: "en"}}}}}}, true},
		{"inline NOTE SOUR", indiDoc(&Individual{InlineNotes: []string{"n"},
			InlineNoteDetails: []*InlineNoteDetail{{SourceCitations: []*SourceCitation{{SourceXRef: "@S1@"}}}}}), true},
		{"ANCI and DESI", indiDoc(&Individual{AncestorInterestXRefs: []string{"@U1@"}, DescendantInterestXRefs: []string{"@U1@"}}), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.doc.RequiresGEDCOM7(); got != tt.want {
				t.Errorf("RequiresGEDCOM7() = %v, want %v", got, tt.want)
			}
		})
	}
}
