package converter

import (
	"slices"
	"strconv"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// enumKind names an enumerated payload whose vocabulary differs between
// GEDCOM 5.5/5.5.1 and 7.0 (issue #704). Each is identified by its tag and
// where it sits; see enumKindAt.
type enumKind int

const (
	enumNone            enumKind = iota
	enumSex                      // INDI.SEX
	enumNameType                 // INDI.NAME.TYPE
	enumPedigree                 // FAMC.PEDI
	enumChildStatus              // FAMC.STAT
	enumOrdinanceStatus          // BAPL/CONL/ENDL/INIL/SLGC/SLGS.STAT
	enumMedia                    // MEDI
	enumRecordMedia              // OBJE.FILE.FORM.TYPE (5.5.1) / OBJE.FILE.FORM.MEDI (7.0)
	enumAdoptedBy                // FAMC.ADOP
	enumAssociation              // ASSO.RELA (5.x) / ASSO.ROLE (7.0)
	enumEventRole                // SOUR.EVEN.ROLE
	enumAge                      // AGE
	enumCitedEvent               // SOUR.EVEN (to 5.x only)
)

// ordinanceTags are the LDS ordinances whose STAT draws from the ordinance
// status set.
var ordinanceTags = map[string]bool{
	"BAPL": true, "CONL": true, "ENDL": true, "INIL": true, "SLGC": true, "SLGS": true,
}

// v7Enums lists, for each enumerated payload, its GEDCOM 7.0 values
// (enumerationsets.tsv), each keyed by the uppercase GEDCOM 5.5/5.5.1 spelling
// that maps to it. Most spellings differ only in case; the ordinance status
// set also renames PRE-1970 and DNS/CAN. A set with OTHER is open: a 5.x value
// it does not list becomes OTHER with the value as its PHRASE, when 5.x admits
// that value as free text (v5OpenEnums).
var v7Enums = map[enumKind]map[string]string{
	enumSex:      {"M": "M", "F": "F", "U": "U", "X": "X"},
	enumNameType: {"AKA": "AKA", "BIRTH": "BIRTH", "IMMIGRANT": "IMMIGRANT", "MAIDEN": "MAIDEN", "MARRIED": "MARRIED", "PROFESSIONAL": "PROFESSIONAL", "OTHER": "OTHER"},
	enumPedigree: {"ADOPTED": "ADOPTED", "BIRTH": "BIRTH", "FOSTER": "FOSTER", "SEALING": "SEALING", "OTHER": "OTHER"},
	enumChildStatus: {
		"CHALLENGED": "CHALLENGED", "DISPROVEN": "DISPROVEN", "PROVEN": "PROVEN",
	},
	enumOrdinanceStatus: {
		"BIC": "BIC", "CANCELED": "CANCELED", "CHILD": "CHILD", "COMPLETED": "COMPLETED",
		"DNS": "DNS", "DNS/CAN": "DNS_CAN", "DNS_CAN": "DNS_CAN", "EXCLUDED": "EXCLUDED",
		"INFANT": "INFANT", "PRE-1970": "PRE_1970", "PRE_1970": "PRE_1970",
		"STILLBORN": "STILLBORN", "SUBMITTED": "SUBMITTED", "UNCLEARED": "UNCLEARED",
	},
	enumMedia: {
		"AUDIO": "AUDIO", "BOOK": "BOOK", "CARD": "CARD", "ELECTRONIC": "ELECTRONIC",
		"FICHE": "FICHE", "FILM": "FILM", "MAGAZINE": "MAGAZINE", "MANUSCRIPT": "MANUSCRIPT",
		"MAP": "MAP", "NEWSPAPER": "NEWSPAPER", "OTHER": "OTHER", "PHOTO": "PHOTO",
		"TOMBSTONE": "TOMBSTONE", "VIDEO": "VIDEO",
	},
	enumAdoptedBy: {"HUSB": "HUSB", "WIFE": "WIFE", "BOTH": "BOTH"},
	// enumset-EVENATTR, the set a citation's EVEN draws from. Every 5.x
	// EVENT_TYPE_CITED_FROM value is in it, so it is listed for isV7Value
	// alone: enumKindAt names it only on a conversion to 5.x.
	enumCitedEvent: setIdentity(v7CitedEvents...),
}

// v7CitedEvents are the values of 7.0's enumset-EVENATTR: every individual
// and family event and attribute tag.
var v7CitedEvents = []string{
	"ADOP", "ANUL", "BAPM", "BARM", "BASM", "BIRT", "BLES", "BURI", "CAST", "CENS",
	"CHR", "CHRA", "CONF", "CREM", "DEAT", "DIV", "DIVF", "DSCR", "EDUC", "EMIG",
	"ENGA", "EVEN", "FACT", "FCOM", "GRAD", "IDNO", "IMMI", "MARB", "MARC", "MARL",
	"MARR", "MARS", "NATI", "NATU", "NCHI", "NMR", "OCCU", "ORDN", "PROB", "PROP",
	"RELI", "RESI", "RETI", "SSN", "TITL", "WILL",
}

// v5Enums lists, for each enumerated payload, the GEDCOM 5.5/5.5.1 spelling of
// each 7.0 value that grammar defines. A 7.0 value missing here has no 5.x
// equivalent: in a payload that admits user-defined text (v5OpenEnums) it is
// kept as that text, and otherwise it is kept and reported as data loss.
var v5Enums = map[enumKind]map[string]string{
	enumSex:      {"M": "M", "F": "F", "U": "U"},
	enumNameType: {"AKA": "aka", "BIRTH": "birth", "IMMIGRANT": "immigrant", "MAIDEN": "maiden", "MARRIED": "married"},
	enumPedigree: {"ADOPTED": "adopted", "BIRTH": "birth", "FOSTER": "foster", "SEALING": "sealing"},
	enumChildStatus: {
		"CHALLENGED": "challenged", "DISPROVEN": "disproven", "PROVEN": "proven",
	},
	enumOrdinanceStatus: {
		"BIC": "BIC", "CANCELED": "CANCELED", "CHILD": "CHILD", "COMPLETED": "COMPLETED",
		"DNS": "DNS", "DNS_CAN": "DNS/CAN", "EXCLUDED": "EXCLUDED", "INFANT": "INFANT",
		"PRE_1970": "PRE-1970", "STILLBORN": "STILLBORN", "SUBMITTED": "SUBMITTED",
		"UNCLEARED": "UNCLEARED",
	},
	enumMedia: {
		"AUDIO": "audio", "BOOK": "book", "CARD": "card", "ELECTRONIC": "electronic",
		"FICHE": "fiche", "FILM": "film", "MAGAZINE": "magazine", "MANUSCRIPT": "manuscript",
		"MAP": "map", "NEWSPAPER": "newspaper", "PHOTO": "photo", "TOMBSTONE": "tombstone",
		"VIDEO": "video",
	},
	enumAdoptedBy: {"HUSB": "HUSB", "WIFE": "WIFE", "BOTH": "BOTH"},
	// 5.5.1 EVENT_TYPE_CITED_FROM: the event tags and 5.x ATTRIBUTE_TYPE,
	// which has no DSCR, IDNO, NCHI, NMR or SSN.
	enumCitedEvent: setIdentity(slices.DeleteFunc(slices.Clone(v7CitedEvents), func(v string) bool {
		return v == "DSCR" || v == "IDNO" || v == "NCHI" || v == "NMR" || v == "SSN"
	})...),
}

// v5OrdinanceStatuses lists, for each 5.x version and LDS ordinance, the
// statuses its grammar defines (testdata/spec/gedcom-5.5*/primitives.tsv):
// unlike 7.0, 5.x gives each ordinance its own set, so a status v5Enums
// spells may still be undefined for the ordinance it is under (#1044).
var v5OrdinanceStatuses = map[gedcom.Version]map[string]map[string]bool{
	gedcom.Version55: {
		"BAPL": setOf("CHILD", "CLEARED", "COMPLETED", "INFANT", "PRE-1970", "QUALIFIED", "STILLBORN", "SUBMITTED", "UNCLEARED"),
		"CONL": setOf("CHILD", "CLEARED", "COMPLETED", "INFANT", "PRE-1970", "QUALIFIED", "STILLBORN", "SUBMITTED", "UNCLEARED"),
		"ENDL": setOf("CHILD", "CLEARED", "COMPLETED", "INFANT", "PRE-1970", "QUALIFIED", "STILLBORN", "SUBMITTED", "UNCLEARED"),
		"SLGC": setOf("BIC", "CLEARED", "COMPLETED", "DNS", "PRE-1970", "QUALIFIED", "STILLBORN", "SUBMITTED", "UNCLEARED"),
		"SLGS": setOf("CANCELED", "CLEARED", "COMPLETED", "DNS", "DNS/CAN", "PRE-1970", "QUALIFIED", "SUBMITTED", "UNCLEARED"),
	},
	gedcom.Version551: {
		"BAPL": setOf("CHILD", "COMPLETED", "EXCLUDED", "PRE-1970", "STILLBORN", "SUBMITTED", "UNCLEARED"),
		"CONL": setOf("CHILD", "COMPLETED", "EXCLUDED", "PRE-1970", "STILLBORN", "SUBMITTED", "UNCLEARED"),
		"ENDL": setOf("CHILD", "COMPLETED", "EXCLUDED", "INFANT", "PRE-1970", "STILLBORN", "SUBMITTED", "UNCLEARED"),
		"SLGC": setOf("BIC", "COMPLETED", "EXCLUDED", "DNS", "PRE-1970", "STILLBORN", "SUBMITTED", "UNCLEARED"),
		"SLGS": setOf("CANCELED", "COMPLETED", "DNS", "DNS/CAN", "EXCLUDED", "PRE-1970", "SUBMITTED", "UNCLEARED"),
	},
}

// v55Undefined lists the 5.x spellings in v5Enums that GEDCOM 5.5 does not
// define (testdata/spec/gedcom-5.5/primitives.tsv): its SEX_VALUE is M or F,
// and its ATTRIBUTE_TYPE, so EVENT_TYPE_CITED_FROM, has no FACT.
var v55Undefined = map[enumKind]map[string]bool{enumSex: {"U": true}, enumCitedEvent: {"FACT": true}}

// setOf returns the set of values.
func setOf(values ...string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, v := range values {
		set[v] = true
	}
	return set
}

// setIdentity returns the map of each value to itself.
func setIdentity(values ...string) map[string]string {
	m := make(map[string]string, len(values))
	for _, v := range values {
		m[v] = v
	}
	return m
}

// v7Values is, for each enumerated payload in v7Enums, the set of values
// GEDCOM 7.0 defines for it.
var v7Values = func() map[enumKind]map[string]bool {
	m := make(map[enumKind]map[string]bool, len(v7Enums))
	for kind, values := range v7Enums {
		m[kind] = make(map[string]bool, len(values))
		for _, v := range values {
			m[kind][v] = true
		}
	}
	return m
}()

// v5OpenEnums are the 5.x payloads that admit user-defined text, so a 7.0
// value they do not define (NAME.TYPE PROFESSIONAL) is kept as that text, and
// an OTHER with a PHRASE becomes the phrase. 5.x SOURCE_MEDIA_TYPE is closed,
// so MEDI is not one: its OTHER is dropped (downgradeEnum).
var v5OpenEnums = map[enumKind]bool{enumNameType: true}

// v7Roles maps each GEDCOM 7.0 ROLE value to the word for it, which a 5.x
// RELA or role descriptor spells out.
var v7Roles = map[string]string{
	"CHIL": "child", "CLERGY": "clergy", "FATH": "father", "FRIEND": "friend",
	"GODP": "godparent", "HUSB": "husband", "MOTH": "mother", "MULTIPLE": "multiple",
	"NGHBR": "neighbor", "OFFICIATOR": "officiator", "PARENT": "parent",
	"SPOU": "spouse", "WIFE": "wife", "WITN": "witness", "OTHER": "other",
}

// v7RoleByWord is v7Roles inverted, keyed by the uppercase word.
var v7RoleByWord = func() map[string]string {
	m := make(map[string]string, len(v7Roles))
	for role, word := range v7Roles {
		m[strings.ToUpper(word)] = role
	}
	return m
}()

// v5EventRoles are the ROLE_IN_EVENT values 5.x defines besides a
// parenthesised role descriptor.
var v5EventRoles = map[string]bool{"CHIL": true, "HUSB": true, "WIFE": true, "MOTH": true, "FATH": true, "SPOU": true}

// v5AgeKeywords maps each 5.x AGE keyword to the 7.0 age the specification's
// migration notes give it; the keyword itself moves into PHRASE.
var v5AgeKeywords = map[string]string{"CHILD": "< 8y", "INFANT": "< 1y", "STILLBORN": "0y"}

// transformEnumerations rewrites every enumerated payload in record.Tags into
// the target version's vocabulary (issue #704). To 7.0 the values are
// uppercased (NAME.TYPE aka -> AKA, PEDI birth -> BIRTH, STAT challenged ->
// CHALLENGED, MEDI photo -> PHOTO); a free-text value an open 7.0 set does
// not list becomes OTHER with the value as its PHRASE; ASSO.RELA
// becomes ROLE (an exact role name as is, a role's word, such as neighbor, as
// that role with the word as PHRASE, anything else as OTHER + PHRASE); a 5.x
// AGE keyword (CHILD, INFANT, STILLBORN) becomes the age the 7.0 migration
// notes give it with the keyword as PHRASE; and a 5.x age is written in 7.0
// age syntax (<8 -> "< 8y", 11m99y -> "99y 11m").
//
// To 5.5/5.5.1 the inverse applies: values are written in the 5.x spelling,
// OTHER + PHRASE in a payload that admits free text becomes the phrase, a
// MEDI OTHER, which the closed 5.x set lacks, is removed with its PHRASE
// (a Dropped note and data loss), ASSO.ROLE becomes RELA (its PHRASE, or the role's word), a SOUR.EVEN.ROLE
// 5.x does not define becomes a parenthesised descriptor, an AGE whose PHRASE
// is a 5.x keyword becomes that keyword, and a 7.0 age loses the space after
// its bound and has its weeks counted as days. A PHRASE consumed this way is
// removed; one that is not is left for dropV7OnlyTags to report.
//
// Each rewrite is a Normalized note. A value with no equivalent in the target
// (SEX X, PEDI OTHER, a citation's EVEN DSCR) is left unchanged, reported as
// a Preserved note and, once per conversion, as DataLoss naming the affected
// records, so StrictDataLoss rejects it. A value its source version does not
// define either (an AGE that does not parse, an unknown value in a closed set)
// is left unchanged and reported as a Preserved note only: the conversion
// loses nothing that was valid. RESN is left to transformRestrictions.
//
// Only record.Tags is rewritten; a record without Tags is written from its
// entity and is left alone. Nor is anything beneath an extension tag, whose
// substructures the specification does not define.
func transformEnumerations(doc *gedcom.Document, target gedcom.Version, report *gedcom.ConversionReport) {
	t := &enumTranslator{target: target, toV7: target == gedcom.Version70, report: report}
	for _, record := range doc.Records {
		if record == nil || len(record.Tags) == 0 {
			continue
		}
		record.Tags = t.translateTags(record.Tags, string(record.Type), record.XRef)
	}
	if t.count > 0 {
		report.AddTransformation(gedcom.Transformation{
			Type:        "ENUMERATION_CONVERTED",
			Description: "Converted enumerated values to the target GEDCOM version's vocabulary",
			Count:       t.count,
		})
	}
	if len(t.dropped) > 0 {
		report.AddDataLoss(gedcom.DataLossItem{
			Feature:         "MEDI OTHER",
			Reason:          "GEDCOM " + target.String() + " has no OTHER media type; MEDI OTHER and its PHRASE removed",
			AffectedRecords: t.dropped,
		})
	}
	t.reportUnmappedLoss()
}

// check55Enumerations reports, on a 5.5.1 -> 5.5 conversion, each enumerated
// value 5.5.1 defines that 5.5 does not (SEX U, an ordinance's STAT EXCLUDED,
// a citation's EVEN FACT), as transformEnumerations reports one on a 7.0 ->
// 5.5 conversion: the value is kept, a Preserved note and Enumerated values
// data loss (#1092). The spellings are the same in both versions, so nothing
// is rewritten. RESN is left to transformRestrictions.
func check55Enumerations(doc *gedcom.Document, report *gedcom.ConversionReport) {
	t := &enumTranslator{target: gedcom.Version55, report: report}
	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		var path []string // tag names by level, starting at level 1
		for _, tag := range record.Tags {
			if tag == nil || tag.Level < 1 {
				continue
			}
			path = append(path[:min(tag.Level-1, len(path))], tag.Tag)
			kind := enumKindAt(string(record.Type), path, false)
			if kind == enumNone || tag.Value == "" {
				continue
			}
			r := enumResult{tag: tag.Tag, value: strings.TrimSpace(tag.Value)}
			t.checkOrdinanceStatus(kind, r, path, string(record.Type), record.XRef)
			t.check55Value(kind, r, path, string(record.Type), record.XRef)
		}
	}
	t.reportUnmappedLoss()
}

