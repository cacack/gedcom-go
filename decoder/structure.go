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
	var ds Diagnostics
	var head, trlr *parser.Line
	afterReported := false
	for _, line := range lines {
		if trlr != nil && !afterReported {
			ds = append(ds, NewDiagnostic(line.LineNumber, SeverityError, CodeContentAfterTRLR,
				fmt.Sprintf("line after TRLR (line %d), which ends the file", trlr.LineNumber),
				lineContext(line)))
			afterReported = true
		}
		if line.Level != 0 || line.XRef != "" {
			continue
		}
		switch {
		case line.Tag == "HEAD" && head == nil:
			head = line
		case line.Tag == "HEAD":
			ds = append(ds, NewDiagnostic(line.LineNumber, SeverityError, CodeDuplicateHEAD,
				fmt.Sprintf("second HEAD: the header starts at line %d; this one's lines are read into the same header", head.LineNumber),
				lineContext(line)))
		case line.Tag == "TRLR" && trlr == nil:
			trlr = line
		}
	}
	if head == nil {
		ds = append(ds, NewDiagnostic(0, SeverityError, CodeMissingHEAD,
			"no 0 HEAD line: the file has no header, so it declares no GEDCOM version", ""))
	}
	if trlr == nil {
		msg := "no 0 TRLR line: the input holds no lines"
		if len(lines) > 0 {
			msg = fmt.Sprintf("no 0 TRLR line: the file ends at line %d and may be truncated", lines[len(lines)-1].LineNumber)
		}
		ds = append(ds, NewDiagnostic(0, SeverityError, CodeMissingTRLR, msg, ""))
	}
	return ds
}
