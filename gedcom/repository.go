package gedcom

import "strings"

// Repository represents a physical or digital location where sources are stored.
//
// Name and each Phone, Email, Fax, Website and UIDs entry are free text and
// may contain "\n", where the file continued the value on a CONT line; see
// "Multi-line Text" in the package documentation and FEATURES.md.
type Repository struct {
	// XRef is the cross-reference identifier for this repository
	XRef string `json:",omitempty"`

	// Name is the repository name
	Name string `json:",omitempty"`

	// Address is the physical address (ADDR).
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

	// Phone holds the repository's phone numbers (PHON, {0:3}), in document
	// order. PHON is a sibling of ADDR in ADDRESS_STRUCTURE, not part of it.
	Phone []string `json:",omitempty"`

	// Email holds the repository's email addresses (EMAIL, {0:3}, GEDCOM
	// 5.5.1+), in document order.
	Email []string `json:",omitempty"`

	// Fax holds the repository's fax numbers (FAX, {0:3}, GEDCOM 5.5.1+), in
	// document order.
	Fax []string `json:",omitempty"`

	// Website holds the repository's web addresses (WWW, {0:3}, GEDCOM
	// 5.5.1+), in document order.
	Website []string `json:",omitempty"`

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

	// Tags contains all raw tags for this repository (for unknown/custom tags),
	// a lossless read-side record per ADR 0003. While Record.Tags is non-empty
	// it does not drive encoding; a record written from its entity appends
	// the extension (_-prefixed) level-1 tags here after its typed fields.
	// See Record.Tags for the rule that governs what a decoded record writes.
	Tags []*Tag `json:",omitempty"`
}

// AllNotes returns this repository's inline notes followed by the text of any
// shared notes referenced by NoteXRefs, resolved against doc. Shared notes that
// do not resolve are skipped. Returns nil when there are no notes.
func (r *Repository) AllNotes(doc *Document) []string {
	return allNotes(doc, r.InlineNotes, r.NoteXRefs)
}

// InlineRepository represents an inline repository definition within a Source.
// Used when a Source references a repository by name rather than by XRef.
//
// Name is free text and may contain "\n", where the file continued the value
// on a CONT line; see "Multi-line Text" in the package documentation and
// FEATURES.md.
type InlineRepository struct {
	// Name is the repository name
	Name string `json:",omitempty"`
}

