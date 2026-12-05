package converter

import (
	"slices"
	"strconv"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/alignedtags"
)

// nameVariationTags are the GEDCOM 5.5.1 phonetic and romanized variations
// (under NAME and PLAC) that neither 5.5 nor 7.0 defines, in the order they
// are reported. 7.0 replaced both with TRAN, which names a language (LANG)
// rather than the scheme FONE/ROMN record in TYPE.
var nameVariationTags = []string{"FONE", "ROMN"}

// nameVariationLanguages maps each FONE/ROMN TYPE that 5.5.1 defines, by its
// lowercase value, to the BCP 47 tag of the language and script it writes the
// name in, the LANG of the 7.0 TRAN that carries the variation (issue #1042).
// pinyin and wadegiles keep the scheme as a registered BCP 47 variant; kana
// (hiragana or katakana) is the Hrkt script. A user-defined TYPE names no
// language and is not mapped.
var nameVariationLanguages = map[string]string{
	"hangul":    "ko-Hang",
	"kana":      "ja-Hrkt",
	"pinyin":    "zh-Latn-pinyin",
	"romaji":    "ja-Latn",
	"wadegiles": "zh-Latn-wadegile",
}

// nameVariationLanguage returns the TRAN LANG for a FONE/ROMN TYPE, and false
// when it names no language.
func nameVariationLanguage(typ string) (string, bool) {
	lang, ok := nameVariationLanguages[strings.ToLower(strings.TrimSpace(typ))]
	return lang, ok
}

// nameVariation is one FONE or ROMN a conversion took out of a record: mapped
// to a TRAN with lang as its LANG, or dropped when lang is empty. Records
// rather than XRefs are kept, so a report made after XRef normalization names
// them by their new XRefs.
type nameVariation struct {
	record *gedcom.Record
	tag    string         // FONE or ROMN
	at     []string       // the tags above it in the record (NAME, BIRT PLAC); nil from an entity
	typ    string         // its TYPE
	lang   string         // the LANG of the TRAN it became; empty when dropped
	lines  []*gedcom.Tag  // the lines removed when dropped; nil from an entity
	lost   []removedBlock // subordinate blocks a TRAN does not define, dropped with it
}

// nameVariations are the FONE and ROMN tags a conversion took out of a
// document, in record and file order.
type nameVariations []nameVariation

// dropNameVariations removes and reports every FONE and ROMN tag in one step,
// for a conversion to 5.5, which has no TRAN and no later XRef normalization.
func dropNameVariations(doc *gedcom.Document, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	takeNameVariations(doc, false /* toTRAN */).report(report, targetVersion)
}

// takeNameVariations takes every FONE and ROMN tag, at any level and together
// with its subordinate block, out of each record's Tags on a conversion to a
// version without them (5.5 or 7.0), and returns each one it took, for report.
//
// With toTRAN (a conversion to 7.0), a variation under an individual's NAME
// or under a PLAC whose TYPE maps to a language (nameVariationLanguages)
// becomes a TRAN in place: its TYPE becomes the LANG, and its name pieces and
// extensions are kept beneath it, while a subordinate 7.0's TRAN does not
// define (NOTE, SOUR) is dropped. Every other variation is removed, as on a
// conversion to 5.5 (issue #694): its scheme has no 7.0 form. dropV7OnlyTags
// drops TRAN going the other way, since nothing names the scheme a language
// was written in.
//
// The typed fields are converted the same way, so the two representations
// agree and the encoder writes the same for a record without Tags: an
// individual's PersonalName.Phonetic and Romanized are cleared, a mapped one
// appended to Transliterations, and PlaceDetail.Phonetic and Romanized on each
// event, attribute and LDS ordinance place of an individual or a family are
// cleared, a mapped one appended to Translations. Such a record is reported
// from its entity.
//
// A conversion runs it before any transform that reports changes to text or
// pointers, so none reports a change inside a removed block.
func takeNameVariations(doc *gedcom.Document, toTRAN bool) nameVariations {
	var found nameVariations
	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		var taken nameVariations
		if len(record.Tags) > 0 {
			record.Tags, taken = takeNameVariationTags(record, toTRAN)
			// The typed fields are converted for effect only: the Tags
			// result is what is reported, and SyncEntities later rebuilds
			// the entity from the Tags.
			takeNameVariationFields(record.Entity, toTRAN)
		} else {
			taken = takeNameVariationFields(record.Entity, toTRAN)
		}
		for i := range taken {
			taken[i].record = record
		}
		found = append(found, taken...)
	}
	return found
}

