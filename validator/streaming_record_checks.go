// streaming_record_checks.go runs the checks of ValidateAll that need one
// record or the header alone, for a streamed file (#1151): the header and
// encoding checks on the HEAD record, and on every other record the
// nameless-individual, memberless-family, XRef-length, note-pointer,
// nil-element and control-character checks. None keeps state between records.

package validator

import (
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// headerChecks returns the findings of ValidateAll's header and encoding
// checks for head, the stream's first HEAD record. The version is
// StreamingOptions.Version, which stands for both the header's Version and
// its DeclaredVersion: a header that declares none gets no MISSING_SUBM and
// no 7.0 check, where ValidateAll may use the decoder's guess instead.
func (sv *StreamingValidator) headerChecks(head *gedcom.Record) []Issue {
	h := headerFromRecord(head, sv.opts.Version)
	doc := &gedcom.Document{Header: h}

	issues := (&HeaderValidator{}).ValidateHeader(doc)
	issues = append(issues, (&EncodingValidator{}).Validate(doc)...)
	issues = append(issues, sv.nilWalker().walkHeaderIssues(h)...)
	return issues
}

// recordChecks returns the findings of ValidateAll's single-record checks for
// record, the index-th record of the stream that is not its HEAD or TRLR
// (counting from 0). firstDecl reports that record is the first to declare
// its XRef.
func (sv *StreamingValidator) recordChecks(record *gedcom.Record, index int, firstDecl bool) []Issue {
	var issues []Issue

	if firstDecl && checkedVersion(sv.opts.Version) != gedcom.Version70 {
		// A record's line is the one its XRef is declared on.
		if issue := xrefTooLong(record.XRef, record.LineNumber, sv.opts.Version); issue != nil {
			issues = append(issues, *issue)
		}
	}
	if media, ok := record.GetMediaObject(); ok {
		issues = append(issues, (&NoteValidator{}).checkMediaNotePartition(sv.nullScope, media)...)
	}
	if checkedVersion(sv.opts.Version) == gedcom.Version70 {
		var found []Issue
		(&EncodingValidator{}).scanRecordForControlChars(record, &found)
		issues = append(issues, found...)
	}

	issues = append(issues, validateRecordStructure(&gedcom.Document{Records: []*gedcom.Record{record}})...)
	issues = append(issues, sv.nilWalker().walkRecordIssues(index, record, firstDecl)...)
	return issues
}

// nilWalker returns the validator's reflective walker, made on first use so
// its per-type plans are built once for the whole stream.
func (sv *StreamingValidator) nilWalker() *nilWalker {
	if sv.nilWalk == nil {
		sv.nilWalk = &nilWalker{}
	}
	sv.nilWalk.issues = nil
	return sv.nilWalk
}

// walkHeaderIssues walks h and returns what it found.
func (w *nilWalker) walkHeaderIssues(h *gedcom.Header) []Issue {
	w.walkHeader(h)
	return w.issues
}

// walkRecordIssues walks record and returns what it found. The path names a
// record by its XRef when it is the first to declare it, and by its index
// otherwise; unlike ValidateAll, the stream cannot know a later record will
// share the XRef.
func (w *nilWalker) walkRecordIssues(index int, record *gedcom.Record, uniqueXRef bool) []Issue {
	w.walkRecord(index, record, uniqueXRef)
	return w.issues
}

// headerFromRecord builds the header fields the checks read from the HEAD
// record's tags, as the decoder fills them: level-1 CHAR, LANG, SUBM, SOUR
// and COPR, and the _TREE under SOUR. SOUR and COPR have their CONT and CONC lines
// folded in. version is both Version and DeclaredVersion.
func headerFromRecord(head *gedcom.Record, version gedcom.Version) *gedcom.Header {
	h := &gedcom.Header{
		Version:         checkedVersion(version),
		DeclaredVersion: version,
		LineNumber:      head.LineNumber,
		Tags:            head.Tags,
	}
	inSour := false
	for i, tag := range head.Tags {
		if tag == nil {
			continue
		}
		if tag.Level == 1 {
			inSour = tag.Tag == "SOUR"
			switch tag.Tag {
			case "CHAR":
				h.Encoding = gedcom.Encoding(strings.TrimSpace(tag.Value))
			case "LANG":
				h.Language = tag.Value
			case "SUBM":
				h.Submitter = tag.Value
			case "SOUR":
				h.SourceSystem = foldedText(head.Tags, i)
			case "COPR":
				h.Copyright = foldedText(head.Tags, i)
			}
		} else if inSour && tag.Level == 2 && tag.Tag == "_TREE" {
			h.AncestryTreeID = tag.Value
		}
	}
	return h
}

// foldedText returns the value of tags[i] with the CONT and CONC lines that
// directly follow it joined on. It builds the text in one buffer: a HEAD
// record of untrusted input can carry any number of continuation lines.
func foldedText(tags []*gedcom.Tag, i int) string {
	var b strings.Builder
	b.WriteString(tags[i].Value)
	for _, next := range tags[i+1:] {
		if next == nil || next.Level != tags[i].Level+1 {
			break
		}
		switch next.Tag {
		case "CONT":
			b.WriteByte('\n')
			b.WriteString(next.Value)
		case "CONC":
			b.WriteString(next.Value)
		default:
			return b.String()
		}
	}
	return b.String()
}

// checkedVersion returns the version the checks are held to. A declared 7
// minor such as "7.1" is read by GEDCOM 7.0's rules, as the decoder sets
// Header.Version for it, while StreamingOptions.Version is the declared one.
func checkedVersion(v gedcom.Version) gedcom.Version {
	if strings.HasPrefix(string(v), "7.") {
		return gedcom.Version70
	}
	return v
}