// enumTranslator carries one transformEnumerations pass.
type enumTranslator struct {
	target gedcom.Version
	toV7   bool
	report *gedcom.ConversionReport
	count  int

	// unmapped lists, once each in visit order, the records holding a value
	// with no target equivalent.
	unmapped     []string
	unmappedSeen map[string]bool
	// dropped lists, once each in visit order, the records a MEDI OTHER was
	// removed from.
	dropped []string
}

// enumResult is the outcome of translating one enumerated payload.
type enumResult struct {
	tag, value string
	// phrase is the PHRASE to add beneath the tag (to 7.0); usePhrase says the
	// existing PHRASE was folded into value and is removed (to 5.x).
	phrase    string
	usePhrase bool
	// unmapped says the value has no target equivalent and is left as is;
	// invalid says it is not a valid source-version value either.
	unmapped, invalid bool
	// dropped says the structure has no target equivalent and is removed
	// with its PHRASE (to 5.x).
	dropped bool
}

// translateTags returns tags with every enumerated payload translated.
func (t *enumTranslator) translateTags(tags []*gedcom.Tag, recordType, xref string) []*gedcom.Tag {
	out := make([]*gedcom.Tag, 0, len(tags))
	var path []string // tag names by level, starting at level 1
	skipBelow := -1   // level of a removed PHRASE whose block is being skipped
	removed := map[*gedcom.Tag]bool{}
	for i, tag := range tags {
		if tag == nil {
			out = append(out, tag)
			continue
		}
		if skipBelow >= 0 && tag.Level > skipBelow {
			continue
		}
		skipBelow = -1
		if removed[tag] {
			skipBelow = tag.Level
			continue
		}
		out = append(out, tag)
		if tag.Level < 1 {
			continue
		}
		path = append(path[:min(tag.Level-1, len(path))], tag.Tag)
		kind := enumKindAt(recordType, path, t.toV7)
		if kind == enumNone || tag.Value == "" {
			continue
		}
		if kind == enumRecordMedia && t.target == gedcom.Version55 {
			// 5.5 has no FORM.TYPE: demoteMediaRecords reports the MEDI as
			// lost under its own name rather than as a renamed TYPE.
			continue
		}

		added, consumed, dropped := t.translate(tags, i, kind, path, recordType, xref)
		if dropped {
			out = out[:len(out)-1]
			skipBelow = tag.Level
			continue
		}
		if added != nil {
			out = append(out, added)
		}
		if consumed != nil {
			removed[consumed] = true
		}
	}
	return out
}

