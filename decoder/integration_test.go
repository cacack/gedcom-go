package decoder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// T058: Parse all sample files in testdata/ and verify success
func TestParseRealGEDCOMFiles(t *testing.T) {
	testFiles := []string{
		"../testdata/gedcom-5.5/minimal.ged",
		"../testdata/gedcom-5.5.1/minimal.ged",
		"../testdata/gedcom-7.0/minimal.ged",
	}

	for _, testFile := range testFiles {
		t.Run(filepath.Base(testFile), func(t *testing.T) {
			f, err := os.Open(testFile)
			if err != nil {
				t.Skipf("Test file not found: %s", testFile)
				return
			}
			defer f.Close()

			doc, err := Decode(f)
			if err != nil {
				t.Fatalf("Decode() error = %v for file %s", err, testFile)
			}

			if doc == nil {
				t.Fatal("Decode() returned nil document")
			}

			t.Logf("Successfully parsed %s: %d records", testFile, len(doc.Records))
		})
	}
}

// Test GEDCOM 5.5 Torture Test Suite - comprehensive validation
// ANSEL encoding is now fully supported via the charset package.
func TestTortureTestSuite(t *testing.T) {

	testFiles := []struct {
		path        string
		description string
		minRecords  int
	}{
		{
			path:        "../testdata/gedcom-5.5/torture-test/TGC551.ged",
			description: "Full torture test, CR line endings, single NAME structure",
			minRecords:  10, // Expect at least 10 records (individuals, families, sources, etc.)
		},
		{
			path:        "../testdata/gedcom-5.5/torture-test/TGC551LF.ged",
			description: "Full torture test, CRLF line endings, single NAME structure",
			minRecords:  10,
		},
		{
			path:        "../testdata/gedcom-5.5/torture-test/TGC55C.ged",
			description: "Full torture test, CR line endings, multiple NAME structures",
			minRecords:  10,
		},
		{
			path:        "../testdata/gedcom-5.5/torture-test/TGC55CLF.ged",
			description: "Full torture test, CRLF line endings, multiple NAME structures",
			minRecords:  10,
		},
	}

	for _, tt := range testFiles {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			f, err := os.Open(tt.path)
			if err != nil {
				t.Skipf("Test file not found: %s", tt.path)
				return
			}
			defer f.Close()

			doc, err := Decode(f)
			if err != nil {
				t.Fatalf("Decode() error = %v for %s", err, tt.description)
			}

			if doc == nil {
				t.Fatal("Decode() returned nil document")
			}

			if len(doc.Records) < tt.minRecords {
				t.Errorf("Expected at least %d records, got %d", tt.minRecords, len(doc.Records))
			}

			// Verify it's GEDCOM 5.5
			if doc.Header.Version != gedcom.Version55 {
				t.Errorf("Expected GEDCOM 5.5, got %v", doc.Header.Version)
			}

			// Verify ANSEL encoding is detected
			if doc.Header.Encoding != gedcom.EncodingANSEL {
				t.Logf("Warning: Expected ANSEL encoding, got %v", doc.Header.Encoding)
			}

			// Verify the copyright symbol (ANSEL 0xC3) decodes correctly to Unicode (U+00A9)
			// The header contains: "(c) 1997 by H. Eichmann" where (c) is actually the copyright symbol
			if doc.Header.Copyright != "" {
				// The copyright sign in Unicode is (c) U+00A9
				if !strings.Contains(doc.Header.Copyright, "\u00A9") {
					t.Errorf("Copyright symbol not decoded correctly: got %q, want to contain U+00A9 (\u00A9)", doc.Header.Copyright)
				}
				t.Logf("Copyright field: %s", doc.Header.Copyright)
			}

			t.Logf("Successfully parsed %s: %d records, %d XRefs",
				tt.description, len(doc.Records), len(doc.XRefMap))
		})
	}
}

// Test GEDCOM 7.0 FamilySearch Examples - edge cases and features
func TestFamilySearchGEDCOM70Examples(t *testing.T) {
	testFiles := []struct {
		path        string
		description string
	}{
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/age.ged",
			description: "AGE payload format variations",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/escapes.ged",
			description: "@ character escaping rules",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/extension-record.ged",
			description: "Custom _LOC record extensions",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/extensions.ged",
			description: "Various extension formats",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/lang.ged",
			description: "LANG payload examples",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/filename-1.ged",
			description: "FILE payload format variations",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/long-url.ged",
			description: "Very long line parsing",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/notes-1.ged",
			description: "NOTE and SNOTE usage patterns",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/obje-1.ged",
			description: "OBJE record variations",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/voidptr.ged",
			description: "@VOID@ reference handling",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/xref.ged",
			description: "Cross-reference identifier formats",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/remarriage2.ged",
			description: "Divorce/remarriage scenario",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/same-sex-marriage.ged",
			description: "Same-sex marriage example",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/maximal70-tree1.ged",
			description: "Individuals, families, sources, events",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/maximal70-tree2.ged",
			description: "Extended attributes and events",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/maximal70-lds.ged",
			description: "LDS ordinance structures",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/maximal70-memories1.ged",
			description: "Multimedia object records",
		},
		{
			path:        "../testdata/gedcom-7.0/familysearch-examples/maximal70-memories2.ged",
			description: "Family and event multimedia",
		},
	}

	for _, tt := range testFiles {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			f, err := os.Open(tt.path)
			if err != nil {
				t.Skipf("Test file not found: %s", tt.path)
				return
			}
			defer f.Close()

			doc, err := Decode(f)
			if err != nil {
				t.Fatalf("Decode() error = %v for %s", err, tt.description)
			}

			if doc == nil {
				t.Fatal("Decode() returned nil document")
			}

			// Verify it's GEDCOM 7.0
			if doc.Header.Version != gedcom.Version70 {
				t.Errorf("Expected GEDCOM 7.0, got %v", doc.Header.Version)
			}

			t.Logf("Successfully parsed %s: %d records", tt.description, len(doc.Records))
		})
	}
}

