package validator

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// substructureNotesGEDCOM puts a dangling note pointer under each of the five
// substructures that carry typed note pointers (#535): FAMC/FAMS links, ASSO,
// OBJE links, PLAC and source REPO links -- at record level and inside an event
// or attribute where the structure can appear there. @N1@ exists; every @NX..@
// pointer does not.
const substructureNotesGEDCOM = `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @I1@ INDI
1 NAME John /Doe/
1 FAMC @F1@
2 NOTE @NX1@
1 FAMS @F1@
2 NOTE @N1@
2 NOTE @NX2@
1 ASSO @I2@
2 RELA Godfather
2 NOTE @NX3@
1 OBJE @M1@
2 NOTE @NX4@
1 BIRT
2 PLAC Springfield
3 NOTE @NX5@
2 OBJE @M1@
3 NOTE @NX6@
2 ASSO @I2@
3 NOTE @NX7@
1 OCCU Farmer
2 PLAC Shelbyville
3 NOTE @NX8@
0 @I2@ INDI
1 NAME Jim /Roe/
0 @F1@ FAM
1 HUSB @I1@
1 OBJE @M1@
2 NOTE @NX9@
1 MARR
2 PLAC Capital City
3 NOTE @NX10@
0 @S1@ SOUR
1 TITL Register
1 REPO @R1@
2 NOTE @NX11@
1 OBJE @M1@
2 NOTE @NX12@
1 DATA
2 EVEN BIRT
3 PLAC Ogdenville
4 NOTE @NX13@
2 NOTE @NX14@
0 @I3@ INDI
1 SOUR @S1@
2 OBJE @M1@
3 NOTE @NX15@
0 @R1@ REPO
1 NAME Archive
0 @M1@ OBJE
1 FILE photo.jpg
0 @N1@ NOTE A shared note
0 TRLR
`

// noteLoc is where a dangling note pointer is: its record and line.
type noteLoc struct {
	record string
	line   int
}

// danglingNotes returns the record and line of each issue, keyed by the
// pointer, failing on any issue that is not a BROKEN_XREF from a NOTE tag or
// that repeats a pointer.
func danglingNotes(t *testing.T, issues []Issue) map[string]noteLoc {
	t.Helper()
	got := map[string]noteLoc{}
	for _, iss := range issues {
		if iss.Code != CodeBrokenXRef || iss.Details["tag"] != "NOTE" {
			t.Errorf("unexpected issue %s", iss.String())
			continue
		}
		if prev, dup := got[iss.RelatedXRef]; dup {
			t.Errorf("%s reported twice: %v and line %d", iss.RelatedXRef, prev, iss.LineNumber)
		}
		got[iss.RelatedXRef] = noteLoc{iss.RecordXRef, iss.LineNumber}
	}
	return got
}

// TestStreamingValidator_SubstructureNotePointers guards #535: a dangling note
// pointer is reported wherever a note pointer can appear, not only on a
// record's own NoteXRefs, with the line of the pointer (#1028).
func TestStreamingValidator_SubstructureNotePointers(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader(substructureNotesGEDCOM))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	sv := NewStreamingValidator(StreamingOptions{})
	for _, record := range doc.Records {
		// @ has no NAME, which is reported at once and is not what this tests.
		for _, issue := range sv.ValidateRecord(record) {
			if issue.Code != CodeMissingName {
				t.Fatalf("ValidateRecord(%s) reported %v, want no immediate pointer issue", record.XRef, issue)
			}
		}
	}

	got := danglingNotes(t, sv.Finalize())

	want := map[string]noteLoc{
		"@NX1@":  {"@I1@", 8},
		"@NX2@":  {"@I1@", 11},
		"@NX3@":  {"@I1@", 14},
		"@NX4@":  {"@I1@", 16},
		"@NX5@":  {"@I1@", 19},
		"@NX6@":  {"@I1@", 21},
		"@NX7@":  {"@I1@", 23},
		"@NX8@":  {"@I1@", 26},
		"@NX9@":  {"@F1@", 32},
		"@NX10@": {"@F1@", 35},
		"@NX11@": {"@S1@", 39},
		"@NX12@": {"@S1@", 41},
		"@NX13@": {"@S1@", 45},
		"@NX14@": {"@S1@", 46},
		"@NX15@": {"@I3@", 50},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("dangling NOTE issues =\n  %v\nwant\n  %v", got, want)
	}
}

