package gedcom

// LDSOrdinanceType represents the type of LDS (Latter-Day Saints) ordinance.
type LDSOrdinanceType string

const (
	// LDSBaptism (BAPL) - LDS baptism for the dead
	LDSBaptism LDSOrdinanceType = "BAPL"

	// LDSConfirmation (CONL) - LDS confirmation
	LDSConfirmation LDSOrdinanceType = "CONL"

	// LDSEndowment (ENDL) - LDS endowment
	LDSEndowment LDSOrdinanceType = "ENDL"

	// LDSInitiatory (INIL) - LDS initiatory, GEDCOM 7.0 only. The encoder
	// drops an ordinance of this type for 5.5 and 5.5.1 output.
	LDSInitiatory LDSOrdinanceType = "INIL"

	// LDSSealingChild (SLGC) - LDS sealing of child to parents
	LDSSealingChild LDSOrdinanceType = "SLGC"

	// LDSSealingSpouse (SLGS) - LDS sealing of husband and wife
	LDSSealingSpouse LDSOrdinanceType = "SLGS"
)

// LDSOrdinance represents an LDS (Latter-Day Saints) ordinance.
// Used by FamilySearch and other LDS genealogy software.
//
// Temple and Place are free text and may contain "\n", where the file
// continued the value on a CONT line; see "Multi-line Text" in the package
// documentation and FEATURES.md.
type LDSOrdinance struct {
	// Type is the ordinance type (BAPL, CONL, ENDL, INIL, SLGC, SLGS)
	Type LDSOrdinanceType `json:",omitempty"`

	// Date is when the ordinance was performed (DATE subordinate)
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

	// Temple is the temple code where the ordinance was performed (TEMP subordinate)
	Temple string `json:",omitempty"`

	// Place is the place where the ordinance was performed (PLAC subordinate).
	// It is authoritative for the PLAC line: the encoder writes PLAC only
	// when Place is non-empty, with Place as its value.
	Place string `json:",omitempty"`

	// PlaceDetail holds the substructures of the ordinance's PLAC (FORM, MAP
	// with LATI/LONG, EXID, LANG, TRAN, NOTE), which GEDCOM 7.0 allows there.
	// The decoder fills it beside Place from the same line, so
	// PlaceDetail.Name repeats Place. The encoder writes its substructures
	// beneath a PLAC written from Place and ignores PlaceDetail.Name; with
	// Place empty no PLAC is written and PlaceDetail is not either.
	PlaceDetail *PlaceDetail `json:",omitempty"`

	// Status is the ordinance status (STAT subordinate, e.g., "COMPLETED").
	// 5.5.1 and 7.0 require a StatusDate beneath it; see StatusDate.
	Status string `json:",omitempty"`

	// StatusDate is the date the status was set (STAT.DATE, GEDCOM 5.5.1 and
	// 7.0), kept as written. Both versions require it beneath STAT: set it
	// for valid 5.5.1 or 7.0 output, since the encoder writes a Status that
	// has no StatusDate alone rather than drop it. 5.5 defines no STAT.DATE,
	// so 5.5 output writes Status alone.
	StatusDate string `json:",omitempty"`

	// StatusTime is the time beneath StatusDate (STAT.DATE.TIME, GEDCOM 7.0),
	// written only beneath a StatusDate and only for 7.0 output.
	StatusTime string `json:",omitempty"`

	// StatusTags are STAT's extension subtags, and StatusDateTags those of
	// the DATE beneath it, under the same rules as DateTags. StatusTags is
	// written beneath a written Status, after its DATE; StatusDateTags beneath
	// a written StatusDate, after its TIME.
	StatusTags     []*Tag `json:",omitempty"`
	StatusDateTags []*Tag `json:",omitempty"`

	// FamilyXRef is the family cross-reference for SLGC (child sealing to parents)
	// Only used with SLGC ordinance type (FAMC subordinate)
	FamilyXRef string `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this ordinance
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// SourceCitations are the citations of the ordinance (SOUR), in file
	// order.
	SourceCitations []*SourceCitation `json:",omitempty"`

	// Tags are the ordinance's extension subtags (a leading underscore), each
	// with its subordinate lines, at levels relative to the ordinance line: it
	// is level 0, so a direct subtag is level 1. The decoder fills it with
	// copies of the raw lines, values as written, and the encoder writes it
	// after the ordinance's typed lines, only when the record is written from
	// its entity. Only level-1 extension tags and their subordinates are written
	// from it.
	Tags []*Tag `json:",omitempty"`
}