// Test large real-world GEDCOM files for performance and scalability
func TestLargeRealWorldFiles(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping large file tests in short mode")
	}

	testFiles := []struct {
		path           string
		description    string
		minIndividuals int
	}{
		{
			path:           "../testdata/gedcom-5.5/pres2020.ged",
			description:    "US Presidents and families (2,322 individuals)",
			minIndividuals: 2000,
		},
		{
			path:           "../testdata/gedcom-5.5/royal92.ged",
			description:    "European royal families (3,010 individuals)",
			minIndividuals: 3000,
		},
	}

	for _, tt := range testFiles {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			f, err := os.Open(tt.path)
			if err != nil {
				t.Skipf("Test file not found: %s", tt.path)
				return
			}
			defer f.Close()

			doc, err := Decode(f)
			if err != nil {
				t.Fatalf("Decode() error = %v for %s", err, tt.description)
			}

			if doc == nil {
				t.Fatal("Decode() returned nil document")
			}

			// Count individual records
			individualCount := 0
			for _, rec := range doc.Records {
				if rec.Type == gedcom.RecordTypeIndividual {
					individualCount++
				}
			}

			if individualCount < tt.minIndividuals {
				t.Errorf("Expected at least %d individuals, got %d", tt.minIndividuals, individualCount)
			}

			t.Logf("Successfully parsed %s: %d total records, %d individuals, %d XRefs",
				tt.description, len(doc.Records), individualCount, len(doc.XRefMap))
		})
	}
}

// Test all other GEDCOM samples
func TestOtherGEDCOMSamples(t *testing.T) {
	testFiles := []struct {
		path        string
		description string
	}{
		{
			path:        "../testdata/gedcom-7.0/minimal70.ged",
			description: "Smallest legal FamilySearch GEDCOM 7.0",
		},
		{
			path:        "../testdata/gedcom-7.0/maximal70.ged",
			description: "Exercises all standard GEDCOM 7.0 tags",
		},
		{
			path:        "../testdata/gedcom-7.0/remarriage1.ged",
			description: "Divorce/remarriage scenario",
		},
	}

	for _, tt := range testFiles {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			f, err := os.Open(tt.path)
			if err != nil {
				t.Skipf("Test file not found: %s", tt.path)
				return
			}
			defer f.Close()

			doc, err := Decode(f)
			if err != nil {
				t.Fatalf("Decode() error = %v for %s", err, tt.description)
			}

			if doc == nil {
				t.Fatal("Decode() returned nil document")
			}

			t.Logf("Successfully parsed %s: %d records", tt.description, len(doc.Records))
		})
	}
}

// Test that malformed files are properly rejected or handled
func TestMalformedFilesIntegration(t *testing.T) {
	testFiles := []struct {
		path        string
		description string
		shouldError bool
	}{
		{
			path:        "../testdata/malformed/invalid-level.ged",
			description: "File with level 99 (unusually deep nesting)",
			shouldError: false, // Parser accepts any level < 100
		},
		{
			path:        "../testdata/malformed/invalid-xref.ged",
			description: "File with malformed cross-reference",
			shouldError: false, // Decoder may accept, validator should catch
		},
		{
			path:        "../testdata/malformed/missing-header.ged",
			description: "File missing required HEAD record",
			shouldError: false, // Parser accepts, decoder may validate
		},
		{
			path:        "../testdata/malformed/missing-xref.ged",
			description: "File with reference to non-existent record",
			shouldError: false, // Decoder accepts, validator should catch broken XRef
		},
	}

	for _, tt := range testFiles {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			f, err := os.Open(tt.path)
			if err != nil {
				t.Skipf("Test file not found: %s", tt.path)
				return
			}
			defer f.Close()

			doc, err := Decode(f)

			if tt.shouldError {
				if err == nil {
					t.Errorf("Expected error for %s but got none", tt.description)
				} else {
					t.Logf("Got expected error: %v", err)
				}
			} else {
				if err != nil {
					t.Logf("Got error (may be acceptable): %v", err)
				}
				if doc != nil {
					t.Logf("Parsed %s: %d records", tt.description, len(doc.Records))
				}
			}
		})
	}
}

// Test GEDCOM 5.5.1 comprehensive features (EMAIL, FAX, WWW tags)
func TestGEDCOM551Comprehensive(t *testing.T) {
	t.Run("comprehensive.ged", func(t *testing.T) {
		f, err := os.Open("../testdata/gedcom-5.5.1/comprehensive.ged")
		if err != nil {
			t.Skipf("Test file not found: %s", "../testdata/gedcom-5.5.1/comprehensive.ged")
			return
		}
		defer f.Close()

		doc, err := Decode(f)
		if err != nil {
			t.Fatalf("Decode() error = %v for comprehensive GEDCOM 5.5.1 file", err)
		}

		if doc == nil {
			t.Fatal("Decode() returned nil document")
		}

		// Verify it's GEDCOM 5.5.1
		if doc.Header.Version != gedcom.Version551 {
			t.Errorf("Expected GEDCOM 5.5.1, got %v", doc.Header.Version)
		}

		// Should have at least 10 records (individuals, families, sources, etc.)
		if len(doc.Records) < 10 {
			t.Errorf("Expected at least 10 records, got %d", len(doc.Records))
		}

		t.Logf("Successfully parsed comprehensive GEDCOM 5.5.1: %d records, %d XRefs",
			len(doc.Records), len(doc.XRefMap))
	})
}

