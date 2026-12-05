package gedcom

// EventType represents the type of life event.
type EventType string

const (
	// EventBirth represents a birth event.
	EventBirth EventType = "BIRT"
	// EventDeath represents a death event.
	EventDeath EventType = "DEAT"
	// EventBaptism represents a baptism event.
	EventBaptism EventType = "BAPM"
	// EventBurial represents a burial event.
	EventBurial EventType = "BURI"
	// EventCensus represents a census event.
	EventCensus EventType = "CENS"
	// EventChristening represents a christening event.
	EventChristening EventType = "CHR"
	// EventAdoption represents an adoption event.
	EventAdoption EventType = "ADOP"
	// EventResidence represents a residence event.
	EventResidence EventType = "RESI"
	// EventImmigration represents an immigration event.
	EventImmigration EventType = "IMMI"
	// EventEmigration represents an emigration event.
	EventEmigration EventType = "EMIG"

	// EventBarMitzvah represents a Bar Mitzvah event.
	EventBarMitzvah EventType = "BARM"
	// EventBasMitzvah represents a Bas Mitzvah (also Bat Mitzvah) event.
	EventBasMitzvah EventType = "BASM"
	// EventBlessing represents a blessing event.
	EventBlessing EventType = "BLES"
	// EventAdultChristening represents an adult christening event.
	EventAdultChristening EventType = "CHRA"
	// EventConfirmation represents a confirmation event.
	EventConfirmation EventType = "CONF"
	// EventFirstCommunion represents a first communion event.
	EventFirstCommunion EventType = "FCOM"

	// EventGraduation represents a graduation event.
	EventGraduation EventType = "GRAD"
	// EventRetirement represents a retirement event.
	EventRetirement EventType = "RETI"
	// EventNaturalization represents a naturalization event.
	EventNaturalization EventType = "NATU"
	// EventOrdination represents an ordination event.
	EventOrdination EventType = "ORDN"
	// EventProbate represents a probate event.
	EventProbate EventType = "PROB"
	// EventWill represents a will event.
	EventWill EventType = "WILL"
	// EventCremation represents a cremation event.
	EventCremation EventType = "CREM"

	// EventMarriage represents a marriage event.
	EventMarriage EventType = "MARR"
	// EventDivorce represents a divorce event.
	EventDivorce EventType = "DIV"
	// EventEngagement represents an engagement event.
	EventEngagement EventType = "ENGA"
	// EventAnnulment represents an annulment event.
	EventAnnulment EventType = "ANUL"

	// EventMarriageBann represents a marriage bann event.
	EventMarriageBann EventType = "MARB"
	// EventMarriageContract represents a marriage contract event.
	EventMarriageContract EventType = "MARC"
	// EventMarriageLicense represents a marriage license event.
	EventMarriageLicense EventType = "MARL"
	// EventMarriageSettlement represents a marriage settlement event.
	EventMarriageSettlement EventType = "MARS"
	// EventDivorceFiling represents a divorce filing event.
	EventDivorceFiling EventType = "DIVF"

	// EventGeneric represents the generic event tag (EVEN), valid on both
	// individual (INDI) and family (FAM) records. Event.EventTypeDetail (the
	// TYPE subordinate) and Event.Description say what kind of event it is.
	EventGeneric EventType = "EVEN"
)

// Coordinates represents geographic coordinates for a place.
type Coordinates struct {
	// Latitude in GEDCOM format (e.g., "N42.3601")
	Latitude string `json:",omitempty"`

	// Longitude in GEDCOM format (e.g., "W71.0589")
	Longitude string `json:",omitempty"`
}

