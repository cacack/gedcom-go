package decoder_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestMultilineTextFieldsFold pins issue #1080: every typed field whose
// structure's payload is free text, and so may continue onto CONT (and in 5.x
// CONC) lines, holds the folded value, where it held the first line alone.
// Each case's field carries "first" continued by "second" and must decode as
// multilineFolded, with no diagnostic for the continuation line, and keep it
// through a typed write (record Tags cleared) and a second decode. The header
// fields are read views the encoder writes from Header.Tags, so for them the
// second decode checks the raw path; TestHeaderTypedWriteKeepsMultilineText
// covers the header fields the encoder writes from their typed value.
//
// TestSpecPaths sweeps every free-text structure at its shallowest path; this
// list adds the typed fields it does not reach there: the sibling owners of a
// shared structure (PHRASE, TITL, REFN.TYPE) and the attribute and family
// twins of an event field.
func TestMultilineTextFieldsFold(t *testing.T) {
	ind := func(d *gedcom.Document) *gedcom.Individual { return d.GetIndividual("@I1@") }
	fam := func(d *gedcom.Document) *gedcom.Family { return d.GetFamily("@F1@") }
	birt := func(d *gedcom.Document) *gedcom.Event { return ind(d).Events[0] }
	name := func(d *gedcom.Document) *gedcom.PersonalName { return ind(d).Names[0] }
	src := func(d *gedcom.Document) *gedcom.Source { return d.GetSource("@S1@") }
	repoLink := func(d *gedcom.Document) *gedcom.SourceRepositoryLink { return src(d).RepositoryLinks[0] }
	media := func(d *gedcom.Document) *gedcom.MediaObject { return d.GetMediaObject("@O1@") }

	tests := []struct {
		name    string
		version string
		body    string
		get     func(*gedcom.Document) string
	}{
		// EVENT_DETAIL, on an event and an attribute.
		{"Event.Cause", "7.0", "0 @I1@ INDI\n1 BIRT\n2 CAUS first\n3 CONT second",
			func(d *gedcom.Document) string { return birt(d).Cause }},
		{"Event.Cause 5.5.1 CONC", "5.5.1", "0 @I1@ INDI\n1 BIRT\n2 CAUS first\n3 CONT sec\n3 CONC ond",
			func(d *gedcom.Document) string { return birt(d).Cause }},
		{"Event.Agency", "7.0", "0 @I1@ INDI\n1 BIRT\n2 AGNC first\n3 CONT second",
			func(d *gedcom.Document) string { return birt(d).Agency }},
		{"Event.ReligiousAffiliation", "7.0", "0 @I1@ INDI\n1 BIRT\n2 RELI first\n3 CONT second",
			func(d *gedcom.Document) string { return birt(d).ReligiousAffiliation }},
		{"Event.EventTypeDetail", "7.0", "0 @I1@ INDI\n1 BIRT\n2 TYPE first\n3 CONT second",
			func(d *gedcom.Document) string { return birt(d).EventTypeDetail }},
		{"Event.AgePhrase", "7.0", "0 @I1@ INDI\n1 DEAT\n2 AGE 80y\n3 PHRASE first\n4 CONT second",
			func(d *gedcom.Document) string { return birt(d).AgePhrase }},
		{"Event.SortDatePhrase", "7.0", "0 @I1@ INDI\n1 BIRT\n2 SDATE 1900\n3 PHRASE first\n4 CONT second",
			func(d *gedcom.Document) string { return birt(d).SortDatePhrase }},
		{"Event.ParsedDate.Phrase", "7.0", "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n3 PHRASE first\n4 CONT second",
			func(d *gedcom.Document) string { return birt(d).ParsedDate.Phrase }},
		{"Event.Phone", "7.0", "0 @I1@ INDI\n1 BIRT\n2 PHON first\n3 CONT second",
			func(d *gedcom.Document) string { return birt(d).Phone[0] }},
		{"Event.UIDs", "7.0", "0 @I1@ INDI\n1 BIRT\n2 UID first\n3 CONT second",
			func(d *gedcom.Document) string { return birt(d).UIDs[0] }},
		{"Event.Address.Line1", "7.0", "0 @I1@ INDI\n1 BIRT\n2 ADDR x\n3 ADR1 first\n4 CONT second",
			func(d *gedcom.Document) string { return birt(d).Address.Line1 }},
		{"Event.Address.City", "7.0", "0 @I1@ INDI\n1 BIRT\n2 ADDR x\n3 CITY first\n4 CONT second",
			func(d *gedcom.Document) string { return birt(d).Address.City }},
		{"Event.PlaceDetail.Name", "7.0", "0 @I1@ INDI\n1 BIRT\n2 PLAC first\n3 CONT second",
			func(d *gedcom.Document) string { return birt(d).PlaceDetail.Name }},
		{"Event.PlaceDetail.Form", "7.0", "0 @I1@ INDI\n1 BIRT\n2 PLAC x\n3 FORM first\n4 CONT second",
			func(d *gedcom.Document) string { return birt(d).PlaceDetail.Form }},
		{"Event.PlaceDetail.Translations", "7.0", "0 @I1@ INDI\n1 BIRT\n2 PLAC x\n3 TRAN first\n4 CONT second\n4 LANG en",
			func(d *gedcom.Document) string { return birt(d).PlaceDetail.Translations[0].Value }},
		{"Event.PlaceDetail.ExternalIDs", "7.0", "0 @I1@ INDI\n1 BIRT\n2 PLAC x\n3 EXID first\n4 CONT second\n4 TYPE http://example.com",
			func(d *gedcom.Document) string { return birt(d).PlaceDetail.ExternalIDs[0].Value }},
		{"Event.PlaceDetail.Phonetic 5.5.1", "5.5.1", "0 @I1@ INDI\n1 BIRT\n2 PLAC x\n3 FONE first\n4 CONT second\n4 TYPE kana",
			func(d *gedcom.Document) string { return birt(d).PlaceDetail.Phonetic[0].Value }},
		{"Attribute.Cause", "7.0", "0 @I1@ INDI\n1 OCCU Farmer\n2 CAUS first\n3 CONT second",
			func(d *gedcom.Document) string { return ind(d).Attributes[0].Cause }},
		{"Attribute.TypeDetail", "7.0", "0 @I1@ INDI\n1 FACT x\n2 TYPE first\n3 CONT second",
			func(d *gedcom.Document) string { return ind(d).Attributes[0].TypeDetail }},
		{"Family Event.HusbandAgePhrase", "7.0", "0 @F1@ FAM\n1 MARR\n2 HUSB\n3 AGE 30y\n4 PHRASE first\n5 CONT second",
			func(d *gedcom.Document) string { return fam(d).Events[0].HusbandAgePhrase }},

		// Individual and its substructures.
		{"Individual.UIDs", "7.0", "0 @I1@ INDI\n1 UID first\n2 CONT second",
			func(d *gedcom.Document) string { return ind(d).UIDs[0] }},
		{"Individual.RefNumbers.Value", "7.0", "0 @I1@ INDI\n1 REFN first\n2 CONT second",
			func(d *gedcom.Document) string { return ind(d).RefNumbers[0].Value }},
		{"Individual.RefNumbers.Type", "7.0", "0 @I1@ INDI\n1 REFN x\n2 TYPE first\n3 CONT second",
			func(d *gedcom.Document) string { return ind(d).RefNumbers[0].Type }},
		{"Individual.Aliases.Phrase", "7.0", "0 @I1@ INDI\n1 ALIA @I1@\n2 PHRASE first\n3 CONT second",
			func(d *gedcom.Document) string { return ind(d).Aliases[0].Phrase }},
		{"Individual.SexDetail.Phrase", "7.0", "0 @I1@ INDI\n1 SEX M\n2 PHRASE first\n3 CONT second",
			func(d *gedcom.Document) string { return ind(d).SexDetail.Phrase }},
		{"FamilyLink.PedigreePhrase", "7.0", "0 @I1@ INDI\n1 FAMC @F1@\n2 PEDI OTHER\n3 PHRASE first\n4 CONT second\n0 @F1@ FAM\n1 CHIL @I1@",
			func(d *gedcom.Document) string { return ind(d).ChildInFamilies[0].PedigreePhrase }},
		{"Association.Phrase", "7.0", "0 @I1@ INDI\n1 ASSO @I1@\n2 PHRASE first\n3 CONT second\n2 ROLE FRIEND",
			func(d *gedcom.Document) string { return ind(d).Associations[0].Phrase }},
		{"Association.Role 5.5.1 RELA", "5.5.1", "0 @I1@ INDI\n1 ASSO @I1@\n2 RELA first\n3 CONT second",
			func(d *gedcom.Document) string { return ind(d).Associations[0].Role }},
		{"PersonalName.Given", "7.0", "0 @I1@ INDI\n1 NAME A /B/\n2 GIVN first\n3 CONT second",
			func(d *gedcom.Document) string { return name(d).Given }},
		{"PersonalName.Nickname", "7.0", "0 @I1@ INDI\n1 NAME A /B/\n2 NICK first\n3 CONT second",
			func(d *gedcom.Document) string { return name(d).Nickname }},
		{"PersonalName.TypePhrase", "7.0", "0 @I1@ INDI\n1 NAME A /B/\n2 TYPE OTHER\n3 PHRASE first\n4 CONT second",
			func(d *gedcom.Document) string { return name(d).TypePhrase }},
		{"Transliteration.Given", "7.0", "0 @I1@ INDI\n1 NAME A /B/\n2 TRAN A /B/\n3 LANG en\n3 GIVN first\n4 CONT second",
			func(d *gedcom.Document) string { return name(d).Transliterations[0].Given }},
		{"NameVariation.Value 5.5.1", "5.5.1", "0 @I1@ INDI\n1 NAME A /B/\n2 ROMN first\n3 CONT second\n3 TYPE romaji",
			func(d *gedcom.Document) string { return name(d).Romanized[0].Value }},
		{"NameVariation.Type 5.5.1", "5.5.1", "0 @I1@ INDI\n1 NAME A /B/\n2 FONE x\n3 TYPE first\n4 CONT second",
			func(d *gedcom.Document) string { return name(d).Phonetic[0].Type }},
		{"LDSOrdinance.Temple", "7.0", "0 @I1@ INDI\n1 BAPL\n2 TEMP first\n3 CONT second",
			func(d *gedcom.Document) string { return ind(d).LDSOrdinances[0].Temple }},
		{"LDSOrdinance.Place 5.5.1", "5.5.1", "0 @I1@ INDI\n1 BAPL\n2 PLAC first\n3 CONT second",
			func(d *gedcom.Document) string { return ind(d).LDSOrdinances[0].Place }},
		{"MediaLink.Title", "5.5.1", "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n3 FORM jpg\n2 TITL first\n3 CONT second",
			func(d *gedcom.Document) string { return ind(d).Media[0].Title }},

		// Family.
		{"Family.HusbandPhrase", "7.0", "0 @F1@ FAM\n1 HUSB @VOID@\n2 PHRASE first\n3 CONT second",
			func(d *gedcom.Document) string { return fam(d).HusbandPhrase }},
		{"Family.UIDs", "7.0", "0 @F1@ FAM\n1 UID first\n2 CONT second",
			func(d *gedcom.Document) string { return fam(d).UIDs[0] }},

		// Source, repository, submitter, submission, media.
		{"Source.Abbreviation", "7.0", "0 @S1@ SOUR\n1 ABBR first\n2 CONT second",
			func(d *gedcom.Document) string { return src(d).Abbreviation }},
		{"Source.Data.Agency", "7.0", "0 @S1@ SOUR\n1 DATA\n2 AGNC first\n3 CONT second",
			func(d *gedcom.Document) string { return src(d).Data.Agency }},
		{"SourceDataEvent.DatePhrase", "7.0", "0 @S1@ SOUR\n1 DATA\n2 EVEN BIRT\n3 DATE FROM 1900\n4 PHRASE first\n5 CONT second",
			func(d *gedcom.Document) string { return src(d).Data.Events[0].DatePhrase }},
		{"SourceRepositoryLink.CallNumbers", "7.0", "0 @S1@ SOUR\n1 REPO @VOID@\n2 CALN first\n3 CONT second",
			func(d *gedcom.Document) string { return repoLink(d).CallNumbers[0].Value }},
		{"CallNumber.MediaPhrase", "7.0", "0 @S1@ SOUR\n1 REPO @VOID@\n2 CALN x\n3 MEDI OTHER\n4 PHRASE first\n5 CONT second",
			func(d *gedcom.Document) string { return repoLink(d).CallNumbers[0].MediaPhrase }},
		{"Repository.Name", "7.0", "0 @R1@ REPO\n1 NAME first\n2 CONT second",
			func(d *gedcom.Document) string { return d.GetRepository("@R1@").Name }},
		{"Repository.Address.Country", "7.0", "0 @R1@ REPO\n1 NAME x\n1 ADDR x\n2 CTRY first\n3 CONT second",
			func(d *gedcom.Document) string { return d.GetRepository("@R1@").Address.Country }},
		{"Submitter.Name", "7.0", "0 @U1@ SUBM\n1 NAME first\n2 CONT second",
			func(d *gedcom.Document) string { return d.GetSubmitter("@U1@").Name }},
		{"Submitter.Email", "7.0", "0 @U1@ SUBM\n1 NAME x\n1 EMAIL first\n2 CONT second",
			func(d *gedcom.Document) string { return d.GetSubmitter("@U1@").Email[0] }},
		{"Submission.FamilyFileName", "5.5.1", "0 @N1@ SUBN\n1 FAMF first\n2 CONT second",
			func(d *gedcom.Document) string { return d.GetSubmission("@N1@").FamilyFileName }},
		{"Submission.DescendantGenerations", "5.5.1", "0 @N1@ SUBN\n1 DESC first\n2 CONT second",
			func(d *gedcom.Document) string { return d.GetSubmission("@N1@").DescendantGenerations }},
		{"MediaObject.Title 5.5", "5.5", "0 @O1@ OBJE\n1 FORM jpg\n1 TITL first\n2 CONT second\n1 BLOB\n2 CONT x",
			func(d *gedcom.Document) string { return media(d).Title }},
		{"MediaFile.Title", "7.0", "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n2 TITL first\n3 CONT second",
			func(d *gedcom.Document) string { return media(d).Files[0].Title }},

		// Header.
		{"Header.Copyright", "7.0", "1 COPR first\n2 CONT second", func(d *gedcom.Document) string { return d.Header.Copyright }},
		{"Header.Destination", "7.0", "1 DEST first\n2 CONT second", func(d *gedcom.Document) string { return d.Header.Destination }},
		{"Header.SourceSystem", "7.0", "1 SOUR first\n2 CONT second", func(d *gedcom.Document) string { return d.Header.SourceSystem }},
		{"Header.SourceName", "7.0", "1 SOUR x\n2 NAME first\n3 CONT second", func(d *gedcom.Document) string { return d.Header.SourceName }},
		{"Header.SourceVersion", "7.0", "1 SOUR x\n2 VERS first\n3 CONT second", func(d *gedcom.Document) string { return d.Header.SourceVersion }},
		{"Header.SourceCorporation", "7.0", "1 SOUR x\n2 CORP first\n3 CONT second",
			func(d *gedcom.Document) string { return d.Header.SourceCorporation.Name }},
		{"Header.SourceCorporation.Phone", "7.0", "1 SOUR x\n2 CORP x\n3 PHON first\n4 CONT second",
			func(d *gedcom.Document) string { return d.Header.SourceCorporation.Phone[0] }},
		{"Header.SourceData", "7.0", "1 SOUR x\n2 DATA first\n3 CONT second",
			func(d *gedcom.Document) string { return d.Header.SourceData.Name }},
		{"Header.PlaceForm", "7.0", "1 PLAC\n2 FORM first\n3 CONT second", func(d *gedcom.Document) string { return d.Header.PlaceForm }},
		{"Header.Copyright 5.5.1 CONC", "5.5.1", "1 COPR first\n2 CONT sec\n2 CONC ond",
			func(d *gedcom.Document) string { return d.Header.Copyright }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := multilineDoc(tt.version, tt.body)
			result, err := decoder.DecodeWithDiagnostics(strings.NewReader(input), nil)
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			if got := tt.get(result.Document); got != multilineFolded {
				t.Errorf("decoded %q, want %q\n%s", got, multilineFolded, input)
			}
			for _, diag := range result.Diagnostics {
				if strings.Contains(diag.Message, "CONT") || strings.Contains(diag.Message, "CONC") {
					t.Errorf("diagnostic for a continuation line: %v", diag)
				}
			}

			for _, record := range result.Document.Records {
				record.Tags = nil
			}
			var buf bytes.Buffer
			if err := encoder.Encode(&buf, result.Document); err != nil {
				t.Fatalf("Encode() error = %v", err)
			}
			again, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
			if err != nil {
				t.Fatalf("re-Decode() error = %v\n%s", err, buf.String())
			}
			if got := tt.get(again); got != multilineFolded {
				t.Errorf("after a typed write, decoded %q, want %q\n%s", got, multilineFolded, buf.String())
			}
		})
	}
}