// translate translates the enumerated payload of kind at tags[i], whose path
// is path, renaming the tag in place and recording the rewrite. It returns the
// PHRASE to insert after the tag (to 7.0) and the existing PHRASE it folded
// into the value, which the caller removes (to 5.x), or reports dropped for a
// payload with no 5.x form (MEDI OTHER), whose block the caller removes.
func (t *enumTranslator) translate(tags []*gedcom.Tag, i int, kind enumKind, path []string, recordType, xref string) (added, consumed *gedcom.Tag, dropped bool) {
	tag := tags[i]
	phraseTag := subordinatePhrase(tags, i)
	var phrase string
	if phraseTag != nil {
		phrase = phraseTag.Value
	}
	var r enumResult
	if t.toV7 {
		r = upgradeEnum(kind, tag.Tag, tag.Value)
	} else {
		r = downgradeEnum(kind, tag.Tag, tag.Value, phrase)
		t.checkOrdinanceStatus(kind, r, path, recordType, xref)
		t.check55Value(kind, r, path, recordType, xref)
	}

	if r.dropped {
		t.reportDropped(tags, i, path, recordType, xref, phrase)
		return nil, nil, true
	}
	if r.unmapped {
		// The value is kept, but under the target's tag for it (5.5.1
		// FORM.TYPE is 7.0 FORM.MEDI).
		tag.Tag = r.tag
		path[len(path)-1] = r.tag
		t.reportUnmapped(BuildNestedPath(recordType, xref, path...), tag.Tag, tag.Value, xref, r.invalid)
		return nil, nil, false
	}
	if r.tag == tag.Tag && r.value == tag.Value && (r.phrase == "" || phraseTag != nil) && !r.usePhrase {
		return nil, nil, false
	}
	original := tag.Value
	if r.usePhrase {
		original += " + PHRASE " + phrase
		consumed = phraseTag
	}
	addPhrase := r.phrase != "" && phraseTag == nil
	result := r.value
	if addPhrase {
		result += " + PHRASE " + r.phrase
	}
	if r.tag != tag.Tag {
		original = tag.Tag + " " + original
		result = r.tag + " " + result
	}
	tag.Tag, tag.Value = r.tag, r.value
	path[len(path)-1] = r.tag
	if addPhrase {
		added = &gedcom.Tag{Level: tag.Level + 1, Tag: "PHRASE", Value: r.phrase}
	}
	t.count++
	t.report.AddNormalized(gedcom.ConversionNote{
		Path:     BuildNestedPath(recordType, xref, path...),
		Original: original,
		Result:   result,
		Reason:   "Translated to the GEDCOM " + t.target.String() + " " + r.tag + " vocabulary",
	})
	return added, consumed, false
}

