package encoder

import (
	"slices"
	"strconv"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/alignedtags"
	"github.com/cacack/gedcom-go/v3/internal/concsplit"
)

// textToTags converts a potentially multiline string value to GEDCOM tags.
// The first line becomes the primary tag at the specified level, and subsequent
// lines become CONT (continuation) tags at level+1.
//
// When opts is provided and DisableLineWrap is false, lines exceeding
// MaxLineLength, or the room a 255-byte line leaves after its level and tag,
// are automatically split using CONC tags (see lineWrapLength).
// Each line is escaped for the output version before the split (opts.text), so
// the escaped line is what has to fit, and [concsplit.Split] never cuts inside
// an escaped "@@". Where the lines are cut is [concsplit.Fold]'s rule, which
// gedcom.Record.SetFullValue shares.
//
// Examples:
//   - "Single line" -> [TAG value="Single line"]
//   - "Line1\nLine2" -> [TAG value="Line1", CONT value="Line2"]
//   - "" -> [TAG value=""]
//   - "Very long line..." -> [TAG value="Very long...", CONC value="line..."]
func textToTags(value string, level int, tagName string, opts *EncodeOptions) []*gedcom.Tag {
	return xrefTextToTags(value, level, "", tagName, opts)
}

// xrefTextToTags is textToTags for a line that also carries xref, the
// identifier of a record whose level-0 line holds text (a NOTE or SNOTE).
func xrefTextToTags(value string, level int, xref, tagName string, opts *EncodeOptions) []*gedcom.Tag {
	segments := concsplit.Fold(value, lineWrapLength(opts, level, xref, tagName), opts.text)
	tags := make([]*gedcom.Tag, len(segments))
	tags[0] = &gedcom.Tag{Level: level, Tag: tagName, Value: segments[0].Value}
	for i, seg := range segments[1:] {
		tags[i+1] = &gedcom.Tag{Level: level + 1, Tag: seg.Tag, Value: seg.Value}
	}
	return tags
}

// appendPhrase appends a GEDCOM 7.0 PHRASE line at level when phrase is
// non-empty. Callers invoke it right after writing the value the PHRASE
// qualifies, so a phrase is never written without its value (ADR 0010).
func appendPhrase(tags []*gedcom.Tag, phrase string, level int, opts *EncodeOptions) []*gedcom.Tag {
	if phrase == "" {
		return tags
	}
	return append(tags, &gedcom.Tag{Level: level, Tag: "PHRASE", Value: opts.text(phrase)})
}

// ageToTags writes an AGE line at level with its GEDCOM 7.0 PHRASE beneath.
// A phrase-only age (GEDCOM 7.0 allows an empty AGE payload qualified only by
// a PHRASE) writes an AGE with an empty value so the PHRASE has a line to
// qualify, for 7.0 output only: 5.x output writes no empty AGE line, as
// dateToTags writes no empty DATE line there.
func ageToTags(age, phrase string, level int, opts *EncodeOptions) []*gedcom.Tag {
	if age == "" && (phrase == "" || !opts.is70()) {
		return nil
	}
	tags := []*gedcom.Tag{{Level: level, Tag: "AGE", Value: opts.text(age)}}
	return appendPhrase(tags, phrase, level+1, opts)
}

// dateToTags writes a DATE line at level with its GEDCOM 7.0 TIME (timeOfDay)
// and PHRASE beneath. The PHRASE comes from parsed.PhraseSubstructure and is
// written for 7.0 output only; 5.x output drops it rather than folding it into
// the value, as the converter does on a 7.0 downgrade. A phrase-only date
// writes a DATE with an empty value so the PHRASE has a line to qualify. TIME
// is written only beneath a DATE line, and dropped for 5.x output, as
// ldsStatusToTags drops a status TIME.
func dateToTags(date string, parsed *gedcom.Date, timeOfDay string, level int, opts *EncodeOptions) []*gedcom.Tag {
	phrase := ""
	if opts.is70() {
		phrase = parsed.PhraseSubstructure(date)
	}
	if date == "" && phrase == "" {
		return nil
	}
	tags := []*gedcom.Tag{{Level: level, Tag: "DATE", Value: opts.text(date)}}
	tags = appendTime(tags, timeOfDay, level+1, opts)
	return appendPhrase(tags, phrase, level+1, opts)
}

// appendTime appends a GEDCOM 7.0 TIME line at level when timeOfDay is
// non-empty and the output does not lack 7.0.
func appendTime(tags []*gedcom.Tag, timeOfDay string, level int, opts *EncodeOptions) []*gedcom.Tag {
	if timeOfDay == "" || opts.outputLacks(gedcom.Version70) {
		return tags
	}
	return append(tags, &gedcom.Tag{Level: level, Tag: "TIME", Value: opts.text(timeOfDay)})
}

// notesToTags writes the NOTE lines for a structure at level, in order: the
// shared-note XRef pointers first (emitted as "NOTE @Nn@"; writeRecord retags a
// 7.0 pointer to an SNOTE record as SNOTE, see retagSharedNotePointers), then
// the inline note text with its CONT/CONC lines. Every writer that emits notes
// goes through here, so notes are resolved in exactly one place -- the
// invariant TestDecodedNotesEncodeOnce asserts.
//
// The two are written differently because they are different things: a pointer
// verbatim, and text escaped by textToTags, so inline text shaped like a
// pointer ("@I1@") is written "@@I1@" and does not re-decode as a link to
// whatever record carries that identifier (#708).
func notesToTags(noteXRefs, inlineNotes []string, level int, opts *EncodeOptions) []*gedcom.Tag {
	return notesWithDetailsToTags(noteXRefs, inlineNotes, nil, level, opts)
}

// notesWithDetailsToTags is notesToTags for an owner that types the
// substructures of its inline notes: details[i], when present, writes the
// MIME, LANG, TRAN and SOUR lines beneath InlineNotes[i]. An entry past the end of
// inlineNotes has no note to qualify and is not written.
func notesWithDetailsToTags(
	noteXRefs, inlineNotes []string, details []*gedcom.InlineNoteDetail, level int, opts *EncodeOptions,
) []*gedcom.Tag {
	tags := make([]*gedcom.Tag, 0, len(noteXRefs)+len(inlineNotes))
	for _, xref := range noteXRefs {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "NOTE", Value: xref})
	}
	for i, note := range inlineNotes {
		tags = append(tags, textToTags(note, level, "NOTE", opts)...)
		if i < len(details) {
			tags = append(tags, inlineNoteDetailToTags(details[i], level+1, opts)...)
		}
	}
	return tags
}

// inlineNoteDetailToTags writes an inline note's MIME, LANG, TRAN and SOUR
// lines at level, in the order GEDCOM 7.0's NOTE_STRUCTURE gives them. The
// citations are dropped for 5.5.1 output, which defines no SOUR beneath a
// NOTE. A nil detail writes nothing.
func inlineNoteDetailToTags(detail *gedcom.InlineNoteDetail, level int, opts *EncodeOptions) []*gedcom.Tag {
	if detail == nil {
		return nil
	}
	tags := appendTextQualifiers(nil, detail.MIME, detail.Language, level, opts)
	for k, tran := range detail.Translations {
		tags = append(tags, withExtensionTags(sharedNoteTranslationToTags(tran, level, opts), alignedtags.At(detail.TranslationTags, k))...)
	}
	if !opts.outputIs(gedcom.Version551) {
		for _, cite := range detail.SourceCitations {
			tags = append(tags, sourceCitationToTags(cite, level, opts)...)
		}
	}
	// Extension subtags (#1105), relative to NOTE, whose line is one level up.
	return append(tags, relativeExtensionTags(detail.Tags, nil, level-1)...)
}

// lineWrapLength returns the length past which textToTags cuts the value of
// the line opened by level, xref and tagName with CONC, or 0 for no cut: the
// smaller of MaxLineLength and what keeps that line and its CONT/CONC lines
// within 255 bytes ([concsplit.ValueLength], the converter's rule too;
// spec-interpretation policy SI-008). Each later piece is written as CONC, so
// there must be no cut for GEDCOM 7.0 output, which has no CONC: the encoder
// entry points arrange that through [EncodeOptions.forOutput], which sets
// DisableLineWrap for 7.0.
func lineWrapLength(opts *EncodeOptions, level int, xref, tagName string) int {
	if opts != nil && opts.DisableLineWrap {
		return 0
	}
	return concsplit.ValueLength(opts.effectiveMaxLineLength(), level, xref, tagName, level+1)
}

// entityToTags converts an entity to tags based on record type.
// Returns nil if no conversion is needed (entity is nil or type not supported).
//
// Every *ToTags writer below returns nil for a nil argument, which is what makes
// a nil element in a hand-built slice harmless: the loops append the writer's
// result without inspecting the element, and appending nothing is a no-op. Only
// externalIDsToTags, which reads its elements inline instead of delegating,
// skips nils itself. Callers construct these values, so a nil element is a
// caller bug the encoder cannot repair -- but it carries no data, so skipping it
// loses nothing and keeps the document encodable. gedcom.Visit and gedcom.Apply
// walk the same entities the same way. See the package documentation for the
// full nil policy.
//
//nolint:gocyclo // Type switch for all GEDCOM record types requires many cases
func entityToTags(record *gedcom.Record, opts *EncodeOptions) []*gedcom.Tag {
	if record.Entity == nil {
		return nil
	}

	switch record.Type {
	case gedcom.RecordTypeIndividual:
		if indi, ok := record.Entity.(*gedcom.Individual); ok {
			return individualToTags(indi, opts)
		}
	case gedcom.RecordTypeFamily:
		if fam, ok := record.Entity.(*gedcom.Family); ok {
			return familyToTags(fam, opts)
		}
	case gedcom.RecordTypeSource:
		if src, ok := record.Entity.(*gedcom.Source); ok {
			return sourceToTags(src, opts)
		}
	case gedcom.RecordTypeSubmitter:
		if subm, ok := record.Entity.(*gedcom.Submitter); ok {
			return submitterToTags(subm, opts)
		}
	case gedcom.RecordTypeSubmission:
		if subn, ok := record.Entity.(*gedcom.Submission); ok {
			return submissionToTags(subn, opts)
		}
	case gedcom.RecordTypeRepository:
		if repo, ok := record.Entity.(*gedcom.Repository); ok {
			return repositoryToTags(repo, opts)
		}
	case gedcom.RecordTypeNote:
		// A Note's body, Text, is written by entityRecordText as the level-0
		// value plus CONT/CONC; this path writes its substructures.
		if note, ok := record.Entity.(*gedcom.Note); ok {
			return noteToTags(note, opts)
		}
	case gedcom.RecordTypeMedia:
		if media, ok := record.Entity.(*gedcom.MediaObject); ok {
			return mediaObjectToTags(media, opts)
		}
	case gedcom.RecordTypeSharedNote:
		if snote, ok := record.Entity.(*gedcom.SharedNote); ok {
			return sharedNoteToTags(snote, opts)
		}
	}

	return nil
}

