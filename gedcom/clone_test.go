package gedcom

import (
	"reflect"
	"testing"
)

func TestDocumentClone(t *testing.T) {
	t.Run("nil document returns nil", func(t *testing.T) {
		var d *Document
		if d.Clone() != nil {
			t.Error("(*Document)(nil).Clone() should return nil")
		}
	})

	t.Run("creates independent copy", func(t *testing.T) {
		original := createFullTestDocument()
		copied := original.Clone()

		if copied == nil {
			t.Fatal("Clone() returned nil")
		}
		if copied == original {
			t.Error("Copy should have different pointer than original")
		}
		if copied.Header == original.Header {
			t.Error("Copy header should have different pointer")
		}
		if len(copied.Records) > 0 && len(original.Records) > 0 && copied.Records[0] == original.Records[0] {
			t.Error("Copy records should have different pointers")
		}

		if copied.Header.Version != original.Header.Version {
			t.Errorf("Copy version = %v, want %v", copied.Header.Version, original.Header.Version)
		}
		if copied.Vendor != original.Vendor {
			t.Errorf("Copy vendor = %v, want %v", copied.Vendor, original.Vendor)
		}
	})

	t.Run("modifications to copy do not affect original", func(t *testing.T) {
		original := createFullTestDocument()
		originalVersion := original.Header.Version
		originalXRef := original.Records[0].XRef

		copied := original.Clone()
		copied.Header.Version = Version70
		copied.Records[0].XRef = "@MODIFIED@"

		if original.Header.Version != originalVersion {
			t.Errorf("Original version mutated: got %v, want %v", original.Header.Version, originalVersion)
		}
		if original.Records[0].XRef != originalXRef {
			t.Errorf("Original XRef mutated: got %v, want %v", original.Records[0].XRef, originalXRef)
		}
	})

	t.Run("XRefMap keys are updated for new records", func(t *testing.T) {
		original := &Document{
			Header: &Header{Version: Version55},
			Records: []*Record{
				{XRef: "@I1@", Type: RecordTypeIndividual},
				{XRef: "@F1@", Type: RecordTypeFamily},
			},
			XRefMap: map[string]*Record{},
		}
		original.XRefMap["@I1@"] = original.Records[0]
		original.XRefMap["@F1@"] = original.Records[1]

		copied := original.Clone()

		if copied.XRefMap["@I1@"] == original.XRefMap["@I1@"] {
			t.Error("XRefMap entries should point to copied records")
		}
		if copied.XRefMap["@I1@"] != copied.Records[0] {
			t.Error("XRefMap should point to the correct copied record")
		}
	})

	t.Run("Schema is deep copied", func(t *testing.T) {
		original := &Document{
			Header: &Header{Version: Version70},
			Schema: &SchemaDefinition{
				TagMappings: map[string]string{
					"_SKYPEID": "http://example.com/skype",
				},
			},
			XRefMap: map[string]*Record{},
		}

		copied := original.Clone()

		if copied.Schema == original.Schema {
			t.Error("Schema should be a deep copy, not shared pointer")
		}
		if copied.Schema.TagMappings["_SKYPEID"] != original.Schema.TagMappings["_SKYPEID"] {
			t.Error("Schema TagMappings should be copied with same values")
		}
		copied.Schema.TagMappings["_SKYPEID"] = "modified"
		if original.Schema.TagMappings["_SKYPEID"] == "modified" {
			t.Error("Original Schema mutated by changing copy")
		}
	})
}

func TestHeaderClone(t *testing.T) {
	t.Run("nil header returns nil", func(t *testing.T) {
		var h *Header
		if h.Clone() != nil {
			t.Error("(*Header)(nil).Clone() should return nil")
		}
	})

	t.Run("copies all header fields", func(t *testing.T) {
		original := &Header{
			Version:          Version551,
			Encoding:         EncodingANSEL,
			DetectedEncoding: EncodingUTF8,
			SourceSystem:     "TestSystem",
			Date:             "1 JAN 2024",
			Language:         "English",
			Copyright:        "(c) 2024",
			Submitter:        "@SUBM1@",
			AncestryTreeID:   "tree123",
			SourceData:       &HeaderSourceData{Name: "Data", Date: "1 JAN 2000", Time: "10:00", Copyright: "(c) data"},
			Tags: []*Tag{
				{Level: 1, Tag: "TEST", Value: "value"},
			},
		}

		copied := original.Clone()

		if copied.SourceData == original.SourceData {
			t.Error("SourceData should be deep copied")
		}
		if *copied.SourceData != *original.SourceData {
			t.Errorf("SourceData = %+v, want %+v", copied.SourceData, original.SourceData)
		}

		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.Version != original.Version {
			t.Errorf("Version = %v, want %v", copied.Version, original.Version)
		}
		if copied.Encoding != original.Encoding {
			t.Errorf("Encoding = %v, want %v", copied.Encoding, original.Encoding)
		}
		if copied.DetectedEncoding != original.DetectedEncoding {
			t.Errorf("DetectedEncoding = %v, want %v", copied.DetectedEncoding, original.DetectedEncoding)
		}
		if copied.SourceSystem != original.SourceSystem {
			t.Errorf("SourceSystem = %v, want %v", copied.SourceSystem, original.SourceSystem)
		}
		if copied.Date != original.Date {
			t.Errorf("Date = %q, want %q", copied.Date, original.Date)
		}
		if len(copied.Tags) != len(original.Tags) {
			t.Errorf("Tags length = %d, want %d", len(copied.Tags), len(original.Tags))
		}
		if len(copied.Tags) > 0 && copied.Tags[0] == original.Tags[0] {
			t.Error("Tags should be deep copied")
		}
	})
}

func TestTrailerClone(t *testing.T) {
	t.Run("nil trailer returns nil", func(t *testing.T) {
		var tr *Trailer
		if tr.Clone() != nil {
			t.Error("(*Trailer)(nil).Clone() should return nil")
		}
	})

	t.Run("copies trailer fields", func(t *testing.T) {
		original := &Trailer{LineNumber: 100}
		copied := original.Clone()

		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.LineNumber != original.LineNumber {
			t.Errorf("LineNumber = %d, want %d", copied.LineNumber, original.LineNumber)
		}
	})
}

func TestRecordClone(t *testing.T) {
	t.Run("nil record returns nil", func(t *testing.T) {
		var r *Record
		if r.Clone() != nil {
			t.Error("(*Record)(nil).Clone() should return nil")
		}
	})

	t.Run("copies record fields", func(t *testing.T) {
		original := &Record{
			XRef:       "@I1@",
			Type:       RecordTypeIndividual,
			Value:      "test value",
			LineNumber: 10,
			Tags: []*Tag{
				{Level: 1, Tag: "NAME", Value: "John /Doe/"},
			},
		}

		copied := original.Clone()

		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.XRef != original.XRef {
			t.Errorf("XRef = %v, want %v", copied.XRef, original.XRef)
		}
		if copied.Type != original.Type {
			t.Errorf("Type = %v, want %v", copied.Type, original.Type)
		}
		if copied.LineNumber != original.LineNumber {
			t.Errorf("LineNumber = %d, want %d", copied.LineNumber, original.LineNumber)
		}
		if len(copied.Tags) > 0 && copied.Tags[0] == original.Tags[0] {
			t.Error("Tags should be deep copied")
		}
	})
}

