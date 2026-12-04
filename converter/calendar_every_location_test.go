package converter_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/converter"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// typedDateFields names the string fields of the typed model that hold a
// GEDCOM date: DATE (Date), SDATE (SortDate) and LDS STAT.DATE (StatusDate).
var typedDateFields = map[string]bool{"Date": true, "SortDate": true, "StatusDate": true}

// plantBase gives the starting value of a struct type that needs more than its
// zero value to be written: a fact needs its tag.
var plantBase = map[reflect.Type]any{
	reflect.TypeFor[gedcom.Event]():        gedcom.Event{Type: gedcom.EventBirth},
	reflect.TypeFor[gedcom.Attribute]():    gedcom.Attribute{Type: gedcom.AttributeOccupation, Value: "Smith"},
	reflect.TypeFor[gedcom.LDSOrdinance](): gedcom.LDSOrdinance{Type: gedcom.LDSBaptism},
}

// plantedDate is a value of some struct type holding one planted date, at path.
type plantedDate struct {
	path  string
	build func() reflect.Value
}

// plantDates returns one value of struct type t per typed date field reachable
// from it, at any depth, with that field set to value. Types already on the
// path are not re-entered, which bounds the walk over cyclic shapes (a
// citation's inline note's citations); gedcom.Date, the parsed form, is not
// entered.
func plantDates(t reflect.Type, value string, onPath map[reflect.Type]bool) []plantedDate {
	onPath[t] = true
	defer delete(onPath, t)
	var out []plantedDate
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		var inner []plantedDate
		if f.Type.Kind() == reflect.String && typedDateFields[f.Name] {
			inner = []plantedDate{{build: func() reflect.Value { return reflect.ValueOf(value).Convert(f.Type) }}}
		} else {
			inner = plantDateField(f.Type, value, onPath)
		}
		for _, p := range inner {
			out = append(out, plantedDate{path: "." + f.Name + p.path, build: func() reflect.Value {
				v := reflect.New(t).Elem()
				if base, ok := plantBase[t]; ok {
					v.Set(reflect.ValueOf(base))
				}
				v.Field(i).Set(p.build())
				return v
			}})
		}
	}
	return out
}

// plantDateField returns the planted values of field type ft, reached through
// its struct, pointer-to-struct or slice element.
func plantDateField(ft reflect.Type, value string, onPath map[reflect.Type]bool) []plantedDate {
	var out []plantedDate
	switch {
	case ft == reflect.TypeFor[gedcom.Date]() || ft == reflect.TypeFor[gedcom.Tag]():
	case ft.Kind() == reflect.Struct && !onPath[ft]:
		out = plantDates(ft, value, onPath)
	case ft.Kind() == reflect.Pointer:
		for _, p := range plantDateField(ft.Elem(), value, onPath) {
			out = append(out, plantedDate{path: p.path, build: func() reflect.Value {
				ptr := reflect.New(ft.Elem())
				ptr.Elem().Set(p.build())
				return ptr
			}})
		}
	case ft.Kind() == reflect.Slice:
		for _, p := range plantDateField(ft.Elem(), value, onPath) {
			out = append(out, plantedDate{path: "[]" + p.path, build: func() reflect.Value {
				return reflect.Append(reflect.MakeSlice(ft, 0, 1), p.build())
			}})
		}
	}
	return out
}

// collectStrings appends every string reachable from v.
func collectStrings(v reflect.Value, out *[]string) {
	switch v.Kind() {
	case reflect.String:
		*out = append(*out, v.String())
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			collectStrings(v.Elem(), out)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				collectStrings(v.Field(i), out)
			}
		}
	case reflect.Slice:
		for i := range v.Len() {
			collectStrings(v.Index(i), out)
		}
	}
}

// TestConvertDateCalendarEveryTypedLocation walks every record entity's typed
// model by reflection and plants a Julian date at each date field it finds
// (DATE, SDATE, STAT.DATE), so a date owner added later is covered without a
// new case (#1086). Converting the typed-only document to 7.0 must rewrite
// the 5.5.1 escape at every one, in the entity and in the written output, and
// back to 5.5.1 must restore it. Only the locations the conversion is known
// to drop (a SUBN record in 7.0, CREA in 5.5.1) are skipped; any other
// location without the rewritten value fails, so the walk cannot pass by
// silently losing a date.
func TestConvertDateCalendarEveryTypedLocation(t *testing.T) {
	entities := map[gedcom.RecordType]any{
		gedcom.RecordTypeIndividual: gedcom.Individual{},
		gedcom.RecordTypeFamily:     gedcom.Family{},
		gedcom.RecordTypeSource:     gedcom.Source{},
		gedcom.RecordTypeRepository: gedcom.Repository{},
		gedcom.RecordTypeNote:       gedcom.Note{},
		gedcom.RecordTypeMedia:      gedcom.MediaObject{},
		gedcom.RecordTypeSubmitter:  gedcom.Submitter{},
		gedcom.RecordTypeSubmission: gedcom.Submission{},
		gedcom.RecordTypeSharedNote: gedcom.SharedNote{},
	}
	for _, tc := range []struct {
		from, to     gedcom.Version
		planted, out string
	}{
		{gedcom.Version551, gedcom.Version70, "@#DJULIAN@ 1700", "JULIAN 1700"},
		{gedcom.Version70, gedcom.Version551, "JULIAN 1700", "@#DJULIAN@ 1700"},
	} {
		total := 0
		for typ, e := range entities {
			et := reflect.TypeOf(e)
			for _, p := range plantDates(et, tc.planted, map[reflect.Type]bool{}) {
				total++
				name := string(tc.from) + "->" + string(tc.to) + "/" + et.Name() + p.path
				t.Run(name, func(t *testing.T) {
					ptr := reflect.New(et)
					ptr.Elem().Set(p.build())
					record := &gedcom.Record{XRef: "@X1@", Type: typ, Entity: ptr.Interface()}
					doc := &gedcom.Document{
						Header:  &gedcom.Header{Version: tc.from},
						Records: []*gedcom.Record{record},
						XRefMap: map[string]*gedcom.Record{"@X1@": record},
					}
					got, _, err := converter.Convert(doc, tc.to)
					if err != nil {
						t.Fatalf("Convert: %v", err)
					}
					out := got.GetRecord("@X1@")
					if out == nil {
						if typ == gedcom.RecordTypeSubmission && tc.to == gedcom.Version70 {
							t.Skipf("conversion to %s drops the record", tc.to)
						}
						t.Fatalf("conversion to %s dropped the record", tc.to)
					}
					var strs []string
					collectStrings(reflect.ValueOf(out.Entity), &strs)
					found := false
					for _, s := range strs {
						if s == tc.planted || (tc.to == gedcom.Version70 && strings.Contains(s, "@#D")) {
							t.Errorf("%s kept %q after conversion to %s", p.path, s, tc.to)
						}
						found = found || s == tc.out
					}
					if !found {
						if tc.to == gedcom.Version551 && strings.HasPrefix(p.path, ".CreationDate.") {
							t.Skipf("conversion to %s drops %s", tc.to, p.path)
						}
						t.Fatalf("%s: no %q after conversion to %s", p.path, tc.out, tc.to)
					}
					if text := encode(t, got); tc.to == gedcom.Version70 && strings.Contains(text, "@#D") {
						t.Errorf("7.0 output still carries a 5.5.x calendar escape:\n%s", text)
					}
				})
			}
		}
		if total < 20 {
			t.Fatalf("walk planted only %d dates", total)
		}
	}
}