// TestStreamingValidator_SubstructureNotePointers_NilElements checks that the
// substructure collectors skip nil elements in hand-built records rather than
// panicking (ADR 0007).
func TestStreamingValidator_SubstructureNotePointers_NilElements(t *testing.T) {
	sv := NewStreamingValidator(StreamingOptions{})

	ind := &gedcom.Individual{
		XRef:         "@I1@",
		Associations: []*gedcom.Association{nil},
		Media:        []*gedcom.MediaLink{nil},
		Events:       []*gedcom.Event{nil, {Associations: []*gedcom.Association{nil}}},
		Attributes:   []*gedcom.Attribute{nil, {Media: []*gedcom.MediaLink{nil}}},
	}
	src := &gedcom.Source{
		XRef:            "@S1@",
		RepositoryLinks: []*gedcom.SourceRepositoryLink{nil},
		Media:           []*gedcom.MediaLink{nil},
		Data:            &gedcom.SourceData{Events: []*gedcom.SourceDataEvent{nil}},
	}
	sv.ValidateRecord(&gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: ind})
	sv.ValidateRecord(&gedcom.Record{XRef: "@S1@", Type: gedcom.RecordTypeSource, Entity: src})

	if issues := sv.Finalize(); len(issues) != 0 {
		t.Errorf("nil substructures produced %d issue(s), want 0: %v", len(issues), issues)
	}
}

// ownerNotesGEDCOM puts a dangling note pointer on each structure that owns
// notes of its own (#673): personal name, SEX (#1008), event, attribute, source citation
// (on the record, a name, an event, an attribute and an association), LDS
// ordinance and change date, on individual, family and source records. @N1@
// exists; every @NY..@ pointer does not.
const ownerNotesGEDCOM = `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @I1@ INDI
1 NAME John /Doe/
2 NOTE @NY1@
2 SOUR @S1@
3 NOTE @NY2@
1 SEX M
2 NOTE @NY16@
2 SOUR @S1@
3 NOTE @NY17@
1 SOUR @S1@
2 NOTE @N1@
2 NOTE @NY3@
1 BIRT
2 NOTE @NY4@
2 SOUR @S1@
3 NOTE @NY5@
1 OCCU Farmer
2 NOTE @NY6@
2 SOUR @S1@
3 NOTE @NY7@
1 ASSO @I2@
2 RELA Godfather
2 SOUR @S1@
3 NOTE @NY8@
1 BAPL
2 NOTE @NY9@
1 CHAN
2 DATE 1 JAN 2020
2 NOTE @NY10@
0 @I2@ INDI
1 NAME Jim /Roe/
0 @F1@ FAM
1 HUSB @I1@
1 SOUR @S1@
2 NOTE @NY11@
1 MARR
2 NOTE @NY12@
1 SLGS
2 NOTE @NY13@
1 CHAN
2 DATE 1 JAN 2020
2 NOTE @NY14@
0 @S1@ SOUR
1 TITL Register
1 CHAN
2 DATE 1 JAN 2020
2 NOTE @NY15@
0 @N1@ NOTE A shared note
0 TRLR
`

// TestStreamingValidator_OwnerNotePointers guards #673: a dangling note
// pointer owned by a name, event, attribute, source citation, LDS ordinance or
// change date is reported, with the line of the pointer (#1028).
func TestStreamingValidator_OwnerNotePointers(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader(ownerNotesGEDCOM))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	sv := NewStreamingValidator(StreamingOptions{})
	for _, record := range doc.Records {
		if issues := sv.ValidateRecord(record); len(issues) != 0 {
			t.Fatalf("ValidateRecord(%s) = %v, want no immediate issues", record.XRef, issues)
		}
	}

	got := danglingNotes(t, sv.Finalize())

	want := map[string]noteLoc{
		"@NY1@":  {"@I1@", 7},
		"@NY2@":  {"@I1@", 9},
		"@NY3@":  {"@I1@", 16},
		"@NY4@":  {"@I1@", 18},
		"@NY5@":  {"@I1@", 20},
		"@NY6@":  {"@I1@", 22},
		"@NY7@":  {"@I1@", 24},
		"@NY8@":  {"@I1@", 28},
		"@NY9@":  {"@I1@", 30},
		"@NY10@": {"@I1@", 33},
		"@NY11@": {"@F1@", 39},
		"@NY12@": {"@F1@", 41},
		"@NY13@": {"@F1@", 43},
		"@NY14@": {"@F1@", 46},
		"@NY15@": {"@S1@", 51},
		"@NY16@": {"@I1@", 11},
		"@NY17@": {"@I1@", 13},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("dangling NOTE issues =\n  %v\nwant\n  %v", got, want)
	}
}