func TestCloneTags(t *testing.T) {
	t.Run("nil tags returns nil", func(t *testing.T) {
		if CloneTags(nil) != nil {
			t.Error("CloneTags(nil) should return nil")
		}
	})

	t.Run("copies tags deeply", func(t *testing.T) {
		original := []*Tag{
			{Level: 0, Tag: "INDI"},
			{Level: 1, Tag: "NAME", Value: "John"},
		}

		copied := CloneTags(original)
		if len(copied) != len(original) {
			t.Errorf("Copy length = %d, want %d", len(copied), len(original))
		}
		for i := range copied {
			if copied[i] == original[i] {
				t.Errorf("Tag[%d] should have different pointer", i)
			}
			if copied[i].Tag != original[i].Tag {
				t.Errorf("Tag[%d].Tag = %v, want %v", i, copied[i].Tag, original[i].Tag)
			}
		}
	})
}

func TestTagClone(t *testing.T) {
	t.Run("nil tag returns nil", func(t *testing.T) {
		var tag *Tag
		if tag.Clone() != nil {
			t.Error("(*Tag)(nil).Clone() should return nil")
		}
	})

	t.Run("copies all tag fields", func(t *testing.T) {
		original := &Tag{
			Level:      2,
			Tag:        "NOTE",
			Value:      "Some note",
			XRef:       "@N1@",
			LineNumber: 42,
		}

		copied := original.Clone()
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.Level != original.Level {
			t.Errorf("Level = %d, want %d", copied.Level, original.Level)
		}
		if copied.Tag != original.Tag {
			t.Errorf("Tag = %v, want %v", copied.Tag, original.Tag)
		}
		if copied.Value != original.Value {
			t.Errorf("Value = %v, want %v", copied.Value, original.Value)
		}
		if copied.XRef != original.XRef {
			t.Errorf("XRef = %v, want %v", copied.XRef, original.XRef)
		}
		if copied.LineNumber != original.LineNumber {
			t.Errorf("LineNumber = %d, want %d", copied.LineNumber, original.LineNumber)
		}
	})
}

func TestCloneEntity(t *testing.T) {
	t.Run("nil entity returns nil", func(t *testing.T) {
		if cloneEntity(nil) != nil {
			t.Error("cloneEntity(nil) should return nil")
		}
	})

	t.Run("copies Individual", func(t *testing.T) {
		original := &Individual{
			XRef: "@I1@",
			Sex:  "M",
			Names: []*PersonalName{
				{Full: "John /Doe/", Given: "John", Surname: "Doe"},
			},
		}

		result := cloneEntity(original)
		copied, ok := result.(*Individual)
		if !ok {
			t.Fatal("Result should be *Individual")
		}
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.XRef != original.XRef {
			t.Errorf("XRef = %v, want %v", copied.XRef, original.XRef)
		}
		if len(copied.Names) != len(original.Names) {
			t.Errorf("Names length = %d, want %d", len(copied.Names), len(original.Names))
		}
	})

	t.Run("copies Family", func(t *testing.T) {
		original := &Family{
			XRef:     "@F1@",
			Husband:  "@I1@",
			Wife:     "@I2@",
			Children: []string{"@I3@", "@I4@"},
		}

		result := cloneEntity(original)
		copied, ok := result.(*Family)
		if !ok {
			t.Fatal("Result should be *Family")
		}
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.Husband != original.Husband {
			t.Errorf("Husband = %v, want %v", copied.Husband, original.Husband)
		}
		if len(copied.Children) != len(original.Children) {
			t.Errorf("Children length = %d, want %d", len(copied.Children), len(original.Children))
		}
	})

	t.Run("copies Source", func(t *testing.T) {
		original := &Source{XRef: "@S1@", Title: "Test Source", Author: "Test Author"}
		result := cloneEntity(original)
		copied, ok := result.(*Source)
		if !ok {
			t.Fatal("Result should be *Source")
		}
		if copied.Title != original.Title {
			t.Errorf("Title = %v, want %v", copied.Title, original.Title)
		}
	})

	t.Run("copies Repository", func(t *testing.T) {
		original := &Repository{XRef: "@R1@", Name: "Test Repository"}
		result := cloneEntity(original)
		copied, ok := result.(*Repository)
		if !ok {
			t.Fatal("Result should be *Repository")
		}
		if copied.Name != original.Name {
			t.Errorf("Name = %v, want %v", copied.Name, original.Name)
		}
	})

	t.Run("copies Note", func(t *testing.T) {
		original := &Note{XRef: "@N1@", Text: "Test note text"}
		result := cloneEntity(original)
		copied, ok := result.(*Note)
		if !ok {
			t.Fatal("Result should be *Note")
		}
		if copied.Text != original.Text {
			t.Errorf("Text = %v, want %v", copied.Text, original.Text)
		}
	})

	t.Run("copies MediaObject", func(t *testing.T) {
		original := &MediaObject{
			XRef: "@M1@",
			Files: []*MediaFile{
				{FileRef: "/path/to/file.jpg", Form: "JPG"},
			},
		}
		result := cloneEntity(original)
		copied, ok := result.(*MediaObject)
		if !ok {
			t.Fatal("Result should be *MediaObject")
		}
		if len(copied.Files) != len(original.Files) {
			t.Errorf("Files length = %d, want %d", len(copied.Files), len(original.Files))
		}
	})

	t.Run("copies Submitter", func(t *testing.T) {
		original := &Submitter{XRef: "@SUBM1@", Name: "Test Submitter"}
		result := cloneEntity(original)
		copied, ok := result.(*Submitter)
		if !ok {
			t.Fatal("Result should be *Submitter")
		}
		if copied.Name != original.Name {
			t.Errorf("Name = %v, want %v", copied.Name, original.Name)
		}
	})

	t.Run("copies SharedNote", func(t *testing.T) {
		original := &SharedNote{
			XRef:     "@SN1@",
			Text:     "Shared text",
			MIME:     "text/plain",
			Language: "en",
			Translations: []*SharedNoteTranslation{
				{Value: "Texte partagé", Language: "fr"},
			},
		}
		result := cloneEntity(original)
		copied, ok := result.(*SharedNote)
		if !ok {
			t.Fatal("Result should be *SharedNote")
		}
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.Text != original.Text {
			t.Errorf("Text = %v, want %v", copied.Text, original.Text)
		}
		if len(copied.Translations) != 1 {
			t.Fatalf("Translations length = %d, want 1", len(copied.Translations))
		}
		if copied.Translations[0] == original.Translations[0] {
			t.Error("Translation entries should be deep copied")
		}
	})

	t.Run("unknown entity returns as-is", func(t *testing.T) {
		original := "unknown type"
		result := cloneEntity(original)
		if result != original {
			t.Error("Unknown entity should be returned as-is")
		}
	})
}