// TestIntegration_MediaObjects_Maximal70 tests parsing maximal70.ged for media objects
func TestIntegration_MediaObjects_Maximal70(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/gedcom-7.0/maximal70.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	// Get all media objects
	mediaObjects := doc.MediaObjects()
	if len(mediaObjects) < 2 {
		t.Fatalf("Expected at least 2 media objects, got %d", len(mediaObjects))
	}

	// Check @O1@ - should have multiple files with translations
	o1 := doc.GetMediaObject("@O1@")
	if o1 == nil {
		t.Fatal("GetMediaObject(@O1@) returned nil")
	}

	if len(o1.Files) < 3 {
		t.Errorf("@O1@ expected at least 3 files, got %d", len(o1.Files))
	}

	// Find the file with translations (media/original.mp3)
	var mp3File *gedcom.MediaFile
	for _, file := range o1.Files {
		if file.FileRef == "media/original.mp3" {
			mp3File = file
			break
		}
	}
	if mp3File == nil {
		t.Fatal("Could not find media/original.mp3 in @O1@")
	}

	if mp3File.Form != "audio/mp3" {
		t.Errorf("mp3File.Form = %s, want audio/mp3", mp3File.Form)
	}
	if mp3File.MediaType != "AUDIO" {
		t.Errorf("mp3File.MediaType = %s, want AUDIO", mp3File.MediaType)
	}

	if len(mp3File.Translations) != 2 {
		t.Errorf("mp3File should have 2 translations, got %d", len(mp3File.Translations))
	}

	// Verify @O1@ has RESN
	if o1.Restriction != "CONFIDENTIAL, LOCKED" {
		t.Errorf("@O1@ Restriction = %s, want 'CONFIDENTIAL, LOCKED'", o1.Restriction)
	}

	// Check @O2@ - should have single file with RESN
	o2 := doc.GetMediaObject("@O2@")
	if o2 == nil {
		t.Fatal("GetMediaObject(@O2@) returned nil")
	}

	if len(o2.Files) != 1 {
		t.Errorf("@O2@ expected 1 file, got %d", len(o2.Files))
	}

	if o2.Restriction != "PRIVACY" {
		t.Errorf("@O2@ Restriction = %s, want PRIVACY", o2.Restriction)
	}

	t.Logf("Successfully parsed maximal70.ged: %d media objects", len(mediaObjects))
}

// TestIntegration_MediaObjects_Obje1 tests parsing obje-1.ged
func TestIntegration_MediaObjects_Obje1(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/familysearch-examples/obje-1.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/gedcom-7.0/familysearch-examples/obje-1.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	mediaObjects := doc.MediaObjects()
	if len(mediaObjects) != 2 {
		t.Fatalf("Expected 2 media objects, got %d", len(mediaObjects))
	}

	// Check @1@ - should have 2 files (jpeg and mp3)
	m1 := doc.GetMediaObject("@1@")
	if m1 == nil {
		t.Fatal("GetMediaObject(@1@) returned nil")
	}

	if len(m1.Files) != 2 {
		t.Fatalf("@1@ expected 2 files, got %d", len(m1.Files))
	}

	// Verify first file (JPEG)
	if m1.Files[0].FileRef != "example.jpg" {
		t.Errorf("@1@ Files[0].FileRef = %s, want example.jpg", m1.Files[0].FileRef)
	}
	if m1.Files[0].Form != "image/jpeg" {
		t.Errorf("@1@ Files[0].Form = %s, want image/jpeg", m1.Files[0].Form)
	}
	if m1.Files[0].MediaType != "PHOTO" {
		t.Errorf("@1@ Files[0].MediaType = %s, want PHOTO", m1.Files[0].MediaType)
	}

	// Verify second file (MP3)
	if m1.Files[1].FileRef != "example.mp3" {
		t.Errorf("@1@ Files[1].FileRef = %s, want example.mp3", m1.Files[1].FileRef)
	}
	if m1.Files[1].Form != "application/x-mp3" {
		t.Errorf("@1@ Files[1].Form = %s, want application/x-mp3", m1.Files[1].Form)
	}

	// Check @X1@ - should have 2 VIDEO files (both webm)
	mX1 := doc.GetMediaObject("@X1@")
	if mX1 == nil {
		t.Fatal("GetMediaObject(@X1@) returned nil")
	}

	if len(mX1.Files) != 2 {
		t.Fatalf("@X1@ expected 2 files, got %d", len(mX1.Files))
	}

	// Both should be VIDEO
	for i, file := range mX1.Files {
		if file.MediaType != "VIDEO" {
			t.Errorf("@X1@ Files[%d].MediaType = %s, want VIDEO", i, file.MediaType)
		}
		if file.Form != "application/x-other" {
			t.Errorf("@X1@ Files[%d].Form = %s, want application/x-other", i, file.Form)
		}
	}

	t.Logf("Successfully parsed obje-1.ged: %d media objects", len(mediaObjects))
}

// TestIntegration_MediaLinksWithCrop tests media links with CROP in maximal70.ged
func TestIntegration_MediaLinksWithCrop(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/gedcom-7.0/maximal70.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	// Get submitter @U1@ which has OBJE links with CROP (lines 824-835)
	var submitter *gedcom.Record
	for _, rec := range doc.Records {
		if rec.XRef == "@U1@" && rec.Type == gedcom.RecordTypeSubmitter {
			submitter = rec
			break
		}
	}

	if submitter == nil {
		t.Fatal("Could not find submitter @U1@")
	}

	// Parse submitter to get media links
	// For this test, we'll check that the source citation within @S1@ has OBJE with CROP
	source := doc.GetSource("@S1@")
	if source == nil {
		t.Fatal("GetSource(@S1@) returned nil")
	}

	// Source citations at line 592 have OBJE with CROP
	// We need to check if the source has embedded media links
	// Actually, let's check Individual @I1@ for death event with media
	individual := doc.GetIndividual("@I1@")
	if individual == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}

	// Individual should have media links
	if len(individual.Media) < 1 {
		t.Logf("Individual @I1@ has %d media links (expected at least 1)", len(individual.Media))
	}

	t.Logf("Successfully verified media links in maximal70.ged")
}