// TestStreamingValidator_NotePointersAgreeWithBatch checks that, for every
// dangling note pointer the decoder types (#535, #673), the streaming
// validator reports the same (record, pointer, line) as the batch validator.
func TestStreamingValidator_NotePointersAgreeWithBatch(t *testing.T) {
	for name, src := range map[string]string{
		"substructures": substructureNotesGEDCOM,
		"owners":        ownerNotesGEDCOM,
	} {
		t.Run(name, func(t *testing.T) {
			doc, err := decoder.Decode(strings.NewReader(src))
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}

			batch := map[string]int{}
			for _, iss := range New().ValidateAll(doc) {
				if iss.Code == CodeBrokenXRef && iss.Details["tag"] == "NOTE" {
					batch[parityKey(&iss)]++
				}
			}

			sv := NewStreamingValidator(StreamingOptions{})
			for _, record := range doc.Records {
				sv.ValidateRecord(record)
			}
			streaming := map[string]int{}
			for _, iss := range sv.Finalize() {
				if iss.Code == CodeBrokenXRef && iss.Details["tag"] == "NOTE" {
					streaming[parityKey(&iss)]++
				}
			}

			if len(batch) == 0 || !reflect.DeepEqual(batch, streaming) {
				t.Errorf("dangling note pointers:\n  batch     %v\n  streaming %v", batch, streaming)
			}
		})
	}
}

// TestStreamingValidator_OwnerNotePointers_HandBuilt checks that nil
// elements in hand-built records are skipped rather than panicking (ADR
// 0007), and that a typed note pointer on a record with no raw Tags is not
// reported: ValidateAll reads note pointers from the raw Tags only, and the
// streaming validator reports what it does (#1028).
func TestStreamingValidator_OwnerNotePointers_HandBuilt(t *testing.T) {
	sv := NewStreamingValidator(StreamingOptions{})

	ind := &gedcom.Individual{
		XRef:            "@I1@",
		Names:           []*gedcom.PersonalName{nil, {SourceCitations: []*gedcom.SourceCitation{nil}}},
		SourceCitations: []*gedcom.SourceCitation{nil},
		Associations:    []*gedcom.Association{{SourceCitations: []*gedcom.SourceCitation{nil}}},
		Events:          []*gedcom.Event{{SourceCitations: []*gedcom.SourceCitation{nil}}},
		LDSOrdinances:   []*gedcom.LDSOrdinance{nil},
		CreationDate:    &gedcom.ChangeDate{NoteXRefs: []string{"@NX1@"}},
	}
	fam := &gedcom.Family{
		XRef:          "@F1@",
		LDSOrdinances: []*gedcom.LDSOrdinance{nil},
		CreationDate:  &gedcom.ChangeDate{NoteXRefs: []string{"@NX2@"}},
	}
	src := &gedcom.Source{
		XRef:         "@S1@",
		CreationDate: &gedcom.ChangeDate{NoteXRefs: []string{"@NX3@"}},
	}
	sv.ValidateRecord(&gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: ind})
	sv.ValidateRecord(&gedcom.Record{XRef: "@F1@", Type: gedcom.RecordTypeFamily, Entity: fam})
	sv.ValidateRecord(&gedcom.Record{XRef: "@S1@", Type: gedcom.RecordTypeSource, Entity: src})

	if issues := sv.Finalize(); len(issues) != 0 {
		t.Errorf("Finalize = %v, want none", issues)
	}
}
