package encoder

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// TestSpellingKeyMatchesDecoderAliases ties spellingKey to the decoder's read
// rules (#1059). spellingKey hard-codes which tag spellings the decoder reads
// into the same typed field; if the decoder learns another, SyncTags treats
// the two as different structures and leaves a stale line behind (#1016).
//
// The aliases are found by asking the decoder, not by listing them again.
// For every structure the vendored spec tables define, under each record
// type that holds it, in each version, a document holding it is decoded with
// no line beneath it and with each candidate tag beneath it. Two candidates
// that change the typed model the same way are read into the same field:
// spellingKey must give them one key. The candidates are every tag-shaped
// string literal of the decoder's own source, so a spelling the decoder
// learns is probed as soon as it is read.
func TestSpellingKeyMatchesDecoderAliases(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping decoder alias probe in -short mode")
	}
	candidates := decoderTagLiterals(t)
	for _, v := range []struct{ dir, vers string }{
		{"gedcom-5.5", "5.5"}, {"gedcom-5.5.1", "5.5.1"}, {"gedcom-7.0", "7.0"},
	} {
		t.Run(v.vers, func(t *testing.T) {
			t.Parallel()
			spec := loadSpecStructures(t, filepath.Join("..", "testdata", "spec", v.dir))
			for _, path := range spec.paths() {
				parent, parentLevel := path[len(path)-1].tag, len(path)-1
				for _, tags := range readAlike(t, v.vers, path, candidates) {
					for _, other := range tags[1:] {
						if a, b := spellingKey(parent, parentLevel, tags[0]), spellingKey(parent, parentLevel, other); a != b {
							t.Errorf("%s %s: the decoder reads %s and %s into the same field, but spellingKey(%q, %d) gives %q and %q",
								v.vers, specPathString(path), tags[0], other, parent, parentLevel, a, b)
						}
					}
				}
			}
		})
	}
}

// readAlike returns the groups of two or more candidates that the decoder
// reads alike beneath the structure at path: each changes the typed model,
// and all in a group change it the same way.
func readAlike(t *testing.T, vers string, path []specLine, candidates []string) [][]string {
	t.Helper()
	prints := probeFingerprints(t, vers, path, candidates)
	byPrint := make(map[string][]string)
	for i, tag := range candidates {
		if prints[i+1] != prints[0] {
			byPrint[prints[i+1]] = append(byPrint[prints[i+1]], tag)
		}
	}
	var groups [][]string
	for _, tags := range byPrint {
		if len(tags) > 1 {
			groups = append(groups, tags)
		}
	}
	return groups
}

// probeFingerprints returns the typed model, as JSON, of the structure at
// path with no line beneath it, then with a line of each candidate beneath
// it. A record path is decoded once, as one record per probe; a header path
// once per probe, as a document has one header.
func probeFingerprints(t *testing.T, vers string, path []specLine, candidates []string) []string {
	t.Helper()
	probes := append([]string{""}, candidates...)
	if path[0].tag != "HEAD" {
		var b strings.Builder
		writeProbeHeader(&b, vers, nil, "")
		for i, tag := range probes {
			writeProbeRecord(&b, fmt.Sprintf("@R%d@", i), path, tag)
		}
		doc := decodeProbe(t, b.String())
		prints := make([]string, len(probes))
		for i := range probes {
			record := doc.XRefMap[fmt.Sprintf("@R%d@", i)]
			if record == nil {
				t.Fatalf("%s %s: probe record %d did not decode", vers, specPathString(path), i)
			}
			prints[i] = typedFingerprint(t, record.Entity)
		}
		return prints
	}
	prints := make([]string, len(probes))
	for i, tag := range probes {
		var b strings.Builder
		writeProbeHeader(&b, vers, path, tag)
		header := *decodeProbe(t, b.String()).Header
		prints[i] = typedFingerprint(t, header)
	}
	return prints
}

// writeProbeHeader writes a header declaring vers, with path beneath it and
// a line of tag beneath that when path is a header path.
func writeProbeHeader(b *strings.Builder, vers string, path []specLine, tag string) {
	b.WriteString("0 HEAD\n1 GEDC\n2 VERS " + vers + "\n")
	if vers != "7.0" {
		b.WriteString("2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n")
	}
	if path != nil {
		writeProbeLines(b, path[1:], 1, tag)
	}
}

// writeProbeRecord writes a record xref of path's record type, with the rest
// of path beneath it and a line of tag beneath that unless tag is empty.
func writeProbeRecord(b *strings.Builder, xref string, path []specLine, tag string) {
	b.WriteString("0 " + xref + " " + path[0].tag)
	if path[0].value != "" {
		b.WriteString(" " + path[0].value)
	}
	b.WriteString("\n")
	writeProbeLines(b, path[1:], 1, tag)
}

func writeProbeLines(b *strings.Builder, lines []specLine, level int, tag string) {
	for i, line := range lines {
		fmt.Fprintf(b, "%d %s", level+i, line.tag)
		if line.value != "" {
			b.WriteString(" " + line.value)
		}
		b.WriteString("\n")
	}
	if tag != "" {
		fmt.Fprintf(b, "%d %s @P1@\n", level+len(lines), tag)
	}
}

func decodeProbe(t *testing.T, text string) *gedcom.Document {
	t.Helper()
	doc, err := decoder.Decode(strings.NewReader(text + "0 TRLR\n"))
	if err != nil {
		t.Fatalf("Decode probe: %v", err)
	}
	return doc
}

