package validator

import (
	"reflect"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// zeroValueRecords trips a per-record check (DEATH_BEFORE_BIRTH) and a
// deferred one (ORPHANED_FAMC), so both halves of the validator run.
func zeroValueRecords() []*gedcom.Record {
	ind := &gedcom.Individual{
		XRef: "@I1@",
		Events: []*gedcom.Event{
			{Type: gedcom.EventBirth, Date: "1900", ParsedDate: &gedcom.Date{Year: 1900, Original: "1900"}},
			{Type: gedcom.EventDeath, Date: "1850", ParsedDate: &gedcom.Date{Year: 1850, Original: "1850"}},
		},
		ChildInFamilies: []gedcom.FamilyLink{{FamilyXRef: "@F9@"}},
	}
	return []*gedcom.Record{{XRef: "@I1@", Type: gedcom.RecordTypeIndividual, Entity: ind}}
}

// A StreamingValidator not built by its constructor used to panic with
// "maphash: use of uninitialized Seed" (#1047; ADR 0007: never panic). Its
// zero value now behaves as NewStreamingValidator(StreamingOptions{}).
func TestStreamingValidator_ZeroValue(t *testing.T) {
	run := func(sv *StreamingValidator) (perRecord, final []Issue, seen, used int) {
		for _, r := range zeroValueRecords() {
			perRecord = append(perRecord, sv.ValidateRecord(r)...)
		}
		return perRecord, sv.Finalize(), sv.SeenXRefCount(), sv.UsedXRefCount()
	}

	wantRecord, wantFinal, wantSeen, wantUsed := run(NewStreamingValidator(StreamingOptions{}))
	gotRecord, gotFinal, gotSeen, gotUsed := run(&StreamingValidator{})

	if len(wantRecord) == 0 || len(wantFinal) == 0 {
		t.Fatalf("fixture trips nothing: per-record %v, final %v", wantRecord, wantFinal)
	}
	if !reflect.DeepEqual(gotRecord, wantRecord) {
		t.Errorf("ValidateRecord = %v, want %v", gotRecord, wantRecord)
	}
	if !reflect.DeepEqual(gotFinal, wantFinal) {
		t.Errorf("Finalize = %v, want %v", gotFinal, wantFinal)
	}
	if gotSeen != wantSeen || gotUsed != wantUsed {
		t.Errorf("counts = %d, %d; want %d, %d", gotSeen, gotUsed, wantSeen, wantUsed)
	}
}

// Each method is safe as the first call on a zero value.
func TestStreamingValidator_ZeroValue_FirstCall(t *testing.T) {
	calls := map[string]func(*StreamingValidator){
		"Finalize":      func(sv *StreamingValidator) { sv.Finalize() },
		"Reset":         func(sv *StreamingValidator) { sv.Reset(); sv.ValidateRecord(zeroValueRecords()[0]) },
		"SeenXRefCount": func(sv *StreamingValidator) { sv.SeenXRefCount() },
		"UsedXRefCount": func(sv *StreamingValidator) { sv.UsedXRefCount() },
		"nil record":    func(sv *StreamingValidator) { sv.ValidateRecord(nil); sv.Finalize() },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			call(&StreamingValidator{})
		})
	}
}
