package gedcom

// Source represents a source of genealogical information.
//
// Title, Author, Publication, Abbreviation, Text and each UIDs entry are
// free text and may contain "\n", where the file continued the value on a
// CONT line; see "Multi-line Text" in the package documentation and
// FEATURES.md.
type Source struct {
	// XRef is the cross-reference identifier for this source
	XRef string `json:",omitempty"`

	// Title is the source title.
	//
	// Title, Author, Publication and Text are free text: CONT continuation
	// lines are folded in on decode, joined with "\n", and CONC continuations
	// are concatenated with no separator, so each can hold several lines.
	Title string `json:",omitempty"`

	// Author is the source author/originator.
	Author string `json:",omitempty"`

	// Publication is publication information.
	Publication string `json:",omitempty"`

	// TitleTags, AuthorTags and PublicationTags are the extension subtags (a
	// leading underscore) of TITL, AUTH and PUBL, each with its subordinate
	// lines, at levels relative to that line: it is level 0, so a direct
	// subtag is level 1. The decoder fills each with copies of the raw lines,
	// values as written, and the encoder writes it beneath its written line,
	// after the line's CONT and CONC, only when the record is written from its
	// entity (#1110). Only level-1 extension tags and their subordinates are
	// written from them.
	TitleTags       []*Tag `json:",omitempty"`
	AuthorTags      []*Tag `json:",omitempty"`
	PublicationTags []*Tag `json:",omitempty"`

	// Abbreviation is a short title used for sorting, filing and retrieving
	// the source (ABBR tag).
	Abbreviation string `json:",omitempty"`

	// Text is the actual text from the source.
	Text string `json:",omitempty"`

	// TextMIME is the media type of Text (TEXT.MIME, GEDCOM 7.0), e.g.
	// "text/plain" or "text/html". Empty when absent. Written only beneath
	// a non-empty Text.
	TextMIME string `json:",omitempty"`

	// TextLanguage is the BCP 47 language tag of Text (TEXT.LANG, GEDCOM
	// 7.0). Empty when absent. Written only beneath a non-empty Text.
	TextLanguage string `json:",omitempty"`

	// TextTags are TEXT's extension subtags (a leading underscore), each with
	// its subordinate lines, at levels relative to TEXT: its TEXT line is
	// level 0, so a direct subtag is level 1. The encoder writes them beneath
	// a non-empty Text, after MIME and LANG, only when the record is written
	// from its entity.
	TextTags []*Tag `json:",omitempty"`

	// Data describes what the source records (DATA tag): the events it
	// covers, the agency responsible for it, and notes about it. nil when the
	// record has no DATA substructure.
	Data *SourceData `json:",omitempty"`

	// RepositoryLinks are the source's repository links, one per REPO
	// substructure, in source order. Each carries the repository pointer
	// (XRef) or an inline repository definition (Inline), plus the call
	// numbers (each with its media type) and per-link notes that the REPO
	// substructure can hold. GEDCOM 5.5.1 and 7.0 allow any number of REPO
	// links on a source record.
	RepositoryLinks []*SourceRepositoryLink `json:",omitempty"`

	// Media are references to media objects with optional crop/title
	Media []*MediaLink `json:",omitempty"`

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

	// UIDs are unique identifiers (UID tags, repeatable in GEDCOM 7.0), in
	// file order.
	UIDs []string `json:",omitempty"`

	// ExternalIDs are external identifiers (EXID tags, GEDCOM 7.0).
	// Links this record to external systems like FamilySearch, Ancestry, etc.
	ExternalIDs []*ExternalID `json:",omitempty"`

	// ExternalIDTags are the extension subtags of each EXID, index-aligned
	// with ExternalIDs: ExternalIDTags[i] belongs to ExternalIDs[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	ExternalIDTags [][]*Tag `json:",omitempty"`

	// Tags contains all raw tags for this source (for unknown/custom tags),
	// a lossless read-side record per ADR 0003. While Record.Tags is non-empty
	// it does not drive encoding; a record written from its entity appends
	// the extension (_-prefixed) level-1 tags here after its typed fields.
	// See Record.Tags for the rule that governs what a decoded record writes.
	Tags []*Tag `json:",omitempty"`
}

// AllNotes returns this source's inline notes followed by the text of any
// shared notes referenced by NoteXRefs, resolved against doc. Shared notes that
// do not resolve are skipped. Returns nil when there are no notes.
func (s *Source) AllNotes(doc *Document) []string {
	return allNotes(doc, s.InlineNotes, s.NoteXRefs)
}

