package validator

import (
	"os"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// unknownCustomTags returns the tags reported as UNKNOWN_CUSTOM_TAG.
func unknownCustomTags(issues []Issue) []string {
	var tags []string
	for _, issue := range issues {
		if issue.Code == CodeUnknownCustomTag {
			tags = append(tags, issue.Details["tag"])
		}
	}
	return tags
}

func TestValidateCustomTags_SchemaDeclaredTagsInMaximal70(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := decoder.Decode(f)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// An undeclared extension tag in the same document is still reported.
	rec := doc.XRefMap["@I1@"]
	if rec == nil {
		t.Fatal("maximal70.ged has no @I1@")
	}
	rec.Tags = append(rec.Tags, &gedcom.Tag{Level: 1, Tag: "_UNDECLARED", Value: "x"})

	v := NewWithOptions(&ValidateOptions{TagRegistry: NewTagRegistry(), ValidateCustomTags: true})
	got := unknownCustomTags(v.ValidateCustomTags(doc))
	if len(got) != 1 || got[0] != "_UNDECLARED" {
		t.Errorf("UNKNOWN_CUSTOM_TAG tags = %v, want [_UNDECLARED]", got)
	}
}

func TestTagValidator_SchemaDeclaration(t *testing.T) {
	newDoc := func(version gedcom.Version) *gedcom.Document {
		return &gedcom.Document{
			Header: &gedcom.Header{Version: version},
			Schema: &gedcom.SchemaDefinition{TagMappings: map[string]string{"_SKYPEID": "http://xmlns.com/foaf/0.1/skypeID"}},
			Records: []*gedcom.Record{{
				XRef: "@I1@",
				Type: gedcom.RecordTypeIndividual,
				Tags: []*gedcom.Tag{{Level: 1, Tag: "_SKYPEID", Value: "someone"}},
			}},
		}
	}

	t.Run("declared in 7.0 is not unknown", func(t *testing.T) {
		issues := NewTagValidator(NewTagRegistry(), true).Validate(newDoc(gedcom.Version70))
		if len(issues) != 0 {
			t.Errorf("got %v, want no issues", issues)
		}
	})

	t.Run("schema outside 7.0 is ignored", func(t *testing.T) {
		got := unknownCustomTags(NewTagValidator(NewTagRegistry(), true).Validate(newDoc(gedcom.Version551)))
		if len(got) != 1 || got[0] != "_SKYPEID" {
			t.Errorf("UNKNOWN_CUSTOM_TAG tags = %v, want [_SKYPEID]", got)
		}
	})

	t.Run("registry definition still applies", func(t *testing.T) {
		registry := NewTagRegistry()
		if err := registry.Register("_SKYPEID", TagDefinition{AllowedParents: []string{"FAM"}}); err != nil {
			t.Fatal(err)
		}
		issues := NewTagValidator(registry, true).Validate(newDoc(gedcom.Version70))
		if len(issues) != 1 || issues[0].Code != CodeInvalidTagParent {
			t.Errorf("got %v, want one %s", issues, CodeInvalidTagParent)
		}
	})
}