// reportDropped reports the block tags[i] opens, at path, with phrase its
// PHRASE, as a Dropped note, and lists its record for the data loss item.
func (t *enumTranslator) reportDropped(tags []*gedcom.Tag, i int, path []string, recordType, xref, phrase string) {
	original := tags[i].Tag + " " + tags[i].Value
	if phrase != "" {
		original += " + PHRASE " + phrase
	}
	block := removedBlock{path: path, lines: blockLines(tags[i:blockEnd(tags, i)])}
	t.report.AddDropped(block.droppedNote(recordType, xref, original,
		"GEDCOM "+t.target.String()+" has no OTHER media type and no place for its phrase"))
	if !slices.Contains(t.dropped, xref) {
		t.dropped = append(t.dropped, xref)
	}
}

// reportUnmapped reports a value with no equivalent in the target version: as
// data loss too, unless it was not a valid source-version value either.
func (t *enumTranslator) reportUnmapped(where, tag, value, xref string, invalid bool) {
	reason := "No GEDCOM " + t.target.String() + " equivalent for this " + tag + " value; left unchanged"
	if invalid {
		reason = "Not a valid " + tag + " value in the source GEDCOM version either; left unchanged"
	}
	t.addUnmapped(where, value, xref, reason, invalid)
}

// checkOrdinanceStatus reports an ordinance status r translated to, one the
// target spells but does not define for the ordinance at path (CONL.STAT
// INFANT in 5.5.1), as reportUnmapped reports a value with no equivalent. The
// value is still written in that spelling. Any other result is left alone.
func (t *enumTranslator) checkOrdinanceStatus(kind enumKind, r enumResult, path []string, recordType, xref string) {
	if kind != enumOrdinanceStatus || r.unmapped || len(path) < 2 {
		return
	}
	ordinance, value := path[len(path)-2], r.value
	if statuses, ok := v5OrdinanceStatuses[t.target][ordinance]; !ok || statuses[value] {
		return
	}
	reason := "GEDCOM " + t.target.String() + " does not define this STAT value for " + ordinance + "; written in its " + t.target.String() + " spelling"
	t.addUnmapped(BuildNestedPath(recordType, xref, path...), value, xref, reason, false)
}