// SourceData is the DATA substructure of a source record: the events the
// source records, the agency responsible for the original data, and notes
// about the data. It has the same shape in GEDCOM 5.5, 5.5.1 and 7.0 (7.0 adds
// SNOTE, which lands in NoteXRefs like a NOTE pointer).
//
// Agency is free text and may contain "\n", where the file continued the
// value on a CONT line; see "Multi-line Text" in the package documentation
// and FEATURES.md.
type SourceData struct {
	// Events are the kinds of events the source records, one per DATA.EVEN
	// substructure, in source order.
	Events []*SourceDataEvent `json:",omitempty"`

	// EventTags are the extension subtags of each EVEN, index-aligned
	// with Events: EventTags[i] belongs to Events[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	EventTags [][]*Tag `json:",omitempty"`

	// EventDateTags are the extension subtags of the DATE beneath each
	// EVEN, index-aligned with Events: EventDateTags[i] belongs to
	// Events[i].Date, at levels relative to that DATE line (#1111);
	// see "Index-aligned Tags" in the package documentation.
	// The encoder writes an entry only beneath a written DATE.
	EventDateTags [][]*Tag `json:",omitempty"`

	// Agency is the person, agency or entity responsible for the original
	// data (DATA.AGNC).
	Agency string `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly under DATA.
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Tags are DATA's extension subtags (a leading underscore), each with its
	// subordinate lines, at levels relative to the DATA line: it is level 0, so
	// a direct subtag is level 1. The decoder fills it with copies of the raw
	// lines, values as written, and the encoder writes it after DATA's typed
	// lines, only when the record is written from its entity. Only level-1
	// extension tags and their subordinates are written from it.
	Tags []*Tag `json:",omitempty"`
}

// SourceDataEvent is one DATA.EVEN substructure of a source record: a set of
// event types the source records, with the period and place it covers.
//
// DatePhrase is free text and may contain "\n", where the file continued the
// value on a CONT line; see "Multi-line Text" in the package documentation
// and FEATURES.md.
type SourceDataEvent struct {
	// Types is the EVEN payload as written: a comma-separated list of event
	// tags such as "BIRT, DEAT, MARR".
	Types string `json:",omitempty"`

	// Date is the period the recorded events cover (DATE, a date period such
	// as "FROM 1820 TO 1825"). Empty when absent.
	Date string `json:",omitempty"`

	// DatePhrase is the PHRASE under DATE (GEDCOM 7.0). Written only beneath
	// a Date.
	DatePhrase string `json:",omitempty"`

	// PlaceDetail is the jurisdiction the recorded events cover (PLAC). nil
	// when absent.
	PlaceDetail *PlaceDetail `json:",omitempty"`
}

// SourceCitationEvent is the EVEN substructure of a source citation: the type
// of event the cited source records, and the role the citing record's subject
// played in it.
//
// Phrase and RolePhrase are free text and may contain "\n", where the file
// continued the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type SourceCitationEvent struct {
	// Type is the EVEN payload: the event type cited from, e.g. "BIRT".
	Type string `json:",omitempty"`

	// Phrase is the PHRASE under EVEN (GEDCOM 7.0).
	Phrase string `json:",omitempty"`

	// Role is the subject's role in the event (ROLE), e.g. "CHIL" or
	// "WITN". Empty when absent.
	Role string `json:",omitempty"`

	// RolePhrase is the PHRASE under ROLE (GEDCOM 7.0), typically describing
	// a ROLE OTHER. Written only beneath a Role.
	RolePhrase string `json:",omitempty"`
}

// SourceCitationEvent must stay comparable; EVEN's extension subtags are
// kept on the citation, in SourceCitation.EventTags.
var _ = map[SourceCitationEvent]struct{}{}

// SourceCitationData represents extracted text and date from a source citation.
//
// DatePhrase is free text and may contain "\n", where the file continued the
// value on a CONT line; see "Multi-line Text" in the package documentation
// and FEATURES.md.
type SourceCitationData struct {
	// Date is the date extracted from the source
	Date string `json:",omitempty"`

	// Time is the TIME under DATE (GEDCOM 7.0), e.g. "08:00". Written only
	// beneath a Date, or beneath an empty DATE for 7.0 output.
	Time string `json:",omitempty"`

	// DatePhrase is the PHRASE under DATE (GEDCOM 7.0). Written only beneath
	// a Date, or beneath an empty DATE for 7.0 output, which 7.0 permits for a
	// phrase-only date.
	DatePhrase string `json:",omitempty"`

	// DateTags are DATE's extension subtags (a leading underscore), each with
	// its subordinate lines, at levels relative to the DATE line: it is level
	// 0, so a direct subtag is level 1. The decoder fills it with copies of
	// the raw lines, values as written, and the encoder writes it beneath a
	// written DATE, after its TIME and PHRASE, only when the record is written
	// from its entity (#1110). Only level-1 extension tags and their
	// subordinates are written from it.
	DateTags []*Tag `json:",omitempty"`

	// Text holds the passages quoted from the source, one entry per DATA.TEXT
	// line in document order. TEXT is repeatable ({0:M}) under a citation's
	// DATA in every GEDCOM version, so a citation quoting two passages carries
	// two entries. nil means the DATA block had no TEXT. TextTags is indexed
	// in step with it: inserting, removing or reordering a passage must do
	// the same to TextTags, or its extension subtags move to another TEXT.
	Text []*SourceText `json:",omitempty"`

	// Tags are DATA's extension subtags (a leading underscore), each with its
	// subordinate lines, such as the "_WWW https://..." Ancestry writes under
	// a citation's DATA. Levels are relative to DATA: its DATA line is level
	// 0, so a direct subtag is level 1, as SourceCitation.Tags is to the
	// citation. The decoder fills it with copies of the raw lines, values as
	// written, and the encoder writes it after DATE and TEXT, re-levelled
	// under DATA. Only level-1 extension tags and their subordinates are
	// written from it, and, as with SourceCitation.Tags, only when the record
	// is written from its entity.
	Tags []*Tag `json:",omitempty"`

	// TextTags holds the extension subtags (a leading underscore) of each
	// TEXT, with their subordinate lines: TextTags[i] belongs to Text[i], at
	// levels relative to its TEXT line (level 0), so a direct subtag is level
	// 1. It is nil when no TEXT has any; otherwise an entry is nil, or absent
	// past the end, for a TEXT without them, and an entry past the end of
	// Text is not written. Keep the two slices in step when adding or
	// removing a passage; the validator reports TextTags longer than Text as
	// UNPAIRED_TEXT_TAGS, but cannot see a reorder, or an edit that keeps the
	// lengths equal, that pairs them wrongly. They are kept here, not on
	// SourceText, so that SourceText stays comparable. The encoder writes them after the TEXT's
	// MIME and LANG, only when the record is written from its entity.
	TextTags [][]*Tag `json:",omitempty"`
}

// SourceText is one TEXT substructure of a source citation's DATA block: a
// verbatim passage copied from the source, with the optional GEDCOM 7.0 MIME
// and LANG qualifiers that describe it.
//
// Value is free text and may contain "\n", where the file continued the
// value on a CONT line; see "Multi-line Text" in the package documentation
// and FEATURES.md.
type SourceText struct {
	// Value is the passage (the TEXT tag payload). Multi-line text carried by
	// CONT continuation lines is folded in on decode, joined with "\n"; CONC
	// continuations are concatenated with no separator.
	Value string `json:",omitempty"`

	// MIME is the media type of Value (TEXT.MIME, GEDCOM 7.0), e.g.
	// "text/plain" or "text/html". Empty when absent.
	MIME string `json:",omitempty"`

	// Language is the BCP 47 language tag of Value (TEXT.LANG, GEDCOM 7.0),
	// e.g. "en" or "de". Empty when absent.
	Language string `json:",omitempty"`
}

// SourceText must stay comparable; TEXT's extension subtags are kept on the
// DATA block, in SourceCitationData.TextTags.
var _ = map[SourceText]struct{}{}

// SourceCitation represents a citation of a source with location and quality information.
//
// InlineText and Page are free text and may contain "\n", where the file
// continued the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type SourceCitation struct {
	// SourceXRef is the cross-reference to the source record (e.g., "@S1@").
	// It is empty for an inline citation (see InlineText).
	SourceXRef string `json:",omitempty"`

	// InlineText is the source description of a GEDCOM 5.5/5.5.1 citation
	// written without a source record ("1 SOUR Family bible ..."), with its
	// CONT continuations joined by "\n" and CONC continuations concatenated.
	// It is set only when the SOUR payload is not a pointer, in which case
	// SourceXRef is empty. Both are empty for a citation with no payload
	// ("1 SOUR", as Ancestry writes to carry an _APID). The encoder writes
	// InlineText as the SOUR value only when SourceXRef is empty: if both are
	// set, the pointer is written and InlineText is not. The citation's TEXT
	// lines are in Text. GEDCOM 7.0 has no inline citation; converter.Convert
	// promotes one to a SOUR record on upgrade, from Record.Tags, so a record
	// with no Tags keeps its inline citation.
	InlineText string `json:",omitempty"`

	// Text holds the passages quoted from the source by the citation's own
	// TEXT lines (TEXT_FROM_SOURCE, outside DATA), one entry per TEXT in
	// document order, each with its CONT continuations joined by "\n" and
	// CONC continuations concatenated. GEDCOM 5.5 and 5.5.1 define this TEXT
	// in the inline form of a citation, beside InlineText; a pointer citation
	// quotes its passages in Data.Text instead. A pointer citation that
	// carries a citation-level TEXT anyway, which does not conform, holds it
	// here too, so it round-trips. GEDCOM 7.0 has only Data.Text, so the
	// encoder writes Text after the SOUR line for 5.x output and an unknown
	// version, and drops it for 7.0 output (#1112). converter.Convert moves
	// each citation TEXT under DATA on upgrade, from Record.Tags; on a record
	// with no Tags, as for InlineText, Text is not moved and is not written.
	// TextTags is indexed in step with it.
	Text []string `json:",omitempty"`

	// TextTags holds the extension subtags of each TEXT in Text, index-aligned
	// with it: TextTags[i] belongs to Text[i], at levels relative to its TEXT
	// line (#1112); see "Index-aligned Tags" in the package documentation.
	// The validator reports TextTags longer than Text as UNPAIRED_TEXT_TAGS.
	TextTags [][]*Tag `json:",omitempty"`

	// Page is the page or location within the source (e.g., "Page 42, Entry 103").
	// CONT continuation lines are folded in on decode, joined with "\n"; CONC
	// continuations are concatenated with no separator.
	Page string `json:",omitempty"`

	// Quality is the evidence quality assessment (0-3 scale per GEDCOM spec).
	// nil means the citation carried no QUAY tag; every value in range is a
	// real assertion, including 0 -- which is why this is a pointer rather
	// than a bare int whose zero value would be indistinguishable from absent.
	//
	// 0 = unreliable evidence or estimated data
	// 1 = questionable reliability of evidence
	// 2 = secondary evidence, data officially recorded sometime after event
	// 3 = direct and primary evidence used, or by dominance of the evidence
	Quality *int `json:",omitempty"`

	// Data contains optional extracted text and date from the source
	Data *SourceCitationData `json:",omitempty"`

	// Event is the event the cited source records and the subject's role in
	// it (EVEN, with ROLE). nil when the citation has no EVEN.
	Event *SourceCitationEvent `json:",omitempty"`

	// EventTags are EVEN's extension subtags (a leading underscore), each
	// with its subordinate lines, at levels relative to EVEN: its EVEN line is
	// level 0, so a direct subtag is level 1. They are kept here, not on
	// SourceCitationEvent, so that it stays comparable. The encoder writes
	// them after EVEN's PHRASE and ROLE, only while Event is non-nil and only
	// when the record is written from its entity.
	EventTags []*Tag `json:",omitempty"`

	// EventRoleTags are the extension subtags of the ROLE beneath EVEN, under
	// the same rules as EventTags, at levels relative to ROLE (#1110). The
	// encoder writes them beneath a written Event.Role, after its PHRASE.
	EventRoleTags []*Tag `json:",omitempty"`

	// Media are references to media objects attached to the citation (OBJE).
	Media []*MediaLink `json:",omitempty"`

	// AncestryAPID is the Ancestry Permanent Identifier from the _APID tag.
	// This is an Ancestry.com vendor extension that links the citation to a
	// specific record in an Ancestry database. Use AncestryAPID.URL() to
	// reconstruct the original Ancestry.com record URL.
	AncestryAPID *AncestryAPID `json:",omitempty"`

	// AdditionalAncestryAPIDs hold the second and later _APID values of this
	// citation, in file order: Ancestry writes one _APID per record it
	// matched. The first value is in AncestryAPID, and the encoder writes
	// these after it.
	AdditionalAncestryAPIDs []*AncestryAPID `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this citation
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Tags are the citation's extension subtags that have no typed field
	// (a leading underscore, other than _APID), each with its subordinate
	// lines, such as the "_RESN confidential" an application writes for a
	// private citation. Levels are relative to the citation: its SOUR line is
	// level 0, so a direct subtag is level 1 (unlike Record.Tags, whose levels
	// are absolute). The decoder fills it with copies of the raw lines, values
	// as written, and the encoder writes it after the typed lines, re-levelled
	// under SOUR. As with a record entity's Tags, only level-1 extension tags
	// and their subordinates are written from it: a standard tag, and any line
	// before the first level-1 tag, is ignored.
	//
	// Like every typed field, it is written only when the record is written
	// from its entity: while Record.Tags is non-empty the encoder writes those
	// lines instead (see the encoder package, "Raw Tags Are Authoritative"), so
	// an edit here reaches the output after encoder.SyncTags or with
	// Record.Tags cleared.
	Tags []*Tag `json:",omitempty"`
}
