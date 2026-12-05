package converter

import (
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/mediatype"
)

// ianaToLegacy maps IANA media types to legacy GEDCOM 5.5/5.5.1 media types.
var ianaToLegacy = map[string]string{
	"image/jpeg":      "JPG",
	"image/png":       "PNG",
	"image/gif":       "GIF",
	"image/tiff":      "TIFF",
	"image/bmp":       "BMP",
	"audio/mpeg":      "MP3",
	"audio/wav":       "WAV",
	"video/mp4":       "MP4",
	"video/mpeg":      "MPEG",
	"video/x-msvideo": "AVI",
	"application/pdf": "PDF",
	"text/plain":      "TXT",
}

// ianaToLegacy55 overrides ianaToLegacy for GEDCOM 5.5, whose
// MULTIMEDIA_FORMAT spells JPEG in full where 5.5.1 has jpg.
var ianaToLegacy55 = map[string]string{
	"image/jpeg": "JPEG",
}

// legacy55To551 maps the GEDCOM 5.5 MULTIMEDIA_FORMAT spellings 5.5.1 changed
// to its own (testdata/spec/gedcom-5.5*/primitives.tsv).
var legacy55To551 = map[string]string{"jpeg": "jpg", "tiff": "tif"}

// transformMediaTypes updates media type formats in OBJE records based on target version.
// GEDCOM 5.5/5.5.1 uses short formats (JPG, PNG), while GEDCOM 7.0 uses IANA media types.
//
// A record's Tags are rewritten (FILE.FORM and FILE.TRAN.FORM), since they are
// what the encoder writes and what the record's entity is re-derived from
// (#777); a record with no Tags has its MediaObject entity rewritten instead.
// FILE.TRAN is 7.0-only and a downgrade drops it from Tags (dropV7OnlyTags),
// so its FORM is mapped there only on a conversion to 7.0. On a conversion to
// 5.x, the FORM of every inline multimedia link (OBJE.FORM, OBJE.FILE.FORM)
// is mapped too, so the links demoteMediaRecords makes from OBJE records are
// mapped where they end up.
// On a conversion to 5.5.1, a 5.5 spelling 5.5.1 changed (jpeg, tiff) is
// respelled (jpg, tif) as a Normalized note (#1091).
// Each other value actually changed is an Approximated note, and every
// change counts toward one MEDIA_TYPE_MAPPED transformation.
func transformMediaTypes(doc *gedcom.Document, targetVersion gedcom.Version, report *gedcom.ConversionReport) {
	m := &mediaTypeMapper{target: targetVersion, report: report}
	for _, record := range doc.Records {
		switch {
		case record == nil:
		case record.Type != gedcom.RecordTypeMedia:
			if targetVersion != gedcom.Version70 {
				m.mapInlineLinks(record)
			}
		case len(record.Tags) > 0:
			m.mapTags(record)
		default:
			m.mapEntity(record)
		}
	}

	if m.count > 0 {
		report.AddTransformation(gedcom.Transformation{
			Type:        "MEDIA_TYPE_MAPPED",
			Description: "Converted media type formats for target GEDCOM version",
			Count:       m.count,
			Details:     m.details,
		})
	}
}

// mediaTypeMapper carries one transformMediaTypes pass.
type mediaTypeMapper struct {
	target  gedcom.Version
	report  *gedcom.ConversionReport
	count   int
	details []string
}

// mapTags rewrites the FILE.FORM and FILE.TRAN.FORM values in record.Tags.
func (m *mediaTypeMapper) mapTags(record *gedcom.Record) {
	fileIdx, transIdx := -1, -1
	var path []string // tag names by level, starting at level 1
	for _, tag := range record.Tags {
		if tag == nil || tag.Level < 1 {
			continue
		}
		path = append(path[:min(tag.Level-1, len(path))], tag.Tag)
		switch strings.Join(path, ".") {
		case "FILE":
			fileIdx++
			transIdx = -1
		case "FILE.TRAN":
			transIdx++
		case "FILE.FORM":
			tag.Value = m.mapForm(tag.Value, mediaPath(record.XRef, formatFileIndex(fileIdx), "FORM"))
		case "FILE.TRAN.FORM":
			if m.target == gedcom.Version70 {
				tag.Value = m.mapForm(tag.Value, mediaPath(record.XRef, formatFileIndex(fileIdx), formatTransIndex(transIdx), "FORM"))
			}
		}
	}
}

// mapEntity rewrites the Form of each file and file translation in the
// record's MediaObject entity.
func (m *mediaTypeMapper) mapEntity(record *gedcom.Record) {
	media, ok := record.GetMediaObject()
	if !ok || media == nil {
		return
	}
	for fileIdx, file := range media.Files {
		if file == nil {
			continue
		}
		file.Form = m.mapForm(file.Form, mediaPath(record.XRef, formatFileIndex(fileIdx), "FORM"))
		for transIdx, trans := range file.Translations {
			if trans == nil {
				continue
			}
			trans.Form = m.mapForm(trans.Form, mediaPath(record.XRef, formatFileIndex(fileIdx), formatTransIndex(transIdx), "FORM"))
		}
	}
}

