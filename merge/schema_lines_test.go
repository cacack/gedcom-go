package merge_test

import (
	"reflect"
	"testing"

	"github.com/cacack/gedcom-go/v3/merge"
)

// TestCombine_SchemaLinesNotCarried pins #1068: every line of doc2's SCHMA
// is either in the combined header or reported as a "Tags.SCHMA" conflict
// giving the line. A line beneath a TAG doc1 maps is carried when doc1's
// TAG holds it too; a TAG doc1 maps to another URI is reported as
// "Schema.<TAG>" and not again.
func TestCombine_SchemaLinesNotCarried(t *testing.T) {
	doc1 := decodeSchemaDoc(t, "1 SCHMA\n2 TAG _FOO http://a/foo\n3 _NOTE kept\n2 TAG _BAZ http://a/baz\n", "I1")
	doc2 := decodeSchemaDoc(t, "1 SCHMA\n"+
		"2 TAG _FOO http://a/foo\n3 _NOTE kept\n3 _NOTE dropped\n"+ // doc1 maps _FOO
		"2 _EXT one\n3 _SUB two\n"+ // not a TAG
		"2 TAG _BAZ http://b/baz\n3 _NOTE under a conflict\n"+ // mapped to another URI
		"2 TAG _NOURI\n"+ // maps nothing
		"2 TAG _BAR http://b/bar\n3 _NOTE carried\n", // added with its lines
		"I2")
	out, report, err := merge.Combine(doc1, doc2, merge.CombineOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var got []merge.HeaderConflict
	for _, c := range report.HeaderConflicts {
		if c.Field == "Tags.SCHMA" || c.Field == "Schema._BAZ" {
			got = append(got, c)
		}
	}
	want := []merge.HeaderConflict{
		{Field: "Schema._BAZ", Doc1: "http://a/baz", Doc2: "http://b/baz"},
		{Field: "Tags.SCHMA", Doc1: "kept", Doc2: "3 _NOTE dropped"},
		{Field: "Tags.SCHMA", Doc1: "kept", Doc2: "2 _EXT one"},
		{Field: "Tags.SCHMA", Doc1: "kept", Doc2: "3 _SUB two"},
		{Field: "Tags.SCHMA", Doc1: "kept", Doc2: "3 _NOTE under a conflict"},
		{Field: "Tags.SCHMA", Doc1: "kept", Doc2: "2 TAG _NOURI"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("conflicts =\n%+v\nwant\n%+v", got, want)
	}
	var lines []string
	for _, tag := range out.Header.Tags {
		if tag.Level >= 2 && (tag.Tag == "TAG" || tag.Tag == "_NOTE") {
			lines = append(lines, tag.Tag+" "+tag.Value)
		}
	}
	wantLines := []string{"TAG _FOO http://a/foo", "_NOTE kept", "TAG _BAZ http://a/baz", "TAG _BAR http://b/bar", "_NOTE carried"}
	if !reflect.DeepEqual(lines, wantLines) {
		t.Errorf("SCHMA lines = %q, want %q", lines, wantLines)
	}
}