// takeNameVariationTags returns record.Tags with each FONE and ROMN block
// mapped to a TRAN or removed, as takeNameVariations describes, and the
// variations it took. record.Tags is returned itself when it has none.
func takeNameVariationTags(record *gedcom.Record, toTRAN bool) ([]*gedcom.Tag, nameVariations) {
	tags := record.Tags
	var found nameVariations
	var out []*gedcom.Tag
	parents := map[int]string{} // the last tag seen at each level
	for i := 0; i < len(tags); i++ {
		tag := tags[i]
		if tag == nil || !slices.Contains(nameVariationTags, tag.Tag) {
			if out != nil {
				out = append(out, tag)
			}
			if tag != nil {
				parents[tag.Level] = tag.Tag
			}
			continue
		}
		if out == nil {
			out = append(make([]*gedcom.Tag, 0, len(tags)), tags[:i]...)
		}
		end := blockEnd(tags, i)
		block := tags[i:end]
		v := nameVariation{tag: tag.Tag, typ: nameVariationType(block)}
		for level := 1; level < tag.Level; level++ {
			v.at = append(v.at, parents[level])
		}
		if tran, ok := tranStructure(record, parents[tag.Level-1], tag.Level); toTRAN && ok {
			if lang, ok := nameVariationLanguage(v.typ); ok {
				v.lang = lang
				var kept []*gedcom.Tag
				kept, v.lost = retagAsTRAN(block, tran, lang)
				out = append(out, kept...)
			}
		}
		if v.lang == "" {
			for _, t := range block[1:] {
				if t == nil {
					out = append(out, nil)
				}
			}
			v.lines = blockLines(block)
		}
		found = append(found, v)
		i = end - 1
	}
	if out == nil {
		return tags, nil
	}
	return out, found
}

// nameVariationType returns the value of the first TYPE directly beneath the
// FONE or ROMN that opens block.
func nameVariationType(block []*gedcom.Tag) string {
	for _, t := range block[1:] {
		if t != nil && t.Level == block[0].Level+1 && t.Tag == "TYPE" {
			return t.Value
		}
	}
	return ""
}

// tranStructure returns the 7.0 structure a TRAN would be at a variation's
// place (NAME-TRAN under a level-1 NAME of an individual, PLAC-TRAN under any
// PLAC), and false where 7.0 defines no TRAN.
func tranStructure(record *gedcom.Record, parent string, level int) (string, bool) {
	switch {
	case parent == "NAME" && level == 2 && record.Type == gedcom.RecordTypeIndividual:
		return "NAME-TRAN", true
	case parent == "PLAC":
		return "PLAC-TRAN", true
	}
	return "", false
}

// retagAsTRAN turns the FONE or ROMN that opens block into the 7.0 structure
// tran, in place: the tag becomes TRAN and its first TYPE becomes a LANG of
// lang. Each other subordinate block is kept when tran defines it (the name
// pieces under a NAME-TRAN), is an extension, or is a CONT or CONC
// continuation of the value; the rest are dropped, and returned.
func retagAsTRAN(block []*gedcom.Tag, tran, lang string) (kept []*gedcom.Tag, lost []removedBlock) {
	head := block[0]
	head.Tag = "TRAN"
	kept = []*gedcom.Tag{head}
	typed := false
	for k := 1; k < len(block); {
		child := block[k]
		if child == nil {
			kept = append(kept, nil)
			k++
			continue
		}
		end := k + blockEnd(block[k:], 0)
		_, defined := specStructures70[tran][child.Tag]
		switch {
		case !typed && child.Level == head.Level+1 && child.Tag == "TYPE":
			typed = true
			child.Tag, child.Value = "LANG", lang
			kept = append(kept, block[k:end]...)
		case defined && child.Tag != "LANG", isExtension(child.Tag), child.Tag == "CONT", child.Tag == "CONC":
			kept = append(kept, block[k:end]...)
		default:
			lost = append(lost, removedBlock{path: []string{child.Tag}, lines: blockLines(block[k:end])})
			for _, t := range block[k+1 : end] {
				if t == nil {
					kept = append(kept, nil)
				}
			}
		}
		k = end
	}
	return kept, lost
}

