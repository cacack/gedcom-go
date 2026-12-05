package validator

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// unpairedTagsInput holds an extension subtag under a REFN, an EXID, a name's
// TRAN and a place's TRAN, each the second of its kind.
const unpairedTagsInput = "0 HEAD\n1 GEDC\n2 VERS 7.0\n" +
	"0 @I1@ INDI\n1 NAME John /Doe/\n2 TRAN Jean\n2 TRAN Johann\n3 _TR t\n" +
	"1 BIRT\n2 PLAC Paris\n3 TRAN Parigi\n3 TRAN Parijs\n4 _PT p\n" +
	"1 REFN 1\n1 REFN 2\n2 _RF r\n1 EXID a\n2 TYPE http://example.com\n1 EXID b\n2 TYPE http://example.com\n2 _EX e\n" +
	"0 TRLR\n"

func decodeUnpairedTags(t *testing.T) *gedcom.Document {
	t.Helper()
	doc, err := decoder.Decode(strings.NewReader(unpairedTagsInput))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	return doc
}

func unpairedTagsIssues(doc *gedcom.Document) []Issue {
	var found []Issue
	for _, issue := range New().ValidateAll(doc) {
		if issue.Code == CodeUnpairedTags {
			found = append(found, issue)
		}
	}
	return found
}

// TestUnpairedTags checks that an index-aligned holder of extension subtags
// longer than the slice it is aligned with -- an element removed without its
// entry -- is reported as UNPAIRED_TAGS with the path, the partner and both
// lengths, and that a decoded document and in-step edits are not.
// Ref: Issue #1111
func TestUnpairedTags(t *testing.T) {
	t.Run("decoded document is clean", func(t *testing.T) {
		if got := unpairedTagsIssues(decodeUnpairedTags(t)); len(got) != 0 {
			t.Errorf("issues = %v, want none", got)
		}
	})

	t.Run("elements removed without their tags", func(t *testing.T) {
		doc := decodeUnpairedTags(t)
		indi := doc.GetIndividual("@I1@")
		indi.RefNumbers = indi.RefNumbers[:1]
		indi.ExternalIDs = nil
		indi.Names[0].Transliterations = indi.Names[0].Transliterations[1:]
		indi.Events[0].PlaceDetail.Translations = nil

		want := map[string][3]string{
			"Entity.RefNumberTags":                         {"RefNumbers", "1", "2"},
			"Entity.ExternalIDTags":                        {"ExternalIDs", "0", "2"},
			"Entity.Names[0].TransliterationTags":          {"Transliterations", "1", "2"},
			"Entity.Events[0].PlaceDetail.TranslationTags": {"Translations", "0", "2"},
		}
		got := unpairedTagsIssues(doc)
		if len(got) != len(want) {
			t.Fatalf("issues = %v, want %d", got, len(want))
		}
		for _, issue := range got {
			field := issue.Details["field"]
			w, ok := want[field]
			if !ok {
				t.Errorf("unexpected issue for %s: %+v", field, issue)
				continue
			}
			if issue.Severity != SeverityError || issue.RecordXRef != "@I1@" {
				t.Errorf("issue = %+v, want an error on @I1@", issue)
			}
			if issue.Details["partner"] != w[0] || issue.Details["elements"] != w[1] || issue.Details["tags"] != w[2] {
				t.Errorf("%s details = %v, want partner %s, elements %s, tags %s", field, issue.Details, w[0], w[1], w[2])
			}
			if !strings.Contains(issue.Message, field) {
				t.Errorf("message %q does not name %s", issue.Message, field)
			}
		}
	})

	t.Run("in-step edits are clean", func(t *testing.T) {
		doc := decodeUnpairedTags(t)
		indi := doc.GetIndividual("@I1@")
		indi.RefNumbers = indi.RefNumbers[1:]
		indi.RefNumberTags = indi.RefNumberTags[1:]
		// An element appended without tags: the holder may stop short.
		indi.ExternalIDs = append(indi.ExternalIDs, &gedcom.ExternalID{Value: "c"})
		if got := unpairedTagsIssues(doc); len(got) != 0 {
			t.Errorf("issues = %v, want none", got)
		}
	})

	t.Run("skippable", func(t *testing.T) {
		doc := decodeUnpairedTags(t)
		doc.GetIndividual("@I1@").RefNumbers = nil
		v := NewWithConfig(&ValidatorConfig{SkipRules: []string{CodeUnpairedTags}})
		for _, issue := range v.ValidateAll(doc) {
			if issue.Code == CodeUnpairedTags {
				t.Errorf("SkipRules kept %+v", issue)
			}
		}
	})
}

// TestUnpairedTagsCoversEveryHolder checks that every index-aligned holder of
// extension subtags (a [][]*gedcom.Tag field) on a type a record reaches has a
// partner slice in alignedPartners, and that a holder longer than it is
// reported, so a holder added later cannot drift unreported.
// Ref: Issue #1111
func TestUnpairedTagsCoversEveryHolder(t *testing.T) {
	types := map[reflect.Type]bool{}
	var collect func(reflect.Type)
	collect = func(rt reflect.Type) {
		for rt.Kind() == reflect.Pointer || rt.Kind() == reflect.Slice {
			rt = rt.Elem()
		}
		if rt.Kind() != reflect.Struct || types[rt] {
			return
		}
		types[rt] = true
		for i := 0; i < rt.NumField(); i++ {
			if f := rt.Field(i); f.IsExported() {
				collect(f.Type)
			}
		}
	}
	for _, entity := range []any{gedcom.Document{}, gedcom.Individual{}, gedcom.Family{}, gedcom.Source{},
		gedcom.Repository{}, gedcom.Note{}, gedcom.MediaObject{}, gedcom.Submitter{}, gedcom.Submission{},
		gedcom.SharedNote{}} {
		collect(reflect.TypeOf(entity))
	}

	var holders []string
	for rt := range types {
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			if f.Type != tagListsType {
				continue
			}
			name := rt.Name() + "." + f.Name
			holders = append(holders, name)
			partner, ok := rt.FieldByName(alignedPartners[f.Name])
			if !ok || partner.Type.Kind() != reflect.Slice {
				t.Errorf("%s has no partner slice in alignedPartners", name)
				continue
			}
			v := reflect.New(rt).Elem()
			v.Field(i).Set(reflect.ValueOf([][]*gedcom.Tag{nil}))
			w := &nilWalker{}
			w.walkStruct(v)
			wantCode := CodeUnpairedTags
			if f.Name == "TextTags" {
				wantCode = CodeUnpairedTextTags
			}
			if len(w.issues) != 1 || w.issues[0].Code != wantCode {
				t.Errorf("%s one entry past an empty %s: issues = %v, want one %s", name, partner.Name, w.issues, wantCode)
			}
		}
	}
	sort.Strings(holders)
	if len(holders) < 30 {
		t.Errorf("found %d holders, want every one #1111 added: %v", len(holders), holders)
	}
}
