package gedcom

import "testing"

// mustBeComparable compiles only for a type comparable with ==.
func mustBeComparable[T comparable]() {}

// TestIndexAlignedElementsStayComparable pins that every type whose extension
// subtags live in an index-aligned holder on its owner, rather than in a Tags
// field of its own, stays comparable with ==: a slice field would end that, a
// breaking change. The test fails to compile if one stops being comparable.
// Ref: Issue #1111
func TestIndexAlignedElementsStayComparable(t *testing.T) {
	mustBeComparable[Transliteration]()
	mustBeComparable[NameVariation]()
	mustBeComparable[PlaceTranslation]()
	mustBeComparable[PlaceVariation]()
	mustBeComparable[Coordinates]()
	mustBeComparable[ExternalID]()
	mustBeComparable[SharedNoteTranslation]()
	mustBeComparable[CropRegion]()
	mustBeComparable[Alias]()
	mustBeComparable[RefNumber]()
	mustBeComparable[MediaTranslation]()
	mustBeComparable[SourceDataEvent]()
	mustBeComparable[CallNumber]()
	mustBeComparable[SourceText]()
}