// report records each mapped variation as a Normalized note and one
// NAME_VARIATION_TO_TRAN transformation, and each removed one as data loss:
// a FONE tags / ROMN tags DataLoss item listing its records and a Dropped
// note per occurrence. A subordinate dropped from a mapped variation is a
// <tag>.<subordinate> structures DataLoss item, with a Dropped note each.
// Each record is named by its current XRef.
func (found nameVariations) report(report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	path := func(v *nameVariation, tags ...string) string {
		full := append(slices.Clone(v.at), v.tag)
		return BuildNestedPath(string(v.record.Type), v.record.XRef, append(full, tags...)...)
	}
	found.reportMapped(report, targetVersion, path)
	found.reportDropped(report, targetVersion, path)
}

// reportMapped reports the mapped variations and the subordinates dropped
// from them, for report.
func (found nameVariations) reportMapped(report *gedcom.ConversionReport, targetVersion gedcom.Version, path func(*nameVariation, ...string) string) {
	mapped := 0
	lost := map[string][]string{}
	var lostFeatures []string
	for i := range found {
		v := &found[i]
		if v.lang == "" {
			continue
		}
		mapped++
		report.AddNormalized(gedcom.ConversionNote{
			Path:     path(v),
			Original: v.tag + " (TYPE " + v.typ + ")",
			Result:   "TRAN (LANG " + v.lang + ")",
			Reason:   "GEDCOM 7.0 replaced FONE and ROMN with TRAN, which names the language of the variation",
		})
		for _, b := range v.lost {
			sub := b.tag()
			feature := v.tag + "." + sub
			if _, ok := lost[feature]; !ok {
				lostFeatures = append(lostFeatures, feature)
			}
			lost[feature] = appendXRef(lost[feature], v.record.XRef)
			report.AddDropped(gedcom.ConversionNote{
				Path:     path(v, sub),
				Original: sub,
				Reason:   "Structure not defined under TRAN in GEDCOM " + targetVersion.String(),
				Removed:  removedStructure(b.lines),
			})
		}
	}
	if mapped > 0 {
		report.AddTransformation(gedcom.Transformation{
			Type:        "NAME_VARIATION_TO_TRAN",
			Description: "Converted FONE and ROMN variations whose TYPE names a language to TRAN",
			Count:       mapped,
		})
	}
	for _, feature := range lostFeatures {
		report.AddDataLoss(gedcom.DataLossItem{
			Feature:         feature + " structures",
			Reason:          "Structure not defined under TRAN in GEDCOM " + targetVersion.String(),
			AffectedRecords: lost[feature],
		})
	}
}

// reportDropped reports the removed variations, for report.
func (found nameVariations) reportDropped(report *gedcom.ConversionReport, targetVersion gedcom.Version, path func(*nameVariation, ...string) string) {
	reason := "Tag not supported in GEDCOM " + targetVersion.String()
	for _, tag := range nameVariationTags {
		var xrefs []string
		for i := range found {
			v := &found[i]
			if v.tag != tag || v.lang != "" {
				continue
			}
			xrefs = appendXRef(xrefs, v.record.XRef)
			noteReason := reason
			if targetVersion == gedcom.Version70 {
				if _, ok := nameVariationLanguage(v.typ); ok {
					noteReason += ", which has no TRAN there"
				} else {
					noteReason += ", and its TYPE " + strconv.Quote(v.typ) + " names no language for TRAN"
				}
			}
			report.AddDropped(gedcom.ConversionNote{
				Path:     path(v),
				Original: tag,
				Reason:   noteReason,
				Removed:  removedStructure(v.lines),
			})
		}
		if len(xrefs) > 0 {
			report.AddDataLoss(gedcom.DataLossItem{
				Feature:         tag + " tags",
				Reason:          reason,
				AffectedRecords: xrefs,
			})
		}
	}
}

// appendXRef appends xref to xrefs unless it is already the last one. found
// is in record order, so a record's variations are adjacent and this lists
// each record once without a linear scan.
func appendXRef(xrefs []string, xref string) []string {
	if n := len(xrefs); n > 0 && xrefs[n-1] == xref {
		return xrefs
	}
	return append(xrefs, xref)
}

