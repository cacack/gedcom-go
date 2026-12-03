package gedcom

import "testing"

// TestRequiresGEDCOM7_1021Fields pins that the 7.0-only fields #1021 added
// make RequiresGEDCOM7 report true, and that the 5.5.1 place variations, which
// 7.0 does not define either, do not.
func TestRequiresGEDCOM7_1021Fields(t *testing.T) {
	langPlace := &PlaceDetail{Name: "東京", Language: "ja"}
	tranPlace := &PlaceDetail{Name: "東京", Translations: []*PlaceTranslation{{Value: "Tokyo", Language: "en"}}}
	fonePlace := &PlaceDetail{Name: "東京", Phonetic: []*PlaceVariation{{Value: "とうきょう", Type: "kana"}},
		Romanized: []*PlaceVariation{{Value: "Tokyo", Type: "romaji"}}}

	tests := []struct {
		name string
		doc  *Document
		want bool
	}{
		{"event DATE.TIME", indiDoc(&Individual{Events: []*Event{{Type: EventBirth, Date: "1900", DateTime: "12:00"}}}), true},
		{"attribute DATE.TIME", indiDoc(&Individual{Attributes: []*Attribute{{Type: AttributeOccupation, Date: "1900", DateTime: "12:00"}}}), true},
		{"ordinance DATE.TIME", indiDoc(&Individual{LDSOrdinances: []*LDSOrdinance{{Type: LDSBaptism, Date: "1900", DateTime: "12:00"}}}), true},
		{"PLAC LANG on event", indiDoc(&Individual{Events: []*Event{{Type: EventBirth, PlaceDetail: langPlace}}}), true},
		{"PLAC TRAN on attribute", indiDoc(&Individual{Attributes: []*Attribute{{Type: AttributeOccupation, PlaceDetail: tranPlace}}}), true},
		{"PLAC TRAN on source DATA.EVEN", &Document{Records: []*Record{{Type: RecordTypeSource, Entity: &Source{Data: &SourceData{Events: []*SourceDataEvent{{Types: "BIRT", PlaceDetail: tranPlace}}}}}}}, true},
		{"PLAC LANG on ordinance", indiDoc(&Individual{LDSOrdinances: []*LDSOrdinance{{Type: LDSBaptism, Place: "東京", PlaceDetail: langPlace}}}), true},
		{"PLAC FONE and ROMN", indiDoc(&Individual{Events: []*Event{{Type: EventBirth, PlaceDetail: fonePlace}}}), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.doc.RequiresGEDCOM7(); got != tt.want {
				t.Errorf("RequiresGEDCOM7() = %v, want %v", got, tt.want)
			}
		})
	}
}
