package encoder

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestEventAttributeChildTagsEncode checks, at 5.5.1 and 7.0, that a record
// built from typed fields writes Event.Tags, Attribute.Tags and
// Family.ChildExtensions after the owner's typed lines, re-levelled under it;
// and that a standard tag, an extension the owner types (_UID, _FREL), a line
// before the first level-1 tag, and a ChildExtension whose XRef is not a child
// are not written from them.
// Ref: Issue #1009
func TestEventAttributeChildTagsEncode(t *testing.T) {
	for _, version := range []gedcom.Version{gedcom.Version551, gedcom.Version70} {
		t.Run(string(version), func(t *testing.T) {
			// Each block opens with lines not written from Tags: a line
			// before the first level-1 tag, a standard tag, and the
			// extension the owner holds in a field (typed).
			block := func(typed, value string) []*gedcom.Tag {
				return []*gedcom.Tag{
					{Level: 2, Tag: "_STRAY", Value: "orphan"},
					{Level: 1, Tag: "DATE", Value: "ignored"},
					{Level: 1, Tag: typed, Value: "ignored"},
					{Level: 1, Tag: "_XYZ", Value: value},
					{Level: 2, Tag: "_SUB", Value: "x"},
				}
			}
			doc := &gedcom.Document{
				Header: &gedcom.Header{Version: version},
				Records: []*gedcom.Record{
					{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: &gedcom.Individual{
						XRef:       "@I1@",
						Events:     []*gedcom.Event{{Type: gedcom.EventBirth, Date: "1850", Tags: block("_UID", "value")}},
						Attributes: []*gedcom.Attribute{{Type: gedcom.AttributeOccupation, Value: "Farmer", Tags: block("_UID", "attr")}},
					}},
					{XRef: "@F1@", Type: gedcom.RecordTypeFamily, Entity: &gedcom.Family{
						XRef:       "@F1@",
						Children:   []string{"@I1@", "@I1@"},
						ChildLinks: []gedcom.ChildLink{{XRef: "@I1@", FatherRelation: "Natural"}},
						ChildExtensions: []gedcom.ChildExtension{
							{XRef: "@I1@", Tags: block("_FREL", "child")},
							{XRef: "@I1@", Tags: []*gedcom.Tag{{Level: 1, Tag: "_XYZ", Value: "second"}}},
							{XRef: "@I9@", Tags: []*gedcom.Tag{{Level: 1, Tag: "_XYZ", Value: "unmatched"}}},
						},
						Events: []*gedcom.Event{{Type: gedcom.EventMarriage, Tags: block("_UID", "fam")}},
					}},
				},
			}

			var buf bytes.Buffer
			if err := Encode(&buf, doc); err != nil {
				t.Fatalf("Encode() error = %v", err)
			}
			out := buf.String()
			for _, want := range []string{
				"\n1 BIRT\n2 DATE 1850\n2 _XYZ value\n3 _SUB x\n",
				"\n1 OCCU Farmer\n2 _XYZ attr\n3 _SUB x\n",
				"\n1 CHIL @I1@\n2 _FREL Natural\n2 _XYZ child\n3 _SUB x\n1 CHIL @I1@\n2 _XYZ second\n",
				"\n1 MARR\n2 _XYZ fam\n3 _SUB x\n",
			} {
				if !strings.Contains(out, want) {
					t.Errorf("output lacks %q\n%s", want, out)
				}
			}
			for _, absent := range []string{"ignored", "orphan", "unmatched"} {
				if strings.Contains(out, absent) {
					t.Errorf("output writes %q from Tags\n%s", absent, out)
				}
			}
		})
	}
}

// TestEventAttributeChildTagsRoundTrip checks, at 5.5.1 and 7.0, that a
// decoded record written from its entity (Record.Tags cleared) gives back an
// event's, an attribute's and a CHIL's extension subtags line for line.
// Ref: Issue #1009
func TestEventAttributeChildTagsRoundTrip(t *testing.T) {
	for _, vers := range []string{"5.5.1", "7.0"} {
		t.Run(vers, func(t *testing.T) {
			records := "0 @I1@ INDI\n" +
				"1 BIRT\n2 DATE 1850\n2 _XYZ value\n3 _SUB x\n" +
				"1 OCCU Farmer\n2 PLAC Here\n2 _XYZ attr\n3 _SUB x\n" +
				"1 FAMC @F1@\n" +
				"0 @F1@ FAM\n" +
				"1 CHIL @I1@\n2 _FREL Natural\n2 _MREL Adopted\n2 _XYZ child\n3 _SUB y\n" +
				"1 MARR\n2 DATE 1870\n2 _XYZ fam\n" +
				"0 TRLR\n"
			in := "0 HEAD\n1 GEDC\n2 VERS " + vers + "\n" + records
			doc, err := decoder.Decode(strings.NewReader(in))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			for _, rec := range doc.Records {
				rec.Tags = nil
			}
			var buf bytes.Buffer
			if err := Encode(&buf, doc); err != nil {
				t.Fatalf("Encode() error = %v", err)
			}
			if out := buf.String(); !strings.HasSuffix(out, records) {
				t.Errorf("records not written line for line from the entity\ngot:\n%s\nwant suffix:\n%s", out, records)
			}
		})
	}
}

// TestSyncTagsWritesEventExtensionEdit checks that an edit made through
// Event.Tags and Family.ChildExtensions reaches the output after SyncTags,
// once, and that editing a typed field keeps an untouched extension once.
// Ref: Issue #1009
func TestSyncTagsWritesEventExtensionEdit(t *testing.T) {
	in := "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n" +
		"0 @I1@ INDI\n1 BIRT\n2 DATE 1850\n2 _XYZ value\n1 OCCU Farmer\n2 _XYZ attr\n1 FAMC @F1@\n" +
		"0 @F1@ FAM\n1 CHIL @I1@\n2 _XYZ child\n0 TRLR\n"
	doc, err := decoder.Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	indi := doc.GetIndividual("@I1@")
	indi.Events[0].Tags[0].Value = "edited"
	indi.Attributes[0].Date = "1880"
	doc.GetFamily("@F1@").ChildExtensions[0].Tags[0].Value = "child edited"
	if err := SyncTags(doc); err != nil {
		t.Fatalf("SyncTags() error = %v", err)
	}
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"\n1 BIRT\n2 DATE 1850\n2 _XYZ edited\n",
		"\n1 OCCU Farmer\n2 DATE 1880\n2 _XYZ attr\n",
		"\n1 CHIL @I1@\n2 _XYZ child edited\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	if n := strings.Count(out, "_XYZ"); n != 3 {
		t.Errorf("_XYZ written %d times, want 3\n%s", n, out)
	}
}
