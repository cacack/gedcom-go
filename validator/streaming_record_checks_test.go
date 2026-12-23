package validator

import (
	"sort"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1151: the StreamingValidator runs the ValidateAll checks that need
// one record or the header alone. The corpus never triggers some of them, so
// each code has its own file or document here, and both validators must
// report the same findings for it.

// codeKeys returns the sorted parityKey of each issue with the given code.
func codeKeys(issues []Issue, code string) []string {
	var keys []string
	for i := range issues {
		if issues[i].Code == code {
			keys = append(keys, parityKey(&issues[i]))
		}
	}
	sort.Strings(keys)
	return keys
}

func batchStrict(doc *gedcom.Document) []Issue {
	return NewWithOptions(&ValidateOptions{
		Strictness:             StrictnessStrict,
		SkipDuplicateDetection: true,
	}).ValidateAll(doc)
}

// streamRecords streams records at version ver, then finalizes.
func streamRecords(ver gedcom.Version, records []*gedcom.Record) []Issue {
	sv := NewStreamingValidator(StreamingOptions{Version: ver, Strictness: StrictnessStrict})
	var issues []Issue
	for _, r := range records {
		issues = append(issues, sv.ValidateRecord(r)...)
	}
	return append(issues, sv.Finalize()...)
}

// requireSameFinding fails unless both issue lists hold the same, non-empty
// set of findings with code.
func requireSameFinding(t *testing.T, code string, streamed, batch []Issue) {
	t.Helper()
	want := codeKeys(batch, code)
	if len(want) == 0 {
		t.Fatalf("ValidateAll reports no %s; the input proves nothing", code)
	}
	got := codeKeys(streamed, code)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s: streaming reports\n  %s\nValidateAll reports\n  %s", code, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// TestStreamingValidator_SingleRecordChecksMatchValidateAll covers the codes
// a file can trigger: the streaming pipeline and ValidateAll read the same text.
func TestStreamingValidator_SingleRecordChecksMatchValidateAll(t *testing.T) {
	const longXRef = "@ABCDEFGHIJKLMNOPQRSTU@" // 22 characters
	tests := []struct {
		name string
		code string
		text string
	}{
		{"nameless individual", CodeMissingName, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 SUBM @U1@\n0 @U1@ SUBM\n1 NAME S\n0 @I1@ INDI\n1 SEX M\n0 TRLR\n"},
		{"memberless family", CodeEmptyFamily, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 SUBM @U1@\n0 @U1@ SUBM\n1 NAME S\n0 @F1@ FAM\n1 MARR\n0 TRLR\n"},
		{"long XRef", CodeXRefTooLong, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 SUBM @U1@\n0 @U1@ SUBM\n1 NAME S\n0 " + longXRef + " INDI\n1 NAME A /B/\n0 TRLR\n"},
		{"no submitter, 5.5.1", CodeMissingSUBM, "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n0 TRLR\n"},
		{"no submitter, 5.5", CodeMissingSUBM, "0 HEAD\n1 GEDC\n2 VERS 5.5\n0 TRLR\n"},
		{"ANSEL in 7.0", CodeInvalidEncodingForVersion, "0 HEAD\n1 GEDC\n2 VERS 7.0\n1 CHAR ANSEL\n0 TRLR\n"},
		{"control character in a record", CodeBannedControlCharacter, "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @I1@ INDI\n1 NAME A\x01 /B/\n0 TRLR\n"},
		{"control character in the header", CodeBannedControlCharacter, "0 HEAD\n1 GEDC\n2 VERS 7.0\n1 SOUR app\x02\n2 _TREE t\x03\n1 COPR c\n2 CONT d\x04\n0 TRLR\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := decoder.Decode(strings.NewReader(tc.text))
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			streamed, ok := streamIssues(strings.NewReader(tc.text), false)
			if !ok {
				t.Fatal("streaming pipeline failed")
			}
			requireSameFinding(t, tc.code, streamed, batchStrict(doc))
		})
	}
}

// TestStreamingValidator_SingleRecordChecksHandBuilt covers the codes only a
// document built in code can trigger: a decoded one never holds a nil, an
// unpaired tag holder or a note pointer in both media lists.
func TestStreamingValidator_SingleRecordChecksHandBuilt(t *testing.T) {
	doc := &gedcom.Document{
		Header: &gedcom.Header{Version: gedcom.Version551, DeclaredVersion: gedcom.Version551, Submitter: "@U1@"},
		Records: []*gedcom.Record{
			{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: &gedcom.Individual{
				XRef:  "@I1@",
				Names: []*gedcom.PersonalName{{Full: "A /B/"}, nil},
				SourceCitations: []*gedcom.SourceCitation{{
					SourceXRef: "@S1@",
					Data:       &gedcom.SourceCitationData{TextTags: [][]*gedcom.Tag{{{Level: 4, Tag: "_X"}}}},
				}},
				RefNumberTags: [][]*gedcom.Tag{{{Level: 2, Tag: "_Y"}}},
			}},
			{XRef: "@M1@", Type: gedcom.RecordTypeMedia, Entity: &gedcom.MediaObject{
				XRef:            "@M1@",
				NoteXRefs:       []string{"@N1@", "@N2@"},
				SharedNoteXRefs: []string{"@N2@"},
			}},
			nil,
		},
	}
	for _, r := range doc.Records {
		if r != nil {
			doc.XRefMap = ensureMap(doc.XRefMap)
			doc.XRefMap[r.XRef] = r
		}
	}
	var records []*gedcom.Record
	for _, r := range doc.Records {
		if r != nil {
			records = append(records, r)
		}
	}
	// The nil record is not streamable, so compare on the rest.
	doc.Records = records

	batch := batchStrict(doc)
	streamed := streamRecords(gedcom.Version551, records)
	for _, code := range []string{CodeNilElement, CodeUnpairedTextTags, CodeUnpairedTags, CodeOverlappingNotePointers} {
		t.Run(code, func(t *testing.T) { requireSameFinding(t, code, streamed, batch) })
	}
}

func ensureMap(m map[string]*gedcom.Record) map[string]*gedcom.Record {
	if m == nil {
		return map[string]*gedcom.Record{}
	}
	return m
}

// TestStreamingValidator_NoHeader checks a stream that never sends a HEAD
// gets no header finding and does not panic.
func TestStreamingValidator_NoHeader(t *testing.T) {
	sv := NewStreamingValidator(StreamingOptions{Version: gedcom.Version551, Strictness: StrictnessStrict})
	rec := &gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: &gedcom.Individual{XRef: "@I1@", Names: []*gedcom.PersonalName{{Full: "A /B/"}}}}
	issues := append(sv.ValidateRecord(rec), sv.Finalize()...)
	for _, code := range []string{CodeMissingSUBM, CodeInvalidEncodingForVersion} {
		if got := FilterByCode(issues, code); len(got) != 0 {
			t.Errorf("%s reported without a HEAD: %v", code, got)
		}
	}
	if len(issues) != 0 {
		t.Errorf("issues = %v, want none", issues)
	}
	// A zero-value validator and a HEAD with no tags do not panic either.
	var zero StreamingValidator
	_ = zero.ValidateRecord(&gedcom.Record{Type: "HEAD"})
	_ = zero.ValidateRecord(&gedcom.Record{Type: "HEAD", Tags: []*gedcom.Tag{nil}})
}

// TestStreamingValidator_HeaderChecksOnceAtFirstHead checks the header
// findings come from the HEAD record's own call, once, and Reset re-arms them.
func TestStreamingValidator_HeaderChecksOnceAtFirstHead(t *testing.T) {
	sv := NewStreamingValidator(StreamingOptions{Version: gedcom.Version551})
	head := &gedcom.Record{Type: "HEAD", LineNumber: 1}
	if got := FilterByCode(sv.ValidateRecord(head), CodeMissingSUBM); len(got) != 1 || got[0].LineNumber != 1 {
		t.Fatalf("first HEAD: MISSING_SUBM = %v, want one on line 1", got)
	}
	if got := FilterByCode(sv.ValidateRecord(head), CodeMissingSUBM); len(got) != 0 {
		t.Errorf("second HEAD: MISSING_SUBM = %v, want none", got)
	}
	sv.Reset()
	if got := FilterByCode(sv.ValidateRecord(head), CodeMissingSUBM); len(got) != 1 {
		t.Errorf("after Reset: MISSING_SUBM = %v, want one", got)
	}
}

// TestStreamingValidator_UndeclaredVersion pins the documented difference:
// with no Version, the version checks do not run for a header that declares none.
func TestStreamingValidator_UndeclaredVersion(t *testing.T) {
	sv := NewStreamingValidator(StreamingOptions{})
	issues := sv.ValidateRecord(&gedcom.Record{Type: "HEAD", Tags: []*gedcom.Tag{{Level: 1, Tag: "CHAR", Value: "ANSEL"}}})
	if len(issues) != 0 {
		t.Errorf("issues = %v, want none", issues)
	}
}

// TestStreamingValidator_Declared7Minor checks a declared 7.1, which the
// decoder reads as 7.0, is held to GEDCOM 7.0's rules, as ValidateAll holds it.
func TestStreamingValidator_Declared7Minor(t *testing.T) {
	text := "0 HEAD\n1 GEDC\n2 VERS 7.1\n1 CHAR ANSEL\n0 @ABCDEFGHIJKLMNOPQRSTU@ INDI\n1 NAME A\x01 /B/\n0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(text))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	streamed, ok := streamIssues(strings.NewReader(text), false)
	if !ok {
		t.Fatal("streaming pipeline failed")
	}
	batch := batchStrict(doc)
	requireSameFinding(t, CodeInvalidEncodingForVersion, streamed, batch)
	requireSameFinding(t, CodeBannedControlCharacter, streamed, batch)
	if got := codeKeys(streamed, CodeXRefTooLong); len(got) != 0 {
		t.Errorf("XREF_TOO_LONG on a 7.1 file: %v", got)
	}
}
