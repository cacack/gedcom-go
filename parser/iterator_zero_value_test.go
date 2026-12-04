package parser

import (
	"errors"
	"testing"
)

// Readers not built by their constructors have no reader. Next on a zero
// RecordIterator used to dereference the nil scanner, and a LazyParser with no
// reader panicked wherever it read (#1082; ADR 0007: never panic). Each now
// reports ErrNoReader.
func TestRecordIterator_ZeroValue(t *testing.T) {
	var it RecordIterator
	if it.Next() {
		t.Fatal("Next on a zero RecordIterator = true")
	}
	if !errors.Is(it.Err(), ErrNoReader) {
		t.Errorf("Err = %v, want ErrNoReader", it.Err())
	}
	if it.Record() != nil {
		t.Errorf("Record = %v, want nil", it.Record())
	}
}

func TestRecordIteratorWithOffset_ZeroValue(t *testing.T) {
	var it RecordIteratorWithOffset
	if it.Next() {
		t.Fatal("Next on a zero RecordIteratorWithOffset = true")
	}
	if !errors.Is(it.Err(), ErrNoReader) {
		t.Errorf("Err = %v, want ErrNoReader", it.Err())
	}
}

func TestLazyParser_NoReader(t *testing.T) {
	seqErr := func(seq func(func(*RawRecord, error) bool)) error {
		var last error
		for _, err := range seq {
			last = err
		}
		return last
	}
	iterErr := func(it *RecordIterator, err error) error {
		if err != nil {
			return err
		}
		for it.Next() {
		}
		return it.Err()
	}
	// An index lets FindRecord reach the read; without one it reports ErrNoIndex.
	indexed := func() *LazyParser {
		idx := NewRecordIndex()
		idx.entries["@I1@"] = IndexEntry{XRef: "@I1@", Type: "INDI", ByteOffset: 0, ByteLength: 10}
		return &LazyParser{index: idx}
	}

	calls := map[string]func() error{
		"BuildIndex":  func() error { return (&LazyParser{}).BuildIndex() },
		"Iterate":     func() error { return iterErr((&LazyParser{}).Iterate(), nil) },
		"IterateFrom": func() error { return iterErr((&LazyParser{}).IterateFrom(0)) },
		"IterateAll":  func() error { return iterErr((&LazyParser{}).IterateAll()) },
		"Records":     func() error { return seqErr((&LazyParser{}).Records()) },
		"RecordsFrom": func() error { return seqErr((&LazyParser{}).RecordsFrom(0)) },
		"AllRecords":  func() error { return seqErr((&LazyParser{}).AllRecords()) },
		"NewLazyParser(nil)": func() error {
			return NewLazyParser(nil).BuildIndex()
		},
		"FindRecord": func() error {
			_, err := indexed().FindRecord("@I1@")
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); !errors.Is(err, ErrNoReader) {
				t.Errorf("%s = %v, want ErrNoReader", name, err)
			}
		})
	}
}