// individualToTags converts an Individual entity to GEDCOM tags.
//
//nolint:gocyclo // Converting all individual fields requires handling many cases
func individualToTags(indi *gedcom.Individual, opts *EncodeOptions) []*gedcom.Tag {
	if indi == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// Restriction notice (level 1) - RESN, first as every version orders it
	if indi.Restriction != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "RESN", Value: opts.text(indi.Restriction)})
	}

	// Names (level 1)
	for _, name := range indi.Names {
		tags = append(tags, nameToTags(name, 1, opts)...)
	}

	// Sex (level 1)
	tags = append(tags, sexToTags(indi, opts)...)

	// Events (level 1) - BIRT, DEAT, etc.
	for _, event := range indi.Events {
		tags = append(tags, eventToTags(event, 1, opts)...)
	}

	// Attributes (level 1) - OCCU, EDUC, etc.
	for _, attr := range indi.Attributes {
		tags = append(tags, attributeToTags(attr, 1, opts)...)
	}

	// LDS Ordinances (level 1) - BAPL, CONL, ENDL, INIL, SLGC
	for _, ord := range indi.LDSOrdinances {
		tags = append(tags, ldsOrdinanceToTags(ord, 1, opts)...)
	}

	// Family links as child (level 1) - FAMC
	for i := range indi.ChildInFamilies {
		tags = append(tags, familyLinkToTags(&indi.ChildInFamilies[i], "FAMC", 1, opts)...)
	}

	// Family links as spouse (level 1) - FAMS
	for i := range indi.SpouseInFamilies {
		tags = append(tags, familyLinkToTags(&indi.SpouseInFamilies[i], "FAMS", 1, opts)...)
	}

	// Associations (level 1) - ASSO
	for _, assoc := range indi.Associations {
		tags = append(tags, associationToTags(assoc, 1, opts)...)
	}

	// Aliases and submitter interests (level 1) - ALIA, ANCI, DESI, in
	// GEDCOM 7.0 order after ASSO. Each value is a pointer, written as is.
	for k, alias := range indi.Aliases {
		if alias != nil {
			lines := appendPhrase([]*gedcom.Tag{{Level: 1, Tag: "ALIA", Value: alias.IndividualXRef}}, alias.Phrase, 2, opts)
			tags = append(tags, withExtensionTags(lines, alignedtags.At(indi.AliasTags, k))...)
		}
	}
	tags = appendPointers(tags, "ANCI", indi.AncestorInterestXRefs, 1)
	tags = appendPointers(tags, "DESI", indi.DescendantInterestXRefs, 1)

	// Source citations (level 1) - SOUR
	for _, cite := range indi.SourceCitations {
		tags = append(tags, sourceCitationToTags(cite, 1, opts)...)
	}

	// Notes (level 1) - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(indi.NoteXRefs, indi.InlineNotes, indi.InlineNoteDetails, 1, opts)...)

	// Media links (level 1) - OBJE
	for _, media := range indi.Media {
		tags = append(tags, mediaLinkToTags(media, 1, opts)...)
	}

	// Change date (level 1) - CHAN
	if indi.ChangeDate != nil {
		tags = append(tags, changeDateToTags(indi.ChangeDate, 1, "CHAN", opts)...)
	}

	// Creation date (level 1) - CREA (GEDCOM 7.0)
	if indi.CreationDate != nil {
		tags = append(tags, changeDateToTags(indi.CreationDate, 1, "CREA", opts)...)
	}

	// Reference numbers (level 1) - REFN, each with its optional TYPE
	tags = append(tags, refNumbersToTags(indi.RefNumbers, indi.RefNumberTags, opts)...)

	// UIDs (level 1)
	tags = append(tags, uidsToTags(indi.UIDs, 1, opts)...)

	// External IDs (level 1) - EXID (GEDCOM 7.0)
	tags = append(tags, externalIDsToTags(indi.ExternalIDs, indi.ExternalIDTags, 1, opts)...)

	// FamilySearch Family Tree ID (level 1) - _FSFTID, escaped like any other
	// text so a pointer-shaped id is not written as an XRef pointer.
	if indi.FamilySearchID != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "_FSFTID", Value: opts.text(indi.FamilySearchID)})
	}

	return tags
}

// appendPointers appends one tag line at level per pointer, each written as
// is: a pointer is not text, so it is not escaped.
func appendPointers(tags []*gedcom.Tag, tag string, xrefs []string, level int) []*gedcom.Tag {
	for _, xref := range xrefs {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: tag, Value: xref})
	}
	return tags
}

// familyToTags converts a Family entity to GEDCOM tags.
//
//nolint:gocyclo // Converting all family fields requires handling many cases
func familyToTags(fam *gedcom.Family, opts *EncodeOptions) []*gedcom.Tag {
	if fam == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// Restriction notice (level 1) - RESN, first as every version orders it
	if fam.Restriction != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "RESN", Value: opts.text(fam.Restriction)})
	}

	// Husband (level 1) - HUSB
	if fam.Husband != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "HUSB", Value: fam.Husband})
		tags = appendPhrase(tags, fam.HusbandPhrase, 2, opts)
		tags = append(tags, relativeExtensionTags(fam.HusbandTags, nil, 1)...)
	}

	// Wife (level 1) - WIFE
	if fam.Wife != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "WIFE", Value: fam.Wife})
		tags = appendPhrase(tags, fam.WifePhrase, 2, opts)
		tags = append(tags, relativeExtensionTags(fam.WifeTags, nil, 1)...)
	}

	// Children (level 1) - CHIL, each with its _FREL/_MREL from ChildLinks
	tags = append(tags, childrenToTags(fam, opts)...)

	// Events (level 1) - MARR, DIV, etc.
	for _, event := range fam.Events {
		if event == nil {
			continue
		}
		tags = append(tags, withSpouseAges(eventToTags(event, 1, opts),
			&spouseAge{event.HusbandAge, event.HusbandAgePhrase, event.HusbandTags, event.HusbandAgeTags},
			&spouseAge{event.WifeAge, event.WifeAgePhrase, event.WifeTags, event.WifeAgeTags}, opts)...)
	}

	// Attributes (level 1) - NCHI, FACT (CENS and RESI decode as Events), etc.
	for _, attr := range fam.Attributes {
		if attr == nil {
			continue
		}
		tags = append(tags, withSpouseAges(attributeToTags(attr, 1, opts),
			&spouseAge{attr.HusbandAge, attr.HusbandAgePhrase, attr.HusbandTags, attr.HusbandAgeTags},
			&spouseAge{attr.WifeAge, attr.WifeAgePhrase, attr.WifeTags, attr.WifeAgeTags}, opts)...)
	}

	// Associations (level 1) - ASSO, which only 7.0 defines on a family
	if !opts.outputLacks(gedcom.Version70) {
		for _, assoc := range fam.Associations {
			tags = append(tags, associationToTags(assoc, 1, opts)...)
		}
	}

	// LDS Ordinances (level 1) - SLGS
	for _, ord := range fam.LDSOrdinances {
		tags = append(tags, ldsOrdinanceToTags(ord, 1, opts)...)
	}

	// Source citations (level 1) - SOUR
	for _, cite := range fam.SourceCitations {
		tags = append(tags, sourceCitationToTags(cite, 1, opts)...)
	}

	// Notes (level 1) - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(fam.NoteXRefs, fam.InlineNotes, fam.InlineNoteDetails, 1, opts)...)

	// Media links (level 1) - OBJE
	for _, media := range fam.Media {
		tags = append(tags, mediaLinkToTags(media, 1, opts)...)
	}

	// Change date (level 1) - CHAN
	if fam.ChangeDate != nil {
		tags = append(tags, changeDateToTags(fam.ChangeDate, 1, "CHAN", opts)...)
	}

	// Creation date (level 1) - CREA (GEDCOM 7.0)
	if fam.CreationDate != nil {
		tags = append(tags, changeDateToTags(fam.CreationDate, 1, "CREA", opts)...)
	}

	// Reference numbers (level 1) - REFN, each with its optional TYPE
	tags = append(tags, refNumbersToTags(fam.RefNumbers, fam.RefNumberTags, opts)...)

	// UIDs (level 1)
	tags = append(tags, uidsToTags(fam.UIDs, 1, opts)...)

	// External IDs (level 1) - EXID (GEDCOM 7.0)
	tags = append(tags, externalIDsToTags(fam.ExternalIDs, fam.ExternalIDTags, 1, opts)...)

	return tags
}

// sourceToTags converts a Source entity to GEDCOM tags.
//
//nolint:gocyclo // Converting all source fields requires handling many cases
func sourceToTags(src *gedcom.Source, opts *EncodeOptions) []*gedcom.Tag {
	if src == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// Data (level 1) - DATA, with the events recorded, agency and notes
	tags = append(tags, sourceDataToTags(src.Data, opts)...)

	// Title (level 1) - TITL (with CONT/CONC for multiline/long)
	if src.Title != "" {
		tags = append(tags, withExtensionTags(textToTags(src.Title, 1, "TITL", opts), src.TitleTags)...)
	}

	// Abbreviation (level 1) - ABBR
	if src.Abbreviation != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "ABBR", Value: opts.text(src.Abbreviation)})
	}

	// Author (level 1) - AUTH (with CONT/CONC for multiline/long)
	if src.Author != "" {
		tags = append(tags, withExtensionTags(textToTags(src.Author, 1, "AUTH", opts), src.AuthorTags)...)
	}

	// Publication (level 1) - PUBL (with CONT/CONC for multiline/long)
	if src.Publication != "" {
		tags = append(tags, withExtensionTags(textToTags(src.Publication, 1, "PUBL", opts), src.PublicationTags)...)
	}

	// Text (level 1) - TEXT (with CONT/CONC for multiline/long)
	if src.Text != "" {
		tags = append(tags, textToTags(src.Text, 1, "TEXT", opts)...)
		tags = appendTextQualifiers(tags, src.TextMIME, src.TextLanguage, 2, opts)
		tags = append(tags, relativeExtensionTags(src.TextTags, nil, 1)...)
	}

	// Repository links (level 1) - REPO, one per link
	for _, link := range src.RepositoryLinks {
		tags = append(tags, sourceRepositoryLinkToTags(link, opts)...)
	}

	// Media links (level 1) - OBJE
	for _, media := range src.Media {
		tags = append(tags, mediaLinkToTags(media, 1, opts)...)
	}

	// Notes (level 1) - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(src.NoteXRefs, src.InlineNotes, src.InlineNoteDetails, 1, opts)...)

	// Change date (level 1) - CHAN
	if src.ChangeDate != nil {
		tags = append(tags, changeDateToTags(src.ChangeDate, 1, "CHAN", opts)...)
	}

	// Creation date (level 1) - CREA (GEDCOM 7.0)
	if src.CreationDate != nil {
		tags = append(tags, changeDateToTags(src.CreationDate, 1, "CREA", opts)...)
	}

	// Reference numbers (level 1) - REFN, each with its optional TYPE
	tags = append(tags, refNumbersToTags(src.RefNumbers, src.RefNumberTags, opts)...)

	// UIDs (level 1)
	tags = append(tags, uidsToTags(src.UIDs, 1, opts)...)

	// External IDs (level 1) - EXID (GEDCOM 7.0)
	tags = append(tags, externalIDsToTags(src.ExternalIDs, src.ExternalIDTags, 1, opts)...)

	return tags
}

// sourceDataToTags converts a source record's DATA structure to GEDCOM tags at
// level 1: DATA, each EVEN with its DATE (and PHRASE) and PLAC, AGNC, and
// notes.
func sourceDataToTags(data *gedcom.SourceData, opts *EncodeOptions) []*gedcom.Tag {
	if data == nil {
		return nil
	}

	tags := []*gedcom.Tag{{Level: 1, Tag: "DATA"}}
	for k, event := range data.Events {
		if event == nil {
			continue
		}
		lines := []*gedcom.Tag{{Level: 2, Tag: "EVEN", Value: opts.text(event.Types)}}
		if event.Date != "" {
			date := appendPhrase([]*gedcom.Tag{{Level: 3, Tag: "DATE", Value: opts.text(event.Date)}}, event.DatePhrase, 4, opts)
			lines = append(lines, withExtensionTags(date, alignedtags.At(data.EventDateTags, k))...)
		}
		if event.PlaceDetail != nil {
			lines = append(lines, placeToTags(event.PlaceDetail, 3, opts)...)
		}
		tags = append(tags, withExtensionTags(lines, alignedtags.At(data.EventTags, k))...)
	}
	if data.Agency != "" {
		tags = append(tags, &gedcom.Tag{Level: 2, Tag: "AGNC", Value: opts.text(data.Agency)})
	}
	tags = append(tags, notesWithDetailsToTags(data.NoteXRefs, data.InlineNotes, data.InlineNoteDetails, 2, opts)...)

	// Extension subtags (#1105), relative to DATA.
	tags = append(tags, relativeExtensionTags(data.Tags, nil, 1)...)

	return tags
}

// appendTextQualifiers appends the GEDCOM 7.0 MIME and LANG qualifiers of a
// TEXT line at level, each only when set.
func appendTextQualifiers(tags []*gedcom.Tag, mime, lang string, level int, opts *EncodeOptions) []*gedcom.Tag {
	if mime != "" {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "MIME", Value: opts.text(mime)})
	}
	if lang != "" {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "LANG", Value: opts.text(lang)})
	}
	return tags
}