// check55Value reports a value r translated to that 5.x spells but 5.5 does
// not define (SEX U), as reportUnmapped reports a value with no equivalent,
// on a conversion to 5.5. The value is still written. Any other result is
// left alone.
func (t *enumTranslator) check55Value(kind enumKind, r enumResult, path []string, recordType, xref string) {
	if t.target != gedcom.Version55 || r.unmapped || !v55Undefined[kind][r.value] {
		return
	}
	reason := "GEDCOM 5.5 does not define this " + r.tag + " value; left unchanged"
	t.addUnmapped(BuildNestedPath(recordType, xref, path...), r.value, xref, reason, false)
}

// addUnmapped adds the Preserved note for an unmapped value and, unless it
// was invalid in the source too, lists its record for the data loss item.
func (t *enumTranslator) addUnmapped(where, value, xref, reason string, invalid bool) {
	t.report.AddPreserved(gedcom.ConversionNote{
		Path:     where,
		Original: value,
		Result:   value,
		Reason:   reason,
	})
	if invalid {
		return
	}
	if t.unmappedSeen == nil {
		t.unmappedSeen = make(map[string]bool)
	}
	if !t.unmappedSeen[xref] {
		t.unmappedSeen[xref] = true
		t.unmapped = append(t.unmapped, xref)
	}
}

