package gedcom

// Individual represents a person in the GEDCOM file.
//
// Each UIDs entry is free text and may contain "\n", where the file
// continued the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type Individual struct {
	// XRef is the cross-reference identifier for this individual
	XRef string `json:",omitempty"`

	// Restriction is the record's restriction notice (RESN): "confidential",
	// "locked" or "privacy" in GEDCOM 5.5/5.5.1, upper case and possibly a
	// comma-separated list ("CONFIDENTIAL, LOCKED") in 7.0. It is the flag an
	// application checks before publishing a person. Same type and spelling
	// rules as Event.Restriction.
	Restriction string `json:",omitempty"`

	// Names contains all name variants for this person
	Names []*PersonalName `json:",omitempty"`

	// Sex is the person's sex (M, F, X, U for unknown). It is
	// authoritative for the SEX line: the encoder writes SEX only when Sex
	// is non-empty, with Sex as its value.
	Sex string `json:",omitempty"`

	// SexDetail holds the substructures of the SEX line (source citations,
	// notes and a PHRASE), or nil when it has none. See SexDetail. The
	// encoder writes them beneath a SEX written from Sex; with Sex empty no
	// SEX is written and SexDetail is not either.
	SexDetail *SexDetail `json:",omitempty"`

	// Events contains life events (birth, death, marriage, etc.) in file order.
	//
	// It also holds GEDCOM 7.0 negative assertions (n NO <EVENT>), decoded as
	// events with IsNegative set: a record that an event did NOT happen, not a
	// fact that it did. Use OccurredEvents for the events that happened and
	// NegativeAssertions for the NO assertions.
	//
	// A family event a producer wrote on the individual (Ancestry's "1 MARR"
	// on INDI), which no version allows there, is decoded here too, so its
	// date and place are not lost; the decoder still reports it as
	// MISPLACED_TAG, and the encoder writes it back on the individual. An
	// Event's Type here can therefore be a family event type (MARR, DIV, ...);
	// code that maps types should not assume an individual event, and may find
	// the same marriage in the spouses' Family.Events.
	Events []*Event `json:",omitempty"`

	// Attributes contains personal attributes (occupation, education, etc.)
	Attributes []*Attribute `json:",omitempty"`

	// ChildInFamilies are references to families where this person is a child
	ChildInFamilies []FamilyLink `json:",omitempty"`

	// SpouseInFamilies are references to families where this person is a spouse
	SpouseInFamilies []FamilyLink `json:",omitempty"`

	// Associations are links to associated individuals (godparents, witnesses, etc.)
	Associations []*Association `json:",omitempty"`

	// Aliases are links to other individual records that may describe the
	// same person (ALIA), in file order.
	Aliases []*Alias `json:",omitempty"`

	// AliasTags are the extension subtags of each ALIA, index-aligned
	// with Aliases: AliasTags[i] belongs to Aliases[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	AliasTags [][]*Tag `json:",omitempty"`

	// AncestorInterestXRefs are pointers to submitters interested in this
	// person's ancestors (ANCI), in file order.
	AncestorInterestXRefs []string `json:",omitempty"`

	// DescendantInterestXRefs are pointers to submitters interested in this
	// person's descendants (DESI), in file order.
	DescendantInterestXRefs []string `json:",omitempty"`

	// SourceCitations are source citations with page/quality details
	SourceCitations []*SourceCitation `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this record
	// (1 NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes (the
	// 7.0 MIME, LANG and TRAN, and SOUR): InlineNoteDetails[i] describes
	// InlineNotes[i]. It is nil when no inline note has any; otherwise an
	// entry is nil, or absent past the end, for a note without them. An entry
	// past the end of InlineNotes is not written. Keep the two slices in step
	// when adding or removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Media are references to media objects with optional crop/title
	Media []*MediaLink `json:",omitempty"`

	// LDSOrdinances are LDS (Latter-Day Saints) ordinances (BAPL, CONL, ENDL,
	// SLGC, and the 7.0 INIL)
	LDSOrdinances []*LDSOrdinance `json:",omitempty"`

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

	// FamilySearchID is the FamilySearch Family Tree ID (_FSFTID tag).
	// This is a vendor extension from FamilySearch.org that uniquely identifies
	// an individual in their Family Tree database. Format: alphanumeric like "KWCJ-QN7".
	FamilySearchID string `json:",omitempty"`

	// Tags contains all raw tags for this individual (for unknown/custom tags),
	// a lossless read-side record per ADR 0003. While Record.Tags is non-empty
	// it does not drive encoding; a record written from its entity appends
	// the extension (_-prefixed) level-1 tags here after its typed fields.
	// See Record.Tags for the rule that governs what a decoded record writes.
	Tags []*Tag `json:",omitempty"`
}

// AllNotes returns this individual's inline notes followed by the text of any
// shared notes referenced by NoteXRefs, resolved against doc. Shared notes that
// do not resolve are skipped. Returns nil when there are no notes.
func (i *Individual) AllNotes(doc *Document) []string {
	return allNotes(doc, i.InlineNotes, i.NoteXRefs)
}

// SexDetail holds the substructures written beneath an individual's SEX.
//
// Neither GEDCOM 5.5.1 nor 7.0 gives SEX any substructures, but producers
// write source citations and notes there (issue #1008), and the typed model
// keeps them so a record written from its entity does not lose them. The
// validator's opt-in grammar check still reports them as nonconforming.
//
// Phrase is free text and may contain "\n", where the file continued the
// value on a CONT line; see "Multi-line Text" in the package documentation
// and FEATURES.md.
type SexDetail struct {
	// Phrase is a human-readable rendering of the value (PHRASE).
	Phrase string `json:",omitempty"`

	// SourceCitations are source citations for the recorded sex (SOUR).
	SourceCitations []*SourceCitation `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly beneath SEX
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`
}

// PersonalName represents a person's name with optional components.
//
// Given, Surname, Prefix, Suffix, Nickname, SurnamePrefix, each of their
// Additional entries, MarriedName and TypePhrase (but not Full, read from
// the NAME line alone) are free text and may contain "\n", where the file
// continued the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type PersonalName struct {
	// Full is the full name (e.g., "John /Doe/")
	Full string `json:",omitempty"`

	// Given is the given (first) name: the first GIVN value, else the text
	// before the surname slashes in Full. A repeated GIVN is in
	// AdditionalGiven.
	Given string `json:",omitempty"`

	// Surname is the family name: the first SURN value, trimmed, else the
	// text between the surname slashes in Full, kept as written
	// (SplitPersonalName). The two readings differ on whitespace, so a
	// name written from its entity (Record.Tags empty) writes a padded
	// Surname that Full gives ("Evan /van Langel /") on no SURN line, so it
	// reads back from Full as written. Any other padded one is written on a
	// SURN line and reads back trimmed, and an empty one is not written and
	// reads back from Full, as a whitespace-only SURN does.
	Surname string `json:",omitempty"`

	// Prefix is the name prefix (e.g., "Dr.", "Sir")
	Prefix string `json:",omitempty"`

	// Suffix is the name suffix (e.g., "Jr.", "III"): the NSFX value, else
	// the text after the surname slashes in Full ("John /Smith/ Jr."), taken
	// as written whatever it holds (a title or nickname such as "(Jack)" too)
	Suffix string `json:",omitempty"`

	// Nickname is the person's nickname (e.g., "Bill" for William)
	Nickname string `json:",omitempty"`

	// SurnamePrefix is the surname prefix (e.g., "von", "de", "van der")
	SurnamePrefix string `json:",omitempty"`

	// AdditionalGiven, AdditionalSurnames, AdditionalPrefixes,
	// AdditionalSuffixes, AdditionalNicknames and AdditionalSurnamePrefixes
	// hold the second and later GIVN, SURN, NPFX, NSFX, NICK and SPFX values
	// of this name, in file order. GEDCOM 7.0 allows each name piece to
	// repeat; the first value is in Given, Surname, Prefix, Suffix, Nickname
	// or SurnamePrefix, and the encoder writes these after it. GEDCOM 5.5 and
	// 5.5.1 allow one of each, so they are nil for a conforming 5.x name.
	AdditionalGiven           []string `json:",omitempty"`
	AdditionalSurnames        []string `json:",omitempty"`
	AdditionalPrefixes        []string `json:",omitempty"`
	AdditionalSuffixes        []string `json:",omitempty"`
	AdditionalNicknames       []string `json:",omitempty"`
	AdditionalSurnamePrefixes []string `json:",omitempty"`

	// MarriedName is the married name from the vendor extension _MARNM
	// (MyHeritage), kept as written. MyHeritage writes the married surname
	// alone ("Gascoigne"); GEDCOM 7.0 instead records a married name as a
	// separate NAME with TYPE MARRIED, which converter.Convert adds from the
	// record's _MARNM tag (so only for a record that has Tags).
	MarriedName string `json:",omitempty"`

	// Type is the name type (e.g., "birth", "married", "aka")
	Type string `json:",omitempty"`

	// TypePhrase is the PHRASE under TYPE (GEDCOM 7.0), typically describing
	// a TYPE OTHER. Written only beneath a Type.
	TypePhrase string `json:",omitempty"`

	// TypeTags are TYPE's extension subtags (a leading underscore), each with
	// its subordinate lines, at levels relative to the TYPE line: it is level
	// 0, so a direct subtag is level 1. The decoder fills it with copies of
	// the raw lines, values as written, and the encoder writes it beneath a
	// written Type, after its PHRASE, only when the record is written from its
	// entity (#1110). Only level-1 extension tags and their subordinates are
	// written from it.
	TypeTags []*Tag `json:",omitempty"`

	// Transliterations are alternative representations of the name in different
	// writing systems or scripts (GEDCOM 7.0 TRAN tag). Used to store the same
	// name in different languages, scripts, or romanization systems.
	Transliterations []*Transliteration `json:",omitempty"`

	// TransliterationTags are the extension subtags of each TRAN,
	// index-aligned with Transliterations: TransliterationTags[i] belongs to
	// Transliterations[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	TransliterationTags [][]*Tag `json:",omitempty"`

	// Phonetic are phonetic variations of the name (GEDCOM 5.5.1 FONE tag),
	// in file order. FONE is defined only in 5.5.1 (7.0 uses TRAN); the
	// encoder writes these only for 5.5.1 output, and converter.Convert to
	// 7.0 or 5.5 clears them (to 7.0, moving each whose Type names a
	// language to Transliterations).
	Phonetic []*NameVariation `json:",omitempty"`

	// PhoneticTags are the extension subtags of each FONE, index-aligned
	// with Phonetic: PhoneticTags[i] belongs to Phonetic[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	PhoneticTags [][]*Tag `json:",omitempty"`

	// Romanized are romanized variations of the name (GEDCOM 5.5.1 ROMN tag),
	// in file order. ROMN is defined only in 5.5.1 (7.0 uses TRAN); the
	// encoder writes these only for 5.5.1 output, and converter.Convert to
	// 7.0 or 5.5 clears them (to 7.0, moving each whose Type names a
	// language to Transliterations).
	Romanized []*NameVariation `json:",omitempty"`

	// RomanizedTags are the extension subtags of each ROMN, index-aligned
	// with Romanized: RomanizedTags[i] belongs to Romanized[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	RomanizedTags [][]*Tag `json:",omitempty"`

	// SourceCitations are source citations documenting this name (NAME.SOUR).
	SourceCitations []*SourceCitation `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this name
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Tags are NAME's extension subtags (a leading underscore), each with its
	// subordinate lines, at levels relative to the NAME line: it is level 0, so
	// a direct subtag is level 1. The decoder fills it with copies of the raw
	// lines, values as written, and the encoder writes it after NAME's typed
	// lines, only when the record is written from its entity. Only level-1
	// extension tags and their subordinates are written from it.
	Tags []*Tag `json:",omitempty"`
}