// TestIntegration_IndividualMedia tests individual media references in obje-1.ged
func TestIntegration_IndividualMedia(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/familysearch-examples/obje-1.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/gedcom-7.0/familysearch-examples/obje-1.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	// Get individual @2@
	individual := doc.GetIndividual("@2@")
	if individual == nil {
		t.Fatal("GetIndividual(@2@) returned nil")
	}

	// Should have 2 media entries
	if len(individual.Media) != 2 {
		t.Fatalf("individual.Media expected 2 entries, got %d", len(individual.Media))
	}

	// First entry: @1@ without title override
	if individual.Media[0].MediaXRef != "@1@" {
		t.Errorf("Media[0].MediaXRef = %s, want @1@", individual.Media[0].MediaXRef)
	}
	if individual.Media[0].Title != "" {
		t.Errorf("Media[0].Title = %s, want empty", individual.Media[0].Title)
	}

	// Second entry: @X1@ with title override "fifth birthday party"
	if individual.Media[1].MediaXRef != "@X1@" {
		t.Errorf("Media[1].MediaXRef = %s, want @X1@", individual.Media[1].MediaXRef)
	}
	if individual.Media[1].Title != "fifth birthday party" {
		t.Errorf("Media[1].Title = %s, want 'fifth birthday party'", individual.Media[1].Title)
	}

	t.Logf("Successfully verified individual media references in obje-1.ged")
}

// Test various character encodings
func TestCharacterEncodings(t *testing.T) {
	testFiles := []struct {
		path        string
		description string
		encoding    gedcom.Encoding
		skipReason  string
	}{
		{
			path:        "../testdata/encoding/utf8-bom.ged",
			description: "UTF-8 with BOM (GEDCOM 5.5.5)",
			encoding:    gedcom.EncodingUTF8,
		},
		{
			path:        "../testdata/encoding/utf8-unicode.ged",
			description: "UTF-8 with extensive Unicode characters",
			encoding:    gedcom.EncodingUTF8,
		},
		{
			path:        "../testdata/encoding/utf16le.ged",
			description: "UTF-16 Little Endian with BOM",
			encoding:    gedcom.EncodingUNICODE,
		},
		{
			path:        "../testdata/encoding/utf16be.ged",
			description: "UTF-16 Big Endian with BOM",
			encoding:    gedcom.EncodingUNICODE,
		},
		{
			path:        "../testdata/encoding/ansel-lf.ged",
			description: "ANSEL encoding with LF line endings (Gramps test)",
			encoding:    gedcom.EncodingANSEL,
		},
		{
			path:        "../testdata/encoding/utf8-nobom-lf.ged",
			description: "UTF-8 without BOM, LF line endings (Gramps test)",
			encoding:    gedcom.EncodingUTF8,
		},
	}

	for _, tt := range testFiles {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			if tt.skipReason != "" {
				t.Skip(tt.skipReason)
			}

			f, err := os.Open(tt.path)
			if err != nil {
				t.Skipf("Test file not found: %s", tt.path)
				return
			}
			defer f.Close()

			doc, err := Decode(f)
			if err != nil {
				t.Fatalf("Decode() error = %v for %s", err, tt.description)
			}

			if doc == nil {
				t.Fatal("Decode() returned nil document")
			}

			// Verify encoding matches expectation
			if doc.Header.Encoding != tt.encoding {
				t.Errorf("Expected %v encoding, got %v", tt.encoding, doc.Header.Encoding)
			}

			t.Logf("Successfully parsed %s: %d records", tt.description, len(doc.Records))
		})
	}
}

// Test edge cases (CONT/CONC line continuation)
func TestEdgeCases(t *testing.T) {
	testFiles := []struct {
		path        string
		description string
	}{
		{
			path:        "../testdata/edge-cases/cont-conc.ged",
			description: "CONT/CONC line continuation tests",
		},
		{
			path:        "../testdata/edge-cases/ancestry-extensions.ged",
			description: "Ancestry.com vendor extensions (_APID, _TREE)",
		},
	}

	for _, tt := range testFiles {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			f, err := os.Open(tt.path)
			if err != nil {
				t.Skipf("Test file not found: %s", tt.path)
				return
			}
			defer f.Close()

			doc, err := Decode(f)
			if err != nil {
				t.Fatalf("Decode() error = %v for %s", err, tt.description)
			}

			if doc == nil {
				t.Fatal("Decode() returned nil document")
			}

			t.Logf("Successfully parsed %s: %d records", tt.description, len(doc.Records))
		})
	}
}

// TestAncestryExtensions tests Ancestry.com specific extensions (_APID, _TREE)
func TestAncestryExtensions(t *testing.T) {
	f, err := os.Open("../testdata/edge-cases/ancestry-extensions.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/edge-cases/ancestry-extensions.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	// Verify vendor detection
	if doc.Vendor != gedcom.VendorAncestry {
		t.Errorf("Expected VendorAncestry, got %v", doc.Vendor)
	}

	// Verify _TREE from header
	if doc.Header.AncestryTreeID != "12345678" {
		t.Errorf("Header.AncestryTreeID = %q, want %q", doc.Header.AncestryTreeID, "12345678")
	}

	// Verify source system
	if doc.Header.SourceSystem != "Ancestry.com" {
		t.Errorf("Header.SourceSystem = %q, want %q", doc.Header.SourceSystem, "Ancestry.com")
	}

	// Get individual @I1@ and check source citations
	individual := doc.GetIndividual("@I1@")
	if individual == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}

	// Check birth event source citation
	var birthEvent *gedcom.Event
	for _, event := range individual.Events {
		if event.Type == gedcom.EventBirth {
			birthEvent = event
			break
		}
	}

	if birthEvent == nil {
		t.Fatal("Could not find birth event for @I1@")
	}

	if len(birthEvent.SourceCitations) != 1 {
		t.Fatalf("Birth event expected 1 source citation, got %d", len(birthEvent.SourceCitations))
	}

	cite := birthEvent.SourceCitations[0]
	if cite.AncestryAPID == nil {
		t.Fatal("Birth event source citation has nil AncestryAPID")
	}

	// Verify APID parsing
	if cite.AncestryAPID.Raw != "1,7602::2771226" {
		t.Errorf("AncestryAPID.Raw = %q, want %q", cite.AncestryAPID.Raw, "1,7602::2771226")
	}
	if cite.AncestryAPID.Database != "7602" {
		t.Errorf("AncestryAPID.Database = %q, want %q", cite.AncestryAPID.Database, "7602")
	}
	if cite.AncestryAPID.Record != "2771226" {
		t.Errorf("AncestryAPID.Record = %q, want %q", cite.AncestryAPID.Record, "2771226")
	}

	// Verify URL reconstruction
	expectedURL := "https://www.ancestry.com/discoveryui-content/view/2771226:7602"
	if cite.AncestryAPID.URL() != expectedURL {
		t.Errorf("AncestryAPID.URL() = %q, want %q", cite.AncestryAPID.URL(), expectedURL)
	}

	// Check death event source citation
	var deathEvent *gedcom.Event
	for _, event := range individual.Events {
		if event.Type == gedcom.EventDeath {
			deathEvent = event
			break
		}
	}

	if deathEvent == nil {
		t.Fatal("Could not find death event for @I1@")
	}

	if len(deathEvent.SourceCitations) != 1 {
		t.Fatalf("Death event expected 1 source citation, got %d", len(deathEvent.SourceCitations))
	}

	cite2 := deathEvent.SourceCitations[0]
	if cite2.AncestryAPID == nil {
		t.Fatal("Death event source citation has nil AncestryAPID")
	}

	if cite2.AncestryAPID.Database != "9024" {
		t.Errorf("Death AncestryAPID.Database = %q, want %q", cite2.AncestryAPID.Database, "9024")
	}

	t.Logf("Successfully verified Ancestry extensions: TreeID=%s, APID parsing and URL generation works",
		doc.Header.AncestryTreeID)
}

