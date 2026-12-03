package encoder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// typedAccess1021Individual is a hand-built individual carrying every field
// issue #1021 added: a place's LANG, TRAN, FONE and ROMN, and the TIME
// beneath an event, attribute and ordinance DATE and an SDATE.
func typedAccess1021Individual() *gedcom.Individual {
	place := func() *gedcom.PlaceDetail {
		return &gedcom.PlaceDetail{
			Name:         "東京",
			Language:     "ja",
			Translations: []*gedcom.PlaceTranslation{{Value: "Tokyo", Language: "en"}},
			Phonetic:     []*gedcom.PlaceVariation{{Value: "とうきょう", Type: "kana"}},
			Romanized:    []*gedcom.PlaceVariation{{Value: "Tokyo", Type: "romaji"}},
		}
	}
	return &gedcom.Individual{
		XRef: "@I1@",
		Events: []*gedcom.Event{{
			Type: gedcom.EventBirth, Date: "1 JAN 1900", DateTime: "14:30", PlaceDetail: place(),
			SortDate: "1 JAN 1900", SortDateTime: "14:31",
		}},
		Attributes: []*gedcom.Attribute{{
			Type: gedcom.AttributeOccupation, Value: "Clerk", Date: "1920", DateTime: "09:00", PlaceDetail: place(),
		}},
		LDSOrdinances: []*gedcom.LDSOrdinance{{Type: gedcom.LDSBaptism, Date: "2 JAN 1900", DateTime: "08:15"}},
	}
}

// TestTypedAccess1021WrittenForOutputVersion pins issue #1021's encoder
// side: each new field is written where its version places it and dropped
// for an output version that does not define it, in 5.5, 5.5.1 and 7.0.
func TestTypedAccess1021WrittenForOutputVersion(t *testing.T) {
	const (
		place70  = "2 PLAC 東京\n3 LANG ja\n3 TRAN Tokyo\n4 LANG en\n"
		place551 = "2 PLAC 東京\n3 FONE とうきょう\n4 TYPE kana\n3 ROMN Tokyo\n4 TYPE romaji\n"
	)
	tests := []struct {
		version gedcom.Version
		want    []string
		absent  []string
	}{
		{gedcom.Version70, []string{
			"1 BIRT\n2 DATE 1 JAN 1900\n3 TIME 14:30\n" + place70,
			"2 SDATE 1 JAN 1900\n3 TIME 14:31\n",
			"1 OCCU Clerk\n2 DATE 1920\n3 TIME 09:00\n" + place70,
			"1 BAPL\n2 DATE 2 JAN 1900\n3 TIME 08:15\n",
		}, []string{"FONE", "ROMN"}},
		{gedcom.Version551, []string{
			"1 BIRT\n2 DATE 1 JAN 1900\n" + place551,
			"1 OCCU Clerk\n2 DATE 1920\n" + place551,
			"1 BAPL\n2 DATE 2 JAN 1900\n",
		}, []string{"TIME", "LANG", "TRAN"}},
		{gedcom.Version55, []string{
			"1 BIRT\n2 DATE 1 JAN 1900\n2 PLAC 東京\n",
			"1 OCCU Clerk\n2 DATE 1920\n2 PLAC 東京\n",
		}, []string{"TIME", "LANG", "TRAN", "FONE", "ROMN"}},
	}
	for _, tt := range tests {
		t.Run(string(tt.version), func(t *testing.T) {
			doc := &gedcom.Document{Records: []*gedcom.Record{
				{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: typedAccess1021Individual()},
			}}
			out, got := encodeDecode(t, doc, tt.version)
			for _, frag := range tt.want {
				if !strings.Contains(out, frag) {
					t.Errorf("output missing %q:\n%s", frag, out)
				}
			}
			for _, tag := range tt.absent {
				if hasTagLine(out, tag) {
					t.Errorf("output writes %s:\n%s", tag, out)
				}
			}
			if got.GetIndividual("@I1@") == nil {
				t.Fatalf("individual missing:\n%s", out)
			}
		})
	}
}

// TestTypedAccess1021EntityRoundTrip: decode -> entity-encode -> decode keeps
// every new field in the version that defines it.
func TestTypedAccess1021EntityRoundTrip(t *testing.T) {
	inputs := map[string]string{
		"7.0": "0 HEAD\n1 GEDC\n2 VERS 7.0\n" +
			"0 @I1@ INDI\n1 BIRT\n2 DATE 1 JAN 1900\n3 TIME 14:30\n3 PHRASE New Year\n" +
			"2 PLAC 東京\n3 FORM City\n3 LANG ja\n3 TRAN Tokyo\n4 LANG en\n3 TRAN Tōkyō\n4 LANG ja-Latn\n" +
			"2 SDATE 1 JAN 1900\n3 TIME 14:31\n3 PHRASE sorted\n" +
			"1 OCCU Clerk\n2 DATE 1920\n3 TIME 09:00\n2 SDATE 1920\n3 TIME 09:01\n" +
			"1 BAPL\n2 DATE 2 JAN 1900\n3 TIME 08:15\n2 PLAC Temple\n3 LANG en\n0 TRLR\n",
		"5.5.1": "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
			"0 @I1@ INDI\n1 BIRT\n2 DATE 1 JAN 1900\n2 PLAC 東京\n3 FORM City\n" +
			"3 FONE とうきょう\n4 TYPE kana\n3 ROMN Tokyo\n4 TYPE romaji\n3 ROMN Toukyou\n4 TYPE kunrei\n" +
			"1 RESI\n2 PLAC 大阪\n3 ROMN Osaka\n4 TYPE romaji\n0 TRLR\n",
	}
	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			doc := decodeEntityOnly(t, input)
			want := doc.GetIndividual("@I1@").Clone()
			out := encodeToString(t, doc)
			got := decodeGEDCOM(t, out).GetIndividual("@I1@")
			if got == nil {
				t.Fatalf("individual missing:\n%s", out)
			}
			if diffs := typedDiffs(reflect.ValueOf(want), reflect.ValueOf(got), "Individual"); len(diffs) > 0 {
				t.Errorf("typed fields differ after the round trip: %v\n%s", diffs, out)
			}
		})
	}
}
