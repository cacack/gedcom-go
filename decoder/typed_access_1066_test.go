package decoder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1066: the standard structures still reachable only through
// Record.Tags after #1021.

const head55 = "0 HEAD\n1 GEDC\n2 VERS 5.5\n2 FORM LINEAGE-LINKED\n1 CHAR ASCII\n"

func TestAliasAndInterestsTyped(t *testing.T) {
	for name, head := range map[string]string{"5.5": head55, "5.5.1": head551, "7.0": head70} {
		t.Run(name, func(t *testing.T) {
			indi := decodeIndividual(t, head+
				"0 @I1@ INDI\n1 ALIA @I2@\n1 ALIA Bob Andrews\n1 ANCI @U1@\n1 DESI @U1@\n1 DESI @U2@\n"+
				"0 @I2@ INDI\n0 @U1@ SUBM\n1 NAME A\n0 @U2@ SUBM\n1 NAME B\n0 TRLR\n")
			wantAliases := []*gedcom.Alias{{IndividualXRef: "@I2@"}, {IndividualXRef: "Bob Andrews"}}
			if !reflect.DeepEqual(indi.Aliases, wantAliases) {
				t.Errorf("Aliases = %+v, want %+v", indi.Aliases, wantAliases)
			}
			if !reflect.DeepEqual(indi.AncestorInterestXRefs, []string{"@U1@"}) {
				t.Errorf("AncestorInterestXRefs = %v, want [@U1@]", indi.AncestorInterestXRefs)
			}
			if !reflect.DeepEqual(indi.DescendantInterestXRefs, []string{"@U1@", "@U2@"}) {
				t.Errorf("DescendantInterestXRefs = %v, want [@U1@ @U2@]", indi.DescendantInterestXRefs)
			}
		})
	}
}

func TestAliasPhraseTyped(t *testing.T) {
	indi := decodeIndividual(t, head70+"0 @I1@ INDI\n1 ALIA @VOID@\n2 PHRASE Bob's second wife\n0 TRLR\n")
	want := []*gedcom.Alias{{IndividualXRef: "@VOID@", Phrase: "Bob's second wife"}}
	if !reflect.DeepEqual(indi.Aliases, want) {
		t.Errorf("Aliases = %+v, want %+v", indi.Aliases, want)
	}
}

func TestLDSOrdinanceCitationsTyped(t *testing.T) {
	for name, head := range map[string]string{"5.5": head55, "5.5.1": head551, "7.0": head70} {
		t.Run(name, func(t *testing.T) {
			indi := decodeIndividual(t, head+
				"0 @I1@ INDI\n1 BAPL\n2 DATE 1 JAN 1950\n2 SOUR @S1@\n3 PAGE p. 4\n2 SOUR @S2@\n0 @S1@ SOUR\n0 @S2@ SOUR\n0 TRLR\n")
			cites := indi.LDSOrdinances[0].SourceCitations
			if len(cites) != 2 || cites[0].SourceXRef != "@S1@" || cites[0].Page != "p. 4" || cites[1].SourceXRef != "@S2@" {
				t.Errorf("SourceCitations = %+v, want @S1@ (p. 4) and @S2@", cites)
			}
		})
	}
}

func TestInitiatoryOrdinanceTyped(t *testing.T) {
	indi := decodeIndividual(t, head70+
		"0 @I1@ INDI\n1 INIL\n2 DATE 1 JAN 1950\n2 TEMP SLAKE\n2 PLAC Salt Lake City\n"+
		"2 STAT COMPLETED\n3 DATE 2 JAN 1950\n2 NOTE An inline note\n2 SOUR @S1@\n0 @S1@ SOUR\n0 TRLR\n")
	if len(indi.LDSOrdinances) != 1 {
		t.Fatalf("LDSOrdinances = %+v, want the INIL", indi.LDSOrdinances)
	}
	ord := indi.LDSOrdinances[0]
	if ord.Type != gedcom.LDSInitiatory || ord.Date != "1 JAN 1950" || ord.Temple != "SLAKE" ||
		ord.Place != "Salt Lake City" || ord.Status != "COMPLETED" || ord.StatusDate != "2 JAN 1950" ||
		len(ord.InlineNotes) != 1 || len(ord.SourceCitations) != 1 {
		t.Errorf("INIL = %+v, want every substructure typed", ord)
	}
}

func TestFamilyAssociationsTyped(t *testing.T) {
	doc, err := Decode(strings.NewReader(head70 +
		"0 @F1@ FAM\n1 ASSO @I1@\n2 PHRASE The officiant\n2 ROLE OFFICIATOR\n3 PHRASE Rev.\n" +
		"2 NOTE Signed the register\n2 SNOTE @N1@\n2 SOUR @S1@\n1 ASSO @VOID@\n2 ROLE WITN\n" +
		"0 @I1@ INDI\n0 @N1@ SNOTE Shared\n0 @S1@ SOUR\n0 TRLR\n"))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	got := doc.GetFamily("@F1@").Associations
	if len(got) != 2 {
		t.Fatalf("Associations = %+v, want two", got)
	}
	a := got[0]
	if a.IndividualXRef != "@I1@" || a.Phrase != "The officiant" || a.Role != "OFFICIATOR" || a.RolePhrase != "Rev." ||
		!reflect.DeepEqual(a.InlineNotes, []string{"Signed the register"}) || !reflect.DeepEqual(a.NoteXRefs, []string{"@N1@"}) ||
		len(a.SourceCitations) != 1 || a.SourceCitations[0].SourceXRef != "@S1@" {
		t.Errorf("Associations[0] = %+v, want every substructure typed", a)
	}
	if got[1].IndividualXRef != "@VOID@" || got[1].Role != "WITN" {
		t.Errorf("Associations[1] = %+v, want @VOID@ WITN", got[1])
	}
}

