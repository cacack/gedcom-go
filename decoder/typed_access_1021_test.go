package decoder

import (
	"reflect"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1021: the place-name variations and the DATE/SDATE TIME that were
// reachable only through Record.Tags.

const head551 = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n"

func TestPlaceVariationsTyped(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  *gedcom.PlaceDetail
	}{
		{
			name: "7.0 LANG and TRAN",
			input: head70 + "0 @I1@ INDI\n1 BIRT\n2 PLAC 東京\n3 LANG ja\n" +
				"3 TRAN Tokyo\n4 LANG en\n3 TRAN Tōkyō\n4 LANG ja-Latn\n0 TRLR\n",
			want: &gedcom.PlaceDetail{
				Name:     "東京",
				Language: "ja",
				Translations: []*gedcom.PlaceTranslation{
					{Value: "Tokyo", Language: "en"},
					{Value: "Tōkyō", Language: "ja-Latn"},
				},
			},
		},
		{
			name: "5.5.1 FONE and ROMN",
			input: head551 + "0 @I1@ INDI\n1 BIRT\n2 PLAC 東京\n" +
				"3 FONE とうきょう\n4 TYPE kana\n3 ROMN Tokyo\n4 TYPE romaji\n3 ROMN Toukyou\n0 TRLR\n",
			want: &gedcom.PlaceDetail{
				Name:      "東京",
				Phonetic:  []*gedcom.PlaceVariation{{Value: "とうきょう", Type: "kana"}},
				Romanized: []*gedcom.PlaceVariation{{Value: "Tokyo", Type: "romaji"}, {Value: "Toukyou"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := decodeIndividual(t, tt.input).Events[0].PlaceDetail
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("PlaceDetail = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDateTimeTyped(t *testing.T) {
	indi := decodeIndividual(t, head70+
		"0 @I1@ INDI\n1 BIRT\n2 DATE 1 JAN 1900\n3 TIME 14:30\n2 SDATE 1 JAN 1900\n3 TIME 14:31\n3 PHRASE noon-ish\n"+
		"1 OCCU Clerk\n2 DATE 1920\n3 TIME 09:00:00\n2 SDATE 1920\n3 TIME 09:00:01\n"+
		"1 BAPL\n2 DATE 2 JAN 1900\n3 TIME 08:15\n0 TRLR\n")
	tests := []struct {
		field, got, want string
	}{
		{"Event.DateTime", indi.Events[0].DateTime, "14:30"},
		{"Event.SortDateTime", indi.Events[0].SortDateTime, "14:31"},
		{"Event.SortDatePhrase", indi.Events[0].SortDatePhrase, "noon-ish"},
		{"Attribute.DateTime", indi.Attributes[0].DateTime, "09:00:00"},
		{"Attribute.SortDateTime", indi.Attributes[0].SortDateTime, "09:00:01"},
		{"LDSOrdinance.DateTime", indi.LDSOrdinances[0].DateTime, "08:15"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.field, tt.got, tt.want)
		}
	}
}
