package merge_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/merge"
)

// TestCombine_TestdataTypedMatchesRedecode pins #1039 on the testdata
// corpus: after Combine, the combined document's typed model (each record's
// Entity, the header's typed fields, Vendor and Schema) equals what decoding
// its encoding gives. Records are checked by combining each file with
// itself under PrefixAllDoc2, which renames every doc2 record; headers by
// combining the header of every file with that of every other, records
// left out. The header's Encoding and DetectedEncoding are left out, since
// the encoder rewrites CHAR to the encoding it writes, and so are Version
// and DeclaredVersion of a header that declares no version, since the
// encoder then writes one, as every version's grammar requires (GEDC.VERS is
// {1:1} in 5.5, 5.5.1 and 7.0), and Decode guesses the version from the
// records.
func TestCombine_TestdataTypedMatchesRedecode(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping corpus walk in -short mode")
	}
	const maxSize = 256 << 10 // files up to 2 MiB pass too, but slowly under -race
	var docs []*gedcom.Document
	var names []string
	err := filepath.Walk("../testdata", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".ged") || info.Size() > maxSize {
			return nil
		}
		f, err := os.Open(path) // #nosec G304 -- path comes from walking the repo's own testdata
		if err != nil {
			return err
		}
		defer f.Close()
		if doc, err := decoder.Decode(f); err == nil {
			docs = append(docs, doc)
			names = append(names, strings.TrimPrefix(filepath.ToSlash(path), "../testdata/"))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking testdata: %v", err)
	}
	opts := merge.CombineOptions{CollisionStrategy: merge.PrefixAllDoc2, Prefix: "B_", IgnoreEncodingMismatch: true}
	headers := make([]*gedcom.Document, len(docs))
	entityRuns, headerRuns := 0, 0
	for i, doc := range docs {
		if out, _, err := merge.Combine(doc, doc, opts); err == nil {
			entityRuns++
			for _, d := range typedDiffs(t, out) {
				t.Errorf("%s with itself: %s", names[i], d)
			}
		}
		headers[i] = &gedcom.Document{Header: doc.Header, Vendor: doc.Vendor, Schema: doc.Schema}
	}
	for i, h1 := range headers {
		for j, h2 := range headers {
			out, _, err := merge.Combine(h1, h2, opts)
			if err != nil {
				continue // versions differ
			}
			headerRuns++
			for _, d := range typedDiffs(t, out) {
				t.Errorf("header of %s + %s: %s", names[i], names[j], d)
			}
		}
	}
	if entityRuns == 0 || headerRuns == 0 {
		t.Fatal("no testdata file was combined")
	}
	t.Logf("%d files combined with themselves, %d header pairs combined", entityRuns, headerRuns)
}

