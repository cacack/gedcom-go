package decoder

// spec_cases_test.go widens the specification harness past the coverage probe
// (issue #1079). The probe in spec_common_test.go places each structure once,
// at its shallowest context, with one invented payload, and hands the result to
// the decoder alone. The cases here are whole, valid documents generated from
// the same vendored tables along three axes:
//
//   - placement: every acyclic context path the specification allows for a
//     structure, up to specCaseMaxDepth lines deep;
//   - payload: every member of a structure's enumeration set, date, age, time,
//     coordinate and name variants (for 7.0 drawn from the ABNF oracle of
//     ADR 0013), a multi-line free-text value, and an extension (_X) child;
//   - path: spec_paths_test.go runs each document through decode -> encode ->
//     decode on the raw and the typed write paths, the validator, and the
//     converter to every other version.
//
// Nothing here is a fixture: the documents are rendered from testdata/spec on
// every run (ADR 0011's approach), so they cannot drift from the tables.

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/internal/payloadgrammar"
)

// specCaseMaxDepth bounds a placement path, in lines from level 0. What it
// trims is the tail of 5.5's re-entrant citations, notes and media links,
// which nest one another (a citation's note's citation's media link ...) and
// would double the sweep; TestSpecCasesReachEveryPair holds that every
// (superstructure, structure) pair is still reached within it.
const specCaseMaxDepth = 6

// SpecExtensionTag is the extension child the extension shape adds, with a
// fixed value.
const (
	SpecExtensionTag   = "_X"
	specExtensionValue = "extension"
)

// The payload shapes a case is generated with.
const (
	// SpecShapePlacement is a structure at one of its context paths, with the
	// payload the coverage probe gives it.
	SpecShapePlacement = "placement"
	// SpecShapeEnum is one member of the structure's enumeration set.
	SpecShapeEnum = "enum"
	// SpecShapeGrammar is a date, age, time, coordinate or name variant.
	SpecShapeGrammar = "grammar"
	// SpecShapeMultiline is a free-text value continued over CONT (and CONC in
	// 5.x) lines.
	SpecShapeMultiline = "multiline"
	// SpecShapeExtension is the structure carrying an extension (_X) child.
	SpecShapeExtension = "extension"
)

// SpecCase is one generated document.
type SpecCase struct {
	// Version is the GEDCOM version the document declares.
	Version string
	// Path is the dotted tag path of the structure under test, from level 0.
	Path string
	// Structure is the specification's identity for that structure.
	Structure string
	// Shape is one of the SpecShape constants.
	Shape string
	// Payload is the structure's payload; for the multiline shape, its first
	// line.
	Payload string
	// Folded is, for the multiline shape, the value the continuation lines
	// fold to; empty otherwise.
	Folded string
	// Doc is the document.
	Doc string
}

// Name identifies a case in a failure message.
func (c *SpecCase) Name() string {
	return fmt.Sprintf("%s %s [%s %q]", c.Version, c.Path, c.Shape, c.Payload)
}

// specCaseSource is what generating cases needs from one version's tables
// beyond the graph and form the coverage probe uses.
type specCaseSource struct {
	*specGraph
	*specForm

	// minimum is the least number of times a structure must appear under a
	// superstructure; a document that omits a required one is invalid.
	minimum func(superstructure, structure string) int

	// enum lists every member of a structure's enumeration set.
	enum func(structure string) []string

	// variants lists the date, age and other grammar variants of a
	// structure's payload.
	variants func(structure string) []string

	// continuations are the lines a free-text payload continues over, with
	// the text each carries; the folded value is the first line's payload
	// joined with them.
	continuations []specContinuation

	// skip reports a top-level structure that is not a record a document can
	// hold.
	skip func(structure string) bool
}

// specContinuation is one continuation line of a multi-line payload.
type specContinuation struct {
	tag  string
	text string
}

// specNode is one line of a generated document and its substructures.
type specNode struct {
	xref      string
	tag       string
	structure string
	payload   string
	kids      []*specNode
}