func TestSubmitterContactAndMediaTyped(t *testing.T) {
	for name, input := range map[string]string{
		"5.5.1": head551 + "0 @U1@ SUBM\n1 NAME A\n1 PHON 555\n1 FAX 556\n1 FAX 557\n1 WWW https://example.invalid\n" +
			"1 OBJE @O1@\n0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM jpg\n0 TRLR\n",
		"7.0": head70 + "0 @U1@ SUBM\n1 NAME A\n1 PHON 555\n1 FAX 556\n1 FAX 557\n1 WWW https://example.invalid\n" +
			"1 OBJE @O1@\n2 TITL Portrait\n0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n0 TRLR\n",
	} {
		t.Run(name, func(t *testing.T) {
			doc, err := Decode(strings.NewReader(input))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			subm := doc.GetSubmitter("@U1@")
			if !reflect.DeepEqual(subm.Fax, []string{"556", "557"}) || !reflect.DeepEqual(subm.Website, []string{"https://example.invalid"}) {
				t.Errorf("Fax, Website = %v, %v, want [556 557], [https://example.invalid]", subm.Fax, subm.Website)
			}
			if len(subm.Media) != 1 || subm.Media[0].MediaXRef != "@O1@" {
				t.Errorf("Media = %+v, want the link to @O1@", subm.Media)
			}
		})
	}
}

func TestInlineNoteDetailsTyped(t *testing.T) {
	tests := []struct {
		name, input string
		want        []*gedcom.InlineNoteDetail
	}{
		{
			name: "5.5 SOUR",
			input: head55 + "0 @F1@ FAM\n1 NOTE Plain\n1 NOTE Cited\n2 CONT second line\n2 SOUR @S1@\n3 PAGE 12\n" +
				"0 @S1@ SOUR\n0 TRLR\n",
			want: []*gedcom.InlineNoteDetail{nil, {SourceCitations: []*gedcom.SourceCitation{{SourceXRef: "@S1@", Page: "12"}}}},
		},
		{
			name: "7.0 MIME LANG TRAN SOUR",
			input: head70 + "0 @F1@ FAM\n1 NOTE <b>Bold</b>\n2 MIME text/html\n2 LANG en\n2 TRAN Gras\n3 LANG fr\n" +
				"2 SOUR @S1@\n0 @S1@ SOUR\n0 TRLR\n",
			want: []*gedcom.InlineNoteDetail{{
				MIME: "text/html", Language: "en",
				Translations:    []*gedcom.SharedNoteTranslation{{Value: "Gras", Language: "fr"}},
				SourceCitations: []*gedcom.SourceCitation{{SourceXRef: "@S1@"}},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := Decode(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			got := doc.GetFamily("@F1@").InlineNoteDetails
			if len(got) != len(tt.want) {
				t.Fatalf("InlineNoteDetails = %+v, want %+v", got, tt.want)
			}
			for i := range got {
				if (got[i] == nil) != (tt.want[i] == nil) {
					t.Fatalf("InlineNoteDetails[%d] = %+v, want %+v", i, got[i], tt.want[i])
				}
				if got[i] == nil {
					continue
				}
				if got[i].MIME != tt.want[i].MIME || got[i].Language != tt.want[i].Language ||
					!reflect.DeepEqual(got[i].Translations, tt.want[i].Translations) ||
					len(got[i].SourceCitations) != len(tt.want[i].SourceCitations) ||
					got[i].SourceCitations[0].SourceXRef != tt.want[i].SourceCitations[0].SourceXRef ||
					got[i].SourceCitations[0].Page != tt.want[i].SourceCitations[0].Page {
					t.Errorf("InlineNoteDetails[%d] = %+v, want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestIndividualInlineNoteCitationTyped(t *testing.T) {
	indi := decodeIndividual(t, head70+"0 @I1@ INDI\n1 NOTE Cited\n2 SOUR @S1@\n0 @S1@ SOUR\n0 TRLR\n")
	if len(indi.InlineNoteDetails) != 1 || len(indi.InlineNoteDetails[0].SourceCitations) != 1 ||
		indi.InlineNoteDetails[0].SourceCitations[0].SourceXRef != "@S1@" {
		t.Errorf("InlineNoteDetails = %+v, want the note's citation of @S1@", indi.InlineNoteDetails)
	}
}

func TestFamilyLinkStatusTyped(t *testing.T) {
	tests := []struct {
		name, input    string
		status, phrase string
	}{
		{"5.5.1", head551 + "0 @I1@ INDI\n1 FAMC @F1@\n2 PEDI birth\n2 STAT proven\n0 @F1@ FAM\n0 TRLR\n", "proven", ""},
		{"7.0", head70 + "0 @I1@ INDI\n1 FAMC @F1@\n2 STAT DISPROVEN\n3 PHRASE DNA says no\n0 @F1@ FAM\n0 TRLR\n", "DISPROVEN", "DNA says no"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link := decodeIndividual(t, tt.input).ChildInFamilies[0]
			if link.Status != tt.status || link.StatusPhrase != tt.phrase {
				t.Errorf("Status, StatusPhrase = %q, %q, want %q, %q", link.Status, link.StatusPhrase, tt.status, tt.phrase)
			}
		})
	}
}
