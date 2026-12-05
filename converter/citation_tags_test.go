package converter_test

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/converter"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestConvertKeepsCitationExtensionTags checks that a 7.0 to 5.5.1
// conversion keeps a citation's extension subtag in both Record.Tags and the
// re-derived SourceCitation.Tags.
// Ref: Issue #864
func TestConvertKeepsCitationExtensionTags(t *testing.T) {
	in := "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @I1@ INDI\n1 BIRT\n2 SOUR @S1@\n3 _RESN confidential\n0 @S1@ SOUR\n1 TITL Census\n0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	got, _, err := converter.Convert(doc, gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	indi := got.GetIndividual("@I1@")
	if indi == nil || len(indi.Events) != 1 || len(indi.Events[0].SourceCitations) != 1 {
		t.Fatalf("converted @I1@ = %+v", indi)
	}
	tags := indi.Events[0].SourceCitations[0].Tags
	if len(tags) != 1 || tags[0].Tag != "_RESN" || tags[0].Value != "confidential" || tags[0].Level != 1 {
		t.Errorf("converted citation Tags = %+v", tags)
	}
	raw := false
	for _, rec := range got.Records {
		for _, tag := range rec.Tags {
			if tag.Tag == "_RESN" && tag.Level == 3 {
				raw = true
			}
		}
	}
	if !raw {
		t.Error("converted Record.Tags lacks 3 _RESN")
	}
}

// TestConvertKeepsCitationDataExtensionTags checks that a 5.5.1 to 7.0
// conversion keeps an extension subtag under a citation's DATA in the
// re-derived SourceCitationData.Tags.
// Ref: Issue #974
func TestConvertKeepsCitationDataExtensionTags(t *testing.T) {
	in := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n0 @I1@ INDI\n1 BIRT\n2 SOUR @S1@\n3 DATA\n4 _WWW https://example.com/record/123\n0 @S1@ SOUR\n1 TITL Census\n0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	got, _, err := converter.Convert(doc, gedcom.Version70)
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	indi := got.GetIndividual("@I1@")
	if indi == nil || len(indi.Events) != 1 || len(indi.Events[0].SourceCitations) != 1 || indi.Events[0].SourceCitations[0].Data == nil {
		t.Fatalf("converted @I1@ = %+v", indi)
	}
	tags := indi.Events[0].SourceCitations[0].Data.Tags
	if len(tags) != 1 || tags[0].Tag != "_WWW" || tags[0].Value != "https://example.com/record/123" || tags[0].Level != 1 {
		t.Errorf("converted citation Data.Tags = %+v", tags)
	}
}

// TestConvertKeepsSubstructureExtensionTags checks that a 5.5.1 to 7.0
// conversion keeps the extension subtags under a citation's EVEN and TEXT and
// an event's ADDR in the re-derived EventTags, TextTags and AddressTags.
// Ref: Issue #1081
func TestConvertKeepsSubstructureExtensionTags(t *testing.T) {
	in := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n0 @I1@ INDI\n1 BIRT\n2 ADDR Main St\n3 _XAD a\n" +
		"2 SOUR @S1@\n3 DATA\n4 TEXT Born\n5 _XTX t\n3 EVEN BIRT\n4 _XEV e\n0 @S1@ SOUR\n1 TITL Census\n0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	got, _, err := converter.Convert(doc, gedcom.Version70)
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	indi := got.GetIndividual("@I1@")
	if indi == nil || len(indi.Events) != 1 || len(indi.Events[0].SourceCitations) != 1 {
		t.Fatalf("converted @I1@ = %+v", indi)
	}
	birth := indi.Events[0]
	cite := birth.SourceCitations[0]
	for name, tags := range map[string][]*gedcom.Tag{
		"_XAD": birth.AddressTags,
		"_XEV": cite.EventTags,
		"_XTX": func() []*gedcom.Tag {
			if cite.Data == nil || len(cite.Data.TextTags) != 1 {
				return nil
			}
			return cite.Data.TextTags[0]
		}(),
	} {
		if len(tags) != 1 || tags[0].Tag != name || tags[0].Level != 1 {
			t.Errorf("converted %s holder = %+v", name, tags)
		}
	}
}

// TestConvertKeepsSubstructureTags checks that a 5.5.1 to 7.0 conversion
// keeps the extension subtags under a name, a place and a family link in
// their re-derived Tags.
// Ref: Issue #1105
func TestConvertKeepsSubstructureTags(t *testing.T) {
	in := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n0 @I1@ INDI\n1 NAME Ann /Example/\n2 _XNM n\n" +
		"1 BIRT\n2 PLAC Town\n3 _XPL p\n1 FAMC @F1@\n2 _XFC c\n0 @F1@ FAM\n1 CHIL @I1@\n0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	got, _, err := converter.Convert(doc, gedcom.Version70)
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	indi := got.GetIndividual("@I1@")
	if indi == nil || len(indi.Names) != 1 || len(indi.Events) != 1 || indi.Events[0].PlaceDetail == nil ||
		len(indi.ChildInFamilies) != 1 {
		t.Fatalf("converted @I1@ = %+v", indi)
	}
	for name, tags := range map[string][]*gedcom.Tag{
		"_XNM": indi.Names[0].Tags,
		"_XPL": indi.Events[0].PlaceDetail.Tags,
		"_XFC": indi.ChildInFamilies[0].Tags,
	} {
		if len(tags) != 1 || tags[0].Tag != name || tags[0].Level != 1 {
			t.Errorf("converted %s holder = %+v", name, tags)
		}
	}
}

// TestConvertDropsVoidSpouseTags checks that a 7.0 to 5.5.1 conversion that
// drops a @VOID@ HUSB drops its extension subtags with it, as it drops the
// raw line's subordinates, and keeps those of a real WIFE.
// Ref: Issue #1105
func TestConvertDropsVoidSpouseTags(t *testing.T) {
	in := "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @I1@ INDI\n0 @F1@ FAM\n1 HUSB @VOID@\n2 _PREF Y\n" +
		"1 WIFE @I1@\n2 _PREF N\n0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	got, _, err := converter.Convert(doc, gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	fam := got.GetFamily("@F1@")
	if fam == nil || fam.Husband != "" || fam.HusbandTags != nil || len(fam.WifeTags) != 1 {
		t.Errorf("converted @F1@ = %+v; want no husband or HusbandTags, and WifeTags kept", fam)
	}
}

// TestConvertDropsVoidEventFamilyTags checks that a 7.0 to 5.5.1 conversion
// that drops an event's @VOID@ FAMC drops its extension subtags and its
// ADOP's with it, as it drops the raw line's subordinates. Record.Tags is
// cleared, so the typed entity is what is pruned.
// Ref: Issue #1110
func TestConvertDropsVoidEventFamilyTags(t *testing.T) {
	in := "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @I1@ INDI\n1 ADOP\n2 FAMC @VOID@\n3 ADOP BOTH\n4 _XAB b\n3 _XFC f\n0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	for _, rec := range doc.Records {
		rec.Tags = nil
	}
	got, _, err := converter.Convert(doc, gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	indi := got.GetIndividual("@I1@")
	if indi == nil || len(indi.Events) != 1 {
		t.Fatalf("converted @I1@ = %+v", indi)
	}
	if adop := indi.Events[0]; adop.FamilyXRef != "" || adop.FamilyXRefTags != nil || adop.AdoptedByTags != nil {
		t.Errorf("converted ADOP = %+v; want no FamilyXRef, FamilyXRefTags or AdoptedByTags", adop)
	}
}