// PlaceDetail represents a structured place with optional coordinates and format.
//
// Name and Form are free text and may contain "\n", where the file continued
// the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type PlaceDetail struct {
	// Name is the place name string
	Name string `json:",omitempty"`

	// Form is the hierarchical format of the place (e.g., "City, County, State, Country")
	Form string `json:",omitempty"`

	// Language is the language of Name (LANG, GEDCOM 7.0), a BCP 47 tag
	// such as "en". Written only for 7.0 output.
	Language string `json:",omitempty"`

	// Translations are the place name in other languages or scripts (TRAN,
	// GEDCOM 7.0), in file order. Written only for 7.0 output.
	// converter.Convert to 7.0 appends each Phonetic or Romanized variation
	// whose Type names a language.
	Translations []*PlaceTranslation `json:",omitempty"`

	// TranslationTags are the extension subtags of each TRAN, index-aligned
	// with Translations: TranslationTags[i] belongs to Translations[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	TranslationTags [][]*Tag `json:",omitempty"`

	// Phonetic are phonetic variations of the place name (FONE, GEDCOM
	// 5.5.1), in file order. Written only for 5.5.1 output;
	// converter.Convert to 7.0 or 5.5 clears them (to 7.0, moving each whose
	// Type names a language to Translations).
	Phonetic []*PlaceVariation `json:",omitempty"`

	// PhoneticTags are the extension subtags of each FONE, index-aligned
	// with Phonetic: PhoneticTags[i] belongs to Phonetic[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	PhoneticTags [][]*Tag `json:",omitempty"`

	// Romanized are romanized variations of the place name (ROMN, GEDCOM
	// 5.5.1), in file order. Written only for 5.5.1 output;
	// converter.Convert to 7.0 or 5.5 clears them (to 7.0, moving each whose
	// Type names a language to Translations).
	Romanized []*PlaceVariation `json:",omitempty"`

	// RomanizedTags are the extension subtags of each ROMN, index-aligned
	// with Romanized: RomanizedTags[i] belongs to Romanized[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	RomanizedTags [][]*Tag `json:",omitempty"`

	// Coordinates are optional geographic coordinates (MAP/LATI/LONG)
	Coordinates *Coordinates `json:",omitempty"`

	// CoordinatesTags are MAP's extension subtags (a leading underscore),
	// each with its subordinate lines, at levels relative to the MAP line: it
	// is level 0, so a direct subtag is level 1. Coordinates stays
	// comparable, so they live here (#1111). The decoder fills it with
	// copies of the raw lines, values as written, and the encoder writes it
	// beneath a written MAP, after LATI and LONG, only when the record is
	// written from its entity. Only level-1 extension tags and their
	// subordinates are written from it.
	CoordinatesTags []*Tag `json:",omitempty"`

	// ExternalIDs are external identifiers of the place (EXID tags, GEDCOM
	// 7.0), such as a gazetteer entry.
	ExternalIDs []*ExternalID `json:",omitempty"`

	// ExternalIDTags are the extension subtags of each EXID, index-aligned
	// with ExternalIDs: ExternalIDTags[i] belongs to ExternalIDs[i] (#1111);
	// see "Index-aligned Tags" in the package documentation.
	ExternalIDTags [][]*Tag `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this place
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Tags are PLAC's extension subtags (a leading underscore), each with its
	// subordinate lines, at levels relative to the PLAC line: it is level 0, so
	// a direct subtag is level 1. The decoder fills it with copies of the raw
	// lines, values as written, and the encoder writes it after PLAC's typed
	// lines, only when the record is written from its entity. Only level-1
	// extension tags and their subordinates are written from it.
	Tags []*Tag `json:",omitempty"`
}

// PlaceTranslation is a GEDCOM 7.0 translation of a place name (PLAC.TRAN):
// the name in another language or script, with the language it is in.
//
// Value is free text and may contain "\n", where the file continued the
// value on a CONT line; see "Multi-line Text" in the package documentation
// and FEATURES.md.
type PlaceTranslation struct {
	// Value is the translated place name, in the same jurisdictional form as
	// the PLAC it translates.
	Value string `json:",omitempty"`

	// Language is the language of Value (LANG, required by 7.0), a BCP 47
	// tag such as "ja-Latn". The encoder omits it when empty.
	Language string `json:",omitempty"`
}

// PlaceVariation is a GEDCOM 5.5.1 phonetic (FONE) or romanized (ROMN)
// variation of a place name. Like NameVariation, it names the method used
// with TYPE rather than the language 7.0's TRAN records.
//
// Value and Type are free text and may contain "\n", where the file
// continued the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type PlaceVariation struct {
	// Value is the place name variation, in the same jurisdictional form as
	// the PLAC it varies.
	Value string `json:",omitempty"`

	// Type is the method used to produce the variation (TYPE, required by
	// 5.5.1), e.g. "kana" or "romaji". The encoder omits it when empty.
	Type string `json:",omitempty"`
}

// Event represents a life event with date, place, and source information.
//
// Record.Tags remains the lossless store for everything under an event, and
// is what governs what a decoded record writes (see Record.Tags). The event's
// own Tags hold copies of just its untyped extension subtags, so a record
// written from its entity keeps them.
//
// Description, EventTypeDetail, Cause, AgePhrase, HusbandAgePhrase,
// WifeAgePhrase, Agency, ReligiousAffiliation, SortDatePhrase,
// AdoptedByPhrase and each Phone, Email, Fax, Website and UIDs entry are
// free text and may contain "\n", where the file continued the value on a
// CONT line; see "Multi-line Text" in the package documentation and
// FEATURES.md.
type Event struct {
	// Type is the event type (birth, death, marriage, etc.)
	Type EventType `json:",omitempty"`

	// Date is when the event occurred (in GEDCOM date format)
	Date string `json:",omitempty"`

	// ParsedDate is the parsed representation of Date.
	// This is nil if the date string could not be parsed.
	ParsedDate *Date `json:",omitempty"`

	// DateTime is the TIME beneath DATE (GEDCOM 7.0), e.g. "14:30". Written
	// only beneath a DATE line and only for 7.0 output.
	DateTime string `json:",omitempty"`

	// DateTags are DATE's extension subtags (a leading underscore), each with
	// its subordinate lines, at levels relative to the DATE line: it is level
	// 0, so a direct subtag is level 1. The decoder fills it with copies of
	// the raw lines, values as written, and the encoder writes it beneath a
	// written DATE, after its TIME and PHRASE, only when the record is written
	// from its entity (#1110). Only level-1 extension tags and their
	// subordinates are written from it.
	DateTags []*Tag `json:",omitempty"`

	// PlaceDetail is where the event occurred, with optional coordinates.
	// It is the sole place carrier; [Event.PlaceName] is the nil-safe read
	// path for just the name.
	PlaceDetail *PlaceDetail `json:",omitempty"`

	// Description is the event line's own payload, with its CONT/CONC
	// continuation lines folded in (CONT as a newline): the descriptor of a
	// generic EVEN, or any text an exporter writes on a named event, such as
	// the census detail FTM puts on RESI. The bare "Y" occurrence flag of a
	// named event is not a description and leaves it empty (it sets
	// Occurred instead), as does a 7.0 NO assertion. The 5.5.x and 7.0
	// grammars allow only Y or nothing on a named event; the payload is kept
	// anyway (spec-interpretation policy SI-004).
	Description string `json:",omitempty"`

	// EventTypeDetail provides a descriptive type of the event (TYPE subordinate)
	EventTypeDetail string `json:",omitempty"`

	// Cause is the cause of the event (CAUS subordinate)
	Cause string `json:",omitempty"`

	// Age is the age at the time of the event (AGE subordinate)
	Age string `json:",omitempty"`

	// AgePhrase is the PHRASE under AGE (GEDCOM 7.0), the age in prose.
	// Written beneath its AGE line. With Age empty it is a phrase-only age,
	// which 7.0 allows: 7.0 output writes an empty AGE line to carry it, and
	// 5.x output, where AGE requires a value, writes neither.
	AgePhrase string `json:",omitempty"`

	// AgeTags are AGE's extension subtags, under the same rules as DateTags:
	// written beneath a written AGE, after its PHRASE.
	AgeTags []*Tag `json:",omitempty"`

	// HusbandAge is the husband's age at the time of the event (AGE beneath
	// the HUSB subordinate, FAMILY_EVENT_DETAIL). Only a family's events and
	// attributes carry one: the decoder fills it there alone, and the encoder
	// writes it only beneath a family's.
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

	// WifeAge is the wife's age at the time of the event (AGE beneath the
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
	// event (RELI subordinate)
	ReligiousAffiliation string `json:",omitempty"`

	// Address is the event address structure (ADDR subordinate)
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

	// Phone numbers associated with the event (PHON subordinate, can repeat)
	Phone []string `json:",omitempty"`

	// Email addresses associated with the event (EMAIL subordinate, can repeat)
	Email []string `json:",omitempty"`

	// Fax numbers associated with the event (FAX subordinate, can repeat)
	Fax []string `json:",omitempty"`

	// Websites associated with the event (WWW subordinate, can repeat)
	Website []string `json:",omitempty"`

	// Restriction notice for privacy controls (RESN subordinate)
	// Common values: "confidential", "locked", "privacy" (or combinations)
	Restriction string `json:",omitempty"`

	// UIDs are unique identifiers for the event (UID subordinates,
	// repeatable in GEDCOM 7.0), in file order.
	UIDs []string `json:",omitempty"`

	// SortDate is the date used for sorting events (SDATE subordinate, GEDCOM 7.0)
	// Typically in ISO 8601 format (e.g., "1900-01-01")
	SortDate string `json:",omitempty"`

	// SortDateTime is the TIME beneath SDATE (GEDCOM 7.0). Written only
	// beneath a SortDate and only for 7.0 output.
	SortDateTime string `json:",omitempty"`

	// SortDatePhrase is the PHRASE under SDATE (GEDCOM 7.0). Written only
	// beneath a SortDate.
	SortDatePhrase string `json:",omitempty"`

	// SortDateTags are SDATE's extension subtags, under the same rules as
	// DateTags: written beneath a SortDate, after its TIME and PHRASE.
	SortDateTags []*Tag `json:",omitempty"`

	// FamilyXRef is the family the event links the individual to as a
	// child (FAMC subordinate of BIRT, CHR and ADOP), e.g. "@F1@". The
	// encoder writes it only on an individual's BIRT, CHR or ADOP event that
	// is not a NO assertion, the positions every version defines.
	FamilyXRef string `json:",omitempty"`

	// AdoptedBy says which parent adopted the child (ADOP beneath an ADOP
	// event's FAMC: HUSB, WIFE or BOTH). Written only beneath a FamilyXRef,
	// and only on an ADOP event.
	AdoptedBy string `json:",omitempty"`

	// AdoptedByPhrase is the PHRASE under that ADOP (GEDCOM 7.0). Written
	// only beneath an AdoptedBy.
	AdoptedByPhrase string `json:",omitempty"`

	// FamilyXRefTags are the extension subtags of the FAMC line that carries
	// FamilyXRef, and AdoptedByTags those of the ADOP beneath it, under the
	// same rules as DateTags. Each is written only while its line is: beneath
	// a written FamilyXRef, and AdoptedByTags beneath a written AdoptedBy.
	FamilyXRefTags []*Tag `json:",omitempty"`
	AdoptedByTags  []*Tag `json:",omitempty"`

	// IsNegative indicates this is a GEDCOM 7.0 negative assertion.
	// When true, it means the event did NOT occur (e.g., NO MARR = never married).
	// The NO tag is used to record explicit conclusions from research that an event
	// did not happen, which is different from simply having no information.
	// Negated events share Individual.Events and Family.Events with the events
	// that happened; OccurredEvents and NegativeAssertions on either type
	// separate the two.
	IsNegative bool `json:",omitempty"`

	// Occurred records a named event's "Y" payload ("1 DEAT Y"): the event
	// is asserted to have happened even when nothing else about it is known.
	// It is false for a bare "1 DEAT", which says nothing either way. It is
	// not the opposite of IsNegative, and OccurredEvents does not read it.
	// The encoder writes "Y" on the event line, in every version, when
	// Description is empty. A generic EVEN, whose payload is its descriptor,
	// and a NO assertion never carry it.
	Occurred bool `json:",omitempty"`

	// SourceCitations are source citations with page/quality details
	SourceCitations []*SourceCitation `json:",omitempty"`

	// Associations are links to individuals associated with this event
	// (ASSO subordinate), e.g. witnesses, officiants or godparents
	Associations []*Association `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this event
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Media are references to media objects with optional crop/title
	Media []*MediaLink `json:",omitempty"`

	// LineNumber is the source line of the event's own tag (its Tag.LineNumber),
	// or 0 for an event not read from a file. Comparing it with
	// Attribute.LineNumber gives a record's events and attributes in file
	// order, which their two slices do not. It is a property of the source
	// text: edits do not update it and the encoder does not read it.
	LineNumber int `json:",omitempty"`

	// Tags are the event's extension subtags that have no typed field (a
	// leading underscore, other than _UID), each with its subordinate lines,
	// such as an application's "_XYZ value" under BIRT. Levels are relative
	// to the event: its own line is level 0, so a direct subtag is level 1
	// (unlike Record.Tags, whose levels are absolute). The decoder fills it
	// with copies of the raw lines, values as written, and the encoder writes
	// it after the typed lines, re-levelled under the event. Only level-1
	// extension tags and their subordinates are written from it: a standard
	// tag, and any line before the first level-1 tag, is ignored.
	//
	// Like every typed field, it is written only when the record is written
	// from its entity: while Record.Tags is non-empty the encoder writes those
	// lines instead (see the encoder package, "Raw Tags Are Authoritative"), so
	// an edit here reaches the output after encoder.SyncTags or with
	// Record.Tags cleared.
	Tags []*Tag `json:",omitempty"`
}

