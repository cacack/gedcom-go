package specgrammar

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
)

// The checked-in table must be what the vendored inventories generate:
// after updating an inventory, run `go generate ./merge`.
func TestGeneratedOnceUpToDate(t *testing.T) {
	got, err := GenerateOnce("../../testdata/spec")
	if err != nil {
		t.Fatalf("GenerateOnce: %v", err)
	}
	want, err := os.ReadFile("../../merge/once_gen.go")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Error("merge/once_gen.go is stale; run `go generate ./merge`")
	}
}

func TestOnceOf(t *testing.T) {
	t551, err := load55("../../testdata/spec/gedcom-5.5.1", "grammar551", "5.5.1")
	if err != nil {
		t.Fatal(err)
	}
	once := onceOf(t551)
	// The level-1 tags of a 5.5.1 source that may occur once.
	if got, want := once["SOUR"].tags, []string{"ABBR", "AUTH", "CHAN", "DATA", "PUBL", "RIN", "TEXT", "TITL"}; !slices.Equal(got, want) {
		t.Errorf("SOUR tags = %v, want %v", got, want)
	}
	// NOTE names a pointer and an inline structure, both repeatable.
	if slices.Contains(once["INDI"].tags, "NOTE") {
		t.Error("INDI NOTE is once-only")
	}
	// A birth may have one PLAC and many citations.
	birt := once["INDI"].children["BIRT"]
	if !slices.Contains(birt, "PLAC") || slices.Contains(birt, "SOUR") {
		t.Errorf("INDI BIRT once-only = %v", birt)
	}
}

func TestGenerateOnceErrors(t *testing.T) {
	for _, v := range []string{"gedcom-5.5", "gedcom-5.5.1", "gedcom-7.0"} {
		dir := writeSpec(t, v, map[string]string{"substructures.tsv": "a\nb\n"})
		if _, err := GenerateOnce(dir); err == nil || !strings.Contains(err.Error(), "columns") {
			t.Errorf("%s: GenerateOnce: %v, want a columns error", v, err)
		}
	}
}