// typedFingerprint returns model as JSON without its own XRef and without
// the raw lines it keeps (Individual.Tags, Event.Tags,
// Family.ChildExtensions and the like), which name a tag as written: what is
// compared is the typed fields a line was read into, and a line kept only as
// raw lines was read into none.
func typedFingerprint(t *testing.T, model any) string {
	t.Helper()
	raw, err := json.Marshal(model)
	if err != nil {
		t.Fatal(err)
	}
	var typed any
	if err := json.Unmarshal(raw, &typed); err != nil {
		t.Fatal(err)
	}
	if m, ok := typed.(map[string]any); ok {
		delete(m, "XRef")
	}
	typed, _ = withoutRawTags(typed)
	out, err := json.Marshal(typed)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// withoutRawTags returns v, a decoded JSON value, with every "Tags" and
// "ChildExtensions" member removed, and reports whether any typed value is
// left in it. An object or list left with none is left out, so a line kept
// only as raw lines changes no fingerprint even where it creates the object
// that holds them, as an extension under a NOTE creates an InlineNoteDetail
// (#1105).
func withoutRawTags(v any) (any, bool) {
	switch v := v.(type) {
	case map[string]any:
		delete(v, "Tags")
		delete(v, "ChildExtensions")
		for k, member := range v {
			if kept, ok := withoutRawTags(member); ok {
				v[k] = kept
			} else {
				delete(v, k)
			}
		}
		return v, len(v) > 0
	case []any:
		left := false
		for i, member := range v {
			kept, ok := withoutRawTags(member)
			if ok {
				v[i], left = kept, true
			} else {
				v[i] = nil
			}
		}
		return v, left
	case nil:
		return nil, false
	}
	return v, true
}

// decoderTagLiterals returns every tag-shaped string literal ("NOTE",
// "_UID") in the decoder's non-test, hand-written source.
func decoderTagLiterals(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "decoder", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	literal := regexp.MustCompile(`"(_?[A-Z][A-Z0-9_]*)"`)
	seen := make(map[string]bool)
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || strings.HasSuffix(file, "_gen.go") {
			continue
		}
		src, err := os.ReadFile(file) // #nosec G304 -- a file of this repository
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range literal.FindAllStringSubmatch(string(src), -1) {
			seen[m[1]] = true
		}
	}
	tags := make([]string, 0, len(seen))
	for tag := range seen {
		tags = append(tags, tag)
	}
	slices.Sort(tags)
	if !slices.Contains(tags, "_UID") || !slices.Contains(tags, "RELA") {
		t.Fatalf("decoder literals %v lack _UID or RELA; the scan no longer reaches the decoder", tags)
	}
	return tags
}

// specLine is one line of a probe path: a structure's tag and the payload
// written for it.
type specLine struct {
	tag, value string
}

// specStructures is one version's substructure table.
type specStructures struct {
	records  []string            // the record structures (and HEAD)
	children map[string][]string // structure → its substructures
	tags     map[string]string   // structure → its tag
	pointer  map[string]bool     // structures whose payload is a pointer
	payload  map[string]bool     // structures with a payload
}

// loadSpecStructures reads substructures.tsv and payloads.tsv from dir.
func loadSpecStructures(t *testing.T, dir string) *specStructures {
	t.Helper()
	s := &specStructures{
		children: map[string][]string{},
		tags:     map[string]string{},
		pointer:  map[string]bool{},
		payload:  map[string]bool{},
	}
	for _, row := range readTSV(t, filepath.Join(dir, "substructures.tsv")) {
		super, tag, structure := row[0], row[1], row[2]
		s.tags[structure] = tag
		if super == "" {
			s.records = append(s.records, structure)
		} else {
			s.children[super] = append(s.children[super], structure)
		}
	}
	for _, row := range readTSV(t, filepath.Join(dir, "payloads.tsv")) {
		structure, payload := row[0], row[1]
		s.pointer[structure] = strings.HasPrefix(payload, "@<")
		s.payload[structure] = payload != "" && payload != "Y|<NULL>"
	}
	return s
}

// paths returns, for each record type and each structure with substructures
// that the record type holds, the shortest path to that structure from the
// record, each line with a payload of its kind. A structure that several
// record types hold (a 7.0 ASSO under FAM and INDI) is probed under each, as
// the decoder reads it for each apart.
func (s *specStructures) paths() [][]specLine {
	var out [][]specLine
	for _, record := range s.records {
		if tag := s.tags[record]; tag == "CONT" || tag == "TRLR" {
			continue
		}
		seen := map[string]bool{record: true}
		queue := [][]string{{record}}
		for len(queue) > 0 {
			ids := queue[0]
			queue = queue[1:]
			last := ids[len(ids)-1]
			if len(s.children[last]) == 0 {
				continue
			}
			out = append(out, s.lines(ids))
			for _, child := range s.children[last] {
				if !seen[child] {
					seen[child] = true
					queue = append(queue, append(slices.Clone(ids), child))
				}
			}
		}
	}
	return out
}

// lines returns the probe lines of the structures ids.
func (s *specStructures) lines(ids []string) []specLine {
	path := make([]specLine, len(ids))
	for i, id := range ids {
		path[i] = specLine{tag: s.tags[id]}
		switch {
		case s.pointer[id]:
			path[i].value = "@P2@"
		case s.payload[id]:
			path[i].value = "x"
		}
	}
	return path
}

func specPathString(path []specLine) string {
	tags := make([]string, len(path))
	for i, line := range path {
		tags[i] = line.tag
	}
	return strings.Join(tags, ".")
}

// readTSV returns the rows of a tab-separated file after its header row,
// each padded to three columns.
func readTSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path) // #nosec G304 -- a file of this repository
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows [][]string
	scanner := bufio.NewScanner(f)
	scanner.Scan()
	for scanner.Scan() {
		if row := strings.Split(scanner.Text(), "\t"); len(row) >= 2 {
			rows = append(rows, append(row, "", "")[:3])
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}