// Transliteration represents an alternative representation of a name in a different
// writing system, script, or language (GEDCOM 7.0 TRAN tag under NAME).
// Each transliteration can include the full transliterated name value plus
// individual name components in that writing system.
//
// Given, Surname, Prefix, Suffix, Nickname and SurnamePrefix (but not Value,
// read from the TRAN line alone) are free text and may contain "\n", where
// the file continued the value on a CONT line; see "Multi-line Text" in the
// package documentation and FEATURES.md.
type Transliteration struct {
	// Value is the full transliterated name in GEDCOM format (e.g., "John /Doe/").
	// This is the value from the TRAN tag itself.
	Value string `json:",omitempty"`

	// Language is the BCP 47 language tag indicating the language/script of this
	// transliteration (GEDCOM 7.0 LANG tag). Examples: "en-GB", "ja-Latn", "zh-Hans".
	Language string `json:",omitempty"`

	// Given is the transliterated given (first) name (GIVN tag).
	Given string `json:",omitempty"`

	// Surname is the transliterated family name (SURN tag).
	Surname string `json:",omitempty"`

	// Prefix is the transliterated name prefix, e.g., "Dr.", "Sir" (NPFX tag).
	Prefix string `json:",omitempty"`

	// Suffix is the transliterated name suffix, e.g., "Jr.", "III" (NSFX tag).
	Suffix string `json:",omitempty"`

	// Nickname is the transliterated nickname (NICK tag).
	Nickname string `json:",omitempty"`

	// SurnamePrefix is the transliterated surname prefix, e.g., "von", "de" (SPFX tag).
	SurnamePrefix string `json:",omitempty"`
}

