package converter_test

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/converter"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// convertTyped decodes in, clears every Record.Tags so the typed entities are
// what the conversion works on, and converts the document to target.
func convertTyped(t *testing.T, in string, target gedcom.Version) *gedcom.Document {
	t.Helper()
	doc, err := decoder.Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	for _, rec := range doc.Records {
		rec.Tags = nil
	}
	got, _, err := converter.Convert(doc, target)
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	return got
}

// extValue returns the value of the single extension subtag in tags, or ""
// when tags does not hold exactly one.
func extValue(tags []*gedcom.Tag) string {
	if len(tags) != 1 {
		return ""
	}
	return tags[0].Value
}

// TestConvertKeepsComparableTagsAligned checks that the conversions which
// remove, move or copy comparable elements keep each index-aligned holder in
// step: a 7.0 to 5.5.1 conversion drops a @VOID@ ALIA with its extension
// subtags and an EXID, which 5.x lacks, with its; a 5.5.1 to 7.0 conversion
// moves a FONE or ROMN whose TYPE names a language to TRAN with its extension
// subtags, and drops the rest with theirs; and a NOTE record becoming an SNOTE
// record, and back, keeps its REFN and EXID extension subtags.
// Ref: Issue #1111
func TestConvertKeepsComparableTagsAligned(t *testing.T) {
	t.Run("7.0 to 5.5.1", func(t *testing.T) {
		in := "0 HEAD\n1 GEDC\n2 VERS 7.0\n" +
			"0 @I1@ INDI\n1 ALIA @VOID@\n2 _XA void\n1 ALIA @I2@\n2 _XA kept\n" +
			"1 EXID x\n2 TYPE http://example.com\n2 _XE e\n" +
			"0 @I2@ INDI\n" +
			"0 @N1@ SNOTE Shared\n1 REFN n\n2 _XR r\n" +
			"0 TRLR\n"
		got := convertTyped(t, in, gedcom.Version551)
		indi := got.GetIndividual("@I1@")
		if len(indi.Aliases) != 1 || indi.Aliases[0].IndividualXRef != "@I2@" ||
			len(indi.AliasTags) != 1 || extValue(indi.AliasTags[0]) != "kept" {
			t.Errorf("Aliases = %+v, AliasTags = %+v; want @I2@ with its _XA kept", indi.Aliases, indi.AliasTags)
		}
		if indi.ExternalIDs != nil || indi.ExternalIDTags != nil {
			t.Errorf("ExternalIDs = %+v, ExternalIDTags = %+v; want both cleared", indi.ExternalIDs, indi.ExternalIDTags)
		}
		note, ok := got.Records[2].Entity.(*gedcom.Note)
		if !ok || len(note.RefNumberTags) != 1 || extValue(note.RefNumberTags[0]) != "r" {
			t.Errorf("converted @N1@ = %+v; want a Note keeping its REFN's _XR", got.Records[2].Entity)
		}
	})

	t.Run("5.5.1 to 7.0", func(t *testing.T) {
		in := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
			"0 @I1@ INDI\n1 NAME Taro /Yamada/\n2 FONE Taro\n3 TYPE user defined\n3 _XF dropped\n" +
			"2 ROMN Taro\n3 TYPE romaji\n3 _XR moved\n" +
			"1 BIRT\n2 PLAC Tokyo\n3 ROMN Tokyo\n4 TYPE romaji\n4 _XP moved\n" +
			"0 @N1@ NOTE Shared\n1 REFN n\n2 _XN r\n" +
			"0 TRLR\n"
		got := convertTyped(t, in, gedcom.Version70)
		name := got.GetIndividual("@I1@").Names[0]
		if len(name.Transliterations) != 1 || len(name.TransliterationTags) != 1 ||
			extValue(name.TransliterationTags[0]) != "moved" || name.PhoneticTags != nil || name.RomanizedTags != nil {
			t.Errorf("name TRAN = %+v, TransliterationTags = %+v, PhoneticTags = %+v, RomanizedTags = %+v; "+
				"want the ROMN moved with its _XR and the FONE dropped with its _XF",
				name.Transliterations, name.TransliterationTags, name.PhoneticTags, name.RomanizedTags)
		}
		place := got.GetIndividual("@I1@").Events[0].PlaceDetail
		if len(place.TranslationTags) != 1 || extValue(place.TranslationTags[0]) != "moved" || place.RomanizedTags != nil {
			t.Errorf("place TranslationTags = %+v, RomanizedTags = %+v; want the ROMN's _XP moved",
				place.TranslationTags, place.RomanizedTags)
		}
		snote, ok := got.Records[1].Entity.(*gedcom.SharedNote)
		if !ok || len(snote.RefNumberTags) != 1 || extValue(snote.RefNumberTags[0]) != "r" {
			t.Errorf("converted @N1@ = %+v; want a SharedNote keeping its REFN's _XN", got.Records[1].Entity)
		}
	})
}