// reportUnmappedLoss reports the records holding a value with no target
// equivalent, if any, as one data loss item.
func (t *enumTranslator) reportUnmappedLoss() {
	if len(t.unmapped) > 0 {
		t.report.AddDataLoss(gedcom.DataLossItem{
			Feature:         "Enumerated values",
			Reason:          "No GEDCOM " + t.target.String() + " equivalent; value left unchanged and not valid " + t.target.String(),
			AffectedRecords: t.unmapped,
		})
	}
}

// reportOrdinanceStatuses55To551 reports, on a 5.5 -> 5.5.1 upgrade, each LDS
// ordinance STAT value that 5.5.1 does not define for its ordinance (#1091):
// 5.5's CLEARED and QUALIFIED, which 5.5.1 removed, and INFANT under CONL.
// The two versions spell their statuses alike, so nothing is translated; as
// transformEnumerations does for a value with no target equivalent, each is
// kept, a Preserved note and, once per conversion, data loss naming its
// records. A value 5.5 does not define for the ordinance either is a
// Preserved note only. A record with no Tags has its entity's ordinances
// read instead.
func reportOrdinanceStatuses55To551(doc *gedcom.Document, report *gedcom.ConversionReport) {
	t := &enumTranslator{target: gedcom.Version551, report: report}
	check := func(record *gedcom.Record, ordinance, value string) {
		statuses := v5OrdinanceStatuses[gedcom.Version551][ordinance]
		if statuses == nil || value == "" || statuses[value] {
			return
		}
		t.reportUnmapped(BuildNestedPath(string(record.Type), record.XRef, ordinance, "STAT"), "STAT", value, record.XRef,
			!v5OrdinanceStatuses[gedcom.Version55][ordinance][value])
	}
	for _, record := range doc.Records {
		if record == nil || isExtension(string(record.Type)) {
			continue
		}
		if len(record.Tags) == 0 {
			_, _, ordinances := entityFacts(record.Entity)
			for _, o := range ordinances {
				if o != nil {
					check(record, string(o.Type), o.Status)
				}
			}
			continue
		}
		for i, tag := range record.Tags {
			if tag != nil && tag.Level == 2 && tag.Tag == "STAT" {
				check(record, ordinanceAbove(record.Tags, i), tag.Value)
			}
		}
	}
	t.reportUnmappedLoss()
}

// subordinatePhrase returns the PHRASE directly beneath tags[i], or nil.
func subordinatePhrase(tags []*gedcom.Tag, i int) *gedcom.Tag {
	level := tags[i].Level
	for _, sub := range tags[i+1:] {
		if sub == nil {
			continue
		}
		if sub.Level <= level {
			break
		}
		if sub.Level == level+1 && sub.Tag == "PHRASE" {
			return sub
		}
	}
	return nil
}

