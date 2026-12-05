package converter

//go:generate go run ../internal/cmd/genforeign

import (
	"slices"
	"strings"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// specGraph is one version's structure graph (structures_gen.go): for each
// structure, its substructures by tag. The empty structure is the top level.
type specGraph map[string]map[string][]string

// structurePair is a tag under the structure it appears in.
type structurePair struct {
	super string
	tag   string
}

// structureTriple is a tag under the structure it appears in, under that
// structure's own parent.
type structureTriple struct {
	grand string
	super string
	tag   string
}

// foreignStructures describes one conversion direction for
// dropForeignStructures: the source version's structure graph and what of it
// the target version has no form for, all generated from the vendored
// specification files (issue #705).
type foreignStructures struct {
	source specGraph
	// foreign are the pairs the target lacks wherever they appear.
	foreign map[structurePair]bool
	// foreignIn are the pairs the target lacks only under some parents of
	// their superstructure, keyed with that parent.
	foreignIn map[structureTriple]bool
	// aliases names the source record type a record renamed by an earlier
	// pass started as (a 5.5.1 NOTE record is an SNOTE by then), so its
	// substructures are read in their source context.
	aliases map[gedcom.RecordType]string
	// retagged names the source structure a tag an earlier pass renamed was
	// (a 5.5 NOTE pointer is an SNOTE by then), so it and its substructures
	// are read as that structure rather than kept unread.
	retagged map[string]sourceStructure
	// mappedElsewhere are foreign tags another pass maps rather than drops;
	// the walk leaves them, and everything under them, for it.
	mappedElsewhere map[string]bool
	// exempt are foreign pairs left in place because the structure that
	// holds them is not converted yet, so dropping its parts alone would
	// lose data without making the output valid.
	exempt map[structurePair]bool
	// byForm are foreign pairs the generated tables cannot see: the target
	// defines the tag only under a form of the superstructure the source's
	// never takes, and the tables match structures by tag, not by payload.
	byForm map[structurePair]bool
	// formByPayload reads a tag with a pointer form and an inline one as the
	// form its payload takes (byPayload). Only a direction that needs it sets
	// it: elsewhere a child of the form not taken, such as a TEXT under a
	// pointer SOUR, is still read as that form's, and dropped if foreign.
	formByPayload bool
}

// sourceStructure is a source structure with the tag it is written with.
type sourceStructure struct {
	tag       string
	structure string
}

// foreign70To551 is the 7.0 -> 5.5.1 direction.
var foreign70To551 = &foreignStructures{
	source:    specStructures70,
	foreign:   foreignStructures70To551,
	foreignIn: foreignStructuresIn70To551,
	// downgradeSharedNotes has renamed every SNOTE record NOTE by then; a 7.0
	// source has no NOTE records of its own.
	aliases: map[gedcom.RecordType]string{gedcom.RecordTypeNote: "SNOTE"},
	// ASSO.ROLE and FORM.MEDI become RELA and TYPE (the enumeration
	// translation, #704).
	mappedElsewhere: map[string]bool{"ROLE": true, "MEDI": true},
	// A 7.0 multimedia link is always a pointer, and 5.5.1 gives TITL only to
	// the inline link (#1044).
	byForm: map[structurePair]bool{{"OBJE", "TITL"}: true},
}

// foreign551To70 is the 5.5.1 -> 7.0 direction.
var foreign551To70 = &foreignStructures{
	source:    specStructures551,
	foreign:   foreignStructures551To70,
	foreignIn: foreignStructuresIn551To70,
	aliases:   map[gedcom.RecordType]string{gedcom.RecordTypeSharedNote: "NOTE"},
	// ASSO.RELA and the record FILE.FORM.TYPE become ROLE and MEDI (the
	// enumeration translation, #704).
	mappedElsewhere: map[string]bool{"RELA": true, "TYPE": true},
}

// foreign70To55 is the 7.0 -> 5.5 direction (issue #794).
var foreign70To55 = &foreignStructures{
	source:    specStructures70,
	foreign:   foreignStructures70To55,
	foreignIn: foreignStructuresIn70To55,
	aliases:   map[gedcom.RecordType]string{gedcom.RecordTypeNote: "SNOTE"},
	// ASSO.ROLE becomes RELA (the enumeration translation, #704).
	mappedElsewhere: map[string]bool{"ROLE": true},
	// A 5.5 OBJE record has no FILE; demoteMediaRecords moves each record's
	// files into inline links after this pass, so they are kept for it.
	exempt: map[structurePair]bool{{"record-OBJE", "FILE"}: true},
}

// foreign55To70 is the 5.5 -> 7.0 direction (issue #794).
var foreign55To70 = &foreignStructures{
	source:    specStructures55,
	foreign:   foreignStructures55To70,
	foreignIn: foreignStructuresIn55To70,
	aliases:   map[gedcom.RecordType]string{gedcom.RecordTypeSharedNote: "NOTE"},
	// ASSO.RELA becomes ROLE (the enumeration translation, #704).
	mappedElsewhere: map[string]bool{"RELA": true},
	// As for 5.5.1 (#793).
	exempt: map[structurePair]bool{{"SOURCE_CITATION.SOUR#2", "TEXT"}: true},
	// upgradeNoteRecordsForV7 has renamed each NOTE pointer to a NOTE record
	// SNOTE by then.
	retagged: map[string]sourceStructure{"SNOTE": {tag: "NOTE", structure: "NOTE_STRUCTURE.NOTE"}},
	// A 7.0 SNOTE pointer has no substructures: 7.0 gives SOUR only to the
	// inline NOTE, where 5.5 gives it to the pointer too (#1091).
	byForm: map[structurePair]bool{{"NOTE_STRUCTURE.NOTE", "SOUR"}: true},
}

// foreign55To551 is the 5.5 -> 5.5.1 direction (#1091).
var foreign55To551 = &foreignStructures{
	source:    specStructures55,
	foreign:   foreignStructures55To551,
	foreignIn: foreignStructuresIn55To551,
}

// foreign551To55 is the 5.5.1 -> 5.5 direction, whose structures
// noteForeignStructures notes rather than drops (#1092).
var foreign551To55 = &foreignStructures{
	source:    specStructures551,
	foreign:   foreignStructures551To55,
	foreignIn: foreignStructuresIn551To55,
	// 5.5 gives QUAY and OBJE only to the pointer citation; 5.5.1 gives them
	// to the inline one too.
	byForm: map[structurePair]bool{
		{"SOURCE_CITATION.SOUR#2", "QUAY"}: true,
		{"SOURCE_CITATION.SOUR#2", "OBJE"}: true,
	},
	formByPayload: true,
}

// foreignDrop is one structure dropForeignStructures removed.
type foreignDrop struct {
	recordType string
	xref       string
	removedBlock
}

// dropForeignStructures removes, with its subordinate block, every structure
// in the header and records that the source version defines and the target
// version does not (dir.foreign), and reports each as data loss: one
// DataLoss item per parent.tag pair, naming the records, and a Dropped note
// per occurrence with its full path.
//
// It reads each tag in the context of the source structure it is: a record's
// level-1 tags under that record's structure, each deeper tag under the
// structures its parent can be. A tag the source does not define there (an
// extension, a nonconforming tag, or one an earlier pass has already
// rewritten into its target form) is kept, and so is everything under it,
// since the source grammar no longer says what it is. CONT and CONC are
// line continuations, never structures, and are always kept.
//
// It runs after every pass that maps a structure into its target form, so it
// removes only what is left: what has no target form at all. A record with no
// Tags is written from its entity and is not walked; the typed fields such
// a record can hold that the target lacks, and no earlier pass clears, are
// cleared instead (clearForeignEntityFields).
func dropForeignStructures(doc *gedcom.Document, dir *foreignStructures, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	var drops []foreignDrop
	if doc.Header != nil {
		var dropped []removedBlock
		doc.Header.Tags, dropped = dir.walk(doc.Header.Tags, "HEAD")
		for _, b := range dropped {
			drops = append(drops, foreignDrop{recordType: "HEAD", removedBlock: b})
		}
	}
	for _, record := range doc.Records {
		if record == nil {
			continue
		}
		root := string(record.Type)
		if alias, ok := dir.aliases[record.Type]; ok {
			root = alias
		}
		var dropped []removedBlock
		if len(record.Tags) == 0 {
			dropped = dir.clearForeignEntityFields(record, root)
		} else {
			record.Tags, dropped = dir.walk(record.Tags, root)
			if len(record.Tags) == 0 {
				// Every tag was dropped, so the record is now written from
				// its entity, which SyncEntities leaves alone: the fields
				// read from the dropped tags are cleared here, already
				// reported by walk.
				dir.clearForeignEntityFields(record, root)
			}
		}
		for _, b := range dropped {
			drops = append(drops, foreignDrop{recordType: string(record.Type), xref: record.XRef, removedBlock: b})
		}
	}
	reportForeignDrops(report, drops, targetVersion)
}

// walk returns tags without the foreign blocks under the top-level structure
// root, and each block it removed. tags is returned itself when nothing is
// removed.
func (dir *foreignStructures) walk(tags []*gedcom.Tag, root string) (kept []*gedcom.Tag, dropped []removedBlock) {
	type frame struct {
		level      int
		tag        string
		candidates []candidate // what this tag can be in the source; nil when unknown
	}
	top := dir.recordCandidates(root)
	if len(top) == 0 {
		return tags, nil
	}
	stack := []frame{{level: 0, candidates: top}}

	var out []*gedcom.Tag
	for i := 0; i < len(tags); i++ {
		tag := tags[i]
		if tag == nil {
			if out != nil {
				out = append(out, tag)
			}
			continue
		}
		for len(stack) > 1 && stack[len(stack)-1].level >= tag.Level {
			stack = stack[:len(stack)-1]
		}
		parent := stack[len(stack)-1]
		candidates, foreign := dir.classify(parent.candidates, tag.Tag)
		if !foreign {
			if dir.formByPayload {
				candidates = byPayload(candidates, tag.Value)
			}
			if out != nil {
				out = append(out, tag)
			}
			stack = append(stack, frame{level: tag.Level, tag: tag.Tag, candidates: candidates})
			continue
		}

		path := make([]string, 0, len(stack))
		for _, f := range stack[1:] {
			path = append(path, f.tag)
		}
		if out == nil {
			out = append(make([]*gedcom.Tag, 0, len(tags)), tags[:i]...)
		}
		var end int
		var lines []*gedcom.Tag
		end, out, lines = skipBlock(tags, i, out)
		dropped = append(dropped, removedBlock{path: append(path, tag.Tag), lines: lines})
		i = end - 1
	}
	if out == nil {
		return tags, dropped
	}
	return out, dropped
}

// recordCandidates returns what the top-level tag root can be in the source.
func (dir *foreignStructures) recordCandidates(root string) []candidate {
	var top []candidate
	for _, s := range dir.source[""][root] {
		top = append(top, candidate{structure: s})
	}
	return top
}

// clearForeignEntityFields clears, on the entity of a record with no Tags,
// each typed field the encoder writes as a level-1 structure the target
// lacks, and returns a block per value cleared, with no lines, as walk does
// per block. Two kinds of field need it. Submitter.RefNumbers: REFN is 7.0-only on SUBM but
// valid on the other records, so it is not in v7OnlyTags, whose fields
// clearV7OnlyEntityFields clears earlier. And MediaObject.Form and .Title,
// the 5.5 record layout (#879): whatever nestMediaRecordForms could not move
// to a file is a level-1 FORM or TITL, which only 5.5 defines; likewise
// MediaObject.Blob and its BlobTags, the 5.5-only BLOB (#1112). The
// 7.0-only TIME beneath an event, attribute or LDS ordinance DATE, and LANG
// and TRAN beneath its PLAC, are cleared too (clearForeignDateTimesAndPlaces),
// since RequiresGEDCOM7 reads them (#1021).
func (dir *foreignStructures) clearForeignEntityFields(record *gedcom.Record, root string) []removedBlock {
	isForeign := func(tag string) bool {
		_, foreign := dir.classify(dir.recordCandidates(root), tag)
		return foreign
	}
	dropped := dir.clearForeignDateTimesAndPlaces(root, record.Entity)
	switch entity := record.Entity.(type) {
	case *gedcom.Submitter:
		if entity == nil || len(entity.RefNumbers) == 0 || !isForeign("REFN") {
			return nil
		}
		for range entity.RefNumbers {
			dropped = append(dropped, removedBlock{path: []string{"REFN"}})
		}
		entity.RefNumbers, entity.RefNumberTags = nil, nil
	case *gedcom.MediaObject:
		if entity == nil {
			return nil
		}
		if entity.Form != "" && isForeign("FORM") {
			dropped = append(dropped, removedBlock{path: []string{"FORM"}})
			entity.Form = ""
		}
		if entity.Title != "" && isForeign("TITL") {
			dropped = append(dropped, removedBlock{path: []string{"TITL"}})
			entity.Title = ""
		}
		if entity.Blob != "" && isForeign("BLOB") {
			dropped = append(dropped, removedBlock{path: []string{"BLOB"}})
			entity.Blob, entity.BlobTags = "", nil
		}
	}
	return dropped
}

// clearForeignDateTimesAndPlaces clears, on each event, attribute and LDS
// ordinance of an individual or family entity, the DateTime and the place's
// Language and Translations where the target lacks TIME beneath DATE or LANG
// and TRAN beneath PLAC, and returns a block, with no lines, per value
// cleared.
func (dir *foreignStructures) clearForeignDateTimesAndPlaces(root string, entity any) []removedBlock {
	events, attributes, ordinances := entityFacts(entity)
	var dropped []removedBlock
	clearAt := func(tag string, dateTime *string, place *gedcom.PlaceDetail) {
		if *dateTime != "" && dir.foreignAt(root, tag, "DATE", "TIME") {
			dropped = append(dropped, removedBlock{path: []string{tag, "DATE", "TIME"}})
			*dateTime = ""
		}
		if place == nil {
			return
		}
		if place.Language != "" && dir.foreignAt(root, tag, "PLAC", "LANG") {
			dropped = append(dropped, removedBlock{path: []string{tag, "PLAC", "LANG"}})
			place.Language = ""
		}
		if len(place.Translations) > 0 && dir.foreignAt(root, tag, "PLAC", "TRAN") {
			for range place.Translations {
				dropped = append(dropped, removedBlock{path: []string{tag, "PLAC", "TRAN"}})
			}
			place.Translations, place.TranslationTags = nil, nil
		}
	}
	for _, ev := range events {
		if ev != nil {
			clearAt(string(ev.Type), &ev.DateTime, ev.PlaceDetail)
		}
	}
	for _, at := range attributes {
		if at != nil {
			clearAt(string(at.Type), &at.DateTime, at.PlaceDetail)
		}
	}
	for _, o := range ordinances {
		if o != nil {
			clearAt(string(o.Type), &o.DateTime, o.PlaceDetail)
		}
	}
	return dropped
}

// foreignAt reports whether the structure at path beneath the top-level
// structure root, or one of the structures above it, is foreign. A path the
// source does not define is not.
func (dir *foreignStructures) foreignAt(root string, path ...string) bool {
	candidates := dir.recordCandidates(root)
	for _, tag := range path {
		next, foreign := dir.classify(candidates, tag)
		if foreign {
			return true
		}
		if len(next) == 0 {
			return false
		}
		candidates = next
	}
	return false
}

// skipBlock returns the index just past the block tags[i] opens, out with
// the block's nil tags appended, and the block's lines: tags[i] and its
// subordinate tags. A nil tag has no level to place it in the block, so it is
// kept, as dropTagBlocksIn keeps it.
func skipBlock(tags []*gedcom.Tag, i int, out []*gedcom.Tag) (end int, kept, lines []*gedcom.Tag) {
	lines = []*gedcom.Tag{tags[i]}
	end = i + 1
	for end < len(tags) && (tags[end] == nil || tags[end].Level > tags[i].Level) {
		if tags[end] == nil {
			out = append(out, nil)
		} else {
			lines = append(lines, tags[end])
		}
		end++
	}
	return end, out, lines
}

// candidate is one source structure a tag can be, with the structure its
// parent was for it to be that.
type candidate struct {
	structure string
	parent    string
}

// classify reads tag under a parent that can be any of parents, returning
// what the tag can be and whether it is to be dropped as foreign: some
// parent defines it, and every parent that does defines it as a pair (or, in
// that parent's own context, a triple) the target lacks, not exempt and not
// mapped by another pass. A tag in dir.retagged is read as the one source
// structure it names.
func (dir *foreignStructures) classify(parents []candidate, tag string) (candidates []candidate, foreign bool) {
	if tag == "CONT" || tag == "CONC" {
		return nil, false
	}
	source := tag
	if r, ok := dir.retagged[tag]; ok {
		source = r.tag
	}
	defined, allForeign := false, true
	for _, p := range parents {
		children := dir.children(p.structure, tag)
		if len(children) == 0 {
			continue
		}
		defined = true
		pair := structurePair{p.structure, source}
		lacks := dir.foreign[pair] || dir.foreignIn[structureTriple{p.parent, p.structure, source}] || dir.byForm[pair]
		if !lacks || dir.exempt[pair] {
			allForeign = false
		}
		for _, c := range children {
			candidates = append(candidates, candidate{structure: c, parent: p.structure})
		}
	}
	if defined && allForeign {
		return nil, !dir.mappedElsewhere[tag]
	}
	return candidates, false
}

// byPayload narrows candidates to the form a tag's payload takes where a 5.x
// structure has a pointer form and an inline one, named S and S#2
// (SOURCE_CITATION.SOUR and SOURCE_CITATION.SOUR#2): S for a pointer, S#2
// otherwise. A candidate with no such twin is kept.
func byPayload(candidates []candidate, value string) []candidate {
	names := make(map[string]bool, len(candidates))
	for _, c := range candidates {
		names[c.structure] = true
	}
	pointer := isPointerValue(strings.TrimSpace(value))
	var out []candidate
	for _, c := range candidates {
		base, inline := strings.CutSuffix(c.structure, "#2")
		switch {
		case inline && names[base] && pointer, !inline && names[c.structure+"#2"] && !pointer:
			continue
		}
		out = append(out, c)
	}
	return out
}

// noteForeignStructures notes, as a Preserved note at its full path, every
// structure in the header and records that the source version defines and
// the target does not (dir.foreign), and keeps it: a 5.5.1 -> 5.5 conversion
// keeps what 5.5 lacks rather than lose it (#1070, #1092), since 5.5 readers
// skip a structure they do not know. A record's structures with a tag in
// skip are left to the pass that notes them by tag (record551Tags). A
// record with no Tags is written from its entity and is not walked.
func noteForeignStructures(doc *gedcom.Document, dir *foreignStructures, skip []string, report *gedcom.ConversionReport, targetVersion gedcom.Version) {
	reason := "Structure not defined in GEDCOM " + targetVersion.String() + "; kept, strict " + targetVersion.String() + " parsers may not recognize it"
	note := func(recordType, xref string, blocks []removedBlock) {
		for _, b := range blocks {
			if recordType != "HEAD" && slices.Contains(skip, b.tag()) {
				continue
			}
			report.AddPreserved(gedcom.ConversionNote{
				Path:     BuildNestedPath(recordType, xref, b.path...),
				Original: b.tag(),
				Result:   b.tag(),
				Reason:   reason,
			})
		}
	}
	if doc.Header != nil {
		_, found := dir.walk(doc.Header.Tags, "HEAD")
		note("HEAD", "", found)
	}
	for _, record := range doc.Records {
		if record == nil || len(record.Tags) == 0 {
			continue
		}
		_, found := dir.walk(record.Tags, string(record.Type))
		note(string(record.Type), record.XRef, found)
	}
}

// reportForeignDrops reports drops: a DataLoss item per parent.tag pair, in
// the order first dropped, naming each record it was dropped from, and a
// Dropped note per occurrence.
func reportForeignDrops(report *gedcom.ConversionReport, drops []foreignDrop, targetVersion gedcom.Version) {
	if len(drops) == 0 {
		return
	}
	reason := "Structure not defined in GEDCOM " + targetVersion.String()
	var features []string
	affected := map[string][]string{}
	for _, d := range drops {
		feature := d.path[len(d.path)-1]
		if len(d.path) > 1 {
			feature = d.path[len(d.path)-2] + "." + feature
		} else {
			feature = d.recordType + "." + feature
		}
		if _, ok := affected[feature]; !ok {
			features = append(features, feature)
			affected[feature] = nil
		}
		if d.xref != "" && !slices.Contains(affected[feature], d.xref) {
			affected[feature] = append(affected[feature], d.xref)
		}
		report.AddDropped(d.droppedNote(d.recordType, d.xref, d.tag(), reason))
	}
	for _, feature := range features {
		report.AddDataLoss(gedcom.DataLossItem{
			Feature:         feature + " structures",
			Reason:          reason,
			AffectedRecords: affected[feature],
		})
	}
	report.AddTransformation(gedcom.Transformation{
		Type:        "FOREIGN_STRUCTURES_DROPPED",
		Description: "Dropped structures GEDCOM " + targetVersion.String() + " does not define",
		Count:       len(drops),
	})
}

// children returns the source structures tag can be under the source
// structure super: the one dir.retagged names for a renamed tag, when super
// defines it.
func (dir *foreignStructures) children(super, tag string) []string {
	r, ok := dir.retagged[tag]
	if !ok {
		return dir.source[super][tag]
	}
	if slices.Contains(dir.source[super][r.tag], r.structure) {
		return []string{r.structure}
	}
	return nil
}
