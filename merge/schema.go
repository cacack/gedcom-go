package merge

import (
	"slices"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// mergeSchemas returns the union of s1's and s2's tag mappings, and a
// HeaderConflict named "Schema.<TAG>" for each tag the two map to different
// URIs, sorted by tag, with s1's URI as Doc1 (the one kept) and s2's as Doc2.
// s2 must not be nil.
func mergeSchemas(s1, s2 *gedcom.SchemaDefinition) (*gedcom.SchemaDefinition, []HeaderConflict) {
	union := cloneSchema(s1)
	if union == nil {
		union = &gedcom.SchemaDefinition{}
	}
	if union.TagMappings == nil && len(s2.TagMappings) > 0 {
		union.TagMappings = make(map[string]string, len(s2.TagMappings))
	}
	var conflicts []HeaderConflict
	for _, name := range sortedSchemaTags(s2) {
		uri2 := s2.TagMappings[name]
		uri1, ok := union.TagMappings[name]
		switch {
		case !ok:
			union.TagMappings[name] = uri2
		case uri1 != uri2:
			conflicts = append(conflicts, HeaderConflict{Field: "Schema." + name, Doc1: uri1, Doc2: uri2})
		}
	}
	return union, conflicts
}

// sortedSchemaTags returns s's mapped tag names, sorted.
func sortedSchemaTags(s *gedcom.SchemaDefinition) []string {
	names := make([]string, 0, len(s.TagMappings))
	for name := range s.TagMappings {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// declareSchemaTags adds to the raw SCHMA structure of out a TAG line for each
// mapping of schema that the structure does not declare, so the encoded header
// says what the combined Document.Schema says: the encoder writes a header
// from its Tags whenever it has any. Each line is doc2's own TAG line, with
// any lines beneath it, when h2's SCHMA declares the tag, and "2 TAG <tag>
// <uri>" otherwise, in tag order after the structure's last line. A header
// with no raw SCHMA is left alone: the encoder writes Schema itself for a
// header with no Tags.
func declareSchemaTags(out, h2 *gedcom.Header, schema *gedcom.SchemaDefinition) {
	if out == nil {
		return
	}
	start, end := schemaSubtree(out.Tags)
	if start < 0 {
		return
	}
	declared := schemaTagLines(out.Tags[start+1 : end])
	var doc2Lines map[string][]*gedcom.Tag
	if h2 != nil {
		if s2, e2 := schemaSubtree(h2.Tags); s2 >= 0 {
			doc2Lines = schemaTagLines(h2.Tags[s2+1 : e2])
		}
	}
	var added []*gedcom.Tag
	for _, name := range sortedSchemaTags(schema) {
		if _, ok := declared[name]; ok {
			continue
		}
		if lines, ok := doc2Lines[name]; ok {
			for _, t := range lines {
				added = append(added, t.Clone())
			}
			continue
		}
		added = append(added, &gedcom.Tag{Level: 2, Tag: "TAG", Value: name + " " + schema.TagMappings[name]})
	}
	if len(added) > 0 {
		out.Tags = slices.Insert(out.Tags, end, added...)
	}
}

// schemaSubtree returns the bounds of the last level-1 SCHMA structure in
// tags, the one gedcom.Document.Schema is read from: tags[start] is the SCHMA
// line and tags[start+1:end] the lines beneath it. start is -1 when there is
// none.
func schemaSubtree(tags []*gedcom.Tag) (start, end int) {
	start = -1
	for i, t := range tags {
		if t != nil && t.Level == 1 && t.Tag == "SCHMA" {
			start = i
		}
	}
	if start < 0 {
		return -1, -1
	}
	end = start + 1
	for end < len(tags) && (tags[end] == nil || tags[end].Level > 1) {
		end++
	}
	return start, end
}

// schemaTagLines groups the lines beneath a SCHMA structure by the tag name
// each level-2 TAG line maps: the TAG line and the lines beneath it. A TAG
// with no URI maps nothing and is left out; a later TAG for a name replaces
// an earlier one, as when the schema is read.
func schemaTagLines(sub []*gedcom.Tag) map[string][]*gedcom.Tag {
	groups := make(map[string][]*gedcom.Tag)
	current := ""
	for _, t := range sub {
		if t == nil {
			continue
		}
		if t.Level == 2 {
			current = ""
			if t.Tag != "TAG" {
				continue
			}
			if name, _, ok := strings.Cut(t.Value, " "); ok {
				current = strings.TrimSpace(name)
				groups[current] = []*gedcom.Tag{t}
			}
			continue
		}
		if current != "" {
			groups[current] = append(groups[current], t)
		}
	}
	return groups
}