func TestIndividualClone(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		var i *Individual
		if i.Clone() != nil {
			t.Error("(*Individual)(nil).Clone() should return nil")
		}
	})

	t.Run("copies all fields", func(t *testing.T) {
		original := &Individual{
			XRef:             "@I1@",
			Sex:              "M",
			SpouseInFamilies: []FamilyLink{{FamilyXRef: "@F1@"}},
			NoteXRefs:        []string{"@N1@"},
			RefNumbers:       []RefNumber{{Value: "123", Type: "user"}, {Value: "123b"}},
			UIDs:             []string{"uid-123", "uid-123-2"},
			FamilySearchID:   "FSID",
			Names:            []*PersonalName{{Full: "John /Doe/"}},
			ChildInFamilies:  []FamilyLink{{FamilyXRef: "@F2@", Pedigree: "birth"}},
			Events:           []*Event{{Type: "BIRT", Date: "1 JAN 1900"}},
			Attributes:       []*Attribute{{Type: "OCCU", Value: "Farmer"}},
			Associations:     []*Association{{IndividualXRef: "@I2@", Role: "GODP"}},
			SourceCitations:  []*SourceCitation{{SourceXRef: "@S1@"}},
			Media:            []*MediaLink{{MediaXRef: "@M1@"}},
			LDSOrdinances:    []*LDSOrdinance{{Type: "BAPL", Temple: "SALT LAKE"}},
			ExternalIDs:      []*ExternalID{{Value: "abc", Type: "http://example.com/id"}},
			ChangeDate:       &ChangeDate{Date: "1 JAN 2024"},
			CreationDate:     &ChangeDate{Date: "1 JAN 2020"},
			Tags:             []*Tag{{Tag: "CUSTOM"}},
		}

		copied := original.Clone()
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.XRef != original.XRef {
			t.Errorf("XRef = %v, want %v", copied.XRef, original.XRef)
		}
		if len(copied.Names) != len(original.Names) {
			t.Errorf("Names length = %d, want %d", len(copied.Names), len(original.Names))
		}
		if len(copied.ChildInFamilies) != len(original.ChildInFamilies) {
			t.Errorf("ChildInFamilies length = %d, want %d", len(copied.ChildInFamilies), len(original.ChildInFamilies))
		}
		if len(copied.Events) != len(original.Events) {
			t.Errorf("Events length = %d, want %d", len(copied.Events), len(original.Events))
		}
		if len(copied.Attributes) != len(original.Attributes) {
			t.Errorf("Attributes length = %d, want %d", len(copied.Attributes), len(original.Attributes))
		}
		if len(copied.Associations) != len(original.Associations) {
			t.Errorf("Associations length = %d, want %d", len(copied.Associations), len(original.Associations))
		}
		if len(copied.ExternalIDs) != 1 || copied.ExternalIDs[0] == original.ExternalIDs[0] {
			t.Error("ExternalIDs should be deep copied")
		}
		if !reflect.DeepEqual(copied.RefNumbers, original.RefNumbers) {
			t.Errorf("RefNumbers = %v, want %v", copied.RefNumbers, original.RefNumbers)
		}
		copied.RefNumbers[0].Value = "changed"
		if original.RefNumbers[0].Value != "123" {
			t.Error("RefNumbers should be deep copied")
		}
		if !reflect.DeepEqual(copied.UIDs, original.UIDs) {
			t.Errorf("UIDs = %v, want %v", copied.UIDs, original.UIDs)
		}
		copied.UIDs[0] = "changed"
		if original.UIDs[0] != "uid-123" {
			t.Error("UIDs should be deep copied")
		}
		if copied.ChangeDate == original.ChangeDate {
			t.Error("ChangeDate should have different pointer")
		}
		if copied.CreationDate == original.CreationDate {
			t.Error("CreationDate should have different pointer")
		}
	})
}

func TestFamilyClone(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		var f *Family
		if f.Clone() != nil {
			t.Error("(*Family)(nil).Clone() should return nil")
		}
	})

	t.Run("copies all fields", func(t *testing.T) {
		original := &Family{
			XRef:            "@F1@",
			Husband:         "@I1@",
			Wife:            "@I2@",
			Children:        []string{"@I3@"},
			NoteXRefs:       []string{"@N1@"},
			RefNumbers:      []RefNumber{{Value: "456", Type: "user"}, {Value: "456b"}},
			UIDs:            []string{"uid-456", "uid-456-2"},
			Events:          []*Event{{Type: "MARR", Date: "1 JAN 1920"}},
			SourceCitations: []*SourceCitation{{SourceXRef: "@S1@"}},
			Media:           []*MediaLink{{MediaXRef: "@M1@"}},
			LDSOrdinances:   []*LDSOrdinance{{Type: "SLGS"}},
			ChangeDate:      &ChangeDate{Date: "1 JAN 2024"},
			CreationDate:    &ChangeDate{Date: "1 JAN 2020"},
			Tags:            []*Tag{{Tag: "CUSTOM"}},
		}

		copied := original.Clone()
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.XRef != original.XRef {
			t.Errorf("XRef = %v, want %v", copied.XRef, original.XRef)
		}
		if copied.Husband != original.Husband {
			t.Errorf("Husband = %v, want %v", copied.Husband, original.Husband)
		}
		if len(copied.Children) != len(original.Children) {
			t.Errorf("Children length = %d, want %d", len(copied.Children), len(original.Children))
		}
		if len(copied.Events) != len(original.Events) {
			t.Errorf("Events length = %d, want %d", len(copied.Events), len(original.Events))
		}
		assertRefNumbersUnaliased(t, "Family", original.RefNumbers, copied.RefNumbers)
		assertUIDsUnaliased(t, "Family", original.UIDs, copied.UIDs)
	})
}

func TestSourceClone(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		var s *Source
		if s.Clone() != nil {
			t.Error("(*Source)(nil).Clone() should return nil")
		}
	})

	t.Run("copies all fields", func(t *testing.T) {
		original := &Source{
			XRef:        "@S1@",
			Title:       "Test Source",
			Author:      "Test Author",
			Publication: "Publisher",
			Text:        "Source text",
			NoteXRefs:   []string{"@N1@"},
			RefNumbers:  []RefNumber{{Value: "789", Type: "user"}, {Value: "789b"}},
			UIDs:        []string{"uid-789", "uid-789-2"},
			RepositoryLinks: []*SourceRepositoryLink{
				{
					XRef:   "@R1@",
					Inline: &InlineRepository{Name: "Inline Repo"},
					CallNumbers: []*CallNumber{
						{Value: "MS-1234", MediaType: "Manuscript"},
						{Value: "MS-1234", MediaType: "OTHER", MediaPhrase: "Microfiche copy"},
					},
					InlineNotes: []string{"Held in archives"},
				},
				{XRef: "@R2@"},
			},
			Media:        []*MediaLink{{MediaXRef: "@M1@"}},
			ChangeDate:   &ChangeDate{Date: "1 JAN 2024"},
			CreationDate: &ChangeDate{Date: "1 JAN 2020"},
			Tags:         []*Tag{{Tag: "CUSTOM"}},
		}

		copied := original.Clone()
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.Title != original.Title {
			t.Errorf("Title = %v, want %v", copied.Title, original.Title)
		}
		if !reflect.DeepEqual(copied.RepositoryLinks, original.RepositoryLinks) {
			t.Errorf("RepositoryLinks = %+v, want %+v", copied.RepositoryLinks, original.RepositoryLinks)
		}
		if len(copied.RepositoryLinks) != 2 {
			t.Fatalf("len(RepositoryLinks) = %d, want 2", len(copied.RepositoryLinks))
		}
		cl, ol := copied.RepositoryLinks[0], original.RepositoryLinks[0]
		if cl == ol {
			t.Error("RepositoryLinks[0] should have different pointer")
		}
		if cl.Inline == ol.Inline {
			t.Error("RepositoryLinks[0].Inline should have different pointer")
		}
		if copied.RepositoryLinks[1] == original.RepositoryLinks[1] {
			t.Error("RepositoryLinks[1] should have different pointer")
		}
		// Mutating the copy's slices and call numbers must not affect the original.
		if cl.CallNumbers[1] == ol.CallNumbers[1] {
			t.Error("CallNumbers[1] should have different pointer")
		}
		cl.CallNumbers[1].MediaPhrase = "changed"
		if ol.CallNumbers[1].MediaPhrase != "Microfiche copy" {
			t.Error("CallNumber shares storage with original")
		}
		cl.CallNumbers[0] = &CallNumber{Value: "changed"}
		if ol.CallNumbers[0].Value != "MS-1234" {
			t.Error("RepositoryLinks[0].CallNumbers slice shares backing storage with original")
		}
		copied.RepositoryLinks[1] = nil
		if original.RepositoryLinks[1] == nil {
			t.Error("RepositoryLinks slice shares backing storage with original")
		}
		assertRefNumbersUnaliased(t, "Source", original.RefNumbers, copied.RefNumbers)
		assertUIDsUnaliased(t, "Source", original.UIDs, copied.UIDs)
	})

	t.Run("nil RepositoryLinks clones to nil", func(t *testing.T) {
		original := &Source{XRef: "@S2@"}
		if original.Clone().RepositoryLinks != nil {
			t.Error("nil RepositoryLinks should clone to nil")
		}
	})

	t.Run("nil entries survive", func(t *testing.T) {
		original := &Source{
			XRef: "@S3@",
			RepositoryLinks: []*SourceRepositoryLink{
				nil,
				{XRef: "@R1@", CallNumbers: []*CallNumber{nil, {Value: "C1"}}},
			},
		}
		copied := original.Clone()
		if !reflect.DeepEqual(copied.RepositoryLinks, original.RepositoryLinks) {
			t.Errorf("RepositoryLinks = %+v, want %+v", copied.RepositoryLinks, original.RepositoryLinks)
		}
	})
}

