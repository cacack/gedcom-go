package gedcom

// Clone returns a deep copy of the document. The returned document
// shares no pointers with the original, other than its read-only Layout;
// mutating one will not affect the other. Returns nil if d is nil.
func (d *Document) Clone() *Document {
	if d == nil {
		return nil
	}

	copied := &Document{
		Header:  d.Header.Clone(),
		Trailer: d.Trailer.Clone(),
		XRefMap: make(map[string]*Record),
		Vendor:  d.Vendor,
		Schema:  cloneSchemaDefinition(d.Schema),
		// A Layout describes the source and is never edited, so the copy
		// shares it rather than duplicating every line of the file.
		Layout: d.Layout,
	}

	copied.Records = make([]*Record, len(d.Records))
	for i, record := range d.Records {
		copiedRecord := record.Clone()
		copied.Records[i] = copiedRecord
		if copiedRecord == nil || copiedRecord.XRef == "" {
			continue
		}
		// The first record defining an XRef keeps it (see XRefMap).
		if _, exists := copied.XRefMap[copiedRecord.XRef]; !exists {
			copied.XRefMap[copiedRecord.XRef] = copiedRecord
		}
	}

	return copied
}

// Clone returns a deep copy of the header. Returns nil if h is nil.
//
// Schema is not copied here: SchemaDefinition lives on Document, not
// Header. Callers cloning a whole document via (*Document).Clone get
// Schema deep-copied at the document level.
func (h *Header) Clone() *Header {
	if h == nil {
		return nil
	}

	return &Header{
		Version:           h.Version,
		DeclaredVersion:   h.DeclaredVersion,
		Encoding:          h.Encoding,
		DetectedEncoding:  h.DetectedEncoding,
		SourceSystem:      h.SourceSystem,
		SourceVersion:     h.SourceVersion,
		SourceName:        h.SourceName,
		SourceCorporation: h.SourceCorporation.Clone(),
		SourceData:        h.SourceData.Clone(),
		Destination:       h.Destination,
		Date:              h.Date,
		Time:              h.Time,
		Language:          h.Language,
		Copyright:         h.Copyright,
		Submitter:         h.Submitter,
		PlaceForm:         h.PlaceForm,
		AncestryTreeID:    h.AncestryTreeID,
		LineNumber:        h.LineNumber,
		Tags:              CloneTags(h.Tags),
	}
}

// Clone returns a deep copy of the source data. Returns nil if d is nil.
func (d *HeaderSourceData) Clone() *HeaderSourceData {
	if d == nil {
		return nil
	}
	copied := *d
	return &copied
}

// Clone returns a deep copy of the corporation. Returns nil if c is nil.
func (c *Corporation) Clone() *Corporation {
	if c == nil {
		return nil
	}
	return &Corporation{
		Name:    c.Name,
		Address: cloneAddress(c.Address),
		Phone:   cloneStringSlice(c.Phone),
		Email:   cloneStringSlice(c.Email),
		Fax:     cloneStringSlice(c.Fax),
		Website: cloneStringSlice(c.Website),
	}
}

// Clone returns a deep copy of the trailer. Returns nil if t is nil.
func (t *Trailer) Clone() *Trailer {
	if t == nil {
		return nil
	}
	return &Trailer{LineNumber: t.LineNumber}
}

// Clone returns a deep copy of the record. The Entity field is
// deep-copied based on its concrete type. Returns nil if r is nil.
func (r *Record) Clone() *Record {
	if r == nil {
		return nil
	}

	return &Record{
		XRef:       r.XRef,
		Type:       r.Type,
		Value:      r.Value,
		LineNumber: r.LineNumber,
		Entity:     cloneEntity(r.Entity),
		Tags:       CloneTags(r.Tags),
	}
}

// Clone returns a deep copy of the tag. Returns nil if t is nil.
func (t *Tag) Clone() *Tag {
	if t == nil {
		return nil
	}
	return &Tag{
		Level:      t.Level,
		Tag:        t.Tag,
		Value:      t.Value,
		XRef:       t.XRef,
		LineNumber: t.LineNumber,
	}
}