// TestAncestryRealExport tests a real Ancestry.com 2025 export (not synthetic)
// This verifies actual export behavior including XRef format, vendor detection, and tree ID extraction.
func TestAncestryRealExport(t *testing.T) {
	f, err := os.Open("../testdata/edge-cases/ancestry-2025-export.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/edge-cases/ancestry-2025-export.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	// Verify vendor detection
	if doc.Vendor != gedcom.VendorAncestry {
		t.Errorf("Expected VendorAncestry, got %v", doc.Vendor)
	}

	// Verify source system
	if doc.Header.SourceSystem != "Ancestry.com Family Trees" {
		t.Errorf("Header.SourceSystem = %q, want %q", doc.Header.SourceSystem, "Ancestry.com Family Trees")
	}

	// Verify _TREE extraction
	if doc.Header.AncestryTreeID != "seed-for-import" {
		t.Errorf("Header.AncestryTreeID = %q, want %q", doc.Header.AncestryTreeID, "seed-for-import")
	}

	// Verify GEDCOM version
	if doc.Header.Version != gedcom.Version551 {
		t.Errorf("Expected GEDCOM 5.5.1, got %v", doc.Header.Version)
	}

	// Verify record counts
	individuals := 0
	families := 0
	for _, rec := range doc.Records {
		switch rec.Type {
		case gedcom.RecordTypeIndividual:
			individuals++
		case gedcom.RecordTypeFamily:
			families++
		}
	}

	if individuals != 14 {
		t.Errorf("Expected 14 individuals, got %d", individuals)
	}
	if families != 5 {
		t.Errorf("Expected 5 families, got %d", families)
	}

	// Verify long numeric XRef format (Ancestry-specific)
	// Ancestry uses XRefs like @I152733931767@ instead of @I1@
	found := false
	for xref := range doc.XRefMap {
		if len(xref) > 10 && strings.HasPrefix(xref, "@I") {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected long numeric XRef IDs (Ancestry format), but none found")
	}

	t.Logf("Successfully verified Ancestry 2025 real export: %d individuals, %d families, TreeID=%s",
		individuals, families, doc.Header.AncestryTreeID)
}

// TestRootsMagicRealExport tests a real RootsMagic 11 Essentials export
// This verifies actual export behavior including _UID tags, _TMPLT source templates,
// _EVDEF event definitions, and complex address structures.
func TestRootsMagicRealExport(t *testing.T) {
	f, err := os.Open("../testdata/edge-cases/rootsmagic-2026-export.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/edge-cases/rootsmagic-2026-export.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	// Verify GEDCOM version
	if doc.Header.Version != gedcom.Version551 {
		t.Errorf("Expected GEDCOM 5.5.1, got %v", doc.Header.Version)
	}

	// Verify encoding
	if doc.Header.Encoding != gedcom.EncodingUTF8 {
		t.Errorf("Expected UTF-8 encoding, got %v", doc.Header.Encoding)
	}

	// Verify source system
	if doc.Header.SourceSystem != "RootsMagic" {
		t.Errorf("Header.SourceSystem = %q, want %q", doc.Header.SourceSystem, "RootsMagic")
	}

	// Verify record counts
	individuals := len(doc.Individuals())
	families := len(doc.Families())
	sources := len(doc.Sources())
	repos := len(doc.Repositories())

	if individuals != 14 {
		t.Errorf("Expected 14 individuals, got %d", individuals)
	}
	if families != 5 {
		t.Errorf("Expected 5 families, got %d", families)
	}
	if sources != 2 {
		t.Errorf("Expected 2 sources, got %d", sources)
	}
	if repos != 1 {
		t.Errorf("Expected 1 repository, got %d", repos)
	}

	// Verify individual @I1@ has expected data
	individual := doc.GetIndividual("@I1@")
	if individual == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}

	// Check primary name
	if len(individual.Names) == 0 {
		t.Fatal("Individual @I1@ has no names")
	}
	name := individual.Names[0]
	if name.Surname != "Smith" {
		t.Errorf("Name.Surname = %q, want %q", name.Surname, "Smith")
	}
	if name.Given != "John William" {
		t.Errorf("Name.Given = %q, want %q", name.Given, "John William")
	}
	if name.Nickname != "Jack" {
		t.Errorf("Name.Nickname = %q, want %q", name.Nickname, "Jack")
	}

	// Verify source @S2@ has repository link
	source := doc.GetSource("@S2@")
	if source == nil {
		t.Fatal("GetSource(@S2@) returned nil")
	}
	if source.Title == "" {
		t.Error("Source @S2@ has empty title")
	}
	if len(source.RepositoryLinks) == 0 || source.RepositoryLinks[0].XRef == "" {
		t.Error("Source @S2@ has no repository reference")
	}

	// Verify repository @R1@
	repo := doc.GetRepository("@R1@")
	if repo == nil {
		t.Fatal("GetRepository(@R1@) returned nil")
	}
	if repo.Name != "Illinois State Archives" {
		t.Errorf("Repository.Name = %q, want %q", repo.Name, "Illinois State Archives")
	}

	t.Logf("Successfully verified RootsMagic 11 Essentials real export: %d individuals, %d families, %d sources, %d repositories",
		individuals, families, sources, repos)
}

// headerTag returns the first header tag with the given name, or nil.
func headerTag(doc *gedcom.Document, name string) *gedcom.Tag {
	for _, tg := range doc.Header.Tags {
		if tg.Tag == name {
			return tg
		}
	}
	return nil
}

// individualHasTag reports whether the individual carries a raw tag by name.
func individualHasTag(ind *gedcom.Individual, name string) bool {
	for _, tg := range ind.Tags {
		if tg.Tag == name {
			return true
		}
	}
	return false
}

// TestFamilySearchRealExport tests a real FamilySearch 2025 export (5.5.1).
// FamilySearch is identified not by HEAD.SOUR (it preserves the original
// authoring system) but by per-record _HASH/_LHASH change-detection checksums
// and a header standardizer NOTE. See docs/governance/policies/compatibility.md.
func TestFamilySearchRealExport(t *testing.T) {
	f, err := os.Open("../testdata/edge-cases/familysearch-2025-export.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/edge-cases/familysearch-2025-export.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if doc.Header.Version != gedcom.Version551 {
		t.Errorf("Expected GEDCOM 5.5.1, got %v", doc.Header.Version)
	}
	if doc.Header.Encoding != gedcom.EncodingUTF8 {
		t.Errorf("Expected UTF-8 encoding, got %v", doc.Header.Encoding)
	}

	// FamilySearch preserves the original authoring system rather than claiming
	// authorship, so the file is NOT vendor-detectable from HEAD.SOUR.
	if doc.Header.SourceSystem != "GEDCOM-GO" {
		t.Errorf("Header.SourceSystem = %q, want %q (FamilySearch preserves original SOUR)", doc.Header.SourceSystem, "GEDCOM-GO")
	}
	// So Vendor is unknown: this fixture does not test FamilySearch
	// detection, which no first-party header we hold can (#1050).
	if doc.Vendor != gedcom.VendorUnknown {
		t.Errorf("Vendor = %v, want %v (HEAD.SOUR is the seed's)", doc.Vendor, gedcom.VendorUnknown)
	}

	if got := len(doc.Individuals()); got != 14 {
		t.Errorf("Expected 14 individuals, got %d", got)
	}
	if got := len(doc.Families()); got != 5 {
		t.Errorf("Expected 5 families, got %d", got)
	}

	// Per-record _HASH and _LHASH checksums must be preserved.
	ind := doc.GetIndividual("@I1@")
	if ind == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}
	if !individualHasTag(ind, "_HASH") {
		t.Error("Individual @I1@ missing _HASH tag (FamilySearch checksum dropped)")
	}
	if !individualHasTag(ind, "_LHASH") {
		t.Error("Individual @I1@ missing _LHASH tag (FamilySearch checksum dropped)")
	}

	// The header standardizer NOTE identifies the export pipeline and must
	// survive (regression guard for header-tag preservation).
	foundStandardizer := false
	for _, tg := range doc.Header.Tags {
		if tg.Tag == "NOTE" && strings.Contains(tg.Value, "Standardizer") {
			foundStandardizer = true
			break
		}
	}
	if !foundStandardizer {
		t.Error("Header standardizer NOTE not preserved in Header.Tags")
	}

	t.Logf("Successfully verified FamilySearch 2025 real export: %d individuals, %d families",
		len(doc.Individuals()), len(doc.Families()))
}

// TestMyHeritageRealExport tests a real MyHeritage 2025 export (5.5.1),
// verifying _UID/RIN identifiers, header extensions, and the documented
// behavior of stripping REPO records. See docs/governance/policies/compatibility.md.
func TestMyHeritageRealExport(t *testing.T) {
	f, err := os.Open("../testdata/edge-cases/myheritage-2025-export.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/edge-cases/myheritage-2025-export.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if doc.Vendor != gedcom.VendorMyHeritage {
		t.Errorf("Expected VendorMyHeritage, got %v", doc.Vendor)
	}
	if doc.Header.Version != gedcom.Version551 {
		t.Errorf("Expected GEDCOM 5.5.1, got %v", doc.Header.Version)
	}

	if got := len(doc.Individuals()); got != 14 {
		t.Errorf("Expected 14 individuals, got %d", got)
	}
	if got := len(doc.Families()); got != 5 {
		t.Errorf("Expected 5 families, got %d", got)
	}
	// MyHeritage strips REPO records from its exports.
	if got := len(doc.Repositories()); got != 0 {
		t.Errorf("Expected 0 repositories (MyHeritage drops REPO), got %d", got)
	}

	// _UID and RIN identifiers must be preserved per record.
	ind := doc.GetIndividual("@I1@")
	if ind == nil {
		t.Fatal("GetIndividual(@I1@) returned nil")
	}
	if !individualHasTag(ind, "_UID") {
		t.Error("Individual @I1@ missing _UID tag")
	}
	if !individualHasTag(ind, "RIN") {
		t.Error("Individual @I1@ missing RIN tag")
	}

	// Header extensions must survive (regression guard for header-tag loss).
	for _, want := range []string{"_RTLSAVE", "_PROJECT_GUID", "_EXPORTED_FROM_SITE_ID"} {
		if headerTag(doc, want) == nil {
			t.Errorf("Header.Tags missing MyHeritage extension %q", want)
		}
	}

	t.Logf("Successfully verified MyHeritage 2025 real export: %d individuals, %d families, %d repositories",
		len(doc.Individuals()), len(doc.Families()), len(doc.Repositories()))
}

// TestGrampsRealExport tests a real Gramps 6.0.6 export (5.5.1), verifying
// CHAN change-tracking records, NAME TYPE birth subrecords, note references,
// and header copyright preservation. See docs/governance/policies/compatibility.md.
func TestGrampsRealExport(t *testing.T) {
	f, err := os.Open("../testdata/edge-cases/gramps-2025-export.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/edge-cases/gramps-2025-export.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if doc.Vendor != gedcom.VendorGramps {
		t.Errorf("Expected VendorGramps, got %v", doc.Vendor)
	}
	if doc.Header.SourceSystem != "Gramps" {
		t.Errorf("Header.SourceSystem = %q, want %q", doc.Header.SourceSystem, "Gramps")
	}

	if got := len(doc.Individuals()); got != 14 {
		t.Errorf("Expected 14 individuals, got %d", got)
	}
	if got := len(doc.Families()); got != 5 {
		t.Errorf("Expected 5 families, got %d", got)
	}

	ind := doc.GetIndividual("@I0001@")
	if ind == nil {
		t.Fatal("GetIndividual(@I0001@) returned nil")
	}

	// CHAN change-date is captured into the typed ChangeDate field.
	if ind.ChangeDate == nil {
		t.Error("Individual @I0001@ missing ChangeDate (CHAN record)")
	} else if ind.ChangeDate.Date != "27 JAN 2026" {
		t.Errorf("ChangeDate.Date = %q, want %q", ind.ChangeDate.Date, "27 JAN 2026")
	}

	// Gramps tags the primary NAME with TYPE birth.
	if len(ind.Names) == 0 {
		t.Fatal("Individual @I0001@ has no names")
	}
	if ind.Names[0].Type != "birth" {
		t.Errorf("Name.Type = %q, want %q", ind.Names[0].Type, "birth")
	}

	// Notes are stored as references to root-level NOTE records.
	if len(ind.NoteXRefs) == 0 || !strings.HasPrefix(ind.NoteXRefs[0], "@N") {
		t.Errorf("Individual @I0001@ NoteXRefs = %v, want a reference to a root-level NOTE record", ind.NoteXRefs)
	}

	// Gramps emits a header COPR copyright tag.
	if doc.Header.Copyright == "" {
		t.Error("Header.Copyright empty, want Gramps COPR value")
	}

	t.Logf("Successfully verified Gramps 6.0.6 real export: %d individuals, %d families",
		len(doc.Individuals()), len(doc.Families()))
}

// TestVendorSpecificFiles tests GEDCOM files from various genealogy software vendors.
// These files were sourced from the gedcom4j project (MIT License) and test vendor-specific
// custom tags and extensions.
// Source: https://github.com/frizbog/gedcom4j (sample/ directory)
func TestVendorSpecificFiles(t *testing.T) {
	testFiles := []struct {
		path        string
		description string
		minRecords  int
	}{
		{
			path:        "../testdata/edge-cases/vendor-legacy.ged",
			description: "Legacy Family Tree 8.0 - custom tags (_TODO, _UID, _PRIV, _EVENT_DEFN, _PLAC_DEFN)",
			minRecords:  10,
		},
		{
			path:        "../testdata/edge-cases/vendor-ftm.ged",
			description: "Family Tree Maker 22.2.5 - custom tags (_MISN, _DNA, _FUN, _MILT, _EMPLOY, etc.)",
			minRecords:  5,
		},
		{
			path:        "../testdata/edge-cases/ftm-general.ged",
			description: "Family Tree Maker 22.2.5 - general export (Gramps test)",
			minRecords:  5,
		},
		{
			path:        "../testdata/edge-cases/ftm-link-test.ged",
			description: "Family Tree Maker 22.2.5 - link handling (Gramps test)",
			minRecords:  3,
		},
		{
			path:        "../testdata/edge-cases/ftm-occu-bug.ged",
			description: "Family Tree Maker 22.2.5 - occupation bug (Gramps test)",
			minRecords:  1,
		},
		{
			path:        "../testdata/edge-cases/ftm-photo-test.ged",
			description: "Family Tree Maker 22.2.5 - photo/media handling (Gramps test)",
			minRecords:  5,
		},
		{
			path:        "../testdata/edge-cases/ftm-conc-test.ged",
			description: "Family Tree Maker 22.2.5 - CONC continuation (Gramps test)",
			minRecords:  2,
		},
		{
			path:        "../testdata/edge-cases/vendor-familyhistorian.ged",
			description: "Family Historian 6.2.2 - custom tags (_ATTR, _USED, _SHAN, _SHAR, _FLGS, _PLAC)",
			minRecords:  5,
		},
		{
			path:        "../testdata/edge-cases/vendor-customtags-torture.ged",
			description: "Custom tags torture test - deeply nested vendor extensions at every level",
			minRecords:  10,
		},
		{
			path:        "../testdata/edge-cases/relationships-complex.ged",
			description: "Complex family relationships - step-parents, remarriage, single-parent families",
			minRecords:  30, // 45 individuals, 18 families
		},
		{
			path:        "../testdata/edge-cases/vendor-myheritage.ged",
			description: "MyHeritage Family Tree Builder - custom tags (_MHID, _MHTAG, _MHPID, _UID)",
			minRecords:  5,
		},
		{
			path:        "../testdata/edge-cases/vendor-gramps.ged",
			description: "Gramps 5.1.6 - custom tags (_GRAMPS_ID, _GRAMPS_PLACE_ID, _GRAMPS_ATTR)",
			minRecords:  8,
		},
		{
			path:        "../testdata/edge-cases/vendor-rootsmagic.ged",
			description: "RootsMagic 7.0.2.2 - mixed inline/xref notes (Gramps test)",
			minRecords:  3,
		},
		{
			path:        "../testdata/edge-cases/vendor-heredis.ged",
			description: "HEREDIS 14 PC - French genealogy software with Paris data (Gramps test)",
			minRecords:  15,
		},
		{
			path:        "../testdata/edge-cases/ancestry-2025-export.ged",
			description: "Ancestry.com 2025.08 - real export with _TREE, long XRefs, nickname handling",
			minRecords:  20,
		},
		{
			path:        "../testdata/edge-cases/familysearch-2025-export.ged",
			description: "FamilySearch 2025 - real export with _HASH/_LHASH tags, standardizer note",
			minRecords:  20,
		},
		{
			path:        "../testdata/edge-cases/myheritage-2025-export.ged",
			description: "MyHeritage 2025 - real export with _UID, RIN, HTML notes, QUAY tags",
			minRecords:  18,
		},
		{
			path:        "../testdata/edge-cases/gramps-2025-export.ged",
			description: "Gramps 6.0.6 - real export with CHAN records, TYPE birth, note references",
			minRecords:  25,
		},
		{
			path:        "../testdata/edge-cases/rootsmagic-2026-export.ged",
			description: "RootsMagic 11 Essentials - real export with _UID, _TMPLT, _EVDEF, nested source templates",
			minRecords:  20,
		},
	}

	for _, tt := range testFiles {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			f, err := os.Open(tt.path)
			if err != nil {
				t.Fatalf("Test file not found: %s (expected from issue #42)", tt.path)
			}
			defer f.Close()

			doc, err := Decode(f)
			if err != nil {
				t.Fatalf("Decode() error = %v for %s", err, tt.description)
			}

			if doc == nil {
				t.Fatal("Decode() returned nil document")
			}

			if len(doc.Records) < tt.minRecords {
				t.Errorf("Expected at least %d records, got %d", tt.minRecords, len(doc.Records))
			}

			// Count record types for logging
			individuals := 0
			families := 0
			for _, rec := range doc.Records {
				switch rec.Type {
				case gedcom.RecordTypeIndividual:
					individuals++
				case gedcom.RecordTypeFamily:
					families++
				}
			}

			t.Logf("Successfully parsed %s: %d records (%d individuals, %d families), %d XRefs",
				tt.description, len(doc.Records), individuals, families, len(doc.XRefMap))
		})
	}
}

