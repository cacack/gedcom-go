package decoder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestComparableTags checks that the extension subtags of each structure
// whose type is comparable reach the index-aligned holder on its owner, at
// the element's index (a first element without any leaves a nil entry), with
// their subordinates at levels relative to the element's line, that the
// owner's own Tags stay empty, and that no unknown-tag diagnostic is raised.
// Ref: Issue #1111
func TestComparableTags(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
2 TRAN Jean
2 TRAN Johann
3 _XTR t
4 _SUB s
1 BIRT
2 PLAC Paris
3 TRAN Parigi
3 TRAN Parijs
4 _XPT p
3 MAP
4 LATI N48.85
4 LONG E2.35
4 _XMP m
3 EXID a
4 TYPE http://example.com/a
4 _XPE e
2 NOTE Born
3 TRAN Ne
4 _XNT n
1 ALIA @I1@
2 _XAL a
1 OBJE @O1@
2 CROP
3 TOP 1
3 _XCR c
1 REFN 1
1 REFN 2
2 _XRF r
1 EXID x
2 TYPE http://example.com/x
2 _XEX e
0 @O1@ OBJE
1 FILE a.jpg
2 FORM image/jpeg
2 TRAN a.png
3 FORM image/png
3 _XMT m
0 @S1@ SOUR
1 DATA
2 EVEN BIRT
2 EVEN DEAT
3 DATE FROM 1900 TO 1910
4 _XDD d
3 _XDE e
1 REPO @R1@
2 CALN 11
2 CALN 12
3 MEDI BOOK
4 _XME m
3 _XCA c
0 @R1@ REPO
1 NAME Archive
0 @N1@ SNOTE Shared
1 TRAN Partage
2 _XST t
0 TRLR
`
	result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}
	for _, d := range result.Diagnostics {
		if d.Code == CodeUnknownTag {
			t.Errorf("unexpected diagnostic on line %d: %s", d.Line, d.Message)
		}
	}
	doc := result.Document

	strip := func(tags []*gedcom.Tag) []gedcom.Tag {
		out := make([]gedcom.Tag, len(tags))
		for i, tag := range tags {
			out[i] = gedcom.Tag{Level: tag.Level, Tag: tag.Tag, Value: tag.Value}
		}
		return out
	}
	one := func(tag, value string) []gedcom.Tag { return []gedcom.Tag{{Level: 1, Tag: tag, Value: value}} }

	indi := doc.GetIndividual("@I1@")
	name := indi.Names[0]
	place := indi.Events[0].PlaceDetail
	media := doc.GetMediaObject("@O1@")
	src := doc.GetSource("@S1@")
	link := src.RepositoryLinks[0]
	snote := doc.Records[len(doc.Records)-1].Entity.(*gedcom.SharedNote)
	for _, c := range []struct {
		name   string
		holder [][]*gedcom.Tag
		index  int // the entry that holds want; every entry before it is nil
		want   []gedcom.Tag
	}{
		{"PersonalName.TransliterationTags", name.TransliterationTags, 1,
			[]gedcom.Tag{{Level: 1, Tag: "_XTR", Value: "t"}, {Level: 2, Tag: "_SUB", Value: "s"}}},
		{"PlaceDetail.TranslationTags", place.TranslationTags, 1, one("_XPT", "p")},
		{"PlaceDetail.ExternalIDTags", place.ExternalIDTags, 0, one("_XPE", "e")},
		{"InlineNoteDetail.TranslationTags", indi.Events[0].InlineNoteDetails[0].TranslationTags, 0, one("_XNT", "n")},
		{"Individual.AliasTags", indi.AliasTags, 0, one("_XAL", "a")},
		{"Individual.RefNumberTags", indi.RefNumberTags, 1, one("_XRF", "r")},
		{"Individual.ExternalIDTags", indi.ExternalIDTags, 0, one("_XEX", "e")},
		{"MediaFile.TranslationTags", media.Files[0].TranslationTags, 0, one("_XMT", "m")},
		{"SourceData.EventTags", src.Data.EventTags, 1, one("_XDE", "e")},
		{"SourceData.EventDateTags", src.Data.EventDateTags, 1, one("_XDD", "d")},
		{"SourceRepositoryLink.CallNumberTags", link.CallNumberTags, 1, one("_XCA", "c")},
		{"SourceRepositoryLink.CallNumberMediaTypeTags", link.CallNumberMediaTypeTags, 1, one("_XME", "m")},
		{"SharedNote.TranslationTags", snote.TranslationTags, 0, one("_XST", "t")},
	} {
		if len(c.holder) != c.index+1 {
			t.Errorf("%s has %d entries, want %d", c.name, len(c.holder), c.index+1)
			continue
		}
		for k := 0; k < c.index; k++ {
			if c.holder[k] != nil {
				t.Errorf("%s[%d] = %+v, want nil", c.name, k, c.holder[k])
			}
		}
		if got := strip(c.holder[c.index]); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s[%d] = %+v, want %+v", c.name, c.index, got, c.want)
		}
	}
	for _, c := range []struct {
		name string
		got  []*gedcom.Tag
		want []gedcom.Tag
	}{
		{"PlaceDetail.CoordinatesTags", place.CoordinatesTags, one("_XMP", "m")},
		{"MediaLink.CropTags", indi.Media[0].CropTags, one("_XCR", "c")},
	} {
		if got := strip(c.got); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %+v, want %+v", c.name, got, c.want)
		}
	}

	if name.Transliterations[1].Value != "Johann" || place.Coordinates.Latitude != "N48.85" ||
		link.CallNumbers[1].MediaType != "BOOK" || src.Data.Events[1].Date != "FROM 1900 TO 1910" {
		t.Errorf("typed payloads changed: %+v, %+v, %+v, %+v",
			name.Transliterations[1], place.Coordinates, link.CallNumbers[1], src.Data.Events[1])
	}
	for _, owner := range []struct {
		name string
		tags []*gedcom.Tag
	}{
		{"name", name.Tags}, {"place", place.Tags}, {"media link", indi.Media[0].Tags},
		{"file", media.Files[0].Tags}, {"DATA", src.Data.Tags}, {"REPO link", link.Tags},
		{"inline note", indi.Events[0].InlineNoteDetails[0].Tags},
	} {
		if len(owner.tags) != 0 {
			t.Errorf("%s Tags = %+v, want none (the extension stays with its element)", owner.name, owner.tags)
		}
	}
}
