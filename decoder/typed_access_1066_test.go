package decoder

import (
	"reflect"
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
