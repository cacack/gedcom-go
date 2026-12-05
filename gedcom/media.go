package gedcom

// CropRegion defines a subregion of an image to display (GEDCOM 7.0 CROP).
// Used to specify which portion of an image should be displayed when referenced.
type CropRegion struct {
	// Height is the region height in pixels (default: image height - Top)
	Height int `json:",omitempty"`

	// Left is the horizontal position of top-left corner (default 0)
	Left int `json:",omitempty"`

	// Top is the vertical position of top-left corner (default 0)
	Top int `json:",omitempty"`

	// Width is the region width in pixels (default: image width - Left)
	Width int `json:",omitempty"`
}

// MediaFile represents a single file within a multimedia record (GEDCOM 7.0 FILE structure).
// A multimedia object can have multiple files (e.g., high-res and thumbnail versions).
//
// Title and MediaPhrase are free text and may contain "\n", where the file
// continued the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type MediaFile struct {
	// FileRef is the path or URL to the file
	FileRef string `json:",omitempty"`

	// Form is the MIME type (required in GEDCOM 7.0, e.g., "image/jpeg", "video/mp4")
	Form string `json:",omitempty"`

	// FormTags are FORM's extension subtags (a leading underscore), such as
	// the _MTYPE, _STYPE, _SIZE, _WDTH and _HGHT Ancestry writes, each with
	// its subordinate lines, at levels relative to the FORM line: it is
	// level 0, so a direct subtag is level 1. The decoder fills it with copies
	// of the raw lines (a 5.5-layout FORM beside FILE gives its own to each
	// file it fills Form for), and the encoder writes it after FORM's media
	// type, only while Form is non-empty and only when the record is written
	// from its entity; 5.5 output, which writes one FORM per inline link,
	// writes those of the file whose Form it writes. Only level-1 extension
	// tags and their subordinates are written from it.
	FormTags []*Tag `json:",omitempty"`

	// MediaType is the category (MEDI tag; FORM.TYPE in a 5.5.1 multimedia
	// record): AUDIO, BOOK, CARD, ELECTRONIC, PHOTO, VIDEO, etc.
	MediaType string `json:",omitempty"`

	// MediaPhrase is the PHRASE under MEDI (GEDCOM 7.0), typically
	// describing a MEDI OTHER. Written only beneath a MediaType.
	MediaPhrase string `json:",omitempty"`

	// MediaTypeTags are the extension subtags (a leading underscore) of MEDI
	// (TYPE in a 5.5.1 multimedia record), each with its subordinate lines, at
	// levels relative to that line: it is level 0, so a direct subtag is level
	// 1. The decoder fills it with copies of the raw lines, values as written,
	// and the encoder writes it beneath a written MediaType, after its PHRASE,
	// only when the record is written from its entity (#1110). Only level-1
	// extension tags and their subordinates are written from it.
	MediaTypeTags []*Tag `json:",omitempty"`

	// Title is a descriptive title for this file
	Title string `json:",omitempty"`

	// Translations contains alternate versions (transcripts, thumbnails, different formats)
	Translations []*MediaTranslation `json:",omitempty"`

	// TranslationTags are the extension subtags of each TRAN, index-aligned
	// with Translations: TranslationTags[i] belongs to Translations[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	TranslationTags [][]*Tag `json:",omitempty"`

	// Tags are FILE's extension subtags (a leading underscore), each with its
	// subordinate lines, at levels relative to the FILE line: it is level 0, so
	// a direct subtag is level 1. The decoder fills it with copies of the raw
	// lines, values as written, and the encoder writes it after FILE's typed
	// lines, only when the record is written from its entity. Only level-1
	// extension tags and their subordinates are written from it.
	Tags []*Tag `json:",omitempty"`
}