func TestCloneEvent(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		if cloneEvent(nil) != nil {
			t.Error("cloneEvent(nil) should return nil")
		}
	})

	t.Run("copies all fields", func(t *testing.T) {
		original := &Event{
			Type:            "BIRT",
			Date:            "1 JAN 1900",
			Description:     "Birth event",
			EventTypeDetail: "Birth",
			Cause:           "Natural",
			Age:             "0y",
			Agency:          "Hospital",
			Restriction:     "none",
			UIDs:            []string{"event-uid", "event-uid-2"},
			SortDate:        "19000101",
			NoteXRefs:       []string{"@N1@"},
			Phone:           []string{"123-456"},
			Email:           []string{"test@example.com"},
			Fax:             []string{"123-789"},
			Website:         []string{"http://example.com"},
			ParsedDate:      &Date{Year: 1900, Month: 1, Day: 1},
			PlaceDetail: &PlaceDetail{
				Name:        "New York",
				Coordinates: &Coordinates{Latitude: "N40.7128", Longitude: "W74.0060"},
			},
			Address:         &Address{Line1: "123 Main St", City: "New York"},
			SourceCitations: []*SourceCitation{{SourceXRef: "@S1@"}},
			Media:           []*MediaLink{{MediaXRef: "@M1@"}},
		}

		copied := cloneEvent(original)
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.Type != original.Type {
			t.Errorf("Type = %v, want %v", copied.Type, original.Type)
		}
		if copied.ParsedDate == original.ParsedDate {
			t.Error("ParsedDate should have different pointer")
		}
		if copied.PlaceDetail == original.PlaceDetail {
			t.Error("PlaceDetail should have different pointer")
		}
		if copied.PlaceDetail.Coordinates == original.PlaceDetail.Coordinates {
			t.Error("Coordinates should have different pointer")
		}
		if copied.Address == original.Address {
			t.Error("Address should have different pointer")
		}
		assertUIDsUnaliased(t, "Event", original.UIDs, copied.UIDs)
	})
}

// A negative assertion (the 7.0-only NO structure) is one of two markers
// eventRequiresGEDCOM7 reads. Dropping IsNegative in the clone made a cloned
// document report 5.5.1 for input that genuinely needs 7.0, so downgrading on
// that basis discarded the NO structure silently.
func TestDocumentCloneKeepsNegativeAssertionVersion(t *testing.T) {
	doc := &Document{
		Header:  &Header{Version: Version70},
		XRefMap: make(map[string]*Record),
	}
	ind := &Individual{
		XRef:   "@I1@",
		Events: []*Event{{Type: "MARR", IsNegative: true}},
	}
	doc.Records = []*Record{{XRef: "@I1@", Type: RecordTypeIndividual, Entity: ind}}
	doc.XRefMap["@I1@"] = doc.Records[0]

	if !doc.RequiresGEDCOM7() {
		t.Fatal("source document with a negative assertion should require 7.0")
	}

	copied := doc.Clone()
	if !copied.RequiresGEDCOM7() {
		t.Error("clone of a document with a negative assertion should require 7.0")
	}
	if got := copied.MinimumVersion(); got != doc.MinimumVersion() {
		t.Errorf("clone MinimumVersion = %v, want %v", got, doc.MinimumVersion())
	}
}

func TestCloneDate(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		if cloneDate(nil) != nil {
			t.Error("cloneDate(nil) should return nil")
		}
	})

	t.Run("copies date with range", func(t *testing.T) {
		original := &Date{
			Original: "BET 1 JAN 1900 AND 31 DEC 1900",
			Day:      1,
			Month:    1,
			Year:     1900,
			Modifier: ModifierBetween,
			Calendar: CalendarGregorian,
			IsBC:     false,
			DualYear: 0,
			EndDate:  &Date{Day: 31, Month: 12, Year: 1900},
		}

		copied := cloneDate(original)
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.EndDate == original.EndDate {
			t.Error("EndDate should have different pointer")
		}
		if copied.Year != original.Year {
			t.Errorf("Year = %d, want %d", copied.Year, original.Year)
		}
		if copied.EndDate.Year != original.EndDate.Year {
			t.Errorf("EndDate.Year = %d, want %d", copied.EndDate.Year, original.EndDate.Year)
		}
	})

	// #400: the interpretation was dropped, so "INT 1700 (some phrase)" cloned
	// into a plain 1700 with no record of what it was interpreted from.
	t.Run("copies interpreted date", func(t *testing.T) {
		original := &Date{
			Original:        "INT 1700 (some phrase)",
			Year:            1700,
			Modifier:        ModifierInterpreted,
			IsInterpreted:   true,
			InterpretedFrom: "some phrase",
		}

		copied := cloneDate(original)
		if copied.IsInterpreted != original.IsInterpreted {
			t.Errorf("IsInterpreted = %t, want %t", copied.IsInterpreted, original.IsInterpreted)
		}
		if copied.InterpretedFrom != original.InterpretedFrom {
			t.Errorf("InterpretedFrom = %q, want %q", copied.InterpretedFrom, original.InterpretedFrom)
		}
	})
}