// repositoryLinkIsDegenerate reports whether a link carries neither pointer,
// inline name, nor any subordinate data. Encoding one would emit a meaningless
// bare `1 REPO` that round-trips as an empty inline repository.
func repositoryLinkIsDegenerate(link *gedcom.SourceRepositoryLink) bool {
	hasInlineName := link.Inline != nil && link.Inline.Name != ""
	hasNotes := len(link.NoteXRefs) > 0 || len(link.InlineNotes) > 0
	return link.XRef == "" && !hasInlineName && !hasCallNumber(link.CallNumbers) && !hasNotes
}

// hasCallNumber reports whether calns holds at least one non-nil entry, i.e.
// whether encoding the link would write any CALN line.
func hasCallNumber(calns []*gedcom.CallNumber) bool {
	for _, caln := range calns {
		if caln != nil {
			return true
		}
	}
	return false
}

// sourceRepositoryLinkToTags converts a SourceRepositoryLink to GEDCOM tags,
// emitting the REPO pointer (or inline NAME) plus CALN (each with its optional
// MEDI and MEDI.PHRASE) and NOTE subordinates.
func sourceRepositoryLinkToTags(link *gedcom.SourceRepositoryLink, opts *EncodeOptions) []*gedcom.Tag {
	if link == nil || repositoryLinkIsDegenerate(link) {
		return nil
	}

	var tags []*gedcom.Tag

	if link.XRef != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "REPO", Value: link.XRef})
	} else {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "REPO"})
		if link.Inline != nil && link.Inline.Name != "" {
			tags = append(tags, &gedcom.Tag{Level: 2, Tag: "NAME", Value: opts.text(link.Inline.Name)})
		}
	}

	// Call numbers (level 2) - CALN, each with an optional MEDI (level 3)
	// and, under MEDI, an optional PHRASE (level 4, GEDCOM 7.0).
	// Each CALN's and MEDI's extension subtags (#1111) follow their lines.
	for k, caln := range link.CallNumbers {
		if caln == nil {
			continue
		}
		lines := []*gedcom.Tag{{Level: 2, Tag: "CALN", Value: opts.text(caln.Value)}}
		// A PHRASE has no other parent than MEDI, so a phrase set without a
		// media type still writes a valueless MEDI to carry it.
		if caln.MediaType != "" || caln.MediaPhrase != "" {
			medi := appendPhrase([]*gedcom.Tag{{Level: 3, Tag: "MEDI", Value: opts.text(caln.MediaType)}}, caln.MediaPhrase, 4, opts)
			lines = append(lines, withExtensionTags(medi, alignedtags.At(link.CallNumberMediaTypeTags, k))...)
		}
		tags = append(tags, withExtensionTags(lines, alignedtags.At(link.CallNumberTags, k))...)
	}

	// Per-link notes (level 2) - NOTE (with CONT/CONC for multiline/long).
	tags = append(tags, notesWithDetailsToTags(link.NoteXRefs, link.InlineNotes, link.InlineNoteDetails, 2, opts)...)

	// Extension subtags (#1105), relative to REPO.
	tags = append(tags, relativeExtensionTags(link.Tags, nil, 1)...)

	return tags
}

// submitterToTags converts a Submitter entity to GEDCOM tags.
func submitterToTags(subm *gedcom.Submitter, opts *EncodeOptions) []*gedcom.Tag {
	if subm == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// Name (level 1) - NAME
	if subm.Name != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "NAME", Value: opts.text(subm.Name)})
	}

	// Address (level 1) - ADDR
	if subm.Address != nil {
		tags = append(tags, addressToTags(subm.Address, subm.AddressTags, 1, opts)...)
	}

	// Contact details (level 1) - PHON, EMAIL, FAX, WWW, in ADDRESS_STRUCTURE
	// grammar order after ADDR.
	tags = append(tags, contactTags(subm.Phone, subm.Email, subm.Fax, subm.Website, 1, opts)...)

	// Media links (level 1) - OBJE, before LANG as 5.5.1 and 7.0 order them
	for _, media := range subm.Media {
		tags = append(tags, mediaLinkToTags(media, 1, opts)...)
	}

	// Languages (level 1) - LANG
	for _, lang := range subm.Language {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "LANG", Value: opts.text(lang)})
	}

	// Identifiers (level 1) - REFN, UID, EXID (GEDCOM 7.0)
	// Emitted before NOTE to match GEDCOM 7 structure order (IDENTIFIER_STRUCTURE
	// precedes NOTE_STRUCTURE) and the placement used by the other record writers.
	tags = append(tags, refNumbersToTags(subm.RefNumbers, subm.RefNumberTags, opts)...)
	tags = append(tags, uidsToTags(subm.UIDs, 1, opts)...)
	tags = append(tags, externalIDsToTags(subm.ExternalIDs, subm.ExternalIDTags, 1, opts)...)

	// Notes (level 1) - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(subm.NoteXRefs, subm.InlineNotes, subm.InlineNoteDetails, 1, opts)...)

	// Change and creation dates (level 1) - CHAN, CREA (GEDCOM 7.0)
	tags = append(tags, changeDateToTags(subm.ChangeDate, 1, "CHAN", opts)...)
	tags = append(tags, changeDateToTags(subm.CreationDate, 1, "CREA", opts)...)

	return tags
}

// submissionToTags converts a Submission entity to GEDCOM tags, in the
// SUBMISSION_RECORD order of GEDCOM 5.5.1.
func submissionToTags(subn *gedcom.Submission, opts *EncodeOptions) []*gedcom.Tag {
	if subn == nil {
		return nil
	}

	var tags []*gedcom.Tag
	// SUBM is a pointer, written verbatim; the rest are text.
	if subn.SubmitterXRef != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "SUBM", Value: subn.SubmitterXRef})
	}
	scalars := []struct{ tag, value string }{
		{"FAMF", subn.FamilyFileName},
		{"TEMP", subn.TempleCode},
		{"ANCE", subn.AncestorGenerations},
		{"DESC", subn.DescendantGenerations},
		{"ORDI", subn.OrdinanceProcessFlag},
		{"RIN", subn.AutomatedRecordID},
	}
	for _, s := range scalars {
		if s.value != "" {
			tags = append(tags, &gedcom.Tag{Level: 1, Tag: s.tag, Value: opts.text(s.value)})
		}
	}

	// Notes (level 1) - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesToTags(subn.NoteXRefs, subn.InlineNotes, 1, opts)...)

	return append(tags, changeDateToTags(subn.ChangeDate, 1, "CHAN", opts)...)
}

// repositoryToTags converts a Repository entity to GEDCOM tags.
func repositoryToTags(repo *gedcom.Repository, opts *EncodeOptions) []*gedcom.Tag {
	if repo == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// Name (level 1) - NAME
	if repo.Name != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "NAME", Value: opts.text(repo.Name)})
	}

	// Address (level 1) - ADDR
	if repo.Address != nil {
		tags = append(tags, addressToTags(repo.Address, repo.AddressTags, 1, opts)...)
	}

	// Contact details (level 1) - PHON, EMAIL, FAX, WWW, in ADDRESS_STRUCTURE
	// grammar order after ADDR.
	tags = append(tags, contactTags(repo.Phone, repo.Email, repo.Fax, repo.Website, 1, opts)...)

	// Identifiers (level 1) - REFN, UID, EXID (GEDCOM 7.0)
	// Emitted before NOTE to match GEDCOM 7 structure order (IDENTIFIER_STRUCTURE
	// precedes NOTE_STRUCTURE) and the placement used by the other record writers.
	tags = append(tags, refNumbersToTags(repo.RefNumbers, repo.RefNumberTags, opts)...)
	tags = append(tags, uidsToTags(repo.UIDs, 1, opts)...)
	tags = append(tags, externalIDsToTags(repo.ExternalIDs, repo.ExternalIDTags, 1, opts)...)

	// Notes (level 1) - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(repo.NoteXRefs, repo.InlineNotes, repo.InlineNoteDetails, 1, opts)...)

	// Change and creation dates (level 1) - CHAN, CREA (GEDCOM 7.0)
	tags = append(tags, changeDateToTags(repo.ChangeDate, 1, "CHAN", opts)...)
	tags = append(tags, changeDateToTags(repo.CreationDate, 1, "CREA", opts)...)

	return tags
}

// noteToTags converts a Note entity's substructures to GEDCOM tags, in the
// NOTE_RECORD order of GEDCOM 5.5.1. Its Text is written by writeRecord via
// entityRecordText, and its own extension Tags by entityOwnTags, not here.
func noteToTags(note *gedcom.Note, opts *EncodeOptions) []*gedcom.Tag {
	if note == nil {
		return nil
	}

	// Reference numbers (level 1) - REFN, each with its optional TYPE
	tags := refNumbersToTags(note.RefNumbers, note.RefNumberTags, opts)

	// UIDs (level 1) - _UID for 5.5/5.5.1 output
	tags = append(tags, uidsToTags(note.UIDs, 1, opts)...)

	// Source citations (level 1) - SOUR
	for _, cite := range note.SourceCitations {
		tags = append(tags, sourceCitationToTags(cite, 1, opts)...)
	}

	// Change date (level 1) - CHAN
	return append(tags, changeDateToTags(note.ChangeDate, 1, "CHAN", opts)...)
}

// mediaObjectToTags converts a MediaObject entity to GEDCOM tags.
func mediaObjectToTags(media *gedcom.MediaObject, opts *EncodeOptions) []*gedcom.Tag {
	if media == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// Record-level format and title (level 1) - FORM, TITL: the 5.5 record
	// layout, written beside FILE where it was read.
	if media.Form != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "FORM", Value: opts.text(media.Form)})
	}
	if media.Title != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "TITL", Value: opts.text(media.Title)})
	}

	// Embedded data (level 1) - BLOB with its CONT lines, 5.5 only (#1112).
	if media.Blob != "" && !opts.outputLacks(gedcom.Version55) {
		tags = append(tags, textToTags(media.Blob, 1, "BLOB", opts)...)
		tags = append(tags, relativeExtensionTags(media.BlobTags, nil, 1)...)
	}

	// Files (level 1) - FILE. A 5.5/5.5.1 record writes the media type as
	// FORM.TYPE where the link and 7.0 write FORM.MEDI.
	mediaTypeTag := "MEDI"
	if opts.outputIs(gedcom.Version55) || opts.outputIs(gedcom.Version551) {
		mediaTypeTag = "TYPE"
	}
	for _, file := range media.Files {
		tags = append(tags, mediaFileToTags(file, 1, mediaTypeTag, opts)...)
	}

	// Notes (level 1) - NOTE (with CONT/CONC for multiline/long).
	// NoteXRefs and SharedNoteXRefs partition this record's note pointers
	// (#499), so they concatenate without deduping. Both are written as NOTE
	// here; writeRecord retags a 7.0 pointer to an SNOTE record as SNOTE (#471).
	noteXRefs := make([]string, 0, len(media.NoteXRefs)+len(media.SharedNoteXRefs))
	noteXRefs = append(noteXRefs, media.NoteXRefs...)
	noteXRefs = append(noteXRefs, media.SharedNoteXRefs...)
	tags = append(tags, notesWithDetailsToTags(noteXRefs, media.InlineNotes, media.InlineNoteDetails, 1, opts)...)

	// Source citations (level 1) - SOUR
	for _, cite := range media.SourceCitations {
		tags = append(tags, sourceCitationToTags(cite, 1, opts)...)
	}

	// Change date (level 1) - CHAN
	if media.ChangeDate != nil {
		tags = append(tags, changeDateToTags(media.ChangeDate, 1, "CHAN", opts)...)
	}

	// Creation date (level 1) - CREA (GEDCOM 7.0)
	if media.CreationDate != nil {
		tags = append(tags, changeDateToTags(media.CreationDate, 1, "CREA", opts)...)
	}

	// Reference numbers (level 1) - REFN, each with its optional TYPE
	tags = append(tags, refNumbersToTags(media.RefNumbers, media.RefNumberTags, opts)...)

	// UIDs (level 1)
	tags = append(tags, uidsToTags(media.UIDs, 1, opts)...)

	// External IDs (level 1) - EXID (GEDCOM 7.0)
	tags = append(tags, externalIDsToTags(media.ExternalIDs, media.ExternalIDTags, 1, opts)...)

	// Restriction (level 1) - RESN
	if media.Restriction != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "RESN", Value: opts.text(media.Restriction)})
	}

	return tags
}