// MediaLink represents a reference to a multimedia object (GEDCOM 7.0 MULTIMEDIA_LINK).
// Used when entities (individuals, families, events) reference media objects.
//
// A link is either a pointer to an OBJE record (MediaXRef set) or, in GEDCOM
// 5.5 and 5.5.1, an inline link that names its files itself (MediaXRef empty,
// Files set). GEDCOM 7.0 has no inline link; see the encoder package for how
// one is written for 7.0 output.
//
// Title is free text and may contain "\n", where the file continued the
// value on a CONT line; see "Multi-line Text" in the package documentation
// and FEATURES.md.
type MediaLink struct {
	// Crop is an optional crop region for images
	Crop *CropRegion `json:",omitempty"`

	// CropTags are CROP's extension subtags (a leading underscore), each with
	// its subordinate lines, at levels relative to the CROP line: it is level
	// 0, so a direct subtag is level 1. CropRegion stays comparable, so they
	// live here (#1111). The decoder fills it with copies of the raw lines,
	// values as written, and the encoder writes it beneath a written Crop,
	// after its typed lines, only when the record is written from its
	// entity. Only level-1 extension tags and their subordinates are written
	// from it.
	CropTags []*Tag `json:",omitempty"`

	// Files are the files of an inline link (GEDCOM 5.5/5.5.1 "OBJE" with no
	// pointer): FILE with its FORM and MEDI (or the record-style TYPE). In the
	// 5.5 layout, where FORM is written beside FILE rather than under it, that
	// FORM fills the Form of each file that has none, or with no FILE is kept
	// in a file with an empty FileRef. Empty on a pointer link; the encoder
	// ignores Files on a link that has a MediaXRef.
	//
	// 5.5 output is lossy: it writes one FORM, the first non-empty Form, and
	// each non-empty FileRef, dropping MediaType, Title and Translations.
	// 5.5.1 and 7.0 output write a file with an empty FileRef as a FILE with
	// no value, under which its FORM is written.
	Files []*MediaFile `json:",omitempty"`

	// MediaXRef is the pointer to the OBJE record (e.g., "@O1@")
	MediaXRef string `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this media link
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Title is an optional title that overrides the FILE's TITL
	Title string `json:",omitempty"`

	// Tags are OBJE's extension subtags (a leading underscore), each with its
	// subordinate lines, at levels relative to the OBJE line: it is level 0, so
	// a direct subtag is level 1. The decoder fills it with copies of the raw
	// lines, values as written, and the encoder writes it after OBJE's typed
	// lines, only when the record is written from its entity. Only level-1
	// extension tags and their subordinates are written from it.
	Tags []*Tag `json:",omitempty"`
}

// MediaObject represents a multimedia record (GEDCOM 7.0 MULTIMEDIA_RECORD).
// This is a top-level record (0 @Xn@ OBJE) that stores the actual media files.
//
// Title and each UIDs entry are free text and may contain "\n", where the
// file continued the value on a CONT line; see "Multi-line Text" in the
// package documentation and FEATURES.md.
type MediaObject struct {
	// ChangeDate is when the record was last modified (CHAN tag)
	ChangeDate *ChangeDate `json:",omitempty"`

	// CreationDate is when the record was created (CREA tag, GEDCOM 7.0)
	CreationDate *ChangeDate `json:",omitempty"`

	// Files contains 1:M file references (required, at least one)
	Files []*MediaFile `json:",omitempty"`

	// Blob is the multimedia data embedded in the record (BLOB, GEDCOM 5.5
	// only; 5.5.1 removed it for FILE): the BLOB line's value, empty in a
	// conforming file, followed by each CONT line's encoded data, joined by
	// "\n", as for any free-text payload. So a BLOB with two CONT lines is
	// "\nline1\nline2"; a BLOB with no data at all, which 5.5 does not
	// allow, reads as empty and is not written. The data is held as
	// written, not decoded. A record
	// written from its entity writes it as BLOB with CONT lines at level 1,
	// after FORM and TITL, for 5.5 output and an unknown version, and drops
	// it for 5.5.1 and 7.0 output (#1112).
	Blob string `json:",omitempty"`

	// BlobTags are BLOB's extension subtags (a leading underscore), each with
	// its subordinate lines, at levels relative to the BLOB line: it is level
	// 0, so a direct subtag is level 1. The encoder writes them beneath a
	// written BLOB, after its CONT lines, only when the record is written
	// from its entity (#1112).
	BlobTags []*Tag `json:",omitempty"`

	// Form is the format written beside FILE rather than under it (a level-1
	// FORM, the GEDCOM 5.5 record layout). Empty in the 5.5.1 and 7.0 layout,
	// where each file carries its own MediaFile.Form. A record written from
	// its entity writes it at level 1 in every output version.
	Form string `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared note records (e.g. "@N1@") carried
	// by NOTE tags. SNOTE pointers are tracked separately in SharedNoteXRefs;
	// the two slices partition this record's note pointers and never overlap.
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this record
	// (1 NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// RefNumbers are user reference numbers (REFN tags, repeatable), each
	// with its optional TYPE, in file order.
	RefNumbers []RefNumber `json:",omitempty"`

	// RefNumberTags are the extension subtags of each REFN, index-aligned
	// with RefNumbers: RefNumberTags[i] belongs to RefNumbers[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	RefNumberTags [][]*Tag `json:",omitempty"`

	// SharedNoteXRefs are cross-references to shared note records (SNOTE tags,
	// GEDCOM 7.0). Disjoint from NoteXRefs, which holds the NOTE-tag pointers.
	SharedNoteXRefs []string `json:",omitempty"`

	// Restriction is the access restriction level (RESN tag)
	Restriction string `json:",omitempty"`

	// SourceCitations are source citations with page/quality details
	SourceCitations []*SourceCitation `json:",omitempty"`

	// Title is the title written beside FILE rather than under it (a level-1
	// TITL, the GEDCOM 5.5 record layout). Empty in the 5.5.1 and 7.0 layout,
	// where each file carries its own MediaFile.Title. A record written from
	// its entity writes it at level 1 in every output version.
	Title string `json:",omitempty"`

	// Tags contains all raw tags for this media object (for unknown/custom tags),
	// a lossless read-side record per ADR 0003. While Record.Tags is non-empty
	// it does not drive encoding; a record written from its entity appends
	// the extension (_-prefixed) level-1 tags here after its typed fields.
	// See Record.Tags for the rule that governs what a decoded record writes.
	Tags []*Tag `json:",omitempty"`

	// UIDs are unique identifiers (UID tag, can have multiple in GEDCOM 7.0)
	UIDs []string `json:",omitempty"`

	// ExternalIDs are external identifiers (EXID tags, GEDCOM 7.0).
	// Links this record to external systems like FamilySearch, Ancestry, etc.
	ExternalIDs []*ExternalID `json:",omitempty"`

	// ExternalIDTags are the extension subtags of each EXID, index-aligned
	// with ExternalIDs: ExternalIDTags[i] belongs to ExternalIDs[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	ExternalIDTags [][]*Tag `json:",omitempty"`

	// XRef is the cross-reference identifier for this media object
	XRef string `json:",omitempty"`
}

// AllNotes returns this media object's inline notes followed by the text of the
// shared notes it points at, resolved against doc. NoteXRefs (NOTE pointers) and
// SharedNoteXRefs (GEDCOM 7.0 SNOTE pointers) partition this record's pointers,
// so both are followed and neither can duplicate the other. Shared notes that do
// not resolve are skipped. Returns nil when there are no notes.
func (m *MediaObject) AllNotes(doc *Document) []string {
	xrefs := make([]string, 0, len(m.NoteXRefs)+len(m.SharedNoteXRefs))
	xrefs = append(xrefs, m.NoteXRefs...)
	xrefs = append(xrefs, m.SharedNoteXRefs...)
	return allNotes(doc, m.InlineNotes, xrefs)
}

// MediaTranslation represents an alternate version of a file (GEDCOM 7.0 FILE-TRAN).
// Examples: transcripts for audio, thumbnails for images, different format conversions.
type MediaTranslation struct {
	// FileRef is the path or URL to the translation/alternate file
	FileRef string `json:",omitempty"`

	// Form is the MIME type of the translation file
	Form string `json:",omitempty"`
}