// specCasePaths returns every acyclic path from a top-level structure, up to
// specCaseMaxDepth lines, skipping the top-level structures skip names. A path visits a structure at most once, so
// re-entrant structures (a citation's note's citation) are bounded by their
// own recursion as well as by depth.
func (g *specGraph) specCasePaths(skip func(string) bool) [][]specStep {
	var paths [][]specStep
	var walk func(super string, path []specStep, seen map[string]bool)
	walk = func(super string, path []specStep, seen map[string]bool) {
		for _, child := range g.children[super] {
			if seen[child.structure] || (super == "" && skip(child.structure)) {
				continue
			}
			next := append(slices.Clip(path), specStep{tag: child.tag, structure: child.structure})
			paths = append(paths, next)
			if len(next) < specCaseMaxDepth {
				seen[child.structure] = true
				walk(child.structure, next, seen)
				delete(seen, child.structure)
			}
		}
	}
	walk("", nil, map[string]bool{})
	return paths
}

// specCases generates every case for one version.
func specCases(src *specCaseSource, version string) []SpecCase {
	var cases []SpecCase
	add := func(path []specStep, shape, payload, folded string, extra []*specNode) {
		cases = append(cases, SpecCase{
			Version:   version,
			Path:      specTagPath(path),
			Structure: path[len(path)-1].structure,
			Shape:     shape,
			Payload:   payload,
			Folded:    folded,
			Doc:       src.document(path, payload, extra),
		})
	}

	for _, path := range src.specCasePaths(src.skip) {
		last := path[len(path)-1].structure
		add(path, SpecShapePlacement, src.value(last), "", nil)
	}

	// The payload shapes are swept at each structure's shallowest path: the
	// placement axis already covers the other contexts.
	done := map[string]bool{}
	for _, pair := range src.pairs {
		if done[pair.structure] || (pair.superstructure == "" && src.skip(pair.structure)) {
			continue
		}
		done[pair.structure] = true
		path, ok := src.pathFor(pair)
		if !ok {
			continue
		}
		base := src.value(pair.structure)
		for _, member := range src.enum(pair.structure) {
			if member != base {
				add(path, SpecShapeEnum, member, "", nil)
			}
		}
		for _, variant := range src.variants(pair.structure) {
			add(path, SpecShapeGrammar, variant, "", nil)
		}
		// A continuation line is itself the second line of a value; it is
		// not continued again.
		if specFreeText(base) && pair.tag != "CONT" && pair.tag != "CONC" {
			var extra []*specNode
			folded := base
			for _, c := range src.continuations {
				extra = append(extra, &specNode{tag: c.tag, payload: c.text})
				if c.tag == "CONT" {
					folded += "\n"
				}
				folded += c.text
			}
			add(path, SpecShapeMultiline, base, folded, extra)
		}
		if len(src.children[pair.structure]) > 0 {
			add(path, SpecShapeExtension, base, "",
				[]*specNode{{tag: SpecExtensionTag, payload: specExtensionValue}})
		}
	}
	return cases
}

// specFreeText reports whether a payload is the unique free-text literal both
// versions' payloadFor give a text structure.
func specFreeText(payload string) bool {
	return strings.HasPrefix(payload, "text-")
}

// specTagPath renders a path as dotted tags.
func specTagPath(path []specStep) string {
	tags := make([]string, len(path))
	for i, step := range path {
		tags[i] = step.tag
	}
	return strings.Join(tags, ".")
}

