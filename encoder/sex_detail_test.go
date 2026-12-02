package encoder

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1008: the source citations, notes and PHRASE under SEX, typed in
// Individual.SexDetail, written beneath a SEX whose presence and value come
// from Individual.Sex.

func sexFixture(vers string) string {
	return "0 HEAD\n1 GEDC\n2 VERS " + vers + "\n" +
		"0 @I1@ INDI\n1 SEX M\n2 SOUR @S1@\n3 PAGE p. 12\n3 NOTE Recorded by the census taker\n" +
		"0 @S1@ SOUR\n0 TRLR\n"
}

const sexBlock = "1 SEX M\n2 SOUR @S1@\n3 PAGE p. 12\n3 NOTE Recorded by the census taker\n"

func TestSexDetailWritten(t *testing.T) {
	detail := &gedcom.SexDetail{
		Phrase: "Male",
		SourceCitations: []*gedcom.SourceCitation{{
			SourceXRef:  "@S1@",
			Page:        "p. 12",
			InlineNotes: []string{"Recorded by the census taker"},
		}},
		NoteXRefs:   []string{"@N1@"},
		InlineNotes: []string{"Self-reported"},
	}
	tests := []struct {
		name string
		indi *gedcom.Individual
		want string
	}{
		{"typed only", &gedcom.Individual{Sex: "M", SexDetail: detail},
			"1 SEX M\n2 PHRASE Male\n2 SOUR @S1@\n3 PAGE p. 12\n3 NOTE Recorded by the census taker\n" +
				"2 NOTE @N1@\n2 NOTE Self-reported\n"},
		{"Sex alone", &gedcom.Individual{Sex: "F"}, "1 SEX F\n"},
		{"empty Sex writes no SEX", &gedcom.Individual{SexDetail: detail}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := encodeIndividual(t, gedcom.Version70, tt.indi)
			if !strings.Contains(out, "0 @I1@ INDI\n"+tt.want+"0 TRLR") {
				t.Errorf("got:\n%s\nwant individual:\n%s", out, tt.want)
			}
		})
	}
}

// TestSexDetailRoundTrips: the fixture is written back byte for byte, from
// its raw tags and from its entities alone, for 5.5.1 and 7.0.
func TestSexDetailRoundTrips(t *testing.T) {
	for _, vers := range []string{"5.5.1", "7.0"} {
		t.Run(vers, func(t *testing.T) {
			in := sexFixture(vers)
			if out := encodeToString(t, decodeGEDCOM(t, in)); out != in {
				t.Errorf("from raw tags:\n%s\nwant:\n%s", out, in)
			}
			out := encodeToString(t, decodeEntityOnly(t, in))
			if !strings.Contains(out, "0 @I1@ INDI\n"+sexBlock+"0 @S1@ SOUR") {
				t.Errorf("from entities:\n%s\nwant individual:\n%s", out, sexBlock)
			}
		})
	}
}
