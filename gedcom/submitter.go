package gedcom

// Submitter represents a person or organization who submitted genealogical data.
// In GEDCOM files, submitters are identified by SUBM records and provide attribution
// and contact information for data sources.
//
// Name and each Phone, Email, Fax, Website and UIDs entry are free text and
// may contain "\n", where the file continued the value on a CONT line; see
// "Multi-line Text" in the package documentation and FEATURES.md.
type Submitter struct {
	// XRef is the cross-reference identifier for this submitter
	XRef string `json:",omitempty"`

	// Name is the submitter's name
	Name string `json:",omitempty"`

	// Address is the submitter's physical address
	Address *Address `json:",omitempty"`

	// AddressTags are ADDR's extension subtags (a leading underscore), each
	// with its subordinate lines. Levels are relative to ADDR: its ADDR line is
	// level 0, so a direct subtag is level 1. They live here, not on Address,
	// because Address is guaranteed comparable with ==. The decoder fills it
	// with copies of the raw lines, values as written, and the encoder writes
	// it under ADDR after the address lines, only while Address is
	// non-nil and only when the record is written from its entity. Only
	// level-1 extension tags and their subordinates are written from it.
	AddressTags []*Tag `json:",omitempty"`

	// Phone contains phone numbers (can have multiple)
	Phone []string `json:",omitempty"`

	// Email contains email addresses (can have multiple)
	Email []string `json:",omitempty"`

	// Fax contains fax numbers (FAX, GEDCOM 5.5.1 and 7.0), in file order.
	Fax []string `json:",omitempty"`

	// Website contains web page addresses (WWW, GEDCOM 5.5.1 and 7.0), in
	// file order.
	Website []string `json:",omitempty"`

	// Media are links to media objects (OBJE), such as the submitter's
	// photograph, in file order.
	Media []*MediaLink `json:",omitempty"`

	// Language contains preferred languages (can have multiple)
	Language []string `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this record
	// (1 NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// ChangeDate is when the record was last modified (CHAN tag)
	ChangeDate *ChangeDate `json:",omitempty"`

	// CreationDate is when the record was created (CREA tag, GEDCOM 7.0)
	CreationDate *ChangeDate `json:",omitempty"`

	// RefNumbers are user reference numbers (REFN tags, repeatable), each
	// with its optional TYPE, in file order.
	RefNumbers []RefNumber `json:",omitempty"`

	// RefNumberTags are the extension subtags of each REFN, index-aligned
	// with RefNumbers: RefNumberTags[i] belongs to RefNumbers[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	RefNumberTags [][]*Tag `json:",omitempty"`

	// UIDs are unique identifiers (UID tags, repeatable in GEDCOM 7.0, or
	// the _UID vendor extension in 5.5/5.5.1), in file order.
	UIDs []string `json:",omitempty"`

	// ExternalIDs are external identifiers (EXID tags, GEDCOM 7.0).
	// Links this record to external systems like FamilySearch, Ancestry, etc.
	ExternalIDs []*ExternalID `json:",omitempty"`

	// ExternalIDTags are the extension subtags of each EXID, index-aligned
	// with ExternalIDs: ExternalIDTags[i] belongs to ExternalIDs[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	ExternalIDTags [][]*Tag `json:",omitempty"`

	// Tags contains all raw tags for this submitter (for unknown/custom tags),
	// a lossless read-side record per ADR 0003. While Record.Tags is non-empty
	// it does not drive encoding; a record written from its entity appends
	// the extension (_-prefixed) level-1 tags here after its typed fields.
	// See Record.Tags for the rule that governs what a decoded record writes.
	Tags []*Tag `json:",omitempty"`
}

// AllNotes returns this submitter's inline notes followed by the text of any
// shared notes referenced by NoteXRefs, resolved against doc. Shared notes that
// do not resolve are skipped. Returns nil when there are no notes.
func (s *Submitter) AllNotes(doc *Document) []string {
	return allNotes(doc, s.InlineNotes, s.NoteXRefs)
}