// document renders a whole, valid document holding path: the header, the
// path's record (or the path inside the header), every substructure the
// specification requires of each line, the records its pointers name, and the
// trailer. The structure under test carries payload, and extra lines first
// among its substructures.
func (s *specCaseSource) document(path []specStep, payload string, extra []*specNode) string {
	head := &specNode{tag: "HEAD", structure: s.head}
	var root *specNode
	parent := head
	switch path[0].structure {
	case s.head:
		// The path is inside the header.
	case s.trlr:
		// The trailer every document ends with is the structure under test.
		return s.document([]specStep{{tag: "HEAD", structure: s.head}}, "", nil)
	default:
		root = &specNode{xref: specProbeXref, tag: path[0].tag, structure: path[0].structure,
			payload: s.value(path[0].structure)}
		parent = root
	}
	for _, step := range path[1:] {
		node := &specNode{tag: step.tag, structure: step.structure, payload: s.value(step.structure)}
		parent.kids = append(parent.kids, node)
		parent = node
	}
	parent.payload = payload
	parent.kids = append(slices.Clone(extra), parent.kids...)

	s.fill(head, nil)
	records := []*specNode{head}
	if root != nil {
		s.fill(root, nil)
		records = append(records, root)
	}

	// Each pointer names a filler record, which may itself require a pointer:
	// add fillers until none is missing.
	added := map[string]bool{}
	for {
		needed := map[string]bool{}
		for _, record := range records {
			s.pointers(record, needed)
		}
		grew := false
		for _, filler := range s.fillers {
			if !needed[filler.target] || added[filler.target] {
				continue
			}
			added[filler.target] = true
			node := &specNode{xref: filler.xref, tag: filler.tag, structure: filler.structure,
				payload: s.value(filler.structure)}
			s.fill(node, nil)
			records = append(records, node)
			grew = true
		}
		if !grew {
			break
		}
	}

	var sb strings.Builder
	for _, record := range records {
		specWrite(&sb, record, 0)
	}
	sb.WriteString("0 TRLR\n")
	return sb.String()
}

// fill adds every required substructure node lacks, and recurses. A required
// structure is skipped when a line with its tag is already there: the
// specification's alternatives (a pointer and an inline form) share a tag and
// satisfy one requirement.
func (s *specCaseSource) fill(node *specNode, ancestors []string) {
	if node.structure == "" || slices.Contains(ancestors, node.structure) {
		return
	}
	ancestors = append(ancestors, node.structure)
	for _, child := range s.children[node.structure] {
		if s.minimum(node.structure, child.structure) < 1 ||
			slices.ContainsFunc(node.kids, func(k *specNode) bool { return k.tag == child.tag }) {
			continue
		}
		node.kids = append(node.kids, &specNode{tag: child.tag, structure: child.structure,
			payload: s.value(child.structure)})
	}
	for _, kid := range node.kids {
		s.fill(kid, ancestors)
	}
}

// pointers records the filler targets node's subtree points at.
func (s *specCaseSource) pointers(node *specNode, needed map[string]bool) {
	if target, ok := s.pointer(node.structure); ok && strings.HasPrefix(node.payload, "@") {
		needed[target] = true
	}
	for _, kid := range node.kids {
		s.pointers(kid, needed)
	}
}

// specWrite writes node and its subtree at level.
func specWrite(sb *strings.Builder, node *specNode, level int) {
	sb.WriteString(strconv.Itoa(level))
	if node.xref != "" {
		sb.WriteString(" " + node.xref)
	}
	sb.WriteString(" " + node.tag)
	if node.payload != "" {
		sb.WriteString(" " + node.payload)
	}
	sb.WriteString("\n")
	for _, kid := range node.kids {
		specWrite(sb, kid, level+1)
	}
}

// specMinimum reads the least count from a cardinality, written "{1:M}" in
// 7.0 and "1:M" in 5.x. A cardinality the tables do not state is optional.
func specMinimum(cardinality string) int {
	lo, _, _ := strings.Cut(strings.Trim(cardinality, "{}"), ":")
	n, err := strconv.Atoi(lo)
	if err != nil {
		return 0
	}
	return n
}

// specGrammarSample is how many oracle-accepted values a 7.0 grammar variant
// sweep takes per datatype.
const specGrammarSample = 12

// spec7GrammarTypes maps a 7.0 payload datatype to the oracle type that
// supplies its variants, and a filter for a subtype the oracle has no rule
// for (a date period is a DateValue of one form).
var spec7GrammarTypes = map[string]struct {
	oracle payloadgrammar.Type
	keep   func(string) bool
}{
	spec7TermPrefix + "type-Date":       {payloadgrammar.DateValue, nil},
	spec7TermPrefix + "type-Date#exact": {payloadgrammar.DateExact, nil},
	spec7TermPrefix + "type-Date#period": {payloadgrammar.DateValue, func(s string) bool {
		return strings.HasPrefix(s, "FROM ") || strings.HasPrefix(s, "TO ")
	}},
	spec7TermPrefix + "type-Time":      {payloadgrammar.Time, nil},
	spec7TermPrefix + "type-Age":       {payloadgrammar.Age, nil},
	spec7TermPrefix + "type-Latitude":  {payloadgrammar.Latitude, nil},
	spec7TermPrefix + "type-Longitude": {payloadgrammar.Longitude, nil},
	spec7TermPrefix + "type-Name":      {payloadgrammar.PersonalName, nil},
}

