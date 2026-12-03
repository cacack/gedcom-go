package converter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Tests for issue #1045: what a 5.5.1 -> 7.0 upgrade passed through as it was,
// not valid 7.0 and not reported.

// TestUpgradeFull551HasNoEmptyRepo is the issue's first criterion: the
// upgraded full551.ged has no payload-less REPO; its source's repository
// citation of no record points at @VOID@ and keeps its NOTE.
func TestUpgradeFull551HasNoEmptyRepo(t *testing.T) {
	converted, report, err := Convert(decodeCorpus(t, "../testdata/oxidged/full551.ged"), gedcom.Version70)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	var buf bytes.Buffer
	if err := encoder.Encode(&buf, converted); err != nil {
		t.Fatalf("encode: %v", err)
	}
	out := buf.String()
	for _, line := range strings.Split(out, "\n") {
		if fields := strings.Fields(line); len(fields) == 2 && fields[1] == "REPO" && fields[0] != "0" {
			t.Errorf("payload-less %q in output", line)
		}
	}
	if !strings.Contains(out, "1 REPO @VOID@\n2 NOTE Informal repository\n") {
		t.Errorf("repository citation not pointed at @VOID@:\n%s", out)
	}
	if !hasNoteAtPath(report.Normalized, "Source @S1@ > REPO", "REPO (empty)", "REPO @VOID@") {
		t.Error("no Normalized note for the REPO")
	}
	if transformationCount(report, "EMPTY_REPO_TO_VOID") != 1 {
		t.Errorf("EMPTY_REPO_TO_VOID count = %d, want 1", transformationCount(report, "EMPTY_REPO_TO_VOID"))
	}
}

// TestUpgradeEmptyRepoFrom55 pins the same mapping from 5.5, and that a REPO
// with a pointer is left alone.
func TestUpgradeEmptyRepoFrom55(t *testing.T) {
	_, _, out := convertText(t, `0 HEAD
1 GEDC
2 VERS 5.5
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
0 @R1@ REPO
1 NAME Archive
0 @S1@ SOUR
1 REPO @R1@
1 REPO
2 CALN 12
0 TRLR
`, gedcom.Version70)
	if !strings.Contains(out, "1 REPO @R1@\n1 REPO @VOID@\n2 CALN 12\n") {
		t.Errorf("output:\n%s", out)
	}
}

// TestEmptyRepoRoundTrip pins that the mapping is undone on the way back: a
// 5.x REPO with no pointer comes back from 7.0 as one, its substructures
// kept, rather than dropped as a @VOID@ pointer. 5.5, which requires the
// pointer, keeps it as a Preserved note; a bare REPO @VOID@ is still dropped.
func TestEmptyRepoRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		version gedcom.Version
		channel func(*gedcom.ConversionReport) []gedcom.ConversionNote
	}{
		{gedcom.Version551, func(r *gedcom.ConversionReport) []gedcom.ConversionNote { return r.Normalized }},
		{gedcom.Version55, func(r *gedcom.ConversionReport) []gedcom.ConversionNote { return r.Preserved }},
	} {
		t.Run(tc.version.String(), func(t *testing.T) {
			up, _, _ := convertText(t, `0 HEAD
1 GEDC
2 VERS `+tc.version.String()+`
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
0 @S1@ SOUR
1 REPO
2 NOTE Informal repository
2 CALN 123
1 REPO
0 TRLR
`, gedcom.Version70)
			down, report, err := Convert(up, tc.version)
			if err != nil {
				t.Fatalf("Convert: %v", err)
			}
			var buf bytes.Buffer
			if err := encoder.Encode(&buf, down); err != nil {
				t.Fatalf("encode: %v", err)
			}
			out := buf.String()
			if !strings.Contains(out, "0 @S1@ SOUR\n1 REPO\n2 NOTE Informal repository\n2 CALN 123\n0 @SUBM1@ SUBM\n") {
				t.Errorf("REPO not restored, or the bare one kept:\n%s", out)
			}
			if !hasNoteAtPath(tc.channel(report), "Source @S1@ > REPO", "REPO @VOID@", "REPO (empty)") {
				t.Errorf("no note for the restored REPO: %+v", report)
			}
			if transformationCount(report, "VOID_REPO_TO_EMPTY") != 1 {
				t.Errorf("VOID_REPO_TO_EMPTY count = %d, want 1", transformationCount(report, "VOID_REPO_TO_EMPTY"))
			}
			if links := down.GetSource("@S1@").RepositoryLinks; len(links) != 1 || links[0].XRef != "" || links[0].Inline == nil {
				t.Errorf("RepositoryLinks = %+v, want one empty inline link", links)
			}
		})
	}
}

