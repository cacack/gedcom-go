package converter

import "github.com/cacack/gedcom-go/v3/gedcom"

// removedBlock is one structure a conversion pass removed: its tag path from
// the record (or header) down to it, and the lines removed with it. lines is
// nil for a typed field cleared from a record with no raw Tags, which has no
// lines to give.
type removedBlock struct {
	path  []string
	lines []*gedcom.Tag
}

// tag returns the removed structure's own tag.
func (b removedBlock) tag() string { return b.path[len(b.path)-1] }

// droppedNote returns the Dropped note for b, removed from the record (or
// header, recordType "HEAD") recordType xref.
func (b removedBlock) droppedNote(recordType, xref, original, reason string) gedcom.ConversionNote {
	return gedcom.ConversionNote{
		Path:     BuildNestedPath(recordType, xref, b.path...),
		Original: original,
		Reason:   reason,
		Removed:  removedStructure(b.lines),
	}
}

// removedStructure returns the gedcom.RemovedStructure for lines, or nil when
// there are none to give.
func removedStructure(lines []*gedcom.Tag) *gedcom.RemovedStructure {
	if len(lines) == 0 {
		return nil
	}
	return &gedcom.RemovedStructure{Lines: lines}
}

// blockLines returns tags without its nil entries, which have no level to
// place them in a block: the lines of the block tags holds.
func blockLines(tags []*gedcom.Tag) []*gedcom.Tag {
	lines := make([]*gedcom.Tag, 0, len(tags))
	for _, t := range tags {
		if t != nil {
			lines = append(lines, t)
		}
	}
	return lines
}
