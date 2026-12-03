package gedcom

// ChangeDate represents when a record was created or last modified.
// Used by CHAN (change date) and CREA (creation date) tags.
type ChangeDate struct {
	// Date is the date of the change (in GEDCOM date format)
	Date string `json:",omitempty"`

	// Time is the time of the change (in HH:MM:SS format)
	Time string `json:",omitempty"`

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
}
