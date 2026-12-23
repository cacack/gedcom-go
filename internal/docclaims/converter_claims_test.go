package docclaims

// docs/guides/converter.md said "Nothing the converter does drops a tag" and
// ConvertOptions said "Nothing here can cause data loss", while a downgrade
// of maximal70.ged removed over a hundred structures (#1043). This pins the
// wording that replaced them against the facade's behavior: the conversion
// removes structures, and each removal is a Dropped note carrying its lines.

import (
	"os"
	"strings"
	"testing"

	gedcomgo "github.com/cacack/gedcom-go/v3"
)

func TestConverterDataLossClaims(t *testing.T) {
	guide := strings.Join(strings.Fields(readFile(t, "docs/guides/converter.md")), " ")
	options := strings.Join(strings.Fields(readFile(t, "converter/options.go")), " ")
	for _, stale := range []string{"Nothing the converter does drops a tag", "Nothing here can cause data loss"} {
		if strings.Contains(guide, stale) || strings.Contains(options, stale) {
			t.Errorf("the converter docs still claim %q", stale)
		}
	}
	for _, claim := range []string{
		"Each removal is a `Dropped` note whose `Removed.Lines` holds the lines taken out",
		"Count or recover removed structures from `Dropped`.",
	} {
		if !strings.Contains(guide, claim) {
			t.Errorf("docs/guides/converter.md no longer states %q", claim)
		}
	}
	if !strings.Contains(options, "No setting here turns off data loss.") {
		t.Error("ConvertOptions no longer says no setting turns off data loss")
	}

	f, err := os.Open("testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := gedcomgo.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	_, report, err := gedcomgo.Convert(doc, gedcomgo.Version551)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Dropped) == 0 {
		t.Fatal("a 7.0 -> 5.5.1 downgrade of maximal70.ged dropped nothing; the docs say it removes structures")
	}
	for _, n := range report.Dropped {
		if n.Removed == nil || len(n.Removed.Lines) == 0 {
			t.Errorf("Dropped note %s carries no removed lines", n.Path)
		}
	}
}