// NameVariation is a phonetic (FONE) or romanized (ROMN) variation of a name,
// as GEDCOM 5.5.1 defines under NAME. It is kept apart from Transliteration,
// GEDCOM 7.0's TRAN, because the two record their scheme differently: TRAN
// names a language with LANG, while FONE and ROMN name the method used with a
// required TYPE. NOTE and SOUR beneath a variation are kept only in the raw
// tags (ADR 0003).
//
// Every string field is free text and may contain "\n", where the file
// continued the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type NameVariation struct {
	// Value is the full name variation in GEDCOM format (e.g., "Yamada /Taro/").
	// This is the value from the FONE or ROMN tag itself.
	Value string `json:",omitempty"`

	// Type is the method used to produce the variation (TYPE tag). GEDCOM
	// 5.5.1 defines "hangul" and "kana" for FONE and "pinyin", "romaji" and
	// "wadegiles" for ROMN, and allows any user-defined value.
	// TYPE is required {1:1}; the encoder omits it when empty.
	Type string `json:",omitempty"`

	// Given is the given (first) name in this variation (GIVN tag).
	Given string `json:",omitempty"`

	// Surname is the family name in this variation (SURN tag).
	Surname string `json:",omitempty"`

	// Prefix is the name prefix in this variation (NPFX tag).
	Prefix string `json:",omitempty"`

	// Suffix is the name suffix in this variation (NSFX tag).
	Suffix string `json:",omitempty"`

	// Nickname is the nickname in this variation (NICK tag).
	Nickname string `json:",omitempty"`

	// SurnamePrefix is the surname prefix in this variation (SPFX tag).
	SurnamePrefix string `json:",omitempty"`
}