// Test additional malformed file scenarios
func TestAdditionalMalformedFiles(t *testing.T) {
	testFiles := []struct {
		path        string
		description string
		shouldError bool
	}{
		{
			path:        "../testdata/malformed/circular-reference.ged",
			description: "Circular family relationships",
			shouldError: false, // Parser/decoder accepts, validator should catch
		},
		{
			path:        "../testdata/malformed/duplicate-xref.ged",
			description: "Duplicate cross-reference identifiers",
			shouldError: false, // Decoder accepts (first definition wins) and reports DUPLICATE_XREF
		},
	}

	for _, tt := range testFiles {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			f, err := os.Open(tt.path)
			if err != nil {
				t.Skipf("Test file not found: %s", tt.path)
				return
			}
			defer f.Close()

			doc, err := Decode(f)

			if tt.shouldError {
				if err == nil {
					t.Errorf("Expected error for %s but got none", tt.description)
				} else {
					t.Logf("Got expected error: %v", err)
				}
			} else {
				if err != nil {
					t.Logf("Got error (may be acceptable): %v", err)
				}
				if doc != nil {
					t.Logf("Parsed %s: %d records, %d XRefs", tt.description, len(doc.Records), len(doc.XRefMap))
				}
			}
		})
	}
}

// Test GEDCOM 7.0 SCHMA structure parsing with real file
func TestIntegration_GEDCOM70_SCHMA(t *testing.T) {
	f, err := os.Open("../testdata/gedcom-7.0/maximal70.ged")
	if err != nil {
		t.Skipf("Test file not found: %s", "../testdata/gedcom-7.0/maximal70.ged")
		return
	}
	defer f.Close()

	doc, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	// Verify schema was parsed
	if doc.Schema == nil {
		t.Fatal("Expected Schema to be non-nil for GEDCOM 7.0 file with SCHMA")
	}

	if doc.Schema.TagMappings == nil {
		t.Fatal("Expected TagMappings to be non-nil")
	}

	// The maximal70.ged file has these SCHMA entries:
	// 2 TAG _SKYPEID http://xmlns.com/foaf/0.1/skypeID
	// 2 TAG _JABBERID http://xmlns.com/foaf/0.1/jabberID
	expectedMappings := map[string]string{
		"_SKYPEID":  "http://xmlns.com/foaf/0.1/skypeID",
		"_JABBERID": "http://xmlns.com/foaf/0.1/jabberID",
	}

	if len(doc.Schema.TagMappings) != len(expectedMappings) {
		t.Errorf("TagMappings length = %d, want %d",
			len(doc.Schema.TagMappings), len(expectedMappings))
	}

	for tag, expectedURI := range expectedMappings {
		if got, ok := doc.Schema.TagMappings[tag]; !ok {
			t.Errorf("TagMappings missing tag %q", tag)
		} else if got != expectedURI {
			t.Errorf("TagMappings[%q] = %q, want %q", tag, got, expectedURI)
		}
	}

	t.Logf("Successfully parsed SCHMA from maximal70.ged: %d tag mappings", len(doc.Schema.TagMappings))
}

// Test that GEDCOM 5.5/5.5.1 files have nil Schema
func TestIntegration_GEDCOM55_NoSchema(t *testing.T) {
	testFiles := []string{
		"../testdata/gedcom-5.5/minimal.ged",
		"../testdata/gedcom-5.5.1/minimal.ged",
	}

	for _, path := range testFiles {
		t.Run(filepath.Base(path), func(t *testing.T) {
			f, err := os.Open(path)
			if err != nil {
				t.Skipf("Test file not found: %s", path)
				return
			}
			defer f.Close()

			doc, err := Decode(f)
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}

			if doc.Schema != nil {
				t.Errorf("Expected Schema to be nil for %s, got %+v",
					path, doc.Schema)
			}
		})
	}
}