// enumKindAt names the enumerated payload at path (tag names by level, the
// last being the tag itself) in a record of recordType, for a conversion to
// 7.0 when toV7 is set and to 5.x otherwise. Only the association tag differs
// by direction: 5.x RELA, 7.0 ROLE. Nothing in an extension record or beneath
// an extension tag is one: the specification does not define their
// substructures.
//
//nolint:gocyclo // One case per enumerated structure; splitting it would scatter the table
func enumKindAt(recordType string, path []string, toV7 bool) enumKind {
	if strings.HasPrefix(recordType, "_") {
		return enumNone
	}
	for _, p := range path {
		if strings.HasPrefix(p, "_") {
			return enumNone
		}
	}
	tag := path[len(path)-1]
	parent, grandparent := recordType, ""
	if len(path) >= 2 {
		parent = path[len(path)-2]
		grandparent = recordType
	}
	if len(path) >= 3 {
		grandparent = path[len(path)-3]
	}
	indi := recordType == string(gedcom.RecordTypeIndividual)
	switch tag {
	case "SEX":
		if indi && len(path) == 1 {
			return enumSex
		}
	case "TYPE":
		if indi && len(path) == 2 && parent == "NAME" {
			return enumNameType
		}
		if toV7 && isRecordMediaForm(recordType, path) {
			return enumRecordMedia
		}
	case "PEDI":
		if parent == "FAMC" {
			return enumPedigree
		}
	case "STAT":
		if parent == "FAMC" {
			return enumChildStatus
		}
		if ordinanceTags[parent] {
			return enumOrdinanceStatus
		}
	// MEDI and AGE are legal under many parents, so outside extensions they
	// are matched by tag alone.
	case "MEDI":
		if !toV7 && isRecordMediaForm(recordType, path) {
			return enumRecordMedia
		}
		return enumMedia
	case "ADOP":
		if parent == "FAMC" {
			return enumAdoptedBy
		}
	case "RELA":
		if toV7 && parent == "ASSO" {
			return enumAssociation
		}
	case "ROLE":
		if !toV7 && parent == "ASSO" {
			return enumAssociation
		}
		if parent == "EVEN" && grandparent == "SOUR" {
			return enumEventRole
		}
	case "AGE":
		return enumAge
	case "EVEN":
		// A citation's EVEN; a source record's level-1 EVEN is not one.
		if !toV7 && parent == "SOUR" && len(path) >= 2 {
			return enumCitedEvent
		}
	}
	return enumNone
}

// isRecordMediaForm reports whether path is the media type of a multimedia
// record's file: FILE.FORM.TYPE in 5.5.1, FILE.FORM.MEDI in 7.0. (A 5.5.1
// multimedia link writes it MEDI, as 7.0 does.)
func isRecordMediaForm(recordType string, path []string) bool {
	return recordType == string(gedcom.RecordTypeMedia) && len(path) == 3 &&
		path[0] == "FILE" && path[1] == "FORM"
}

// upgradeEnum translates a 5.x payload of kind into 7.0.
func upgradeEnum(kind enumKind, tag, value string) enumResult {
	if kind == enumRecordMedia {
		r := upgradeEnum(enumMedia, tag, value)
		r.tag = "MEDI"
		return r
	}
	r := enumResult{tag: tag, value: value}
	trimmed := strings.TrimSpace(value)
	switch kind {
	case enumAssociation:
		r.tag = "ROLE"
		r.value, r.phrase = upgradeRole(trimmed)
	case enumEventRole:
		inner := trimmed
		if strings.HasPrefix(inner, "(") && strings.HasSuffix(inner, ")") {
			inner = strings.TrimSpace(inner[1 : len(inner)-1])
		}
		if inner == "" {
			r.unmapped = true
			break
		}
		r.value, r.phrase = upgradeRole(inner)
	case enumAge:
		r.value, r.phrase, r.unmapped = upgradeAge(trimmed)
	default:
		upper := strings.ToUpper(trimmed)
		if v, ok := v7Enums[kind][upper]; ok && (upper != "OTHER" || v5OpenEnums[kind]) {
			// A closed 5.x set has no other either, so MEDI other is left
			// unchanged below rather than made an OTHER the downgrade drops.
			r.value = v
		} else if _, open := v7Enums[kind]["OTHER"]; open && v5OpenEnums[kind] {
			// Only a value 5.x admits as free text is valid in the source;
			// one outside a closed 5.x set (MEDI image) is left unchanged,
			// so the downgrade, which holds that set closed, gets it back.
			r.value, r.phrase = "OTHER", trimmed
		} else {
			r.unmapped = true
		}
	}
	if r.unmapped {
		// Every 5.x value 5.x defines has a 7.0 equivalent, so one without is
		// not a valid 5.x value either.
		return enumResult{tag: tag, value: value, unmapped: true, invalid: true}
	}
	return r
}

// upgradeRole maps a 5.x role description to a 7.0 ROLE and PHRASE: a role
// name as is, a role's word as that role with the word kept as PHRASE (the
// gedcom7code rela_1 conversion), and anything else as OTHER + PHRASE.
func upgradeRole(text string) (role, phrase string) {
	upper := strings.ToUpper(text)
	if _, ok := v7Roles[upper]; ok && upper != "OTHER" {
		return upper, ""
	}
	if role, ok := v7RoleByWord[upper]; ok && role != "OTHER" {
		return role, text
	}
	return "OTHER", text
}

