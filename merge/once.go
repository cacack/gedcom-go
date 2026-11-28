package merge

//go:generate go run ../internal/cmd/genonce

import "github.com/cacack/gedcom-go/v3/gedcom"

// onceTable is, for one GEDCOM version (once_gen.go, generated from the
// cardinalities vendored under testdata/spec), what each record type, by
// its level-0 tag, allows at most once. A tag the version does not define
// at a place, such as a vendor tag, may repeat there.
type onceTable map[string]onceRecord

// onceRecord is what one record type allows at most once.
type onceRecord struct {
	// tags is the level-1 tags the record may hold at most once, sorted.
	tags []string
	// children maps a level-1 tag to the tags directly under it that it
	// may hold at most once, sorted.
	children map[string][]string
}

var onceTables = map[gedcom.Version]onceTable{
	gedcom.Version55:  once55,
	gedcom.Version551: once551,
	gedcom.Version70:  once70,
}

// onceIn returns the tags pick finds in the once table of the version h
// declares, else of the version the decoder detected, else the tags pick
// finds in every version's table, so that a document with neither is held
// only to what every version allows once.
func onceIn(h *gedcom.Header, pick func(onceTable) []string) map[string]bool {
	once := map[string]bool{}
	if h != nil {
		for _, v := range []gedcom.Version{h.DeclaredVersion, h.Version} {
			if t, ok := onceTables[v]; ok {
				for _, tag := range pick(t) {
					once[tag] = true
				}
				return once
			}
		}
	}
	count := map[string]int{}
	for _, t := range onceTables {
		for _, tag := range pick(t) {
			count[tag]++
		}
	}
	for tag, n := range count {
		once[tag] = n == len(onceTables)
	}
	return once
}
