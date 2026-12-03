package converter_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/converter"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// nameVariationInput is a 5.5.1 file with FONE and ROMN under INDI.NAME
// (with TYPE and name pieces beneath them) and under a PLAC.
const nameVariationInput = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
	"0 @I1@ INDI\n" +
	"1 NAME 山田 /太郎/\n" +
	"2 GIVN 太郎\n" +
	"2 FONE やまだ /たろう/\n3 TYPE kana\n3 SURN やまだ\n" +
	"2 ROMN Yamada /Taro/\n3 TYPE romaji\n3 SURN Yamada\n" +
	"1 BIRT\n2 PLAC 東京\n3 ROMN Tokyo\n4 TYPE romaji\n" +
	"0 @I2@ INDI\n1 NAME John /Doe/\n" +
	"0 TRLR\n"

// convertAndEncode converts doc to target and encodes the result with
// default options, so a decoded record is written from its Record.Tags.
func convertAndEncode(t *testing.T, doc *gedcom.Document, target gedcom.Version) (*gedcom.Document, *gedcom.ConversionReport, string) {
	t.Helper()
	converted, report, err := converter.Convert(doc, target)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	var buf bytes.Buffer
	if err := encoder.Encode(&buf, converted); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return converted, report, buf.String()
}

// TestConvertDropsNameVariations pins issue #694: a 5.5.1 -> 5.5 conversion
// removes FONE and ROMN, which 5.5 does not define, from Record.Tags and the
// typed names, and reports each as data loss, while the rest of the name is
// kept. (To 7.0 they become TRAN: TestConvertMapsNameVariationsToTRAN.)
func TestConvertDropsNameVariations(t *testing.T) {
	for _, target := range []gedcom.Version{gedcom.Version55} {
		t.Run("decoded/"+target.String(), func(t *testing.T) {
			doc, err := decoder.Decode(bytes.NewReader([]byte(nameVariationInput)))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if name := doc.GetIndividual("@I1@").Names[0]; len(name.Phonetic) != 1 || len(name.Romanized) != 1 {
				t.Fatalf("decoded name variations = %d FONE, %d ROMN, want 1 each", len(name.Phonetic), len(name.Romanized))
			}

			converted, report, out := convertAndEncode(t, doc, target)
			written := recordLineTags(out)
			for _, tag := range []string{"FONE", "ROMN"} {
				if written[tag] {
					t.Errorf("output writes %s:\n%s", tag, out)
				}
				if !hasDataLoss(report, tag+" tags", "@I1@") {
					t.Errorf("%s tags not reported for @I1@", tag)
				}
				if hasDataLoss(report, tag+" tags", "@I2@") {
					t.Errorf("%s tags reported for @I2@, which has none", tag)
				}
			}
			if !hasDropped(report, "FONE") || !hasDropped(report, "ROMN") {
				t.Errorf("Dropped notes = %+v, want FONE and ROMN", report.Dropped)
			}
			for _, tag := range []string{"NAME", "GIVN", "PLAC"} {
				if !written[tag] {
					t.Errorf("output lost %s:\n%s", tag, out)
				}
			}
			name := converted.GetIndividual("@I1@").Names[0]
			if len(name.Phonetic) != 0 || len(name.Romanized) != 0 {
				t.Errorf("converted name keeps Phonetic %v, Romanized %v; want both empty", name.Phonetic, name.Romanized)
			}
			if src := doc.GetIndividual("@I1@").Names[0]; len(src.Phonetic) != 1 || len(src.Romanized) != 1 {
				t.Error("Convert changed the source document's entity")
			}
		})
	}

	for _, target := range []gedcom.Version{gedcom.Version55} {
		t.Run("entity-only/"+target.String(), func(t *testing.T) {
			name := &gedcom.PersonalName{
				Full:      "Yamada /Taro/",
				Phonetic:  []*gedcom.NameVariation{{Value: "やまだ /たろう/", Type: "kana"}},
				Romanized: []*gedcom.NameVariation{{Value: "Yamada /Taro/", Type: "romaji"}},
			}
			place := &gedcom.PlaceDetail{
				Name:      "東京",
				Phonetic:  []*gedcom.PlaceVariation{{Value: "とうきょう", Type: "kana"}},
				Romanized: []*gedcom.PlaceVariation{{Value: "Tokyo", Type: "romaji"}},
			}
			indi := &gedcom.Individual{
				XRef:   "@I1@",
				Names:  []*gedcom.PersonalName{name},
				Events: []*gedcom.Event{{Type: gedcom.EventBirth, PlaceDetail: place}},
			}
			record := &gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: indi}
			doc := &gedcom.Document{
				Header:  &gedcom.Header{Version: gedcom.Version551},
				Records: []*gedcom.Record{record},
				XRefMap: map[string]*gedcom.Record{"@I1@": record},
			}

			converted, report, out := convertAndEncode(t, doc, target)
			written := recordLineTags(out)
			for _, tag := range []string{"FONE", "ROMN"} {
				if written[tag] {
					t.Errorf("output writes %s:\n%s", tag, out)
				}
				if !hasDataLoss(report, tag+" tags", "@I1@") {
					t.Errorf("%s tags not reported for @I1@", tag)
				}
			}
			got := converted.GetIndividual("@I1@").Names[0]
			if len(got.Phonetic) != 0 || len(got.Romanized) != 0 {
				t.Errorf("converted name keeps Phonetic %v, Romanized %v; want both empty", got.Phonetic, got.Romanized)
			}
			if got.Full != "Yamada /Taro/" {
				t.Errorf("converted name Full = %q, want it kept", got.Full)
			}
			gotPlace := converted.GetIndividual("@I1@").Events[0].PlaceDetail
			if len(gotPlace.Phonetic) != 0 || len(gotPlace.Romanized) != 0 || gotPlace.Name != "東京" {
				t.Errorf("converted place = %+v; want Name kept, Phonetic and Romanized empty", gotPlace)
			}
			if len(name.Phonetic) != 1 || len(name.Romanized) != 1 || len(place.Phonetic) != 1 || len(place.Romanized) != 1 {
				t.Error("Convert changed the source document's entity")
			}
		})
	}
}