// downgradeEnum translates a 7.0 payload of kind, with the PHRASE beneath it
// (empty when there is none), into 5.x.
func downgradeEnum(kind enumKind, tag, value, phrase string) enumResult {
	if kind == enumRecordMedia {
		r := downgradeEnum(enumMedia, tag, value, phrase)
		r.tag = "TYPE"
		return r
	}
	r := enumResult{tag: tag, value: value}
	upper := strings.ToUpper(strings.TrimSpace(value))
	switch kind {
	case enumAssociation:
		r.tag = "RELA"
		r.value, r.usePhrase = downgradeRole(upper, value, phrase)
	case enumEventRole:
		if phrase == "" && v5EventRoles[upper] {
			r.value = upper
			break
		}
		var desc string
		desc, r.usePhrase = downgradeRole(upper, value, phrase)
		r.value = "(" + desc + ")"
	case enumAge:
		if _, ok := v5AgeKeywords[strings.ToUpper(strings.TrimSpace(phrase))]; ok {
			r.value, r.usePhrase = strings.TrimSpace(phrase), true
			break
		}
		r.value, r.unmapped = downgradeAge(value)
		r.invalid = r.unmapped
	default:
		v, ok := v5Enums[kind][upper]
		switch {
		case ok:
			r.value = v
		case kind == enumMedia && strings.TrimSpace(value) == "OTHER":
			// 5.x SOURCE_MEDIA_TYPE is closed and has no OTHER, and no
			// structure beside it can hold the phrase. A lowercase other is
			// not the 7.0 value (enumerations are case-sensitive) but a 5.x
			// one kept by the upgrade, so it is kept as written.
			r.dropped = true
		case !v5OpenEnums[kind]:
			r.unmapped, r.invalid = true, !isV7Value(kind, strings.TrimSpace(value))
		case upper == "OTHER" && phrase != "":
			r.value, r.usePhrase = phrase, true
		}
	}
	if r.unmapped {
		return enumResult{tag: tag, value: value, unmapped: true, invalid: r.invalid}
	}
	return r
}

// isV7Value reports whether upper is a valid 7.0 value of kind: one 7.0
// defines, or an extension tag (MEDI _MICROFILM), which 7.0 admits in any
// enumeration set.
func isV7Value(kind enumKind, upper string) bool {
	return v7Values[kind][upper] || isExtension(upper)
}

// downgradeRole describes a 7.0 ROLE for 5.x: its PHRASE when it has one,
// otherwise the role's word, or the value itself for a role 7.0 does not
// define (an extension). usePhrase reports that the PHRASE was used.
func downgradeRole(upper, value, phrase string) (desc string, usePhrase bool) {
	if phrase != "" {
		return phrase, true
	}
	if word, ok := v7Roles[upper]; ok {
		return word, false
	}
	return value, false
}

// parseAge reads an age leniently: an optional < or > bound, then terms of
// a count and a unit (y, m, w, d, in either case) in any order, with any
// spacing, or a bare count read as years. It reports !ok for anything else,
// or a unit given twice.
func parseAge(s string) (bound byte, terms map[byte]int, ok bool) {
	s = strings.Join(strings.Fields(s), "")
	if s != "" && (s[0] == '<' || s[0] == '>') {
		bound, s = s[0], s[1:]
	}
	if s == "" {
		return 0, nil, false
	}
	terms = map[byte]int{}
	for s != "" {
		j := 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == 0 {
			return 0, nil, false
		}
		n, err := strconv.Atoi(s[:j])
		if err != nil {
			return 0, nil, false
		}
		if j == len(s) {
			if len(terms) > 0 {
				return 0, nil, false
			}
			terms['y'] = n
			break
		}
		unit := s[j] | 0x20 // ASCII lowercase
		if !strings.ContainsRune("ymwd", rune(unit)) {
			return 0, nil, false
		}
		if _, dup := terms[unit]; dup {
			return 0, nil, false
		}
		terms[unit] = n
		s = s[j+1:]
	}
	return bound, terms, true
}

// formatAge writes terms in y, m, w, d order, after bound and boundSep.
func formatAge(bound byte, boundSep string, terms map[byte]int) string {
	var parts []string
	for _, unit := range []byte("ymwd") {
		if n, ok := terms[unit]; ok {
			parts = append(parts, strconv.Itoa(n)+string(unit))
		}
	}
	age := strings.Join(parts, " ")
	if bound != 0 {
		age = string(bound) + boundSep + age
	}
	return age
}

// upgradeAge translates a 5.x AGE payload into 7.0 age syntax, moving a
// keyword into PHRASE. unmapped reports a payload that does not parse.
func upgradeAge(value string) (age, phrase string, unmapped bool) {
	if v7, ok := v5AgeKeywords[strings.ToUpper(value)]; ok {
		return v7, value, false
	}
	bound, terms, ok := parseAge(value)
	if !ok {
		return "", "", true
	}
	return formatAge(bound, " ", terms), "", false
}

// downgradeAge translates a 7.0 AGE payload into 5.x syntax: no space after
// the bound (the form both readings of spec-interpretation policy SI-026
// accept), and weeks, which 5.x lacks, counted as days. unmapped reports a
// payload that does not parse.
func downgradeAge(value string) (age string, unmapped bool) {
	bound, terms, ok := parseAge(value)
	if !ok {
		return "", true
	}
	if w, ok := terms['w']; ok {
		terms['d'] += 7 * w
		delete(terms, 'w')
	}
	return formatAge(bound, "", terms), false
}
