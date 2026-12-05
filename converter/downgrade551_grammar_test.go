package converter

import (
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Tests for issue #1092: 5.5.1 -> 5.5 output the spec-path sweep found
// failing the 5.5 grammar with no report entry. The conversion keeps what
// 5.5 lacks, as it kept the tags 5.5.1 introduced (#1070), and reports it.

const v551Head = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n1 SOUR APP\n"

// TestDowngrade551NotesForeignStructures: each 5.5.1 structure 5.5 does not
// allow where it is, header and records alike, is kept and is a Preserved
// note at its full path, and so is each 5.5.1 value 5.5 does not define.
func TestDowngrade551NotesForeignStructures(t *testing.T) {
	text := v551Head + `2 CORP Corp
3 EMAIL a@example.com
3 FAX 555
3 WWW example.com
0 @I1@ INDI
1 RESN confidential
1 NAME John /Doe/
2 TYPE married
1 SEX U
1 BIRT
2 RELI Catholic
2 RESN privacy
2 SOUR Inline citation
3 QUAY 3
3 OBJE @O1@
2 SOUR @S1@
3 QUAY 2
1 RESI
2 ADDR Main St
3 ADR3 Unit 4
2 OBJE
3 FILE a.jpg
4 FORM jpg
1 FAMC @F1@
2 STAT proven
1 BAPL
2 STAT EXCLUDED
3 DATE 1 JAN 2000
0 @F1@ FAM
1 RESI
0 @O1@ OBJE
1 FILE a.jpg
2 FORM jpg
1 SOUR @S1@
0 @S1@ SOUR
0 @U1@ SUBM
1 NAME Submitter
1 NOTE A note
0 @N1@ SUBN
1 NOTE A note
1 CHAN
2 DATE 1 JAN 2000
0 TRLR
`
	_, report, out := convertText(t, text, gedcom.Version55)

	// Kept: the output still holds each structure noted below.
	for _, line := range []string{"3 EMAIL a@example.com", "2 TYPE married", "4 FORM jpg", "1 FILE a.jpg", "3 DATE 1 JAN 2000"} {
		if !strings.Contains(out, line+"\n") {
			t.Errorf("%q not kept:\n%s", line, out)
		}
	}
	for _, path := range []string{
		"Header > SOUR > CORP > EMAIL",
		"Header > SOUR > CORP > FAX",
		"Header > SOUR > CORP > WWW",
		"Individual @I1@ > NAME > TYPE",
		"Individual @I1@ > BIRT > RELI",
		"Individual @I1@ > BIRT > RESN",
		"Individual @I1@ > BIRT > SOUR > QUAY",
		"Individual @I1@ > BIRT > SOUR > OBJE",
		"Individual @I1@ > RESI > ADDR > ADR3",
		"Individual @I1@ > RESI > OBJE > FILE > FORM",
		"Individual @I1@ > FAMC > STAT",
		"Individual @I1@ > BAPL > STAT > DATE",
		"Family @F1@ > RESI",
		"MediaObject @O1@ > FILE",
		"MediaObject @O1@ > SOUR",
		"Submitter @U1@ > NOTE",
		"Submission @N1@ > NOTE",
		"Submission @N1@ > CHAN",
	} {
		tag := path[strings.LastIndex(path, " ")+1:]
		if !hasNoteAtPath(report.Preserved, path, tag, tag) {
			t.Errorf("no Preserved note at %s: %+v", path, report.Preserved)
		}
	}
	// QUAY under a pointer citation is 5.5 too: the inline citation's alone
	// is noted.
	for _, n := range report.Preserved {
		if strings.HasSuffix(n.Path, "QUAY") && n.Path != "Individual @I1@ > BIRT > SOUR > QUAY" {
			t.Errorf("unexpected QUAY note: %+v", n)
		}
	}

	// The OBJE record keeps its 5.5.1 FILE in place of the BLOB and FORM
	// 5.5 requires.
	for _, required := range []string{"BLOB", "FORM"} {
		original := "OBJE record without " + required
		if !hasNoteAtPath(report.Preserved, "MediaObject @O1@ > "+required, original, original) {
			t.Errorf("no Preserved note for the record's missing %s: %+v", required, report.Preserved)
		}
	}

	// Values 5.5 does not define are kept and reported as data loss.
	for _, want := range []gedcom.ConversionNote{
		{Path: "Individual @I1@ > RESN", Original: "RESN confidential", Result: "RESN confidential"},
		{Path: "Individual @I1@ > SEX", Original: "U", Result: "U"},
		{Path: "Individual @I1@ > BAPL > STAT", Original: "EXCLUDED", Result: "EXCLUDED"},
	} {
		if !hasNoteAtPath(report.Preserved, want.Path, want.Original, want.Result) {
			t.Errorf("no Preserved note %+v: %+v", want, report.Preserved)
		}
	}
	if !hasDataLoss(report, "Enumerated values", "@I1@") || !hasDataLoss(report, "RESN restriction values", "@I1@") {
		t.Errorf("value data loss not reported: %+v", report.DataLoss)
	}
	if len(report.Dropped) != 0 {
		t.Errorf("Dropped = %+v, want none", report.Dropped)
	}
}

// TestDowngrade551AddsAssociationType: 5.5 requires TYPE beneath ASSO, which
// 5.5.1 does not have, so each ASSO gets TYPE INDI, as on a 7.0 -> 5.5
// conversion.
func TestDowngrade551AddsAssociationType(t *testing.T) {
	converted, report, out := convertText(t, v551Head+"0 @I1@ INDI\n1 ASSO @I2@\n2 RELA Godfather\n0 @I2@ INDI\n0 TRLR\n", gedcom.Version55)
	if !strings.Contains(out, "1 ASSO @I2@\n2 TYPE INDI\n2 RELA Godfather\n") {
		t.Errorf("ASSO has no TYPE INDI:\n%s", out)
	}
	if !hasTransformation(report, "ASSO_TYPE_ADDED") {
		t.Errorf("no ASSO_TYPE_ADDED transformation: %+v", report.Transformations)
	}
	for _, issue := range grammarErrors(converted) {
		t.Errorf("grammar error: %v", issue)
	}
}

// TestUpgradeIgnoresCitationPayloadForm: only 5.5.1 -> 5.5 reads a SOUR or
// OBJE as the form its payload takes. On 5.5.1 -> 7.0 a TEXT under a pointer
// SOUR, or a FILE under a pointer OBJE, is still read as the inline form's
// and dropped as a structure 7.0 lacks.
func TestUpgradeIgnoresCitationPayloadForm(t *testing.T) {
	text := v551Head + `0 @I1@ INDI
1 SOUR @S1@
2 TEXT pointer text
1 OBJE @O1@
2 FILE x.jpg
0 @S1@ SOUR
0 @O1@ OBJE
1 FILE a.jpg
2 FORM jpg
0 TRLR
`
	_, report, out := convertText(t, text, gedcom.Version70)
	for _, line := range []string{"2 TEXT pointer text", "2 FILE x.jpg"} {
		if strings.Contains(out, line+"\n") {
			t.Errorf("%q kept:\n%s", line, out)
		}
	}
	for _, path := range []string{"Individual @I1@ > SOUR > TEXT", "Individual @I1@ > OBJE > FILE"} {
		if !slices.ContainsFunc(report.Dropped, func(n gedcom.ConversionNote) bool { return n.Path == path }) {
			t.Errorf("no Dropped note at %s: %+v", path, report.Dropped)
		}
	}
}
