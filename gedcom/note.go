package gedcom

// Note represents a textual note or annotation.
//
// Text and each UIDs entry are free text and may contain "\n", where the
// file continued the value on a CONT line; see "Multi-line Text" in the
// package documentation and FEATURES.md.
type Note struct {
	// XRef is the cross-reference identifier for this note
	XRef string `json:",omitempty"`

	// Text is the whole note content. Multi-line bodies carried by CONT/CONC
	// continuation lines are folded in on decode (joined with "\n"), and the
	// encoder splits Text back out into CONT/CONC on write. This mirrors
	// SharedNote.Text: one field, one representation.
	Text string `json:",omitempty"`

	// SourceCitations are source citations with page/quality details (SOUR).
	SourceCitations []*SourceCitation `json:",omitempty"`

	// ChangeDate is when the record was last modified (CHAN tag)
	ChangeDate *ChangeDate `json:",omitempty"`

	// RefNumbers are user reference numbers (REFN tags, repeatable), each
	// with its optional TYPE, in file order.
	RefNumbers []RefNumber `json:",omitempty"`

	// RefNumberTags are the extension subtags of each REFN, index-aligned
	// with RefNumbers: RefNumberTags[i] belongs to RefNumbers[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	RefNumberTags [][]*Tag `json:",omitempty"`

	// UIDs are unique identifiers, in file order. 5.5.1 defines no UID; the
	// vendor _UID (or a stray UID) is read here, and the encoder writes them
	// as _UID for 5.5/5.5.1 output, so a NOTE record converted to and from a
	// 7.0 SNOTE keeps them (SharedNote.UIDs).
	UIDs []string `json:",omitempty"`

	// ExternalIDs are external identifiers (EXID tags, GEDCOM 7.0).
	// Links this record to external systems like FamilySearch, Ancestry, etc.
	ExternalIDs []*ExternalID `json:",omitempty"`

	// ExternalIDTags are the extension subtags of each EXID, index-aligned
	// with ExternalIDs: ExternalIDTags[i] belongs to ExternalIDs[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	ExternalIDTags [][]*Tag `json:",omitempty"`

	// Tags contains all raw tags for this note (for unknown/custom tags),
	// a lossless read-side record per ADR 0003. While Record.Tags is non-empty
	// it does not drive encoding; a record written from its entity appends
	// the extension (_-prefixed) level-1 tags here after its typed fields.
	// See Record.Tags for the rule that governs what a decoded record writes.
	Tags []*Tag `json:",omitempty"`
}

// InlineNoteDetail holds the substructures of one inline note (NOTE <text>)
// beyond its text, which stays in the owner's InlineNotes: the GEDCOM 7.0
// MIME type and language of the text and its translations, which mirror the
// same fields of SharedNote, and the citations of the note (SOUR, GEDCOM 5.5
// and 7.0).
//
// Every owner of InlineNotes whose NOTE has these substructures in some
// version carries it as InlineNoteDetails. SexDetail and Submission, whose
// NOTE has none in any version, do not; neither does the header's NOTE,
// which has no InlineNotes. Their substructures stay in Record.Tags.
type InlineNoteDetail struct {
	// MIME is the media type of the note text (NOTE.MIME), e.g. "text/html".
	MIME string `json:",omitempty"`

	// Language is the BCP 47 language tag of the note text (NOTE.LANG).
	Language string `json:",omitempty"`

	// Translations are the note's translations (NOTE.TRAN), in file order.
	Translations []*SharedNoteTranslation `json:",omitempty"`

	// TranslationTags are the extension subtags of each TRAN, index-aligned
	// with Translations: TranslationTags[i] belongs to Translations[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	TranslationTags [][]*Tag `json:",omitempty"`

	// SourceCitations are the note's citations (NOTE.SOUR), in file order.
	// GEDCOM 5.5 and 7.0 define them and 5.5.1 does not, so 5.5.1 output
	// drops them.
	SourceCitations []*SourceCitation `json:",omitempty"`

	// Tags are NOTE's extension subtags (a leading underscore), each with its
	// subordinate lines, at levels relative to the NOTE line: it is level 0, so
	// a direct subtag is level 1. The decoder fills it with copies of the raw
	// lines, values as written, and the encoder writes it after NOTE's typed
	// lines, only when the record is written from its entity. Only level-1
	// extension tags and their subordinates are written from it.
	Tags []*Tag `json:",omitempty"`
}