func TestMediaObjectClone(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		var m *MediaObject
		if m.Clone() != nil {
			t.Error("(*MediaObject)(nil).Clone() should return nil")
		}
	})

	t.Run("copies all fields", func(t *testing.T) {
		original := &MediaObject{
			XRef:        "@M1@",
			Form:        "jpeg",
			Title:       "Record title",
			NoteXRefs:   []string{"@N1@"},
			RefNumbers:  []RefNumber{{Value: "REF1", Type: "user"}},
			Restriction: "none",
			UIDs:        []string{"uid-1"},
			Files: []*MediaFile{
				{
					FileRef:      "/path/to/file.jpg",
					Form:         "JPG",
					MediaType:    "photo",
					Title:        "Photo",
					Translations: []*MediaTranslation{{FileRef: "/path/to/file2.jpg", Form: "JPG"}},
				},
			},
			SourceCitations: []*SourceCitation{{SourceXRef: "@S1@"}},
			ChangeDate:      &ChangeDate{Date: "1 JAN 2024"},
			CreationDate:    &ChangeDate{Date: "1 JAN 2020"},
			Tags:            []*Tag{{Tag: "CUSTOM"}},
		}

		copied := original.Clone()
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.Form != "jpeg" || copied.Title != "Record title" {
			t.Errorf("Form, Title = %q, %q, want %q, %q", copied.Form, copied.Title, "jpeg", "Record title")
		}
		if len(copied.Files) != len(original.Files) {
			t.Errorf("Files length = %d, want %d", len(copied.Files), len(original.Files))
		}
		if copied.Files[0] == original.Files[0] {
			t.Error("Files should have different pointers")
		}
		if len(copied.Files[0].Translations) != len(original.Files[0].Translations) {
			t.Errorf("Translations length = %d, want %d", len(copied.Files[0].Translations), len(original.Files[0].Translations))
		}
		assertRefNumbersUnaliased(t, "MediaObject", original.RefNumbers, copied.RefNumbers)
		assertUIDsUnaliased(t, "MediaObject", original.UIDs, copied.UIDs)
	})
}

func TestSubmitterClone(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		var s *Submitter
		if s.Clone() != nil {
			t.Error("(*Submitter)(nil).Clone() should return nil")
		}
	})

	t.Run("copies all fields", func(t *testing.T) {
		original := &Submitter{
			XRef:      "@SUBM1@",
			Name:      "Test",
			Address:   &Address{Line1: "1 Main St"},
			Phone:     []string{"555-1212"},
			Email:     []string{"a@b.c"},
			Language:  []string{"en"},
			NoteXRefs: []string{"@N1@"},
			Tags:      []*Tag{{Tag: "CUSTOM"}},
		}

		copied := original.Clone()
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.Address == original.Address {
			t.Error("Address should be deep copied")
		}
		copied.Phone[0] = "modified"
		if original.Phone[0] == "modified" {
			t.Error("Phone slice was not deep copied")
		}
	})
}

func TestSharedNoteClone(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		var s *SharedNote
		if s.Clone() != nil {
			t.Error("(*SharedNote)(nil).Clone() should return nil")
		}
	})

	t.Run("copies all fields", func(t *testing.T) {
		original := &SharedNote{
			XRef:            "@SN1@",
			Text:            "shared",
			MIME:            "text/plain",
			Language:        "en",
			Translations:    []*SharedNoteTranslation{{Value: "v", MIME: "text/plain", Language: "fr"}},
			SourceCitations: []*SourceCitation{{SourceXRef: "@S1@"}},
			ExternalIDs:     []*ExternalID{{Value: "x", Type: "y"}},
			ChangeDate:      &ChangeDate{Date: "1 JAN 2024"},
			Tags:            []*Tag{{Tag: "CUSTOM"}},
		}

		copied := original.Clone()
		if copied == original {
			t.Error("Copy should have different pointer")
		}
		if copied.Translations[0] == original.Translations[0] {
			t.Error("Translations should be deep copied")
		}
		if copied.SourceCitations[0] == original.SourceCitations[0] {
			t.Error("SourceCitations should be deep copied")
		}
		if copied.ExternalIDs[0] == original.ExternalIDs[0] {
			t.Error("ExternalIDs should be deep copied")
		}
	})
}

func TestCloneStringSlice(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		if cloneStringSlice(nil) != nil {
			t.Error("cloneStringSlice(nil) should return nil")
		}
	})

	t.Run("copies slice independently", func(t *testing.T) {
		original := []string{"a", "b", "c"}
		copied := cloneStringSlice(original)

		if len(copied) != len(original) {
			t.Errorf("Copy length = %d, want %d", len(copied), len(original))
		}
		copied[0] = "modified"
		if original[0] != "a" {
			t.Error("Original was mutated")
		}
	})
}

func TestCloneTransliteration(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if cloneTransliteration(nil) != nil {
			t.Error("Expected nil for nil input")
		}
	})

	t.Run("full", func(t *testing.T) {
		original := &Transliteration{
			Value:         "John Doe",
			Language:      "en",
			Given:         "John",
			Surname:       "Doe",
			Prefix:        "Dr",
			Suffix:        "Jr",
			Nickname:      "Johnny",
			SurnamePrefix: "van",
		}

		copied := cloneTransliteration(original)
		if copied == original {
			t.Error("Should be a copy, not the same pointer")
		}
		if copied.Value != original.Value || copied.Language != original.Language || copied.Given != original.Given || copied.Surname != original.Surname {
			t.Error("Field mismatch after clone")
		}
		if copied.Prefix != original.Prefix || copied.Suffix != original.Suffix || copied.Nickname != original.Nickname || copied.SurnamePrefix != original.SurnamePrefix {
			t.Error("Field mismatch after clone")
		}
	})
}

func TestCloneAncestryAPID(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if cloneAncestryAPID(nil) != nil {
			t.Error("Expected nil for nil input")
		}
	})

	t.Run("full", func(t *testing.T) {
		original := &AncestryAPID{Raw: "1234:5678:90", Database: "1234", Record: "5678"}
		copied := cloneAncestryAPID(original)
		if copied == original {
			t.Error("Should be a copy")
		}
		if copied.Raw != original.Raw || copied.Database != original.Database || copied.Record != original.Record {
			t.Error("Field mismatch after clone")
		}
	})
}

func TestCloneAssociationWithCitations(t *testing.T) {
	original := &Association{
		IndividualXRef: "@I2@",
		Role:           "Witness",
		Phrase:         "witness to the event",
		InlineNotes:    []string{"Note 1", "Note 2"},
		SourceCitations: []*SourceCitation{
			{SourceXRef: "@S1@", Page: "Page 10"},
			{SourceXRef: "@S2@", Page: "Page 20"},
		},
	}

	copied := cloneAssociation(original)
	if copied.IndividualXRef != original.IndividualXRef {
		t.Errorf("IndividualXRef mismatch")
	}
	if copied.Role != original.Role || copied.Phrase != original.Phrase {
		t.Errorf("Role/Phrase mismatch")
	}
	if len(copied.InlineNotes) != len(original.InlineNotes) {
		t.Errorf("InlineNotes len = %d, want %d", len(copied.InlineNotes), len(original.InlineNotes))
	}
	if len(copied.SourceCitations) != len(original.SourceCitations) {
		t.Errorf("SourceCitations len = %d, want %d", len(copied.SourceCitations), len(original.SourceCitations))
	}
	original.SourceCitations[0].Page = "Modified"
	if copied.SourceCitations[0].Page == "Modified" {
		t.Error("Should be a deep copy")
	}
}

func TestCloneAttributeWithCitations(t *testing.T) {
	original := &Attribute{
		Type:            "OCCU",
		Value:           "Farmer",
		Date:            "1900",
		PlaceDetail:     &PlaceDetail{Name: "Iowa"},
		TypeDetail:      "Trade",
		ParsedDate:      &Date{Original: "1900", Year: 1900},
		SourceCitations: []*SourceCitation{{SourceXRef: "@S1@", Page: "Page 5"}},
		UIDs:            []string{"attr-uid", "attr-uid-2"},
	}

	copied := cloneAttribute(original)
	assertUIDsUnaliased(t, "Attribute", original.UIDs, copied.UIDs)
	if copied.Type != original.Type || copied.Value != original.Value || copied.Date != original.Date || copied.PlaceName() != original.PlaceName() {
		t.Error("Field mismatch")
	}
	if copied.PlaceDetail == original.PlaceDetail {
		t.Error("PlaceDetail should have different pointer")
	}
	if copied.TypeDetail != original.TypeDetail {
		t.Errorf("TypeDetail = %q, want %q", copied.TypeDetail, original.TypeDetail)
	}
	if copied.ParsedDate == nil {
		t.Error("ParsedDate should not be nil")
	}
	original.SourceCitations[0].Page = "Modified"
	if copied.SourceCitations[0].Page == "Modified" {
		t.Error("Should be a deep copy")
	}
}

