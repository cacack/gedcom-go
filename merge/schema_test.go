package merge_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/merge"
)

// decodeSchemaDoc decodes a GEDCOM 7.0 document whose header holds schema
// (its SCHMA structure, if any) and whose one record is @<xref>@.
func decodeSchemaDoc(t *testing.T, schema, xref string) *gedcom.Document {
	t.Helper()
	doc, err := decoder.Decode(strings.NewReader("0 HEAD\n1 GEDC\n2 VERS 7.0\n" + schema +
		"0 @" + xref + "@ INDI\n0 TRLR\n"))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return doc
}

// TestCombine_SchemaUnion pins #1037: Combine unions the two documents'
// SCHMA tag mappings, keeps doc1's URI for a tag both map, reports that tag
// with both URIs, and writes a header that reads back as the union.
func TestCombine_SchemaUnion(t *testing.T) {
	tests := []struct {
		name      string
		schema1   string
		schema2   string
		opts      merge.CombineOptions
		want      map[string]string
		conflicts []merge.HeaderConflict
		// tagLines is the SCHMA.TAG lines the encoded header holds, in order.
		tagLines []string
	}{
		{
			name:    "union with a conflicting tag",
			schema1: "1 SCHMA\n2 TAG _FOO http://a/foo\n",
			schema2: "1 SCHMA\n2 TAG _BAR http://b/bar\n2 TAG _FOO http://b/other\n",
			want:    map[string]string{"_FOO": "http://a/foo", "_BAR": "http://b/bar"},
			conflicts: []merge.HeaderConflict{
				{Field: "Schema._FOO", Doc1: "http://a/foo", Doc2: "http://b/other"},
			},
			tagLines: []string{"2 TAG _FOO http://a/foo", "2 TAG _BAR http://b/bar"},
		},
		{
			name:     "equal schemas",
			schema1:  "1 SCHMA\n2 TAG _FOO http://a/foo\n",
			schema2:  "1 SCHMA\n2 TAG _FOO http://a/foo\n",
			want:     map[string]string{"_FOO": "http://a/foo"},
			tagLines: []string{"2 TAG _FOO http://a/foo"},
		},
		{
			name:     "doc1 has no SCHMA",
			schema2:  "1 SCHMA\n2 TAG _BAR http://b/bar\n",
			want:     map[string]string{"_BAR": "http://b/bar"},
			tagLines: []string{"2 TAG _BAR http://b/bar"},
		},
		{
			name:     "doc2 has no SCHMA",
			schema1:  "1 SCHMA\n2 TAG _FOO http://a/foo\n",
			want:     map[string]string{"_FOO": "http://a/foo"},
			tagLines: []string{"2 TAG _FOO http://a/foo"},
		},
		{
			name:    "doc2's TAG lines are carried with the lines beneath them, in tag order",
			schema1: "1 SCHMA\n2 TAG _FOO http://a/foo\n2 _X kept\n",
			schema2: "1 SCHMA\n2 TAG _ZED http://b/zed\n2 TAG _BAR http://b/bar\n3 _NOTE carried\n",
			want:    map[string]string{"_FOO": "http://a/foo", "_BAR": "http://b/bar", "_ZED": "http://b/zed"},
			tagLines: []string{
				"2 TAG _FOO http://a/foo", "2 _X kept", "2 TAG _BAR http://b/bar", "3 _NOTE carried", "2 TAG _ZED http://b/zed",
			},
		},
		{
			name:    "KeepFirstHeader keeps doc1's schema alone",
			schema1: "1 SCHMA\n2 TAG _FOO http://a/foo\n",
			schema2: "1 SCHMA\n2 TAG _BAR http://b/bar\n",
			opts:    merge.CombineOptions{KeepFirstHeader: true},
			want:    map[string]string{"_FOO": "http://a/foo"},
			conflicts: []merge.HeaderConflict{
				{Field: "Schema", Doc1: "1 tag mapping(s)", Doc2: "1 tag mapping(s)"},
			},
			tagLines: []string{"2 TAG _FOO http://a/foo"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc1 := decodeSchemaDoc(t, tt.schema1, "I1")
			doc2 := decodeSchemaDoc(t, tt.schema2, "I2")

			out, report, err := merge.Combine(doc1, doc2, tt.opts)
			if err != nil {
				t.Fatalf("Combine: %v", err)
			}
			if out.Schema == nil || !reflect.DeepEqual(out.Schema.TagMappings, tt.want) {
				t.Errorf("Schema = %+v, want %v", out.Schema, tt.want)
			}
			var conflicts []merge.HeaderConflict
			for _, c := range report.HeaderConflicts {
				if strings.HasPrefix(c.Field, "Schema") || c.Field == "Tags.SCHMA" {
					conflicts = append(conflicts, c)
				}
			}
			if !reflect.DeepEqual(conflicts, tt.conflicts) {
				t.Errorf("schema conflicts = %+v, want %+v", conflicts, tt.conflicts)
			}

			var buf bytes.Buffer
			if err := encoder.Encode(&buf, out); err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if got := schemaLines(buf.String()); !reflect.DeepEqual(got, tt.tagLines) {
				t.Errorf("encoded SCHMA lines = %q, want %q", got, tt.tagLines)
			}
			back, err := decoder.Decode(&buf)
			if err != nil {
				t.Fatalf("decode output: %v", err)
			}
			if back.Schema == nil || !reflect.DeepEqual(back.Schema.TagMappings, tt.want) {
				t.Errorf("Schema read back = %+v, want %v", back.Schema, tt.want)
			}

			if again := decodeSchemaDoc(t, tt.schema1, "I1"); !reflect.DeepEqual(doc1.Header, again.Header) {
				t.Error("Combine modified doc1's header")
			}
		})
	}
}