// TestEmptyRepoRestoredFromEntity covers a source built in code with no
// Tags: its repository link of @VOID@ with a call number loses the pointer
// and is written as a REPO with none, reported from the entity.
func TestEmptyRepoRestoredFromEntity(t *testing.T) {
	src := &gedcom.Source{XRef: "@S1@", RepositoryLinks: []*gedcom.SourceRepositoryLink{
		{XRef: v7NullXRef, CallNumbers: []*gedcom.CallNumber{{Value: "123"}}},
		{XRef: v7NullXRef},
	}}
	rec := &gedcom.Record{XRef: "@S1@", Type: gedcom.RecordTypeSource, Entity: src}
	doc := &gedcom.Document{
		Header:  &gedcom.Header{Version: gedcom.Version70},
		Records: []*gedcom.Record{rec},
		XRefMap: map[string]*gedcom.Record{"@S1@": rec},
	}
	down, report, err := Convert(doc, gedcom.Version551)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	var buf bytes.Buffer
	if err := encoder.Encode(&buf, down); err != nil {
		t.Fatalf("encode: %v", err)
	}
	if out := buf.String(); !strings.Contains(out, "0 @S1@ SOUR\n1 REPO\n2 CALN 123\n0 @SUBM1@ SUBM\n") {
		t.Errorf("output:\n%s", out)
	}
	if transformationCount(report, "VOID_REPO_TO_EMPTY") != 1 {
		t.Errorf("VOID_REPO_TO_EMPTY count = %d, want 1", transformationCount(report, "VOID_REPO_TO_EMPTY"))
	}
}

// TestUpgradeUnmappedLegacyForms is the issue's second criterion: a legacy
// FORM with no IANA media type (5.5.1's pcx and ole) is kept and listed in
// the report as Preserved.
func TestUpgradeUnmappedLegacyForms(t *testing.T) {
	_, report, out := convertText(t, `0 HEAD
1 GEDC
2 VERS 5.5.1
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
0 @M1@ OBJE
1 FILE a.pcx
2 FORM pcx
1 FILE b.ole
2 FORM ole
1 FILE c.jpg
2 FORM jpg
0 TRLR
`, gedcom.Version70)
	if !strings.Contains(out, "2 FORM pcx\n") || !strings.Contains(out, "2 FORM ole\n") {
		t.Errorf("legacy FORM not kept:\n%s", out)
	}
	for _, want := range []gedcom.ConversionNote{
		{Path: "MediaObject @M1@ > FILE[0] > FORM", Original: "pcx", Result: "pcx"},
		{Path: "MediaObject @M1@ > FILE[1] > FORM", Original: "ole", Result: "ole"},
	} {
		if !hasNoteAtPath(report.Preserved, want.Path, want.Original, want.Result) {
			t.Errorf("no Preserved note %+v in %+v", want, report.Preserved)
		}
	}
	if len(report.Preserved) != 2 {
		t.Errorf("Preserved = %+v, want the two notes only", report.Preserved)
	}
}

// TestUpgrade551MediaRecordIn55Layout covers the issue's third case: a 5.5.1
// OBJE record written in the 5.5 layout, FORM and TITL beside its FILE, has
// them moved under the FILE, as on a 5.5 upgrade.
func TestUpgrade551MediaRecordIn55Layout(t *testing.T) {
	_, report, out := convertText(t, `0 HEAD
1 GEDC
2 VERS 5.5.1
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
0 @M1@ OBJE
1 FILE photo.jpg
1 FORM jpg
1 TITL A photo
0 TRLR
`, gedcom.Version70)
	if !strings.Contains(out, "0 @M1@ OBJE\n1 FILE photo.jpg\n2 FORM image/jpeg\n2 TITL A photo\n") {
		t.Errorf("FORM/TITL not under FILE:\n%s", out)
	}
	if !hasNoteAtPath(report.Normalized, "MediaObject @M1@ > FILE", "OBJE record FORM/TITL beside FILE", "FORM/TITL under FILE") {
		t.Errorf("no Normalized note in %+v", report.Normalized)
	}
}

func hasNoteAtPath(notes []gedcom.ConversionNote, path, original, result string) bool {
	for _, n := range notes {
		if n.Path == path && n.Original == original && n.Result == result {
			return true
		}
	}
	return false
}
