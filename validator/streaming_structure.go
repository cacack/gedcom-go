// streaming_structure.go checks the header and trailer of a streamed file:
// the HEAD and TRLR records the streaming parsers yield, which a decoded
// Document keeps outside Records and the decoder checks instead (#1027).

package validator

import (
	"fmt"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// fileStructure is what a StreamingValidator has seen of the stream's HEAD
// and TRLR records. Only a HEAD or TRLR with no XRef counts, as in the
// decoder: `0 @X1@ HEAD` is an ordinary record.
type fileStructure struct {
	headLine      int
	sawHead       bool
	trlrLine      int
	sawTrlr       bool
	afterReported bool
}

// check registers record and returns CodeDuplicateHEAD for a second HEAD and
// CodeContentAfterTRLR, once, for the first line after the first TRLR: a
// later record, or a line subordinate to TRLR.
func (s *fileStructure) check(record *gedcom.Record) []Issue {
	var issues []Issue
	if s.sawTrlr && !s.afterReported {
		issues = append(issues, s.afterTRLR(record.LineNumber, record.XRef))
	}
	if !isFileStructure(record) {
		return issues
	}
	switch record.Type {
	case "HEAD":
		if s.sawHead {
			issues = append(issues, NewIssue(SeverityError, CodeDuplicateHEAD,
				fmt.Sprintf("second HEAD: the header starts at line %d", s.headLine), "").
				WithLineNumber(record.LineNumber))
		} else {
			s.sawHead, s.headLine = true, record.LineNumber
		}
	case "TRLR":
		if !s.sawTrlr {
			s.sawTrlr, s.trlrLine = true, record.LineNumber
			if len(record.Tags) > 0 {
				issues = append(issues, s.afterTRLR(record.Tags[0].LineNumber, ""))
			}
		}
	}
	return issues
}

// afterTRLR returns CodeContentAfterTRLR for line, in the record xref (empty
// for a line subordinate to TRLR), as the decoder's diagnostic locates it.
func (s *fileStructure) afterTRLR(line int, xref string) Issue {
	s.afterReported = true
	return NewIssue(SeverityError, CodeContentAfterTRLR,
		fmt.Sprintf("line after TRLR (line %d), which ends the file", s.trlrLine), xref).
		WithLineNumber(line)
}

// finish returns CodeMissingTRLR for a stream that had a HEAD and no TRLR,
// and CodeMissingHEAD for one that had a TRLR and no HEAD. A stream with
// neither is taken to be records alone, such as a Document's Records, and
// draws neither.
func (s *fileStructure) finish() []Issue {
	switch {
	case s.sawHead && !s.sawTrlr:
		return []Issue{NewIssue(SeverityError, CodeMissingTRLR,
			"no 0 TRLR record: the file may be truncated", "")}
	case s.sawTrlr && !s.sawHead:
		return []Issue{NewIssue(SeverityError, CodeMissingHEAD,
			"no 0 HEAD record: the file has no header, so it declares no GEDCOM version", "")}
	}
	return nil
}

// isFileStructure reports whether record is the file's HEAD or TRLR, which a
// decoded Document keeps outside Records: one with no XRef, as in the
// decoder.
func isFileStructure(record *gedcom.Record) bool {
	return record.XRef == "" && (record.Type == "HEAD" || record.Type == "TRLR")
}
