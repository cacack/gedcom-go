package validator

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// unpairedTextTagsInput is a citation quoting two passages, each with an
// extension subtag, at record level and under an event.
const unpairedTextTagsInput = "0 HEAD\n1 GEDC\n2 VERS 7.0\n" +
	"0 @I1@ INDI\n1 NAME John /Doe/\n" +
	"1 SOUR @S1@\n2 DATA\n3 TEXT First\n4 _ONE a\n3 TEXT Second\n4 _TWO b\n" +
	"1 BIRT\n2 SOUR @S1@\n3 DATA\n4 TEXT Born\n5 _BRN c\n" +
	"0 @S1@ SOUR\n1 TITL Census\n0 TRLR\n"

func decodeUnpairedTextTags(t *testing.T) *gedcom.Document {
	t.Helper()
	doc, err := decoder.Decode(strings.NewReader(unpairedTextTagsInput))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	return doc
}

func unpairedTextTagsIssues(doc *gedcom.Document) []Issue {
	var found []Issue
	for _, issue := range New().ValidateAll(doc) {
		if issue.Code == CodeUnpairedTextTags {
			found = append(found, issue)
		}
	}
	return found
}

// TestUnpairedTextTags checks that a citation whose TextTags is longer than
// its Text -- a passage removed from Text without its TextTags entry -- is
// reported as UNPAIRED_TEXT_TAGS with the path and both lengths, at record
// and event level, and that a decoded document and in-step edits are not.
// Ref: Issue #1106
func TestUnpairedTextTags(t *testing.T) {
	t.Run("decoded document is clean", func(t *testing.T) {
		if got := unpairedTextTagsIssues(decodeUnpairedTextTags(t)); len(got) != 0 {
			t.Errorf("issues = %v, want none", got)
		}
	})

	t.Run("passage removed without its tags", func(t *testing.T) {
		doc := decodeUnpairedTextTags(t)
		indi := doc.GetIndividual("@I1@")
		data := indi.SourceCitations[0].Data
		data.Text = data.Text[1:]
		birth := indi.Events[0].SourceCitations[0].Data
		birth.Text = nil

		got := unpairedTextTagsIssues(doc)
		if len(got) != 2 {
			t.Fatalf("issues = %v, want 2", got)
		}
		want := []struct{ field, text, textTags string }{
			{"Entity.Events[0].SourceCitations[0].Data.TextTags", "0", "1"},
			{"Entity.SourceCitations[0].Data.TextTags", "1", "2"},
		}
		for _, w := range want {
			var issue *Issue
			for i := range got {
				if got[i].Details["field"] == w.field {
					issue = &got[i]
				}
			}
			if issue == nil {
				t.Errorf("no issue for %s in %v", w.field, got)
				continue
			}
			if issue.Severity != SeverityError || issue.RecordXRef != "@I1@" {
				t.Errorf("issue = %+v, want an error on @I1@", issue)
			}
			if issue.Details["text"] != w.text || issue.Details["textTags"] != w.textTags {
				t.Errorf("%s lengths = text %q, textTags %q; want %q, %q",
					w.field, issue.Details["text"], issue.Details["textTags"], w.text, w.textTags)
			}
			if !strings.Contains(issue.Message, w.field) {
				t.Errorf("message %q does not name %s", issue.Message, w.field)
			}
		}
	})

	t.Run("in-step edits are clean", func(t *testing.T) {
		doc := decodeUnpairedTextTags(t)
		data := doc.GetIndividual("@I1@").SourceCitations[0].Data
		data.Text = data.Text[1:]
		data.TextTags = data.TextTags[1:]
		// A passage appended without tags: TextTags may stop short of Text.
		data.Text = append(data.Text, &gedcom.SourceText{Value: "Third"})
		if got := unpairedTextTagsIssues(doc); len(got) != 0 {
			t.Errorf("issues = %v, want none", got)
		}
	})

	t.Run("skippable", func(t *testing.T) {
		doc := decodeUnpairedTextTags(t)
		doc.GetIndividual("@I1@").SourceCitations[0].Data.Text = nil
		v := NewWithConfig(&ValidatorConfig{SkipRules: []string{CodeUnpairedTextTags}})
		for _, issue := range v.ValidateAll(doc) {
			if issue.Code == CodeUnpairedTextTags {
				t.Errorf("SkipRules kept %+v", issue)
			}
		}
	})
}