// schemaLines returns the lines beneath the one "1 SCHMA" of an encoded
// file, failing the comparison with an extra marker when there are two.
func schemaLines(text string) []string {
	var lines []string
	in, seen := false, false
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		line = strings.TrimRight(line, "\r")
		switch {
		case line == "1 SCHMA":
			if seen {
				lines = append(lines, "<second SCHMA>")
			}
			in, seen = true, true
		case in && !strings.HasPrefix(line, "0 ") && !strings.HasPrefix(line, "1 "):
			lines = append(lines, line)
		default:
			in = false
		}
	}
	return lines
}

// TestCombine_SchemaUnionHandBuilt pins the union for documents assembled in
// memory, whose Schema has no raw SCHMA behind it.
func TestCombine_SchemaUnionHandBuilt(t *testing.T) {
	doc1 := docWith(indRec("@I1@"))
	doc1.Schema = &gedcom.SchemaDefinition{TagMappings: map[string]string{"_A": "http://a/a", "_C": "http://a/c"}}
	doc2 := docWith(indRec("@I2@"))
	doc2.Schema = &gedcom.SchemaDefinition{TagMappings: map[string]string{"_A": "http://b/a", "_B": "http://b/b", "_C": "http://b/c"}}

	out, report, err := merge.Combine(doc1, doc2, merge.CombineOptions{})
	if err != nil {
		t.Fatalf("Combine: %v", err)
	}
	want := map[string]string{"_A": "http://a/a", "_B": "http://b/b", "_C": "http://a/c"}
	if !reflect.DeepEqual(out.Schema.TagMappings, want) {
		t.Errorf("Schema = %v, want %v", out.Schema.TagMappings, want)
	}
	wantConflicts := []merge.HeaderConflict{
		{Field: "Schema._A", Doc1: "http://a/a", Doc2: "http://b/a"},
		{Field: "Schema._C", Doc1: "http://a/c", Doc2: "http://b/c"},
	}
	if !reflect.DeepEqual(report.HeaderConflicts, wantConflicts) {
		t.Errorf("HeaderConflicts = %+v, want %+v", report.HeaderConflicts, wantConflicts)
	}
	if doc1.Schema.TagMappings["_B"] != "" {
		t.Error("Combine modified doc1's Schema")
	}

	// A doc1 with no schema at all takes doc2's.
	doc1.Schema = nil
	out, report, err = merge.Combine(doc1, doc2, merge.CombineOptions{})
	if err != nil {
		t.Fatalf("Combine: %v", err)
	}
	if !reflect.DeepEqual(out.Schema.TagMappings, doc2.Schema.TagMappings) || len(report.HeaderConflicts) != 0 {
		t.Errorf("Schema = %v, conflicts %+v; want doc2's and none", out.Schema.TagMappings, report.HeaderConflicts)
	}
}

