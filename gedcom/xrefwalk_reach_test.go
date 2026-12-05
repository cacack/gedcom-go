package gedcom

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// XRef reachability: every pointer a typed entity holds must be reachable
// from Visit, and rewritten by Apply.
//
// This is the counterpart to TestCloneCompleteness. That one guards against
// a new field being dropped by a clone; this one guards against a new field
// being invisible to the XRef walker. Both are the same defect shape -- a
// field added to an entity and not added to the code that has to traverse it
// -- and both are silent until a caller loses data.
//
// The failure this pins actually shipped: Family.Attributes, and the
// Associations / NoteXRefs added alongside it, were unreachable from
// walkFamily / walkEvent / walkAttribute, so merge.RemapXRefs left every
// pointer inside a family attribute pointing at the pre-merge XRef. When two
// documents both used @S1@ that is not a dangling pointer but a silent
// resolution to the other document's record.
//
// NoteXRefs is the subtle half: it was walked nowhere at all, for any type,
// when the note split was introduced. It stayed harmless only while the
// legacy Notes slice carried the same pointers and was walked. That slice is
// gone (#473), so NoteXRefs is the only copy -- miss it and the pointer is
// never remapped at all.

// fullyPopulated builds one record of each entity type with an XRef-shaped
// value in every pointer-bearing field the walker is expected to reach. Add
// to this when you add a pointer field; the test then tells you whether the
// walker needs updating too.
func fullyPopulatedRecords() []*Record {
	// An inline note's details hold citations, whose inline notes hold
	// details in turn (#1076). The nesting stops after noteNesting levels,
	// below the depth TestReachabilityFixtureIsComplete inspects.
	const noteNesting = 3
	// ext is an extension subtag holding a pointer, for a relative Tags
	// field (#1105); name makes each planted value unique.
	ext := func(name string) []*Tag {
		return []*Tag{{Level: 1, Tag: "_LINK", XRef: "@" + name + "_EXT_X@", Value: "@" + name + "_EXT@"}}
	}
	// exts is an index-aligned holder (#1111) whose second entry holds a
	// pointer, so the walk must reach past a nil entry.
	exts := func(name string) [][]*Tag { return [][]*Tag{nil, ext(name)} }
	var citeAt func(x string, nesting int) *SourceCitation
	noteSourAt := func(x string, nesting int) []*InlineNoteDetail {
		if nesting == 0 {
			return nil
		}
		return []*InlineNoteDetail{{SourceCitations: []*SourceCitation{citeAt(x, nesting-1)},
			TranslationTags: exts(strings.Trim(x, "@") + "_TRAN" + fmt.Sprint(nesting)),
			Tags:            ext(strings.Trim(x, "@") + fmt.Sprint(nesting))}}
	}
	citeAt = func(x string, nesting int) *SourceCitation {
		return &SourceCitation{
			SourceXRef:        x,
			NoteXRefs:         []string{"@CITE_NX@"},
			InlineNoteDetails: noteSourAt("@CITE_NOTE_SOUR@", nesting),
			Media: []*MediaLink{{MediaXRef: "@CITE_OBJE@", NoteXRefs: []string{"@CITE_OBJE_NX@"},
				InlineNoteDetails: noteSourAt("@CITE_OBJE_NOTE_SOUR@", nesting),
				Files: []*MediaFile{{Tags: ext("CITE_OBJE_FILE" + fmt.Sprint(nesting)),
					FormTags:        ext("CITE_OBJE_FORM" + fmt.Sprint(nesting)),
					MediaTypeTags:   ext("CITE_OBJE_MEDI" + fmt.Sprint(nesting)),
					TranslationTags: exts("CITE_OBJE_TRAN" + fmt.Sprint(nesting))}},
				CropTags: ext("CITE_OBJE_CROP" + fmt.Sprint(nesting)),
				Tags:     ext("CITE_OBJE" + fmt.Sprint(nesting))}},
			Tags: []*Tag{{Level: 1, Tag: "_LINK", XRef: "@CITE_TAG_X@", Value: "@CITE_TAG@"}},
			Data: &SourceCitationData{Tags: []*Tag{{Level: 1, Tag: "_LINK", Value: "@CITE_DATA_TAG@"}},
				TextTags: [][]*Tag{nil, {{Level: 1, Tag: "_LINK", XRef: "@CITE_TEXT_TAG_X@", Value: "@CITE_TEXT_TAG@"}}},
				DateTags: ext("CITE_DATA_DATE" + fmt.Sprint(nesting))},
			Event:         &SourceCitationEvent{Type: "BIRT"},
			EventTags:     []*Tag{{Level: 1, Tag: "_LINK", XRef: "@CITE_EVEN_TAG_X@", Value: "@CITE_EVEN_TAG@"}},
			EventRoleTags: ext("CITE_EVEN_ROLE" + fmt.Sprint(nesting)),
			TextTags:      exts("CITE_TEXT" + fmt.Sprint(nesting)),
		}
	}
	// noteSour is the details of one inline note citing x.
	noteSour := func(x string) []*InlineNoteDetail { return noteSourAt(x, noteNesting) }
	cite := func(x string) *SourceCitation { return citeAt(x, noteNesting) }
	assoc := func(x string) *Association {
		return &Association{
			IndividualXRef:    x,
			NoteXRefs:         []string{"@ASSOC_NX@"},
			InlineNoteDetails: noteSour("@ASSOC_NOTE_SOUR@"),
			SourceCitations:   []*SourceCitation{cite("@ASSOC_SOUR@")},
			RoleTags:          ext(strings.Trim(x, "@") + "_ROLE"),
			Tags:              ext(strings.Trim(x, "@")),
		}
	}
	// medialink and place carry note pointers of their own (#472), so the
	// fixture plants one in each rather than reusing a bare MediaXRef.
	medialink := func(x, nx string) *MediaLink {
		return &MediaLink{MediaXRef: x, NoteXRefs: []string{nx}, InlineNoteDetails: noteSour(nx + "_NOTE_SOUR"),
			Files: []*MediaFile{{Tags: ext(strings.Trim(x, "@") + "_FILE"), FormTags: ext(strings.Trim(x, "@") + "_FORM"),
				MediaTypeTags: ext(strings.Trim(x, "@") + "_MEDI"), TranslationTags: exts(strings.Trim(x, "@") + "_TRAN")}},
			CropTags: ext(strings.Trim(x, "@") + "_CROP"),
			Tags:     ext(strings.Trim(x, "@"))}
	}
	place := func(prefix string) *PlaceDetail {
		return &PlaceDetail{Name: "Anytown", NoteXRefs: []string{"@" + prefix + "_PLAC_NX@"},
			InlineNoteDetails: noteSour("@" + prefix + "_PLAC_NOTE_SOUR@"), Tags: ext(prefix + "_PLAC"),
			TranslationTags: exts(prefix + "_PLAC_TRAN"), PhoneticTags: exts(prefix + "_PLAC_FONE"),
			RomanizedTags: exts(prefix + "_PLAC_ROMN"), ExternalIDTags: exts(prefix + "_PLAC_EXID"),
			CoordinatesTags: ext(prefix + "_PLAC_MAP")}
	}
	// rawTags stands in for the Record.Tags backstop. walkTag visits both
	// Tag.XRef and Tag.Value, and this is the path that keeps Subset's
	// closure correct for anything the typed model does not cover -- so a
	// regression here would be invisible everywhere else.
	rawTags := func(prefix string) []*Tag {
		return []*Tag{{Level: 1, Tag: "NOTE", Value: "@" + prefix + "_TAG_VAL@", XRef: "@" + prefix + "_TAG_XREF@"}}
	}
	attr := func(prefix string) *Attribute {
		return &Attribute{
			Type:              "NCHI",
			Value:             "3",
			SourceCitations:   []*SourceCitation{cite("@" + prefix + "_ATTR_SOUR@")},
			PlaceDetail:       place(prefix + "_ATTR"),
			Media:             []*MediaLink{medialink("@"+prefix+"_ATTR_OBJE@", "@"+prefix+"_ATTR_OBJE_NX@")},
			Associations:      []*Association{assoc("@" + prefix + "_ATTR_ASSO@")},
			NoteXRefs:         []string{"@" + prefix + "_ATTR_NX@"},
			InlineNoteDetails: noteSour("@" + prefix + "_ATTR_NOTE_SOUR@"),
			Tags:              []*Tag{{Level: 1, Tag: "_LINK", XRef: "@" + prefix + "_ATTR_TAG_X@", Value: "@" + prefix + "_ATTR_TAG@"}},
			AddressTags:       []*Tag{{Level: 1, Tag: "_LINK", XRef: "@" + prefix + "_ATTR_ADDR_TAG_X@", Value: "@" + prefix + "_ATTR_ADDR_TAG@"}},
			DateTags:          ext(prefix + "_ATTR_DATE"),
			AgeTags:           ext(prefix + "_ATTR_AGE"),
			HusbandTags:       ext(prefix + "_ATTR_HUSB"),
			HusbandAgeTags:    ext(prefix + "_ATTR_HUSB_AGE"),
			WifeTags:          ext(prefix + "_ATTR_WIFE"),
			WifeAgeTags:       ext(prefix + "_ATTR_WIFE_AGE"),
			SortDateTags:      ext(prefix + "_ATTR_SDATE"),
		}
	}
	event := func(prefix string) *Event {
		return &Event{
			Type:              "BIRT",
			SourceCitations:   []*SourceCitation{cite("@" + prefix + "_EV_SOUR@")},
			PlaceDetail:       place(prefix + "_EV"),
			Media:             []*MediaLink{medialink("@"+prefix+"_EV_OBJE@", "@"+prefix+"_EV_OBJE_NX@")},
			Associations:      []*Association{assoc("@" + prefix + "_EV_ASSO@")},
			NoteXRefs:         []string{"@" + prefix + "_EV_NX@"},
			InlineNoteDetails: noteSour("@" + prefix + "_EV_NOTE_SOUR@"),
			FamilyXRef:        "@" + prefix + "_EV_FAMC@",
			Tags:              []*Tag{{Level: 1, Tag: "_LINK", XRef: "@" + prefix + "_EV_TAG_X@", Value: "@" + prefix + "_EV_TAG@"}},
			AddressTags:       []*Tag{{Level: 1, Tag: "_LINK", XRef: "@" + prefix + "_EV_ADDR_TAG_X@", Value: "@" + prefix + "_EV_ADDR_TAG@"}},
			DateTags:          ext(prefix + "_EV_DATE"),
			AgeTags:           ext(prefix + "_EV_AGE"),
			HusbandTags:       ext(prefix + "_EV_HUSB"),
			HusbandAgeTags:    ext(prefix + "_EV_HUSB_AGE"),
			WifeTags:          ext(prefix + "_EV_WIFE"),
			WifeAgeTags:       ext(prefix + "_EV_WIFE_AGE"),
			SortDateTags:      ext(prefix + "_EV_SDATE"),
			FamilyXRefTags:    ext(prefix + "_EV_FAMC"),
			AdoptedByTags:     ext(prefix + "_EV_FAMC_ADOP"),
		}
	}
	chg := func(prefix string) *ChangeDate {
		return &ChangeDate{
			Date:              "1 JAN 2020",
			NoteXRefs:         []string{"@" + prefix + "_CHAN_NX@"},
			InlineNoteDetails: noteSour("@" + prefix + "_CHAN_NOTE_SOUR@"),
			DateTags:          ext(prefix + "_CHAN_DATE"),
			Tags:              ext(prefix + "_CHAN"),
		}
	}
	ord := func(prefix string) *LDSOrdinance {
		return &LDSOrdinance{
			FamilyXRef:        "@" + prefix + "_ORD_FAMC@",
			NoteXRefs:         []string{"@" + prefix + "_ORD_NX@"},
			InlineNoteDetails: noteSour("@" + prefix + "_ORD_NOTE_SOUR@"),
			Place:             "Anytown",
			PlaceDetail:       place(prefix + "_ORD"),

			SourceCitations: []*SourceCitation{cite("@" + prefix + "_ORD_SOUR@")},
			DateTags:        ext(prefix + "_ORD_DATE"),
			StatusTags:      ext(prefix + "_ORD_STAT"),
			StatusDateTags:  ext(prefix + "_ORD_STAT_DATE"),
			Tags:            ext(prefix + "_ORD"),
		}
	}

	indi := &Individual{
		XRef: "@I1@",
		Names: []*PersonalName{{
			Full:              "John /Doe/",
			NoteXRefs:         []string{"@I_NAME_NX@"},
			InlineNoteDetails: noteSour("@I_NAME_NOTE_SOUR@"),
			SourceCitations:   []*SourceCitation{cite("@I_NAME_SOUR@")},
			TypeTags:          ext("I_NAME_TYPE"),
			Tags:              ext("I_NAME"),

			TransliterationTags: exts("I_NAME_TRAN"),
			PhoneticTags:        exts("I_NAME_FONE"),
			RomanizedTags:       exts("I_NAME_ROMN"),
		}},
		ChildInFamilies: []FamilyLink{{FamilyXRef: "@I_FAMC@", NoteXRefs: []string{"@I_FAMC_NX@"},
			InlineNoteDetails: noteSour("@I_FAMC_NOTE_SOUR@"), Tags: ext("I_FAMC"),
			PedigreeTags: ext("I_FAMC_PEDI"), StatusTags: ext("I_FAMC_STAT")}},
		SpouseInFamilies: []FamilyLink{{FamilyXRef: "@I_FAMS@", NoteXRefs: []string{"@I_FAMS_NX@"},
			InlineNoteDetails: noteSour("@I_FAMS_NOTE_SOUR@"), Tags: ext("I_FAMS"),
			PedigreeTags: ext("I_FAMS_PEDI"), StatusTags: ext("I_FAMS_STAT")}},
		NoteXRefs: []string{"@I_NX@"},
		Sex:       "M",
		SexDetail: &SexDetail{
			NoteXRefs:       []string{"@I_SEX_NX@"},
			SourceCitations: []*SourceCitation{cite("@I_SEX_SOUR@")},
		},
		Associations: []*Association{assoc("@I_ASSO@")},
		Aliases:      []*Alias{{IndividualXRef: "@I_ALIA@"}},
		AliasTags:    exts("I_ALIA"),
		InlineNotes:  []string{"An inline note"},
		InlineNoteDetails: []*InlineNoteDetail{{
			SourceCitations: []*SourceCitation{cite("@I_NOTE_SOUR@")},
			TranslationTags: exts("I_NOTE_TRAN"),
			Tags:            ext("I_NOTE"),
		}},
		SourceCitations: []*SourceCitation{cite("@I_SOUR@")},
		Media:           []*MediaLink{medialink("@I_OBJE@", "@I_OBJE_NX@")},
		Events:          []*Event{event("I")},
		Attributes:      []*Attribute{attr("I")},
		LDSOrdinances:   []*LDSOrdinance{ord("I")},
		ChangeDate:      chg("I"),
		CreationDate:    chg("ICREA"),
		RefNumberTags:   exts("I_REFN"),
		ExternalIDTags:  exts("I_EXID"),
		Tags:            rawTags("I"),

		AncestorInterestXRefs:   []string{"@I_ANCI@"},
		DescendantInterestXRefs: []string{"@I_DESI@"},
	}

	fam := &Family{
		XRef:        "@F1@",
		Husband:     "@F_HUSB@",
		Wife:        "@F_WIFE@",
		HusbandTags: ext("F_HUSB"),
		WifeTags:    ext("F_WIFE"),
		Children:    []string{"@F_CHIL@"},
		ChildLinks:  []ChildLink{{XRef: "@F_CHIL_LINK@", FatherRelation: "Adopted"}},
		ChildExtensions: []ChildExtension{{
			XRef: "@F_CHIL_EXT@",
			Tags: []*Tag{{Level: 1, Tag: "_LINK", XRef: "@F_CHIL_EXT_TAG_X@", Value: "@F_CHIL_EXT_TAG@"}},
		}},
		NoteXRefs:    []string{"@F_NX@"},
		Associations: []*Association{assoc("@F_ASSO@")},
		InlineNotes:  []string{"An inline note"},
		InlineNoteDetails: []*InlineNoteDetail{{
			SourceCitations: []*SourceCitation{cite("@F_NOTE_SOUR@")},
			TranslationTags: exts("F_NOTE_TRAN"),
			Tags:            ext("F_NOTE"),
		}},
		SourceCitations: []*SourceCitation{cite("@F_SOUR@")},
		Media:           []*MediaLink{medialink("@F_OBJE@", "@F_OBJE_NX@")},
		Events:          []*Event{event("F")},
		Attributes:      []*Attribute{attr("F")},
		LDSOrdinances:   []*LDSOrdinance{ord("F")},
		ChangeDate:      chg("F"),
		CreationDate:    chg("FCREA"),
		RefNumberTags:   exts("F_REFN"),
		ExternalIDTags:  exts("F_EXID"),
		Tags:            rawTags("F"),
	}

	src := &Source{
		XRef: "@S1@",
		RepositoryLinks: []*SourceRepositoryLink{
			{XRef: "@S_REPO@", NoteXRefs: []string{"@S_REPO_NX@"}, InlineNoteDetails: noteSour("@S_REPO_NOTE_SOUR@"),
				CallNumberTags: exts("S_REPO_CALN"), CallNumberMediaTypeTags: exts("S_REPO_CALN_MEDI"), Tags: ext("S_REPO")},
			// A second link: every REPO link must be walked, not only the first.
			{XRef: "@S_REPO2@", NoteXRefs: []string{"@S_REPO2_NX@"}, InlineNoteDetails: noteSour("@S_REPO2_NOTE_SOUR@"),
				CallNumberTags: exts("S_REPO2_CALN"), CallNumberMediaTypeTags: exts("S_REPO2_CALN_MEDI"), Tags: ext("S_REPO2")},
		},
		NoteXRefs:         []string{"@S_NX@"},
		InlineNoteDetails: noteSour("@S_NOTE_SOUR@"),
		Media:             []*MediaLink{medialink("@S_OBJE@", "@S_OBJE_NX@")},
		Data: &SourceData{
			Events:            []*SourceDataEvent{{Types: "BIRT", PlaceDetail: place("S_DATA_EVEN")}},
			NoteXRefs:         []string{"@S_DATA_NX@"},
			InlineNoteDetails: noteSour("@S_DATA_NOTE_SOUR@"),
			EventTags:         exts("S_DATA_EVEN"),
			EventDateTags:     exts("S_DATA_EVEN_DATE"),
			Tags:              ext("S_DATA"),
		},
		ChangeDate:      chg("S"),
		CreationDate:    chg("SCREA"),
		TextTags:        []*Tag{{Level: 1, Tag: "_LINK", XRef: "@S_TEXT_TAG_X@", Value: "@S_TEXT_TAG@"}},
		TitleTags:       ext("S_TITL"),
		AuthorTags:      ext("S_AUTH"),
		PublicationTags: ext("S_PUBL"),
		RefNumberTags:   exts("S_REFN"),
		ExternalIDTags:  exts("S_EXID"),
		Tags:            rawTags("S"),
	}

	obje := &MediaObject{
		XRef:              "@M1@",
		NoteXRefs:         []string{"@M_NX@"},
		InlineNoteDetails: noteSour("@M_NOTE_SOUR@"),
		SourceCitations:   []*SourceCitation{cite("@M_SOUR@")},
		ChangeDate:        chg("M"),
		CreationDate:      chg("MCREA"),
		SharedNoteXRefs:   []string{"@M_SNOTE@"},
		Files: []*MediaFile{{FileRef: "a.jpg", Tags: ext("M_FILE"), FormTags: ext("M_FILE_FORM"),
			MediaTypeTags: ext("M_FILE_MEDI"), TranslationTags: exts("M_FILE_TRAN")}},
		BlobTags:       ext("M_BLOB"),
		RefNumberTags:  exts("M_REFN"),
		ExternalIDTags: exts("M_EXID"),
		Tags:           rawTags("M"),
	}

	repo := &Repository{XRef: "@R1@", NoteXRefs: []string{"@R_NX@"}, InlineNoteDetails: noteSour("@R_NOTE_SOUR@"),
		ChangeDate: chg("R"), CreationDate: chg("RCREA"), Tags: rawTags("R"),
		RefNumberTags: exts("R_REFN"), ExternalIDTags: exts("R_EXID"),
		AddressTags: []*Tag{{Level: 1, Tag: "_LINK", XRef: "@R_ADDR_TAG_X@", Value: "@R_ADDR_TAG@"}}}
	subm := &Submitter{XRef: "@U1@", NoteXRefs: []string{"@U_NX@"}, InlineNoteDetails: noteSour("@U_NOTE_SOUR@"),
		Media:      []*MediaLink{medialink("@U_OBJE@", "@U_OBJE_NX@")},
		ChangeDate: chg("U"), CreationDate: chg("UCREA"), Tags: rawTags("U"),
		RefNumberTags: exts("U_REFN"), ExternalIDTags: exts("U_EXID"),
		AddressTags: []*Tag{{Level: 1, Tag: "_LINK", XRef: "@U_ADDR_TAG_X@", Value: "@U_ADDR_TAG@"}}}
	note := &Note{
		XRef:            "@T1@",
		SourceCitations: []*SourceCitation{cite("@T_SOUR@")},
		ChangeDate:      chg("T"),
		RefNumberTags:   exts("T_REFN"),
		ExternalIDTags:  exts("T_EXID"),
		Tags:            rawTags("T"),
	}
	subn := &Submission{XRef: "@B1@", SubmitterXRef: "@B_SUBM@",
		NoteXRefs: []string{"@B_NX@"}, ChangeDate: chg("B"), Tags: rawTags("B")}
	snote := &SharedNote{
		XRef:            "@N1@",
		SourceCitations: []*SourceCitation{cite("@N_SOUR@")},
		ChangeDate:      chg("N"),
		CreationDate:    chg("NCREA"),
		TranslationTags: exts("N_TRAN"),
		RefNumberTags:   exts("N_REFN"),
		ExternalIDTags:  exts("N_EXID"),
		Tags:            rawTags("N"),
	}

	return []*Record{
		{XRef: "@I1@", Type: RecordTypeIndividual, Entity: indi},
		{XRef: "@F1@", Type: RecordTypeFamily, Entity: fam},
		{XRef: "@S1@", Type: RecordTypeSource, Entity: src},
		{XRef: "@M1@", Type: RecordTypeMedia, Entity: obje},
		{XRef: "@R1@", Type: RecordTypeRepository, Entity: repo},
		{XRef: "@U1@", Type: RecordTypeSubmitter, Entity: subm},
		{XRef: "@T1@", Type: RecordTypeNote, Entity: note},
		{XRef: "@B1@", Type: RecordTypeSubmission, Entity: subn},
		{XRef: "@N1@", Type: RecordTypeSharedNote, Entity: snote},
	}
}

