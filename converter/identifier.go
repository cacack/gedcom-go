package converter

import (
	"bytes"
	"net/url"
	"slices"
	"strings"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// The EXID.TYPE base URIs GEDCOM 7.0 registers for the 5.x identifiers it
// replaced (https://gedcom.io/migrate, "AFN, RFN, RIN").
const (
	exidTypeAFN = "https://gedcom.io/terms/v7/AFN"
	exidTypeRFN = "https://gedcom.io/terms/v7/RFN"
	exidTypeRIN = "https://gedcom.io/terms/v7/RIN"
)

// exidRecordTypes are the records whose AFN, RFN and RIN have an EXID to
// become: every 7.0 record that takes EXID, NOTE included, since it is an
// SNOTE by the time this runs or soon after. An extension record is not
// governed by either grammar and is left as it is.
var exidRecordTypes = map[gedcom.RecordType]bool{
	gedcom.RecordTypeIndividual: true,
	gedcom.RecordTypeFamily:     true,
	gedcom.RecordTypeSource:     true,
	gedcom.RecordTypeRepository: true,
	gedcom.RecordTypeMedia:      true,
	gedcom.RecordTypeSubmitter:  true,
	gedcom.RecordTypeNote:       true,
	gedcom.RecordTypeSharedNote: true,
}

// transformIdentifiersToEXID rewrites each record's level-1 AFN, RFN and RIN,
// which GEDCOM 7.0 removed, as the EXID the 7.0 migration guide gives for
// each, so the identifier survives the upgrade:
//
//	1 AFN 123456789     ->  1 EXID 123456789
//	                          2 TYPE https://gedcom.io/terms/v7/AFN
//	1 RIN 9876          ->  1 EXID 9876
//	                          2 TYPE https://gedcom.io/terms/v7/RIN#MySystem
//	1 RFN Resource:5431 ->  1 EXID 5431
//	                          2 TYPE https://gedcom.io/terms/v7/RFN#Resource
//
// A RIN is unique only within the system that assigned it, named by the
// fragment: the header's SOUR (system ID), or no fragment when the header
// names none. An RFN's fragment is the registered resource before its first
// colon; one with no colon keeps its whole value and takes the bare base URI.
// Each rewrite is a Normalized note, with one aggregate transformation.
func transformIdentifiersToEXID(doc *gedcom.Document, report *gedcom.ConversionReport) {
	system := ""
	if doc.Header != nil {
		system = headerSourceSystem(doc.Header)
	}
	count := 0
	for _, record := range doc.Records {
		if record == nil || !exidRecordTypes[record.Type] {
			continue
		}
		// The record's lines are copied to out, each TYPE added after its
		// EXID, so the pass stays linear in the record's size. out is made
		// at the first rewrite; a record with none keeps its Tags.
		var out []*gedcom.Tag
		for i, tag := range record.Tags {
			if out != nil {
				out = append(out, tag)
			}
			if tag == nil || tag.Level != 1 {
				continue
			}
			value, typ, ok := exidFor(tag.Tag, tag.Value, system)
			if !ok {
				continue
			}
			if out == nil {
				out = slices.Clone(record.Tags[:i+1])
			}
			name, original := tag.Tag, tag.Tag+" "+tag.Value
			tag.Tag, tag.Value = "EXID", value
			out = append(out, &gedcom.Tag{Level: 2, Tag: "TYPE", Value: typ})
			count++
			report.AddNormalized(gedcom.ConversionNote{
				Path:     BuildNestedPath(string(record.Type), record.XRef, name),
				Original: original,
				Result:   "EXID " + value + " (TYPE " + typ + ")",
				Reason:   "GEDCOM 7.0 replaced AFN, RFN and RIN with EXID",
			})
		}
		if out != nil {
			record.Tags = out
		}
	}
	if count > 0 {
		report.AddTransformation(gedcom.Transformation{
			Type:        "IDENTIFIER_TO_EXID",
			Description: "Converted AFN, RFN and RIN identifiers to EXID",
			Count:       count,
		})
	}
}

// exidFor returns the EXID value and TYPE for a 5.x identifier tag, and false
// for any other tag or an empty value.
func exidFor(tag, value, system string) (exid, typ string, ok bool) {
	if value == "" {
		return "", "", false
	}
	switch tag {
	case "AFN":
		return value, exidTypeAFN, true
	case "RIN":
		return value, withFragment(exidTypeRIN, system), true
	case "RFN":
		resource, id, found := strings.Cut(value, ":")
		if !found || resource == "" || id == "" {
			return value, exidTypeRFN, true
		}
		return id, withFragment(exidTypeRFN, resource), true
	}
	return "", "", false
}

// withFragment appends fragment to base as a URI fragment, escaped, or
// returns base when fragment is empty.
func withFragment(base, fragment string) string {
	fragment = strings.TrimSpace(fragment)
	if fragment == "" {
		return base
	}
	return base + "#" + (&url.URL{Fragment: fragment}).EscapedFragment()
}

// headerSourceSystem returns the header's SOUR value: its level-1 SOUR tag
// when the header has raw tags, its typed SourceSystem otherwise.
func headerSourceSystem(header *gedcom.Header) string {
	if len(header.Tags) == 0 {
		return header.SourceSystem
	}
	for _, tag := range header.Tags {
		if tag != nil && tag.Level == 1 && tag.Tag == "SOUR" {
			return tag.Value
		}
	}
	return ""
}

// transformEXIDToIdentifiers is the inverse of transformIdentifiersToEXID on a
// 7.0 -> 5.5/5.5.1 downgrade: a record's level-1 EXID whose TYPE is one the
// upgrade writes becomes the AFN, RFN or RIN it came from, so the identifier
// survives instead of being dropped by dropV7OnlyTags:
//
//	1 EXID 123456789                             ->  1 AFN 123456789
//	  2 TYPE https://gedcom.io/terms/v7/AFN
//	1 EXID 9876                                  ->  1 RIN 9876
//	  2 TYPE https://gedcom.io/terms/v7/RIN#MySystem
//	1 EXID 5431                                  ->  1 RFN Resource:5431
//	  2 TYPE https://gedcom.io/terms/v7/RFN#Resource
//
// A RIN's fragment must be the header's SOUR, or absent, since 5.x RIN names
// no system; one naming another system is left for the data-loss sweep, as is
// an EXID with any other TYPE, an empty value, or any subordinate besides its
// TYPE, and one on a record the target grammar gives no such tag (an AFN on
// a FAM, say). 5.x allows each tag once per record, so only the first EXID
// for a tag is mapped, and none when the record already has the tag; the rest
// are left for the data-loss sweep. It runs after reescapeRawText, so the RFN resource and
// identifier are joined in 5.x form, and before dropV7OnlyTags. Each rewrite
// is a Normalized note, with one aggregate transformation.
func transformEXIDToIdentifiers(doc *gedcom.Document, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	system := ""
	if doc.Header != nil {
		system = headerSourceSystem(doc.Header)
	}
	graph := specStructures551
	if targetVersion == gedcom.Version55 {
		graph = specStructures55
	}
	total := 0
	for _, record := range doc.Records {
		if record != nil && exidRecordTypes[record.Type] && hasLevel1Tag(record.Tags, "EXID") {
			total += rewriteIdentifierEXIDs(record, graph, system, report, targetVersion)
		}
	}
	if total > 0 {
		report.AddTransformation(gedcom.Transformation{
			Type:        "EXID_TO_IDENTIFIER",
			Description: "Converted EXID back to AFN, RFN and RIN for GEDCOM " + targetVersion.String(),
			Count:       total,
		})
	}
}

// materializeIdentifierRecords gives Tags to each record built in code (one
// with no Tags) whose typed ExternalIDs hold an identifier
// transformEXIDToIdentifiers maps for targetVersion, so the mapping, which
// reads Tags, applies to it (#1069): the 5.x typed model has no field for
// AFN, RFN or RIN, and a record is written from its Tags or from its entity,
// so only Tags can carry them. The Tags are the lines the encoder writes for
// the record in the source document, read back as Decode reads them, so the
// record converts as a decoded one does. A record the encoder or decoder
// cannot take is left as it is. It runs first on a 7.0 downgrade, so every
// later pass sees the record as Tags.
func materializeIdentifierRecords(doc *gedcom.Document, targetVersion gedcom.Version) {
	system := ""
	if doc.Header != nil {
		system = headerSourceSystem(doc.Header)
	}
	graph := specStructures551
	if targetVersion == gedcom.Version55 {
		graph = specStructures55
	}
	var sharedNotes map[string]*gedcom.Record
	for _, record := range doc.Records {
		if record == nil || len(record.Tags) > 0 || !exidRecordTypes[record.Type] ||
			!hasMappedIdentifier(record, graph, system) {
			continue
		}
		if sharedNotes == nil {
			sharedNotes = sharedNoteRecords(doc)
		}
		buf, err := encodeRecordAlone(doc.Header, record, sharedNotes)
		if err != nil {
			continue
		}
		decoded, _, err := decoder.DecodeRecords(buf, doc, nil)
		if err != nil || len(decoded) != 1 || decoded[0].XRef != record.XRef {
			continue
		}
		record.Tags, record.Entity, record.Value = decoded[0].Tags, decoded[0].Entity, decoded[0].Value
	}
}

// sharedNoteRecords returns doc's SNOTE records by XRef.
func sharedNoteRecords(doc *gedcom.Document) map[string]*gedcom.Record {
	notes := map[string]*gedcom.Record{}
	for _, record := range doc.Records {
		if record != nil && record.Type == gedcom.RecordTypeSharedNote && record.XRef != "" {
			notes[record.XRef] = record
		}
	}
	return notes
}

// encodeRecordAlone writes record as encoder.EncodeRecord writes it in a
// document with header and the SNOTE records sharedNotes holds, in time
// linear in the record (#1069). EncodeRecord scans every record of the
// document it is given for the SNOTE records a note pointer may name, so the
// record is written in a document of the header alone and, when a NOTE
// pointer there names one of sharedNotes, written again in one that holds
// just the SNOTE records it names, as EncodeRecord allows a record that is
// not one of the document's.
func encodeRecordAlone(header *gedcom.Header, record *gedcom.Record, sharedNotes map[string]*gedcom.Record) (*bytes.Buffer, error) {
	context := &gedcom.Document{Header: header}
	var buf bytes.Buffer
	if err := encoder.EncodeRecord(&buf, context, record, nil); err != nil {
		return nil, err
	}
	named := map[string]bool{}
	for _, line := range strings.Split(buf.String(), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 || fields[1] != "NOTE" || named[fields[2]] {
			continue
		}
		if note := sharedNotes[fields[2]]; note != nil {
			named[fields[2]] = true
			context.Records = append(context.Records, note)
		}
	}
	if len(context.Records) == 0 {
		return &buf, nil
	}
	buf.Reset()
	if err := encoder.EncodeRecord(&buf, context, record, nil); err != nil {
		return nil, err
	}
	return &buf, nil
}

// hasMappedIdentifier reports whether one of record's typed ExternalIDs is an
// identifier identifierFor maps to a tag graph defines on the record.
func hasMappedIdentifier(record *gedcom.Record, graph specGraph, system string) bool {
	exids := v7OnlyEntityFields(record.Entity).exids
	if exids == nil {
		return false
	}
	for _, exid := range *exids {
		if exid == nil {
			continue
		}
		block := []*gedcom.Tag{{Level: 1, Tag: "EXID", Value: exid.Value}, {Level: 2, Tag: "TYPE", Value: exid.Type}}
		if name, _, ok := identifierFor(block, system); ok && recordDefines(graph, record.Type, name) {
			return true
		}
	}
	return false
}

// rewriteIdentifierEXIDs rewrites each of record's level-1 EXIDs that
// identifierFor maps to a tag graph defines on the record as that tag,
// dropping its TYPE, and returns how many it rewrote. A tag the record already
// has at level 1, or that an earlier EXID became, is not written again.
func rewriteIdentifierEXIDs(record *gedcom.Record, graph specGraph, system string, report *gedcom.ConversionReport, targetVersion gedcom.Version) int {
	tags := record.Tags
	out := make([]*gedcom.Tag, 0, len(tags))
	count := 0
	taken := level1TagSet(tags)
	for i := 0; i < len(tags); i++ {
		tag := tags[i]
		if tag == nil || tag.Level != 1 || tag.Tag != "EXID" {
			out = append(out, tag)
			continue
		}
		j := i + 1
		for j < len(tags) && (tags[j] == nil || tags[j].Level > tag.Level) {
			j++
		}
		block := tags[i:j]
		i = j - 1
		name, value, ok := identifierFor(block, system)
		if !ok || taken[name] || !recordDefines(graph, record.Type, name) {
			out = append(out, block...)
			continue
		}
		report.AddNormalized(gedcom.ConversionNote{
			Path:     BuildNestedPath(string(record.Type), record.XRef, exidPathSegment(count)),
			Original: "EXID " + tag.Value + " (TYPE " + soleType(block).Value + ")",
			Result:   name + " " + value,
			Reason:   "GEDCOM " + targetVersion.String() + " has " + name + " for this EXID TYPE",
		})
		typ := soleType(block)
		tag.Tag, tag.Value = name, value
		taken[name] = true
		out = append(out, tag)
		// The TYPE goes; the extension structures beside it, which the
		// upgrade carried over from the 5.x tag, and any nil inside the
		// block stay.
		for _, sub := range block[1:] {
			if sub != typ {
				out = append(out, sub)
			}
		}
		count++
	}
	if count > 0 {
		record.Tags = out
	}
	return count
}

// identifierFor returns the 5.x tag and value for an EXID block (block[0] is
// the EXID, block[1:] its subordinates) whose sole standard subordinate is a
// TYPE that transformIdentifiersToEXID writes (see soleType), and false for
// any other block.
func identifierFor(block []*gedcom.Tag, system string) (tag, value string, ok bool) {
	typ := soleType(block)
	if typ == nil || block[0].Value == "" {
		return "", "", false
	}
	id := block[0].Value
	base, fragment, hasFragment := strings.Cut(typ.Value, "#")
	switch {
	case typ.Value == exidTypeAFN:
		return "AFN", id, true
	case base == exidTypeRIN && (!hasFragment || typ.Value == withFragment(exidTypeRIN, system)):
		return "RIN", id, true
	case base == exidTypeRFN && !hasFragment:
		return "RFN", id, true
	case base == exidTypeRFN:
		resource, err := url.PathUnescape(fragment)
		if err != nil || resource == "" || strings.Contains(resource, ":") ||
			typ.Value != withFragment(exidTypeRFN, resource) {
			return "", "", false
		}
		return "RFN", resource + ":" + id, true
	}
	return "", "", false
}

// recordDefines reports whether graph defines tag directly beneath a record
// of type recordType, an SNOTE record read as the NOTE record it becomes.
func recordDefines(graph specGraph, recordType gedcom.RecordType, tag string) bool {
	root := string(recordType)
	if recordType == gedcom.RecordTypeSharedNote {
		root = string(gedcom.RecordTypeNote)
	}
	for _, structure := range graph[""][root] {
		if _, ok := graph[structure][tag]; ok {
			return true
		}
	}
	return false
}

// soleType returns the TYPE of an EXID block when it is the block's only
// standard subordinate, directly beneath the EXID with none of its own, and
// nil otherwise. Extension structures beside it are allowed: the upgrade
// carries a 5.x RIN's own extensions ("2 _CTAG") onto its EXID, and they go
// back under the restored tag.
func soleType(block []*gedcom.Tag) *gedcom.Tag {
	var typ *gedcom.Tag
	inExtension := false
	for _, t := range block[1:] {
		if t == nil {
			continue
		}
		if t.Level == block[0].Level+1 {
			inExtension = strings.HasPrefix(t.Tag, "_")
			if inExtension {
				continue
			}
			if typ != nil || t.Tag != "TYPE" {
				return nil
			}
			typ = t
			continue
		}
		if !inExtension {
			return nil // beneath the TYPE, or a deeper line with no parent
		}
	}
	return typ
}

// level1TagSet returns the set of tag names at level 1 in tags.
func level1TagSet(tags []*gedcom.Tag) map[string]bool {
	set := map[string]bool{}
	for _, t := range tags {
		if t != nil && t.Level == 1 {
			set[t.Tag] = true
		}
	}
	return set
}