// childrenToTags converts a family's Children to CHIL tags. Each ChildLink
// is written beneath the first CHIL of its XRef not already given one, as
// _FREL and _MREL; a link whose XRef is not among Children is not written.
// Each ChildExtension is matched to a CHIL by the same rule and its Tags
// written after them (#1009).
func childrenToTags(fam *gedcom.Family, opts *EncodeOptions) []*gedcom.Tag {
	var tags []*gedcom.Tag
	// The queues hold each child's entries in order, so matching is linear
	// in the family size rather than children x entries.
	links := queueByXRef(fam.ChildLinks, func(l gedcom.ChildLink) string { return l.XRef })
	extensions := queueByXRef(fam.ChildExtensions, func(e gedcom.ChildExtension) string { return e.XRef })
	for _, child := range fam.Children {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "CHIL", Value: child})
		if queue := links[child]; len(queue) > 0 {
			link := queue[0]
			links[child] = queue[1:]
			if link.FatherRelation != "" {
				tags = append(tags, &gedcom.Tag{Level: 2, Tag: "_FREL", Value: opts.text(link.FatherRelation)})
			}
			if link.MotherRelation != "" {
				tags = append(tags, &gedcom.Tag{Level: 2, Tag: "_MREL", Value: opts.text(link.MotherRelation)})
			}
		}
		if queue := extensions[child]; len(queue) > 0 {
			extensions[child] = queue[1:]
			tags = append(tags, relativeExtensionTags(queue[0].Tags, typedChildExtensionTags, 1)...)
		}
	}
	return tags
}

// typedChildExtensionTags are the extension subtags of a CHIL that ChildLink
// holds in a field, so ownExtensionBlocks skips them in ChildExtension.Tags.
var typedChildExtensionTags = map[string]bool{"_FREL": true, "_MREL": true}

// queueByXRef groups s by each entry's XRef (key), keeping file order within
// a group, or returns nil for an empty s.
func queueByXRef[T any](s []T, key func(T) string) map[string][]T {
	if len(s) == 0 {
		return nil
	}
	queues := make(map[string][]T, len(s))
	for _, v := range s {
		queues[key(v)] = append(queues[key(v)], v)
	}
	return queues
}

// nameToTags converts a PersonalName to GEDCOM tags at the specified level.
func nameToTags(name *gedcom.PersonalName, level int, opts *EncodeOptions) []*gedcom.Tag {
	if name == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// NAME tag with full name value
	tags = append(tags, &gedcom.Tag{Level: level, Tag: "NAME", Value: opts.text(name.Full)})

	// Subordinate tags at level+1: each name piece, then its repeats.
	tags = appendNamePiece(tags, "GIVN", name.Given, name.AdditionalGiven, level+1, opts)
	if !surnameOnlyInFull(name) {
		tags = appendNamePiece(tags, "SURN", name.Surname, name.AdditionalSurnames, level+1, opts)
	}
	tags = appendNamePiece(tags, "NPFX", name.Prefix, name.AdditionalPrefixes, level+1, opts)
	tags = appendNamePiece(tags, "NSFX", name.Suffix, name.AdditionalSuffixes, level+1, opts)
	tags = appendNamePiece(tags, "NICK", name.Nickname, name.AdditionalNicknames, level+1, opts)
	tags = appendNamePiece(tags, "SPFX", name.SurnamePrefix, name.AdditionalSurnamePrefixes, level+1, opts)
	if name.MarriedName != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "_MARNM", Value: opts.text(name.MarriedName)})
	}
	if name.Type != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "TYPE", Value: opts.text(name.Type)})
		tags = appendPhrase(tags, name.TypePhrase, level+2, opts)
		tags = append(tags, relativeExtensionTags(name.TypeTags, nil, level+1)...)
	}

	tags = append(tags, nameVariationsToTags(name, level+1, opts)...)

	// Source citations
	for _, cite := range name.SourceCitations {
		tags = append(tags, sourceCitationToTags(cite, level+1, opts)...)
	}

	// Notes (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(name.NoteXRefs, name.InlineNotes, name.InlineNoteDetails, level+1, opts)...)

	// Extension subtags (#1105), relative to NAME; _MARNM is MarriedName's.
	tags = append(tags, relativeExtensionTags(name.Tags, typedNameExtensionTags, level)...)

	return tags
}

// surnameOnlyInFull reports whether name's Surname is padded with
// whitespace and is what the NAME value alone gives (gedcom.SplitPersonalName),
// with no repeats. The decoder trims a SURN value but keeps the surname
// between the slashes as written, so such a surname is not written on a SURN
// line, which would read back trimmed, and reads back from the NAME value
// instead (#1095).
func surnameOnlyInFull(name *gedcom.PersonalName) bool {
	if len(name.AdditionalSurnames) > 0 || name.Surname == strings.TrimSpace(name.Surname) {
		return false
	}
	_, surname, _ := gedcom.SplitPersonalName(name.Full)
	return name.Surname == surname
}

// appendNamePiece appends a name piece's line at level when first is
// non-empty, then one line for each repeat in more (GEDCOM 7.0 allows a
// name piece to repeat). An empty first value is still written when repeats
// follow, so the decoder reads them back as repeats rather than promoting
// the first repeat into the first value.
func appendNamePiece(tags []*gedcom.Tag, tag, first string, more []string, level int, opts *EncodeOptions) []*gedcom.Tag {
	if first != "" || len(more) > 0 {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: tag, Value: opts.text(first)})
	}
	for _, v := range more {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: tag, Value: opts.text(v)})
	}
	return tags
}

// nameVariationsToTags converts a name's variations to GEDCOM tags at level.
// Variations are version-specific (issue #692), so each is written only for
// the output version that defines it and dropped otherwise: TRAN only for
// 7.0 output, FONE and ROMN only for 5.5.1 output (5.5 defines neither).
// When the output version is unknown (no TargetVersion and no header
// version) nothing is dropped, so such output is unchanged.
func nameVariationsToTags(name *gedcom.PersonalName, level int, opts *EncodeOptions) []*gedcom.Tag {
	var tags []*gedcom.Tag

	// Transliterations (GEDCOM 7.0 TRAN tag)
	// Each variation's extension subtags (#1111) follow its lines.
	if !opts.outputLacks(gedcom.Version70) {
		for k, tran := range name.Transliterations {
			tags = append(tags, withExtensionTags(transliterationToTags(tran, level, opts), alignedtags.At(name.TransliterationTags, k))...)
		}
	}
	if opts.outputLacks(gedcom.Version551) {
		return tags
	}

	// Phonetic and romanized variations (GEDCOM 5.5.1 FONE and ROMN tags)
	for k, v := range name.Phonetic {
		tags = append(tags, withExtensionTags(nameVariationToTags(v, "FONE", level, opts), alignedtags.At(name.PhoneticTags, k))...)
	}
	for k, v := range name.Romanized {
		tags = append(tags, withExtensionTags(nameVariationToTags(v, "ROMN", level, opts), alignedtags.At(name.RomanizedTags, k))...)
	}
	return tags
}

// transliterationToTags converts a Transliteration to GEDCOM tags at the specified level.
func transliterationToTags(tran *gedcom.Transliteration, level int, opts *EncodeOptions) []*gedcom.Tag {
	if tran == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// TRAN tag with transliterated name value
	tags = append(tags, &gedcom.Tag{Level: level, Tag: "TRAN", Value: opts.text(tran.Value)})

	// Subordinate tags at level+1
	if tran.Language != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "LANG", Value: opts.text(tran.Language)})
	}
	if tran.Given != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "GIVN", Value: opts.text(tran.Given)})
	}
	if tran.Surname != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "SURN", Value: opts.text(tran.Surname)})
	}
	if tran.Prefix != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "NPFX", Value: opts.text(tran.Prefix)})
	}
	if tran.Suffix != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "NSFX", Value: opts.text(tran.Suffix)})
	}
	if tran.Nickname != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "NICK", Value: opts.text(tran.Nickname)})
	}
	if tran.SurnamePrefix != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "SPFX", Value: opts.text(tran.SurnamePrefix)})
	}

	return tags
}

// nameVariationToTags converts a NameVariation to a FONE or ROMN tag (tagName)
// and its subordinates at the specified level.
func nameVariationToTags(v *gedcom.NameVariation, tagName string, level int, opts *EncodeOptions) []*gedcom.Tag {
	if v == nil {
		return nil
	}

	tags := []*gedcom.Tag{{Level: level, Tag: tagName, Value: opts.text(v.Value)}}

	for _, piece := range []struct{ tag, value string }{
		{"TYPE", v.Type},
		{"NPFX", v.Prefix},
		{"GIVN", v.Given},
		{"NICK", v.Nickname},
		{"SPFX", v.SurnamePrefix},
		{"SURN", v.Surname},
		{"NSFX", v.Suffix},
	} {
		if piece.value != "" {
			tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: piece.tag, Value: opts.text(piece.value)})
		}
	}

	return tags
}

// eventDetail is the EVENT_DETAIL substructure set that gedcom.Event and
// gedcom.Attribute hold under identically named fields. Both writers fill one
// in and hand it to eventDetailToTags so the shared block has a single writer
// instead of two copies that drift apart. The spouse ages of
// FAMILY_EVENT_DETAIL are not part of it: see spouseAgesToTags.
type eventDetail struct {
	date                 string
	parsedDate           *gedcom.Date
	dateTime             string
	dateTags             []*gedcom.Tag
	placeDetail          *gedcom.PlaceDetail
	typeDetail           string
	cause                string
	age                  string
	agePhrase            string
	ageTags              []*gedcom.Tag
	agency               string
	religiousAffiliation string
	address              *gedcom.Address
	addressTags          []*gedcom.Tag
	phone                []string
	email                []string
	fax                  []string
	website              []string
	restriction          string
	uids                 []string
	sortDate             string
	sortDateTime         string
	sortDatePhrase       string
	sortDateTags         []*gedcom.Tag
	associations         []*gedcom.Association
	noteXRefs            []string
	inlineNotes          []string
	inlineNoteDetails    []*gedcom.InlineNoteDetail
	sourceCitations      []*gedcom.SourceCitation
	media                []*gedcom.MediaLink
}

// eventDetailToTags converts the EVENT_DETAIL substructures shared by events and
// attributes to GEDCOM tags. level is the level of the subordinate lines
// themselves; the owning event or attribute line sits one level above.
//
//nolint:gocyclo // One guarded append per EVENT_DETAIL substructure
func eventDetailToTags(d *eventDetail, level int, opts *EncodeOptions) []*gedcom.Tag {
	tags := withExtensionTags(dateToTags(d.date, d.parsedDate, d.dateTime, level, opts), d.dateTags)

	// Place. A non-nil PlaceDetail is enough, even with an empty Name: the
	// decoder parses a bare "2 PLAC" line to a non-nil PlaceDetail whose Name
	// is "", so gating on Name would drop the line and any MAP children with
	// it.
	if d.placeDetail != nil {
		tags = append(tags, placeToTags(d.placeDetail, level, opts)...)
	}

	if d.typeDetail != "" {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "TYPE", Value: opts.text(d.typeDetail)})
	}

	if d.cause != "" {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "CAUS", Value: opts.text(d.cause)})
	}

	tags = append(tags, withExtensionTags(ageToTags(d.age, d.agePhrase, level, opts), d.ageTags)...)

	if d.agency != "" {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "AGNC", Value: opts.text(d.agency)})
	}

	if d.religiousAffiliation != "" {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "RELI", Value: opts.text(d.religiousAffiliation)})
	}

	// Address
	if d.address != nil {
		tags = append(tags, addressToTags(d.address, d.addressTags, level, opts)...)
	}

	// Contact info
	tags = append(tags, contactTags(d.phone, d.email, d.fax, d.website, level, opts)...)

	if d.restriction != "" {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "RESN", Value: opts.text(d.restriction)})
	}

	tags = append(tags, uidsToTags(d.uids, level, opts)...)

	if d.sortDate != "" {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "SDATE", Value: opts.text(d.sortDate)})
		tags = appendTime(tags, d.sortDateTime, level+1, opts)
		tags = appendPhrase(tags, d.sortDatePhrase, level+1, opts)
		tags = append(tags, relativeExtensionTags(d.sortDateTags, nil, level)...)
	}

	// Associations - ASSO (witnesses, officiants, godparents)
	for _, assoc := range d.associations {
		tags = append(tags, associationToTags(assoc, level, opts)...)
	}

	// Notes - NOTE (XRef pointers and inline text, with CONT/CONC for
	// multiline/long). Pointers are written as "NOTE @Nn@" exactly as the
	// record-level writers do; see notesToTags.
	tags = append(tags, notesWithDetailsToTags(d.noteXRefs, d.inlineNotes, d.inlineNoteDetails, level, opts)...)

	// Source citations
	for _, cite := range d.sourceCitations {
		tags = append(tags, sourceCitationToTags(cite, level, opts)...)
	}

	// Media links
	for _, media := range d.media {
		tags = append(tags, mediaLinkToTags(media, level, opts)...)
	}

	return tags
}