// plantedPointers reflect-walks the fixture and returns every pointer-shaped
// string it contains, keyed by the field path that holds it.
//
// Deriving this rather than hand-listing it is the point. A written-out list
// only asserts "want is a subset of seen", so a value planted in the fixture
// and forgotten in the list is silently uncounted -- the assertion passes
// while the walker never touched it.
//
// Definition sites are excluded: Visit deliberately does not report the XRef
// that names a record. InlineNotes is excluded because it holds note text,
// where an XRef-shaped string is payload rather than a reference.
func plantedPointers(t *testing.T) map[string]string {
	t.Helper()
	planted := map[string]string{}

	var collect func(v reflect.Value, path string, depth int)
	collect = func(v reflect.Value, path string, depth int) {
		if depth > 10 || !v.IsValid() {
			return
		}
		switch v.Kind() {
		case reflect.Pointer:
			if !v.IsNil() {
				collect(v.Elem(), path, depth+1)
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				collect(v.Index(i), fmt.Sprintf("%s[%d]", path, i), depth+1)
			}
		case reflect.String:
			if IsPointerXRef(v.String()) {
				planted[path] = v.String()
			}
		case reflect.Struct:
			rt := v.Type()
			for i := 0; i < rt.NumField(); i++ {
				f := rt.Field(i)
				if f.PkgPath != "" {
					continue
				}
				if isDefinitionSite(rt, f.Name) || f.Name == "InlineNotes" {
					continue // definition site / inline text
				}
				collect(v.Field(i), path+"."+f.Name, depth+1)
			}
		}
	}

	for _, r := range fullyPopulatedRecords() {
		collect(reflect.ValueOf(r.Entity), reflect.TypeOf(r.Entity).Elem().Name(), 0)
	}
	if len(planted) == 0 {
		t.Fatal("fixture planted no pointers; the collector is broken, not the walker")
	}
	return planted
}

