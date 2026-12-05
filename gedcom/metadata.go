package gedcom

// ChangeDate represents when a record was created or last modified.
// Used by CHAN (change date) and CREA (creation date) tags.
type ChangeDate struct {
	// Date is the date of the change (in GEDCOM date format)
	Date string `json:",omitempty"`

	// Time is the time of the change (in HH:MM:SS format)
	Time string `json:",omitempty"`

	// DateTags are DATE's extension subtags (a leading underscore), each with
	// its subordinate lines, at levels relative to the DATE line: it is level
	// 0, so a direct subtag is level 1. The decoder fills it with copies of
	// the raw lines, values as written, and the encoder writes it beneath a
	// written Date, after its TIME, only when the record is written from its
	// entity (#1110). Only level-1 extension tags and their subordinates are
	// written from it.
	DateTags []*Tag `json:",omitempty"`

	// NoteXRefs are XRef pointers to shared NOTE/SNOTE records (e.g. "@N1@").
	NoteXRefs []string `json:",omitempty"`

	// InlineNotes are note text values written directly on this change date
	// (NOTE <text> form, including CONT/CONC continuations).
	InlineNotes []string `json:",omitempty"`

	// InlineNoteDetails holds the substructures of the inline notes, under
	// the same rules as Individual.InlineNoteDetails: InlineNoteDetails[i]
	// describes InlineNotes[i]. Keep the two slices in step when adding or
	// removing a note.
	InlineNoteDetails []*InlineNoteDetail `json:",omitempty"`

	// Tags are the extension subtags (a leading underscore) of the CHAN or
	// CREA line, each with its subordinate lines, at levels relative to that
	// line: it is level 0, so a direct subtag is level 1. The decoder fills it
	// with copies of the raw lines, values as written, and the encoder writes
	// it after the typed lines, only when the record is written from its
	// entity. Only level-1 extension tags and their subordinates are written
	// from it.
	Tags []*Tag `json:",omitempty"`
}