// FamilyLink represents a link to a family with optional pedigree type.
//
// PedigreePhrase and StatusPhrase are free text and may contain "\n", where
// the file continued the value on a CONT line; see "Multi-line Text" in the
// package documentation and FEATURES.md.
type FamilyLink struct {
	// FamilyXRef is the cross-reference to the family record
	FamilyXRef string `json:",omitempty"`

	// Pedigree is the pedigree linkage type (e.g., "birth", "adopted", "foster", "sealing")
	// Empty string if not specified. Preserves original casing from GEDCOM.
	// Pedigree applies to child links (FAMC) only; neither spec defines it for a
	// spouse link (FAMS), where it is preserved solely so malformed input round-trips.
	Pedigree string `json:",omitempty"`

	// PedigreePhrase is the PHRASE under PEDI (GEDCOM 7.0), typically
	// describing a PEDI OTHER. Written only beneath a Pedigree.
	PedigreePhrase string `json:",omitempty"`

	// PedigreeTags are PEDI's extension subtags (a leading underscore), each
	// with its subordinate lines, at levels relative to the PEDI line: it is
	// level 0, so a direct subtag is level 1. The decoder fills it with
	// copies of the raw lines, values as written, and the encoder writes it
	// beneath a written Pedigree, after its PHRASE, only when the record is
	// written from its entity (#1110). Only level-1 extension tags and their
	// subordinates are written from it.
	PedigreeTags []*Tag `json:",omitempty"`

	// Status is the confidence in the child-to-family link (STAT, GEDCOM
	// 5.5.1 and 7.0): "challenged", "disproven" or "proven" in 5.5.1, upper
	// case in 7.0, kept as written. Like Pedigree it applies to a child link
	// only. 5.5 defines no STAT here, so 5.5 output drops it.
	Status string `json:",omitempty"`

	// StatusPhrase is the PHRASE under STAT (GEDCOM 7.0). Written only
	// beneath a Status.
	StatusPhrase string `json:",omitempty"`

	// StatusTags are STAT's extension subtags, under the same rules as
	// PedigreeTags: written beneath a written Status, after its PHRASE.
	StatusTags []*Tag `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this family link
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Tags are the extension subtags (a leading underscore) of the FAMC or
	// FAMS line, each with its subordinate lines, at levels relative to that
	// line: it is level 0, so a direct subtag is level 1. The decoder fills it
	// with copies of the raw lines, values as written, and the encoder writes
	// it after the typed lines, only when the record is written from its
	// entity. Only level-1 extension tags and their subordinates are written
	// from it.
	Tags []*Tag `json:",omitempty"`
}

// Association represents a link to an associated individual with a role.
// Used for relationships like godparents (GODP), witnesses (WITN), etc.
//
// Role (the 5.5.1 RELA), RolePhrase and Phrase is free text and may contain
// "\n", where the file continued the value on a CONT line; see "Multi-line
// Text" in the package documentation and FEATURES.md.
type Association struct {
	// IndividualXRef is the cross-reference to the associated individual
	IndividualXRef string `json:",omitempty"`

	// Role is the relationship role (e.g., "GODP" for godparent, "WITN" for witness)
	// In GEDCOM 5.5 and 5.5.1 this comes from RELA tag, in GEDCOM 7.0 from ROLE
	// tag; the encoder writes RELA for 5.5.x output and ROLE otherwise.
	Role string `json:",omitempty"`

	// RolePhrase is the PHRASE under ROLE (GEDCOM 7.0), typically describing
	// a ROLE OTHER. Distinct from Phrase, which qualifies the ASSO itself.
	// Written only beneath a Role.
	RolePhrase string `json:",omitempty"`

	// RoleTags are the extension subtags (a leading underscore) of ROLE
	// (RELA in 5.5 and 5.5.1), each with its subordinate lines, at levels
	// relative to that line: it is level 0, so a direct subtag is level 1.
	// The decoder fills it with copies of the raw lines, values as written,
	// and the encoder writes it beneath a written Role, after its PHRASE,
	// only when the record is written from its entity (#1110). Only level-1
	// extension tags and their subordinates are written from it.
	RoleTags []*Tag `json:",omitempty"`

	// RecordType is the type of the associated record (GEDCOM 5.5 TYPE
	// subordinate, e.g. "INDI" or "FAM"). Only 5.5 defines it, where it is
	// required: the encoder writes it only for 5.5 output, as "INDI" when
	// empty, and drops it for 5.5.1 and 7.0 output.
	RecordType string `json:",omitempty"`

	// Phrase is a human-readable description of the association (GEDCOM 7.0 PHRASE tag).
	// Used when the structured data cannot fully express the relationship.
	// Example: "Mr Stockdale" as the associated person's name when @XREF@ is unavailable.
	Phrase string `json:",omitempty"`

	// SourceCitations are source citations documenting this association (GEDCOM 7.0).
	// Allows citing sources for the association relationship itself.
	SourceCitations []*SourceCitation `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this association
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Tags are ASSO's extension subtags (a leading underscore), each with its
	// subordinate lines, at levels relative to the ASSO line: it is level 0, so
	// a direct subtag is level 1. The decoder fills it with copies of the raw
	// lines, values as written, and the encoder writes it after ASSO's typed
	// lines, only when the record is written from its entity. Only level-1
	// extension tags and their subordinates are written from it.
	Tags []*Tag `json:",omitempty"`
}

// Alias is a link from an individual to another individual record that may
// describe the same person (ALIA).
//
// Phrase is free text and may contain "\n", where the file continued the
// value on a CONT line; see "Multi-line Text" in the package documentation
// and FEATURES.md.
type Alias struct {
	// IndividualXRef is the pointer to the other individual record, kept as
	// written. Some producers write a name here instead of a pointer; it is
	// kept, and written back, as is.
	IndividualXRef string `json:",omitempty"`

	// Phrase is the PHRASE under ALIA (GEDCOM 7.0), describing the link.
	// Written only beneath the ALIA.
	Phrase string `json:",omitempty"`
}

// AttributeType represents the type of a personal or family attribute.
//
// These are the tags the decoder routes to Individual.Attributes (and, for
// NCHI and FACT, to Family.Attributes). OCCU is an attribute, not an event:
// an occupation is found in Attributes, never in Events.
type AttributeType string

const (
	// AttributeOccupation represents an occupation (OCCU) attribute.
	AttributeOccupation AttributeType = "OCCU"
	// AttributeCaste represents a caste (CAST) attribute.
	AttributeCaste AttributeType = "CAST"
	// AttributePhysicalDescription represents a physical description (DSCR) attribute.
	AttributePhysicalDescription AttributeType = "DSCR"
	// AttributeEducation represents an education (EDUC) attribute.
	AttributeEducation AttributeType = "EDUC"
	// AttributeIDNumber represents an identification number (IDNO) attribute.
	AttributeIDNumber AttributeType = "IDNO"
	// AttributeNationality represents a nationality (NATI) attribute.
	AttributeNationality AttributeType = "NATI"
	// AttributeSSN represents a social security number (SSN) attribute.
	AttributeSSN AttributeType = "SSN"
	// AttributeTitle represents a nobility or other title (TITL) attribute.
	AttributeTitle AttributeType = "TITL"
	// AttributeReligion represents a religious affiliation (RELI) attribute.
	AttributeReligion AttributeType = "RELI"
	// AttributeNumberOfChildren represents a number of children (NCHI) attribute.
	AttributeNumberOfChildren AttributeType = "NCHI"
	// AttributeNumberOfMarriages represents a number of marriages (NMR) attribute.
	AttributeNumberOfMarriages AttributeType = "NMR"
	// AttributeProperty represents a property or possessions (PROP) attribute.
	AttributeProperty AttributeType = "PROP"
	// AttributeFact represents a generic fact (FACT) attribute.
	AttributeFact AttributeType = "FACT"
)