// eventToTags converts an Event to GEDCOM tags at the specified level.
func eventToTags(event *gedcom.Event, level int, opts *EncodeOptions) []*gedcom.Tag {
	if event == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// Event tag - for negative assertions (GEDCOM 7.0), use NO tag with event type as value
	if event.IsNegative {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "NO", Value: string(event.Type)})
	} else {
		// Description is the event line's own payload (the descriptor on a
		// generic EVEN, any exporter text on a named event), written with
		// CONT/CONC lines as the output version allows (#734). With no
		// description, a named event's Occurred flag is written as "Y" (#865).
		payload := event.Description
		if payload == "" && event.Occurred && event.Type != gedcom.EventGeneric {
			payload = "Y"
		}
		tags = append(tags, textToTags(payload, level, string(event.Type), opts)...)
	}

	// Subordinate tags at level+1
	tags = append(tags, eventDetailToTags(&eventDetail{
		date:                 event.Date,
		parsedDate:           event.ParsedDate,
		dateTime:             event.DateTime,
		dateTags:             event.DateTags,
		placeDetail:          event.PlaceDetail,
		typeDetail:           event.EventTypeDetail,
		cause:                event.Cause,
		age:                  event.Age,
		agePhrase:            event.AgePhrase,
		ageTags:              event.AgeTags,
		agency:               event.Agency,
		religiousAffiliation: event.ReligiousAffiliation,
		address:              event.Address,
		addressTags:          event.AddressTags,
		phone:                event.Phone,
		email:                event.Email,
		fax:                  event.Fax,
		website:              event.Website,
		restriction:          event.Restriction,
		uids:                 event.UIDs,
		sortDate:             event.SortDate,
		sortDateTime:         event.SortDateTime,
		sortDatePhrase:       event.SortDatePhrase,
		sortDateTags:         event.SortDateTags,
		associations:         event.Associations,
		noteXRefs:            event.NoteXRefs,
		inlineNotes:          event.InlineNotes,
		inlineNoteDetails:    event.InlineNoteDetails,
		sourceCitations:      event.SourceCitations,
		media:                event.Media,
	}, level+1, opts)...)

	// FAMC, with ADOP and its PHRASE beneath it (issue #740): written only
	// where every version defines it -- FAMC on a BIRT, CHR or ADOP event,
	// and ADOP only beneath an ADOP event's FAMC -- so a hand-built value set
	// on any other event is not written as a structure no version allows.
	if event.FamilyXRef != "" && eventTakesFamilyLink(event) {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "FAMC", Value: event.FamilyXRef})
		if event.AdoptedBy != "" && event.Type == gedcom.EventAdoption {
			tags = append(tags, &gedcom.Tag{Level: level + 2, Tag: "ADOP", Value: opts.text(event.AdoptedBy)})
			tags = appendPhrase(tags, event.AdoptedByPhrase, level+3, opts)
			tags = append(tags, relativeExtensionTags(event.AdoptedByTags, nil, level+2)...)
		}
		tags = append(tags, relativeExtensionTags(event.FamilyXRefTags, nil, level+1)...)
	}

	return append(tags, relativeExtensionTags(event.Tags, typedEventExtensionTags, level)...)
}

// typedNameExtensionTags are the extension subtags a name holds in a field,
// so ownExtensionBlocks skips them in PersonalName.Tags. Keep in step with
// the MarriedName writer in nameToTags (_MARNM).
var typedNameExtensionTags = map[string]bool{"_MARNM": true}

// typedEventExtensionTags are the extension subtags an event or attribute
// holds in a field, so ownExtensionBlocks skips them in Event.Tags and
// Attribute.Tags. Keep in step with uidsToTags (_UID).
var typedEventExtensionTags = map[string]bool{"_UID": true}

// relativeExtensionTags returns the level-1 extension blocks of tags, whose
// levels are relative to their owner (ownExtensionBlocks), as copies
// re-levelled under an owner line at level.
func relativeExtensionTags(tags []*gedcom.Tag, typed map[string]bool, level int) []*gedcom.Tag {
	var out []*gedcom.Tag
	for _, t := range ownExtensionBlocks(tags, typed) {
		relevelled := *t
		relevelled.Level += level
		out = append(out, &relevelled)
	}
	return out
}

// withExtensionTags appends ext, extension subtags relative to the line that
// heads lines, beneath that line, after its other subordinates (#1110). With
// lines empty, the line was not written, and neither is ext.
func withExtensionTags(lines, ext []*gedcom.Tag) []*gedcom.Tag {
	if len(lines) == 0 {
		return lines
	}
	return append(lines, relativeExtensionTags(ext, nil, lines[0].Level)...)
}

// spouseAge is one spouse's age on a family event or attribute: the AGE
// beneath HUSB or WIFE, its 7.0 PHRASE, and the extension subtags of the
// HUSB or WIFE line and of its AGE (#1110).
type spouseAge struct {
	age, phrase   string
	tags, ageTags []*gedcom.Tag
}

// withSpouseAges inserts the spouse ages of FAMILY_EVENT_DETAIL (HUSB and
// WIFE, each with its AGE and 7.0 PHRASE) directly beneath the event or
// attribute line that heads tags, where the grammar lists them. Only a
// family's events and attributes take them, so only familyToTags calls it: a
// spouse age set on an individual's event is not written as a structure no
// version allows (the decoder reports one there as MISPLACED_TAG). A spouse
// line is written only to carry its AGE, and its extension subtags only
// beneath it.
func withSpouseAges(tags []*gedcom.Tag, husband, wife *spouseAge, opts *EncodeOptions) []*gedcom.Tag {
	if len(tags) == 0 {
		return tags
	}
	level := tags[0].Level + 1
	var ages []*gedcom.Tag
	for _, spouse := range []struct {
		tag string
		*spouseAge
	}{
		{"HUSB", husband},
		{"WIFE", wife},
	} {
		age := withExtensionTags(ageToTags(spouse.age, spouse.phrase, level+1, opts), spouse.ageTags)
		if age == nil {
			continue
		}
		ages = append(ages, &gedcom.Tag{Level: level, Tag: spouse.tag})
		ages = append(ages, age...)
		ages = append(ages, relativeExtensionTags(spouse.tags, nil, level)...)
	}
	return slices.Insert(tags, 1, ages...)
}

// eventTakesFamilyLink reports whether event may carry a FAMC: an individual's
// BIRT, CHR or ADOP that occurred (a 7.0 NO assertion has no substructure but
// DATE, NOTE and SOUR). It mirrors the decoder's parseEventFamilyLink.
func eventTakesFamilyLink(event *gedcom.Event) bool {
	if event.IsNegative {
		return false
	}
	switch event.Type {
	case gedcom.EventBirth, gedcom.EventChristening, gedcom.EventAdoption:
		return true
	}
	return false
}

// attributeToTags converts an Attribute to GEDCOM tags at the specified level.
func attributeToTags(attr *gedcom.Attribute, level int, opts *EncodeOptions) []*gedcom.Tag {
	if attr == nil {
		return nil
	}

	// Attribute tag (OCCU, EDUC, etc.) with value, continued on CONT/CONC
	// lines as the output version allows (#734).
	tags := textToTags(attr.Value, level, string(attr.Type), opts)

	// Subordinate tags at level+1
	tags = append(tags, eventDetailToTags(&eventDetail{
		date:                 attr.Date,
		parsedDate:           attr.ParsedDate,
		dateTime:             attr.DateTime,
		dateTags:             attr.DateTags,
		placeDetail:          attr.PlaceDetail,
		typeDetail:           attr.TypeDetail,
		cause:                attr.Cause,
		age:                  attr.Age,
		agePhrase:            attr.AgePhrase,
		ageTags:              attr.AgeTags,
		agency:               attr.Agency,
		religiousAffiliation: attr.ReligiousAffiliation,
		address:              attr.Address,
		addressTags:          attr.AddressTags,
		phone:                attr.Phone,
		email:                attr.Email,
		fax:                  attr.Fax,
		website:              attr.Website,
		restriction:          attr.Restriction,
		uids:                 attr.UIDs,
		sortDate:             attr.SortDate,
		sortDateTime:         attr.SortDateTime,
		sortDatePhrase:       attr.SortDatePhrase,
		sortDateTags:         attr.SortDateTags,
		associations:         attr.Associations,
		noteXRefs:            attr.NoteXRefs,
		inlineNotes:          attr.InlineNotes,
		inlineNoteDetails:    attr.InlineNoteDetails,
		sourceCitations:      attr.SourceCitations,
		media:                attr.Media,
	}, level+1, opts)...)

	// Untyped extension subtags (#1009), relative to the attribute.
	return append(tags, relativeExtensionTags(attr.Tags, typedEventExtensionTags, level)...)
}

// sourceCitationToTags converts a SourceCitation to GEDCOM tags at the specified level.
func sourceCitationToTags(cite *gedcom.SourceCitation, level int, opts *EncodeOptions) []*gedcom.Tag {
	if cite == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// SOUR tag with source XRef, or, for a 5.5/5.5.1 citation without a source
	// record, its description (with CONT/CONC for multiline/long).
	if cite.SourceXRef == "" && cite.InlineText != "" {
		tags = append(tags, textToTags(cite.InlineText, level, "SOUR", opts)...)
	} else {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "SOUR", Value: cite.SourceXRef})
	}

	// TEXT_FROM_SOURCE of the 5.x inline form, each with its extension
	// subtags (#1112). 7.0 quotes a source only under DATA, so 7.0 output
	// drops it.
	if !opts.is70() {
		for i, text := range cite.Text {
			tags = append(tags, textToTags(text, level+1, "TEXT", opts)...)
			if i < len(cite.TextTags) {
				tags = append(tags, relativeExtensionTags(cite.TextTags[i], nil, level+1)...)
			}
		}
	}

	// Subordinate tags at level+1
	if cite.Page != "" {
		tags = append(tags, textToTags(cite.Page, level+1, "PAGE", opts)...)
	}

	if cite.Quality != nil {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "QUAY", Value: strconv.Itoa(*cite.Quality)})
	}

	// DATA subordinate
	if cite.Data != nil {
		tags = append(tags, sourceCitationDataToTags(cite.Data, level+1, opts)...)
	}

	// Event cited from - EVEN, with its PHRASE and ROLE (and ROLE.PHRASE)
	if event := cite.Event; event != nil {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "EVEN", Value: opts.text(event.Type)})
		tags = appendPhrase(tags, event.Phrase, level+2, opts)
		if event.Role != "" {
			tags = append(tags, &gedcom.Tag{Level: level + 2, Tag: "ROLE", Value: opts.text(event.Role)})
			tags = appendPhrase(tags, event.RolePhrase, level+3, opts)
			tags = append(tags, relativeExtensionTags(cite.EventRoleTags, nil, level+2)...)
		}
		tags = append(tags, relativeExtensionTags(cite.EventTags, nil, level+1)...)
	}

	// Media links - OBJE
	for _, media := range cite.Media {
		tags = append(tags, mediaLinkToTags(media, level+1, opts)...)
	}

	// Notes - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(cite.NoteXRefs, cite.InlineNotes, cite.InlineNoteDetails, level+1, opts)...)

	// Ancestry APIDs (vendor extension), the first then any repeats (#1101)
	tags = appendAncestryAPID(tags, cite.AncestryAPID, level+1, opts)
	for _, apid := range cite.AdditionalAncestryAPIDs {
		tags = appendAncestryAPID(tags, apid, level+1, opts)
	}

	// Untyped extension subtags (#864), relative to the citation, re-levelled
	// under its SOUR line.
	tags = append(tags, relativeExtensionTags(cite.Tags, typedCitationExtensionTags, level)...)

	return tags
}

