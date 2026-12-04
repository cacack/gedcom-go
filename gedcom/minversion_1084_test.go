package gedcom

import (
	"reflect"
	"testing"
)

// TestRequiresGEDCOM7_1084NoteRecordCitation: a NOTE record's citation
// holding 7.0-only content needs 7.0 (#1084), and a plain one does not.
func TestRequiresGEDCOM7_1084NoteRecordCitation(t *testing.T) {
	doc := func(c *SourceCitation) *Document {
		return &Document{Records: []*Record{{Type: RecordTypeNote,
			Entity: &Note{Text: "n", SourceCitations: []*SourceCitation{nil, c}}}}}
	}
	if !doc(&SourceCitation{SourceXRef: "@S1@", Data: &SourceCitationData{Date: "1 JAN 1900", Time: "10:00"}}).RequiresGEDCOM7() {
		t.Error("RequiresGEDCOM7() = false for a NOTE record citation with a TIME, want true")
	}
	if doc(&SourceCitation{SourceXRef: "@S1@", Page: "p. 1"}).RequiresGEDCOM7() {
		t.Error("RequiresGEDCOM7() = true for a plain NOTE record citation, want false")
	}
}

// minVersionMarkers plants one 7.0-only marker in each typed substructure
// that can carry one wherever it appears: a citation's DATA.DATE.TIME, an
// inline note's LANG, a media link's CROP and a place's LANG.
var minVersionMarkers = map[reflect.Type]func() reflect.Value{
	reflect.TypeFor[[]*SourceCitation](): func() reflect.Value {
		return reflect.ValueOf([]*SourceCitation{{SourceXRef: "@S1@", Data: &SourceCitationData{Date: "1 JAN 1900", Time: "10:00"}}})
	},
	reflect.TypeFor[[]*InlineNoteDetail](): func() reflect.Value {
		return reflect.ValueOf([]*InlineNoteDetail{{Language: "en"}})
	},
	reflect.TypeFor[[]*MediaLink](): func() reflect.Value {
		return reflect.ValueOf([]*MediaLink{{MediaXRef: "@O1@", Crop: &CropRegion{Top: 1}}})
	},
	reflect.TypeFor[*PlaceDetail](): func() reflect.Value {
		return reflect.ValueOf(&PlaceDetail{Name: "x", Language: "en"})
	},
}

// plantedValue is a value of some type holding one marker, at path.
type plantedValue struct {
	path  string
	build func() reflect.Value
}

// plantMarkers returns one value of struct type t per position, at any depth,
// where a minVersionMarkers type appears. Types already on the path are not
// re-entered, which bounds the walk over cyclic shapes (a citation's inline
// note's citations).
func plantMarkers(t reflect.Type, onPath map[reflect.Type]bool) []plantedValue {
	onPath[t] = true
	defer delete(onPath, t)
	var out []plantedValue
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		for _, p := range plantField(f.Type, onPath) {
			out = append(out, plantedValue{path: f.Name + p.path, build: func() reflect.Value {
				v := reflect.New(t).Elem()
				v.Field(i).Set(p.build())
				return v
			}})
		}
	}
	return out
}

// plantField returns the planted values of field type ft: the marker itself
// when ft is a marker type, and every marker reachable through ft's struct,
// pointer-to-struct or slice element.
func plantField(ft reflect.Type, onPath map[reflect.Type]bool) []plantedValue {
	var out []plantedValue
	if m, ok := minVersionMarkers[ft]; ok {
		out = append(out, plantedValue{build: m})
	}
	switch {
	case ft.Kind() == reflect.Struct && !onPath[ft]:
		out = append(out, plantMarkers(ft, onPath)...)
	case ft.Kind() == reflect.Pointer && ft.Elem().Kind() == reflect.Struct && !onPath[ft.Elem()]:
		for _, p := range plantMarkers(ft.Elem(), onPath) {
			out = append(out, plantedValue{path: p.path, build: func() reflect.Value {
				ptr := reflect.New(ft.Elem())
				ptr.Elem().Set(p.build())
				return ptr
			}})
		}
	case ft.Kind() == reflect.Slice:
		for _, p := range plantField(ft.Elem(), onPath) {
			out = append(out, plantedValue{path: "[]" + p.path, build: func() reflect.Value {
				return reflect.Append(reflect.MakeSlice(ft, 0, 1), p.build())
			}})
		}
	}
	for k := range out {
		if out[k].path != "" && out[k].path[0] != '[' {
			out[k].path = "." + out[k].path
		}
	}
	return out
}

// TestRequiresGEDCOM7_MarkerInEveryOwner walks every record entity's typed
// substructures by reflection and plants a 7.0-only marker at each position
// where a citation, inline note, media link or place appears, so an owner
// of those four shapes added later is covered without a new case (#1084).
// Other 7.0-only signals (EXID, CREA, REFN, TEXT MIME, ...) are not planted
// here; their per-owner tests cover them.
func TestRequiresGEDCOM7_MarkerInEveryOwner(t *testing.T) {
	entities := map[RecordType]any{
		RecordTypeIndividual: Individual{},
		RecordTypeFamily:     Family{},
		RecordTypeSource:     Source{},
		RecordTypeRepository: Repository{},
		RecordTypeNote:       Note{},
		RecordTypeMedia:      MediaObject{},
		RecordTypeSubmitter:  Submitter{},
		RecordTypeSubmission: Submission{},
	}
	total := 0
	for typ, e := range entities {
		et := reflect.TypeOf(e)
		for _, p := range plantMarkers(et, map[reflect.Type]bool{}) {
			total++
			name := et.Name() + "." + p.path
			t.Run(name, func(t *testing.T) {
				ptr := reflect.New(et)
				ptr.Elem().Set(p.build())
				doc := &Document{Records: []*Record{{Type: typ, Entity: ptr.Interface()}}}
				if !doc.RequiresGEDCOM7() {
					t.Errorf("RequiresGEDCOM7() = false with a 7.0-only marker at %s, want true", name)
				}
			})
		}
	}
	if total == 0 {
		t.Fatal("walk planted no markers")
	}
}