// spec7GrammarVariants samples the oracle's accepted inputs for each 7.0
// datatype it covers, evenly across the corpus, edge-case and generated
// values so each kind is represented. Values with an extension calendar,
// month or epoch are left out: the oracle accepts them as valid in some
// document, but these documents carry no SCHMA to make them valid in this one.
func spec7GrammarVariants(t *testing.T) map[string][]string {
	t.Helper()

	o := payloadgrammar.Load(t)
	variants := map[string][]string{}
	for datatype, g := range spec7GrammarTypes {
		var accepted []string
		for _, s := range payloadgrammar.Inputs(t, g.oracle) {
			if s == "" || strings.Contains(s, "_") || !o.Accepts(g.oracle, s) ||
				(g.keep != nil && !g.keep(s)) {
				continue
			}
			accepted = append(accepted, s)
		}
		variants[datatype] = specSample(accepted, specGrammarSample)
	}
	return variants
}

// specSample takes n values spread evenly across values, in order.
func specSample(values []string, n int) []string {
	if len(values) <= n {
		return values
	}
	sample := make([]string, 0, n)
	for i := range n {
		sample = append(sample, values[i*len(values)/n])
	}
	return sample
}

// caseSource is what generating 7.0 cases reads from the tables.
func (s *spec7Spec) caseSource(t *testing.T) *specCaseSource {
	t.Helper()

	variants := spec7GrammarVariants(t)
	return &specCaseSource{
		specGraph: s.specGraph,
		specForm:  s.specForm,
		minimum: func(super, structure string) int {
			return specMinimum(s.cardinalities[[2]string{super, structure}])
		},
		enum: func(structure string) []string { return s.enumAll[structure] },
		variants: func(structure string) []string {
			return variants[s.payloads[structure]]
		},
		continuations: []specContinuation{{tag: "CONT", text: "second line"}},
		// The specification lists CONT as a top-level structure so its URI has
		// a home; it is a continuation line, never a record.
		skip: func(structure string) bool { return structure == spec7TermPrefix+"CONT" },
	}
}

// spec55Variants are the 5.x date, age and time variants. Neither 5.5 nor
// 5.5.1 is published with an ABNF, so these are read from the printed
// primitive definitions: each date modifier, range and period form, each
// calendar escape the specification gives a calendar for, the dual year,
// B.C., the interpreted and phrase-only forms, and each age form.
var spec55Variants = map[string][]string{
	"<DATE_VALUE>": {
		"ABT 1900", "CAL 1900", "EST 1900", "BEF 1 JAN 1900", "AFT DEC 1900",
		"BET 1900 AND 1910", "FROM 1900 TO 1910", "FROM 1900", "TO 1910",
		"INT 1900 (about then)", "(sometime)", "1 JAN 1750/51", "44 B.C.",
		"@#DGREGORIAN@ 1 FEB 1900", "@#DJULIAN@ 1 JAN 1700",
		"@#DHEBREW@ 1 TSH 5000", "@#DFRENCH R@ 1 VEND 10",
	},
	"<DATE_EXACT>":           {"31 DEC 1999", "29 FEB 2000"},
	"<CHANGE_DATE>":          {"31 DEC 1999", "29 FEB 2000"},
	"<TRANSMISSION_DATE>":    {"31 DEC 1999", "29 FEB 2000"},
	"<PUBLICATION_DATE>":     {"31 DEC 1999", "29 FEB 2000"},
	"<ENTRY_RECORDING_DATE>": {"ABT 1900", "BET 1900 AND 1910", "@#DJULIAN@ 1 JAN 1700", "(sometime)"},
	"<DATE_PERIOD>":          {"FROM 1900", "TO 1910", "FROM 1900 TO 1910", "FROM @#DJULIAN@ 1700 TO 1710"},
	"<DATE_LDS_ORD>": {
		"ABT 1900", "BET 1900 AND 1910", "@#DJULIAN@ 1 JAN 1700", "INT 1900 (about then)",
	},
	"<AGE_AT_EVENT>": {"CHILD", "INFANT", "STILLBORN", "< 10y", "> 1y", "1y 2m 3d", "3m", "2d"},
	"<TIME_VALUE>":   {"0:00", "23:59:59", "12:30:15.25"},
}

