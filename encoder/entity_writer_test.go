package encoder

import (
	"bytes"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/concsplit"
)

func TestEntityToTags_NilEntity(t *testing.T) {
	record := &gedcom.Record{
		Type:   gedcom.RecordTypeIndividual,
		Entity: nil,
	}

	tags := entityToTags(record, nil)
	if tags != nil {
		t.Errorf("entityToTags() with nil entity should return nil, got %v", tags)
	}
}

func TestEntityToTags_UnsupportedType(t *testing.T) {
	// Record with entity but unrecognized type
	record := &gedcom.Record{
		Type:   "UNKNOWN",
		Entity: &gedcom.Individual{},
	}

	tags := entityToTags(record, nil)
	if tags != nil {
		t.Errorf("entityToTags() with unsupported type should return nil, got %v", tags)
	}
}

func TestEntityToTags_TypeMismatch(t *testing.T) {
	// Record type is INDI but entity is Family
	record := &gedcom.Record{
		Type:   gedcom.RecordTypeIndividual,
		Entity: &gedcom.Family{}, // Wrong type
	}

	tags := entityToTags(record, nil)
	if tags != nil {
		t.Errorf("entityToTags() with type mismatch should return nil, got %v", tags)
	}
}

func TestIndividualToTags(t *testing.T) {
	tests := []struct {
		name     string
		indi     *gedcom.Individual
		contains []string
	}{
		{
			name: "basic individual with name and sex",
			indi: &gedcom.Individual{
				XRef: "@I1@",
				Names: []*gedcom.PersonalName{
					{Full: "John /Doe/", Given: "John", Surname: "Doe"},
				},
				Sex: "M",
			},
			contains: []string{"NAME", "GIVN", "SURN", "SEX"},
		},
		{
			name: "individual with complete name parts",
			indi: &gedcom.Individual{
				Names: []*gedcom.PersonalName{
					{
						Full:          "Dr. Johann Ludwig /von Beethoven/ III",
						Given:         "Johann Ludwig",
						Surname:       "Beethoven",
						Prefix:        "Dr.",
						Suffix:        "III",
						Nickname:      "Ludwig",
						SurnamePrefix: "von",
						Type:          "birth",
					},
				},
			},
			contains: []string{"NAME", "GIVN", "SURN", "NPFX", "NSFX", "NICK", "SPFX", "TYPE"},
		},
		{
			name: "individual with events",
			indi: &gedcom.Individual{
				Events: []*gedcom.Event{
					{
						Type:        gedcom.EventBirth,
						Date:        "1 JAN 1900",
						PlaceDetail: &gedcom.PlaceDetail{Name: "London, England"},
					},
					{
						Type:  gedcom.EventDeath,
						Date:  "31 DEC 1980",
						Cause: "Natural causes",
					},
				},
			},
			contains: []string{"BIRT", "DATE", "PLAC", "DEAT", "CAUS"},
		},
		{
			name: "individual with attributes",
			indi: &gedcom.Individual{
				Attributes: []*gedcom.Attribute{
					{Type: "OCCU", Value: "Software Engineer", Date: "2000"},
					{Type: "EDUC", Value: "PhD Computer Science", PlaceDetail: &gedcom.PlaceDetail{Name: "MIT"}},
				},
			},
			contains: []string{"OCCU", "EDUC", "DATE", "PLAC"},
		},
		{
			name: "individual with family links",
			indi: &gedcom.Individual{
				ChildInFamilies:  []gedcom.FamilyLink{{FamilyXRef: "@F1@", Pedigree: "birth"}},
				SpouseInFamilies: []gedcom.FamilyLink{{FamilyXRef: "@F2@"}},
			},
			contains: []string{"FAMC", "PEDI", "FAMS"},
		},
		{
			name: "individual with associations",
			indi: &gedcom.Individual{
				Associations: []*gedcom.Association{
					{IndividualXRef: "@I2@", Role: "GODP", InlineNotes: []string{"Godparent note"}},
				},
			},
			contains: []string{"ASSO", "ROLE", "NOTE"},
		},
		{
			name: "individual with LDS ordinances",
			indi: &gedcom.Individual{
				LDSOrdinances: []*gedcom.LDSOrdinance{
					{Type: "BAPL", Date: "1 JAN 1900", Temple: "SLAKE", Status: "COMPLETED"},
					{Type: "SLGC", Date: "15 JAN 1900", FamilyXRef: "@F1@"},
				},
			},
			contains: []string{"BAPL", "DATE", "TEMP", "STAT", "SLGC", "FAMC"},
		},
		{
			name: "individual with source citations",
			indi: &gedcom.Individual{
				SourceCitations: []*gedcom.SourceCitation{
					{SourceXRef: "@S1@", Page: "p. 42", Quality: intPtr(3)},
				},
			},
			contains: []string{"SOUR", "PAGE", "QUAY"},
		},
		{
			name: "individual with notes and media",
			indi: &gedcom.Individual{
				InlineNotes: []string{"A note about this person"},
				Media: []*gedcom.MediaLink{
					{MediaXRef: "@O1@", Title: "Photo"},
				},
			},
			contains: []string{"NOTE", "OBJE", "TITL"},
		},
		{
			name: "individual with metadata",
			indi: &gedcom.Individual{
				ChangeDate:   &gedcom.ChangeDate{Date: "1 JAN 2024", Time: "12:00:00"},
				CreationDate: &gedcom.ChangeDate{Date: "1 JAN 2020"},
				RefNumbers:   []gedcom.RefNumber{{Value: "REF123"}},
				UIDs:         []string{"UID-12345"},
			},
			contains: []string{"CHAN", "CREA", "REFN", "UID", "TIME"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := individualToTags(tt.indi, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("individualToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestFamilyToTags(t *testing.T) {
	tests := []struct {
		name     string
		fam      *gedcom.Family
		contains []string
	}{
		{
			name: "basic family",
			fam: &gedcom.Family{
				Husband:  "@I1@",
				Wife:     "@I2@",
				Children: []string{"@I3@", "@I4@"},
			},
			contains: []string{"HUSB", "WIFE", "CHIL"},
		},
		{
			name: "family with number of children",
			fam: &gedcom.Family{
				Attributes: []*gedcom.Attribute{{Type: "NCHI", Value: "3"}},
			},
			contains: []string{"NCHI"},
		},
		{
			name: "family with events",
			fam: &gedcom.Family{
				Events: []*gedcom.Event{
					{Type: gedcom.EventMarriage, Date: "15 JUN 1920", PlaceDetail: &gedcom.PlaceDetail{Name: "Boston, MA"}},
					{Type: gedcom.EventDivorce, Date: "1 JAN 1940"},
				},
			},
			contains: []string{"MARR", "DATE", "PLAC", "DIV"},
		},
		{
			name: "family with LDS ordinances",
			fam: &gedcom.Family{
				LDSOrdinances: []*gedcom.LDSOrdinance{
					{Type: "SLGS", Date: "1 JAN 1920", Temple: "SLAKE", Status: "COMPLETED"},
				},
			},
			contains: []string{"SLGS", "DATE", "TEMP", "STAT"},
		},
		{
			name: "family with source citations",
			fam: &gedcom.Family{
				SourceCitations: []*gedcom.SourceCitation{
					{SourceXRef: "@S1@", Page: "Marriage cert"},
				},
			},
			contains: []string{"SOUR", "PAGE"},
		},
		{
			name: "family with notes and media",
			fam: &gedcom.Family{
				InlineNotes: []string{"Family note"},
				Media:       []*gedcom.MediaLink{{MediaXRef: "@O1@"}},
			},
			contains: []string{"NOTE", "OBJE"},
		},
		{
			name: "family with metadata",
			fam: &gedcom.Family{
				ChangeDate:   &gedcom.ChangeDate{Date: "1 JAN 2024"},
				CreationDate: &gedcom.ChangeDate{Date: "1 JAN 2020"},
				RefNumbers:   []gedcom.RefNumber{{Value: "REF456"}},
				UIDs:         []string{"UID-FAMILY"},
			},
			contains: []string{"CHAN", "CREA", "REFN", "UID"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := familyToTags(tt.fam, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("familyToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestSourceToTags(t *testing.T) {
	tests := []struct {
		name     string
		src      *gedcom.Source
		contains []string
	}{
		{
			name: "basic source",
			src: &gedcom.Source{
				Title:  "Birth Records",
				Author: "John Archivist",
			},
			contains: []string{"TITL", "AUTH"},
		},
		{
			name: "full source",
			src: &gedcom.Source{
				Title:           "County Records",
				Author:          "Jane Historian",
				Publication:     "Published 2000",
				Text:            "Source text content",
				RepositoryLinks: []*gedcom.SourceRepositoryLink{{XRef: "@R1@"}},
			},
			contains: []string{"TITL", "AUTH", "PUBL", "TEXT", "REPO"},
		},
		{
			name: "source with media and notes",
			src: &gedcom.Source{
				Title:       "Source with attachments",
				Media:       []*gedcom.MediaLink{{MediaXRef: "@O1@"}},
				InlineNotes: []string{"Source note"},
			},
			contains: []string{"TITL", "OBJE", "NOTE"},
		},
		{
			name: "source with metadata",
			src: &gedcom.Source{
				Title:        "Source with metadata",
				ChangeDate:   &gedcom.ChangeDate{Date: "1 JAN 2024"},
				CreationDate: &gedcom.ChangeDate{Date: "1 JAN 2020"},
				RefNumbers:   []gedcom.RefNumber{{Value: "REF789"}},
				UIDs:         []string{"UID-SOURCE"},
			},
			contains: []string{"TITL", "CHAN", "CREA", "REFN", "UID"},
		},
		{
			name: "source with inline repository",
			src: &gedcom.Source{
				Title:           "Source with inline repo",
				RepositoryLinks: []*gedcom.SourceRepositoryLink{{Inline: &gedcom.InlineRepository{Name: "State Archives"}}},
			},
			contains: []string{"TITL", "REPO", "NAME"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := sourceToTags(tt.src, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("sourceToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

// TestSourceInlineRepositoryEncoding tests inline repository encoding in detail
func TestSourceInlineRepositoryEncoding(t *testing.T) {
	tests := []struct {
		name            string
		src             *gedcom.Source
		expectRepoTag   bool
		expectRepoValue string
		expectNameTag   bool
		expectNameValue string
	}{
		{
			name: "repository XRef takes precedence",
			src: &gedcom.Source{
				Title: "Test Source",
				RepositoryLinks: []*gedcom.SourceRepositoryLink{{
					XRef:   "@R1@",
					Inline: &gedcom.InlineRepository{Name: "Should be ignored"},
				}},
			},
			expectRepoTag:   true,
			expectRepoValue: "@R1@",
			expectNameTag:   false,
		},
		{
			name: "inline repository when no XRef",
			src: &gedcom.Source{
				Title:           "Test Source",
				RepositoryLinks: []*gedcom.SourceRepositoryLink{{Inline: &gedcom.InlineRepository{Name: "State Archives"}}},
			},
			expectRepoTag:   true,
			expectRepoValue: "",
			expectNameTag:   true,
			expectNameValue: "State Archives",
		},
		{
			name: "no repository when both empty",
			src: &gedcom.Source{
				Title: "Test Source",
			},
			expectRepoTag: false,
		},
		{
			name: "no repository when inline repo has empty name",
			src: &gedcom.Source{
				Title:           "Test Source",
				RepositoryLinks: []*gedcom.SourceRepositoryLink{{Inline: &gedcom.InlineRepository{Name: ""}}},
			},
			expectRepoTag: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := sourceToTags(tt.src, nil)

			// Find REPO tag
			var repoTag, nameTag *gedcom.Tag
			for i, tag := range tags {
				if tag.Tag == "REPO" && tag.Level == 1 {
					repoTag = tag
					// Look for NAME at next position
					if i+1 < len(tags) && tags[i+1].Tag == "NAME" && tags[i+1].Level == 2 {
						nameTag = tags[i+1]
					}
					break
				}
			}

			if tt.expectRepoTag {
				if repoTag == nil {
					t.Error("expected REPO tag but not found")
					return
				}
				if repoTag.Value != tt.expectRepoValue {
					t.Errorf("REPO value = %q, want %q", repoTag.Value, tt.expectRepoValue)
				}
			} else if repoTag != nil {
				t.Errorf("expected no REPO tag but found one with value %q", repoTag.Value)
			}

			if tt.expectNameTag {
				if nameTag == nil {
					t.Error("expected NAME tag but not found")
					return
				}
				if nameTag.Value != tt.expectNameValue {
					t.Errorf("NAME value = %q, want %q", nameTag.Value, tt.expectNameValue)
				}
			} else if nameTag != nil {
				t.Errorf("expected no NAME tag but found one with value %q", nameTag.Value)
			}
		})
	}
}

func TestSubmitterToTags(t *testing.T) {
	tests := []struct {
		name     string
		subm     *gedcom.Submitter
		contains []string
	}{
		{
			name: "basic submitter",
			subm: &gedcom.Submitter{
				Name: "John Genealogist",
			},
			contains: []string{"NAME"},
		},
		{
			name: "submitter with address",
			subm: &gedcom.Submitter{
				Name: "Jane Researcher",
				Address: &gedcom.Address{
					Line1:      "123 Main St",
					City:       "Boston",
					State:      "MA",
					PostalCode: "02101",
					Country:    "USA",
				},
			},
			contains: []string{"NAME", "ADDR", "ADR1", "CITY", "STAE", "POST", "CTRY"},
		},
		{
			name: "submitter with contact info",
			subm: &gedcom.Submitter{
				Name:     "Bob Archivist",
				Phone:    []string{"555-1234", "555-5678"},
				Email:    []string{"bob@example.com"},
				Language: []string{"English", "German"},
			},
			contains: []string{"NAME", "PHON", "EMAIL", "LANG"},
		},
		{
			name: "submitter with notes",
			subm: &gedcom.Submitter{
				Name:        "Alice Compiler",
				InlineNotes: []string{"Submitter note"},
			},
			contains: []string{"NAME", "NOTE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := submitterToTags(tt.subm, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("submitterToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestRepositoryToTags(t *testing.T) {
	tests := []struct {
		name     string
		repo     *gedcom.Repository
		contains []string
	}{
		{
			name: "basic repository",
			repo: &gedcom.Repository{
				Name: "City Archives",
			},
			contains: []string{"NAME"},
		},
		{
			name: "repository with address",
			repo: &gedcom.Repository{
				Name: "State Library",
				Address: &gedcom.Address{
					Line1:   "100 Library Way",
					City:    "Albany",
					State:   "NY",
					Country: "USA",
				},
			},
			contains: []string{"NAME", "ADDR", "ADR1", "CITY", "STAE", "CTRY"},
		},
		{
			name: "repository with notes",
			repo: &gedcom.Repository{
				Name:        "Family History Center",
				InlineNotes: []string{"Open Mon-Fri 9-5"},
			},
			contains: []string{"NAME", "NOTE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := repositoryToTags(tt.repo, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("repositoryToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

// TestNoteRecordTextIsSoleCONTProducer pins that a Note's body has exactly one
// carrier. Note.Continuation used to be a second one, emitted separately by
// noteToTags, so a hand-built note with a multi-line Text and a non-empty
// Continuation wrote its body twice (issue #487).
func TestNoteRecordTextIsSoleCONTProducer(t *testing.T) {
	rec := &gedcom.Record{
		XRef:   "@N1@",
		Type:   gedcom.RecordTypeNote,
		Entity: &gedcom.Note{XRef: "@N1@", Text: "First line\nSecond line\nThird line"},
	}

	value, tags := entityRecordText(rec, nil)
	if value != "First line" {
		t.Errorf("level-0 value = %q, want %q", value, "First line")
	}

	var conts []string
	for _, tag := range tags {
		if tag.Tag == "CONT" {
			conts = append(conts, tag.Value)
		}
	}
	want := []string{"Second line", "Third line"}
	if !reflect.DeepEqual(conts, want) {
		t.Errorf("CONT values = %v, want %v", conts, want)
	}

	// entityToTags must contribute nothing further, or the body doubles.
	if extra := entityToTags(rec, nil); len(extra) != 0 {
		t.Errorf("entityToTags() returned %d tags for a Note, want 0: %+v", len(extra), extra)
	}
}

func TestMediaObjectToTags(t *testing.T) {
	tests := []struct {
		name     string
		media    *gedcom.MediaObject
		contains []string
	}{
		{
			name: "media with single file",
			media: &gedcom.MediaObject{
				Files: []*gedcom.MediaFile{
					{FileRef: "photo.jpg", Form: "image/jpeg"},
				},
			},
			contains: []string{"FILE", "FORM"},
		},
		{
			name: "media with complete file info",
			media: &gedcom.MediaObject{
				Files: []*gedcom.MediaFile{
					{
						FileRef:   "photo.jpg",
						Form:      "image/jpeg",
						MediaType: "PHOTO",
						Title:     "Family Photo",
					},
				},
			},
			contains: []string{"FILE", "FORM", "MEDI", "TITL"},
		},
		{
			name: "media with translations",
			media: &gedcom.MediaObject{
				Files: []*gedcom.MediaFile{
					{
						FileRef: "audio.mp3",
						Form:    "audio/mpeg",
						Translations: []*gedcom.MediaTranslation{
							{FileRef: "transcript.txt", Form: "text/plain"},
						},
					},
				},
			},
			contains: []string{"FILE", "FORM", "TRAN"},
		},
		{
			name: "media with source citations",
			media: &gedcom.MediaObject{
				Files: []*gedcom.MediaFile{
					{FileRef: "document.pdf", Form: "application/pdf"},
				},
				SourceCitations: []*gedcom.SourceCitation{
					{SourceXRef: "@S1@"},
				},
			},
			contains: []string{"FILE", "SOUR"},
		},
		{
			name: "media with notes",
			media: &gedcom.MediaObject{
				Files: []*gedcom.MediaFile{
					{FileRef: "image.png"},
				},
				InlineNotes: []string{"Media note"},
			},
			contains: []string{"FILE", "NOTE"},
		},
		{
			name: "media with metadata",
			media: &gedcom.MediaObject{
				Files: []*gedcom.MediaFile{
					{FileRef: "file.jpg"},
				},
				ChangeDate:   &gedcom.ChangeDate{Date: "1 JAN 2024"},
				CreationDate: &gedcom.ChangeDate{Date: "1 JAN 2020"},
				RefNumbers:   []gedcom.RefNumber{{Value: "REF001"}, {Value: "REF002", Type: "user"}},
				UIDs:         []string{"UID-001"},
				Restriction:  "locked",
			},
			contains: []string{"FILE", "CHAN", "CREA", "REFN", "UID", "RESN"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := mediaObjectToTags(tt.media, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("mediaObjectToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestNameToTags(t *testing.T) {
	tests := []struct {
		name     string
		pname    *gedcom.PersonalName
		level    int
		contains []string
	}{
		{
			name:     "minimal name",
			pname:    &gedcom.PersonalName{Full: "John /Doe/"},
			level:    1,
			contains: []string{"NAME"},
		},
		{
			name: "full name with all parts",
			pname: &gedcom.PersonalName{
				Full:          "Dr. Johann /von Beethoven/ Jr.",
				Given:         "Johann",
				Surname:       "Beethoven",
				Prefix:        "Dr.",
				Suffix:        "Jr.",
				Nickname:      "Jo",
				SurnamePrefix: "von",
				Type:          "birth",
			},
			level:    1,
			contains: []string{"NAME", "GIVN", "SURN", "NPFX", "NSFX", "NICK", "SPFX", "TYPE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := nameToTags(tt.pname, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("nameToTags() missing expected tag %q", expected)
				}
			}

			// Verify level is correct for NAME tag
			if len(tags) > 0 && tags[0].Level != tt.level {
				t.Errorf("nameToTags() NAME tag level = %d, want %d", tags[0].Level, tt.level)
			}
		})
	}
}

func TestEventToTags(t *testing.T) {
	tests := []struct {
		name     string
		event    *gedcom.Event
		level    int
		contains []string
	}{
		{
			name:     "minimal event",
			event:    &gedcom.Event{Type: gedcom.EventBirth},
			level:    1,
			contains: []string{"BIRT"},
		},
		{
			name: "event with date and place",
			event: &gedcom.Event{
				Type:        gedcom.EventDeath,
				Date:        "31 DEC 1999",
				PlaceDetail: &gedcom.PlaceDetail{Name: "New York, NY"},
			},
			level:    1,
			contains: []string{"DEAT", "DATE", "PLAC"},
		},
		{
			name: "event with place coordinates",
			event: &gedcom.Event{
				Type: gedcom.EventBirth,
				PlaceDetail: &gedcom.PlaceDetail{
					Name: "Boston, MA",
					Form: "City, State",
					Coordinates: &gedcom.Coordinates{
						Latitude:  "N42.3601",
						Longitude: "W71.0589",
					},
				},
			},
			level:    1,
			contains: []string{"BIRT", "PLAC", "FORM", "MAP", "LATI", "LONG"},
		},
		{
			name: "event with subordinates",
			event: &gedcom.Event{
				Type:            gedcom.EventMarriage,
				Date:            "15 JUN 1920",
				EventTypeDetail: "Church wedding",
				Cause:           "Love",
				Age:             "25y",
				Agency:          "St. Mary's Church",
			},
			level:    1,
			contains: []string{"MARR", "DATE", "TYPE", "CAUS", "AGE", "AGNC"},
		},
		{
			name: "event with address",
			event: &gedcom.Event{
				Type: gedcom.EventBirth,
				Address: &gedcom.Address{
					Line1: "123 Hospital Road",
					City:  "Boston",
				},
			},
			level:    1,
			contains: []string{"BIRT", "ADDR", "ADR1", "CITY"},
		},
		{
			name: "event with contact info",
			event: &gedcom.Event{
				Type:    gedcom.EventMarriage,
				Phone:   []string{"555-1234"},
				Email:   []string{"info@church.org"},
				Fax:     []string{"555-4321"},
				Website: []string{"http://church.org"},
			},
			level:    1,
			contains: []string{"MARR", "PHON", "EMAIL", "FAX", "WWW"},
		},
		{
			name: "event with restriction and UID",
			event: &gedcom.Event{
				Type:        gedcom.EventDeath,
				Restriction: "confidential",
				UIDs:        []string{"EVENT-UID-123"},
				SortDate:    "1999-12-31",
			},
			level:    1,
			contains: []string{"DEAT", "RESN", "UID", "SDATE"},
		},
		{
			name: "event with notes and citations",
			event: &gedcom.Event{
				Type:        gedcom.EventBirth,
				InlineNotes: []string{"Birth note"},
				SourceCitations: []*gedcom.SourceCitation{
					{SourceXRef: "@S1@", Page: "p. 100"},
				},
			},
			level:    1,
			contains: []string{"BIRT", "NOTE", "SOUR", "PAGE"},
		},
		{
			name: "event with media",
			event: &gedcom.Event{
				Type: gedcom.EventMarriage,
				Media: []*gedcom.MediaLink{
					{MediaXRef: "@O1@", Title: "Wedding Photo"},
				},
			},
			level:    1,
			contains: []string{"MARR", "OBJE", "TITL"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := eventToTags(tt.event, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("eventToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestAttributeToTags(t *testing.T) {
	tests := []struct {
		name     string
		attr     *gedcom.Attribute
		level    int
		contains []string
	}{
		{
			name:     "basic attribute",
			attr:     &gedcom.Attribute{Type: "OCCU", Value: "Engineer"},
			level:    1,
			contains: []string{"OCCU"},
		},
		{
			name: "attribute with date and place",
			attr: &gedcom.Attribute{
				Type:        "EDUC",
				Value:       "Bachelor's Degree",
				Date:        "1985",
				PlaceDetail: &gedcom.PlaceDetail{Name: "MIT"},
			},
			level:    1,
			contains: []string{"EDUC", "DATE", "PLAC"},
		},
		{
			name: "attribute with source citation",
			attr: &gedcom.Attribute{
				Type:  "OCCU",
				Value: "Doctor",
				SourceCitations: []*gedcom.SourceCitation{
					{SourceXRef: "@S1@"},
				},
			},
			level:    1,
			contains: []string{"OCCU", "SOUR"},
		},
		{
			name: "attribute with type detail",
			attr: &gedcom.Attribute{
				Type:       "FACT",
				Value:      "Distinguished Service Cross",
				TypeDetail: "Award",
			},
			level:    1,
			contains: []string{"FACT", "TYPE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := attributeToTags(tt.attr, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("attributeToTags() missing expected tag %q", expected)
				}
			}

			// Verify level and value for main tag
			if len(tags) > 0 {
				if tags[0].Level != tt.level {
					t.Errorf("attributeToTags() main tag level = %d, want %d", tags[0].Level, tt.level)
				}
				if tags[0].Value != tt.attr.Value {
					t.Errorf("attributeToTags() main tag value = %q, want %q", tags[0].Value, tt.attr.Value)
				}
			}
		})
	}
}

// TestAttributeToTagsTypeDetail pins Attribute.TypeDetail onto a TYPE line at
// level+1, in the position eventToTags uses (after PLAC). Without it the
// entity-to-tags path of ADR 0003 would re-encode a bare "1 FACT" and lose the
// only thing that gives the attribute meaning (issue #386).
func TestAttributeToTagsTypeDetail(t *testing.T) {
	tests := []struct {
		name string
		attr *gedcom.Attribute
		want []*gedcom.Tag
	}{
		{
			name: "type detail after place",
			attr: &gedcom.Attribute{
				Type:        "IDNO",
				Value:       "12345",
				Date:        "1980",
				PlaceDetail: &gedcom.PlaceDetail{Name: "Oxford"},
				TypeDetail:  "National ID",
			},
			want: []*gedcom.Tag{
				{Level: 1, Tag: "IDNO", Value: "12345"},
				{Level: 2, Tag: "DATE", Value: "1980"},
				{Level: 2, Tag: "PLAC", Value: "Oxford"},
				{Level: 2, Tag: "TYPE", Value: "National ID"},
			},
		},
		{
			name: "empty payload carries only the type",
			attr: &gedcom.Attribute{Type: "FACT", TypeDetail: "Tomato"},
			want: []*gedcom.Tag{
				{Level: 1, Tag: "FACT", Value: ""},
				{Level: 2, Tag: "TYPE", Value: "Tomato"},
			},
		},
		{
			name: "no type line when unset",
			attr: &gedcom.Attribute{Type: "OCCU", Value: "Engineer"},
			want: []*gedcom.Tag{
				{Level: 1, Tag: "OCCU", Value: "Engineer"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := attributeToTags(tt.attr, 1, nil)
			if len(tags) != len(tt.want) {
				t.Fatalf("attributeToTags() returned %d tags, want %d: %v", len(tags), len(tt.want), tags)
			}
			for i, want := range tt.want {
				got := tags[i]
				if got.Level != want.Level || got.Tag != want.Tag || got.Value != want.Value {
					t.Errorf("tag[%d] = %d %s %q, want %d %s %q",
						i, got.Level, got.Tag, got.Value, want.Level, want.Tag, want.Value)
				}
			}
		})
	}
}

// TestAttributeTypeDetailEntityRoundTrip exercises the ADR 0003 entity-to-tags
// path, which is the only path where a missing Attribute.TypeDetail would lose
// data: writeRecord prefers record.Tags, so a decoded document re-encodes
// unchanged regardless (issue #386).
func TestAttributeTypeDetailEntityRoundTrip(t *testing.T) {
	input := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME John /Smith/
1 FACT Distinguished Service Cross
2 TYPE Award
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	// Drop the raw tags so the encoder must rebuild them from the entity.
	for _, rec := range doc.Records {
		if rec.Type == "INDI" {
			rec.Tags = nil
		}
	}

	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if !strings.Contains(buf.String(), "2 TYPE Award") {
		t.Errorf("entity-encoded output missing TYPE line:\n%s", buf.String())
	}

	redoc, err := decoder.Decode(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatalf("re-Decode() error = %v", err)
	}
	indi := redoc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("GetIndividual(@I1@) returned nil after round trip")
	}
	var fact *gedcom.Attribute
	for _, attr := range indi.Attributes {
		if attr.Type == "FACT" {
			fact = attr
			break
		}
	}
	if fact == nil {
		t.Fatal("FACT attribute lost in entity round trip")
	}
	if fact.TypeDetail != "Award" {
		t.Errorf("FACT TypeDetail = %q, want %q", fact.TypeDetail, "Award")
	}
	if fact.Value != "Distinguished Service Cross" {
		t.Errorf("FACT Value = %q, want %q", fact.Value, "Distinguished Service Cross")
	}
}

func TestSourceCitationToTags(t *testing.T) {
	tests := []struct {
		name     string
		cite     *gedcom.SourceCitation
		level    int
		contains []string
	}{
		{
			name:     "minimal citation",
			cite:     &gedcom.SourceCitation{SourceXRef: "@S1@"},
			level:    2,
			contains: []string{"SOUR"},
		},
		{
			name: "citation with page and quality",
			cite: &gedcom.SourceCitation{
				SourceXRef: "@S1@",
				Page:       "p. 42",
				Quality:    intPtr(3),
			},
			level:    2,
			contains: []string{"SOUR", "PAGE", "QUAY"},
		},
		{
			name: "citation with data",
			cite: &gedcom.SourceCitation{
				SourceXRef: "@S1@",
				Data: &gedcom.SourceCitationData{
					Date: "1 JAN 1900",
					Text: []*gedcom.SourceText{{Value: "Original text"}},
				},
			},
			level:    2,
			contains: []string{"SOUR", "DATA", "DATE", "TEXT"},
		},
		{
			name: "citation with Ancestry APID",
			cite: &gedcom.SourceCitation{
				SourceXRef: "@S1@",
				AncestryAPID: &gedcom.AncestryAPID{
					Raw:      "1,7602::2771226",
					Database: "7602",
					Record:   "2771226",
				},
			},
			level:    2,
			contains: []string{"SOUR", "_APID"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := sourceCitationToTags(tt.cite, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("sourceCitationToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

// TestAncestryAPIDEncoding tests that Ancestry APID is correctly encoded
func TestAncestryAPIDEncoding(t *testing.T) {
	tests := []struct {
		name          string
		cite          *gedcom.SourceCitation
		expectAPID    bool
		expectedValue string
	}{
		{
			name: "citation with APID",
			cite: &gedcom.SourceCitation{
				SourceXRef: "@S1@",
				AncestryAPID: &gedcom.AncestryAPID{
					Raw:      "1,7602::2771226",
					Database: "7602",
					Record:   "2771226",
				},
			},
			expectAPID:    true,
			expectedValue: "1,7602::2771226",
		},
		{
			name: "citation without APID",
			cite: &gedcom.SourceCitation{
				SourceXRef: "@S1@",
			},
			expectAPID: false,
		},
		{
			name: "citation with nil APID",
			cite: &gedcom.SourceCitation{
				SourceXRef:   "@S1@",
				AncestryAPID: nil,
			},
			expectAPID: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := sourceCitationToTags(tt.cite, 2, nil)

			// Find _APID tag
			var apidTag *gedcom.Tag
			for _, tag := range tags {
				if tag.Tag == "_APID" {
					apidTag = tag
					break
				}
			}

			if tt.expectAPID {
				if apidTag == nil {
					t.Error("expected _APID tag but not found")
					return
				}
				if apidTag.Value != tt.expectedValue {
					t.Errorf("_APID value = %q, want %q", apidTag.Value, tt.expectedValue)
				}
				if apidTag.Level != 3 { // level 2 (SOUR) + 1
					t.Errorf("_APID level = %d, want 3", apidTag.Level)
				}
			} else if apidTag != nil {
				t.Errorf("expected no _APID tag but found one with value %q", apidTag.Value)
			}
		})
	}
}

func TestAddressToTags(t *testing.T) {
	tests := []struct {
		name     string
		addr     *gedcom.Address
		level    int
		contains []string
	}{
		{
			name:     "address with line1 only",
			addr:     &gedcom.Address{Line1: "123 Main St"},
			level:    1,
			contains: []string{"ADDR", "ADR1"},
		},
		{
			name: "full address",
			addr: &gedcom.Address{
				Line1:      "123 Main St",
				Line2:      "Apt 4",
				Line3:      "Building B",
				City:       "Boston",
				State:      "MA",
				PostalCode: "02101",
				Country:    "USA",
			},
			level:    1,
			contains: []string{"ADDR", "ADR1", "ADR2", "ADR3", "CITY", "STAE", "POST", "CTRY"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := addressToTags(tt.addr, nil, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("addressToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

// TestAddressToTagsPayloadAndLines pins issue #706: the ADDR payload is
// written from Full with its CONT lines, and ADR1-ADR3 from Line1-Line3 alone,
// with no CONT under any of them.
func TestAddressToTagsPayloadAndLines(t *testing.T) {
	tests := []struct {
		name string
		addr *gedcom.Address
		want []string
	}{
		{
			name: "multi-line payload beside ADR1 and ADR2",
			addr: &gedcom.Address{
				Full:  "Margaret Cross Norton Building\nCapitol Complex\nUSA",
				Line1: "Margaret Cross Norton Building",
				Line2: "Capitol Complex",
				City:  "Springfield",
			},
			want: []string{
				"1 ADDR Margaret Cross Norton Building",
				"2 CONT Capitol Complex",
				"2 CONT USA",
				"2 ADR1 Margaret Cross Norton Building",
				"2 ADR2 Capitol Complex",
				"2 CITY Springfield",
			},
		},
		{
			name: "payload only",
			addr: &gedcom.Address{Full: "1 Main St\nBoston"},
			want: []string{"1 ADDR 1 Main St", "2 CONT Boston"},
		},
		{
			name: "ADR1 only writes an empty ADDR",
			addr: &gedcom.Address{Line1: "1 Main St"},
			want: []string{"1 ADDR", "2 ADR1 1 Main St"},
		},
		{
			// The line break stays in the value; writeValue writes it as CONT
			// (#1080).
			name: "line break in ADR1 is kept for CONT",
			addr: &gedcom.Address{Line1: "1 Main St\nBoston"},
			want: []string{"1 ADDR", "2 ADR1 1 Main St\nBoston"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatTags(addressToTags(tt.addr, nil, 1, nil))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("addressToTags() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestLDSOrdinanceToTags(t *testing.T) {
	tests := []struct {
		name     string
		ord      *gedcom.LDSOrdinance
		level    int
		contains []string
	}{
		{
			name:     "minimal ordinance",
			ord:      &gedcom.LDSOrdinance{Type: "BAPL"},
			level:    1,
			contains: []string{"BAPL"},
		},
		{
			name: "full ordinance",
			ord: &gedcom.LDSOrdinance{
				Type:   "ENDL",
				Date:   "1 JAN 1900",
				Temple: "LOGAN",
				Place:  "Logan, Utah",
				Status: "COMPLETED",
			},
			level:    1,
			contains: []string{"ENDL", "DATE", "TEMP", "PLAC", "STAT"},
		},
		{
			name: "SLGC with family reference",
			ord: &gedcom.LDSOrdinance{
				Type:       "SLGC",
				Date:       "1 FEB 1900",
				Temple:     "SLAKE",
				FamilyXRef: "@F1@",
			},
			level:    1,
			contains: []string{"SLGC", "DATE", "TEMP", "FAMC"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := ldsOrdinanceToTags(tt.ord, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("ldsOrdinanceToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestFamilyLinkToTags(t *testing.T) {
	tests := []struct {
		name     string
		link     *gedcom.FamilyLink
		tagName  string
		level    int
		contains []string
	}{
		{
			name:     "link without pedigree",
			link:     &gedcom.FamilyLink{FamilyXRef: "@F1@"},
			tagName:  "FAMC",
			level:    1,
			contains: []string{"FAMC"},
		},
		{
			name: "link with pedigree",
			link: &gedcom.FamilyLink{
				FamilyXRef: "@F1@",
				Pedigree:   "birth",
			},
			tagName:  "FAMC",
			level:    1,
			contains: []string{"FAMC", "PEDI"},
		},
		{
			// PEDI is a FAMC-only substructure in the spec, but the writer
			// emits it under FAMS too whenever Pedigree is set. That is the
			// deliberate lossless-representation choice from #534: a source
			// file that put PEDI under FAMS survives the typed round trip
			// rather than having the value silently dropped.
			name: "spouse link keeps a pedigree the source gave it",
			link: &gedcom.FamilyLink{
				FamilyXRef: "@F1@",
				Pedigree:   "birth",
			},
			tagName:  "FAMS",
			level:    1,
			contains: []string{"FAMS", "PEDI"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := familyLinkToTags(tt.link, tt.tagName, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("familyLinkToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestAssociationToTags(t *testing.T) {
	tests := []struct {
		name     string
		assoc    *gedcom.Association
		level    int
		contains []string
	}{
		{
			name:     "minimal association",
			assoc:    &gedcom.Association{IndividualXRef: "@I2@"},
			level:    1,
			contains: []string{"ASSO"},
		},
		{
			name: "association with role",
			assoc: &gedcom.Association{
				IndividualXRef: "@I2@",
				Role:           "GODP",
			},
			level:    1,
			contains: []string{"ASSO", "ROLE"},
		},
		{
			name: "association with notes",
			assoc: &gedcom.Association{
				IndividualXRef: "@I2@",
				Role:           "WITN",
				InlineNotes:    []string{"Witness at wedding"},
			},
			level:    1,
			contains: []string{"ASSO", "ROLE", "NOTE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := associationToTags(tt.assoc, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("associationToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestChangeDateToTags(t *testing.T) {
	tests := []struct {
		name     string
		cd       *gedcom.ChangeDate
		level    int
		tagName  string
		contains []string
	}{
		{
			name:     "date only",
			cd:       &gedcom.ChangeDate{Date: "1 JAN 2024"},
			level:    1,
			tagName:  "CHAN",
			contains: []string{"CHAN", "DATE"},
		},
		{
			name:     "date with time",
			cd:       &gedcom.ChangeDate{Date: "1 JAN 2024", Time: "12:30:00"},
			level:    1,
			tagName:  "CHAN",
			contains: []string{"CHAN", "DATE", "TIME"},
		},
		{
			name:     "creation date",
			cd:       &gedcom.ChangeDate{Date: "1 JAN 2020"},
			level:    1,
			tagName:  "CREA",
			contains: []string{"CREA", "DATE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := changeDateToTags(tt.cd, tt.level, tt.tagName, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("changeDateToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestMediaLinkToTags(t *testing.T) {
	tests := []struct {
		name     string
		link     *gedcom.MediaLink
		level    int
		contains []string
	}{
		{
			name:     "minimal media link",
			link:     &gedcom.MediaLink{MediaXRef: "@O1@"},
			level:    1,
			contains: []string{"OBJE"},
		},
		{
			name: "media link with title",
			link: &gedcom.MediaLink{
				MediaXRef: "@O1@",
				Title:     "Family Photo",
			},
			level:    1,
			contains: []string{"OBJE", "TITL"},
		},
		{
			name: "media link with crop",
			link: &gedcom.MediaLink{
				MediaXRef: "@O1@",
				Crop: &gedcom.CropRegion{
					Top:    10,
					Left:   20,
					Height: 100,
					Width:  200,
				},
			},
			level:    1,
			contains: []string{"OBJE", "CROP", "TOP", "LEFT", "HEIGHT", "WIDTH"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := mediaLinkToTags(tt.link, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("mediaLinkToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestCropRegionToTags(t *testing.T) {
	tests := []struct {
		name     string
		crop     *gedcom.CropRegion
		level    int
		contains []string
	}{
		{
			name:     "zero values not written",
			crop:     &gedcom.CropRegion{},
			level:    2,
			contains: []string{"CROP"},
		},
		{
			name: "all values set",
			crop: &gedcom.CropRegion{
				Top:    10,
				Left:   20,
				Height: 100,
				Width:  200,
			},
			level:    2,
			contains: []string{"CROP", "TOP", "LEFT", "HEIGHT", "WIDTH"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := cropRegionToTags(tt.crop, tt.level)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("cropRegionToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestMediaFileToTags(t *testing.T) {
	tests := []struct {
		name     string
		file     *gedcom.MediaFile
		level    int
		contains []string
	}{
		{
			name:     "minimal file",
			file:     &gedcom.MediaFile{FileRef: "photo.jpg"},
			level:    1,
			contains: []string{"FILE"},
		},
		{
			name: "file with form",
			file: &gedcom.MediaFile{
				FileRef: "photo.jpg",
				Form:    "image/jpeg",
			},
			level:    1,
			contains: []string{"FILE", "FORM"},
		},
		{
			name: "file with media type",
			file: &gedcom.MediaFile{
				FileRef:   "photo.jpg",
				Form:      "image/jpeg",
				MediaType: "PHOTO",
			},
			level:    1,
			contains: []string{"FILE", "FORM", "MEDI"},
		},
		{
			name: "file with title",
			file: &gedcom.MediaFile{
				FileRef: "photo.jpg",
				Title:   "Wedding Photo",
			},
			level:    1,
			contains: []string{"FILE", "TITL"},
		},
		{
			name: "file with translations",
			file: &gedcom.MediaFile{
				FileRef: "audio.mp3",
				Form:    "audio/mpeg",
				Translations: []*gedcom.MediaTranslation{
					{FileRef: "transcript.txt", Form: "text/plain"},
				},
			},
			level:    1,
			contains: []string{"FILE", "FORM", "TRAN"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := mediaFileToTags(tt.file, tt.level, "MEDI", nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("mediaFileToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

// TestMediaObjectMediaTypeSpelling pins the media type's tag by output
// version: TYPE in a 5.5/5.5.1 multimedia record, MEDI in 7.0.
func TestMediaObjectMediaTypeSpelling(t *testing.T) {
	file := &gedcom.MediaFile{FileRef: "photo.jpg", Form: "jpg", MediaType: "photo"}
	for version, want := range map[gedcom.Version]string{
		gedcom.Version55: "TYPE", gedcom.Version551: "TYPE", gedcom.Version70: "MEDI",
	} {
		opts := (&EncodeOptions{TargetVersion: version}).forOutput(nil)
		tags := mediaObjectToTags(&gedcom.MediaObject{Files: []*gedcom.MediaFile{file}}, opts)
		if len(tags) != 3 || tags[2].Level != 3 || tags[2].Tag != want || tags[2].Value != "photo" {
			t.Errorf("%s: media type written as %+v, want 3 %s photo", version, tags[len(tags)-1], want)
		}
	}
}

func TestMediaTranslationToTags(t *testing.T) {
	tests := []struct {
		name     string
		tran     *gedcom.MediaTranslation
		level    int
		contains []string
	}{
		{
			name:     "minimal translation",
			tran:     &gedcom.MediaTranslation{FileRef: "alt.txt"},
			level:    2,
			contains: []string{"TRAN"},
		},
		{
			name: "translation with form",
			tran: &gedcom.MediaTranslation{
				FileRef: "alt.txt",
				Form:    "text/plain",
			},
			level:    2,
			contains: []string{"TRAN", "FORM"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := mediaTranslationToTags(tt.tran, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("mediaTranslationToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestPlaceToTags(t *testing.T) {
	tests := []struct {
		name   string
		detail *gedcom.PlaceDetail
		level  int
		want   []string
	}{
		{
			name:   "nil detail writes nothing",
			detail: nil,
			level:  2,
			want:   []string{},
		},
		{
			name:   "empty name still writes a bare PLAC",
			detail: &gedcom.PlaceDetail{},
			level:  2,
			want:   []string{"2 PLAC"},
		},
		{
			name:   "place name only",
			detail: &gedcom.PlaceDetail{Name: "Boston, MA"},
			level:  2,
			want:   []string{"2 PLAC Boston, MA"},
		},
		{
			name:   "place with form",
			detail: &gedcom.PlaceDetail{Name: "Boston, MA", Form: "City, State"},
			level:  2,
			want:   []string{"2 PLAC Boston, MA", "3 FORM City, State"},
		},
		{
			name: "place with coordinates",
			detail: &gedcom.PlaceDetail{
				Name: "Boston, MA",
				Coordinates: &gedcom.Coordinates{
					Latitude:  "N42.3601",
					Longitude: "W71.0589",
				},
			},
			level: 2,
			want: []string{
				"2 PLAC Boston, MA",
				"3 MAP",
				"4 LATI N42.3601",
				"4 LONG W71.0589",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatTags(placeToTags(tt.detail, tt.level, nil))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("placeToTags() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestCoordinatesToTags(t *testing.T) {
	tests := []struct {
		name     string
		coords   *gedcom.Coordinates
		level    int
		contains []string
	}{
		{
			name:     "empty coordinates",
			coords:   &gedcom.Coordinates{},
			level:    3,
			contains: []string{"MAP"},
		},
		{
			name: "full coordinates",
			coords: &gedcom.Coordinates{
				Latitude:  "N42.3601",
				Longitude: "W71.0589",
			},
			level:    3,
			contains: []string{"MAP", "LATI", "LONG"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := coordinatesToTags(tt.coords, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("coordinatesToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

// TestSourceCitationDataToTagsOrder pins the exact line sequence for repeated
// TEXT (#497): every entry in order, CONT and MIME/LANG one level below TEXT,
// an empty Value still written (the entry records that a TEXT line existed),
// and a nil entry skipped.
func TestSourceCitationDataToTagsOrder(t *testing.T) {
	data := &gedcom.SourceCitationData{
		Date: "1 JAN 1900",
		Text: []*gedcom.SourceText{
			{Value: "One\nTwo", MIME: "text/plain"},
			nil,
			{Value: ""},
			{Value: "Drei", Language: "de"},
		},
	}
	want := []string{
		"3 DATA ",
		"4 DATE 1 JAN 1900",
		"4 TEXT One",
		"5 CONT Two",
		"5 MIME text/plain",
		"4 TEXT ",
		"4 TEXT Drei",
		"5 LANG de",
	}
	tags := sourceCitationDataToTags(data, 3, nil)
	got := make([]string, len(tags))
	for i, tag := range tags {
		got[i] = strconv.Itoa(tag.Level) + " " + tag.Tag + " " + tag.Value
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("sourceCitationDataToTags lines:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestSourceCitationDataToTags(t *testing.T) {
	tests := []struct {
		name     string
		data     *gedcom.SourceCitationData
		level    int
		contains []string
	}{
		{
			name:     "empty data",
			data:     &gedcom.SourceCitationData{},
			level:    3,
			contains: []string{"DATA"},
		},
		{
			name: "data with date only",
			data: &gedcom.SourceCitationData{
				Date: "1 JAN 1900",
			},
			level:    3,
			contains: []string{"DATA", "DATE"},
		},
		{
			name: "full data",
			data: &gedcom.SourceCitationData{
				Date: "1 JAN 1900",
				Text: []*gedcom.SourceText{{Value: "Original text from source"}},
			},
			level:    3,
			contains: []string{"DATA", "DATE", "TEXT"},
		},
		{
			name: "text with MIME and LANG",
			data: &gedcom.SourceCitationData{
				Text: []*gedcom.SourceText{{Value: "Passage", MIME: "text/plain", Language: "en"}},
			},
			level:    3,
			contains: []string{"DATA", "TEXT", "MIME", "LANG"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := sourceCitationDataToTags(tt.data, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("sourceCitationDataToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

// TestEntityToTagsDispatch tests that entityToTags correctly dispatches to entity-specific converters
func TestEntityToTagsDispatch(t *testing.T) {
	tests := []struct {
		name       string
		record     *gedcom.Record
		expectTags bool
	}{
		{
			name: "individual dispatch",
			record: &gedcom.Record{
				Type:   gedcom.RecordTypeIndividual,
				Entity: &gedcom.Individual{Sex: "M"},
			},
			expectTags: true,
		},
		{
			name: "family dispatch",
			record: &gedcom.Record{
				Type:   gedcom.RecordTypeFamily,
				Entity: &gedcom.Family{Husband: "@I1@"},
			},
			expectTags: true,
		},
		{
			name: "source dispatch",
			record: &gedcom.Record{
				Type:   gedcom.RecordTypeSource,
				Entity: &gedcom.Source{Title: "Test"},
			},
			expectTags: true,
		},
		{
			name: "submitter dispatch",
			record: &gedcom.Record{
				Type:   gedcom.RecordTypeSubmitter,
				Entity: &gedcom.Submitter{Name: "Test"},
			},
			expectTags: true,
		},
		{
			name: "repository dispatch",
			record: &gedcom.Record{
				Type:   gedcom.RecordTypeRepository,
				Entity: &gedcom.Repository{Name: "Test"},
			},
			expectTags: true,
		},
		{
			name: "note dispatch",
			record: &gedcom.Record{
				Type:   gedcom.RecordTypeNote,
				Entity: &gedcom.Note{Text: "line"},
			},
			expectTags: false,
		},
		{
			name: "media dispatch",
			record: &gedcom.Record{
				Type: gedcom.RecordTypeMedia,
				Entity: &gedcom.MediaObject{
					Files: []*gedcom.MediaFile{{FileRef: "test.jpg"}},
				},
			},
			expectTags: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := entityToTags(tt.record, nil)
			if tt.expectTags && tags == nil {
				t.Errorf("entityToTags() returned nil, expected tags")
			}
			if !tt.expectTags && tags != nil {
				t.Errorf("entityToTags() returned tags, expected nil")
			}
		})
	}
}

// tagNamesToMap converts a slice of tags to a map of tag names for easier assertion
func tagNamesToMap(tags []*gedcom.Tag) map[string]bool {
	result := make(map[string]bool)
	for _, tag := range tags {
		result[tag.Tag] = true
	}
	return result
}

// TestTextToTags tests the textToTags helper function for CONT continuation handling
func TestTextToTags(t *testing.T) {
	tests := []struct {
		name          string
		value         string
		level         int
		tagName       string
		expectedTags  int
		expectedFirst string // Value of first tag
		expectedConts int    // Number of CONT tags expected
	}{
		{
			name:          "empty value",
			value:         "",
			level:         1,
			tagName:       "NOTE",
			expectedTags:  1,
			expectedFirst: "",
			expectedConts: 0,
		},
		{
			name:          "single line without newline",
			value:         "This is a simple note",
			level:         1,
			tagName:       "NOTE",
			expectedTags:  1,
			expectedFirst: "This is a simple note",
			expectedConts: 0,
		},
		{
			name:          "two lines",
			value:         "Line 1\nLine 2",
			level:         1,
			tagName:       "NOTE",
			expectedTags:  2,
			expectedFirst: "Line 1",
			expectedConts: 1,
		},
		{
			name:          "three lines",
			value:         "Line 1\nLine 2\nLine 3",
			level:         1,
			tagName:       "NOTE",
			expectedTags:  3,
			expectedFirst: "Line 1",
			expectedConts: 2,
		},
		{
			name:          "trailing newline",
			value:         "Line 1\nLine 2\n",
			level:         1,
			tagName:       "NOTE",
			expectedTags:  3,
			expectedFirst: "Line 1",
			expectedConts: 2, // includes empty line from trailing newline
		},
		{
			name:          "leading newline",
			value:         "\nLine 2",
			level:         1,
			tagName:       "NOTE",
			expectedTags:  2,
			expectedFirst: "",
			expectedConts: 1,
		},
		{
			name:          "multiple empty lines",
			value:         "Line 1\n\n\nLine 4",
			level:         1,
			tagName:       "NOTE",
			expectedTags:  4,
			expectedFirst: "Line 1",
			expectedConts: 3,
		},
		{
			name:          "TEXT tag at level 2",
			value:         "Source text\nwith continuation",
			level:         2,
			tagName:       "TEXT",
			expectedTags:  2,
			expectedFirst: "Source text",
			expectedConts: 1,
		},
		{
			name:          "level 3 with multiple lines",
			value:         "A\nB\nC",
			level:         3,
			tagName:       "NOTE",
			expectedTags:  3,
			expectedFirst: "A",
			expectedConts: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := textToTags(tt.value, tt.level, tt.tagName, nil)

			// Check total number of tags
			if len(tags) != tt.expectedTags {
				t.Errorf("textToTags() returned %d tags, want %d", len(tags), tt.expectedTags)
			}

			// Check first tag
			if len(tags) > 0 {
				if tags[0].Tag != tt.tagName {
					t.Errorf("first tag = %q, want %q", tags[0].Tag, tt.tagName)
				}
				if tags[0].Level != tt.level {
					t.Errorf("first tag level = %d, want %d", tags[0].Level, tt.level)
				}
				if tags[0].Value != tt.expectedFirst {
					t.Errorf("first tag value = %q, want %q", tags[0].Value, tt.expectedFirst)
				}
			}

			// Count CONT tags and verify their levels
			contCount := 0
			for i := 1; i < len(tags); i++ {
				if tags[i].Tag == "CONT" {
					contCount++
					// CONT tags should be at level+1
					if tags[i].Level != tt.level+1 {
						t.Errorf("CONT tag at index %d has level %d, want %d", i, tags[i].Level, tt.level+1)
					}
				}
			}
			if contCount != tt.expectedConts {
				t.Errorf("found %d CONT tags, want %d", contCount, tt.expectedConts)
			}
		})
	}
}

// TestTextToTagsValues verifies the exact values of generated tags
func TestTextToTagsValues(t *testing.T) {
	tests := []struct {
		name           string
		value          string
		expectedValues []string
	}{
		{
			name:           "simple multiline",
			value:          "First\nSecond\nThird",
			expectedValues: []string{"First", "Second", "Third"},
		},
		{
			name:           "with empty middle line",
			value:          "Start\n\nEnd",
			expectedValues: []string{"Start", "", "End"},
		},
		{
			name:           "only newlines",
			value:          "\n\n",
			expectedValues: []string{"", "", ""},
		},
		{
			name:           "unicode content",
			value:          "日本語\n中文\nHello",
			expectedValues: []string{"日本語", "中文", "Hello"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := textToTags(tt.value, 1, "NOTE", nil)

			if len(tags) != len(tt.expectedValues) {
				t.Fatalf("got %d tags, want %d", len(tags), len(tt.expectedValues))
			}

			for i, expectedValue := range tt.expectedValues {
				if tags[i].Value != expectedValue {
					t.Errorf("tag[%d].Value = %q, want %q", i, tags[i].Value, expectedValue)
				}
			}
		})
	}
}

// TestMultilineNoteEncoding tests that multiline notes are encoded correctly
func TestMultilineNoteEncoding(t *testing.T) {
	// Test with Individual
	t.Run("individual with multiline note", func(t *testing.T) {
		indi := &gedcom.Individual{
			InlineNotes: []string{"Line 1\nLine 2\nLine 3"},
		}

		tags := individualToTags(indi, nil)
		tagMap := tagNamesToMap(tags)

		if !tagMap["NOTE"] {
			t.Error("missing NOTE tag")
		}
		if !tagMap["CONT"] {
			t.Error("missing CONT tag for multiline note")
		}

		// Verify structure: NOTE at level 1, CONT at level 2
		noteFound := false
		contCount := 0
		for _, tag := range tags {
			if tag.Tag == "NOTE" && tag.Level == 1 {
				noteFound = true
			}
			if tag.Tag == "CONT" && tag.Level == 2 {
				contCount++
			}
		}
		if !noteFound {
			t.Error("NOTE tag not at level 1")
		}
		if contCount != 2 {
			t.Errorf("expected 2 CONT tags at level 2, got %d", contCount)
		}
	})

	// Test with Family
	t.Run("family with multiline note", func(t *testing.T) {
		fam := &gedcom.Family{
			InlineNotes: []string{"Family note\nwith continuation"},
		}

		tags := familyToTags(fam, nil)
		tagMap := tagNamesToMap(tags)

		if !tagMap["NOTE"] {
			t.Error("missing NOTE tag")
		}
		if !tagMap["CONT"] {
			t.Error("missing CONT tag for multiline note")
		}
	})

	// Test with Source (TEXT field)
	t.Run("source with multiline text", func(t *testing.T) {
		src := &gedcom.Source{
			Text: "Source text line 1\nSource text line 2",
		}

		tags := sourceToTags(src, nil)
		tagMap := tagNamesToMap(tags)

		if !tagMap["TEXT"] {
			t.Error("missing TEXT tag")
		}
		if !tagMap["CONT"] {
			t.Error("missing CONT tag for multiline text")
		}
	})

	// Test with Event notes
	t.Run("event with multiline note", func(t *testing.T) {
		event := &gedcom.Event{
			Type:        gedcom.EventBirth,
			InlineNotes: []string{"Event note\nwith details"},
		}

		tags := eventToTags(event, 1, nil)
		tagMap := tagNamesToMap(tags)

		if !tagMap["NOTE"] {
			t.Error("missing NOTE tag")
		}
		if !tagMap["CONT"] {
			t.Error("missing CONT tag for multiline event note")
		}

		// Verify NOTE at level 2 (event at level 1, note subordinate)
		// and CONT at level 3
		for _, tag := range tags {
			if tag.Tag == "NOTE" && tag.Level != 2 {
				t.Errorf("event NOTE should be at level 2, got %d", tag.Level)
			}
			if tag.Tag == "CONT" && tag.Level != 3 {
				t.Errorf("event CONT should be at level 3, got %d", tag.Level)
			}
		}
	})

	// Test SourceCitationData TEXT
	t.Run("source citation data with multiline text", func(t *testing.T) {
		data := &gedcom.SourceCitationData{
			Text: []*gedcom.SourceText{{Value: "Citation text\nwith more info"}},
		}

		tags := sourceCitationDataToTags(data, 3, nil)
		tagMap := tagNamesToMap(tags)

		if !tagMap["TEXT"] {
			t.Error("missing TEXT tag")
		}
		if !tagMap["CONT"] {
			t.Error("missing CONT tag for multiline citation text")
		}

		// TEXT at level 4, CONT at level 5
		for _, tag := range tags {
			if tag.Tag == "TEXT" && tag.Level != 4 {
				t.Errorf("citation TEXT should be at level 4, got %d", tag.Level)
			}
			if tag.Tag == "CONT" && tag.Level != 5 {
				t.Errorf("citation CONT should be at level 5, got %d", tag.Level)
			}
		}
	})

	// Test Association notes
	t.Run("association with multiline note", func(t *testing.T) {
		assoc := &gedcom.Association{
			IndividualXRef: "@I2@",
			InlineNotes:    []string{"Association note\nwith continuation"},
		}

		tags := associationToTags(assoc, 1, nil)
		tagMap := tagNamesToMap(tags)

		if !tagMap["NOTE"] {
			t.Error("missing NOTE tag")
		}
		if !tagMap["CONT"] {
			t.Error("missing CONT tag for multiline association note")
		}
	})

	// Test Submitter notes
	t.Run("submitter with multiline note", func(t *testing.T) {
		subm := &gedcom.Submitter{
			Name:        "Test Submitter",
			InlineNotes: []string{"Submitter note\nwith continuation"},
		}

		tags := submitterToTags(subm, nil)
		tagMap := tagNamesToMap(tags)

		if !tagMap["NOTE"] {
			t.Error("missing NOTE tag")
		}
		if !tagMap["CONT"] {
			t.Error("missing CONT tag for multiline submitter note")
		}
	})

	// Test Repository notes
	t.Run("repository with multiline note", func(t *testing.T) {
		repo := &gedcom.Repository{
			Name:        "Test Repository",
			InlineNotes: []string{"Repository note\nwith continuation"},
		}

		tags := repositoryToTags(repo, nil)
		tagMap := tagNamesToMap(tags)

		if !tagMap["NOTE"] {
			t.Error("missing NOTE tag")
		}
		if !tagMap["CONT"] {
			t.Error("missing CONT tag for multiline repository note")
		}
	})

	// Test MediaObject notes
	t.Run("media object with multiline note", func(t *testing.T) {
		media := &gedcom.MediaObject{
			Files:       []*gedcom.MediaFile{{FileRef: "test.jpg"}},
			InlineNotes: []string{"Media note\nwith continuation"},
		}

		tags := mediaObjectToTags(media, nil)
		tagMap := tagNamesToMap(tags)

		if !tagMap["NOTE"] {
			t.Error("missing NOTE tag")
		}
		if !tagMap["CONT"] {
			t.Error("missing CONT tag for multiline media note")
		}
	})
}

// TestSingleLineNoteNoConts verifies single line notes don't generate CONT tags
func TestSingleLineNoteNoConts(t *testing.T) {
	indi := &gedcom.Individual{
		InlineNotes: []string{"Single line note without newlines"},
	}

	tags := individualToTags(indi, nil)

	for _, tag := range tags {
		if tag.Tag == "CONT" {
			t.Error("single line note should not generate CONT tags")
		}
	}
}

// wrapLine returns the pieces textToTags writes one line as under opts: the
// line's first piece, then each CONC.
func wrapLine(line string, opts *EncodeOptions) []string {
	var pieces []string
	for _, seg := range concsplit.Fold(line, lineWrapLength(opts, 1, "", "NOTE"), nil) {
		pieces = append(pieces, seg.Value)
	}
	return pieces
}

// TestWrapLine tests how lineWrapLength cuts one line
func TestWrapLine(t *testing.T) {
	tests := []struct {
		name          string
		line          string
		opts          *EncodeOptions
		expectedCount int
		expectedFirst string
		expectedLast  string
	}{
		{
			name:          "short line - no split",
			line:          "Short line",
			opts:          DefaultOptions(),
			expectedCount: 1,
			expectedFirst: "Short line",
			expectedLast:  "Short line",
		},
		{
			name:          "exactly at max length - no split",
			line:          string(make([]byte, 248)),
			opts:          DefaultOptions(),
			expectedCount: 1,
			expectedFirst: string(make([]byte, 248)),
			expectedLast:  string(make([]byte, 248)),
		},
		{
			name:          "nil opts uses default",
			line:          "Short line",
			opts:          nil,
			expectedCount: 1,
			expectedFirst: "Short line",
			expectedLast:  "Short line",
		},
		{
			name:          "disabled line wrap",
			line:          "This is a very long line that exceeds the maximum length but should not be split because DisableLineWrap is true. " + string(make([]byte, 200)),
			opts:          &EncodeOptions{DisableLineWrap: true},
			expectedCount: 1,
		},
		{
			name:          "custom max length",
			line:          "This is a test line with more than 20 chars",
			opts:          &EncodeOptions{MaxLineLength: 20},
			expectedCount: 3, // 20, 20, rest
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segments := wrapLine(tt.line, tt.opts)

			if len(segments) != tt.expectedCount {
				t.Errorf("wrapLine() returned %d segments, want %d", len(segments), tt.expectedCount)
			}

			if tt.expectedFirst != "" && len(segments) > 0 && segments[0] != tt.expectedFirst {
				t.Errorf("first segment = %q, want %q", segments[0], tt.expectedFirst)
			}

			if tt.expectedLast != "" && len(segments) > 0 && segments[len(segments)-1] != tt.expectedLast {
				t.Errorf("last segment = %q, want %q", segments[len(segments)-1], tt.expectedLast)
			}
		})
	}
}

// TestWrapLineSegmentEdges asserts every split of a long line lands
// between two non-space characters and on a rune boundary, and that the
// segments rebuild the line. A space at a segment edge is lost by readers
// that trim lines (issue #565).
func TestWrapLineSegmentEdges(t *testing.T) {
	lines := []string{
		strings.Repeat("word ", 60),
		strings.Repeat("日本語 テキスト ", 30),
		strings.Repeat("ab ", 100),
	}
	for _, line := range lines {
		for _, maxLen := range []int{7, 20, 100} {
			segments := wrapLine(line, &EncodeOptions{MaxLineLength: maxLen})
			if got := strings.Join(segments, ""); got != line {
				t.Fatalf("maxLen %d: segments rebuild %q, want %q", maxLen, got, line)
			}
			for i, seg := range segments {
				if !utf8.ValidString(seg) {
					t.Errorf("maxLen %d: segment %d %q is not valid UTF-8", maxLen, i, seg)
				}
				if i < len(segments)-1 && strings.HasSuffix(seg, " ") {
					t.Errorf("maxLen %d: segment %d %q ends with a space", maxLen, i, seg)
				}
				if i > 0 && strings.HasPrefix(seg, " ") {
					t.Errorf("maxLen %d: segment %d %q starts with a space", maxLen, i, seg)
				}
			}
		}
	}
}

// TestTextToTagsWithCONC tests CONC tag generation for long lines
func TestTextToTagsWithCONC(t *testing.T) {
	// Create a line exactly 300 chars (well over default 248)
	longLine := "This is a very long note that exceeds the recommended line length. "
	for len(longLine) < 300 {
		longLine += "More text here. "
	}
	longLine = longLine[:300] // Trim to exactly 300

	t.Run("long line splits into CONC tags", func(t *testing.T) {
		opts := DefaultOptions()
		tags := textToTags(longLine, 1, "NOTE", opts)

		// Should have primary tag + at least one CONC
		if len(tags) < 2 {
			t.Errorf("expected at least 2 tags for 300 char line, got %d", len(tags))
		}

		// First tag should be NOTE at level 1
		if tags[0].Tag != "NOTE" || tags[0].Level != 1 {
			t.Errorf("first tag should be NOTE at level 1, got %s at %d", tags[0].Tag, tags[0].Level)
		}

		// Remaining tags should be CONC at level 2
		for i := 1; i < len(tags); i++ {
			if tags[i].Tag != "CONC" {
				t.Errorf("tag %d should be CONC, got %s", i, tags[i].Tag)
			}
			if tags[i].Level != 2 {
				t.Errorf("tag %d level should be 2, got %d", i, tags[i].Level)
			}
		}

		// Reconstruct and verify content matches
		var reconstructed string
		for _, tag := range tags {
			reconstructed += tag.Value
		}
		if reconstructed != longLine {
			t.Errorf("reconstructed content does not match original")
		}
	})

	t.Run("disabled line wrap produces single tag", func(t *testing.T) {
		opts := &EncodeOptions{DisableLineWrap: true}
		tags := textToTags(longLine, 1, "NOTE", opts)

		if len(tags) != 1 {
			t.Errorf("with DisableLineWrap, expected 1 tag, got %d", len(tags))
		}
		if tags[0].Value != longLine {
			t.Errorf("value should be unchanged when DisableLineWrap is true")
		}
	})

	t.Run("custom max length", func(t *testing.T) {
		opts := &EncodeOptions{MaxLineLength: 50}
		tags := textToTags("This is a test line that exceeds fifty characters by quite a bit", 1, "NOTE", opts)

		// Should split into multiple segments
		if len(tags) < 2 {
			t.Errorf("expected at least 2 tags with MaxLineLength=50, got %d", len(tags))
		}

		// First segment should be <= 50 chars
		if len(tags[0].Value) > 50 {
			t.Errorf("first segment length %d exceeds MaxLineLength 50", len(tags[0].Value))
		}
	})

	t.Run("multiline with long line produces CONT and CONC", func(t *testing.T) {
		// First line is short, second line is long
		shortLine := "Short first line"
		longSecondLine := longLine

		opts := DefaultOptions()
		tags := textToTags(shortLine+"\n"+longSecondLine, 1, "NOTE", opts)

		// Should have: NOTE (short), CONT (first part of long), CONC (rest of long)
		hasNote := false
		hasCont := false
		hasConc := false

		for _, tag := range tags {
			switch tag.Tag {
			case "NOTE":
				hasNote = true
				if tag.Value != shortLine {
					t.Errorf("NOTE value should be %q, got %q", shortLine, tag.Value)
				}
			case "CONT":
				hasCont = true
			case "CONC":
				hasConc = true
			}
		}

		if !hasNote {
			t.Error("missing NOTE tag")
		}
		if !hasCont {
			t.Error("missing CONT tag for newline")
		}
		if !hasConc {
			t.Error("missing CONC tag for long line split")
		}
	})
}

// TestCONCPreservesContent verifies that CONC splitting preserves all content
func TestCONCPreservesContent(t *testing.T) {
	tests := []struct {
		name    string
		content string
		maxLen  int
	}{
		{
			name:    "simple long text",
			content: "This is a very long text that needs to be split. It contains multiple words and should be split at word boundaries when possible. The reconstructed content should match exactly.",
			maxLen:  50,
		},
		{
			name:    "text without spaces",
			content: "NoSpacesInThisTextSoItMustBeSplitAtExactMaxLengthPositionWithoutWordBoundarySupport",
			maxLen:  20,
		},
		{
			name:    "unicode content",
			content: "日本語テスト文字列です。This text contains Japanese characters and should be handled correctly.",
			maxLen:  30,
		},
		{
			name:    "multiline with long lines",
			content: "First line is short\nSecond line is much longer and will need to be split into multiple CONC segments for proper encoding.\nThird line",
			maxLen:  40,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := &EncodeOptions{MaxLineLength: tt.maxLen}
			tags := textToTags(tt.content, 1, "NOTE", opts)

			// Reconstruct content from tags
			var reconstructed string
			for i, tag := range tags {
				if i > 0 && tag.Tag == "CONT" {
					reconstructed += "\n"
				}
				reconstructed += tag.Value
			}

			if reconstructed != tt.content {
				t.Errorf("content mismatch:\ngot:  %q\nwant: %q", reconstructed, tt.content)
			}
		})
	}
}

// TestEncodeOptionsDefaults verifies default options are set correctly
func TestEncodeOptionsDefaults(t *testing.T) {
	opts := DefaultOptions()

	if opts.MaxLineLength != DefaultMaxLineLength {
		t.Errorf("MaxLineLength = %d, want %d", opts.MaxLineLength, DefaultMaxLineLength)
	}

	if opts.DisableLineWrap != false {
		t.Error("DisableLineWrap should default to false")
	}

	if opts.LineEnding != "\n" {
		t.Errorf("LineEnding = %q, want %q", opts.LineEnding, "\n")
	}
}

// TestEffectiveMaxLineLength tests the helper method
func TestEffectiveMaxLineLength(t *testing.T) {
	tests := []struct {
		name     string
		opts     *EncodeOptions
		expected int
	}{
		{
			name:     "nil opts returns default",
			opts:     nil,
			expected: DefaultMaxLineLength,
		},
		{
			name:     "zero MaxLineLength returns default",
			opts:     &EncodeOptions{MaxLineLength: 0},
			expected: DefaultMaxLineLength,
		},
		{
			name:     "negative MaxLineLength returns default",
			opts:     &EncodeOptions{MaxLineLength: -10},
			expected: DefaultMaxLineLength,
		},
		{
			name:     "positive MaxLineLength returns value",
			opts:     &EncodeOptions{MaxLineLength: 100},
			expected: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.opts.effectiveMaxLineLength()
			if result != tt.expected {
				t.Errorf("effectiveMaxLineLength() = %d, want %d", result, tt.expected)
			}
		})
	}
}

// TestFamilySearchIDEncoding tests encoding of the _FSFTID tag (FamilySearch Family Tree ID).
// This is a vendor extension from FamilySearch.org.
// Ref: Issue #80
func TestFamilySearchIDEncoding(t *testing.T) {
	tests := []struct {
		name          string
		indi          *gedcom.Individual
		expectFSFTID  bool
		expectedValue string
	}{
		{
			name: "individual with FamilySearchID",
			indi: &gedcom.Individual{
				XRef:           "@I1@",
				FamilySearchID: "KWCJ-QN7",
			},
			expectFSFTID:  true,
			expectedValue: "KWCJ-QN7",
		},
		{
			// A pointer-shaped id must be written escaped so it is not
			// mistaken for an XRef pointer (issue #346).
			name: "individual with pointer-shaped FamilySearchID is escaped",
			indi: &gedcom.Individual{
				XRef:           "@I9@",
				FamilySearchID: "@I2@",
			},
			expectFSFTID:  true,
			expectedValue: "@@I2@",
		},
		{
			name: "individual without FamilySearchID",
			indi: &gedcom.Individual{
				XRef: "@I2@",
			},
			expectFSFTID: false,
		},
		{
			name: "individual with empty FamilySearchID",
			indi: &gedcom.Individual{
				XRef:           "@I3@",
				FamilySearchID: "",
			},
			expectFSFTID: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := individualToTags(tt.indi, nil)

			// Find _FSFTID tag
			var fsftidTag *gedcom.Tag
			for _, tag := range tags {
				if tag.Tag == "_FSFTID" {
					fsftidTag = tag
					break
				}
			}

			if tt.expectFSFTID {
				if fsftidTag == nil {
					t.Error("expected _FSFTID tag but not found")
					return
				}
				if fsftidTag.Value != tt.expectedValue {
					t.Errorf("_FSFTID value = %q, want %q", fsftidTag.Value, tt.expectedValue)
				}
				if fsftidTag.Level != 1 {
					t.Errorf("_FSFTID level = %d, want 1", fsftidTag.Level)
				}
			} else if fsftidTag != nil {
				t.Errorf("expected no _FSFTID tag but found one with value %q", fsftidTag.Value)
			}
		})
	}
}

// === GEDCOM 7.0 ASSO/PHRASE Encoder Tests ===
// These tests validate encoding of GEDCOM 7.0 association features including
// PHRASE subordinates for human-readable descriptions and SOUR citations.
// Ref: Issues #40, #39

// TestAssociationToTagsWithPhrase tests encoding ASSO with PHRASE subordinate.
func TestAssociationToTagsWithPhrase(t *testing.T) {
	tests := []struct {
		name     string
		assoc    *gedcom.Association
		level    int
		contains []string
	}{
		{
			name: "association with phrase only",
			assoc: &gedcom.Association{
				IndividualXRef: "@I2@",
				Phrase:         "Godparent at baptism",
			},
			level:    1,
			contains: []string{"ASSO", "PHRASE"},
		},
		{
			name: "association with phrase and role",
			assoc: &gedcom.Association{
				IndividualXRef: "@I2@",
				Phrase:         "Godparent at baptism",
				Role:           "GODP",
			},
			level:    1,
			contains: []string{"ASSO", "PHRASE", "ROLE"},
		},
		{
			name: "association with source citations",
			assoc: &gedcom.Association{
				IndividualXRef: "@I2@",
				Role:           "WITN",
				SourceCitations: []*gedcom.SourceCitation{
					{SourceXRef: "@S1@", Page: "Page 123"},
				},
			},
			level:    1,
			contains: []string{"ASSO", "ROLE", "SOUR", "PAGE"},
		},
		{
			name: "association with phrase, source and notes",
			assoc: &gedcom.Association{
				IndividualXRef: "@I3@",
				Phrase:         "Association text",
				Role:           "OTHER",
				InlineNotes:    []string{"Note text"},
				SourceCitations: []*gedcom.SourceCitation{
					{SourceXRef: "@S1@", Page: "1"},
					{SourceXRef: "@S2@", Page: "2"},
				},
			},
			level:    1,
			contains: []string{"ASSO", "PHRASE", "ROLE", "NOTE", "SOUR", "PAGE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := associationToTags(tt.assoc, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("associationToTags() missing expected tag %q", expected)
				}
			}

			// Verify ASSO tag has correct level and value
			if len(tags) > 0 {
				if tags[0].Tag != "ASSO" {
					t.Errorf("First tag = %s, want ASSO", tags[0].Tag)
				}
				if tags[0].Level != tt.level {
					t.Errorf("ASSO level = %d, want %d", tags[0].Level, tt.level)
				}
				if tags[0].Value != tt.assoc.IndividualXRef {
					t.Errorf("ASSO value = %s, want %s", tags[0].Value, tt.assoc.IndividualXRef)
				}
			}

			// Verify PHRASE tag value if present
			if tt.assoc.Phrase != "" {
				var phraseTag *gedcom.Tag
				for _, tag := range tags {
					if tag.Tag == "PHRASE" {
						phraseTag = tag
						break
					}
				}
				if phraseTag == nil {
					t.Error("expected PHRASE tag but not found")
				} else if phraseTag.Value != tt.assoc.Phrase {
					t.Errorf("PHRASE value = %q, want %q", phraseTag.Value, tt.assoc.Phrase)
				}
			}
		})
	}
}

// TestAssociationToTagsSourceCitationCount tests correct encoding of multiple source citations.
func TestAssociationToTagsSourceCitationCount(t *testing.T) {
	assoc := &gedcom.Association{
		IndividualXRef: "@I2@",
		Role:           "GODP",
		SourceCitations: []*gedcom.SourceCitation{
			{SourceXRef: "@S1@", Page: "1"},
			{SourceXRef: "@S2@", Page: "2"},
			{SourceXRef: "@S3@", Page: "3"},
		},
	}

	tags := associationToTags(assoc, 1, nil)

	// Count SOUR tags
	sourCount := 0
	for _, tag := range tags {
		if tag.Tag == "SOUR" {
			sourCount++
		}
	}

	if sourCount != 3 {
		t.Errorf("Expected 3 SOUR tags, got %d", sourCount)
	}
}

// === GEDCOM 7.0 NAME TRAN (Transliteration) Encoder Tests ===
// These tests validate encoding of GEDCOM 7.0 name transliteration features.
// Ref: Issue #39

// TestNameToTagsWithTransliterations tests encoding NAME with TRAN subordinates.
func TestNameToTagsWithTransliterations(t *testing.T) {
	tests := []struct {
		name     string
		pname    *gedcom.PersonalName
		level    int
		contains []string
	}{
		{
			name: "name with single transliteration",
			pname: &gedcom.PersonalName{
				Full:    "John /Doe/",
				Given:   "John",
				Surname: "Doe",
				Transliterations: []*gedcom.Transliteration{
					{
						Value:    "John /Doe/",
						Language: "en-GB",
					},
				},
			},
			level:    1,
			contains: []string{"NAME", "GIVN", "SURN", "TRAN", "LANG"},
		},
		{
			name: "name with multiple transliterations",
			pname: &gedcom.PersonalName{
				Full:    "John /Doe/",
				Given:   "John",
				Surname: "Doe",
				Transliterations: []*gedcom.Transliteration{
					{
						Value:    "John /Doe/",
						Language: "en-GB",
					},
					{
						Value:    "John /Doe/",
						Language: "en-CA",
					},
				},
			},
			level:    1,
			contains: []string{"NAME", "GIVN", "SURN", "TRAN", "LANG"},
		},
		{
			name: "name with transliteration and all components",
			pname: &gedcom.PersonalName{
				Full:          "Lt. Cmndr. Joseph /Allen/ jr.",
				Given:         "Joseph",
				Surname:       "Allen",
				Prefix:        "Lt. Cmndr.",
				Suffix:        "jr.",
				SurnamePrefix: "de",
				Transliterations: []*gedcom.Transliteration{
					{
						Value:         "npfx John /spfx Doe/ nsfx",
						Language:      "en-GB",
						Prefix:        "npfx",
						Given:         "John",
						Surname:       "Doe",
						Suffix:        "nsfx",
						SurnamePrefix: "spfx",
						Nickname:      "Johnny",
					},
				},
			},
			level:    1,
			contains: []string{"NAME", "GIVN", "SURN", "NPFX", "NSFX", "SPFX", "TRAN", "LANG"},
		},
	}

	// TRAN is written only for 7.0 output (issue #692).
	opts := (&EncodeOptions{TargetVersion: gedcom.Version70}).forOutput(nil)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := nameToTags(tt.pname, tt.level, opts)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("nameToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

// TestTransliterationToTags tests encoding of individual transliteration records.
func TestTransliterationToTags(t *testing.T) {
	tests := []struct {
		name     string
		tran     *gedcom.Transliteration
		level    int
		contains []string
	}{
		{
			name: "minimal transliteration",
			tran: &gedcom.Transliteration{
				Value: "John /Doe/",
			},
			level:    2,
			contains: []string{"TRAN"},
		},
		{
			name: "transliteration with language",
			tran: &gedcom.Transliteration{
				Value:    "John /Doe/",
				Language: "en-GB",
			},
			level:    2,
			contains: []string{"TRAN", "LANG"},
		},
		{
			name: "transliteration with all components",
			tran: &gedcom.Transliteration{
				Value:         "npfx John /spfx Doe/ nsfx",
				Language:      "en-GB",
				Prefix:        "npfx",
				Given:         "John",
				Surname:       "Doe",
				Suffix:        "nsfx",
				SurnamePrefix: "spfx",
				Nickname:      "Johnny",
			},
			level:    2,
			contains: []string{"TRAN", "LANG", "NPFX", "GIVN", "SURN", "NSFX", "SPFX", "NICK"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := transliterationToTags(tt.tran, tt.level, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("transliterationToTags() missing expected tag %q", expected)
				}
			}

			// Verify TRAN tag has correct level and value
			if len(tags) > 0 {
				if tags[0].Tag != "TRAN" {
					t.Errorf("First tag = %s, want TRAN", tags[0].Tag)
				}
				if tags[0].Level != tt.level {
					t.Errorf("TRAN level = %d, want %d", tags[0].Level, tt.level)
				}
				if tags[0].Value != tt.tran.Value {
					t.Errorf("TRAN value = %q, want %q", tags[0].Value, tt.tran.Value)
				}
			}
		})
	}
}

// TestTransliterationToTagsSubordinateLevels tests that subordinate tags have correct levels.
func TestTransliterationToTagsSubordinateLevels(t *testing.T) {
	tran := &gedcom.Transliteration{
		Value:    "John /Doe/",
		Language: "en-GB",
		Given:    "John",
		Surname:  "Doe",
	}

	tags := transliterationToTags(tran, 2, nil)

	// TRAN should be at level 2
	if tags[0].Level != 2 {
		t.Errorf("TRAN level = %d, want 2", tags[0].Level)
	}

	// All subordinates should be at level 3
	for _, tag := range tags[1:] {
		if tag.Level != 3 {
			t.Errorf("%s level = %d, want 3", tag.Tag, tag.Level)
		}
	}
}

// TestNameToTagsTransliterationCount tests correct encoding of multiple transliterations.
func TestNameToTagsTransliterationCount(t *testing.T) {
	pname := &gedcom.PersonalName{
		Full:    "John /Doe/",
		Given:   "John",
		Surname: "Doe",
		Transliterations: []*gedcom.Transliteration{
			{Value: "John /Doe/", Language: "en-GB"},
			{Value: "John /Doe/", Language: "en-CA"},
			{Value: "John /Doe/", Language: "en-AU"},
		},
	}

	// TRAN is written only for 7.0 output (issue #692).
	tags := nameToTags(pname, 1, (&EncodeOptions{TargetVersion: gedcom.Version70}).forOutput(nil))

	// Count TRAN tags
	tranCount := 0
	for _, tag := range tags {
		if tag.Tag == "TRAN" {
			tranCount++
		}
	}

	if tranCount != 3 {
		t.Errorf("Expected 3 TRAN tags, got %d", tranCount)
	}
}

// TestRoundTripAssociationWithPhrase tests decode -> encode consistency for ASSO with PHRASE.
func TestRoundTripAssociationWithPhrase(t *testing.T) {
	original := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 ASSO @I2@
2 PHRASE Godparent at baptism
2 ROLE GODP
2 SOUR @S1@
3 PAGE Page 123
0 @I2@ INDI
1 NAME Jane /Smith/
0 @S1@ SOUR
1 TITL Baptism Registry
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(original))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Re-encode the document
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	// Re-decode the encoded document
	doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("Re-decode failed: %v", err)
	}

	// Verify the association is preserved
	indi := doc2.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found after round-trip")
	}

	if len(indi.Associations) != 1 {
		t.Fatalf("len(Associations) = %d, want 1", len(indi.Associations))
	}

	assoc := indi.Associations[0]
	if assoc.IndividualXRef != "@I2@" {
		t.Errorf("IndividualXRef = %s, want @I2@", assoc.IndividualXRef)
	}
	if assoc.Phrase != "Godparent at baptism" {
		t.Errorf("Phrase = %s, want 'Godparent at baptism'", assoc.Phrase)
	}
	if assoc.Role != "GODP" {
		t.Errorf("Role = %s, want GODP", assoc.Role)
	}
	if len(assoc.SourceCitations) != 1 {
		t.Fatalf("len(SourceCitations) = %d, want 1", len(assoc.SourceCitations))
	}
}

// TestRoundTripNameWithTransliteration tests decode -> encode consistency for NAME with TRAN.
func TestRoundTripNameWithTransliteration(t *testing.T) {
	original := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
2 GIVN John
2 SURN Doe
2 TRAN John /Doe/
3 LANG en-GB
3 GIVN John
3 SURN Doe
2 TRAN John /Doe/
3 LANG en-CA
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(original))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Re-encode the document
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	// Re-decode the encoded document
	doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("Re-decode failed: %v", err)
	}

	// Verify the transliterations are preserved
	indi := doc2.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("Individual @I1@ not found after round-trip")
	}

	if len(indi.Names) != 1 {
		t.Fatalf("len(Names) = %d, want 1", len(indi.Names))
	}

	name := indi.Names[0]
	if len(name.Transliterations) != 2 {
		t.Fatalf("len(Transliterations) = %d, want 2", len(name.Transliterations))
	}

	// Verify first transliteration
	tran1 := name.Transliterations[0]
	if tran1.Language != "en-GB" {
		t.Errorf("Transliteration[0].Language = %s, want 'en-GB'", tran1.Language)
	}
	if tran1.Given != "John" {
		t.Errorf("Transliteration[0].Given = %s, want 'John'", tran1.Given)
	}
	if tran1.Surname != "Doe" {
		t.Errorf("Transliteration[0].Surname = %s, want 'Doe'", tran1.Surname)
	}

	// Verify second transliteration
	tran2 := name.Transliterations[1]
	if tran2.Language != "en-CA" {
		t.Errorf("Transliteration[1].Language = %s, want 'en-CA'", tran2.Language)
	}
}

func TestSharedNoteToTags(t *testing.T) {
	tests := []struct {
		name     string
		note     *gedcom.SharedNote
		contains []string
	}{
		{
			name: "minimal shared note",
			note: &gedcom.SharedNote{
				XRef: "@SN1@",
				Text: "Simple note text",
			},
			contains: []string{}, // No subordinate tags for minimal note
		},
		{
			name: "shared note with MIME and LANG",
			note: &gedcom.SharedNote{
				XRef:     "@SN2@",
				Text:     "Formatted note content",
				MIME:     "text/html",
				Language: "en",
			},
			contains: []string{"MIME", "LANG"},
		},
		{
			name: "shared note with translations",
			note: &gedcom.SharedNote{
				XRef:     "@SN3@",
				Text:     "English text",
				Language: "en",
				Translations: []*gedcom.SharedNoteTranslation{
					{Value: "Texto en español", Language: "es", MIME: "text/plain"},
					{Value: "Deutscher Text", Language: "de"},
				},
			},
			contains: []string{"LANG", "TRAN"},
		},
		{
			name: "shared note with source citations",
			note: &gedcom.SharedNote{
				XRef: "@SN4@",
				Text: "Note with sources",
				SourceCitations: []*gedcom.SourceCitation{
					{SourceXRef: "@S1@", Page: "p. 100"},
				},
			},
			contains: []string{"SOUR", "PAGE"},
		},
		{
			name: "shared note with external IDs",
			note: &gedcom.SharedNote{
				XRef: "@SN5@",
				Text: "Note with external ID",
				ExternalIDs: []*gedcom.ExternalID{
					{Value: "12345", Type: "http://www.familysearch.org/ark"},
				},
			},
			contains: []string{"EXID", "TYPE"},
		},
		{
			name: "shared note with change date",
			note: &gedcom.SharedNote{
				XRef: "@SN6@",
				Text: "Updated note",
				ChangeDate: &gedcom.ChangeDate{
					Date: "1 JAN 2024",
					Time: "12:00:00",
				},
			},
			contains: []string{"CHAN", "DATE", "TIME"},
		},
		{
			name: "fully populated shared note",
			note: &gedcom.SharedNote{
				XRef:     "@SN7@",
				Text:     "Comprehensive note content",
				MIME:     "text/html",
				Language: "en",
				Translations: []*gedcom.SharedNoteTranslation{
					{Value: "Spanish translation", Language: "es", MIME: "text/plain"},
				},
				SourceCitations: []*gedcom.SourceCitation{
					{SourceXRef: "@S1@"},
				},
				ExternalIDs: []*gedcom.ExternalID{
					{Value: "ABC123", Type: "http://example.org/id"},
				},
				ChangeDate: &gedcom.ChangeDate{Date: "15 MAR 2024"},
			},
			contains: []string{"MIME", "LANG", "TRAN", "SOUR", "EXID", "TYPE", "CHAN", "DATE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := sharedNoteToTags(tt.note, nil)
			tagMap := tagNamesToMap(tags)

			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("sharedNoteToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestSharedNoteTranslationToTags(t *testing.T) {
	tests := []struct {
		name     string
		tran     *gedcom.SharedNoteTranslation
		level    int
		contains []string
		// wantExact, when set, asserts the full emitted tag sequence
		// (level/tag/value) rather than mere tag presence.
		wantExact []gedcom.Tag
	}{
		{
			name:     "minimal translation",
			tran:     &gedcom.SharedNoteTranslation{Value: "Translated text"},
			level:    1,
			contains: []string{"TRAN"},
		},
		{
			name: "translation with MIME and LANG",
			tran: &gedcom.SharedNoteTranslation{
				Value:    "Translated text",
				MIME:     "text/plain",
				Language: "fr",
			},
			level:    1,
			contains: []string{"TRAN", "MIME", "LANG"},
		},
		{
			name: "multi-line translation folds into CONT",
			tran: &gedcom.SharedNoteTranslation{
				Value:    "Line one.\nLine two.",
				Language: "es",
			},
			level: 1,
			// The second line must land in a CONT tag with its exact value,
			// after the TRAN line and before LANG — not be dropped or merged.
			wantExact: []gedcom.Tag{
				{Level: 1, Tag: "TRAN", Value: "Line one."},
				{Level: 2, Tag: "CONT", Value: "Line two."},
				{Level: 2, Tag: "LANG", Value: "es"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := sharedNoteTranslationToTags(tt.tran, tt.level, nil)

			if tt.wantExact != nil {
				if len(tags) != len(tt.wantExact) {
					t.Fatalf("sharedNoteTranslationToTags() emitted %d tags, want %d: %+v", len(tags), len(tt.wantExact), tags)
				}
				for i, want := range tt.wantExact {
					if tags[i].Level != want.Level || tags[i].Tag != want.Tag || tags[i].Value != want.Value {
						t.Errorf("tag[%d] = {%d %s %q}, want {%d %s %q}", i, tags[i].Level, tags[i].Tag, tags[i].Value, want.Level, want.Tag, want.Value)
					}
				}
				return
			}

			tagMap := tagNamesToMap(tags)
			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("sharedNoteTranslationToTags() missing expected tag %q", expected)
				}
			}

			// Verify level is correct for TRAN tag
			if len(tags) > 0 && tags[0].Level != tt.level {
				t.Errorf("sharedNoteTranslationToTags() TRAN tag level = %d, want %d", tags[0].Level, tt.level)
			}
		})
	}
}

func TestExternalIDsToTags(t *testing.T) {
	tests := []struct {
		name     string
		exids    []*gedcom.ExternalID
		level    int
		contains []string
		count    int
	}{
		{
			name:     "empty external IDs",
			exids:    []*gedcom.ExternalID{},
			level:    1,
			contains: []string{},
			count:    0,
		},
		{
			name: "single external ID without type",
			exids: []*gedcom.ExternalID{
				{Value: "12345"},
			},
			level:    1,
			contains: []string{"EXID"},
			count:    1,
		},
		{
			name: "single external ID with type",
			exids: []*gedcom.ExternalID{
				{Value: "12345", Type: "http://familysearch.org/ark"},
			},
			level:    1,
			contains: []string{"EXID", "TYPE"},
			count:    2,
		},
		{
			name: "multiple external IDs",
			exids: []*gedcom.ExternalID{
				{Value: "ABC", Type: "http://type1.org"},
				{Value: "DEF"},
				{Value: "GHI", Type: "http://type2.org"},
			},
			level:    1,
			contains: []string{"EXID", "TYPE"},
			count:    5, // 3 EXID + 2 TYPE
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := externalIDsToTags(tt.exids, nil, tt.level, nil)

			if len(tags) != tt.count {
				t.Errorf("externalIDsToTags() returned %d tags, want %d", len(tags), tt.count)
			}

			tagMap := tagNamesToMap(tags)
			for _, expected := range tt.contains {
				if !tagMap[expected] {
					t.Errorf("externalIDsToTags() missing expected tag %q", expected)
				}
			}
		})
	}
}

func TestEntityToTags_SharedNote(t *testing.T) {
	record := &gedcom.Record{
		XRef: "@SN1@",
		Type: gedcom.RecordTypeSharedNote,
		Entity: &gedcom.SharedNote{
			XRef:     "@SN1@",
			Text:     "Test shared note",
			MIME:     "text/plain",
			Language: "en",
		},
	}

	tags := entityToTags(record, nil)
	if tags == nil {
		t.Fatal("entityToTags() returned nil for SharedNote")
	}

	tagMap := tagNamesToMap(tags)
	if !tagMap["MIME"] {
		t.Error("entityToTags() missing MIME tag")
	}
	if !tagMap["LANG"] {
		t.Error("entityToTags() missing LANG tag")
	}
}

// TestEncodeSharedNoteEntityMultiLine verifies that a hand-built (entity-only,
// no raw Tags) multi-line SharedNote is encoded as a level-0 value plus CONT
// continuation lines and survives a full entity round-trip (issue #330).
func TestEncodeSharedNoteEntityMultiLine(t *testing.T) {
	doc := &gedcom.Document{
		Header: &gedcom.Header{
			Version:  gedcom.Version70,
			Encoding: gedcom.EncodingUTF8,
		},
		Records: []*gedcom.Record{
			{
				XRef: "@SN1@",
				Type: gedcom.RecordTypeSharedNote,
				Entity: &gedcom.SharedNote{
					XRef: "@SN1@",
					Text: "a\nb\nc",
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	output := buf.String()
	for _, want := range []string{"0 @SN1@ SNOTE a", "1 CONT b", "1 CONT c"} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q:\n%s", want, output)
		}
	}

	// Full entity round-trip: no decode of a source file, so the entity path is
	// the only thing under test.
	redoc, err := decoder.Decode(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-decode error = %v", err)
	}
	if sn := redoc.GetSharedNote("@SN1@"); sn == nil {
		t.Fatal("GetSharedNote(@SN1@) returned nil after round-trip")
	} else if want := "a\nb\nc"; sn.Text != want {
		t.Errorf("round-trip SharedNote.Text = %q, want %q", sn.Text, want)
	}
}

// TestEncodeNoteEntityMultiLine verifies that a hand-built (entity-only, no raw
// Tags) Note encodes its first line as the level-0 value and its Continuation as
// CONT lines, surviving a full entity round-trip (issue #334, NOTE parity with #330).
func TestEncodeNoteEntityMultiLine(t *testing.T) {
	doc := &gedcom.Document{
		Header: &gedcom.Header{
			Version:  gedcom.Version70,
			Encoding: gedcom.EncodingUTF8,
		},
		Records: []*gedcom.Record{
			{
				XRef: "@N1@",
				Type: gedcom.RecordTypeNote,
				Entity: &gedcom.Note{
					XRef: "@N1@",
					Text: "a\nb\nc",
				},
			},
			{
				XRef: "@N2@",
				Type: gedcom.RecordTypeNote,
				Entity: &gedcom.Note{
					XRef: "@N2@",
					Text: "solo",
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	output := buf.String()
	for _, want := range []string{"0 @N1@ NOTE a", "1 CONT b", "1 CONT c", "0 @N2@ NOTE solo"} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q:\n%s", want, output)
		}
	}

	// Full entity round-trip: no decode of a source file, so the entity encode
	// path (entityRecordText alone, since v3 removed Note.Continuation) is the
	// only thing under test.
	redoc, err := decoder.Decode(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-decode error = %v", err)
	}
	if n := redoc.GetNote("@N1@"); n == nil {
		t.Fatal("GetNote(@N1@) returned nil after round-trip")
	} else if want := "a\nb\nc"; n.Text != want {
		t.Errorf("round-trip Note.Text = %q, want %q", n.Text, want)
	}
	if n := redoc.GetNote("@N2@"); n == nil {
		t.Fatal("GetNote(@N2@) returned nil after round-trip")
	} else if n.Text != "solo" {
		t.Errorf("round-trip single-line Note.Text = %q, want %q", n.Text, "solo")
	}
}

// TestEncodeNoteEntityTextNewlineNoInjection verifies that embedded newlines in a
// hand-built Note.Text are folded into CONT lines rather than written verbatim
// onto the level-0 line — where they would forge additional GEDCOM records
// (issue #334 panel review; parity with the SNOTE textToTags split).
func TestEncodeNoteEntityTextNewlineNoInjection(t *testing.T) {
	doc := &gedcom.Document{
		Header: &gedcom.Header{Version: gedcom.Version70, Encoding: gedcom.EncodingUTF8},
		Records: []*gedcom.Record{
			{
				XRef: "@N1@",
				Type: gedcom.RecordTypeNote,
				Entity: &gedcom.Note{
					XRef: "@N1@",
					// A malicious/naive multi-line value that, written verbatim, would
					// inject a fabricated INDI record.
					Text: "innocent\n0 @EVIL@ INDI\n1 NAME Injected",
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	output := buf.String()

	// The level-0 line carries only the first segment; the rest are CONT values.
	if !strings.Contains(output, "0 @N1@ NOTE innocent") {
		t.Errorf("level-0 value not isolated to first line:\n%s", output)
	}
	if !strings.Contains(output, "1 CONT 0 @EVIL@ INDI") {
		t.Errorf("injected line was not folded into a CONT value:\n%s", output)
	}

	// The forged record must not materialize on re-decode.
	redoc, err := decoder.Decode(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-decode error = %v", err)
	}
	if indi := redoc.GetIndividual("@EVIL@"); indi != nil {
		t.Fatalf("injection succeeded: fabricated INDI @EVIL@ decoded from note text")
	}
	if n := redoc.GetNote("@N1@"); n == nil {
		t.Fatal("GetNote(@N1@) returned nil after round-trip")
	} else if want := "innocent\n0 @EVIL@ INDI\n1 NAME Injected"; n.Text != want {
		t.Errorf("round-trip Note.Text = %q, want %q", n.Text, want)
	}
}

// TestRoundTripSharedNoteEmptyValueCONC guards against double-emission when a
// decoded SNOTE has an empty level-0 value followed by a continuation (the entity
// carries raw Tags, so writeRecord must NOT re-derive the value from Text). A
// leading CONC folds into Text with no separating newline, so a naive value
// derivation would reconstruct it and emit it twice (issue #330 panel review).
func TestRoundTripSharedNoteEmptyValueCONC(t *testing.T) {
	original := "0 HEAD\n1 GEDC\n2 VERS 7.0\n0 @SN1@ SNOTE\n1 CONC something\n0 TRLR\n"

	doc, err := decoder.Decode(strings.NewReader(original))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	output := buf.String()

	// "something" must appear exactly once — on the CONC line, not also folded
	// onto the level-0 SNOTE line.
	if got := strings.Count(output, "something"); got != 1 {
		t.Errorf("'something' appears %d times, want 1 (double-emission):\n%s", got, output)
	}
	if strings.Contains(output, "SNOTE something") {
		t.Errorf("level-0 value was wrongly derived from Text:\n%s", output)
	}
}

func TestRoundTripSharedNote(t *testing.T) {
	original := `0 HEAD
1 GEDC
2 VERS 7.0
1 CHAR UTF-8
0 @SN1@ SNOTE This is a shared note with formatting
1 MIME text/html
1 LANG en
1 TRAN Esta es una nota compartida
2 MIME text/plain
2 LANG es
1 TRAN Ceci est une note partagée
2 LANG fr
1 SOUR @S1@
2 PAGE p. 42
1 EXID FamilySearch-12345
2 TYPE http://www.familysearch.org/ark
1 CHAN
2 DATE 15 JAN 2024
3 TIME 10:30:00
0 @S1@ SOUR
1 TITL Test Source
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(original))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Re-encode the document
	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	// Re-decode the encoded document
	doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("Re-decode failed: %v", err)
	}

	// Verify the SharedNote is preserved
	snote := doc2.GetSharedNote("@SN1@")
	if snote == nil {
		t.Fatal("SharedNote @SN1@ not found after round-trip")
	}

	if snote.Text != "This is a shared note with formatting" {
		t.Errorf("Text = %q, want 'This is a shared note with formatting'", snote.Text)
	}

	if snote.MIME != "text/html" {
		t.Errorf("MIME = %q, want 'text/html'", snote.MIME)
	}

	if snote.Language != "en" {
		t.Errorf("Language = %q, want 'en'", snote.Language)
	}

	if len(snote.Translations) != 2 {
		t.Fatalf("len(Translations) = %d, want 2", len(snote.Translations))
	}

	// Verify first translation (Spanish)
	tran1 := snote.Translations[0]
	if tran1.Value != "Esta es una nota compartida" {
		t.Errorf("Translation[0].Value = %q, want 'Esta es una nota compartida'", tran1.Value)
	}
	if tran1.MIME != "text/plain" {
		t.Errorf("Translation[0].MIME = %q, want 'text/plain'", tran1.MIME)
	}
	if tran1.Language != "es" {
		t.Errorf("Translation[0].Language = %q, want 'es'", tran1.Language)
	}

	// Verify second translation (French)
	tran2 := snote.Translations[1]
	if tran2.Language != "fr" {
		t.Errorf("Translation[1].Language = %q, want 'fr'", tran2.Language)
	}

	// Verify source citations
	if len(snote.SourceCitations) != 1 {
		t.Fatalf("len(SourceCitations) = %d, want 1", len(snote.SourceCitations))
	}
	if snote.SourceCitations[0].SourceXRef != "@S1@" {
		t.Errorf("SourceCitations[0].SourceXRef = %q, want '@S1@'", snote.SourceCitations[0].SourceXRef)
	}
	if snote.SourceCitations[0].Page != "p. 42" {
		t.Errorf("SourceCitations[0].Page = %q, want 'p. 42'", snote.SourceCitations[0].Page)
	}

	// Verify external IDs
	if len(snote.ExternalIDs) != 1 {
		t.Fatalf("len(ExternalIDs) = %d, want 1", len(snote.ExternalIDs))
	}
	if snote.ExternalIDs[0].Value != "FamilySearch-12345" {
		t.Errorf("ExternalIDs[0].Value = %q, want 'FamilySearch-12345'", snote.ExternalIDs[0].Value)
	}
	if snote.ExternalIDs[0].Type != "http://www.familysearch.org/ark" {
		t.Errorf("ExternalIDs[0].Type = %q, want 'http://www.familysearch.org/ark'", snote.ExternalIDs[0].Type)
	}

	// Verify change date
	if snote.ChangeDate == nil {
		t.Fatal("ChangeDate is nil")
	}
	if snote.ChangeDate.Date != "15 JAN 2024" {
		t.Errorf("ChangeDate.Date = %q, want '15 JAN 2024'", snote.ChangeDate.Date)
	}
	if snote.ChangeDate.Time != "10:30:00" {
		t.Errorf("ChangeDate.Time = %q, want '10:30:00'", snote.ChangeDate.Time)
	}
}

// TestSharedNoteEdgeCases tests encoder edge cases for SharedNote.
func TestSharedNoteEncoderEdgeCases(t *testing.T) {
	t.Run("encode empty SNOTE text", func(t *testing.T) {
		doc := &gedcom.Document{
			Header: &gedcom.Header{
				Version:  gedcom.Version70,
				Encoding: gedcom.EncodingUTF8,
			},
			Records: []*gedcom.Record{
				{
					XRef: "@SN1@",
					Type: gedcom.RecordTypeSharedNote,
					Entity: &gedcom.SharedNote{
						XRef:     "@SN1@",
						Text:     "", // Empty text
						Language: "en",
					},
				},
			},
		}

		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		// Re-decode to verify
		doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Re-decode failed: %v", err)
		}

		sn := doc2.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("SharedNote @SN1@ not found after round-trip")
		}
		if sn.Text != "" {
			t.Errorf("Text = %q, want empty string", sn.Text)
		}
		if sn.Language != "en" {
			t.Errorf("Language = %q, want 'en'", sn.Language)
		}
	})

	t.Run("encode SNOTE with text/html MIME", func(t *testing.T) {
		doc := &gedcom.Document{
			Header: &gedcom.Header{
				Version:  gedcom.Version70,
				Encoding: gedcom.EncodingUTF8,
			},
			Records: []*gedcom.Record{
				{
					XRef: "@SN1@",
					Type: gedcom.RecordTypeSharedNote,
					Entity: &gedcom.SharedNote{
						XRef:     "@SN1@",
						Text:     "<p>HTML content</p>",
						MIME:     "text/html",
						Language: "en",
					},
				},
			},
		}

		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		encoded := buf.String()
		if !strings.Contains(encoded, "MIME text/html") {
			t.Errorf("Encoded output missing 'MIME text/html': %s", encoded)
		}

		// Re-decode to verify
		doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Re-decode failed: %v", err)
		}

		sn := doc2.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("SharedNote @SN1@ not found after round-trip")
		}
		if sn.MIME != "text/html" {
			t.Errorf("MIME = %q, want 'text/html'", sn.MIME)
		}
	})

	t.Run("encode multiple translations", func(t *testing.T) {
		doc := &gedcom.Document{
			Header: &gedcom.Header{
				Version:  gedcom.Version70,
				Encoding: gedcom.EncodingUTF8,
			},
			Records: []*gedcom.Record{
				{
					XRef: "@SN1@",
					Type: gedcom.RecordTypeSharedNote,
					Entity: &gedcom.SharedNote{
						XRef:     "@SN1@",
						Text:     "Hello World",
						Language: "en",
						Translations: []*gedcom.SharedNoteTranslation{
							{Value: "Hola Mundo", Language: "es"},
							{Value: "Bonjour le Monde", Language: "fr", MIME: "text/plain"},
							{Value: "Hallo Welt", Language: "de"},
						},
					},
				},
			},
		}

		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		// Re-decode to verify
		doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Re-decode failed: %v", err)
		}

		sn := doc2.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("SharedNote @SN1@ not found after round-trip")
		}
		if len(sn.Translations) != 3 {
			t.Fatalf("len(Translations) = %d, want 3", len(sn.Translations))
		}

		// Verify Spanish
		if sn.Translations[0].Value != "Hola Mundo" {
			t.Errorf("Translation[0].Value = %q, want 'Hola Mundo'", sn.Translations[0].Value)
		}
		// Verify French with MIME
		if sn.Translations[1].Value != "Bonjour le Monde" {
			t.Errorf("Translation[1].Value = %q, want 'Bonjour le Monde'", sn.Translations[1].Value)
		}
		if sn.Translations[1].MIME != "text/plain" {
			t.Errorf("Translation[1].MIME = %q, want 'text/plain'", sn.Translations[1].MIME)
		}
		// Verify German
		if sn.Translations[2].Value != "Hallo Welt" {
			t.Errorf("Translation[2].Value = %q, want 'Hallo Welt'", sn.Translations[2].Value)
		}
	})

	t.Run("encode multiple external IDs", func(t *testing.T) {
		doc := &gedcom.Document{
			Header: &gedcom.Header{
				Version:  gedcom.Version70,
				Encoding: gedcom.EncodingUTF8,
			},
			Records: []*gedcom.Record{
				{
					XRef: "@SN1@",
					Type: gedcom.RecordTypeSharedNote,
					Entity: &gedcom.SharedNote{
						XRef: "@SN1@",
						Text: "Note with multiple IDs",
						ExternalIDs: []*gedcom.ExternalID{
							{Value: "FS-123", Type: "http://familysearch.org/ark"},
							{Value: "ANC-456", Type: "http://ancestry.com/id"},
						},
					},
				},
			},
		}

		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		// Re-decode to verify
		doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Re-decode failed: %v", err)
		}

		sn := doc2.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("SharedNote @SN1@ not found after round-trip")
		}
		if len(sn.ExternalIDs) != 2 {
			t.Fatalf("len(ExternalIDs) = %d, want 2", len(sn.ExternalIDs))
		}
		if sn.ExternalIDs[0].Value != "FS-123" {
			t.Errorf("ExternalIDs[0].Value = %q, want 'FS-123'", sn.ExternalIDs[0].Value)
		}
		if sn.ExternalIDs[1].Value != "ANC-456" {
			t.Errorf("ExternalIDs[1].Value = %q, want 'ANC-456'", sn.ExternalIDs[1].Value)
		}
	})

	// Round-trips a multi-line translation: decode → encode → decode. Guards
	// against both the decode-side truncation and the encode-side forged newline
	// on the TRAN line (issue #339).
	t.Run("round-trip multi-line translation", func(t *testing.T) {
		input := `0 HEAD
1 GEDC
2 VERS 7.0
0 @SN1@ SNOTE Primary.
1 TRAN Translation line one.
2 CONT Translation line two.
2 LANG es
0 TRLR
`
		doc, err := decoder.Decode(strings.NewReader(input))
		if err != nil {
			t.Fatalf("initial decode failed: %v", err)
		}

		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode failed: %v", err)
		}
		encoded := buf.String()

		// The translation must split across a CONT line, not carry an embedded
		// newline on the TRAN line (which would forge extra GEDCOM records).
		if !strings.Contains(encoded, "2 CONT Translation line two.") {
			t.Errorf("encoded output missing folded CONT line:\n%s", encoded)
		}

		doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Re-decode failed: %v", err)
		}
		sn := doc2.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("SharedNote @SN1@ not found after round-trip")
		}
		if len(sn.Translations) != 1 {
			t.Fatalf("len(Translations) = %d, want 1", len(sn.Translations))
		}
		tran := sn.Translations[0]
		if want := "Translation line one.\nTranslation line two."; tran.Value != want {
			t.Errorf("round-trip Translation.Value = %q, want %q", tran.Value, want)
		}
		if tran.Language != "es" {
			t.Errorf("round-trip Translation.Language = %q, want 'es'", tran.Language)
		}
	})

	t.Run("encode multiple source citations", func(t *testing.T) {
		doc := &gedcom.Document{
			Header: &gedcom.Header{
				Version:  gedcom.Version70,
				Encoding: gedcom.EncodingUTF8,
			},
			Records: []*gedcom.Record{
				{
					XRef: "@SN1@",
					Type: gedcom.RecordTypeSharedNote,
					Entity: &gedcom.SharedNote{
						XRef: "@SN1@",
						Text: "Note with multiple sources",
						SourceCitations: []*gedcom.SourceCitation{
							{SourceXRef: "@S1@", Page: "p. 10"},
							{SourceXRef: "@S2@", Page: "p. 20"},
						},
					},
				},
				{
					XRef: "@S1@",
					Type: gedcom.RecordTypeSource,
					Entity: &gedcom.Source{
						XRef:  "@S1@",
						Title: "First Source",
					},
				},
				{
					XRef: "@S2@",
					Type: gedcom.RecordTypeSource,
					Entity: &gedcom.Source{
						XRef:  "@S2@",
						Title: "Second Source",
					},
				},
			},
		}

		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		// Re-decode to verify
		doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Re-decode failed: %v", err)
		}

		sn := doc2.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("SharedNote @SN1@ not found after round-trip")
		}
		if len(sn.SourceCitations) != 2 {
			t.Fatalf("len(SourceCitations) = %d, want 2", len(sn.SourceCitations))
		}
		if sn.SourceCitations[0].SourceXRef != "@S1@" {
			t.Errorf("SourceCitations[0].SourceXRef = %q, want '@S1@'", sn.SourceCitations[0].SourceXRef)
		}
		if sn.SourceCitations[1].SourceXRef != "@S2@" {
			t.Errorf("SourceCitations[1].SourceXRef = %q, want '@S2@'", sn.SourceCitations[1].SourceXRef)
		}
	})

	t.Run("encode BCP 47 language tags", func(t *testing.T) {
		doc := &gedcom.Document{
			Header: &gedcom.Header{
				Version:  gedcom.Version70,
				Encoding: gedcom.EncodingUTF8,
			},
			Records: []*gedcom.Record{
				{
					XRef: "@SN1@",
					Type: gedcom.RecordTypeSharedNote,
					Entity: &gedcom.SharedNote{
						XRef:     "@SN1@",
						Text:     "Chinese simplified text",
						Language: "zh-Hans",
					},
				},
			},
		}

		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		encoded := buf.String()
		if !strings.Contains(encoded, "LANG zh-Hans") {
			t.Errorf("Encoded output missing 'LANG zh-Hans': %s", encoded)
		}

		// Re-decode to verify
		doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Re-decode failed: %v", err)
		}

		sn := doc2.GetSharedNote("@SN1@")
		if sn == nil {
			t.Fatal("SharedNote @SN1@ not found after round-trip")
		}
		if sn.Language != "zh-Hans" {
			t.Errorf("Language = %q, want 'zh-Hans'", sn.Language)
		}
	})
}

// TestEventToTagsDescription tests that the event line carries Description as
// its payload, which is how a generic EVEN keeps its descriptor.
// Ref: Issue #378
func TestEventToTagsDescription(t *testing.T) {
	tests := []struct {
		name      string
		event     *gedcom.Event
		wantTag   string
		wantValue string
	}{
		{
			name: "generic event descriptor",
			event: &gedcom.Event{
				Type:            gedcom.EventType("EVEN"),
				Description:     "White",
				EventTypeDetail: "Race",
			},
			wantTag:   "EVEN",
			wantValue: "White",
		},
		{
			name:      "named event has no descriptor",
			event:     &gedcom.Event{Type: gedcom.EventBirth, Date: "15 JUN 1875"},
			wantTag:   "BIRT",
			wantValue: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := eventToTags(tt.event, 1, nil)
			if len(tags) == 0 {
				t.Fatal("eventToTags() returned empty slice")
			}
			if tags[0].Tag != tt.wantTag {
				t.Errorf("first tag = %q, want %q", tags[0].Tag, tt.wantTag)
			}
			if tags[0].Value != tt.wantValue {
				t.Errorf("first tag value = %q, want %q", tags[0].Value, tt.wantValue)
			}
		})
	}
}

// TestEventToTagsNegative tests that IsNegative=true produces NO tag.
// Ref: Issue #121
func TestEventToTagsNegative(t *testing.T) {
	tests := []struct {
		name       string
		event      *gedcom.Event
		wantTag    string
		wantValue  string
		isNegative bool
	}{
		{
			name: "normal marriage event",
			event: &gedcom.Event{
				Type:       gedcom.EventMarriage,
				Date:       "15 JUN 1875",
				IsNegative: false,
			},
			wantTag:    "MARR",
			wantValue:  "",
			isNegative: false,
		},
		{
			name: "negative marriage assertion",
			event: &gedcom.Event{
				Type:       gedcom.EventMarriage,
				Date:       "FROM 1800 TO 1850",
				IsNegative: true,
			},
			wantTag:    "NO",
			wantValue:  "MARR",
			isNegative: true,
		},
		{
			name: "negative death assertion",
			event: &gedcom.Event{
				Type:       gedcom.EventDeath,
				IsNegative: true,
			},
			wantTag:    "NO",
			wantValue:  "DEAT",
			isNegative: true,
		},
		{
			name: "negative divorce assertion",
			event: &gedcom.Event{
				Type:       gedcom.EventDivorce,
				Date:       "FROM 1700 TO 1800",
				IsNegative: true,
			},
			wantTag:    "NO",
			wantValue:  "DIV",
			isNegative: true,
		},
		{
			name: "negative naturalization assertion",
			event: &gedcom.Event{
				Type:       gedcom.EventNaturalization,
				IsNegative: true,
			},
			wantTag:    "NO",
			wantValue:  "NATU",
			isNegative: true,
		},
		{
			name: "negative emigration assertion",
			event: &gedcom.Event{
				Type:       gedcom.EventEmigration,
				IsNegative: true,
			},
			wantTag:    "NO",
			wantValue:  "EMIG",
			isNegative: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := eventToTags(tt.event, 1, nil)
			if len(tags) == 0 {
				t.Fatal("eventToTags() returned empty slice")
			}

			// First tag should be the event tag (or NO tag for negative)
			firstTag := tags[0]
			if firstTag.Tag != tt.wantTag {
				t.Errorf("first tag = %q, want %q", firstTag.Tag, tt.wantTag)
			}
			if firstTag.Value != tt.wantValue {
				t.Errorf("first tag value = %q, want %q", firstTag.Value, tt.wantValue)
			}
		})
	}
}

// TestEventToTagsNegativeWithSubordinates tests NO tag with DATE, SOUR encodes correctly.
// Ref: Issue #121
func TestEventToTagsNegativeWithSubordinates(t *testing.T) {
	event := &gedcom.Event{
		Type:        gedcom.EventMarriage,
		Date:        "FROM 1800 TO 1850",
		IsNegative:  true,
		InlineNotes: []string{"No marriage record found in parish registers"},
		SourceCitations: []*gedcom.SourceCitation{
			{SourceXRef: "@S1@", Page: "p. 42"},
		},
	}

	tags := eventToTags(event, 1, nil)

	// Build map of tag names for checking
	tagMap := tagNamesToMap(tags)

	// Should have NO tag
	if !tagMap["NO"] {
		t.Error("missing NO tag")
	}
	// Should have DATE tag
	if !tagMap["DATE"] {
		t.Error("missing DATE tag")
	}
	// Should have NOTE tag
	if !tagMap["NOTE"] {
		t.Error("missing NOTE tag")
	}
	// Should have SOUR tag
	if !tagMap["SOUR"] {
		t.Error("missing SOUR tag")
	}
	// Should have PAGE tag
	if !tagMap["PAGE"] {
		t.Error("missing PAGE tag")
	}

	// Verify first tag is NO with value MARR
	if tags[0].Tag != "NO" {
		t.Errorf("first tag = %q, want 'NO'", tags[0].Tag)
	}
	if tags[0].Value != "MARR" {
		t.Errorf("first tag value = %q, want 'MARR'", tags[0].Value)
	}

	// Verify DATE is at level 2 (subordinate to NO)
	for _, tag := range tags {
		if tag.Tag == "DATE" {
			if tag.Level != 2 {
				t.Errorf("DATE tag level = %d, want 2", tag.Level)
			}
			if tag.Value != "FROM 1800 TO 1850" {
				t.Errorf("DATE value = %q, want 'FROM 1800 TO 1850'", tag.Value)
			}
		}
	}
}

// TestRoundTripNegativeAssertion tests decode NO -> encode -> verify output.
// Ref: Issue #121
func TestRoundTripNegativeAssertion(t *testing.T) {
	t.Run("individual with NO MARR", func(t *testing.T) {
		original := `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 NO MARR
2 DATE FROM 1800 TO 1850
1 NO DEAT
0 TRLR
`
		doc, err := decoder.Decode(strings.NewReader(original))
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}

		// Verify decode
		indi := doc.GetIndividual("@I1@")
		if indi == nil {
			t.Fatal("Individual @I1@ not found")
		}
		if len(indi.Events) != 2 {
			t.Fatalf("len(Events) = %d, want 2", len(indi.Events))
		}
		if !indi.Events[0].IsNegative {
			t.Error("First event should be negative")
		}

		// Encode
		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		encoded := buf.String()

		// Verify output contains NO tags
		if !strings.Contains(encoded, "NO MARR") {
			t.Errorf("Encoded output missing 'NO MARR': %s", encoded)
		}
		if !strings.Contains(encoded, "NO DEAT") {
			t.Errorf("Encoded output missing 'NO DEAT': %s", encoded)
		}
		if !strings.Contains(encoded, "DATE FROM 1800 TO 1850") {
			t.Errorf("Encoded output missing date: %s", encoded)
		}

		// Re-decode and verify
		doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Re-decode failed: %v", err)
		}

		indi2 := doc2.GetIndividual("@I1@")
		if indi2 == nil {
			t.Fatal("Individual @I1@ not found after round-trip")
		}
		if len(indi2.Events) != 2 {
			t.Fatalf("After round-trip: len(Events) = %d, want 2", len(indi2.Events))
		}
		if !indi2.Events[0].IsNegative {
			t.Error("After round-trip: first event should be negative")
		}
		if indi2.Events[0].Type != "MARR" {
			t.Errorf("After round-trip: Events[0].Type = %s, want MARR", indi2.Events[0].Type)
		}
		if indi2.Events[0].Date != "FROM 1800 TO 1850" {
			t.Errorf("After round-trip: Events[0].Date = %q, want 'FROM 1800 TO 1850'", indi2.Events[0].Date)
		}
	})

	t.Run("family with NO DIV and subordinates", func(t *testing.T) {
		original := `0 HEAD
1 GEDC
2 VERS 7.0
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 NO DIV
2 DATE FROM 1700 TO 1800
2 NOTE Note text about divorce research
2 SOUR @S1@
3 PAGE p. 42
1 NO ANUL
0 @I1@ INDI
1 NAME John /Doe/
0 @I2@ INDI
1 NAME Jane /Smith/
0 @S1@ SOUR
1 TITL Test Source
0 TRLR
`
		doc, err := decoder.Decode(strings.NewReader(original))
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}

		// Encode
		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		encoded := buf.String()

		// Verify output contains NO tags
		if !strings.Contains(encoded, "NO DIV") {
			t.Errorf("Encoded output missing 'NO DIV': %s", encoded)
		}
		if !strings.Contains(encoded, "NO ANUL") {
			t.Errorf("Encoded output missing 'NO ANUL': %s", encoded)
		}

		// Re-decode and verify
		doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Re-decode failed: %v", err)
		}

		fam := doc2.GetFamily("@F1@")
		if fam == nil {
			t.Fatal("Family @F1@ not found after round-trip")
		}
		if len(fam.Events) != 2 {
			t.Fatalf("After round-trip: len(Events) = %d, want 2", len(fam.Events))
		}

		divEvent := fam.Events[0]
		if !divEvent.IsNegative {
			t.Error("After round-trip: DIV event should be negative")
		}
		if divEvent.Type != "DIV" {
			t.Errorf("After round-trip: Events[0].Type = %s, want DIV", divEvent.Type)
		}
		if divEvent.Date != "FROM 1700 TO 1800" {
			t.Errorf("After round-trip: Events[0].Date = %q, want 'FROM 1700 TO 1800'", divEvent.Date)
		}
		if len(divEvent.InlineNotes) != 1 {
			t.Fatalf("After round-trip: len(InlineNotes) = %d, want 1", len(divEvent.InlineNotes))
		}
		if len(divEvent.SourceCitations) != 1 {
			t.Fatalf("After round-trip: len(SourceCitations) = %d, want 1", len(divEvent.SourceCitations))
		}

		anulEvent := fam.Events[1]
		if !anulEvent.IsNegative {
			t.Error("After round-trip: ANUL event should be negative")
		}
		if anulEvent.Type != "ANUL" {
			t.Errorf("After round-trip: Events[1].Type = %s, want ANUL", anulEvent.Type)
		}
	})

	t.Run("encode programmatically created negative assertions", func(t *testing.T) {
		// Create document programmatically with negative assertions
		doc := &gedcom.Document{
			Header: &gedcom.Header{
				Version:  gedcom.Version70,
				Encoding: gedcom.EncodingUTF8,
			},
			Records: []*gedcom.Record{
				{
					XRef: "@I1@",
					Type: gedcom.RecordTypeIndividual,
					Entity: &gedcom.Individual{
						XRef: "@I1@",
						Names: []*gedcom.PersonalName{
							{Full: "John /Doe/", Given: "John", Surname: "Doe"},
						},
						Events: []*gedcom.Event{
							{
								Type:       gedcom.EventBirth,
								Date:       "1 JAN 1800",
								IsNegative: false,
							},
							{
								Type:        gedcom.EventMarriage,
								Date:        "FROM 1820 TO 1900",
								IsNegative:  true,
								InlineNotes: []string{"Confirmed bachelor per parish records"},
							},
							{
								Type:       gedcom.EventDeath,
								IsNegative: true,
							},
						},
					},
				},
			},
		}

		// Encode
		var buf bytes.Buffer
		if err := Encode(&buf, doc); err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		encoded := buf.String()

		// Should have normal BIRT
		if !strings.Contains(encoded, "BIRT") {
			t.Errorf("Encoded output missing 'BIRT': %s", encoded)
		}
		// Should have NO MARR (not MARR)
		if !strings.Contains(encoded, "NO MARR") {
			t.Errorf("Encoded output missing 'NO MARR': %s", encoded)
		}
		// Should have NO DEAT (not DEAT)
		if !strings.Contains(encoded, "NO DEAT") {
			t.Errorf("Encoded output missing 'NO DEAT': %s", encoded)
		}

		// Re-decode and verify
		doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Re-decode failed: %v", err)
		}

		indi := doc2.GetIndividual("@I1@")
		if indi == nil {
			t.Fatal("Individual @I1@ not found after round-trip")
		}
		if len(indi.Events) != 3 {
			t.Fatalf("After round-trip: len(Events) = %d, want 3", len(indi.Events))
		}

		// First event: normal birth
		if indi.Events[0].IsNegative {
			t.Error("After round-trip: BIRT event should NOT be negative")
		}
		if indi.Events[0].Type != "BIRT" {
			t.Errorf("After round-trip: Events[0].Type = %s, want BIRT", indi.Events[0].Type)
		}

		// Second event: negative marriage
		if !indi.Events[1].IsNegative {
			t.Error("After round-trip: MARR event should be negative")
		}
		if indi.Events[1].Type != "MARR" {
			t.Errorf("After round-trip: Events[1].Type = %s, want MARR", indi.Events[1].Type)
		}

		// Third event: negative death
		if !indi.Events[2].IsNegative {
			t.Error("After round-trip: DEAT event should be negative")
		}
		if indi.Events[2].Type != "DEAT" {
			t.Errorf("After round-trip: Events[2].Type = %s, want DEAT", indi.Events[2].Type)
		}
	})
}

// TestRoundTripExternalIDs verifies that EXID (with its TYPE substructure) survives
// a decode → encode → decode cycle on every record type whose decoder parses it.
// This guards issue #326, where the encoder previously emitted EXID only for SNOTE.
func TestRoundTripExternalIDs(t *testing.T) {
	const header = "0 HEAD\n1 GEDC\n2 VERS 7.0\n1 CHAR UTF-8\n"

	tests := []struct {
		name   string
		record string
		want   []*gedcom.ExternalID
		get    func(*gedcom.Document) []*gedcom.ExternalID
	}{
		{
			name:   "Individual",
			record: "0 @I1@ INDI\n1 EXID indi-12345\n2 TYPE http://example.com/indi\n",
			want:   []*gedcom.ExternalID{{Value: "indi-12345", Type: "http://example.com/indi"}},
			get:    func(d *gedcom.Document) []*gedcom.ExternalID { return d.GetIndividual("@I1@").ExternalIDs },
		},
		{
			name:   "Family",
			record: "0 @F1@ FAM\n1 EXID fam-12345\n2 TYPE http://example.com/fam\n",
			want:   []*gedcom.ExternalID{{Value: "fam-12345", Type: "http://example.com/fam"}},
			get:    func(d *gedcom.Document) []*gedcom.ExternalID { return d.GetFamily("@F1@").ExternalIDs },
		},
		{
			name:   "Source",
			record: "0 @S1@ SOUR\n1 TITL Test Source\n1 EXID sour-12345\n2 TYPE http://example.com/sour\n",
			want:   []*gedcom.ExternalID{{Value: "sour-12345", Type: "http://example.com/sour"}},
			get:    func(d *gedcom.Document) []*gedcom.ExternalID { return d.GetSource("@S1@").ExternalIDs },
		},
		{
			name:   "Repository",
			record: "0 @R1@ REPO\n1 NAME Test Repo\n1 EXID repo-12345\n2 TYPE http://example.com/repo\n",
			want:   []*gedcom.ExternalID{{Value: "repo-12345", Type: "http://example.com/repo"}},
			get:    func(d *gedcom.Document) []*gedcom.ExternalID { return d.GetRepository("@R1@").ExternalIDs },
		},
		{
			name:   "Submitter",
			record: "0 @U1@ SUBM\n1 NAME Test Submitter\n1 EXID subm-12345\n2 TYPE http://example.com/subm\n",
			want:   []*gedcom.ExternalID{{Value: "subm-12345", Type: "http://example.com/subm"}},
			get:    func(d *gedcom.Document) []*gedcom.ExternalID { return d.GetSubmitter("@U1@").ExternalIDs },
		},
		{
			name:   "MediaObject",
			record: "0 @O1@ OBJE\n1 FILE photo.jpg\n2 FORM image/jpeg\n1 EXID obje-12345\n2 TYPE http://example.com/obje\n",
			want:   []*gedcom.ExternalID{{Value: "obje-12345", Type: "http://example.com/obje"}},
			get:    func(d *gedcom.Document) []*gedcom.ExternalID { return d.GetMediaObject("@O1@").ExternalIDs },
		},
		{
			// Multiple EXIDs on one record, mixing a typed and an untyped
			// identifier — exercises the loop and the omitted-TYPE branch.
			name:   "MultipleAndUntyped",
			record: "0 @I2@ INDI\n1 EXID typed-1\n2 TYPE http://example.com/a\n1 EXID untyped-2\n",
			want: []*gedcom.ExternalID{
				{Value: "typed-1", Type: "http://example.com/a"},
				{Value: "untyped-2"},
			},
			get: func(d *gedcom.Document) []*gedcom.ExternalID { return d.GetIndividual("@I2@").ExternalIDs },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := header + tt.record + "0 TRLR\n"

			doc, err := decoder.Decode(strings.NewReader(original))
			if err != nil {
				t.Fatalf("Decode failed: %v", err)
			}

			var buf bytes.Buffer
			if err := Encode(&buf, doc); err != nil {
				t.Fatalf("Encode failed: %v", err)
			}

			doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
			if err != nil {
				t.Fatalf("Re-decode failed: %v\nEncoded:\n%s", err, buf.String())
			}

			exids := tt.get(doc2)
			if len(exids) != len(tt.want) {
				t.Fatalf("len(ExternalIDs) = %d, want %d\nEncoded:\n%s", len(exids), len(tt.want), buf.String())
			}
			for i, want := range tt.want {
				if exids[i].Value != want.Value {
					t.Errorf("ExternalIDs[%d].Value = %q, want %q", i, exids[i].Value, want.Value)
				}
				if exids[i].Type != want.Type {
					t.Errorf("ExternalIDs[%d].Type = %q, want %q", i, exids[i].Type, want.Type)
				}
			}
		})
	}
}

// formatTags renders tags as "<level> <TAG> <value>" lines for comparison.
func formatTags(tags []*gedcom.Tag) []string {
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		line := strconv.Itoa(tag.Level) + " " + tag.Tag
		if tag.Value != "" {
			line += " " + tag.Value
		}
		out = append(out, line)
	}
	return out
}

// TestEventToTagsEventDetail pins the EVENT_DETAIL members added for issue #447
// onto the event writer: RELI, ASSO (through the association writer) and the
// split note fields. Without them an entity-built event silently loses what the
// decoder now types.
func TestEventToTagsEventDetail(t *testing.T) {
	event := &gedcom.Event{
		Type:                 gedcom.EventBaptism,
		Date:                 "3 MAR 1880",
		ReligiousAffiliation: "Lutheran",
		Associations: []*gedcom.Association{
			{IndividualXRef: "@I2@", Role: "GODP", Phrase: "Godparent"},
		},
		NoteXRefs:   []string{"@N1@"},
		InlineNotes: []string{"Recorded in the parish book"},
	}

	got := formatTags(eventToTags(event, 1, nil))
	want := []string{
		"1 BAPM",
		"2 DATE 3 MAR 1880",
		"2 RELI Lutheran",
		"2 ASSO @I2@",
		"3 PHRASE Godparent",
		"3 ROLE GODP",
		"2 NOTE @N1@",
		"2 NOTE Recorded in the parish book",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("eventToTags() = %#v, want %#v", got, want)
	}
}

// TestAttributeToTagsEventDetail pins the full EVENT_DETAIL set added for issue
// #447 onto the attribute writer, in the same order and at the same levels the
// event writer uses -- both go through eventDetailToTags.
func TestAttributeToTagsEventDetail(t *testing.T) {
	attr := &gedcom.Attribute{
		Type:  "RESI",
		Value: "Farmhouse",
		Date:  "1901",
		PlaceDetail: &gedcom.PlaceDetail{
			Name:        "Springfield, Illinois",
			Form:        "City, State",
			Coordinates: &gedcom.Coordinates{Latitude: "N39.7", Longitude: "W89.6"},
		},
		TypeDetail:           "Homestead",
		Cause:                "Marriage",
		Agency:               "County Recorder",
		ReligiousAffiliation: "Methodist",
		Address: &gedcom.Address{
			Full:  "12 Elm Street",
			Line1: "12 Elm Street",
			City:  "Springfield",
		},
		Phone:       []string{"555-1234"},
		Email:       []string{"clerk@example.org"},
		Fax:         []string{"555-4321"},
		Website:     []string{"http://example.org"},
		Restriction: "confidential",
		UIDs:        []string{"ATTR-UID-1"},
		SortDate:    "1901-01-01",
		Associations: []*gedcom.Association{
			{IndividualXRef: "@I2@", Role: "WITN"},
		},
		NoteXRefs:   []string{"@N1@"},
		InlineNotes: []string{"An inline note"},
		SourceCitations: []*gedcom.SourceCitation{
			{SourceXRef: "@S1@", Page: "p. 7"},
		},
		Media: []*gedcom.MediaLink{
			{MediaXRef: "@O1@", Title: "Deed"},
		},
	}

	got := formatTags(attributeToTags(attr, 1, nil))
	want := []string{
		"1 RESI Farmhouse",
		"2 DATE 1901",
		"2 PLAC Springfield, Illinois",
		"3 FORM City, State",
		"3 MAP",
		"4 LATI N39.7",
		"4 LONG W89.6",
		"2 TYPE Homestead",
		"2 CAUS Marriage",
		"2 AGNC County Recorder",
		"2 RELI Methodist",
		"2 ADDR 12 Elm Street",
		"3 ADR1 12 Elm Street",
		"3 CITY Springfield",
		"2 PHON 555-1234",
		"2 EMAIL clerk@example.org",
		"2 FAX 555-4321",
		"2 WWW http://example.org",
		"2 RESN confidential",
		"2 UID ATTR-UID-1",
		"2 SDATE 1901-01-01",
		"2 ASSO @I2@",
		"3 ROLE WITN",
		"2 NOTE @N1@",
		"2 NOTE An inline note",
		"2 SOUR @S1@",
		"3 PAGE p. 7",
		"2 OBJE @O1@",
		"3 TITL Deed",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("attributeToTags() = %#v, want %#v", got, want)
	}
}

// TestFamilyToTagsAttributes confirms Family.Attributes (issue #448) reaches the
// output through the shared attribute writer, subordinates included.
func TestFamilyToTagsAttributes(t *testing.T) {
	fam := &gedcom.Family{
		Attributes: []*gedcom.Attribute{
			{Type: "RESI", Value: "Farmhouse", Date: "1901", PlaceDetail: &gedcom.PlaceDetail{Name: "Springfield"}},
			{Type: "FACT", Value: "Wealthy", TypeDetail: "Standing"},
		},
	}

	got := formatTags(familyToTags(fam, nil))
	want := []string{
		"1 RESI Farmhouse",
		"2 DATE 1901",
		"2 PLAC Springfield",
		"1 FACT Wealthy",
		"2 TYPE Standing",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("familyToTags() = %#v, want %#v", got, want)
	}
}

// TestFamilyToTagsNCHIOnce guards against a family gaining a second NCHI line
// on a round trip. Until v3 an NCHI line was stored twice -- in the removed
// Family.NumberOfChildren field and as a Family.Attributes entry -- and the
// writer had to pick one. Attributes is now the only store, and it carries the
// line's subordinates too.
func TestFamilyToTagsNCHIOnce(t *testing.T) {
	tests := []struct {
		name string
		fam  *gedcom.Family
		want []string
	}{
		{
			name: "attribute only",
			fam: &gedcom.Family{
				Attributes: []*gedcom.Attribute{{Type: "NCHI", Value: "3"}},
			},
			want: []string{"1 NCHI 3"},
		},
		{
			name: "attribute carries its subordinates",
			fam: &gedcom.Family{
				Attributes: []*gedcom.Attribute{
					{Type: "NCHI", Value: "3", SourceCitations: []*gedcom.SourceCitation{{SourceXRef: "@S1@"}}},
				},
			},
			want: []string{"1 NCHI 3", "2 SOUR @S1@"},
		},
		{
			name: "set through the typed setter",
			fam: func() *gedcom.Family {
				f := &gedcom.Family{}
				f.SetNumberOfChildren("3")
				return f
			}(),
			want: []string{"1 NCHI 3"},
		},
		{
			name: "unrelated attribute is unaffected",
			fam: &gedcom.Family{
				Attributes: []*gedcom.Attribute{
					{Type: "NCHI", Value: "3"},
					{Type: "RESI", Value: "Farmhouse"},
				},
			},
			want: []string{"1 NCHI 3", "1 RESI Farmhouse"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatTags(familyToTags(tt.fam, nil))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("familyToTags() = %#v, want %#v", got, tt.want)
			}
			var nchi int
			for _, line := range got {
				if strings.HasPrefix(line, "1 NCHI") {
					nchi++
				}
			}
			if nchi > 1 {
				t.Errorf("familyToTags() wrote NCHI %d times, want at most 1: %#v", nchi, got)
			}
		})
	}
}

// TestSubstructureNotes covers the note fields added to the three substructures
// that gained them in issue #447: source citations, LDS ordinances and change
// dates. Each emits XRef pointers and inline text one level below its own tag.
func TestSubstructureNotes(t *testing.T) {
	cite := &gedcom.SourceCitation{
		SourceXRef:  "@S1@",
		Page:        "p. 42",
		NoteXRefs:   []string{"@N1@"},
		InlineNotes: []string{"Citation note"},
	}
	got := formatTags(sourceCitationToTags(cite, 2, nil))
	want := []string{"2 SOUR @S1@", "3 PAGE p. 42", "3 NOTE @N1@", "3 NOTE Citation note"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sourceCitationToTags() = %#v, want %#v", got, want)
	}

	ord := &gedcom.LDSOrdinance{
		Type:        gedcom.LDSBaptism,
		Date:        "1 JAN 1990",
		NoteXRefs:   []string{"@N1@"},
		InlineNotes: []string{"Ordinance note"},
	}
	got = formatTags(ldsOrdinanceToTags(ord, 1, nil))
	want = []string{"1 BAPL", "2 DATE 1 JAN 1990", "2 NOTE @N1@", "2 NOTE Ordinance note"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ldsOrdinanceToTags() = %#v, want %#v", got, want)
	}

	cd := &gedcom.ChangeDate{
		Date:        "1 JAN 1990",
		Time:        "12:00:00",
		NoteXRefs:   []string{"@N1@"},
		InlineNotes: []string{"Change note"},
	}
	got = formatTags(changeDateToTags(cd, 1, "CHAN", nil))
	want = []string{"1 CHAN", "2 DATE 1 JAN 1990", "3 TIME 12:00:00", "2 NOTE @N1@", "2 NOTE Change note"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("changeDateToTags() = %#v, want %#v", got, want)
	}
}

// TestEntityBuiltEventDetailEncodes is the end-to-end check the lossless
// principle actually needs: a document assembled from typed entities alone (no
// Record.Tags to replay) must still write every EVENT_DETAIL field, and a
// re-decode must find them again.
func TestEntityBuiltEventDetailEncodes(t *testing.T) {
	doc := &gedcom.Document{
		Header: &gedcom.Header{Version: gedcom.Version551},
		Records: []*gedcom.Record{
			{
				XRef: "@F1@",
				Type: gedcom.RecordTypeFamily,
				Entity: &gedcom.Family{
					XRef:     "@F1@",
					Husband:  "@I1@",
					Wife:     "@I2@",
					Children: []string{"@I3@"},
					Events: []*gedcom.Event{
						{
							Type:                 gedcom.EventMarriage,
							Date:                 "15 JUN 1920",
							ReligiousAffiliation: "Lutheran",
							Associations: []*gedcom.Association{
								{IndividualXRef: "@I4@", Role: "WITN"},
							},
							NoteXRefs:   []string{"@N1@"},
							InlineNotes: []string{"Married in the village church"},
						},
					},
					Attributes: []*gedcom.Attribute{
						{
							Type:                 "RESI",
							Value:                "Farmhouse",
							Date:                 "1921",
							Agency:               "County Recorder",
							ReligiousAffiliation: "Methodist",
							Restriction:          "confidential",
							InlineNotes:          []string{"Attribute note"},
						},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	out := buf.String()

	for _, line := range []string{
		"1 MARR",
		"2 RELI Lutheran",
		"2 ASSO @I4@",
		"3 RELA WITN", // 5.5.1 output (#740)
		"2 NOTE @N1@",
		"2 NOTE Married in the village church",
		"1 RESI Farmhouse",
		"2 AGNC County Recorder",
		"2 RELI Methodist",
		"2 RESN confidential",
		"2 NOTE Attribute note",
	} {
		if !strings.Contains(out, line+"\n") {
			t.Errorf("encoded output missing %q:\n%s", line, out)
		}
	}

	redoc, err := decoder.Decode(strings.NewReader(out))
	if err != nil {
		t.Fatalf("re-Decode() error = %v", err)
	}
	fam := redoc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("GetFamily(@F1@) returned nil after entity encode")
	}
	var marr *gedcom.Event
	for _, event := range fam.Events {
		if event.Type == gedcom.EventMarriage {
			marr = event
			break
		}
	}
	if marr == nil {
		t.Fatal("marriage event lost in entity encode round trip")
	}
	if got := marr.ReligiousAffiliation; got != "Lutheran" {
		t.Errorf("re-decoded event ReligiousAffiliation = %q, want %q", got, "Lutheran")
	}
	if got := len(marr.Associations); got != 1 {
		t.Errorf("re-decoded event has %d associations, want 1", got)
	}
}

// decodedNoteFixture is the input for the two tests below: every substructure
// that gained note fields in issue #447, plus the NCHI attribute of #448, the
// five substructures split in issue #472, and the FAMS link of #534.
const decodedNoteFixture = `0 HEAD
1 GEDC
2 VERS 7.0
0 @I1@ INDI
1 NAME John /Doe/
1 FAMC @F1@
2 NOTE FamilyLink note
1 FAMS @F1@
2 NOTE FamilyLink spouse note
2 NOTE @N1@
1 ASSO @I2@
2 ROLE WITN
2 NOTE Association note
1 BIRT
2 DATE 1900
2 PLAC Springfield
3 NOTE Place note
2 OBJE @M1@
3 NOTE MediaLink note
2 NOTE Event note
2 SNOTE @N1@
1 OCCU Blacksmith
2 NOTE Attribute note
2 SNOTE @N1@
1 SOUR @S1@
2 PAGE 12
2 NOTE Citation note
1 BAPL
2 DATE 1 JAN 1990
2 NOTE Ordinance note
1 CHAN
2 DATE 1 JAN 2020
2 NOTE Change note
0 @I2@ INDI
1 NAME Jane /Roe/
0 @F1@ FAM
1 HUSB @I1@
1 NCHI 3
2 DATE 1910
0 @S1@ SOUR
1 TITL A Source
1 REPO @R1@
2 NOTE Repository link note
0 @R1@ REPO
1 NAME A Repository
0 @M1@ OBJE
1 FILE photo.jpg
0 @N1@ SNOTE Shared note
0 TRLR
`

// encodeFromEntities decodes input, drops every record's raw tags so the
// encoder must rebuild them from the typed entities, and returns the output.
// writeRecord prefers record.Tags, so this is the only way to reach the entity
// writers with a document the decoder produced rather than one built by hand.
func encodeFromEntities(t *testing.T, input string) string {
	t.Helper()
	doc, err := decoder.Decode(strings.NewReader(input))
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
	return buf.String()
}

// countLine returns how many times line appears as a whole line in out.
func countLine(out, line string) int {
	return strings.Count(out, line+"\n")
}

// TestDecodedNotesEncodeOnce asserts every decoded note is emitted exactly
// once. It began as a guard against the deprecated interleaved Notes slice and
// the split NoteXRefs/InlineNotes fields both being written (issue #447); that
// slice is gone (#473), but a writer that emitted both halves of the split, or
// emitted notes from two places, would still double a line here.
// notesToTags is the single place that resolves a structure's notes;
// this test is what fails if a writer stops going through it.
func TestDecodedNotesEncodeOnce(t *testing.T) {
	out := encodeFromEntities(t, decodedNoteFixture)

	// Each inline note belongs to a different substructure, so one count per
	// line names the writer that broke.
	once := []struct {
		site string
		line string
	}{
		{"Event", "2 NOTE Event note"},
		{"Attribute", "2 NOTE Attribute note"},
		{"SourceCitation", "2 NOTE Citation note"},
		{"LDSOrdinance", "2 NOTE Ordinance note"},
		{"ChangeDate", "2 NOTE Change note"},
	}
	// The five substructures split in issue #472.
	once = append(once, []struct {
		site string
		line string
	}{
		{"FamilyLink (FAMC)", "2 NOTE FamilyLink note"},
		{"FamilyLink (FAMS)", "2 NOTE FamilyLink spouse note"},
		{"Association", "2 NOTE Association note"},
		{"PlaceDetail", "3 NOTE Place note"},
		{"MediaLink", "3 NOTE MediaLink note"},
		{"SourceRepositoryLink", "2 NOTE Repository link note"},
	}...)

	for _, w := range once {
		if got := countLine(out, w.line); got != 1 {
			t.Errorf("%s wrote %q %d times, want 1:\n%s", w.site, w.line, got, out)
		}
	}

	// The shared-note pointer appears under the event, the attribute and the
	// spouse link, once each. @N1@ is an SNOTE record in a 7.0 document, so it
	// is written as SNOTE (#471).
	if got := countLine(out, "2 SNOTE @N1@"); got != 3 {
		t.Errorf("shared-note pointer written %d times, want 3 (event + attribute + spouse link):\n%s", got, out)
	}

	// The whole document must still re-decode to the same notes.
	redoc, err := decoder.Decode(strings.NewReader(out))
	if err != nil {
		t.Fatalf("re-Decode() error = %v", err)
	}
	indi := redoc.GetIndividual("@I1@")
	if indi == nil {
		t.Fatal("GetIndividual(@I1@) returned nil after entity encode")
	}
	if want := []string{"@N1@"}; !reflect.DeepEqual(indi.Events[0].NoteXRefs, want) {
		t.Errorf("re-decoded event NoteXRefs = %v, want %v", indi.Events[0].NoteXRefs, want)
	}
	if want := []string{"Event note"}; !reflect.DeepEqual(indi.Events[0].InlineNotes, want) {
		t.Errorf("re-decoded event InlineNotes = %v, want %v", indi.Events[0].InlineNotes, want)
	}
	if want := []string{"@N1@"}; !reflect.DeepEqual(indi.Attributes[0].NoteXRefs, want) {
		t.Errorf("re-decoded attribute NoteXRefs = %v, want %v", indi.Attributes[0].NoteXRefs, want)
	}
	if want := []string{"Attribute note"}; !reflect.DeepEqual(indi.Attributes[0].InlineNotes, want) {
		t.Errorf("re-decoded attribute InlineNotes = %v, want %v", indi.Attributes[0].InlineNotes, want)
	}

	// The #472 substructures round-trip into their split fields.
	if want := []string{"FamilyLink note"}; !reflect.DeepEqual(indi.ChildInFamilies[0].InlineNotes, want) {
		t.Errorf("re-decoded FAMC FamilyLink InlineNotes = %v, want %v", indi.ChildInFamilies[0].InlineNotes, want)
	}
	// The FAMS half of #534. Raw Record.Tags round-trip these notes whatever
	// the typed model does, so only this cleared-tags path can see them go
	// missing.
	if want := []string{"FamilyLink spouse note"}; !reflect.DeepEqual(indi.SpouseInFamilies[0].InlineNotes, want) {
		t.Errorf("re-decoded FAMS FamilyLink InlineNotes = %v, want %v", indi.SpouseInFamilies[0].InlineNotes, want)
	}
	if want := []string{"@N1@"}; !reflect.DeepEqual(indi.SpouseInFamilies[0].NoteXRefs, want) {
		t.Errorf("re-decoded FAMS FamilyLink NoteXRefs = %v, want %v", indi.SpouseInFamilies[0].NoteXRefs, want)
	}
	if want := []string{"Association note"}; !reflect.DeepEqual(indi.Associations[0].InlineNotes, want) {
		t.Errorf("re-decoded Association InlineNotes = %v, want %v", indi.Associations[0].InlineNotes, want)
	}
	if want := []string{"Place note"}; !reflect.DeepEqual(indi.Events[0].PlaceDetail.InlineNotes, want) {
		t.Errorf("re-decoded PlaceDetail InlineNotes = %v, want %v", indi.Events[0].PlaceDetail.InlineNotes, want)
	}
	if want := []string{"MediaLink note"}; !reflect.DeepEqual(indi.Events[0].Media[0].InlineNotes, want) {
		t.Errorf("re-decoded MediaLink InlineNotes = %v, want %v", indi.Events[0].Media[0].InlineNotes, want)
	}
	src := redoc.GetSource("@S1@")
	if src == nil || len(src.RepositoryLinks) != 1 {
		t.Fatal("GetSource(@S1@) returned no repository link after entity encode")
	}
	if want := []string{"Repository link note"}; !reflect.DeepEqual(src.RepositoryLinks[0].InlineNotes, want) {
		t.Errorf("re-decoded REPO link InlineNotes = %v, want %v", src.RepositoryLinks[0].InlineNotes, want)
	}
}

// TestDecodedNCHIEncodesOnce is the decoded-document half of
// TestFamilyToTagsNCHIOnce, which builds its families by hand. It guards the
// round trip: one "1 NCHI" line in, one Family.Attributes entry, one line back
// out. Until v3 the decoder also populated a second, scalar store here, and a
// missing encoder guard emitted the line twice.
func TestDecodedNCHIEncodesOnce(t *testing.T) {
	out := encodeFromEntities(t, decodedNoteFixture)

	if got := countLine(out, "1 NCHI 3"); got != 1 {
		t.Errorf("NCHI written %d times, want 1:\n%s", got, out)
	}
	// The attribute is the source of truth because it carries the subordinates
	// the scalar field cannot hold.
	if got := countLine(out, "2 DATE 1910"); got != 1 {
		t.Errorf("NCHI subordinate DATE written %d times, want 1:\n%s", got, out)
	}

	redoc, err := decoder.Decode(strings.NewReader(out))
	if err != nil {
		t.Fatalf("re-Decode() error = %v", err)
	}
	fam := redoc.GetFamily("@F1@")
	if fam == nil {
		t.Fatal("GetFamily(@F1@) returned nil after entity encode")
	}
	if fam.NumberOfChildren() != "3" {
		t.Errorf("re-decoded NumberOfChildren() = %q, want %q", fam.NumberOfChildren(), "3")
	}
	if len(fam.Attributes) != 1 || fam.Attributes[0].Date != "1910" {
		t.Errorf("re-decoded Attributes = %+v, want one NCHI dated 1910", fam.Attributes)
	}
}

// intPtr returns a pointer to v, for building optional integer fields such as
// SourceCitation.Quality in table-driven fixtures.
func intPtr(v int) *int { return &v }

// TestSubmissionToTagsOrder pins the SUBMISSION_RECORD order of GEDCOM 5.5.1:
// the scalars and RIN come before NOTE and CHAN.
func TestSubmissionToTagsOrder(t *testing.T) {
	subn := &gedcom.Submission{
		SubmitterXRef:         "@U1@",
		FamilyFileName:        "family.ged",
		TempleCode:            "SLAKE",
		AncestorGenerations:   "3",
		DescendantGenerations: "2",
		OrdinanceProcessFlag:  "yes",
		AutomatedRecordID:     "42",
		InlineNotes:           []string{"note"},
		ChangeDate:            &gedcom.ChangeDate{Date: "1 JAN 2000"},
	}
	var got []string
	for _, tag := range submissionToTags(subn, nil) {
		if tag.Level == 1 {
			got = append(got, tag.Tag)
		}
	}
	want := []string{"SUBM", "FAMF", "TEMP", "ANCE", "DESC", "ORDI", "RIN", "NOTE", "CHAN"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("submissionToTags() level-1 order = %v, want %v", got, want)
	}
}

// TestRoundTripNameVariations pins FONE and ROMN (issue #453) surviving an
// encode derived from the typed model alone: with Record.Tags cleared, the
// variations must be written back from PersonalName.Phonetic and Romanized.
func TestRoundTripNameVariations(t *testing.T) {
	original := `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME 山田 /太郎/
2 FONE Yamada /Taro/
3 TYPE kana
3 NPFX Dr
3 GIVN Taro
3 NICK Taro-chan
3 SPFX no
3 SURN Yamada
3 NSFX Jr
2 ROMN Yamada /Taro/
3 TYPE romaji
0 TRLR
`
	doc, err := decoder.Decode(strings.NewReader(original))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	want := doc.GetIndividual("@I1@").Names[0]
	for _, rec := range doc.Records {
		rec.Tags = nil
	}

	var buf bytes.Buffer
	if err := Encode(&buf, doc); err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	for _, line := range []string{"2 FONE Yamada /Taro/\n3 TYPE kana\n3 NPFX Dr\n3 GIVN Taro\n3 NICK Taro-chan\n3 SPFX no\n3 SURN Yamada\n3 NSFX Jr\n", "2 ROMN Yamada /Taro/\n3 TYPE romaji\n"} {
		if !strings.Contains(buf.String(), line) {
			t.Errorf("encoded output missing %q:\n%s", line, buf.String())
		}
	}

	doc2, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("Re-decode failed: %v", err)
	}
	got := doc2.GetIndividual("@I1@").Names[0]
	if !reflect.DeepEqual(got.Phonetic, want.Phonetic) || !reflect.DeepEqual(got.Romanized, want.Romanized) {
		t.Errorf("variations after round-trip = %+v / %+v, want %+v / %+v",
			got.Phonetic, got.Romanized, want.Phonetic, want.Romanized)
	}
}

func TestNameVariationToTagsNil(t *testing.T) {
	if got := nameVariationToTags(nil, "FONE", 2, nil); got != nil {
		t.Errorf("nameVariationToTags(nil) = %v, want nil", got)
	}
}