// appendAncestryAPID appends an _APID line for apid at level, if apid is set.
func appendAncestryAPID(tags []*gedcom.Tag, apid *gedcom.AncestryAPID, level int, opts *EncodeOptions) []*gedcom.Tag {
	if apid == nil {
		return tags
	}
	return append(tags, &gedcom.Tag{Level: level, Tag: "_APID", Value: opts.text(apid.Raw)})
}

// typedCitationExtensionTags are the extension subtags SourceCitation holds
// in a field, so ownExtensionBlocks skips them in SourceCitation.Tags. Keep in
// step with the _APID writer in sourceCitationToTags.
var typedCitationExtensionTags = map[string]bool{"_APID": true}

// sourceCitationDataToTags converts SourceCitationData to GEDCOM tags at the specified level.
func sourceCitationDataToTags(data *gedcom.SourceCitationData, level int, opts *EncodeOptions) []*gedcom.Tag {
	if data == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// DATA tag
	tags = append(tags, &gedcom.Tag{Level: level, Tag: "DATA"})

	// Subordinate tags at level+1. A DATE with no value but a TIME or PHRASE
	// is written for 7.0 output only, as ageToTags writes a phrase-only AGE.
	if data.Date != "" || (opts.is70() && (data.Time != "" || data.DatePhrase != "")) {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "DATE", Value: opts.text(data.Date)})
		if data.Time != "" {
			tags = append(tags, &gedcom.Tag{Level: level + 2, Tag: "TIME", Value: opts.text(data.Time)})
		}
		tags = appendPhrase(tags, data.DatePhrase, level+2, opts)
		tags = append(tags, relativeExtensionTags(data.DateTags, nil, level+1)...)
	}

	// Text: every entry, in order. Each Value goes through textToTags so a
	// multi-line passage splits into TEXT + CONT/CONC rather than writing an
	// embedded newline onto the TEXT line (which would forge GEDCOM lines).
	// TextTags[i], TEXT's extension subtags (#1081), follow its qualifiers.
	for i, text := range data.Text {
		if text == nil {
			continue
		}
		tags = append(tags, textToTags(text.Value, level+1, "TEXT", opts)...)
		tags = appendTextQualifiers(tags, text.MIME, text.Language, level+2, opts)
		if i < len(data.TextTags) {
			tags = append(tags, relativeExtensionTags(data.TextTags[i], nil, level+1)...)
		}
	}

	// Extension subtags (#974), relative to DATA, re-levelled under it.
	tags = append(tags, relativeExtensionTags(data.Tags, nil, level)...)

	return tags
}

// contactTags writes the ADDRESS_STRUCTURE contact siblings of ADDR -- PHON,
// EMAIL, FAX and WWW -- at the given level, in grammar order, one line per
// entry.
func contactTags(phone, email, fax, website []string, level int, opts *EncodeOptions) []*gedcom.Tag {
	var tags []*gedcom.Tag
	for _, v := range phone {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "PHON", Value: opts.text(v)})
	}
	for _, v := range email {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "EMAIL", Value: opts.text(v)})
	}
	for _, v := range fax {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "FAX", Value: opts.text(v)})
	}
	for _, v := range website {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: "WWW", Value: opts.text(v)})
	}
	return tags
}

// addressToTags converts an Address to GEDCOM tags at the specified level.
//
// Each tag is written from its own field: the ADDR value and its CONT/CONC
// lines from Full, ADR1-ADR3 from Line1-Line3. A line break in any of
// Line1-Line3 or the other lines is written as CONT, as for every other text
// line: CONT may continue any payload (7.0 §CONT; the validator accepts it
// under any structure in every version), and the decoder folds it back (#1080).
// extensions, the owner's AddressTags, are written last, re-levelled under
// ADDR (#1081).
func addressToTags(addr *gedcom.Address, extensions []*gedcom.Tag, level int, opts *EncodeOptions) []*gedcom.Tag {
	if addr == nil {
		return nil
	}

	tags := textToTags(addr.Full, level, "ADDR", opts)

	// Subordinate tags at level+1
	for _, line := range []struct{ tag, value string }{
		{"ADR1", addr.Line1}, {"ADR2", addr.Line2}, {"ADR3", addr.Line3},
	} {
		if line.value != "" {
			tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: line.tag, Value: opts.text(line.value)})
		}
	}
	if addr.City != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "CITY", Value: opts.text(addr.City)})
	}
	if addr.State != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "STAE", Value: opts.text(addr.State)})
	}
	if addr.PostalCode != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "POST", Value: opts.text(addr.PostalCode)})
	}
	if addr.Country != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "CTRY", Value: opts.text(addr.Country)})
	}

	return append(tags, relativeExtensionTags(extensions, nil, level)...)
}

// placeToTags converts a place structure to GEDCOM tags at the specified level.
//
// The PLAC value is detail.Name, which may be empty: an empty Name writes a
// valueless PLAC line carrying only its subordinates, which is what a bare
// "2 PLAC" line decodes to. A nil detail means no place was recorded and
// writes nothing.
func placeToTags(detail *gedcom.PlaceDetail, level int, opts *EncodeOptions) []*gedcom.Tag {
	if detail == nil {
		return nil
	}

	// PLAC tag with place name
	tags := []*gedcom.Tag{{Level: level, Tag: "PLAC", Value: opts.text(detail.Name)}}

	if detail.Form != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "FORM", Value: opts.text(detail.Form)})
	}

	tags = append(tags, placeVariationsToTags(detail, level+1, opts)...)

	// Coordinates via MAP, with MAP's extension subtags (#1111)
	if detail.Coordinates != nil {
		tags = append(tags, withExtensionTags(coordinatesToTags(detail.Coordinates, level+1, opts), detail.CoordinatesTags)...)
	}

	// External IDs - EXID (GEDCOM 7.0)
	tags = append(tags, externalIDsToTags(detail.ExternalIDs, detail.ExternalIDTags, level+1, opts)...)

	// Notes - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(detail.NoteXRefs, detail.InlineNotes, detail.InlineNoteDetails, level+1, opts)...)

	// Extension subtags (#1105), relative to PLAC.
	tags = append(tags, relativeExtensionTags(detail.Tags, nil, level)...)

	return tags
}

// placeVariationsToTags writes a place's language and its other forms at
// level, each only for the output version that defines it, as
// nameVariationsToTags does for a name: LANG and TRAN (with its LANG) for
// 7.0, FONE and ROMN (with their TYPE) for 5.5.1. An unknown output version
// drops none. Each form's extension subtags (#1111) follow its lines.
func placeVariationsToTags(detail *gedcom.PlaceDetail, level int, opts *EncodeOptions) []*gedcom.Tag {
	var tags []*gedcom.Tag
	if !opts.outputLacks(gedcom.Version70) {
		if detail.Language != "" {
			tags = append(tags, &gedcom.Tag{Level: level, Tag: "LANG", Value: opts.text(detail.Language)})
		}
		for k, tran := range detail.Translations {
			if tran != nil {
				lines := qualifiedValueToTags("TRAN", tran.Value, "LANG", tran.Language, level, opts)
				tags = append(tags, withExtensionTags(lines, alignedtags.At(detail.TranslationTags, k))...)
			}
		}
	}
	if !opts.outputLacks(gedcom.Version551) {
		for k, v := range detail.Phonetic {
			if v != nil {
				lines := qualifiedValueToTags("FONE", v.Value, "TYPE", v.Type, level, opts)
				tags = append(tags, withExtensionTags(lines, alignedtags.At(detail.PhoneticTags, k))...)
			}
		}
		for k, v := range detail.Romanized {
			if v != nil {
				lines := qualifiedValueToTags("ROMN", v.Value, "TYPE", v.Type, level, opts)
				tags = append(tags, withExtensionTags(lines, alignedtags.At(detail.RomanizedTags, k))...)
			}
		}
	}
	return tags
}

// qualifiedValueToTags returns a tag line at level with value, and beneath it
// a sub line carrying subValue when subValue is non-empty.
func qualifiedValueToTags(tag, value, sub, subValue string, level int, opts *EncodeOptions) []*gedcom.Tag {
	tags := []*gedcom.Tag{{Level: level, Tag: tag, Value: opts.text(value)}}
	if subValue != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: sub, Value: opts.text(subValue)})
	}
	return tags
}

// coordinatesToTags converts Coordinates to GEDCOM tags at the specified level.
func coordinatesToTags(coords *gedcom.Coordinates, level int, opts *EncodeOptions) []*gedcom.Tag {
	if coords == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// MAP tag
	tags = append(tags, &gedcom.Tag{Level: level, Tag: "MAP"})

	// Subordinate tags at level+1
	if coords.Latitude != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "LATI", Value: opts.text(coords.Latitude)})
	}
	if coords.Longitude != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "LONG", Value: opts.text(coords.Longitude)})
	}

	return tags
}

// ldsOrdinanceToTags converts an LDSOrdinance to GEDCOM tags at the specified
// level. An INIL, which only 7.0 defines, writes nothing for other known
// output versions.
func ldsOrdinanceToTags(ord *gedcom.LDSOrdinance, level int, opts *EncodeOptions) []*gedcom.Tag {
	if ord == nil || (ord.Type == gedcom.LDSInitiatory && opts.outputLacks(gedcom.Version70)) {
		return nil
	}

	var tags []*gedcom.Tag

	// Ordinance tag (BAPL, CONL, ENDL, INIL, SLGC, SLGS)
	tags = append(tags, &gedcom.Tag{Level: level, Tag: string(ord.Type)})

	// Subordinate tags at level+1
	tags = append(tags, withExtensionTags(dateToTags(ord.Date, ord.ParsedDate, ord.DateTime, level+1, opts), ord.DateTags)...)

	if ord.Temple != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "TEMP", Value: opts.text(ord.Temple)})
	}

	tags = append(tags, ldsPlaceToTags(ord, level+1, opts)...)

	tags = append(tags, ldsStatusToTags(ord, level+1, opts)...)

	// FAMC for SLGC (sealing to parents)
	if ord.FamilyXRef != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "FAMC", Value: ord.FamilyXRef})
	}

	// Notes - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(ord.NoteXRefs, ord.InlineNotes, ord.InlineNoteDetails, level+1, opts)...)

	// Source citations - SOUR, after the notes as every version orders them
	for _, cite := range ord.SourceCitations {
		tags = append(tags, sourceCitationToTags(cite, level+1, opts)...)
	}

	// Extension subtags (#1105), relative to the ordinance line.
	tags = append(tags, relativeExtensionTags(ord.Tags, nil, level)...)

	return tags
}

// ldsPlaceToTags writes an ordinance's PLAC at level (issue #1007). Place is
// authoritative for the line: it is written only when Place is non-empty, with
// Place as its value, so clearing or editing Place on a decoded ordinance
// still clears or edits the line. PlaceDetail supplies only the substructures
// (FORM, MAP, EXID, NOTE) and its Name is ignored.
func ldsPlaceToTags(ord *gedcom.LDSOrdinance, level int, opts *EncodeOptions) []*gedcom.Tag {
	if ord.Place == "" {
		return nil
	}
	detail := gedcom.PlaceDetail{}
	if ord.PlaceDetail != nil {
		detail = *ord.PlaceDetail
	}
	detail.Name = ord.Place
	return placeToTags(&detail, level, opts)
}