// PlaceName returns PlaceDetail.Name, or "" when no place is recorded.
// Safe on a nil receiver and a nil PlaceDetail.
func (e *Event) PlaceName() string {
	if e == nil || e.PlaceDetail == nil {
		return ""
	}
	return e.PlaceDetail.Name
}

// SetPlaceName records name as the event's place, allocating PlaceDetail if the
// event does not have one yet and leaving any existing Form and Coordinates
// intact. Safe on a nil receiver, where it does nothing.
//
// This is the counterpart of [Event.PlaceName] and the supported write path:
// assigning through PlaceDetail directly panics on an event built without one,
// and leaving PlaceDetail nil means the encoder writes no PLAC line at all.
//
// An empty name on an event that has no PlaceDetail is a no-op, so threading an
// optional place through this method cannot conjure a placeless PLAC line. To
// clear a place that is already recorded, set PlaceDetail to nil -- calling this
// with an empty name only blanks the name, and a PlaceDetail whose Name is empty
// still encodes as a valueless PLAC line.
func (e *Event) SetPlaceName(name string) {
	if e == nil {
		return
	}
	if e.PlaceDetail == nil {
		if name == "" {
			return
		}
		e.PlaceDetail = &PlaceDetail{}
	}
	e.PlaceDetail.Name = name
}

// AllNotes returns this event's inline notes followed by the text of any
// shared notes referenced by NoteXRefs, resolved against doc. Shared notes that
// do not resolve are skipped. Returns nil when there are no notes.
func (e *Event) AllNotes(doc *Document) []string {
	return allNotes(doc, e.InlineNotes, e.NoteXRefs)
}

// filterEvents returns the non-nil events whose IsNegative equals negative, in
// order, or nil when none match.
func filterEvents(events []*Event, negative bool) []*Event {
	var out []*Event
	for _, event := range events {
		if event != nil && event.IsNegative == negative {
			out = append(out, event)
		}
	}
	return out
}

// firstOccurredEvent returns the first non-nil, non-negated event of the given
// type, or nil when there is none.
func firstOccurredEvent(events []*Event, eventType EventType) *Event {
	for _, event := range events {
		if event != nil && !event.IsNegative && event.Type == eventType {
			return event
		}
	}
	return nil
}
