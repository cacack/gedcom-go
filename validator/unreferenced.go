// unreferenced.go reports the records the rest of the file cannot reach: a
// source, repository, media object or shared note that no chain of pointers
// leads to from a root.
//
// "Orphaned" in this package already means a pointer to a record that does not
// exist (the ORPHANED_* codes). This check is the reverse, a record nothing
// leads to. It is a data-quality heuristic: every GEDCOM version allows such
// a record.

package validator

import (
	"fmt"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// isReportable reports whether records of type t are checked for being
// unreferenced. Every other record (HEAD, INDI, FAM, SUBM, SUBN, vendor and
// unknown records) is a root: it is never reported, and what it points at
// counts as reachable. SUBM is a root because an unreferenced SUBM is
// something exporters write, not something an edit leaves behind.
func isReportable(t gedcom.RecordType) bool {
	switch t {
	case gedcom.RecordTypeSource, gedcom.RecordTypeRepository, gedcom.RecordTypeMedia,
		gedcom.RecordTypeNote, gedcom.RecordTypeSharedNote:
		return true
	}
	return false
}

// refGraph is the pointer graph the unreferenced-record check walks. Only the
// pointers of reportable records are kept as edges; those of a root are kept
// as a set of reachable targets, so memory grows with the pointers of sources,
// repositories, media objects and notes, not with the whole file. It works one
// record at a time, so the StreamingValidator and the Validator share it.
type refGraph struct {
	// roots is the set of XRefs a root record points at.
	roots map[string]struct{}
	// nodes holds each reportable record by XRef; the first record to declare
	// an XRef wins, as Document.XRefMap does (DUPLICATE_XREF reports the rest).
	nodes map[string]*refNode
	// order lists the nodes' XRefs in the order the records came.
	order []string
}

// refNode is a reportable record and the XRefs it points at.
type refNode struct {
	recordType gedcom.RecordType
	line       int
	edges      []string
}

func newRefGraph() *refGraph {
	return &refGraph{roots: map[string]struct{}{}, nodes: map[string]*refNode{}}
}

// addHeader adds the pointers of the header's tags as roots.
func (g *refGraph) addHeader(scope *gedcom.Document, tags []*gedcom.Tag) {
	for _, target := range pointerTargets(scope, tags) {
		g.roots[target] = struct{}{}
	}
}

// add adds record. scope decides which values are pointers and which is the
// null pointer, as validateBrokenXRefs does. A reportable record with no XRef
// can never be pointed at and is left out.
func (g *refGraph) add(scope *gedcom.Document, record *gedcom.Record) {
	if !isReportable(record.Type) {
		for _, target := range recordPointerTargets(scope, record) {
			g.roots[target] = struct{}{}
		}
		return
	}
	if record.XRef == "" {
		return
	}
	edges := recordPointerTargets(scope, record)
	if node := g.nodes[record.XRef]; node != nil {
		// A repeated XRef keeps the first record's type and line, but its
		// pointers still count, so what only it cites is not reported.
		node.edges = append(node.edges, edges...)
		return
	}
	g.nodes[record.XRef] = &refNode{
		recordType: record.Type,
		line:       record.LineNumber,
		edges:      edges,
	}
	g.order = append(g.order, strings.Clone(record.XRef))
}

// recordPointerTargets returns the pointers of record: those in its raw Tags and
// those only its typed Entity holds, so a record built or edited in code is
// read as well as a decoded one.
func recordPointerTargets(scope *gedcom.Document, record *gedcom.Record) []string {
	targets := pointerTargets(scope, record.Tags)
	if record.Entity == nil {
		return targets
	}
	// Version551 accepts every shape a pointer can have; IsRecordPointer then
	// decides, as for raw tags, which are pointers and which is the null one.
	seen := make(map[string]struct{}, len(targets))
	for _, target := range targets {
		seen[target] = struct{}{}
	}
	gedcom.VisitForVersion(record, gedcom.Version551, func(value string) {
		xref := strings.TrimSpace(value)
		if _, dup := seen[xref]; dup || !scope.IsRecordPointer(xref) {
			return
		}
		seen[xref] = struct{}{}
		targets = append(targets, strings.Clone(xref))
	})
	return targets
}

// pointerTargets returns the pointers among tags, at any level: every value
// scope reads as a record pointer, skipping CONT and CONC lines.
func pointerTargets(scope *gedcom.Document, tags []*gedcom.Tag) []string {
	var targets []string
	for _, tag := range tags {
		if tag == nil || tag.Tag == "CONT" || tag.Tag == "CONC" {
			continue
		}
		xref := strings.TrimSpace(tag.Value)
		if scope.IsRecordPointer(xref) {
			// Cloned so a kept pointer does not hold its line's text.
			targets = append(targets, strings.Clone(xref))
		}
	}
	return targets
}

// unreferenced returns one issue for each reportable record no chain of
// pointers from a root leads to, in record order. It marks everything
// reachable from the roots in one walk, so a record pointed at only by an
// unreferenced record, or only by records in a cycle, is reported too.
func (g *refGraph) unreferenced() []Issue {
	reached := make(map[string]bool, len(g.nodes))
	var stack []string
	visit := func(xref string) {
		if g.nodes[xref] != nil && !reached[xref] {
			reached[xref] = true
			stack = append(stack, xref)
		}
	}
	for xref := range g.roots {
		visit(xref)
	}
	for len(stack) > 0 {
		xref := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, next := range g.nodes[xref].edges {
			visit(next)
		}
	}

	var issues []Issue
	for _, xref := range g.order {
		if reached[xref] {
			continue
		}
		node := g.nodes[xref]
		issues = append(issues, NewIssue(SeverityInfo, CodeUnreferencedRecord,
			fmt.Sprintf("%s record %s is not reachable from the rest of the file", node.recordType, xref), xref).
			WithLineNumber(node.line).
			WithDetail("record_type", string(node.recordType)))
	}
	return issues
}

// validateUnreferencedRecords reports the records of doc that nothing in the
// rest of the file leads to (CodeUnreferencedRecord). Pointers are read from
// the raw tags and the typed fields.
func validateUnreferencedRecords(doc *gedcom.Document) []Issue {
	g := newRefGraph()
	if doc.Header != nil {
		g.addHeader(doc, doc.Header.Tags)
	}
	for _, record := range doc.Records {
		if record != nil {
			g.add(doc, record)
		}
	}
	return g.unreferenced()
}