// ldsStatusToTags writes an ordinance's STAT at level (issue #740), with its
// DATE (StatusDate) beneath it except for 5.5 output, which defines no
// STAT.DATE. TIME beneath the DATE is 7.0 only. A Status with no StatusDate
// is written alone for every version: 5.5.1 and 7.0 require the DATE, but
// dropping the status would lose data the caller set, so supplying the date
// is the caller's part. An unknown output version drops nothing. The
// extension subtags of STAT and of its DATE follow their lines (#1110).
func ldsStatusToTags(ord *gedcom.LDSOrdinance, level int, opts *EncodeOptions) []*gedcom.Tag {
	if ord.Status == "" {
		return nil
	}
	tags := []*gedcom.Tag{{Level: level, Tag: "STAT", Value: opts.text(ord.Status)}}
	if ord.StatusDate != "" && !opts.outputIs(gedcom.Version55) {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "DATE", Value: opts.text(ord.StatusDate)})
		tags = appendTime(tags, ord.StatusTime, level+2, opts)
		tags = append(tags, relativeExtensionTags(ord.StatusDateTags, nil, level+1)...)
	}
	return append(tags, relativeExtensionTags(ord.StatusTags, nil, level)...)
}

// familyLinkToTags converts a FamilyLink to GEDCOM tags at the specified level.
// tagName is the link's own tag: "FAMC" for a child link, "FAMS" for a spouse link.
func familyLinkToTags(link *gedcom.FamilyLink, tagName string, level int, opts *EncodeOptions) []*gedcom.Tag {
	if link == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// Link tag with family XRef
	tags = append(tags, &gedcom.Tag{Level: level, Tag: tagName, Value: link.FamilyXRef})

	// Subordinate tags at level+1
	if link.Pedigree != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "PEDI", Value: opts.text(link.Pedigree)})
		tags = appendPhrase(tags, link.PedigreePhrase, level+2, opts)
		tags = append(tags, relativeExtensionTags(link.PedigreeTags, nil, level+1)...)
	}

	// STAT is 5.5.1 and 7.0, after PEDI; 5.5 defines none.
	if link.Status != "" && !opts.outputIs(gedcom.Version55) {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "STAT", Value: opts.text(link.Status)})
		tags = appendPhrase(tags, link.StatusPhrase, level+2, opts)
		tags = append(tags, relativeExtensionTags(link.StatusTags, nil, level+1)...)
	}

	// Notes - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(link.NoteXRefs, link.InlineNotes, link.InlineNoteDetails, level+1, opts)...)

	// Extension subtags (#1105), relative to the link line.
	tags = append(tags, relativeExtensionTags(link.Tags, nil, level)...)

	return tags
}

// sexToTags writes an individual's SEX at level 1 (issue #1008). Sex is
// authoritative for the line: it is written only when Sex is non-empty, with
// Sex as its value. SexDetail supplies the substructures beneath it.
func sexToTags(indi *gedcom.Individual, opts *EncodeOptions) []*gedcom.Tag {
	if indi.Sex == "" {
		return nil
	}
	tags := []*gedcom.Tag{{Level: 1, Tag: "SEX", Value: opts.text(indi.Sex)}}
	if d := indi.SexDetail; d != nil {
		tags = appendPhrase(tags, d.Phrase, 2, opts)
		for _, cite := range d.SourceCitations {
			tags = append(tags, sourceCitationToTags(cite, 2, opts)...)
		}
		tags = append(tags, notesToTags(d.NoteXRefs, d.InlineNotes, 2, opts)...)
	}
	return tags
}

// associationToTags converts an Association to GEDCOM tags at the specified level.
func associationToTags(assoc *gedcom.Association, level int, opts *EncodeOptions) []*gedcom.Tag {
	if assoc == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// ASSO tag with individual XRef
	tags = append(tags, &gedcom.Tag{Level: level, Tag: "ASSO", Value: assoc.IndividualXRef})

	// Subordinate tags at level+1
	// PHRASE (GEDCOM 7.0) - human-readable description of the association
	if assoc.Phrase != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "PHRASE", Value: opts.text(assoc.Phrase)})
	}

	// TYPE is 5.5 only, where it is required: written there (INDI when
	// unset), dropped for any other known output version (issue #740).
	if !opts.outputLacks(gedcom.Version55) {
		recordType := assoc.RecordType
		if recordType == "" && opts.outputIs(gedcom.Version55) {
			recordType = "INDI"
		}
		if recordType != "" {
			tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "TYPE", Value: opts.text(recordType)})
		}
	}

	// The role is RELA in 5.5 and 5.5.1 and ROLE in 7.0 (issue #740). An
	// unknown output version keeps ROLE, as before.
	if assoc.Role != "" {
		roleTag := "ROLE"
		if opts.outputIs(gedcom.Version55) || opts.outputIs(gedcom.Version551) {
			roleTag = "RELA"
		}
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: roleTag, Value: opts.text(assoc.Role)})
		tags = appendPhrase(tags, assoc.RolePhrase, level+2, opts)
		tags = append(tags, relativeExtensionTags(assoc.RoleTags, nil, level+1)...)
	}

	// Source citations (GEDCOM 7.0)
	for _, cite := range assoc.SourceCitations {
		tags = append(tags, sourceCitationToTags(cite, level+1, opts)...)
	}

	// Notes (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(assoc.NoteXRefs, assoc.InlineNotes, assoc.InlineNoteDetails, level+1, opts)...)

	// Extension subtags (#1105), relative to ASSO.
	tags = append(tags, relativeExtensionTags(assoc.Tags, nil, level)...)

	return tags
}

// changeDateToTags converts a ChangeDate to GEDCOM tags at the specified level.
func changeDateToTags(cd *gedcom.ChangeDate, level int, tagName string, opts *EncodeOptions) []*gedcom.Tag {
	if cd == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// CHAN or CREA tag
	tags = append(tags, &gedcom.Tag{Level: level, Tag: tagName})

	// Subordinate DATE at level+1
	if cd.Date != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "DATE", Value: opts.text(cd.Date)})

		// TIME subordinate at level+2
		if cd.Time != "" {
			tags = append(tags, &gedcom.Tag{Level: level + 2, Tag: "TIME", Value: opts.text(cd.Time)})
		}
		tags = append(tags, relativeExtensionTags(cd.DateTags, nil, level+1)...)
	}

	// Notes - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(cd.NoteXRefs, cd.InlineNotes, cd.InlineNoteDetails, level+1, opts)...)

	// Extension subtags (#1105), relative to CHAN or CREA.
	tags = append(tags, relativeExtensionTags(cd.Tags, nil, level)...)

	return tags
}

// mediaLinkToTags converts a MediaLink to GEDCOM tags at the specified level.
//
// An inline link (Files and no MediaXRef, issue #733) is written in the layout
// of the output version: for 5.5 FORM beside FILE, the first file's FORM only,
// as 5.5 has no MEDI and no FILE.TITL; for 7.0, which has no inline link, as
// a pointer to an OBJE record holding the files (see inlineMediaSet); and
// otherwise in the 5.5.1 layout, FILE with FORM and MEDI beneath it.
func mediaLinkToTags(link *gedcom.MediaLink, level int, opts *EncodeOptions) []*gedcom.Tag {
	if link == nil {
		return nil
	}

	if mediaLinkIsDegenerate(link) {
		return nil
	}

	xref := link.MediaXRef
	inline := xref == "" && len(link.Files) > 0
	if inline && opts.is70() && opts.inlineMedia != nil {
		xref, inline = opts.inlineMedia.promote(link), false
	}

	var tags []*gedcom.Tag

	// OBJE tag with media XRef
	tags = append(tags, &gedcom.Tag{Level: level, Tag: "OBJE", Value: xref})

	if inline {
		tags = append(tags, inlineMediaFilesToTags(link.Files, level+1, opts)...)
	}

	// Subordinate tags at level+1; CROP's extension subtags (#1111) follow it.
	if link.Crop != nil {
		tags = append(tags, withExtensionTags(cropRegionToTags(link.Crop, level+1), link.CropTags)...)
	}

	if link.Title != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "TITL", Value: opts.text(link.Title)})
	}

	// Notes - NOTE (with CONT/CONC for multiline/long)
	tags = append(tags, notesWithDetailsToTags(link.NoteXRefs, link.InlineNotes, link.InlineNoteDetails, level+1, opts)...)

	// Extension subtags (#1105), relative to OBJE.
	tags = append(tags, relativeExtensionTags(link.Tags, nil, level)...)

	return tags
}

// inlineMediaFilesToTags writes an inline link's files at level, in the 5.5
// layout for 5.5 output and the 5.5.1 layout otherwise (see mediaLinkToTags).
func inlineMediaFilesToTags(files []*gedcom.MediaFile, level int, opts *EncodeOptions) []*gedcom.Tag {
	var tags []*gedcom.Tag
	if !opts.outputIs(gedcom.Version55) {
		for _, file := range files {
			tags = append(tags, mediaFileToTags(file, level, "MEDI", opts)...)
		}
		return tags
	}
	for _, file := range files {
		if file != nil && file.Form != "" {
			tags = append(tags, &gedcom.Tag{Level: level, Tag: "FORM", Value: opts.text(file.Form)})
			tags = append(tags, relativeExtensionTags(file.FormTags, nil, level)...)
			break
		}
	}
	for _, file := range files {
		// A file with no FileRef holds a FORM decoded with no FILE; the FORM
		// above carries it, so no empty FILE is invented.
		if file != nil && file.FileRef != "" {
			tags = append(tags, &gedcom.Tag{Level: level, Tag: "FILE", Value: opts.text(file.FileRef)})
			// FILE's extension subtags (#1105), relative to FILE.
			tags = append(tags, relativeExtensionTags(file.Tags, nil, level)...)
		}
	}
	return tags
}

// mediaLinkIsDegenerate reports whether a link carries neither a pointer nor
// any subordinate data (issue #740). Encoding one would emit a bare `1 OBJE`
// that carries nothing, so it is skipped, as repositoryLinkIsDegenerate skips
// a bare REPO.
//
// A link with no pointer and no Files but a title, crop or note is still
// written, without the FILE every 5.x version requires: skipping it would drop
// the typed data it does carry.
func mediaLinkIsDegenerate(link *gedcom.MediaLink) bool {
	hasNotes := len(link.NoteXRefs) > 0 || len(link.InlineNotes) > 0
	return link.MediaXRef == "" && len(link.Files) == 0 && link.Title == "" && link.Crop == nil && !hasNotes
}

// cropRegionToTags converts a CropRegion to GEDCOM tags at the specified level.
func cropRegionToTags(crop *gedcom.CropRegion, level int) []*gedcom.Tag {
	if crop == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// CROP tag
	tags = append(tags, &gedcom.Tag{Level: level, Tag: "CROP"})

	// Subordinate tags at level+1
	if crop.Top != 0 {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "TOP", Value: strconv.Itoa(crop.Top)})
	}
	if crop.Left != 0 {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "LEFT", Value: strconv.Itoa(crop.Left)})
	}
	if crop.Height != 0 {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "HEIGHT", Value: strconv.Itoa(crop.Height)})
	}
	if crop.Width != 0 {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "WIDTH", Value: strconv.Itoa(crop.Width)})
	}

	return tags
}

// mediaFileToTags converts a MediaFile to GEDCOM tags at the specified level,
// writing MediaType under FORM as mediaTypeTag (MEDI, or the 5.5.1 OBJE
// record's TYPE).
func mediaFileToTags(file *gedcom.MediaFile, level int, mediaTypeTag string, opts *EncodeOptions) []*gedcom.Tag {
	if file == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// FILE tag with file reference
	tags = append(tags, &gedcom.Tag{Level: level, Tag: "FILE", Value: opts.text(file.FileRef)})

	// FORM subordinate at level+1
	if file.Form != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "FORM", Value: opts.text(file.Form)})

		// MEDI (or TYPE) subordinate at level+2
		if file.MediaType != "" {
			tags = append(tags, &gedcom.Tag{Level: level + 2, Tag: mediaTypeTag, Value: opts.text(file.MediaType)})
			tags = appendPhrase(tags, file.MediaPhrase, level+3, opts)
			tags = append(tags, relativeExtensionTags(file.MediaTypeTags, nil, level+2)...)
		}

		// FORM's extension subtags (#1105), such as Ancestry's _MTYPE.
		tags = append(tags, relativeExtensionTags(file.FormTags, nil, level+1)...)
	}

	// TITL subordinate at level+1
	if file.Title != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "TITL", Value: opts.text(file.Title)})
	}

	// Translations (TRAN), each with its extension subtags (#1111)
	for k, tran := range file.Translations {
		tags = append(tags, withExtensionTags(mediaTranslationToTags(tran, level+1, opts), alignedtags.At(file.TranslationTags, k))...)
	}

	// Extension subtags (#1105), relative to FILE.
	tags = append(tags, relativeExtensionTags(file.Tags, nil, level)...)

	return tags
}