// mapInlineLinks rewrites the FORM of each inline multimedia link in
// record.Tags: OBJE.FORM (5.5) and OBJE.FILE.FORM (5.5.1), where the OBJE
// has no pointer value.
func (m *mediaTypeMapper) mapInlineLinks(record *gedcom.Record) {
	var open []*gedcom.Tag // the tag open at each level, starting at level 1
	var trail tagTrail     // for the report path, found without walking back
	for _, tag := range record.Tags {
		trail.add(tag)
		if tag == nil || tag.Level < 1 {
			continue
		}
		open = append(open[:min(tag.Level-1, len(open))], tag)
		n := len(open)
		if tag.Tag != "FORM" || n < 2 {
			continue
		}
		link := open[n-2]
		if link.Tag == "FILE" && n >= 3 {
			link = open[n-3]
		}
		if link.Tag == "OBJE" && strings.TrimSpace(link.Value) == "" {
			tag.Value = m.mapForm(tag.Value, BuildNestedPath(string(record.Type), record.XRef, trail.path(tag)...))
		}
	}
}

// mediaPath returns the report path of tags below the OBJE record xref.
func mediaPath(xref string, tags ...string) string {
	return BuildNestedPath("OBJE", xref, tags...)
}

// mapForm returns form in the target version's media type form, reporting
// the change at path when there is one.
func (m *mediaTypeMapper) mapForm(form, path string) string {
	if form == "" {
		return form
	}
	if spelled, ok := legacy55To551[strings.ToLower(form)]; ok && m.target == gedcom.Version551 {
		if form == strings.ToUpper(form) {
			spelled = strings.ToUpper(spelled)
		}
		m.count++
		m.details = append(m.details, form+" -> "+spelled)
		m.report.AddNormalized(gedcom.ConversionNote{
			Path:     path,
			Original: form,
			Result:   spelled,
			Reason:   "GEDCOM 5.5.1 spells this GEDCOM 5.5 format " + spelled,
		})
		return spelled
	}
	var mapped, reason string
	if m.target == gedcom.Version70 {
		mapped = toIANAMediaType(form)
		reason = "GEDCOM 7.0 uses IANA media types instead of legacy format identifiers"
	} else {
		mapped = toLegacyMediaType(form, m.target)
		reason = "GEDCOM 5.x uses legacy format identifiers instead of IANA media types"
	}
	if mapped == "" {
		// A legacy format with no IANA media type (5.5.1's pcx and ole, #1045)
		// or a media type with no legacy format (audio/mp3, #1044) is kept,
		// and is not a valid FORM in the target.
		m.report.AddPreserved(gedcom.ConversionNote{
			Path:     path,
			Original: form,
			Result:   form,
			Reason:   "No GEDCOM " + m.target.String() + " format for this FORM value; kept as written and not valid " + m.target.String(),
		})
		return form
	}
	if mapped == form {
		return form
	}
	m.count++
	m.details = append(m.details, form+" -> "+mapped)
	m.report.AddApproximated(gedcom.ConversionNote{
		Path:     path,
		Original: form,
		Result:   mapped,
		Reason:   reason,
	})
	return mapped
}

// formatFileIndex formats a file index for path display.
func formatFileIndex(idx int) string {
	return "FILE[" + itoa(idx) + "]"
}

// formatTransIndex formats a translation index for path display.
func formatTransIndex(idx int) string {
	return "TRAN[" + itoa(idx) + "]"
}

// itoa converts an int to a string without importing strconv.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var digits []byte
	for i > 0 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
		i /= 10
	}
	return string(digits)
}

// toIANAMediaType converts a legacy media type to IANA format.
// Returns the IANA media type if a mapping exists, or empty string if not found.
// If the input already contains a slash (indicating IANA format), it is returned as-is.
func toIANAMediaType(legacy string) string {
	if iana, ok := mediatype.IANA(legacy); ok {
		return iana
	}
	// Already in IANA format
	if strings.Contains(legacy, "/") {
		return legacy
	}
	return ""
}

// toLegacyMediaType converts an IANA media type to the legacy format of target.
// Returns the legacy media type if a mapping exists, or empty string if not found.
// If the input does not contain a slash (indicating legacy format), it is returned as-is.
func toLegacyMediaType(iana string, target gedcom.Version) string {
	lower := strings.ToLower(strings.TrimSpace(iana))
	if legacy, ok := ianaToLegacy55[lower]; ok && target == gedcom.Version55 {
		return legacy
	}
	if legacy, ok := ianaToLegacy[lower]; ok {
		return legacy
	}
	// Already in legacy format
	if !strings.Contains(iana, "/") {
		return iana
	}
	return ""
}