// TestHeaderTypedWriteKeepsMultilineText covers the header text fields the
// encoder writes from their typed value on a hand-built header: a line break
// is written as CONT and decodes back whole (#1080).
func TestHeaderTypedWriteKeepsMultilineText(t *testing.T) {
	doc := &gedcom.Document{Header: &gedcom.Header{
		Version:      gedcom.Version70,
		SourceSystem: "first\nsecond",
		PlaceForm:    "first\nsecond",
	}}
	var buf bytes.Buffer
	if err := encoder.Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	got, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got.Header.SourceSystem != multilineFolded {
		t.Errorf("SourceSystem = %q, want %q\n%s", got.Header.SourceSystem, multilineFolded, buf.String())
	}
	if got.Header.PlaceForm != multilineFolded {
		t.Errorf("PlaceForm = %q, want %q\n%s", got.Header.PlaceForm, multilineFolded, buf.String())
	}
}

// multilineFolded is the value every TestMultilineTextFieldsFold field
// continues over its lines.
const multilineFolded = "first\nsecond"

// multilineDoc wraps body in a document declaring version. A body starting
// at level 1 is the header's; any other is records after it.
func multilineDoc(version, body string) string {
	head := "0 HEAD\n1 GEDC\n2 VERS " + version + "\n"
	if version != "7.0" {
		head += "2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n"
	}
	return head + body + "\n0 TRLR\n"
}