// SourceRepositoryLink is one of a Source's references to a Repository, with
// per-link metadata (call numbers with their media types, notes). It models a
// REPO substructure of a SOUR record, which can carry CALN (call number, each
// with an optional MEDI media type) and NOTE/SNOTE subordinates in addition to
// the repository pointer itself.
type SourceRepositoryLink struct {
	// XRef is the repository pointer, e.g. "@R1@". XRef and Inline are
	// mutually exclusive: when XRef is non-empty, Inline is nil (the decoder
	// enforces this even for malformed input that carries both).
	XRef string `json:",omitempty"`

	// Inline is set when the source references the repository by name rather
	// than by XRef (i.e. the GEDCOM has `1 REPO` with a name value and no
	// separate repository record).
	Inline *InlineRepository `json:",omitempty"`

	// CallNumbers holds the link's CALN entries in source order, each with
	// its own MEDI media type (multiple CALNs are allowed per GEDCOM spec,
	// and each CALN carries at most one MEDI). Two CALNs with the same text
	// but different MEDI values stay separate entries.
	CallNumbers []*CallNumber `json:",omitempty"`

	// CallNumberTags are the extension subtags of each CALN, index-aligned
	// with CallNumbers: CallNumberTags[i] belongs to CallNumbers[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	CallNumberTags [][]*Tag `json:",omitempty"`

	// CallNumberMediaTypeTags are the extension subtags of the MEDI
	// beneath each CALN, index-aligned with CallNumbers:
	// CallNumberMediaTypeTags[i] belongs to CallNumbers[i].MediaType, at
	// levels relative to that MEDI line (#1111);
	// see "Index-aligned Tags" in the package documentation.
	// The encoder writes an entry only beneath a written MEDI.
	CallNumberMediaTypeTags [][]*Tag `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@")
	// carried by NOTE subordinates of the REPO link (not the source).
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on the REPO link
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Tags are REPO's extension subtags (a leading underscore), each with its
	// subordinate lines, at levels relative to the REPO line: it is level 0, so
	// a direct subtag is level 1. The decoder fills it with copies of the raw
	// lines, values as written, and the encoder writes it after REPO's typed
	// lines, only when the record is written from its entity. Only level-1
	// extension tags and their subordinates are written from it.
	Tags []*Tag `json:",omitempty"`
}

// CallNumber is one CALN entry of a source's repository link, together with
// the MEDI media type subordinate to it. It models
//
//	n CALN <Text>
//	  +1 MEDI <Enum>      (0:1)
//	     +2 PHRASE <Text> (0:1, GEDCOM 7.0)
//
// MEDI and PHRASE are the only substructures GEDCOM 5.5, 5.5.1 and 7.0 define
// under CALN.
//
// Value and MediaPhrase are free text and may contain "\n", where the file
// continued the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type CallNumber struct {
	// Value is the call number text (the CALN line value). It may be empty:
	// a CALN line with no value can still carry a MEDI.
	Value string `json:",omitempty"`

	// MediaType is the MEDI value (book, manuscript, VIDEO, etc.), stored as
	// written. Empty when the CALN has no MEDI subordinate.
	MediaType string `json:",omitempty"`

	// MediaPhrase is the free-text PHRASE under MEDI (GEDCOM 7.0), typically
	// used with MEDI OTHER to describe the medium. Empty when absent.
	MediaPhrase string `json:",omitempty"`
}

// Address represents the ADDR structure: the address text written on the ADDR
// line itself (the payload, with its CONT/CONC lines) and its ADR1-3, CITY,
// STAE, POST and CTRY subordinates, each {0:1}.
//
// The payload and the subordinates are independent: an exporter may write the
// whole address as the payload, split it into the subordinates, or both. GEDCOM
// 7.0 deprecates ADR1-ADR3 and makes the payload the only address text, so
// read Full for the address as written and the other fields for its parts.
//
// The contact tags PHON, EMAIL, FAX and WWW are siblings of ADDR in the
// GEDCOM grammar, not part of it, and are {0:3}. They are typed as []string
// fields on the structure that owns the address: Repository, Event and
// Attribute (all four), and Submitter (Phone and Email).
//
// Address is comparable with ==; a compile-time assertion in this package
// keeps it that way.
//
// Every field is free text and may contain "\n", where the file continued
// the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type Address struct {
	// Full is the ADDR payload: the value on the ADDR line with its CONT lines
	// joined by "\n" and its CONC lines concatenated. It may span several
	// lines and is empty when the ADDR line has no value. The encoder writes
	// the ADDR value from Full alone, never from Line1-Line3, so a hand-built
	// address sets Full for its ADDR text. To read the address text whichever
	// of Full or Line1-Line3 holds it, call Text.
	Full string `json:",omitempty"`

	// Line1 is the ADR1 value only. It is empty when the address has no ADR1,
	// even when the ADDR payload is set; the payload lives in Full. Like
	// Line2 and Line3, and every other free-text field, it holds its CONT
	// lines joined by "\n" (and 5.x CONC lines concatenated), and the encoder
	// writes a line break in it as CONT. To read the address text whichever
	// of Full or Line1-Line3 holds it, call Text.
	Line1 string `json:",omitempty"`

	// Line2 is the ADR2 value (optional)
	Line2 string `json:",omitempty"`

	// Line3 is the ADR3 value (optional)
	Line3 string `json:",omitempty"`

	// City is the city name
	City string `json:",omitempty"`

	// State is the state/province
	State string `json:",omitempty"`

	// PostalCode is the postal/zip code
	PostalCode string `json:",omitempty"`

	// Country is the country name
	Country string `json:",omitempty"`
}

// Address must stay comparable: every subordinate of ADDR is {0:1}, so no
// field needs a slice or map. Adding one makes this line fail to compile.
var _ = map[Address]struct{}{}

// Text returns the address text: Full when it is non-empty, otherwise the
// non-empty values of Line1, Line2 and Line3 joined by "\n". It returns ""
// when none is set or a is nil. City, State, PostalCode and Country are not
// included. Values are returned as decoded, without trimming.
//
// Use it when you want "the address" and do not care which form the exporter
// wrote: GEDCOM 7.0 and most 5.5.1 exports carry only the ADDR payload (Full),
// while some files carry only ADR1-ADR3.
func (a *Address) Text() string {
	if a == nil {
		return ""
	}
	if a.Full != "" {
		return a.Full
	}
	lines := make([]string, 0, 3)
	for _, line := range []string{a.Line1, a.Line2, a.Line3} {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}