// Attribute represents a personal attribute.
//
// Value, TypeDetail, Cause, AgePhrase, HusbandAgePhrase, WifeAgePhrase,
// Agency, ReligiousAffiliation, SortDatePhrase and each Phone, Email, Fax,
// Website and UIDs entry are free text and may contain "\n", where the file
// continued the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type Attribute struct {
	// Type is the attribute type (e.g., AttributeOccupation, AttributeEducation).
	// See the AttributeType constants.
	Type AttributeType `json:",omitempty"`

	// Value is the attribute value, with its CONT/CONC continuation lines
	// folded in (CONT as a newline).
	Value string `json:",omitempty"`

	// Date when the attribute was applicable (optional)
	Date string `json:",omitempty"`

	// ParsedDate is the parsed representation of Date.
	// This is nil if the date string could not be parsed.
	ParsedDate *Date `json:",omitempty"`

	// DateTime is the TIME beneath DATE (GEDCOM 7.0), under the same rules
	// as Event.DateTime.
	DateTime string `json:",omitempty"`

	// DateTags are DATE's extension subtags (a leading underscore), each with
	// its subordinate lines, at levels relative to the DATE line: it is level
	// 0, so a direct subtag is level 1. The decoder fills it with copies of
	// the raw lines, values as written, and the encoder writes it beneath a
	// written DATE, after its TIME and PHRASE, only when the record is written
	// from its entity (#1110). Only level-1 extension tags and their
	// subordinates are written from it.
	DateTags []*Tag `json:",omitempty"`

	// PlaceDetail is where the attribute was applicable (optional), with
	// optional coordinates. It is the sole place carrier;
	// [Attribute.PlaceName] is the nil-safe read path for just the name.
	PlaceDetail *PlaceDetail `json:",omitempty"`

	// TypeDetail is the user-supplied classification of this attribute
	// (TYPE subordinate). It is the Attribute counterpart of
	// Event.EventTypeDetail; Type already holds the tag, so the tag's own
	// TYPE line lands here. Mandatory under IDNO and FACT in 5.5.1, where
	// the attribute has no meaning without it.
	// Per ADR 0003 the raw TYPE tag also remains on Individual.Tags, so
	// callers that hand-walk the raw subtree now have two sources for the
	// same fact — the same dual storage Event.EventTypeDetail already has.
	TypeDetail string `json:",omitempty"`

	// Cause is the cause of the attribute (CAUS subordinate)
	Cause string `json:",omitempty"`

	// Age is the age at the time the attribute applied (AGE subordinate)
	Age string `json:",omitempty"`

	// AgePhrase is the PHRASE under AGE (GEDCOM 7.0), the age in prose.
	// Written beneath its AGE line. With Age empty it is a phrase-only age,
	// which 7.0 allows: 7.0 output writes an empty AGE line to carry it, and
	// 5.x output, where AGE requires a value, writes neither.
	AgePhrase string `json:",omitempty"`

	// AgeTags are AGE's extension subtags, under the same rules as DateTags:
	// written beneath a written AGE, after its PHRASE.
	AgeTags []*Tag `json:",omitempty"`

	// HusbandAge is the husband's age at the time of the attribute (AGE
	// beneath the HUSB subordinate, FAMILY_EVENT_DETAIL). Only a family's
	// attributes and events carry one: the decoder fills it there alone, and
	// the encoder writes it only beneath a family's.
	HusbandAge string `json:",omitempty"`

	// HusbandAgePhrase is the PHRASE under that AGE (GEDCOM 7.0), written
	// beneath it. With HusbandAge empty it is a phrase-only age, under the
	// same rules as AgePhrase.
	HusbandAgePhrase string `json:",omitempty"`

	// HusbandTags are the extension subtags of the HUSB line that carries
	// HusbandAge, and HusbandAgeTags those of the AGE beneath it, under the
	// same rules as DateTags. Each is written only while that HUSB is: beneath
	// a family's event, with a HusbandAge (or, for 7.0 output, a
	// HusbandAgePhrase) to carry.
	HusbandTags    []*Tag `json:",omitempty"`
	HusbandAgeTags []*Tag `json:",omitempty"`

	// WifeAge is the wife's age at the time of the attribute (AGE beneath the
	// WIFE subordinate, FAMILY_EVENT_DETAIL), under the same rules as
	// HusbandAge.
	WifeAge string `json:",omitempty"`

	// WifeAgePhrase is the PHRASE under that AGE (GEDCOM 7.0), under the
	// same rules as HusbandAgePhrase.
	WifeAgePhrase string `json:",omitempty"`

	// WifeTags and WifeAgeTags are the extension subtags of the WIFE line and
	// of its AGE, under the same rules as HusbandTags and HusbandAgeTags.
	WifeTags    []*Tag `json:",omitempty"`
	WifeAgeTags []*Tag `json:",omitempty"`

	// Agency is the responsible agency (AGNC subordinate)
	Agency string `json:",omitempty"`

	// ReligiousAffiliation is the religious denomination associated with the
	// attribute (RELI subordinate)
	ReligiousAffiliation string `json:",omitempty"`

	// Address is the attribute address structure (ADDR subordinate)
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

	// Phone numbers associated with the attribute (PHON subordinate, can repeat)
	Phone []string `json:",omitempty"`

	// Email addresses associated with the attribute (EMAIL subordinate, can repeat)
	Email []string `json:",omitempty"`

	// Fax numbers associated with the attribute (FAX subordinate, can repeat)
	Fax []string `json:",omitempty"`

	// Websites associated with the attribute (WWW subordinate, can repeat)
	Website []string `json:",omitempty"`

	// Restriction notice for privacy controls (RESN subordinate)
	// Common values: "confidential", "locked", "privacy" (or combinations)
	Restriction string `json:",omitempty"`

	// UIDs are unique identifiers for the attribute (UID subordinates,
	// repeatable in GEDCOM 7.0), in file order.
	UIDs []string `json:",omitempty"`

	// SortDate is the date used for sorting attributes (SDATE subordinate, GEDCOM 7.0)
	// Typically in ISO 8601 format (e.g., "1900-01-01")
	SortDate string `json:",omitempty"`

	// SortDateTime is the TIME beneath SDATE (GEDCOM 7.0), under the same
	// rules as Event.SortDateTime.
	SortDateTime string `json:",omitempty"`

	// SortDatePhrase is the PHRASE under SDATE (GEDCOM 7.0). Written only
	// beneath a SortDate.
	SortDatePhrase string `json:",omitempty"`

	// SortDateTags are SDATE's extension subtags, under the same rules as
	// DateTags: written beneath a SortDate, after its TIME and PHRASE.
	SortDateTags []*Tag `json:",omitempty"`

	// SourceCitations are source citations with page/quality details
	SourceCitations []*SourceCitation `json:",omitempty"`

	// Media are references to media objects with optional crop/title
	Media []*MediaLink `json:",omitempty"`

	// Associations are links to individuals associated with this attribute
	// (ASSO subordinate), e.g. witnesses, officiants or godparents
	Associations []*Association `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this attribute
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// LineNumber is the source line of the attribute's own tag (its
	// Tag.LineNumber), or 0 for an attribute not read from a file. Comparing
	// it with Event.LineNumber gives a record's attributes and events in file
	// order, which their two slices do not. It is a property of the source
	// text: edits do not update it and the encoder does not read it.
	LineNumber int `json:",omitempty"`

	// Tags are the attribute's extension subtags that have no typed field (a
	// leading underscore, other than _UID), each with its subordinate lines,
	// at levels relative to the attribute (its own line is level 0). They
	// follow the same rules as Event.Tags.
	Tags []*Tag `json:",omitempty"`
}

// PlaceName returns PlaceDetail.Name, or "" when no place is recorded.
// Safe on a nil receiver and a nil PlaceDetail.
func (a *Attribute) PlaceName() string {
	if a == nil || a.PlaceDetail == nil {
		return ""
	}
	return a.PlaceDetail.Name
}

// SetPlaceName records name as the attribute's place, allocating PlaceDetail if
// the attribute does not have one yet and leaving any existing Form and
// Coordinates intact. Safe on a nil receiver, where it does nothing.
//
// This is the counterpart of [Attribute.PlaceName] and the supported write
// path: assigning through PlaceDetail directly panics on an attribute built
// without one, and leaving PlaceDetail nil means the encoder writes no PLAC
// line at all.
//
// An empty name on an attribute that has no PlaceDetail is a no-op, so threading
// an optional place through this method cannot conjure a placeless PLAC line. To
// clear a place that is already recorded, set PlaceDetail to nil -- calling this
// with an empty name only blanks the name, and a PlaceDetail whose Name is empty
// still encodes as a valueless PLAC line.
func (a *Attribute) SetPlaceName(name string) {
	if a == nil {
		return
	}
	if a.PlaceDetail == nil {
		if name == "" {
			return
		}
		a.PlaceDetail = &PlaceDetail{}
	}
	a.PlaceDetail.Name = name
}

// AllNotes returns this attribute's inline notes followed by the text of any
// shared notes referenced by NoteXRefs, resolved against doc. Shared notes that
// do not resolve are skipped. Returns nil when there are no notes.
func (a *Attribute) AllNotes(doc *Document) []string {
	return allNotes(doc, a.InlineNotes, a.NoteXRefs)
}

// OccurredEvents returns the events recorded as having happened: Events in file
// order, without nil entries and without GEDCOM 7.0 negative assertions
// (IsNegative). It returns nil when there are none, and is safe on a nil
// receiver. The returned slice is new; the events are shared with Events.
// It does not read Event.Occurred, which records only a "Y" payload: a bare
// "1 BIRT" is returned with Occurred false.
func (i *Individual) OccurredEvents() []*Event {
	if i == nil {
		return nil
	}
	return filterEvents(i.Events, false)
}

// NegativeAssertions returns the GEDCOM 7.0 negative assertions (n NO <EVENT>)
// recorded on this individual -- the events with IsNegative set, in file order.
// Each one states that the event did not happen, optionally within its DATE
// period. It returns nil when there are none, and is safe on a nil receiver.
// The returned slice is new; the events are shared with Events.
func (i *Individual) NegativeAssertions() []*Event {
	if i == nil {
		return nil
	}
	return filterEvents(i.Events, true)
}

// BirthEvent returns the first birth event for this individual, or nil if none found.
// A negative assertion (NO BIRT, IsNegative) is not a birth event and is skipped.
func (i *Individual) BirthEvent() *Event {
	if i == nil {
		return nil
	}
	return firstOccurredEvent(i.Events, EventBirth)
}

// DeathEvent returns the first death event for this individual, or nil if none found.
// A negative assertion (NO DEAT, IsNegative) is not a death event and is skipped.
func (i *Individual) DeathEvent() *Event {
	if i == nil {
		return nil
	}
	return firstOccurredEvent(i.Events, EventDeath)
}

// BirthDate returns the parsed birth date for this individual, or nil if no birth event
// or no parsed date is available. It can be a phrase-only date (IsPhrase set, no
// components), which callers such as the validator count as a recorded date.
func (i *Individual) BirthDate() *Date {
	event := i.BirthEvent()
	if event == nil {
		return nil
	}
	return event.ParsedDate
}

// DeathDate returns the parsed death date for this individual, or nil if no death event
// or no parsed date is available. Like BirthDate, it can be a phrase-only date.
func (i *Individual) DeathDate() *Date {
	event := i.DeathEvent()
	if event == nil {
		return nil
	}
	return event.ParsedDate
}

// Name returns the individual's first recorded name, skipping nil entries, or
// nil when there is none. Safe on a nil receiver. Use it instead of indexing
// Names[0], which panics on a nameless individual.
func (i *Individual) Name() *PersonalName {
	if i == nil {
		return nil
	}
	for _, name := range i.Names {
		if name != nil {
			return name
		}
	}
	return nil
}

// FullName returns the Full value of [Individual.Name], or "" when the
// individual has no name. Safe on a nil receiver.
func (i *Individual) FullName() string {
	name := i.Name()
	if name == nil {
		return ""
	}
	return name.Full
}

// BirthPlace returns the place name of [Individual.BirthEvent], or "" when there
// is no birth event or it records no place. Safe on a nil receiver.
func (i *Individual) BirthPlace() string {
	return i.BirthEvent().PlaceName()
}

// DeathPlace returns the place name of [Individual.DeathEvent], or "" when there
// is no death event or it records no place. Safe on a nil receiver.
func (i *Individual) DeathPlace() string {
	return i.DeathEvent().PlaceName()
}

// EventOf returns the first event of the given type, or nil if none found. Like
// BirthEvent, it skips nil entries and negative assertions (IsNegative). Safe on
// a nil receiver.
func (i *Individual) EventOf(eventType EventType) *Event {
	if i == nil {
		return nil
	}
	return firstOccurredEvent(i.Events, eventType)
}

// AttributeOf returns the first attribute of the given type, skipping nil
// entries, or nil if none found. Safe on a nil receiver.
func (i *Individual) AttributeOf(attributeType AttributeType) *Attribute {
	if i == nil {
		return nil
	}
	for _, attr := range i.Attributes {
		if attr != nil && attr.Type == attributeType {
			return attr
		}
	}
	return nil
}

// FamilySearchURL returns the FamilySearch.org URL for this individual's record.
// Returns an empty string if FamilySearchID is not set.
func (i *Individual) FamilySearchURL() string {
	if i.FamilySearchID == "" {
		return ""
	}
	return "https://www.familysearch.org/tree/person/details/" + i.FamilySearchID
}

// Parents returns all parents of this individual: the husband and wife of
// each family the individual is a child of.
//
// A family link counts only when both sides record it (the reciprocal-link
// rule, see IsSpouseIn): the family must name this individual as CHIL and
// the individual must carry a FAMC to it, and a parent must carry a FAMS to
// the family that names them as HUSB or WIFE.
//
// The doc parameter is required for O(1) cross-reference lookups.
// Returns an empty slice if doc is nil, no parents are found, or if
// family/individual xrefs are invalid. Invalid xrefs are silently skipped.
// Order is preserved from the GEDCOM file. ParentLinks returns the same
// parents with the family and pedigree that link them.
func (i *Individual) Parents(doc *Document) []*Individual {
	links := i.ParentLinks(doc)
	if links == nil {
		return nil
	}
	parents := make([]*Individual, len(links))
	for n, link := range links {
		parents[n] = link.Individual
	}
	return parents
}

// Spouses returns all spouses of this individual: the other spouse in each
// family the individual is a spouse in.
//
// A family link counts only when both sides record it (the reciprocal-link
// rule, see IsSpouseIn): this individual and the other spouse must each
// carry a FAMS to the family, and the family must name each as HUSB or WIFE.
//
// The doc parameter is required for O(1) cross-reference lookups.
// Returns an empty slice if doc is nil, no spouses are found, or if
// family/individual xrefs are invalid. Invalid xrefs are silently skipped.
// Handles multiple marriages (multiple FAMS entries).
// Order is preserved from the GEDCOM file.
func (i *Individual) Spouses(doc *Document) []*Individual {
	var spouses []*Individual
	for _, fam := range i.FamiliesAsSpouse(doc) {
		other := fam.HusbandIndividual(doc)
		if fam.Husband == i.XRef {
			other = fam.WifeIndividual(doc)
		}
		if other != nil {
			spouses = append(spouses, other)
		}
	}
	return spouses
}

// Children returns all children of this individual: the children of each
// family the individual is a spouse in.
//
// A family link counts only when both sides record it (the reciprocal-link
// rule, see IsSpouseIn): this individual must carry a FAMS to the family
// that names them as HUSB or WIFE, and each child must carry a FAMC to the
// family that names them as CHIL.
//
// The doc parameter is required for O(1) cross-reference lookups.
// Returns an empty slice if doc is nil, no children are found, or if
// family/individual xrefs are invalid. Invalid xrefs are silently skipped.
// Order is preserved from the GEDCOM file.
func (i *Individual) Children(doc *Document) []*Individual {
	var children []*Individual
	for _, fam := range i.FamiliesAsSpouse(doc) {
		children = append(children, fam.ChildrenIndividuals(doc)...)
	}
	return children
}

// FamiliesAsChild returns the families in which this individual is a child --
// the family records containing this individual's parents.
//
// A family counts only when both sides record the link (the reciprocal-link
// rule, see IsChildIn): the individual's FAMC names it and it names the
// individual as CHIL.
//
// The doc parameter is required for O(1) cross-reference lookups.
// Returns an empty slice if doc is nil, no parental families are found, or if
// family xrefs are invalid. Invalid xrefs are silently skipped.
// Order is preserved from the GEDCOM file.
func (i *Individual) FamiliesAsChild(doc *Document) []*Family {
	if doc == nil {
		return nil
	}

	var families []*Family
	for k := range i.ChildInFamilies {
		link := &i.ChildInFamilies[k]
		if fam := doc.GetFamily(link.FamilyXRef); i.isChildVia(link.FamilyXRef, fam) {
			families = append(families, fam)
		}
	}
	return families
}

// FamiliesAsSpouse returns the families in which this individual is a spouse --
// the family records where this individual is either the husband or the wife.
//
// A family counts only when both sides record the link (the reciprocal-link
// rule, see IsSpouseIn): the individual's FAMS names it and it names the
// individual as HUSB or WIFE.
//
// The doc parameter is required for O(1) cross-reference lookups.
// Returns an empty slice if doc is nil, no spouse families are found, or if
// family xrefs are invalid. Invalid xrefs are silently skipped.
// Order is preserved from the GEDCOM file.
func (i *Individual) FamiliesAsSpouse(doc *Document) []*Family {
	if doc == nil {
		return nil
	}

	var families []*Family
	for k := range i.SpouseInFamilies {
		link := &i.SpouseInFamilies[k]
		if fam := doc.GetFamily(link.FamilyXRef); i.isSpouseVia(link.FamilyXRef, fam) {
			families = append(families, fam)
		}
	}
	return families
}

// ParentLink is one parent of an individual together with the family that
// links them and the child's pedigree in that family.
type ParentLink struct {
	// Individual is the parent: the family's husband or wife.
	Individual *Individual

	// Family is the family in which the child is a child (the FAMC target).
	Family *Family

	// Pedigree is the child's FamilyLink.Pedigree for Family ("birth",
	// "adopted", "foster", "sealing", ...), kept as written; empty when the
	// FAMC line carries no PEDI.
	Pedigree string
}

// ParentLinks returns the same parents as Parents, in the same order, each
// with the family that links them and the pedigree of that link, so birth and
// adoptive parents can be told apart. It follows the reciprocal-link rule as
// Parents does.
//
// The doc parameter is required for O(1) cross-reference lookups.
// Returns an empty slice if doc is nil or no parents are found. Invalid
// family or individual xrefs are silently skipped.
func (i *Individual) ParentLinks(doc *Document) []ParentLink {
	if doc == nil {
		return nil
	}

	var links []ParentLink
	for k := range i.ChildInFamilies {
		link := &i.ChildInFamilies[k]
		fam := doc.GetFamily(link.FamilyXRef)
		if !i.isChildVia(link.FamilyXRef, fam) {
			continue
		}
		for _, parent := range []*Individual{fam.HusbandIndividual(doc), fam.WifeIndividual(doc)} {
			if parent != nil {
				links = append(links, ParentLink{Individual: parent, Family: fam, Pedigree: link.Pedigree})
			}
		}
	}
	return links
}

// Sibling is one sibling of an individual.
type Sibling struct {
	// Individual is the sibling.
	Individual *Individual

	// Family is the family through which they are siblings: for a full
	// sibling, a family both are children of; for a half sibling, the other
	// family of the shared parent, which the sibling is a child of.
	Family *Family

	// Half is true when the sibling is a child of one of the individual's
	// parents in a family the individual is not a child of, such as a child
	// of a parent's other marriage.
	Half bool

	// Parent is the shared parent of a half sibling: the parent whose other
	// family Family is. It is nil for a full sibling, who shares both of
	// Family's parents.
	Parent *Individual

	// Pedigree is the pedigree of the individual's own FAMC link through
	// which the sibling is reached, kept as written ("adopted", "foster",
	// "OTHER", ...): for a full sibling, the link to Family; for a half
	// sibling, the link to Parent. A birth link wins when there are several. It is empty for a birth link (see IsBirthPedigree), so a half
	// sibling through a step-parent, reached by a PEDI OTHER link, can be told
	// from a blood half sibling.
	Pedigree string
}

// Siblings returns this individual's siblings: first the other children of
// each family the individual is a child of (full siblings, Half false), then
// the children of each parent's other families (half siblings, Half true).
// Each sibling appears once, as full if it qualifies as both; the individual
// itself is never included.
//
// A family link counts only when both sides record it (the reciprocal-link
// rule, see IsSpouseIn): the families, parents and siblings are those
// FamiliesAsChild, Parents, FamiliesAsSpouse and Family.ChildrenIndividuals
// return.
//
// Full and half are read from the family records, not from pedigree: children
// of the same family are full siblings even when one is adopted. Each
// sibling's Pedigree gives the individual's own link; use ParentLinks on the
// sibling for theirs.
//
// The doc parameter is required for O(1) cross-reference lookups.
// Returns an empty slice if doc is nil or no siblings are found. Invalid
// family or individual xrefs are silently skipped. Order follows the GEDCOM
// file: families in FAMC order, parents as Parents returns them, then each
// parent's families in FAMS order.
func (i *Individual) Siblings(doc *Document) []Sibling {
	if doc == nil {
		return nil
	}

	seen := map[string]bool{i.XRef: true}
	var siblings []Sibling
	addChildren := func(fam *Family, parent *Individual, pedigree string) {
		if IsBirthPedigree(pedigree) {
			pedigree = ""
		}
		for _, child := range fam.ChildrenIndividuals(doc) {
			if seen[child.XRef] {
				continue
			}
			seen[child.XRef] = true
			siblings = append(siblings, Sibling{
				Individual: child, Family: fam, Half: parent != nil,
				Parent: parent, Pedigree: pedigree,
			})
		}
	}

	var own []*Family
	ownPedigrees := make(map[*Family]string)
	for k := range i.ChildInFamilies {
		link := &i.ChildInFamilies[k]
		fam := doc.GetFamily(link.FamilyXRef)
		if !i.isChildVia(link.FamilyXRef, fam) {
			continue
		}
		prev, ok := ownPedigrees[fam]
		if !ok {
			own = append(own, fam)
		}
		if !ok || (!IsBirthPedigree(prev) && IsBirthPedigree(link.Pedigree)) {
			ownPedigrees[fam] = link.Pedigree
		}
	}
	for _, fam := range own {
		addChildren(fam, nil, ownPedigrees[fam])
	}

	parents, pedigrees := i.parentPedigrees(doc)
	for _, parent := range parents {
		for _, fam := range parent.FamiliesAsSpouse(doc) {
			if _, isOwn := ownPedigrees[fam]; !isOwn {
				addChildren(fam, parent, pedigrees[parent])
			}
		}
	}
	return siblings
}

// parentPedigrees returns each parent once, in Parents order, with the
// pedigree of the individual's link to them, a birth link preferred when
// there are several.
func (i *Individual) parentPedigrees(doc *Document) (parents []*Individual, pedigrees map[*Individual]string) {
	pedigrees = make(map[*Individual]string)
	for _, link := range i.ParentLinks(doc) {
		prev, ok := pedigrees[link.Individual]
		if !ok {
			parents = append(parents, link.Individual)
		}
		if !ok || (!IsBirthPedigree(prev) && IsBirthPedigree(link.Pedigree)) {
			pedigrees[link.Individual] = link.Pedigree
		}
	}
	return parents, pedigrees
}