// isDefinitionSite reports whether Type.Field is the XRef that *names* a
// record, which Visit deliberately does not report.
//
// Skipping by bare field name would also skip SourceRepositoryLink.XRef and
// Tag.XRef, which are genuine pointers rather than definition sites -- so the
// harness would silently stop asserting anything about the REPO link, which
// is the one path the fixture guard's exemption list points at as covered.
func isDefinitionSite(rt reflect.Type, field string) bool {
	if field != "XRef" {
		return false
	}
	switch rt.Name() {
	case "Individual", "Family", "Source", "Repository",
		"Note", "MediaObject", "Submitter", "Submission", "SharedNote":
		return true
	}
	return false
}

func TestVisitReachesEveryPointerField(t *testing.T) {
	planted := plantedPointers(t)

	seen := map[string]bool{}
	for _, r := range fullyPopulatedRecords() {
		Visit(r, func(ref string) { seen[ref] = true })
	}

	var missing []string
	for path, ref := range planted {
		if !seen[ref] {
			missing = append(missing, fmt.Sprintf("%s = %s", path, ref))
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("Visit did not reach %d of %d planted pointer(s):\n  %s\n\n"+
			"A pointer the walker cannot see is a pointer merge.RemapXRefs will not "+
			"rewrite and Document.Subset will not pull into its closure.",
			len(missing), len(planted), strings.Join(missing, "\n  "))
	}
}

func TestApplyRewritesEveryPointerField(t *testing.T) {
	// The mapping is derived from what the fixture plants, NOT from what
	// Visit reports. Deriving it from Visit would make the test circular: it
	// could never catch a pointer that Visit fails to reach, which is the
	// only interesting failure.
	planted := plantedPointers(t)
	mapping := map[string]string{}
	for _, ref := range planted {
		mapping[ref] = "@X" + ref[1:]
	}

	records := fullyPopulatedRecords()
	Apply(&Document{Records: records}, mapping)

	// Re-derive from the mutated fixture: any planted value still present is
	// one Apply failed to rewrite.
	var stale []string
	var check func(v reflect.Value, path string, depth int)
	check = func(v reflect.Value, path string, depth int) {
		if depth > 10 || !v.IsValid() {
			return
		}
		switch v.Kind() {
		case reflect.Pointer:
			if !v.IsNil() {
				check(v.Elem(), path, depth+1)
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				check(v.Index(i), fmt.Sprintf("%s[%d]", path, i), depth+1)
			}
		case reflect.String:
			if _, wasPlanted := mapping[v.String()]; wasPlanted {
				stale = append(stale, fmt.Sprintf("%s = %s", path, v.String()))
			}
		case reflect.Struct:
			rt := v.Type()
			for i := 0; i < rt.NumField(); i++ {
				f := rt.Field(i)
				if f.PkgPath != "" || isDefinitionSite(rt, f.Name) || f.Name == "InlineNotes" {
					continue
				}
				check(v.Field(i), path+"."+f.Name, depth+1)
			}
		}
	}
	for _, r := range records {
		check(reflect.ValueOf(r.Entity), reflect.TypeOf(r.Entity).Elem().Name(), 0)
	}

	sort.Strings(stale)
	if len(stale) > 0 {
		t.Errorf("Apply left %d pointer(s) un-rewritten:\n  %s", len(stale), strings.Join(stale, "\n  "))
	}
}
