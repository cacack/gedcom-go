package decoder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestSourceCitationDataExtensionTags checks that the extension subtags under
// a citation's DATA reach SourceCitationData.Tags with their subordinates, at
// levels relative to DATA, for a record-level and an event-level citation;
// that DATE and TEXT decode as before; and that no unknown-tag diagnostic is
// raised.
// Ref: Issue #974
func TestSourceCitationDataExtensionTags(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @I1@ INDI
1 SOUR @S1@
2 DATA
3 _WWW https://example.com/record/1
1 BIRT
2 SOUR @S1@
3 DATA
4 DATE 1 JAN 1900
4 _WWW https://example.com/record/123
5 _TYPE index
4 TEXT Born at home
0 @S1@ SOUR
1 TITL Census
0 TRLR
`
	result, err := DecodeWithDiagnostics(strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("DecodeWithDiagnostics() error = %v", err)
	}
	for _, d := range result.Diagnostics {
		if d.Code == CodeUnknownTag {
			t.Errorf("unexpected diagnostic on line %d: %s", d.Line, d.Message)
		}
	}
	indi := result.Document.GetIndividual("@I1@")
	if indi == nil || len(indi.SourceCitations) != 1 || len(indi.Events) != 1 || len(indi.Events[0].SourceCitations) != 1 {
		t.Fatalf("unexpected structure: %+v", indi)
	}

	strip := func(tags []*gedcom.Tag) []gedcom.Tag {
		out := make([]gedcom.Tag, len(tags))
		for i, tag := range tags {
			out[i] = gedcom.Tag{Level: tag.Level, Tag: tag.Tag, Value: tag.Value}
		}
		return out
	}

	record := indi.SourceCitations[0]
	if record.Data == nil {
		t.Fatal("record citation Data = nil")
	}
	if got, want := strip(record.Data.Tags), []gedcom.Tag{{Level: 1, Tag: "_WWW", Value: "https://example.com/record/1"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("record citation Data.Tags = %+v, want %+v", got, want)
	}
	if len(record.Tags) != 0 {
		t.Errorf("record citation Tags = %+v, want none (DATA's lines stay under DATA)", record.Tags)
	}

	event := indi.Events[0].SourceCitations[0]
	if event.Data == nil {
		t.Fatal("event citation Data = nil")
	}
	want := []gedcom.Tag{
		{Level: 1, Tag: "_WWW", Value: "https://example.com/record/123"},
		{Level: 2, Tag: "_TYPE", Value: "index"},
	}
	if got := strip(event.Data.Tags); !reflect.DeepEqual(got, want) {
		t.Errorf("event citation Data.Tags = %+v, want %+v", got, want)
	}
	if event.Data.Date != "1 JAN 1900" {
		t.Errorf("Data.Date = %q, want 1 JAN 1900", event.Data.Date)
	}
	if len(event.Data.Text) != 1 || event.Data.Text[0].Value != "Born at home" {
		t.Errorf("Data.Text = %+v, want one passage \"Born at home\"", event.Data.Text)
	}
	if len(event.Tags) != 0 {
		t.Errorf("event citation Tags = %+v, want none", event.Tags)
	}
}