// caseSource is what generating one 5.x version's cases reads from the tables.
func (s *spec55Spec) caseSource() *specCaseSource {
	return &specCaseSource{
		specGraph: s.specGraph,
		specForm:  s.specForm,
		minimum: func(super, structure string) int {
			return specMinimum(s.cardinalities[[2]string{super, structure}])
		},
		enum: func(structure string) []string {
			return s.enumAll[spec55Declared(s.payloads[structure])]
		},
		variants: func(structure string) []string {
			return spec55Variants[spec55Declared(s.payloads[structure])]
		},
		continuations: []specContinuation{{tag: "CONC", text: "-joined"}, {tag: "CONT", text: "second line"}},
		skip:          func(string) bool { return false },
	}
}

// specCaseVersion is one version's case source with its cases.
type specCaseVersion struct {
	version string
	src     *specCaseSource
	cases   []SpecCase
}

// specCaseVersions generates every version's cases.
func specCaseVersions(t *testing.T) []specCaseVersion {
	t.Helper()

	src := loadSpec7(t).caseSource(t)
	versions := []specCaseVersion{{version: "7.0", src: src, cases: specCases(src, "7.0")}}
	for _, edition := range spec55Editions {
		src := loadSpec55(t, edition).caseSource()
		versions = append(versions, specCaseVersion{
			version: edition.version, src: src, cases: specCases(src, edition.version),
		})
	}
	return versions
}

// TestSpecCasesReachEveryPair checks the placement axis reaches every
// (superstructure, structure) pair the tables define, so the depth bound trims
// only repeated contexts, never a structure's only one.
func TestSpecCasesReachEveryPair(t *testing.T) {
	for _, v := range specCaseVersions(t) {
		reached := map[[2]string]bool{}
		for _, path := range v.src.specCasePaths(v.src.skip) {
			super := ""
			if len(path) > 1 {
				super = path[len(path)-2].structure
			}
			reached[[2]string{super, path[len(path)-1].structure}] = true
		}
		for _, pair := range v.src.pairs {
			if pair.superstructure == "" && v.src.skip(pair.structure) {
				continue
			}
			if !reached[[2]string{pair.superstructure, pair.structure}] {
				t.Errorf("%s: no placement case reaches %s under %q", v.version, pair.structure, pair.superstructure)
			}
		}
	}
}

// TestSpecCasesSweepPayloads checks the payload axis: every enumeration
// member appears in a case, every date and age structure has grammar
// variants, and the multi-line and extension shapes are generated.
func TestSpecCasesSweepPayloads(t *testing.T) {
	for _, v := range specCaseVersions(t) {
		payloads := map[[2]string]bool{}
		shapes := map[string]map[string]int{}
		for _, c := range v.cases {
			payloads[[2]string{c.Structure, c.Payload}] = true
			if shapes[c.Structure] == nil {
				shapes[c.Structure] = map[string]int{}
			}
			shapes[c.Structure][c.Shape]++
		}
		dated := 0
		for _, pair := range v.src.pairs {
			for _, member := range v.src.enum(pair.structure) {
				if !payloads[[2]string{pair.structure, member}] {
					t.Errorf("%s: no case gives %s the enumeration value %q", v.version, pair.structure, member)
				}
			}
			if pair.tag == "DATE" || pair.tag == "AGE" {
				dated++
				if shapes[pair.structure][SpecShapeGrammar] == 0 {
					t.Errorf("%s: %s has no grammar variant", v.version, pair.structure)
				}
			}
		}
		count := func(shape string) int {
			n := 0
			for _, byShape := range shapes {
				n += byShape[shape]
			}
			return n
		}
		if dated == 0 || count(SpecShapeMultiline) == 0 || count(SpecShapeExtension) == 0 {
			t.Errorf("%s: %d DATE/AGE structures, %d multiline and %d extension cases; want some of each",
				v.version, dated, count(SpecShapeMultiline), count(SpecShapeExtension))
		}
	}
}