// TestConvertKeepsNameVariationsFor551 checks that a conversion to 5.5.1,
// which defines FONE and ROMN, keeps them.
func TestConvertKeepsNameVariationsFor551(t *testing.T) {
	input := "0 HEAD\n1 GEDC\n2 VERS 5.5\n0 @I1@ INDI\n1 NAME Yamada /Taro/\n2 ROMN Yamada Taro\n3 TYPE romaji\n0 TRLR\n"
	doc, err := decoder.Decode(bytes.NewReader([]byte(input)))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	_, report, out := convertAndEncode(t, doc, gedcom.Version551)
	if !recordLineTags(out)["ROMN"] {
		t.Errorf("5.5 -> 5.5.1 output lost ROMN:\n%s", out)
	}
	if hasDataLoss(report, "ROMN tags", "@I1@") {
		t.Error("ROMN reported as data loss on a conversion to 5.5.1")
	}
}

// TestConvertDropsNameVariationsFromOtherSources checks the paths whose
// source does not define FONE/ROMN either, for a nonconforming file that
// carries them: 7.0 -> 5.5 drops and reports them too, and 5.5 -> 7.0 maps
// them to TRAN as 5.5.1 -> 7.0 does.
func TestConvertDropsNameVariationsFromOtherSources(t *testing.T) {
	tests := []struct {
		vers   string
		target gedcom.Version
	}{
		{"7.0", gedcom.Version55},
	}
	for _, tt := range tests {
		t.Run(tt.vers+"->"+tt.target.String(), func(t *testing.T) {
			input := "0 HEAD\n1 GEDC\n2 VERS " + tt.vers + "\n0 @I1@ INDI\n1 NAME Yamada /Taro/\n2 ROMN Yamada Taro\n3 TYPE romaji\n0 TRLR\n"
			doc, err := decoder.Decode(bytes.NewReader([]byte(input)))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			_, report, out := convertAndEncode(t, doc, tt.target)
			if recordLineTags(out)["ROMN"] {
				t.Errorf("output writes ROMN:\n%s", out)
			}
			if !hasDataLoss(report, "ROMN tags", "@I1@") {
				t.Error("ROMN tags not reported for @I1@")
			}
		})
	}

	t.Run("5.5->7.0", func(t *testing.T) {
		input := "0 HEAD\n1 GEDC\n2 VERS 5.5\n0 @I1@ INDI\n1 NAME Yamada /Taro/\n2 ROMN Yamada Taro\n3 TYPE romaji\n0 TRLR\n"
		doc, err := decoder.Decode(bytes.NewReader([]byte(input)))
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		_, report, out := convertAndEncode(t, doc, gedcom.Version70)
		if !strings.Contains(out, "2 TRAN Yamada Taro\n3 LANG ja-Latn\n") {
			t.Errorf("output lacks the TRAN:\n%s", out)
		}
		if len(report.DataLoss) != 0 {
			t.Errorf("DataLoss = %+v, want none", report.DataLoss)
		}
	})

	t.Run("entity-only/7.0->5.5", func(t *testing.T) {
		name := &gedcom.PersonalName{Full: "Yamada /Taro/", Romanized: []*gedcom.NameVariation{{Value: "Yamada Taro"}}}
		indi := &gedcom.Individual{XRef: "@I1@", Names: []*gedcom.PersonalName{name}}
		record := &gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: indi}
		doc := &gedcom.Document{
			Header:  &gedcom.Header{Version: gedcom.Version70},
			Records: []*gedcom.Record{record},
			XRefMap: map[string]*gedcom.Record{"@I1@": record},
		}
		converted, report, _ := convertAndEncode(t, doc, gedcom.Version55)
		if got := converted.GetIndividual("@I1@").Names[0].Romanized; len(got) != 0 {
			t.Errorf("converted name keeps Romanized %v; want empty", got)
		}
		if !hasDataLoss(report, "ROMN tags", "@I1@") {
			t.Error("ROMN tags not reported for @I1@")
		}
	})
}

