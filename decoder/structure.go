package decoder

import (
	"fmt"

	"github.com/cacack/gedcom-go/v3/parser"
)

// structureDiagnostics reports what is wrong with a whole file's header and
// trailer lines: no "0 HEAD" line (CodeMissingHEAD), a second one
// (CodeDuplicateHEAD), no "0 TRLR" line (CodeMissingTRLR), and lines after
// the first "0 TRLR" (CodeContentAfterTRLR). Only a HEAD or TRLR with no XRef
// counts, as in buildHeader and buildRecords. lines is every line the decode
// kept, so empty input yields both missing diagnostics.
func structureDiagnostics(lines []*parser.Line) Diagnostics {
	var t structureTracker
	var ds Diagnostics
	for _, line := range lines {
		ds = append(ds, t.add(line)...)
	}
	return append(ds, t.finish()...)
}

// structureTracker is structureDiagnostics one line at a time, for a decode
// that does not hold the lines (DecodeStream). Feed it every line the decode
// kept, in order, with add, then call finish once.
type structureTracker struct {
	headLine      int
	hasHead       bool
	trlrLine      int
	hasTrlr       bool
	afterReported bool
	lastLine      int
	lines         int
}

// add returns the diagnostics line raises.
func (t *structureTracker) add(line *parser.Line) Diagnostics {
	var ds Diagnostics
	t.lines++
	t.lastLine = line.LineNumber
	if t.hasTrlr && !t.afterReported {
		ds = append(ds, NewDiagnostic(line.LineNumber, SeverityError, CodeContentAfterTRLR,
			fmt.Sprintf("line after TRLR (line %d), which ends the file", t.trlrLine),
			lineContext(line)))
		t.afterReported = true
	}
	if line.Level != 0 || line.XRef != "" {
		return ds
	}
	switch {
	case line.Tag == "HEAD" && !t.hasHead:
		t.headLine, t.hasHead = line.LineNumber, true
	case line.Tag == "HEAD":
		ds = append(ds, NewDiagnostic(line.LineNumber, SeverityError, CodeDuplicateHEAD,
			fmt.Sprintf("second HEAD: the header starts at line %d; this one's lines are read into the same header", t.headLine),
			lineContext(line)))
	case line.Tag == "TRLR" && !t.hasTrlr:
		t.trlrLine, t.hasTrlr = line.LineNumber, true
	}
	return ds
}

// finish returns the diagnostics for what the lines added lacked.
func (t *structureTracker) finish() Diagnostics {
	var ds Diagnostics
	if !t.hasHead {
		ds = append(ds, NewDiagnostic(0, SeverityError, CodeMissingHEAD,
			"no 0 HEAD line: the file has no header, so it declares no GEDCOM version", ""))
	}
	if !t.hasTrlr {
		msg := "no 0 TRLR line: the input holds no lines"
		if t.lines > 0 {
			msg = fmt.Sprintf("no 0 TRLR line: the file ends at line %d and may be truncated", t.lastLine)
		}
		ds = append(ds, NewDiagnostic(0, SeverityError, CodeMissingTRLR, msg, ""))
	}
	return ds
}