// TestCombine_SchemaUnionIntoDecodedHeader pins that a mapping of a hand-built
// doc2, which has no TAG line of its own, is written into doc1's raw SCHMA as
// "2 TAG <tag> <uri>", since the encoder writes a decoded header from its tags.
func TestCombine_SchemaUnionIntoDecodedHeader(t *testing.T) {
	doc1 := decodeSchemaDoc(t, "1 SCHMA\n2 TAG _FOO http://a/foo\n", "I1")
	doc2 := docWith(indRec("@I2@"))
	doc2.Schema = &gedcom.SchemaDefinition{TagMappings: map[string]string{"_BAR": "http://b/bar"}}

	out, _, err := merge.Combine(doc1, doc2, merge.CombineOptions{})
	if err != nil {
		t.Fatalf("Combine: %v", err)
	}
	var buf bytes.Buffer
	if err := encoder.Encode(&buf, out); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	want := []string{"2 TAG _FOO http://a/foo", "2 TAG _BAR http://b/bar"}
	if got := schemaLines(buf.String()); !reflect.DeepEqual(got, want) {
		t.Errorf("encoded SCHMA lines = %q, want %q", got, want)
	}
}

// TestCombine_SchemaUnionRawAgreesWithTyped pins that the encoded SCHMA says
// what the combined Schema says when only one side's schema has raw lines
// behind it: a hand-built doc1's URI wins over the TAG line of the SCHMA
// adopted from doc2, and a decoded 7.0 doc1 with no SCHMA is given one for a
// hand-built doc2's mappings.
func TestCombine_SchemaUnionRawAgreesWithTyped(t *testing.T) {
	tests := []struct {
		name       string
		doc1, doc2 func(t *testing.T) *gedcom.Document
		want       map[string]string
		tagLines   []string
	}{
		{
			name: "hand-built doc1, decoded doc2",
			doc1: func(t *testing.T) *gedcom.Document {
				d := docWith(indRec("@I1@"))
				d.Schema = &gedcom.SchemaDefinition{TagMappings: map[string]string{"_FOO": "http://a/foo", "_ZED": "http://a/zed"}}
				return d
			},
			doc2: func(t *testing.T) *gedcom.Document {
				return decodeSchemaDoc(t, "1 SCHMA\n2 TAG _BAR http://b/bar\n2 TAG _FOO http://b/other\n", "I2")
			},
			want:     map[string]string{"_FOO": "http://a/foo", "_BAR": "http://b/bar", "_ZED": "http://a/zed"},
			tagLines: []string{"2 TAG _BAR http://b/bar", "2 TAG _FOO http://a/foo", "2 TAG _ZED http://a/zed"},
		},
		{
			name: "decoded doc1 without SCHMA, hand-built doc2",
			doc1: func(t *testing.T) *gedcom.Document { return decodeSchemaDoc(t, "", "I1") },
			doc2: func(t *testing.T) *gedcom.Document {
				d := docWith(indRec("@I2@"))
				d.Schema = &gedcom.SchemaDefinition{TagMappings: map[string]string{"_BAR": "http://b/bar"}}
				return d
			},
			want:     map[string]string{"_BAR": "http://b/bar"},
			tagLines: []string{"2 TAG _BAR http://b/bar"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, _, err := merge.Combine(tt.doc1(t), tt.doc2(t), merge.CombineOptions{})
			if err != nil {
				t.Fatalf("Combine: %v", err)
			}
			if !reflect.DeepEqual(out.Schema.TagMappings, tt.want) {
				t.Errorf("Schema = %v, want %v", out.Schema.TagMappings, tt.want)
			}
			var buf bytes.Buffer
			if err := encoder.Encode(&buf, out); err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if got := schemaLines(buf.String()); !reflect.DeepEqual(got, tt.tagLines) {
				t.Errorf("encoded SCHMA lines = %q, want %q", got, tt.tagLines)
			}
			back, err := decoder.Decode(&buf)
			if err != nil {
				t.Fatalf("decode output: %v", err)
			}
			if back.Schema == nil || !reflect.DeepEqual(back.Schema.TagMappings, tt.want) {
				t.Errorf("Schema read back = %+v, want %v", back.Schema, tt.want)
			}
		})
	}
}
