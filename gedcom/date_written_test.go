package gedcom

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/internal/payloadgrammar"
)

// writtenFormTests are values whose written form is known, for Version70
// unless a case names another version.
var writtenFormTests = []struct {
	name    string
	input   string
	version Version
	want    string
}{
	{"exact date", "07 Jun 1882", Version70, "7 JUN 1882"},
	{"modifier", "abt 1923", Version70, "ABT 1923"},
	{"period", "from 1900 to 1910", Version70, "FROM 1900 TO 1910"},
	{"range", "bet 1 jan 1900 and 05 feb 1901", Version70, "BET 1 JAN 1900 AND 5 FEB 1901"},
	{"calendar escape", "@#DJULIAN@ 1 jan 1700", Version70, "@#DJULIAN@ 1 JAN 1700"},
	{"INT phrase kept", "INT 1900 (about then)", Version70, "INT 1900 (about then)"},
	{"INT date part rewritten", "int 1900 (about then)", Version70, "INT 1900 (about then)"},
	{"INT without phrase", "int 01 jan 1900", Version70, "INT 1 JAN 1900"},
	{"date phrase", "(unknown)", Version70, "(unknown)"},
	{"already written", "BET 1 JAN 1900 AND 5 FEB 1901", Version70, "BET 1 JAN 1900 AND 5 FEB 1901"},
	{"dual year suffix kept", "01 jan 1699/00", Version70, "1 JAN 1699/00"},
	{"BC year zeros", "0050 bc", Version70, "50 BC"},
	{"dual year primary zeros", "0050/49 b.c.", Version70, "50/49 B.C."},
	{"French escape", "@#Dfrench r@ 1 vend 1", Version70, "@#DFRENCH R@ 1 VEND 1"},
	{"7.0 calendar keyword", "JULIAN 1 jan 1700", Version70, "JULIAN 1 JAN 1700"},
	{"extension date", "_MAYAN 5 _KIN 2000", Version70, "_MAYAN 5 _KIN 2000"},
	{"whitespace kept", " abt\t07  jan 1900 ", Version70, " ABT\t7  JAN 1900 "},
	{"5.5.1 keeps digits", "07 jun 0882", Version551, "07 JUN 0882"},
	{"5.5 keeps digits", "abt 0882", Version55, "ABT 0882"},
	{"empty version keeps digits", "07 jun 1882", "", "07 JUN 1882"},
	{"unparseable", "June 1880", Version70, "June 1880"},
	{"empty", "", Version70, ""},
}

func TestDateWrittenForm(t *testing.T) {
	for _, tt := range writtenFormTests {
		t.Run(tt.name, func(t *testing.T) {
			d := &Date{Original: tt.input}
			if got := d.WrittenForm(tt.version); got != tt.want {
				t.Errorf("WrittenForm(%q, %q) = %q, want %q", tt.input, tt.version, got, tt.want)
			}
		})
	}
}

func TestDateWrittenFormNil(t *testing.T) {
	var d *Date
	if got := d.WrittenForm(Version70); got != "" {
		t.Errorf("nil WrittenForm = %q, want \"\"", got)
	}
}

// TestDateWrittenFormDecoderPhrase covers a PHRASE date the decoder built
// from a value ParseDate rejects: Original comes back unchanged.
func TestDateWrittenFormDecoderPhrase(t *testing.T) {
	d := &Date{Original: "sometime", IsPhrase: true, Phrase: "sometime in spring"}
	if got := d.WrittenForm(Version70); got != "sometime" {
		t.Errorf("WrittenForm = %q, want %q", got, "sometime")
	}
}

// checkWrittenForm fails unless the written form of s, in every version,
// parses as the same date as s and is its own written form.
func checkWrittenForm(t *testing.T, s string) {
	t.Helper()
	want, err := ParseDate(s)
	if err != nil {
		return
	}
	want.Original = ""
	for _, v := range []Version{Version55, Version551, Version70, ""} {
		written := (&Date{Original: s}).WrittenForm(v)
		got, err := ParseDate(written)
		if err != nil {
			t.Errorf("WrittenForm(%q, %q) = %q, which ParseDate rejects: %v", s, v, written, err)
			continue
		}
		got.Original = ""
		if !reflect.DeepEqual(got, want) {
			t.Errorf("WrittenForm(%q, %q) = %q parses as %+v, want %+v", s, v, written, got, want)
		}
		if again := (&Date{Original: written}).WrittenForm(v); again != written {
			t.Errorf("WrittenForm(%q, %q) = %q, but WrittenForm of that is %q", s, v, written, again)
		}
	}
}

func TestDateWrittenFormRoundTrip(t *testing.T) {
	for _, tt := range writtenFormTests {
		checkWrittenForm(t, tt.input)
	}
	for _, s := range payloadgrammar.Inputs(t, payloadgrammar.DateValue) {
		checkWrittenForm(t, s)
	}
}

// FuzzDateWrittenForm checks that a written form reads as the same date and
// is its own written form.
func FuzzDateWrittenForm(f *testing.F) {
	for _, tt := range writtenFormTests {
		f.Add(tt.input)
	}
	f.Fuzz(checkWrittenForm)
}

// TestDateWrittenFormMatchesGrammar lower-cases each value the DateValue
// grammar accepts and checks that, when ParseDate reads it, its Version70
// written form is one the grammar accepts too. Extension tags and phrase
// text are case-sensitive, so values holding them are skipped.
func TestDateWrittenFormMatchesGrammar(t *testing.T) {
	o := payloadgrammar.Load(t)
	checked := 0
	for _, s := range payloadgrammar.Inputs(t, payloadgrammar.DateValue) {
		if !o.Accepts(payloadgrammar.DateValue, s) || strings.ContainsAny(s, "_(") {
			continue
		}
		lower := strings.ToLower(s)
		if _, err := ParseDate(lower); err != nil {
			continue
		}
		checked++
		if written := (&Date{Original: lower}).WrittenForm(Version70); !o.Accepts(payloadgrammar.DateValue, written) {
			t.Errorf("WrittenForm(%q, 7.0) = %q, which the DateValue grammar rejects", lower, written)
		}
	}
	if checked == 0 {
		t.Fatal("no grammar input was checked")
	}
}