func TestClonePersonalNameFull(t *testing.T) {
	original := &PersonalName{
		Full:          "Dr. John /van Doe/ Jr.",
		Given:         "John",
		Surname:       "Doe",
		Prefix:        "Dr.",
		Suffix:        "Jr.",
		Nickname:      "Johnny",
		SurnamePrefix: "van",
		Type:          "birth",
		Transliterations: []*Transliteration{
			{Value: "John Doe", Language: "en"},
			{Value: "Jon Do", Language: "en-phonetic"},
		},
	}

	copied := clonePersonalName(original)
	if copied.Full != original.Full || copied.Given != original.Given || copied.Surname != original.Surname {
		t.Error("Field mismatch")
	}
	if copied.Prefix != original.Prefix || copied.Suffix != original.Suffix || copied.Nickname != original.Nickname {
		t.Error("Field mismatch")
	}
	if copied.SurnamePrefix != original.SurnamePrefix || copied.Type != original.Type {
		t.Error("Field mismatch")
	}
	if len(copied.Transliterations) != len(original.Transliterations) {
		t.Errorf("Transliterations len = %d, want %d", len(copied.Transliterations), len(original.Transliterations))
	}
	original.Transliterations[0].Value = "Modified"
	if copied.Transliterations[0].Value == "Modified" {
		t.Error("Should be a deep copy")
	}
}

func TestCloneMediaLinkWithCrop(t *testing.T) {
	original := &MediaLink{
		MediaXRef: "@M1@",
		Title:     "Photo",
		Crop:      &CropRegion{Height: 100, Left: 10, Top: 20, Width: 200},
	}

	copied := cloneMediaLink(original)
	if copied.MediaXRef != original.MediaXRef || copied.Title != original.Title {
		t.Error("Field mismatch")
	}
	if copied.Crop == nil {
		t.Fatal("Crop should not be nil")
	}
	if copied.Crop.Height != original.Crop.Height || copied.Crop.Left != original.Crop.Left {
		t.Error("Crop field mismatch")
	}
	if copied.Crop.Top != original.Crop.Top || copied.Crop.Width != original.Crop.Width {
		t.Error("Crop field mismatch")
	}
	if copied.Crop == original.Crop {
		t.Error("Crop should be a deep copy")
	}
}

// TestCloneMediaLinkFiles: an inline link's Files (#733) are deep-copied, so
// a write through the clone never reaches the original.
func TestCloneMediaLinkFiles(t *testing.T) {
	original := &MediaLink{Files: []*MediaFile{{FileRef: "a.jpg", Form: "jpg", MediaType: "photo"}}}

	copied := cloneMediaLink(original)
	if !reflect.DeepEqual(copied.Files, original.Files) {
		t.Fatalf("Files = %+v, want %+v", copied.Files, original.Files)
	}
	if copied.Files[0] == original.Files[0] {
		t.Fatal("Files[0] should be a deep copy")
	}
	copied.Files[0].FileRef = "modified"
	copied.Files = append(copied.Files, &MediaFile{FileRef: "b.jpg"})
	if original.Files[0].FileRef != "a.jpg" || len(original.Files) != 1 {
		t.Errorf("original changed through the clone: %+v", original.Files)
	}
}

func TestCloneSourceCitationFull(t *testing.T) {
	original := &SourceCitation{
		SourceXRef:   "@S1@",
		Page:         "Page 123",
		Quality:      intPtr(2),
		AncestryAPID: &AncestryAPID{Raw: "1:2:3", Database: "1", Record: "2"},
	}

	copied := cloneSourceCitation(original)
	if copied.SourceXRef != original.SourceXRef || copied.Page != original.Page {
		t.Error("Field mismatch")
	}
	if copied.Quality == nil {
		t.Fatal("Quality should not be nil")
	}
	if *copied.Quality != *original.Quality {
		t.Errorf("*Quality = %d, want %d", *copied.Quality, *original.Quality)
	}
	if copied.Quality == original.Quality {
		t.Error("Quality should be a deep copy, not a shared pointer")
	}
	if copied.AncestryAPID == nil {
		t.Fatal("AncestryAPID should not be nil")
	}
	if copied.AncestryAPID == original.AncestryAPID {
		t.Error("AncestryAPID should be a deep copy")
	}
}

// TestCloneSourceCitationAdditionalAncestryAPIDs checks that each repeated
// _APID is copied into its own allocation, in order (#1101).
func TestCloneSourceCitationAdditionalAncestryAPIDs(t *testing.T) {
	original := &SourceCitation{
		SourceXRef:   "@S1@",
		AncestryAPID: &AncestryAPID{Raw: "1,100::1", Database: "100", Record: "1"},
		AdditionalAncestryAPIDs: []*AncestryAPID{
			{Raw: "1,100::2", Database: "100", Record: "2"},
			{Raw: "1,100::3", Database: "100", Record: "3"},
		},
	}

	copied := cloneSourceCitation(original)
	if len(copied.AdditionalAncestryAPIDs) != 2 {
		t.Fatalf("len(AdditionalAncestryAPIDs) = %d, want 2", len(copied.AdditionalAncestryAPIDs))
	}
	for k, apid := range copied.AdditionalAncestryAPIDs {
		if apid == original.AdditionalAncestryAPIDs[k] {
			t.Errorf("AdditionalAncestryAPIDs[%d] should be a deep copy, not a shared pointer", k)
		}
		if *apid != *original.AdditionalAncestryAPIDs[k] {
			t.Errorf("AdditionalAncestryAPIDs[%d] = %+v, want %+v", k, *apid, *original.AdditionalAncestryAPIDs[k])
		}
	}
	copied.AdditionalAncestryAPIDs[0].Raw = "changed"
	if original.AdditionalAncestryAPIDs[0].Raw != "1,100::2" {
		t.Error("mutating the clone changed the original")
	}
}

// TestCloneSourceCitationDataText checks that every SourceText entry is copied
// into its own allocation, in order, and that a nil entry stays nil (#497).
func TestCloneSourceCitationDataText(t *testing.T) {
	original := &SourceCitation{
		SourceXRef: "@S1@",
		Data: &SourceCitationData{
			Date: "1 JAN 1900",
			Text: []*SourceText{
				{Value: "First", MIME: "text/plain", Language: "en"},
				nil,
				{Value: "Third"},
			},
		},
	}

	copied := cloneSourceCitation(original)
	if copied.Data == original.Data {
		t.Fatal("Data should be a deep copy, not a shared pointer")
	}
	if copied.Data.Date != "1 JAN 1900" {
		t.Errorf("Data.Date = %q", copied.Data.Date)
	}
	if len(copied.Data.Text) != 3 {
		t.Fatalf("len(Data.Text) = %d, want 3", len(copied.Data.Text))
	}
	if copied.Data.Text[1] != nil {
		t.Errorf("Data.Text[1] = %+v, want nil", copied.Data.Text[1])
	}
	for _, k := range []int{0, 2} {
		if copied.Data.Text[k] == original.Data.Text[k] {
			t.Errorf("Data.Text[%d] should be a deep copy, not a shared pointer", k)
		}
		if *copied.Data.Text[k] != *original.Data.Text[k] {
			t.Errorf("Data.Text[%d] = %+v, want %+v", k, *copied.Data.Text[k], *original.Data.Text[k])
		}
	}

	original.Data.Text[0].Value = "Modified"
	if copied.Data.Text[0].Value == "Modified" {
		t.Error("mutating the original's SourceText reached the copy")
	}

	// A DATA block with no TEXT stays nil rather than becoming an empty slice.
	empty := cloneSourceCitation(&SourceCitation{Data: &SourceCitationData{Date: "x"}})
	if empty.Data.Text != nil {
		t.Errorf("Data.Text = %#v, want nil", empty.Data.Text)
	}
}

