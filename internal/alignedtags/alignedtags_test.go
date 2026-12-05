package alignedtags

import (
	"reflect"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

func TestAt(t *testing.T) {
	a := []*gedcom.Tag{{Level: 1, Tag: "_A"}}
	holder := [][]*gedcom.Tag{nil, a}
	for i, want := range [][]*gedcom.Tag{nil, a, nil} {
		if got := At(holder, i); !reflect.DeepEqual(got, want) {
			t.Errorf("At(holder, %d) = %v, want %v", i, got, want)
		}
	}
	if got := At(nil, 0); got != nil {
		t.Errorf("At(nil, 0) = %v, want nil", got)
	}
}

func TestAppend(t *testing.T) {
	a := []*gedcom.Tag{{Level: 1, Tag: "_A"}}
	b := []*gedcom.Tag{{Level: 1, Tag: "_B"}}

	var holder [][]*gedcom.Tag
	holder = Append(holder, 1, nil) // element 0 has none
	if holder != nil {
		t.Fatalf("Append with no tags = %v, want nil", holder)
	}
	holder = Append(holder, 2, a) // element 1
	holder = Append(holder, 3, nil)
	holder = Append(holder, 4, b) // element 3
	want := [][]*gedcom.Tag{nil, a, nil, b}
	if !reflect.DeepEqual(holder, want) {
		t.Errorf("holder = %v, want %v", holder, want)
	}
}