// takeNameVariationFields clears Phonetic and Romanized on every name of an
// individual entity and on every place of an individual or family entity, and
// returns the variations they held, FONE before ROMN for each name or place.
// With toTRAN, a name variation whose TYPE maps to a language is appended to
// the name's Transliterations, and a place variation to the place's
// Translations, with that language.
func takeNameVariationFields(entity any, toTRAN bool) nameVariations {
	var found nameVariations
	// classify records a variation in found and returns the language it maps
	// to, and whether it maps to one.
	classify := func(tag, typ string) (string, bool) {
		v := nameVariation{tag: tag, typ: typ}
		if toTRAN {
			v.lang, _ = nameVariationLanguage(typ)
		}
		found = append(found, v)
		return v.lang, v.lang != ""
	}
	if indi, ok := entity.(*gedcom.Individual); ok && indi != nil {
		for _, name := range indi.Names {
			if name != nil {
				takeNameFields(name, classify)
			}
		}
	}
	for _, place := range entityPlaces(entity) {
		takePlaceFields(place, classify)
	}
	return found
}

// takeNameFields clears name's Phonetic and Romanized, with their extension
// subtags, passing each variation to classify and appending it to
// Transliterations, its extension subtags to TransliterationTags, when
// classify gives it a language.
func takeNameFields(name *gedcom.PersonalName, classify func(tag, typ string) (string, bool)) {
	for _, tag := range nameVariationTags {
		variations, extensions := name.Phonetic, name.PhoneticTags
		if tag == "ROMN" {
			variations, extensions = name.Romanized, name.RomanizedTags
		}
		for k, nv := range variations {
			if nv == nil {
				continue
			}
			if lang, ok := classify(tag, nv.Type); ok {
				name.Transliterations = append(name.Transliterations, &gedcom.Transliteration{
					Value: nv.Value, Language: lang,
					Given: nv.Given, Surname: nv.Surname, Prefix: nv.Prefix, Suffix: nv.Suffix,
					Nickname: nv.Nickname, SurnamePrefix: nv.SurnamePrefix,
				})
				name.TransliterationTags = alignedtags.Append(name.TransliterationTags, len(name.Transliterations),
					alignedtags.At(extensions, k))
			}
		}
	}
	name.Phonetic, name.Romanized = nil, nil
	name.PhoneticTags, name.RomanizedTags = nil, nil
}

// takePlaceFields clears place's Phonetic and Romanized, with their extension
// subtags, passing each variation to classify and appending it to
// Translations, its extension subtags to TranslationTags, when classify gives
// it a language.
func takePlaceFields(place *gedcom.PlaceDetail, classify func(tag, typ string) (string, bool)) {
	for _, tag := range nameVariationTags {
		variations, extensions := place.Phonetic, place.PhoneticTags
		if tag == "ROMN" {
			variations, extensions = place.Romanized, place.RomanizedTags
		}
		for k, pv := range variations {
			if pv == nil {
				continue
			}
			if lang, ok := classify(tag, pv.Type); ok {
				place.Translations = append(place.Translations, &gedcom.PlaceTranslation{Value: pv.Value, Language: lang})
				place.TranslationTags = alignedtags.Append(place.TranslationTags, len(place.Translations),
					alignedtags.At(extensions, k))
			}
		}
	}
	place.Phonetic, place.Romanized = nil, nil
	place.PhoneticTags, place.RomanizedTags = nil, nil
}

// entityPlaces returns the non-nil places of an individual or family
// entity's events, attributes and LDS ordinances, the positions GEDCOM 5.5.1
// gives a PLACE_STRUCTURE. Any other entity has none.
func entityPlaces(entity any) []*gedcom.PlaceDetail {
	events, attributes, ordinances := entityFacts(entity)
	var places []*gedcom.PlaceDetail
	for _, ev := range events {
		if ev != nil && ev.PlaceDetail != nil {
			places = append(places, ev.PlaceDetail)
		}
	}
	for _, at := range attributes {
		if at != nil && at.PlaceDetail != nil {
			places = append(places, at.PlaceDetail)
		}
	}
	for _, o := range ordinances {
		if o != nil && o.PlaceDetail != nil {
			places = append(places, o.PlaceDetail)
		}
	}
	return places
}