// TestConvertNameVariationReportOrder checks that on a conversion to 7.0 no
// transform reports a change inside a FONE/ROMN block that is then removed,
// and that the drop names the record by its normalized XRef. The ROMN's TYPE
// names no language, so it is removed rather than mapped.
func TestConvertNameVariationReportOrder(t *testing.T) {
	input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n" +
		"0 @N1@ NOTE shared\n" +
		"0 @i-1@ INDI\n1 NAME Yamada /Taro/\n" +
		"2 ROMN Yamada /Taro/\n3 TYPE hepburn\n3 NOTE @N1@\n3 NOTE some long\n4 CONC  text\n" +
		"0 TRLR\n"
	doc, err := decoder.Decode(bytes.NewReader([]byte(input)))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	_, report, out := convertAndEncode(t, doc, gedcom.Version70)
	if recordLineTags(out)["ROMN"] {
		t.Errorf("output writes ROMN:\n%s", out)
	}
	for _, typ := range []string{"CONC_REMOVED", "NOTE_POINTER_TO_SNOTE"} {
		if got := transformationCount(report, typ); got != 0 {
			t.Errorf("%s count = %d, want 0 (the only one is inside the dropped ROMN)", typ, got)
		}
	}
	for _, note := range report.Normalized {
		if note.Original == "some long" {
			t.Errorf("Normalized note %+v describes text inside the dropped ROMN", note)
		}
	}
	if !hasDataLoss(report, "ROMN tags", "@I_1@") {
		t.Errorf("ROMN tags not reported under the normalized XRef @I_1@; DataLoss = %+v", report.DataLoss)
	}
}

// TestConvertDropsCorpusNameVariations runs the conversion on the corpus file
// that carries ROMN and FONE under a second NAME.
func TestConvertDropsCorpusNameVariations(t *testing.T) {
	input, err := os.ReadFile("../testdata/edge-cases/structural-edge-cases.ged")
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []gedcom.Version{gedcom.Version70, gedcom.Version55} {
		t.Run(target.String(), func(t *testing.T) {
			doc, err := decoder.Decode(bytes.NewReader(input))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			_, report, out := convertAndEncode(t, doc, target)
			written := recordLineTags(out)
			for _, tag := range []string{"FONE", "ROMN"} {
				if written[tag] {
					t.Errorf("output writes %s", tag)
				}
				if !hasDataLoss(report, tag+" tags", "@I8@") {
					t.Errorf("%s tags not reported for @I8@", tag)
				}
			}
		})
	}
}