// Clone returns a deep copy of the individual. Returns nil if i is nil.
//
//nolint:gocyclo // Individual has many optional fields requiring nil checks for safe deep copy
func (i *Individual) Clone() *Individual {
	if i == nil {
		return nil
	}

	copied := &Individual{
		XRef:              i.XRef,
		Restriction:       i.Restriction,
		Sex:               i.Sex,
		SexDetail:         cloneSexDetail(i.SexDetail),
		ChildInFamilies:   cloneFamilyLinks(i.ChildInFamilies),
		SpouseInFamilies:  cloneFamilyLinks(i.SpouseInFamilies),
		NoteXRefs:         cloneStringSlice(i.NoteXRefs),
		InlineNotes:       cloneStringSlice(i.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(i.InlineNoteDetails),
		Aliases:           clonePointerSlice(i.Aliases),
		AliasTags:         cloneTagLists(i.AliasTags),
		RefNumbers:        cloneRefNumbers(i.RefNumbers),
		RefNumberTags:     cloneTagLists(i.RefNumberTags),
		UIDs:              cloneStringSlice(i.UIDs),
		FamilySearchID:    i.FamilySearchID,
		ExternalIDs:       cloneExternalIDs(i.ExternalIDs),
		ExternalIDTags:    cloneTagLists(i.ExternalIDTags),

		AncestorInterestXRefs:   cloneStringSlice(i.AncestorInterestXRefs),
		DescendantInterestXRefs: cloneStringSlice(i.DescendantInterestXRefs),
	}

	if i.Names != nil {
		copied.Names = make([]*PersonalName, len(i.Names))
		for k, name := range i.Names {
			copied.Names[k] = clonePersonalName(name)
		}
	}

	if i.Events != nil {
		copied.Events = make([]*Event, len(i.Events))
		for k, event := range i.Events {
			copied.Events[k] = cloneEvent(event)
		}
	}

	if i.Attributes != nil {
		copied.Attributes = make([]*Attribute, len(i.Attributes))
		for k, attr := range i.Attributes {
			copied.Attributes[k] = cloneAttribute(attr)
		}
	}

	if i.Associations != nil {
		copied.Associations = make([]*Association, len(i.Associations))
		for k, assoc := range i.Associations {
			copied.Associations[k] = cloneAssociation(assoc)
		}
	}

	if i.SourceCitations != nil {
		copied.SourceCitations = make([]*SourceCitation, len(i.SourceCitations))
		for k, sc := range i.SourceCitations {
			copied.SourceCitations[k] = cloneSourceCitation(sc)
		}
	}

	if i.Media != nil {
		copied.Media = make([]*MediaLink, len(i.Media))
		for k, media := range i.Media {
			copied.Media[k] = cloneMediaLink(media)
		}
	}

	if i.LDSOrdinances != nil {
		copied.LDSOrdinances = make([]*LDSOrdinance, len(i.LDSOrdinances))
		for k, ord := range i.LDSOrdinances {
			copied.LDSOrdinances[k] = cloneLDSOrdinance(ord)
		}
	}

	copied.ChangeDate = cloneChangeDate(i.ChangeDate)
	copied.CreationDate = cloneChangeDate(i.CreationDate)
	copied.Tags = CloneTags(i.Tags)

	return copied
}

// Clone returns a deep copy of the family. Returns nil if f is nil.
func (f *Family) Clone() *Family {
	if f == nil {
		return nil
	}

	copied := &Family{
		XRef:              f.XRef,
		Restriction:       f.Restriction,
		Husband:           f.Husband,
		HusbandPhrase:     f.HusbandPhrase,
		HusbandTags:       CloneTags(f.HusbandTags),
		Wife:              f.Wife,
		WifePhrase:        f.WifePhrase,
		WifeTags:          CloneTags(f.WifeTags),
		Children:          cloneStringSlice(f.Children),
		ChildLinks:        cloneChildLinks(f.ChildLinks),
		ChildExtensions:   cloneChildExtensions(f.ChildExtensions),
		NoteXRefs:         cloneStringSlice(f.NoteXRefs),
		InlineNotes:       cloneStringSlice(f.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(f.InlineNoteDetails),
		RefNumbers:        cloneRefNumbers(f.RefNumbers),
		RefNumberTags:     cloneTagLists(f.RefNumberTags),
		UIDs:              cloneStringSlice(f.UIDs),
		ExternalIDs:       cloneExternalIDs(f.ExternalIDs),
		ExternalIDTags:    cloneTagLists(f.ExternalIDTags),
	}

	if f.Events != nil {
		copied.Events = make([]*Event, len(f.Events))
		for k, event := range f.Events {
			copied.Events[k] = cloneEvent(event)
		}
	}

	if f.Attributes != nil {
		copied.Attributes = make([]*Attribute, len(f.Attributes))
		for k, attr := range f.Attributes {
			copied.Attributes[k] = cloneAttribute(attr)
		}
	}

	if f.Associations != nil {
		copied.Associations = make([]*Association, len(f.Associations))
		for k, assoc := range f.Associations {
			copied.Associations[k] = cloneAssociation(assoc)
		}
	}

	if f.SourceCitations != nil {
		copied.SourceCitations = make([]*SourceCitation, len(f.SourceCitations))
		for k, sc := range f.SourceCitations {
			copied.SourceCitations[k] = cloneSourceCitation(sc)
		}
	}

	if f.Media != nil {
		copied.Media = make([]*MediaLink, len(f.Media))
		for k, media := range f.Media {
			copied.Media[k] = cloneMediaLink(media)
		}
	}

	if f.LDSOrdinances != nil {
		copied.LDSOrdinances = make([]*LDSOrdinance, len(f.LDSOrdinances))
		for k, ord := range f.LDSOrdinances {
			copied.LDSOrdinances[k] = cloneLDSOrdinance(ord)
		}
	}

	copied.ChangeDate = cloneChangeDate(f.ChangeDate)
	copied.CreationDate = cloneChangeDate(f.CreationDate)
	copied.Tags = CloneTags(f.Tags)

	return copied
}

// Clone returns a deep copy of the source. Returns nil if s is nil.
func (s *Source) Clone() *Source {
	if s == nil {
		return nil
	}

	copied := &Source{
		XRef:              s.XRef,
		Title:             s.Title,
		Author:            s.Author,
		Publication:       s.Publication,
		TitleTags:         CloneTags(s.TitleTags),
		AuthorTags:        CloneTags(s.AuthorTags),
		PublicationTags:   CloneTags(s.PublicationTags),
		Abbreviation:      s.Abbreviation,
		Text:              s.Text,
		TextMIME:          s.TextMIME,
		TextLanguage:      s.TextLanguage,
		TextTags:          CloneTags(s.TextTags),
		Data:              cloneSourceData(s.Data),
		NoteXRefs:         cloneStringSlice(s.NoteXRefs),
		InlineNotes:       cloneStringSlice(s.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(s.InlineNoteDetails),
		RefNumbers:        cloneRefNumbers(s.RefNumbers),
		RefNumberTags:     cloneTagLists(s.RefNumberTags),
		UIDs:              cloneStringSlice(s.UIDs),
		ExternalIDs:       cloneExternalIDs(s.ExternalIDs),
		ExternalIDTags:    cloneTagLists(s.ExternalIDTags),
	}

	if s.RepositoryLinks != nil {
		copied.RepositoryLinks = make([]*SourceRepositoryLink, len(s.RepositoryLinks))
		for k, link := range s.RepositoryLinks {
			copied.RepositoryLinks[k] = cloneSourceRepositoryLink(link)
		}
	}

	if s.Media != nil {
		copied.Media = make([]*MediaLink, len(s.Media))
		for k, media := range s.Media {
			copied.Media[k] = cloneMediaLink(media)
		}
	}

	copied.ChangeDate = cloneChangeDate(s.ChangeDate)
	copied.CreationDate = cloneChangeDate(s.CreationDate)
	copied.Tags = CloneTags(s.Tags)

	return copied
}

// Clone returns a deep copy of the repository. Returns nil if r is nil.
func (r *Repository) Clone() *Repository {
	if r == nil {
		return nil
	}

	return &Repository{
		XRef:              r.XRef,
		Name:              r.Name,
		Address:           cloneAddress(r.Address),
		AddressTags:       CloneTags(r.AddressTags),
		Phone:             cloneStringSlice(r.Phone),
		Email:             cloneStringSlice(r.Email),
		Fax:               cloneStringSlice(r.Fax),
		Website:           cloneStringSlice(r.Website),
		NoteXRefs:         cloneStringSlice(r.NoteXRefs),
		InlineNotes:       cloneStringSlice(r.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(r.InlineNoteDetails),
		ChangeDate:        cloneChangeDate(r.ChangeDate),
		CreationDate:      cloneChangeDate(r.CreationDate),
		RefNumbers:        cloneRefNumbers(r.RefNumbers),
		RefNumberTags:     cloneTagLists(r.RefNumberTags),
		UIDs:              cloneStringSlice(r.UIDs),
		ExternalIDs:       cloneExternalIDs(r.ExternalIDs),
		ExternalIDTags:    cloneTagLists(r.ExternalIDTags),
		Tags:              CloneTags(r.Tags),
	}
}

// cloneSourceData returns a deep copy of a source record's DATA structure.
// Returns nil if d is nil.
func cloneSourceData(d *SourceData) *SourceData {
	if d == nil {
		return nil
	}

	copied := &SourceData{
		Agency:            d.Agency,
		NoteXRefs:         cloneStringSlice(d.NoteXRefs),
		InlineNotes:       cloneStringSlice(d.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(d.InlineNoteDetails),
		EventTags:         cloneTagLists(d.EventTags),
		EventDateTags:     cloneTagLists(d.EventDateTags),
		Tags:              CloneTags(d.Tags),
	}

	if d.Events != nil {
		copied.Events = make([]*SourceDataEvent, len(d.Events))
		for k, ev := range d.Events {
			if ev == nil {
				continue
			}
			copied.Events[k] = &SourceDataEvent{
				Types:       ev.Types,
				Date:        ev.Date,
				DatePhrase:  ev.DatePhrase,
				PlaceDetail: clonePlaceDetail(ev.PlaceDetail),
			}
		}
	}

	return copied
}

// cloneSourceRepositoryLink returns a deep copy of a SourceRepositoryLink.
// Returns nil if link is nil.
func cloneSourceRepositoryLink(link *SourceRepositoryLink) *SourceRepositoryLink {
	if link == nil {
		return nil
	}

	copied := &SourceRepositoryLink{
		XRef:              link.XRef,
		NoteXRefs:         cloneStringSlice(link.NoteXRefs),
		InlineNotes:       cloneStringSlice(link.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(link.InlineNoteDetails),
		CallNumberTags:    cloneTagLists(link.CallNumberTags),
		Tags:              CloneTags(link.Tags),

		CallNumberMediaTypeTags: cloneTagLists(link.CallNumberMediaTypeTags),
	}

	if link.Inline != nil {
		copied.Inline = &InlineRepository{Name: link.Inline.Name}
	}

	if link.CallNumbers != nil {
		copied.CallNumbers = make([]*CallNumber, len(link.CallNumbers))
		for k, caln := range link.CallNumbers {
			if caln != nil {
				cp := *caln
				copied.CallNumbers[k] = &cp
			}
		}
	}

	return copied
}

// Clone returns a deep copy of the note. Returns nil if n is nil.
func (n *Note) Clone() *Note {
	if n == nil {
		return nil
	}

	copied := &Note{
		XRef:           n.XRef,
		Text:           n.Text,
		ChangeDate:     cloneChangeDate(n.ChangeDate),
		RefNumbers:     cloneRefNumbers(n.RefNumbers),
		RefNumberTags:  cloneTagLists(n.RefNumberTags),
		UIDs:           cloneStringSlice(n.UIDs),
		ExternalIDs:    cloneExternalIDs(n.ExternalIDs),
		ExternalIDTags: cloneTagLists(n.ExternalIDTags),
		Tags:           CloneTags(n.Tags),
	}

	if n.SourceCitations != nil {
		copied.SourceCitations = make([]*SourceCitation, len(n.SourceCitations))
		for k, sc := range n.SourceCitations {
			copied.SourceCitations[k] = cloneSourceCitation(sc)
		}
	}

	return copied
}

// Clone returns a deep copy of the media object. Returns nil if m is nil.
func (m *MediaObject) Clone() *MediaObject {
	if m == nil {
		return nil
	}

	copied := &MediaObject{
		XRef:              m.XRef,
		Blob:              m.Blob,
		BlobTags:          CloneTags(m.BlobTags),
		Form:              m.Form,
		Title:             m.Title,
		NoteXRefs:         cloneStringSlice(m.NoteXRefs),
		InlineNotes:       cloneStringSlice(m.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(m.InlineNoteDetails),
		SharedNoteXRefs:   cloneStringSlice(m.SharedNoteXRefs),
		RefNumbers:        cloneRefNumbers(m.RefNumbers),
		RefNumberTags:     cloneTagLists(m.RefNumberTags),
		Restriction:       m.Restriction,
		UIDs:              cloneStringSlice(m.UIDs),
		ExternalIDs:       cloneExternalIDs(m.ExternalIDs),
		ExternalIDTags:    cloneTagLists(m.ExternalIDTags),
	}

	if m.Files != nil {
		copied.Files = make([]*MediaFile, len(m.Files))
		for k, f := range m.Files {
			copied.Files[k] = cloneMediaFile(f)
		}
	}

	if m.SourceCitations != nil {
		copied.SourceCitations = make([]*SourceCitation, len(m.SourceCitations))
		for k, sc := range m.SourceCitations {
			copied.SourceCitations[k] = cloneSourceCitation(sc)
		}
	}

	copied.ChangeDate = cloneChangeDate(m.ChangeDate)
	copied.CreationDate = cloneChangeDate(m.CreationDate)
	copied.Tags = CloneTags(m.Tags)

	return copied
}

// Clone returns a deep copy of the submitter. Returns nil if s is nil.
func (s *Submitter) Clone() *Submitter {
	if s == nil {
		return nil
	}

	copied := &Submitter{
		XRef:              s.XRef,
		Name:              s.Name,
		Address:           cloneAddress(s.Address),
		AddressTags:       CloneTags(s.AddressTags),
		Phone:             cloneStringSlice(s.Phone),
		Email:             cloneStringSlice(s.Email),
		Fax:               cloneStringSlice(s.Fax),
		Website:           cloneStringSlice(s.Website),
		Language:          cloneStringSlice(s.Language),
		NoteXRefs:         cloneStringSlice(s.NoteXRefs),
		InlineNotes:       cloneStringSlice(s.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(s.InlineNoteDetails),
		ChangeDate:        cloneChangeDate(s.ChangeDate),
		CreationDate:      cloneChangeDate(s.CreationDate),
		RefNumbers:        cloneRefNumbers(s.RefNumbers),
		RefNumberTags:     cloneTagLists(s.RefNumberTags),
		UIDs:              cloneStringSlice(s.UIDs),
		ExternalIDs:       cloneExternalIDs(s.ExternalIDs),
		ExternalIDTags:    cloneTagLists(s.ExternalIDTags),
		Tags:              CloneTags(s.Tags),
	}
	if s.Media != nil {
		copied.Media = make([]*MediaLink, len(s.Media))
		for k, media := range s.Media {
			copied.Media[k] = cloneMediaLink(media)
		}
	}
	return copied
}

// Clone returns a deep copy of the submission. Returns nil if s is nil.
func (s *Submission) Clone() *Submission {
	if s == nil {
		return nil
	}

	return &Submission{
		XRef:                  s.XRef,
		SubmitterXRef:         s.SubmitterXRef,
		FamilyFileName:        s.FamilyFileName,
		TempleCode:            s.TempleCode,
		AncestorGenerations:   s.AncestorGenerations,
		DescendantGenerations: s.DescendantGenerations,
		OrdinanceProcessFlag:  s.OrdinanceProcessFlag,
		AutomatedRecordID:     s.AutomatedRecordID,
		NoteXRefs:             cloneStringSlice(s.NoteXRefs),
		InlineNotes:           cloneStringSlice(s.InlineNotes),
		ChangeDate:            cloneChangeDate(s.ChangeDate),
		Tags:                  CloneTags(s.Tags),
	}
}

// Clone returns a deep copy of the shared note. Returns nil if s is nil.
func (s *SharedNote) Clone() *SharedNote {
	if s == nil {
		return nil
	}

	copied := &SharedNote{
		XRef:     s.XRef,
		Text:     s.Text,
		MIME:     s.MIME,
		Language: s.Language,
	}

	copied.Translations = cloneSharedNoteTranslations(s.Translations)
	copied.TranslationTags = cloneTagLists(s.TranslationTags)

	if s.SourceCitations != nil {
		copied.SourceCitations = make([]*SourceCitation, len(s.SourceCitations))
		for k, sc := range s.SourceCitations {
			copied.SourceCitations[k] = cloneSourceCitation(sc)
		}
	}

	copied.ExternalIDs = cloneExternalIDs(s.ExternalIDs)
	copied.ExternalIDTags = cloneTagLists(s.ExternalIDTags)
	copied.ChangeDate = cloneChangeDate(s.ChangeDate)
	copied.CreationDate = cloneChangeDate(s.CreationDate)
	copied.RefNumbers = cloneRefNumbers(s.RefNumbers)
	copied.RefNumberTags = cloneTagLists(s.RefNumberTags)
	copied.UIDs = cloneStringSlice(s.UIDs)
	copied.Tags = CloneTags(s.Tags)

	return copied
}

// cloneEntity returns a deep copy of a record's Entity field. Unknown
// entity types are returned as-is (shallow copy).
func cloneEntity(entity interface{}) interface{} {
	if entity == nil {
		return nil
	}

	switch e := entity.(type) {
	case *Individual:
		return e.Clone()
	case *Family:
		return e.Clone()
	case *Source:
		return e.Clone()
	case *Repository:
		return e.Clone()
	case *Note:
		return e.Clone()
	case *MediaObject:
		return e.Clone()
	case *Submitter:
		return e.Clone()
	case *Submission:
		return e.Clone()
	case *SharedNote:
		return e.Clone()
	default:
		return entity
	}
}

// CloneTags returns a deep copy of a slice of tags. Returns nil if tags is nil.
// Each element is duplicated via Tag.Clone, so the result shares no
// pointers with the input.
func CloneTags(tags []*Tag) []*Tag {
	if tags == nil {
		return nil
	}
	copied := make([]*Tag, len(tags))
	for i, tag := range tags {
		copied[i] = tag.Clone()
	}
	return copied
}

// cloneTagLists returns a deep copy of an index-aligned holder of extension
// subtags, such as RefNumberTags, keeping each entry's index, nil ones too.
// Returns nil if lists is nil.
func cloneTagLists(lists [][]*Tag) [][]*Tag {
	if lists == nil {
		return nil
	}
	copied := make([][]*Tag, len(lists))
	for i, tags := range lists {
		copied[i] = CloneTags(tags)
	}
	return copied
}

func cloneSchemaDefinition(s *SchemaDefinition) *SchemaDefinition {
	if s == nil {
		return nil
	}
	copied := &SchemaDefinition{}
	if s.TagMappings != nil {
		copied.TagMappings = make(map[string]string, len(s.TagMappings))
		for k, v := range s.TagMappings {
			copied.TagMappings[k] = v
		}
	}
	return copied
}

func clonePersonalName(n *PersonalName) *PersonalName {
	if n == nil {
		return nil
	}

	copied := &PersonalName{
		Full:              n.Full,
		Given:             n.Given,
		Surname:           n.Surname,
		Prefix:            n.Prefix,
		Suffix:            n.Suffix,
		Nickname:          n.Nickname,
		SurnamePrefix:     n.SurnamePrefix,
		MarriedName:       n.MarriedName,
		Type:              n.Type,
		TypePhrase:        n.TypePhrase,
		TypeTags:          CloneTags(n.TypeTags),
		NoteXRefs:         cloneStringSlice(n.NoteXRefs),
		InlineNotes:       cloneStringSlice(n.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(n.InlineNoteDetails),
		Tags:              CloneTags(n.Tags),
	}

	copied.AdditionalGiven = cloneStringSlice(n.AdditionalGiven)
	copied.AdditionalSurnames = cloneStringSlice(n.AdditionalSurnames)
	copied.AdditionalPrefixes = cloneStringSlice(n.AdditionalPrefixes)
	copied.AdditionalSuffixes = cloneStringSlice(n.AdditionalSuffixes)
	copied.AdditionalNicknames = cloneStringSlice(n.AdditionalNicknames)
	copied.AdditionalSurnamePrefixes = cloneStringSlice(n.AdditionalSurnamePrefixes)

	if n.Transliterations != nil {
		copied.Transliterations = make([]*Transliteration, len(n.Transliterations))
		for i, t := range n.Transliterations {
			copied.Transliterations[i] = cloneTransliteration(t)
		}
	}

	copied.TransliterationTags = cloneTagLists(n.TransliterationTags)
	copied.Phonetic = cloneNameVariations(n.Phonetic)
	copied.PhoneticTags = cloneTagLists(n.PhoneticTags)
	copied.Romanized = cloneNameVariations(n.Romanized)
	copied.RomanizedTags = cloneTagLists(n.RomanizedTags)

	if n.SourceCitations != nil {
		copied.SourceCitations = make([]*SourceCitation, len(n.SourceCitations))
		for i, sc := range n.SourceCitations {
			copied.SourceCitations[i] = cloneSourceCitation(sc)
		}
	}

	return copied
}

func cloneTransliteration(t *Transliteration) *Transliteration {
	if t == nil {
		return nil
	}
	return &Transliteration{
		Value:         t.Value,
		Language:      t.Language,
		Given:         t.Given,
		Surname:       t.Surname,
		Prefix:        t.Prefix,
		Suffix:        t.Suffix,
		Nickname:      t.Nickname,
		SurnamePrefix: t.SurnamePrefix,
	}
}

func cloneNameVariations(vs []*NameVariation) []*NameVariation {
	if vs == nil {
		return nil
	}
	copied := make([]*NameVariation, len(vs))
	for i, v := range vs {
		if v != nil {
			c := *v // all fields are strings
			copied[i] = &c
		}
	}
	return copied
}

// cloneSexDetail returns a deep copy of the substructures under SEX.
func cloneSexDetail(d *SexDetail) *SexDetail {
	if d == nil {
		return nil
	}
	copied := &SexDetail{
		Phrase:      d.Phrase,
		NoteXRefs:   cloneStringSlice(d.NoteXRefs),
		InlineNotes: cloneStringSlice(d.InlineNotes),
	}
	if d.SourceCitations != nil {
		copied.SourceCitations = make([]*SourceCitation, len(d.SourceCitations))
		for i, sc := range d.SourceCitations {
			copied.SourceCitations[i] = cloneSourceCitation(sc)
		}
	}
	return copied
}

func cloneAssociation(a *Association) *Association {
	if a == nil {
		return nil
	}

	copied := &Association{
		IndividualXRef:    a.IndividualXRef,
		Role:              a.Role,
		RolePhrase:        a.RolePhrase,
		RoleTags:          CloneTags(a.RoleTags),
		RecordType:        a.RecordType,
		Phrase:            a.Phrase,
		NoteXRefs:         cloneStringSlice(a.NoteXRefs),
		InlineNotes:       cloneStringSlice(a.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(a.InlineNoteDetails),
		Tags:              CloneTags(a.Tags),
	}

	if a.SourceCitations != nil {
		copied.SourceCitations = make([]*SourceCitation, len(a.SourceCitations))
		for i, sc := range a.SourceCitations {
			copied.SourceCitations[i] = cloneSourceCitation(sc)
		}
	}

	return copied
}

func cloneEvent(e *Event) *Event {
	if e == nil {
		return nil
	}

	copied := &Event{
		Type:                 e.Type,
		Date:                 e.Date,
		DateTime:             e.DateTime,
		DateTags:             CloneTags(e.DateTags),
		Description:          e.Description,
		EventTypeDetail:      e.EventTypeDetail,
		Cause:                e.Cause,
		Age:                  e.Age,
		AgePhrase:            e.AgePhrase,
		AgeTags:              CloneTags(e.AgeTags),
		HusbandAge:           e.HusbandAge,
		HusbandAgePhrase:     e.HusbandAgePhrase,
		HusbandTags:          CloneTags(e.HusbandTags),
		HusbandAgeTags:       CloneTags(e.HusbandAgeTags),
		WifeAge:              e.WifeAge,
		WifeAgePhrase:        e.WifeAgePhrase,
		WifeTags:             CloneTags(e.WifeTags),
		WifeAgeTags:          CloneTags(e.WifeAgeTags),
		Agency:               e.Agency,
		ReligiousAffiliation: e.ReligiousAffiliation,
		Restriction:          e.Restriction,
		UIDs:                 cloneStringSlice(e.UIDs),
		SortDate:             e.SortDate,
		SortDateTime:         e.SortDateTime,
		SortDatePhrase:       e.SortDatePhrase,
		SortDateTags:         CloneTags(e.SortDateTags),
		FamilyXRef:           e.FamilyXRef,
		AdoptedBy:            e.AdoptedBy,
		AdoptedByPhrase:      e.AdoptedByPhrase,
		FamilyXRefTags:       CloneTags(e.FamilyXRefTags),
		AdoptedByTags:        CloneTags(e.AdoptedByTags),
		IsNegative:           e.IsNegative,
		Occurred:             e.Occurred,
		NoteXRefs:            cloneStringSlice(e.NoteXRefs),
		InlineNotes:          cloneStringSlice(e.InlineNotes),
		InlineNoteDetails:    cloneInlineNoteDetails(e.InlineNoteDetails),
		Phone:                cloneStringSlice(e.Phone),
		Email:                cloneStringSlice(e.Email),
		Fax:                  cloneStringSlice(e.Fax),
		Website:              cloneStringSlice(e.Website),
		LineNumber:           e.LineNumber,
		Tags:                 CloneTags(e.Tags),
	}

	copied.ParsedDate = cloneDate(e.ParsedDate)
	copied.PlaceDetail = clonePlaceDetail(e.PlaceDetail)
	copied.Address = cloneAddress(e.Address)
	copied.AddressTags = CloneTags(e.AddressTags)

	if e.SourceCitations != nil {
		copied.SourceCitations = make([]*SourceCitation, len(e.SourceCitations))
		for i, sc := range e.SourceCitations {
			copied.SourceCitations[i] = cloneSourceCitation(sc)
		}
	}

	if e.Media != nil {
		copied.Media = make([]*MediaLink, len(e.Media))
		for i, media := range e.Media {
			copied.Media[i] = cloneMediaLink(media)
		}
	}

	if e.Associations != nil {
		copied.Associations = make([]*Association, len(e.Associations))
		for i, assoc := range e.Associations {
			copied.Associations[i] = cloneAssociation(assoc)
		}
	}

	return copied
}

func cloneAttribute(a *Attribute) *Attribute {
	if a == nil {
		return nil
	}

	copied := &Attribute{
		Type:                 a.Type,
		Value:                a.Value,
		Date:                 a.Date,
		DateTime:             a.DateTime,
		DateTags:             CloneTags(a.DateTags),
		TypeDetail:           a.TypeDetail,
		Cause:                a.Cause,
		Age:                  a.Age,
		AgePhrase:            a.AgePhrase,
		AgeTags:              CloneTags(a.AgeTags),
		HusbandAge:           a.HusbandAge,
		HusbandAgePhrase:     a.HusbandAgePhrase,
		HusbandTags:          CloneTags(a.HusbandTags),
		HusbandAgeTags:       CloneTags(a.HusbandAgeTags),
		WifeAge:              a.WifeAge,
		WifeAgePhrase:        a.WifeAgePhrase,
		WifeTags:             CloneTags(a.WifeTags),
		WifeAgeTags:          CloneTags(a.WifeAgeTags),
		Agency:               a.Agency,
		ReligiousAffiliation: a.ReligiousAffiliation,
		Restriction:          a.Restriction,
		UIDs:                 cloneStringSlice(a.UIDs),
		SortDate:             a.SortDate,
		SortDateTime:         a.SortDateTime,
		SortDatePhrase:       a.SortDatePhrase,
		SortDateTags:         CloneTags(a.SortDateTags),
		NoteXRefs:            cloneStringSlice(a.NoteXRefs),
		InlineNotes:          cloneStringSlice(a.InlineNotes),
		InlineNoteDetails:    cloneInlineNoteDetails(a.InlineNoteDetails),
		Phone:                cloneStringSlice(a.Phone),
		Email:                cloneStringSlice(a.Email),
		Fax:                  cloneStringSlice(a.Fax),
		Website:              cloneStringSlice(a.Website),
		LineNumber:           a.LineNumber,
		ParsedDate:           cloneDate(a.ParsedDate),
		PlaceDetail:          clonePlaceDetail(a.PlaceDetail),
		Address:              cloneAddress(a.Address),
		AddressTags:          CloneTags(a.AddressTags),
		Tags:                 CloneTags(a.Tags),
	}

	if a.SourceCitations != nil {
		copied.SourceCitations = make([]*SourceCitation, len(a.SourceCitations))
		for i, sc := range a.SourceCitations {
			copied.SourceCitations[i] = cloneSourceCitation(sc)
		}
	}

	if a.Media != nil {
		copied.Media = make([]*MediaLink, len(a.Media))
		for i, media := range a.Media {
			copied.Media[i] = cloneMediaLink(media)
		}
	}

	if a.Associations != nil {
		copied.Associations = make([]*Association, len(a.Associations))
		for i, assoc := range a.Associations {
			copied.Associations[i] = cloneAssociation(assoc)
		}
	}

	return copied
}

func cloneDate(d *Date) *Date {
	if d == nil {
		return nil
	}

	copied := &Date{
		Original:        d.Original,
		Day:             d.Day,
		Month:           d.Month,
		Year:            d.Year,
		Modifier:        d.Modifier,
		Calendar:        d.Calendar,
		CalendarTag:     d.CalendarTag,
		MonthTag:        d.MonthTag,
		EpochTag:        d.EpochTag,
		IsBC:            d.IsBC,
		DualYear:        d.DualYear,
		Phrase:          d.Phrase,
		IsPhrase:        d.IsPhrase,
		IsInterpreted:   d.IsInterpreted,
		InterpretedFrom: d.InterpretedFrom,
	}
	copied.EndDate = cloneDate(d.EndDate)
	return copied
}

func clonePlaceDetail(p *PlaceDetail) *PlaceDetail {
	if p == nil {
		return nil
	}

	copied := &PlaceDetail{
		Name:              p.Name,
		Form:              p.Form,
		Language:          p.Language,
		Translations:      clonePointerSlice(p.Translations),
		TranslationTags:   cloneTagLists(p.TranslationTags),
		Phonetic:          clonePointerSlice(p.Phonetic),
		PhoneticTags:      cloneTagLists(p.PhoneticTags),
		Romanized:         clonePointerSlice(p.Romanized),
		RomanizedTags:     cloneTagLists(p.RomanizedTags),
		CoordinatesTags:   CloneTags(p.CoordinatesTags),
		ExternalIDs:       cloneExternalIDs(p.ExternalIDs),
		ExternalIDTags:    cloneTagLists(p.ExternalIDTags),
		NoteXRefs:         cloneStringSlice(p.NoteXRefs),
		InlineNotes:       cloneStringSlice(p.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(p.InlineNoteDetails),
		Tags:              CloneTags(p.Tags),
	}

	if p.Coordinates != nil {
		copied.Coordinates = &Coordinates{
			Latitude:  p.Coordinates.Latitude,
			Longitude: p.Coordinates.Longitude,
		}
	}

	return copied
}

// clonePointerSlice returns a copy of s whose elements are shallow copies of
// the originals, keeping nil elements nil, for an element type whose fields
// are all values. Returns nil if s is nil.
func clonePointerSlice[T any](s []*T) []*T {
	if s == nil {
		return nil
	}
	copied := make([]*T, len(s))
	for i, v := range s {
		if v != nil {
			c := *v
			copied[i] = &c
		}
	}
	return copied
}

func cloneAddress(a *Address) *Address {
	if a == nil {
		return nil
	}
	copied := *a
	return &copied
}

func cloneSourceCitation(sc *SourceCitation) *SourceCitation {
	if sc == nil {
		return nil
	}

	copied := &SourceCitation{
		SourceXRef:        sc.SourceXRef,
		InlineText:        sc.InlineText,
		Text:              cloneStringSlice(sc.Text),
		TextTags:          cloneTagLists(sc.TextTags),
		Page:              sc.Page,
		NoteXRefs:         cloneStringSlice(sc.NoteXRefs),
		InlineNotes:       cloneStringSlice(sc.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(sc.InlineNoteDetails),
		EventTags:         CloneTags(sc.EventTags),
		EventRoleTags:     CloneTags(sc.EventRoleTags),
		Tags:              CloneTags(sc.Tags),
	}

	// Deep-copy the pointer so a mutation through the copy cannot reach the
	// original.
	if sc.Quality != nil {
		quality := *sc.Quality
		copied.Quality = &quality
	}

	if sc.Data != nil {
		copied.Data = &SourceCitationData{
			Date:       sc.Data.Date,
			Time:       sc.Data.Time,
			DatePhrase: sc.Data.DatePhrase,
			DateTags:   CloneTags(sc.Data.DateTags),
			Tags:       CloneTags(sc.Data.Tags),
		}
		if sc.Data.Text != nil {
			copied.Data.Text = make([]*SourceText, len(sc.Data.Text))
			for k, t := range sc.Data.Text {
				if t == nil {
					continue
				}
				text := *t
				copied.Data.Text[k] = &text
			}
		}
		copied.Data.TextTags = cloneTagLists(sc.Data.TextTags)
	}

	if sc.Event != nil {
		event := *sc.Event
		copied.Event = &event
	}

	if sc.Media != nil {
		copied.Media = make([]*MediaLink, len(sc.Media))
		for k, media := range sc.Media {
			copied.Media[k] = cloneMediaLink(media)
		}
	}

	if sc.AncestryAPID != nil {
		copied.AncestryAPID = cloneAncestryAPID(sc.AncestryAPID)
	}
	if sc.AdditionalAncestryAPIDs != nil {
		copied.AdditionalAncestryAPIDs = make([]*AncestryAPID, len(sc.AdditionalAncestryAPIDs))
		for k, apid := range sc.AdditionalAncestryAPIDs {
			copied.AdditionalAncestryAPIDs[k] = cloneAncestryAPID(apid)
		}
	}

	return copied
}

func cloneAncestryAPID(apid *AncestryAPID) *AncestryAPID {
	if apid == nil {
		return nil
	}
	return &AncestryAPID{
		Raw:      apid.Raw,
		Database: apid.Database,
		Record:   apid.Record,
	}
}

func cloneMediaLink(ml *MediaLink) *MediaLink {
	if ml == nil {
		return nil
	}

	copied := &MediaLink{
		MediaXRef:         ml.MediaXRef,
		NoteXRefs:         cloneStringSlice(ml.NoteXRefs),
		InlineNotes:       cloneStringSlice(ml.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(ml.InlineNoteDetails),
		Title:             ml.Title,
		CropTags:          CloneTags(ml.CropTags),
		Tags:              CloneTags(ml.Tags),
	}

	if ml.Crop != nil {
		copied.Crop = &CropRegion{
			Height: ml.Crop.Height,
			Left:   ml.Crop.Left,
			Top:    ml.Crop.Top,
			Width:  ml.Crop.Width,
		}
	}

	if ml.Files != nil {
		copied.Files = make([]*MediaFile, len(ml.Files))
		for k, f := range ml.Files {
			copied.Files[k] = cloneMediaFile(f)
		}
	}

	return copied
}

func cloneMediaFile(mf *MediaFile) *MediaFile {
	if mf == nil {
		return nil
	}

	copied := &MediaFile{
		FileRef:         mf.FileRef,
		Form:            mf.Form,
		FormTags:        CloneTags(mf.FormTags),
		MediaType:       mf.MediaType,
		MediaPhrase:     mf.MediaPhrase,
		MediaTypeTags:   CloneTags(mf.MediaTypeTags),
		Title:           mf.Title,
		TranslationTags: cloneTagLists(mf.TranslationTags),
		Tags:            CloneTags(mf.Tags),
	}

	if mf.Translations != nil {
		copied.Translations = make([]*MediaTranslation, len(mf.Translations))
		for i, t := range mf.Translations {
			if t == nil {
				continue
			}
			copied.Translations[i] = &MediaTranslation{
				FileRef: t.FileRef,
				Form:    t.Form,
			}
		}
	}

	return copied
}

func cloneLDSOrdinance(ord *LDSOrdinance) *LDSOrdinance {
	if ord == nil {
		return nil
	}
	return &LDSOrdinance{
		Type:              ord.Type,
		Date:              ord.Date,
		ParsedDate:        cloneDate(ord.ParsedDate),
		DateTime:          ord.DateTime,
		DateTags:          CloneTags(ord.DateTags),
		Temple:            ord.Temple,
		Place:             ord.Place,
		PlaceDetail:       clonePlaceDetail(ord.PlaceDetail),
		Status:            ord.Status,
		StatusDate:        ord.StatusDate,
		StatusTime:        ord.StatusTime,
		StatusTags:        CloneTags(ord.StatusTags),
		StatusDateTags:    CloneTags(ord.StatusDateTags),
		FamilyXRef:        ord.FamilyXRef,
		NoteXRefs:         cloneStringSlice(ord.NoteXRefs),
		InlineNotes:       cloneStringSlice(ord.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(ord.InlineNoteDetails),

		SourceCitations: cloneSourceCitations(ord.SourceCitations),
		Tags:            CloneTags(ord.Tags),
	}
}

// cloneSourceCitations returns a deep copy of a citation slice, keeping nil
// elements nil. Returns nil if s is nil.
func cloneSourceCitations(s []*SourceCitation) []*SourceCitation {
	if s == nil {
		return nil
	}
	copied := make([]*SourceCitation, len(s))
	for i, sc := range s {
		copied[i] = cloneSourceCitation(sc)
	}
	return copied
}

func cloneChangeDate(cd *ChangeDate) *ChangeDate {
	if cd == nil {
		return nil
	}
	return &ChangeDate{
		Date:              cd.Date,
		Time:              cd.Time,
		DateTags:          CloneTags(cd.DateTags),
		NoteXRefs:         cloneStringSlice(cd.NoteXRefs),
		InlineNotes:       cloneStringSlice(cd.InlineNotes),
		InlineNoteDetails: cloneInlineNoteDetails(cd.InlineNoteDetails),
		Tags:              CloneTags(cd.Tags),
	}
}

func cloneExternalID(ext *ExternalID) *ExternalID {
	if ext == nil {
		return nil
	}
	return &ExternalID{
		Value: ext.Value,
		Type:  ext.Type,
	}
}

// cloneExternalIDs returns a deep copy of a slice of external IDs.
// Returns nil if exts is nil.
func cloneExternalIDs(exts []*ExternalID) []*ExternalID {
	if exts == nil {
		return nil
	}
	copied := make([]*ExternalID, len(exts))
	for i, ext := range exts {
		copied[i] = cloneExternalID(ext)
	}
	return copied
}

func cloneFamilyLinks(links []FamilyLink) []FamilyLink {
	if links == nil {
		return nil
	}
	copied := make([]FamilyLink, len(links))
	for i := range links {
		link := &links[i]
		copied[i] = FamilyLink{
			FamilyXRef:        link.FamilyXRef,
			Pedigree:          link.Pedigree,
			PedigreePhrase:    link.PedigreePhrase,
			PedigreeTags:      CloneTags(link.PedigreeTags),
			Status:            link.Status,
			StatusPhrase:      link.StatusPhrase,
			StatusTags:        CloneTags(link.StatusTags),
			NoteXRefs:         cloneStringSlice(link.NoteXRefs),
			InlineNotes:       cloneStringSlice(link.InlineNotes),
			InlineNoteDetails: cloneInlineNoteDetails(link.InlineNoteDetails),
			Tags:              CloneTags(link.Tags),
		}
	}
	return copied
}

// cloneChildLinks returns a copy of s. ChildLink holds only strings, so a
// shallow element copy is a deep copy.
func cloneChildLinks(s []ChildLink) []ChildLink {
	if s == nil {
		return nil
	}
	copied := make([]ChildLink, len(s))
	copy(copied, s)
	return copied
}

// cloneChildExtensions returns a deep copy of s, its Tags included.
func cloneChildExtensions(s []ChildExtension) []ChildExtension {
	if s == nil {
		return nil
	}
	copied := make([]ChildExtension, len(s))
	for i, ext := range s {
		copied[i] = ChildExtension{XRef: ext.XRef, Tags: CloneTags(ext.Tags)}
	}
	return copied
}

// cloneRefNumbers returns a copy of s. RefNumber holds only strings, so a
// shallow element copy is a deep copy.
func cloneRefNumbers(s []RefNumber) []RefNumber {
	if s == nil {
		return nil
	}
	copied := make([]RefNumber, len(s))
	copy(copied, s)
	return copied
}

func cloneStringSlice(s []string) []string {
	if s == nil {
		return nil
	}
	copied := make([]string, len(s))
	copy(copied, s)
	return copied
}

// cloneSharedNoteTranslations returns a deep copy of a translation slice,
// keeping nil elements nil. Returns nil if trans is nil.
func cloneSharedNoteTranslations(trans []*SharedNoteTranslation) []*SharedNoteTranslation {
	if trans == nil {
		return nil
	}
	copied := make([]*SharedNoteTranslation, len(trans))
	for k, t := range trans {
		if t == nil {
			continue
		}
		tran := *t
		copied[k] = &tran
	}
	return copied
}

// cloneInlineNoteDetails returns a deep copy of an inline-note detail slice,
// keeping nil elements nil. Returns nil if details is nil.
func cloneInlineNoteDetails(details []*InlineNoteDetail) []*InlineNoteDetail {
	if details == nil {
		return nil
	}
	copied := make([]*InlineNoteDetail, len(details))
	for k, d := range details {
		if d == nil {
			continue
		}
		copied[k] = &InlineNoteDetail{
			MIME:            d.MIME,
			Language:        d.Language,
			Translations:    cloneSharedNoteTranslations(d.Translations),
			TranslationTags: cloneTagLists(d.TranslationTags),
			SourceCitations: cloneSourceCitations(d.SourceCitations),
			Tags:            CloneTags(d.Tags),
		}
	}
	return copied
}
