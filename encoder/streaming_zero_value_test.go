package encoder

import (
	"errors"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// A StreamEncoder not built by its constructor has no writer. Every write,
// Flush and Close on it used to dereference the nil writer (#1082; ADR 0007:
// never panic); each now returns ErrNoWriter.
func TestStreamEncoder_ZeroValue(t *testing.T) {
	calls := map[string]func(*StreamEncoder) error{
		"WriteHeader":  func(e *StreamEncoder) error { return e.WriteHeader(&gedcom.Header{}) },
		"WriteRecord":  func(e *StreamEncoder) error { return e.WriteRecord(&gedcom.Record{}) },
		"WriteTrailer": func(e *StreamEncoder) error { return e.WriteTrailer() },
		"Flush":        func(e *StreamEncoder) error { return e.Flush() },
		"Close":        func(e *StreamEncoder) error { return e.Close() },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			var e StreamEncoder
			if err := call(&e); !errors.Is(err, ErrNoWriter) {
				t.Errorf("%s = %v, want ErrNoWriter", name, err)
			}
		})
	}
}