func TestCloneLDSOrdinanceFull(t *testing.T) {
	original := &LDSOrdinance{
		Type:       "BAPL",
		Date:       "1 JAN 2000",
		Temple:     "SLAKE",
		Place:      "Salt Lake City",
		Status:     "COMPLETED",
		FamilyXRef: "@F1@",
	}

	copied := cloneLDSOrdinance(original)
	if string(copied.Type) != string(original.Type) {
		t.Errorf("Type mismatch")
	}
	if copied.Date != original.Date || copied.Temple != original.Temple {
		t.Error("Field mismatch")
	}
	if copied.Place != original.Place || copied.Status != original.Status || copied.FamilyXRef != original.FamilyXRef {
		t.Error("Field mismatch")
	}
}

func TestCloneMediaFileFull(t *testing.T) {
	original := &MediaFile{
		FileRef:      "/path/to/file.jpg",
		Form:         "image/jpeg",
		MediaType:    "photo",
		Title:        "Family Photo",
		Translations: []*MediaTranslation{{FileRef: "/path/to/file.png", Form: "image/png"}},
	}

	copied := cloneMediaFile(original)
	if copied.FileRef != original.FileRef || copied.Form != original.Form {
		t.Error("Field mismatch")
	}
	if copied.MediaType != original.MediaType || copied.Title != original.Title {
		t.Error("Field mismatch")
	}
	if len(copied.Translations) != len(original.Translations) {
		t.Errorf("Translations len = %d, want %d", len(copied.Translations), len(original.Translations))
	}
}

func TestRepositoryClone(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		var r *Repository
		if r.Clone() != nil {
			t.Error("(*Repository)(nil).Clone() should return nil")
		}
	})

	t.Run("deep copies address and notes", func(t *testing.T) {
		original := &Repository{
			XRef:      "@R1@",
			Name:      "Repo",
			Address:   &Address{Line1: "1 Main St"},
			NoteXRefs: []string{"@N1@"},
			Tags:      []*Tag{{Tag: "CUSTOM"}},
		}
		copied := original.Clone()
		if copied.Address == original.Address {
			t.Error("Address should be deep copied")
		}
		copied.NoteXRefs[0] = "modified"
		if original.NoteXRefs[0] == "modified" {
			t.Error("NoteXRefs was not deep copied")
		}
	})

	t.Run("deep copies contact slices", func(t *testing.T) {
		original := &Repository{
			XRef:    "@R1@",
			Phone:   []string{"p1", "p2"},
			Email:   []string{"e1"},
			Fax:     []string{"f1"},
			Website: []string{"w1"},
		}
		copied := original.Clone()
		copied.Phone[1] = "x"
		copied.Email[0] = "x"
		copied.Fax[0] = "x"
		copied.Website[0] = "x"
		if original.Phone[1] != "p2" || original.Email[0] != "e1" ||
			original.Fax[0] != "f1" || original.Website[0] != "w1" {
			t.Errorf("contact slices share backing storage with original: %+v", original)
		}
	})
}

func TestNoteClone(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		var n *Note
		if n.Clone() != nil {
			t.Error("(*Note)(nil).Clone() should return nil")
		}
	})

	t.Run("copies the note body", func(t *testing.T) {
		original := &Note{
			XRef: "@N1@",
			Text: "Hello\nWorld",
		}
		copied := original.Clone()
		if copied == original {
			t.Error("Clone() should return a different pointer")
		}
		if copied.Text != original.Text {
			t.Errorf("Text = %q, want %q", copied.Text, original.Text)
		}
	})
}

func createFullTestDocument() *Document {
	ind := &Individual{
		XRef:   "@I1@",
		Sex:    "M",
		Names:  []*PersonalName{{Full: "John /Doe/", Given: "John", Surname: "Doe"}},
		Events: []*Event{{Type: "BIRT", Date: "1 JAN 1900"}},
	}

	fam := &Family{
		XRef:     "@F1@",
		Husband:  "@I1@",
		Wife:     "@I2@",
		Children: []string{"@I3@"},
	}

	doc := &Document{
		Header:  &Header{Version: Version551, Encoding: EncodingUTF8, SourceSystem: "TestSystem"},
		Trailer: &Trailer{LineNumber: 100},
		Vendor:  "TestVendor",
		Records: []*Record{
			{
				XRef:   "@I1@",
				Type:   RecordTypeIndividual,
				Entity: ind,
				Tags: []*Tag{
					{Level: 0, Tag: "INDI", XRef: "@I1@"},
					{Level: 1, Tag: "NAME", Value: "John /Doe/"},
				},
			},
			{
				XRef:   "@F1@",
				Type:   RecordTypeFamily,
				Entity: fam,
				Tags:   []*Tag{{Level: 0, Tag: "FAM", XRef: "@F1@"}},
			},
		},
		XRefMap: make(map[string]*Record),
	}

	doc.XRefMap["@I1@"] = doc.Records[0]
	doc.XRefMap["@F1@"] = doc.Records[1]

	return doc
}

// intPtr returns a pointer to v, for building optional integer fields such as
// SourceCitation.Quality in test fixtures.
func intPtr(v int) *int { return &v }