// mediaTranslationToTags converts a MediaTranslation to GEDCOM tags at the specified level.
func mediaTranslationToTags(tran *gedcom.MediaTranslation, level int, opts *EncodeOptions) []*gedcom.Tag {
	if tran == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// TRAN tag with file reference
	tags = append(tags, &gedcom.Tag{Level: level, Tag: "TRAN", Value: opts.text(tran.FileRef)})

	// FORM subordinate at level+1
	if tran.Form != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "FORM", Value: opts.text(tran.Form)})
	}

	return tags
}

// entityRecordText returns the level-0 line value and any leading CONT/CONC
// continuation tags for a record whose entity carries text on the level-0 line —
// GEDCOM 7.0 SharedNote (SNOTE) and NOTE. Consulted only for records written
// from their entity (no raw Tags), whatever record.Value holds (#707); returns
// ("", nil) for any other record type or an empty Text.
//
// Both types run Text through textToTags: the first segment is the level-0 value
// and the remainder are leading CONT/CONC tags. This splits on embedded newlines
// and enforces MaxLineLength — critical for correctness, since writing Text
// verbatim onto the level-0 line would let an embedded newline forge additional
// GEDCOM records.
//
// For NOTE this covers the Text field, which since v3 is the only carrier of a
// note's body: entityRecordText is the single CONT/CONC producer for notes, so
// there is no second path that could emit the body twice.
//
// A Text that record.Value already spells is written as record.Value, verbatim
// (see wireSpells): a decoded one-line note has no Tags, so it is written from
// its entity, and re-escaping its text would rewrite a source "@" the producer
// did not double, which a byte round trip keeps (#708).
func entityRecordText(record *gedcom.Record, opts *EncodeOptions) (string, []*gedcom.Tag) {
	var text, tagName string
	switch record.Type {
	case gedcom.RecordTypeSharedNote:
		if snote, ok := record.Entity.(*gedcom.SharedNote); ok && snote != nil {
			text, tagName = snote.Text, "SNOTE"
		}
	case gedcom.RecordTypeNote:
		if note, ok := record.Entity.(*gedcom.Note); ok && note != nil {
			text, tagName = note.Text, "NOTE"
		}
	}
	if text == "" {
		return "", nil
	}
	if opts.wireSpells(record.Value, text) {
		return record.Value, nil
	}
	tags := xrefTextToTags(text, 0, record.XRef, tagName, opts)
	return tags[0].Value, tags[1:]
}

// sharedNoteToTags converts a SharedNote entity to GEDCOM tags.
// GEDCOM 7.0 SNOTE records include MIME types, language tags, and translations.
// The note's Text (level-0 value plus CONT/CONC continuation) is handled by
// writeRecord via entityRecordText, and its own raw Tags by entityOwnTags,
// not here.
func sharedNoteToTags(note *gedcom.SharedNote, opts *EncodeOptions) []*gedcom.Tag {
	if note == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// MIME (level 1)
	if note.MIME != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "MIME", Value: opts.text(note.MIME)})
	}

	// LANG (level 1)
	if note.Language != "" {
		tags = append(tags, &gedcom.Tag{Level: 1, Tag: "LANG", Value: opts.text(note.Language)})
	}

	// Translations (level 1) - TRAN with nested MIME/LANG at level 2, and its
	// extension subtags (#1111)
	for k, tran := range note.Translations {
		tags = append(tags, withExtensionTags(sharedNoteTranslationToTags(tran, 1, opts), alignedtags.At(note.TranslationTags, k))...)
	}

	// Source citations (level 1) - SOUR
	for _, cite := range note.SourceCitations {
		tags = append(tags, sourceCitationToTags(cite, 1, opts)...)
	}

	// Identifiers (level 1) - REFN, UID, EXID
	tags = append(tags, refNumbersToTags(note.RefNumbers, note.RefNumberTags, opts)...)
	tags = append(tags, uidsToTags(note.UIDs, 1, opts)...)
	tags = append(tags, externalIDsToTags(note.ExternalIDs, note.ExternalIDTags, 1, opts)...)

	// Change and creation dates (level 1) - CHAN, CREA
	tags = append(tags, changeDateToTags(note.ChangeDate, 1, "CHAN", opts)...)
	tags = append(tags, changeDateToTags(note.CreationDate, 1, "CREA", opts)...)

	// The note's own extension Tags are appended by writeRecord through
	// entityOwnTags, as for every other entity type. Appending the whole
	// field here, as before #711, wrote a decoded shared note's standard
	// substructures twice once its Record.Tags were cleared.

	return tags
}

// entityOwnTags returns the extension tags an entity carries in its own Tags
// field, so a record written from its entity can carry a vendor or
// application tag beside its typed structures (#711): a hand-built Individual
// with a level-1 _MYAPP_ID in Tags writes it after NAME, and a decoded record
// whose Record.Tags were cleared keeps its _-prefixed lines.
//
// Only extension tags (a leading underscore) are taken, each with its
// subordinate block, and not the two the typed model has fields for, _UID
// (Individual.UIDs and friends, written by uidsToTags) and _FSFTID
// (Individual.FamilySearchID). Standard tags are never written from here,
// typed or not: the decoder sets every entity's Tags to the whole raw
// record, so for a decoded record a standard tag that the typed fields did
// not produce is as likely a structure the caller deleted, or one the
// converter dropped, as one the model has no field for. Writing it back
// would resurrect deleted data, so the typed fields stay the only source of
// standard structures and a caller who wants an untyped standard tag kept
// edits Record.Tags. Anything before the first level-1 tag is skipped.
//
// Record.Tags, when non-empty, is still written verbatim and this is never
// consulted (see the package documentation, "Raw Tags Are Authoritative").
func entityOwnTags(entity any) []*gedcom.Tag {
	return ownExtensionBlocks(entityTagsField(entity), typedExtensionTags)
}

// ownExtensionBlocks returns the level-1 extension blocks of tags whose levels
// are relative to their owner (the owner's line is level 0): each level-1 tag
// with a leading underscore that is not in typed, with its subordinate lines.
// typed names the extensions the owner holds in a field; they are written from
// that field, and writing them from Tags too would duplicate or resurrect
// them. Anything before the first level-1 tag is skipped. Record entities
// (entityOwnTags) and every relative Tags field (relativeExtensionTags) share
// this rule.
func ownExtensionBlocks(tags []*gedcom.Tag, typed map[string]bool) []*gedcom.Tag {
	var out []*gedcom.Tag
	keep := false
	for _, t := range tags {
		if t == nil {
			continue
		}
		if t.Level <= 1 {
			keep = t.Level == 1 && strings.HasPrefix(t.Tag, "_") && !typed[t.Tag]
		}
		if keep {
			out = append(out, t)
		}
	}
	return out
}

// typedExtensionTags are the level-1 extension tags a record entity holds in
// a field, so entityOwnTags skips them. Keep in step with uidTagName (_UID)
// and the FamilySearchID writer in individualToTags (_FSFTID).
var typedExtensionTags = map[string]bool{"_UID": true, "_FSFTID": true}

// entityTagsField returns the Tags field of a record entity, or nil for an
// entity type that has none. A typed nil entity has no Tags (ADR 0007).
//
//nolint:gocyclo // One nil-checked case per entity type that has a Tags field.
func entityTagsField(entity any) []*gedcom.Tag {
	switch e := entity.(type) {
	case *gedcom.Individual:
		if e != nil {
			return e.Tags
		}
	case *gedcom.Family:
		if e != nil {
			return e.Tags
		}
	case *gedcom.Source:
		if e != nil {
			return e.Tags
		}
	case *gedcom.Submitter:
		if e != nil {
			return e.Tags
		}
	case *gedcom.Submission:
		if e != nil {
			return e.Tags
		}
	case *gedcom.Repository:
		if e != nil {
			return e.Tags
		}
	case *gedcom.Note:
		if e != nil {
			return e.Tags
		}
	case *gedcom.MediaObject:
		if e != nil {
			return e.Tags
		}
	case *gedcom.SharedNote:
		if e != nil {
			return e.Tags
		}
	}
	return nil
}

// sharedNoteTranslationToTags converts a SharedNoteTranslation to GEDCOM tags at the specified level.
func sharedNoteTranslationToTags(tran *gedcom.SharedNoteTranslation, level int, opts *EncodeOptions) []*gedcom.Tag {
	if tran == nil {
		return nil
	}

	var tags []*gedcom.Tag

	// TRAN tag with translated text. Route Value through textToTags so a
	// multi-line translation splits into TRAN + leading CONT/CONC tags rather
	// than writing an embedded newline onto the TRAN line (which would forge
	// additional GEDCOM records). Symmetric with the decode-side fold (issue #339).
	tags = append(tags, textToTags(tran.Value, level, "TRAN", opts)...)

	// MIME subordinate at level+1
	if tran.MIME != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "MIME", Value: opts.text(tran.MIME)})
	}

	// LANG subordinate at level+1
	if tran.Language != "" {
		tags = append(tags, &gedcom.Tag{Level: level + 1, Tag: "LANG", Value: opts.text(tran.Language)})
	}

	return tags
}

// refNumbersToTags converts record-level reference numbers to level-1 REFN
// tags, each followed by its level-2 TYPE subordinate when set and then by
// its extension subtags, extensions[i] for refNumbers[i] (#1111). Every entry
// is written, in order, so repeated REFN values survive a round trip.
func refNumbersToTags(refNumbers []gedcom.RefNumber, extensions [][]*gedcom.Tag, opts *EncodeOptions) []*gedcom.Tag {
	var tags []*gedcom.Tag
	for k, refn := range refNumbers {
		lines := qualifiedValueToTags("REFN", refn.Value, "TYPE", refn.Type, 1, opts)
		tags = append(tags, withExtensionTags(lines, alignedtags.At(extensions, k))...)
	}
	return tags
}

// uidsToTags converts unique identifiers to UID tags at the given level, in
// order, spelled for the output version (uidTagName).
func uidsToTags(uids []string, level int, opts *EncodeOptions) []*gedcom.Tag {
	var tags []*gedcom.Tag
	name := uidTagName(opts)
	for _, uid := range uids {
		tags = append(tags, &gedcom.Tag{Level: level, Tag: name, Value: opts.text(uid)})
	}
	return tags
}

// uidTagName is the tag a unique identifier is written under: _UID, the
// vendor extension every GEDCOM 5.5/5.5.1 desktop producer uses for the same
// identifier and the decoder reads into the same field (#715), when the
// output version forOutput resolved is 5.5 or 5.5.1; otherwise UID, the
// GEDCOM 7.0 structure. An unknown output version, or any other version
// such as a 7.x draft, writes UID, as before.
func uidTagName(opts *EncodeOptions) string {
	if opts != nil && (opts.version == gedcom.Version55 || opts.version == gedcom.Version551) {
		return "_UID"
	}
	return "UID"
}

// externalIDsToTags converts a slice of ExternalIDs to GEDCOM tags at the
// specified level: each EXID with its TYPE subordinate when set and then its
// extension subtags, extensions[i] for externalIDs[i] (#1111).
func externalIDsToTags(externalIDs []*gedcom.ExternalID, extensions [][]*gedcom.Tag, level int, opts *EncodeOptions) []*gedcom.Tag {
	var tags []*gedcom.Tag
	for k, exid := range externalIDs {
		if exid != nil {
			lines := qualifiedValueToTags("EXID", exid.Value, "TYPE", exid.Type, level, opts)
			tags = append(tags, withExtensionTags(lines, alignedtags.At(extensions, k))...)
		}
	}
	return tags
}