func hasDropped(report *gedcom.ConversionReport, original string) bool {
	for _, note := range report.Dropped {
		if note.Original == original {
			return true
		}
	}
	return false
}

// TestConvertMapsNameVariationsToTRAN pins issue #1042: on a conversion to
// 7.0, a FONE or ROMN whose TYPE names a language becomes a TRAN with that
// LANG, in Record.Tags and the typed fields, keeping its name pieces.
func TestConvertMapsNameVariationsToTRAN(t *testing.T) {
	wantLines := []string{
		"2 TRAN やまだ /たろう/\n3 LANG ja-Hrkt\n3 SURN やまだ\n",
		"2 TRAN Yamada /Taro/\n3 LANG ja-Latn\n3 SURN Yamada\n",
		"3 TRAN Tokyo\n4 LANG ja-Latn\n",
	}
	doc, err := decoder.Decode(bytes.NewReader([]byte(nameVariationInput)))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	converted, report, out := convertAndEncode(t, doc, gedcom.Version70)
	for _, want := range wantLines {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	written := recordLineTags(out)
	if written["FONE"] || written["ROMN"] || written["TYPE"] {
		t.Errorf("output keeps FONE, ROMN or their TYPE:\n%s", out)
	}
	if len(report.DataLoss) != 0 || len(report.Dropped) != 0 {
		t.Errorf("DataLoss = %+v, Dropped = %+v; want none", report.DataLoss, report.Dropped)
	}
	if got := transformationCount(report, "NAME_VARIATION_TO_TRAN"); got != 3 {
		t.Errorf("NAME_VARIATION_TO_TRAN count = %d, want 3", got)
	}
	normalized := 0
	for _, note := range report.Normalized {
		if note.Original == "ROMN (TYPE romaji)" && note.Result == "TRAN (LANG ja-Latn)" ||
			note.Original == "FONE (TYPE kana)" && note.Result == "TRAN (LANG ja-Hrkt)" {
			normalized++
		}
	}
	if normalized != 3 {
		t.Errorf("Normalized notes = %+v, want 3 FONE/ROMN -> TRAN", report.Normalized)
	}
	for _, issue := range report.ValidationIssues {
		if strings.Contains(issue, "TRAN") || strings.Contains(issue, "LANG") {
			t.Errorf("validation issue %q", issue)
		}
	}

	indi := converted.GetIndividual("@I1@")
	name := indi.Names[0]
	wantTrans := []*gedcom.Transliteration{
		{Value: "やまだ /たろう/", Language: "ja-Hrkt", Surname: "やまだ"},
		{Value: "Yamada /Taro/", Language: "ja-Latn", Surname: "Yamada"},
	}
	if len(name.Phonetic) != 0 || len(name.Romanized) != 0 || len(name.Transliterations) != len(wantTrans) {
		t.Fatalf("converted name = %+v; want no variations and %d transliterations", name, len(wantTrans))
	}
	for i, want := range wantTrans {
		if *name.Transliterations[i] != *want {
			t.Errorf("Transliterations[%d] = %+v, want %+v", i, name.Transliterations[i], want)
		}
	}
	place := indi.Events[0].PlaceDetail
	if len(place.Romanized) != 0 || len(place.Translations) != 1 || *place.Translations[0] != (gedcom.PlaceTranslation{Value: "Tokyo", Language: "ja-Latn"}) {
		t.Errorf("converted place = %+v; want the ROMN as a ja-Latn translation", place)
	}
	if src := doc.GetIndividual("@I1@").Names[0]; len(src.Phonetic) != 1 || len(src.Transliterations) != 0 {
		t.Error("Convert changed the source document's entity")
	}
	redecoded, err := decoder.Decode(strings.NewReader(out))
	if err != nil {
		t.Fatalf("decode output: %v", err)
	}
	if got := redecoded.GetIndividual("@I1@").Names[0].Transliterations; len(got) != 2 || got[1].Language != "ja-Latn" {
		t.Errorf("re-decoded transliterations = %+v", got)
	}
}

// TestConvertNameVariationLanguages checks the TYPE -> LANG table for each
// 5.5.1 TYPE (any case) and that a user-defined TYPE, or none, is dropped.
func TestConvertNameVariationLanguages(t *testing.T) {
	tests := []struct {
		tag, typ, wantLang string // wantLang empty: dropped
	}{
		{"FONE", "hangul", "ko-Hang"},
		{"FONE", "kana", "ja-Hrkt"},
		{"ROMN", "pinyin", "zh-Latn-pinyin"},
		{"ROMN", "romaji", "ja-Latn"},
		{"ROMN", "wadegiles", "zh-Latn-wadegile"},
		{"ROMN", " Pinyin ", "zh-Latn-pinyin"},
		{"ROMN", "hepburn", ""},
		{"FONE", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.tag+"/"+tt.typ, func(t *testing.T) {
			typeLine := ""
			if tt.typ != "" {
				typeLine = "3 TYPE " + tt.typ + "\n"
			}
			input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n1 NAME 李 /明/\n2 " + tt.tag + " Li /Ming/\n" + typeLine + "0 TRLR\n"
			_, report, out := convertAndEncode(t, decodeString(t, input), gedcom.Version70)
			if tt.wantLang == "" {
				if recordLineTags(out)["TRAN"] || recordLineTags(out)[tt.tag] {
					t.Errorf("output keeps the variation:\n%s", out)
				}
				if !hasDataLoss(report, tt.tag+" tags", "@I1@") || !hasDropped(report, tt.tag) {
					t.Errorf("%s not reported as dropped; report = %+v", tt.tag, report)
				}
				return
			}
			if want := "2 TRAN Li /Ming/\n3 LANG " + tt.wantLang + "\n"; !strings.Contains(out, want) {
				t.Errorf("output lacks %q:\n%s", want, out)
			}
			if len(report.DataLoss) != 0 {
				t.Errorf("DataLoss = %+v, want none", report.DataLoss)
			}
		})
	}
}

// TestConvertNameVariationDropsPerOccurrence checks that each variation
// whose TYPE names no language gets its own Dropped note, while its record
// is listed once in the DataLoss item.
func TestConvertNameVariationDropsPerOccurrence(t *testing.T) {
	input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @I1@ INDI\n1 NAME Yamada /Taro/\n" +
		"2 ROMN Yamada Taro\n3 TYPE hepburn\n2 ROMN Jamada Taro\n3 TYPE kunrei\n2 ROMN Yamada /Taro/\n3 TYPE romaji\n" +
		"0 TRLR\n"
	_, report, out := convertAndEncode(t, decodeString(t, input), gedcom.Version70)
	dropped := 0
	for _, note := range report.Dropped {
		if note.Original == "ROMN" {
			dropped++
		}
	}
	if dropped != 2 {
		t.Errorf("ROMN Dropped notes = %d, want 2: %+v", dropped, report.Dropped)
	}
	if len(report.DataLoss) != 1 || len(report.DataLoss[0].AffectedRecords) != 1 {
		t.Errorf("DataLoss = %+v, want one ROMN tags item naming @I1@ once", report.DataLoss)
	}
	if strings.Count(out, " TRAN ") != 1 {
		t.Errorf("output should carry only the romaji ROMN as TRAN:\n%s", out)
	}
}

// TestConvertNameVariationSubordinates checks what a mapped variation keeps
// beneath its TRAN: the name pieces and extensions, but not the NOTE and SOUR
// 7.0's TRAN does not define, which are reported per occurrence. A
// variation where 7.0 has no TRAN (a submitter's NAME) is dropped.
func TestConvertNameVariationSubordinates(t *testing.T) {
	input := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 @S1@ SOUR\n1 TITL Source\n" +
		"0 @I1@ INDI\n1 NAME 王 /小明/\n" +
		"2 ROMN Wang /Xiaoming/\n3 TYPE pinyin\n3 GIVN Xiaoming\n3 _CUSTOM kept\n3 NOTE a note\n4 CONC  continued\n3 SOUR @S1@\n4 PAGE 1\n" +
		"0 @U1@ SUBM\n1 NAME Submitter\n2 ROMN Submitter\n3 TYPE romaji\n" +
		"0 TRLR\n"
	_, report, out := convertAndEncode(t, decodeString(t, input), gedcom.Version70)
	if want := "2 TRAN Wang /Xiaoming/\n3 LANG zh-Latn-pinyin\n3 GIVN Xiaoming\n3 _CUSTOM kept\n0 "; !strings.Contains(out, want) {
		t.Errorf("output lacks %q:\n%s", want, out)
	}
	for _, sub := range []string{"NOTE", "SOUR"} {
		if !hasDataLoss(report, "ROMN."+sub+" structures", "@I1@") || !hasDropped(report, sub) {
			t.Errorf("ROMN.%s not reported; report = %+v", sub, report)
		}
	}
	if got := transformationCount(report, "CONC_REMOVED"); got != 0 {
		t.Errorf("CONC_REMOVED count = %d, want 0 (the only CONC is in the dropped NOTE)", got)
	}
	if !hasDataLoss(report, "ROMN tags", "@U1@") || hasDataLoss(report, "ROMN tags", "@I1@") {
		t.Errorf("ROMN tags DataLoss = %+v, want @U1@ only", report.DataLoss)
	}
	for _, note := range report.Dropped {
		if note.Original == "ROMN" && !strings.Contains(note.Reason, "no TRAN there") {
			t.Errorf("submitter ROMN Dropped reason = %q, want it to say 7.0 has no TRAN there", note.Reason)
		}
	}
}

// TestConvertMapsEntityOnlyNameVariations checks that a record built in code
// without Tags is mapped and reported from its typed fields.
func TestConvertMapsEntityOnlyNameVariations(t *testing.T) {
	name := &gedcom.PersonalName{
		Full:      "Yamada /Taro/",
		Phonetic:  []*gedcom.NameVariation{nil, {Value: "やまだ /たろう/", Type: "kana", Given: "たろう"}},
		Romanized: []*gedcom.NameVariation{{Value: "Yamada Taro", Type: "hepburn"}},
	}
	place := &gedcom.PlaceDetail{
		Name:      "東京",
		Phonetic:  []*gedcom.PlaceVariation{nil, {Value: "とうきょう", Type: "custom"}},
		Romanized: []*gedcom.PlaceVariation{{Value: "Tokyo", Type: "romaji"}},
	}
	indi := &gedcom.Individual{
		XRef:   "@I1@",
		Names:  []*gedcom.PersonalName{nil, name},
		Events: []*gedcom.Event{{Type: gedcom.EventBirth, PlaceDetail: place}},
	}
	record := &gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: indi}
	doc := &gedcom.Document{
		Header:  &gedcom.Header{Version: gedcom.Version551},
		Records: []*gedcom.Record{record},
		XRefMap: map[string]*gedcom.Record{"@I1@": record},
	}
	converted, report, out := convertAndEncode(t, doc, gedcom.Version70)
	for _, want := range []string{"2 TRAN やまだ /たろう/\n3 LANG ja-Hrkt\n3 GIVN たろう\n", "3 TRAN Tokyo\n4 LANG ja-Latn\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	got := converted.GetIndividual("@I1@")
	if n := got.Names[1]; len(n.Phonetic) != 0 || len(n.Romanized) != 0 || len(n.Transliterations) != 1 {
		t.Errorf("converted name = %+v", n)
	}
	if p := got.Events[0].PlaceDetail; len(p.Phonetic) != 0 || len(p.Romanized) != 0 || len(p.Translations) != 1 {
		t.Errorf("converted place = %+v", p)
	}
	for _, tag := range []string{"FONE", "ROMN"} {
		if !hasDataLoss(report, tag+" tags", "@I1@") {
			t.Errorf("%s tags not reported; DataLoss = %+v", tag, report.DataLoss)
		}
	}
	if got := transformationCount(report, "NAME_VARIATION_TO_TRAN"); got != 2 {
		t.Errorf("NAME_VARIATION_TO_TRAN count = %d, want 2", got)
	}
}