// TestCombine_PointerShapedTextFollowsRemap pins that a text value shaped
// like a pointer, which the line grammar reads as a pointer and so the
// remap rewrites, is rewritten in the typed model too.
func TestCombine_PointerShapedTextFollowsRemap(t *testing.T) {
	const text = `0 HEAD
1 GEDC
2 VERS 5.5.1
1 CHAR UTF-8
0 @R1@ REPO
1 NAME Archive
0 @S1@ SOUR
1 TITL @R1@
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := merge.Combine(doc, doc, merge.CombineOptions{CollisionStrategy: merge.PrefixDoc2, Prefix: "B_"})
	if err != nil {
		t.Fatal(err)
	}
	s := out.GetSource("@B_S1@")
	if s == nil || s.Title != "@B_R1@" {
		t.Fatalf("@B_S1@ = %+v, want Title @B_R1@ as its TITL line says", s)
	}
	if got := out.GetSource("@S1@").Title; got != "@R1@" {
		t.Errorf("doc1's @S1@ Title = %q, want @R1@", got)
	}
	if diffs := typedDiffs(t, out); len(diffs) > 0 {
		t.Errorf("typed model differs from decoded: %q", diffs)
	}
}

// TestCombine_HeaderSourceViewsFollowRawSOUR pins that SourceSystem,
// AncestryTreeID and Vendor, which are read from SOUR, stay doc1's when
// doc1's raw SOUR is the one carried, even when they are empty, and that
// doc2's values are then reported.
func TestCombine_HeaderSourceViewsFollowRawSOUR(t *testing.T) {
	doc1, err := decoder.Decode(strings.NewReader("0 HEAD\n1 SOUR\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n0 TRLR\n"))
	if err != nil {
		t.Fatal(err)
	}
	doc2, err := decoder.Decode(strings.NewReader("0 HEAD\n1 SOUR Ancestry.com Family Trees\n2 _TREE Example Tree\n1 GEDC\n2 VERS 5.5.1\n1 CHAR UTF-8\n0 TRLR\n"))
	if err != nil {
		t.Fatal(err)
	}
	out, report, err := merge.Combine(doc1, doc2, merge.CombineOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if h := out.Header; h.SourceSystem != "" || h.AncestryTreeID != "" || out.Vendor != gedcom.VendorUnknown {
		t.Errorf("SourceSystem = %q, AncestryTreeID = %q, Vendor = %q; want doc1's empty values", h.SourceSystem, h.AncestryTreeID, out.Vendor)
	}
	got := map[string]string{}
	for _, c := range report.HeaderConflicts {
		if c.Field != "Tags.GEDC" && c.Field != "Tags.CHAR" { // two copies of one structure
			got[c.Field] = c.Doc2
		}
	}
	want := map[string]string{
		"SourceSystem":   "Ancestry.com Family Trees",
		"AncestryTreeID": "Example Tree",
		"Vendor":         string(gedcom.VendorAncestry),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("HeaderConflicts by field = %v, want %v", got, want)
	}
	if diffs := typedDiffs(t, out); len(diffs) > 0 {
		t.Errorf("typed model differs from decoded: %q", diffs)
	}
}

// typedDiffs encodes doc, decodes it again and lists where doc's typed
// model differs from the decoded one.
func typedDiffs(t *testing.T, doc *gedcom.Document) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := encoder.Encode(&buf, doc); err != nil {
		return []string{fmt.Sprintf("encode: %v", err)}
	}
	back, err := decoder.Decode(&buf)
	if err != nil {
		return []string{fmt.Sprintf("decode: %v", err)}
	}
	// Where a line was read from is not part of it.
	zeroLineNumbers(reflect.ValueOf(doc), map[uintptr]bool{})
	zeroLineNumbers(reflect.ValueOf(back), map[uintptr]bool{})
	var diffs []string
	h1, h2 := doc.Header.Clone(), back.Header.Clone()
	h1.Tags, h2.Tags = nil, nil
	h1.Encoding, h2.Encoding = "", ""
	h1.DetectedEncoding, h2.DetectedEncoding = "", ""
	if doc.Header.DeclaredVersion == "" {
		// No version is declared: the encoder writes one, and Decode
		// guesses Version from the records.
		h1.Version, h2.Version = "", ""
		h1.DeclaredVersion, h2.DeclaredVersion = "", ""
	}
	if doc.Vendor != back.Vendor {
		diffs = append(diffs, fmt.Sprintf("Vendor = %q, decoded %q", doc.Vendor, back.Vendor))
	}
	if !reflect.DeepEqual(doc.Schema, back.Schema) {
		diffs = append(diffs, fmt.Sprintf("Schema = %+v, decoded %+v", doc.Schema, back.Schema))
	}
	v1, v2 := reflect.ValueOf(h1).Elem(), reflect.ValueOf(h2).Elem()
	for i := range v1.NumField() {
		if f1, f2 := v1.Field(i).Interface(), v2.Field(i).Interface(); !reflect.DeepEqual(f1, f2) {
			diffs = append(diffs, fmt.Sprintf("Header.%s = %+v, decoded %+v", v1.Type().Field(i).Name, f1, f2))
		}
	}
	if len(doc.Records) != len(back.Records) {
		return append(diffs, fmt.Sprintf("%d records, decoded %d", len(doc.Records), len(back.Records)))
	}
	for k, r := range doc.Records {
		if b := back.Records[k]; !reflect.DeepEqual(r.Entity, b.Entity) {
			diffs = append(diffs, fmt.Sprintf("%s entity: %+v, decoded %+v", r.XRef, r.Entity, b.Entity))
		}
	}
	return diffs
}

// zeroLineNumbers sets every LineNumber field reachable from v to 0.
func zeroLineNumbers(v reflect.Value, seen map[uintptr]bool) {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() || seen[v.Pointer()] {
			return
		}
		seen[v.Pointer()] = true
		zeroLineNumbers(v.Elem(), seen)
	case reflect.Interface:
		if !v.IsNil() {
			zeroLineNumbers(v.Elem(), seen)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Field(i)
			if !f.CanSet() {
				continue
			}
			if v.Type().Field(i).Name == "LineNumber" && f.Kind() == reflect.Int {
				f.SetInt(0)
				continue
			}
			zeroLineNumbers(f, seen)
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			zeroLineNumbers(v.Index(i), seen)
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			zeroLineNumbers(v.MapIndex(k), seen)
		}
	}
}