// TestCloneNoteSlicesAreDeepCopied pins deep-copy independence for the note
// slices added to five substructures in #472, plus the sixth carrier #534
// created by retyping SpouseInFamilies to []FamilyLink. FAMC and FAMS share one
// clone helper today, so the FAMS rows would not fail independently -- they are
// here so that a future change which special-cases either link kind cannot
// quietly drop the deep copy for one of them. A length comparison -- the shape
// several tests in this file use -- is satisfied by a shared backing array, so
// a clone that assigned `copied.NoteXRefs = src.NoteXRefs` would pass every
// other assertion here while letting a write through one document corrupt
// another. TestCloneCompleteness does not cover it either: it proves a field
// arrives, not that it is independent.
func TestCloneNoteSlicesAreDeepCopied(t *testing.T) {
	original := &Individual{
		XRef: "@I1@",
		Names: []*PersonalName{{
			Full:            "John /Doe/",
			NoteXRefs:       []string{"@N6@"},
			InlineNotes:     []string{"name note"},
			SourceCitations: []*SourceCitation{{SourceXRef: "@S1@"}},
		}},
		Media: []*MediaLink{{
			MediaXRef:   "@O1@",
			NoteXRefs:   []string{"@N1@"},
			InlineNotes: []string{"media link note"},
		}},
		ChildInFamilies: []FamilyLink{{
			FamilyXRef:  "@F1@",
			NoteXRefs:   []string{"@N2@"},
			InlineNotes: []string{"family link note"},
		}},
		SpouseInFamilies: []FamilyLink{{
			FamilyXRef:  "@F2@",
			NoteXRefs:   []string{"@N5@"},
			InlineNotes: []string{"spouse link note"},
		}},
		Associations: []*Association{{
			IndividualXRef: "@I2@",
			NoteXRefs:      []string{"@N3@"},
			InlineNotes:    []string{"association note"},
		}},
		Events: []*Event{{
			Type: EventBirth,
			PlaceDetail: &PlaceDetail{
				NoteXRefs:   []string{"@N4@"},
				InlineNotes: []string{"place note"},
			},
		}},
	}

	copied := original.Clone()

	copied.Names[0].NoteXRefs[0] = "modified"
	copied.Names[0].InlineNotes[0] = "modified"
	copied.Names[0].SourceCitations[0].SourceXRef = "modified"
	copied.Media[0].NoteXRefs[0] = "modified"
	copied.Media[0].InlineNotes[0] = "modified"
	copied.ChildInFamilies[0].NoteXRefs[0] = "modified"
	copied.ChildInFamilies[0].InlineNotes[0] = "modified"
	copied.SpouseInFamilies[0].NoteXRefs[0] = "modified"
	copied.SpouseInFamilies[0].InlineNotes[0] = "modified"
	copied.Associations[0].NoteXRefs[0] = "modified"
	copied.Associations[0].InlineNotes[0] = "modified"
	copied.Events[0].PlaceDetail.NoteXRefs[0] = "modified"
	copied.Events[0].PlaceDetail.InlineNotes[0] = "modified"

	for _, tc := range []struct {
		field string
		got   string
	}{
		{"PersonalName.NoteXRefs", original.Names[0].NoteXRefs[0]},
		{"PersonalName.InlineNotes", original.Names[0].InlineNotes[0]},
		{"PersonalName.SourceCitations", original.Names[0].SourceCitations[0].SourceXRef},
		{"MediaLink.NoteXRefs", original.Media[0].NoteXRefs[0]},
		{"MediaLink.InlineNotes", original.Media[0].InlineNotes[0]},
		{"FamilyLink.NoteXRefs (FAMC)", original.ChildInFamilies[0].NoteXRefs[0]},
		{"FamilyLink.InlineNotes (FAMC)", original.ChildInFamilies[0].InlineNotes[0]},
		{"FamilyLink.NoteXRefs (FAMS)", original.SpouseInFamilies[0].NoteXRefs[0]},
		{"FamilyLink.InlineNotes (FAMS)", original.SpouseInFamilies[0].InlineNotes[0]},
		{"Association.NoteXRefs", original.Associations[0].NoteXRefs[0]},
		{"Association.InlineNotes", original.Associations[0].InlineNotes[0]},
		{"PlaceDetail.NoteXRefs", original.Events[0].PlaceDetail.NoteXRefs[0]},
		{"PlaceDetail.InlineNotes", original.Events[0].PlaceDetail.InlineNotes[0]},
	} {
		if tc.got == "modified" {
			t.Errorf("%s shares its backing array with the clone", tc.field)
		}
	}
}

// TestCloneSourceRepositoryLinkNotesAreDeepCopied covers the fifth carrier from
// #472, which hangs off Source rather than Individual.
func TestCloneSourceRepositoryLinkNotesAreDeepCopied(t *testing.T) {
	original := &Source{
		XRef: "@S1@",
		RepositoryLinks: []*SourceRepositoryLink{{
			XRef:        "@R1@",
			NoteXRefs:   []string{"@N1@"},
			InlineNotes: []string{"repo link note"},
		}},
	}

	copied := original.Clone()
	copied.RepositoryLinks[0].NoteXRefs[0] = "modified"
	copied.RepositoryLinks[0].InlineNotes[0] = "modified"

	if original.RepositoryLinks[0].NoteXRefs[0] == "modified" {
		t.Error("SourceRepositoryLink.NoteXRefs shares its backing array with the clone")
	}
	if original.RepositoryLinks[0].InlineNotes[0] == "modified" {
		t.Error("SourceRepositoryLink.InlineNotes shares its backing array with the clone")
	}
}

// assertRefNumbersUnaliased checks that a clone's RefNumbers equal the
// original's and that writing to the copy leaves the original untouched.
func assertRefNumbersUnaliased(t *testing.T, name string, original, copied []RefNumber) {
	t.Helper()
	if len(original) == 0 {
		t.Fatalf("%s: fixture has no RefNumbers", name)
	}
	if !reflect.DeepEqual(copied, original) {
		t.Errorf("%s RefNumbers = %+v, want %+v", name, copied, original)
	}
	want := original[0].Value
	copied[0].Value = want + "-changed"
	if original[0].Value != want {
		t.Errorf("%s RefNumbers shares backing storage with original", name)
	}
}

// assertUIDsUnaliased checks that a clone's UIDs equal the original's and
// that writing to the copy leaves the original untouched.
func assertUIDsUnaliased(t *testing.T, name string, original, copied []string) {
	t.Helper()
	if len(original) == 0 {
		t.Fatalf("%s: fixture has no UIDs", name)
	}
	if !reflect.DeepEqual(copied, original) {
		t.Errorf("%s UIDs = %v, want %v", name, copied, original)
	}
	want := original[0]
	copied[0] = want + "-changed"
	if original[0] != want {
		t.Errorf("%s UIDs shares backing storage with original", name)
	}
}

func TestClonePersonalNameVariations(t *testing.T) {
	original := &PersonalName{
		Full:      "山田 /太郎/",
		Phonetic:  []*NameVariation{{Value: "Yamada /Taro/", Type: "kana", Given: "Taro"}, nil},
		Romanized: []*NameVariation{{Value: "Yamada /Taro/", Type: "romaji"}},
	}

	copied := clonePersonalName(original)
	if !reflect.DeepEqual(copied.Phonetic, original.Phonetic) || !reflect.DeepEqual(copied.Romanized, original.Romanized) {
		t.Fatalf("variations mismatch after clone: %+v / %+v", copied.Phonetic, copied.Romanized)
	}
	original.Phonetic[0].Given = "Modified"
	original.Romanized[0].Type = "Modified"
	if copied.Phonetic[0].Given == "Modified" || copied.Romanized[0].Type == "Modified" {
		t.Error("Should be a deep copy")
	}
	if clonePersonalName(&PersonalName{}).Phonetic != nil {
		t.Error("nil Phonetic should stay nil")
	}
}

// The AGE fields an event and an attribute carry (issue #736) survive a clone.
func TestCloneKeepsAges(t *testing.T) {
	ev := &Event{
		Type: EventMarriage, Occurred: true, Age: "30y", AgePhrase: "About thirty",
		HusbandAge: "25y", HusbandAgePhrase: "Twenty-five", WifeAge: "22y", WifeAgePhrase: "Twenty-two",
	}
	if got := cloneEvent(ev); !reflect.DeepEqual(got, ev) {
		t.Errorf("cloneEvent() = %+v, want %+v", got, ev)
	}
	at := &Attribute{
		Type: "FACT", Age: "30y", AgePhrase: "About thirty",
		HusbandAge: "40y", HusbandAgePhrase: "Forty", WifeAge: "38y", WifeAgePhrase: "Thirty-eight",
	}
	if got := cloneAttribute(at); !reflect.DeepEqual(got, at) {
		t.Errorf("cloneAttribute() = %+v, want %+v", got, at)
	}
}
