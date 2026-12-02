package encoder

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1007: an ordinance PLAC's substructures, typed in
// LDSOrdinance.PlaceDetail, written beneath a PLAC whose presence and value
// come from LDSOrdinance.Place.

const ldsPlaceFixture = "0 HEAD\n1 GEDC\n2 VERS 7.0\n" +
	"0 @I1@ INDI\n1 BAPL\n2 PLAC Salt Lake City, Salt Lake, Utah, USA\n" +
	"3 MAP\n4 LATI N40.7608\n4 LONG W111.8910\n0 TRLR\n"

func TestLDSPlaceDetailWritten(t *testing.T) {
	coords := &gedcom.PlaceDetail{
		Name:        "ignored",
		Coordinates: &gedcom.Coordinates{Latitude: "N40.7608", Longitude: "W111.8910"},
	}
	tests := []struct {
		name string
		ord  *gedcom.LDSOrdinance
		want string
	}{
		{"typed only", &gedcom.LDSOrdinance{Type: gedcom.LDSBaptism, Place: "Salt Lake City", PlaceDetail: coords},
			"1 BAPL\n2 PLAC Salt Lake City\n3 MAP\n4 LATI N40.7608\n4 LONG W111.8910\n"},
		{"Place alone", &gedcom.LDSOrdinance{Type: gedcom.LDSBaptism, Place: "Salt Lake City"},
			"1 BAPL\n2 PLAC Salt Lake City\n"},
		{"empty Place writes no PLAC", &gedcom.LDSOrdinance{Type: gedcom.LDSBaptism, PlaceDetail: coords},
			"1 BAPL\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := encodeIndividual(t, gedcom.Version70, &gedcom.Individual{LDSOrdinances: []*gedcom.LDSOrdinance{tt.ord}})
			if !strings.Contains(out, "0 @I1@ INDI\n"+tt.want+"0 TRLR") {
				t.Errorf("got:\n%s\nwant ordinance:\n%s", out, tt.want)
			}
		})
	}
}

// TestLDSPlaceDetailRoundTrips70: the fixture is written back byte for byte,
// from its raw tags and from its entities alone.
func TestLDSPlaceDetailRoundTrips70(t *testing.T) {
	if out := encodeToString(t, decodeGEDCOM(t, ldsPlaceFixture)); out != ldsPlaceFixture {
		t.Errorf("from raw tags:\n%s\nwant:\n%s", out, ldsPlaceFixture)
	}
	out := encodeToString(t, decodeEntityOnly(t, ldsPlaceFixture))
	const block = "1 BAPL\n2 PLAC Salt Lake City, Salt Lake, Utah, USA\n3 MAP\n4 LATI N40.7608\n4 LONG W111.8910\n"
	if !strings.Contains(out, "0 @I1@ INDI\n"+block+"0 TRLR") {
		t.Errorf("from entities:\n%s\nwant ordinance:\n%s", out, block)
	}
}

// TestLDSPlaceEditsFollowPlace: Place stays authoritative on a decoded
// ordinance, so editing or clearing it edits or clears the line.
func TestLDSPlaceEditsFollowPlace(t *testing.T) {
	doc := decodeEntityOnly(t, ldsPlaceFixture)
	ord := doc.Records[0].Entity.(*gedcom.Individual).LDSOrdinances[0]

	ord.Place = "Provo"
	if out := encodeToString(t, doc); !strings.Contains(out, "2 PLAC Provo\n3 MAP\n") {
		t.Errorf("edited Place not written:\n%s", out)
	}
	ord.Place = ""
	if out := encodeToString(t, doc); strings.Contains(out, "PLAC") || strings.Contains(out, "MAP") {
		t.Errorf("cleared Place still writes PLAC:\n%s", out)
	}
}
