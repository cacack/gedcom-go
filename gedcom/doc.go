// Package gedcom defines the core data types for representing GEDCOM genealogy data.
//
// This package provides the fundamental structures for working with GEDCOM files,
// including individuals, families, sources, events, and other genealogical records.
// It supports GEDCOM versions 5.5, 5.5.1, and 7.0.
//
// The main entry point is the Document type, which contains a parsed GEDCOM file
// with all its records. Individual records can be accessed through helper methods
// or by using the XRefMap for cross-reference lookup.
//
// Example usage:
//
//	// After decoding a GEDCOM file
//	doc, _ := decoder.Decode(reader)
//
//	// Access individuals
//	for _, individual := range doc.Individuals() {
//	    fmt.Printf("Name: %s\n", individual.FullName())
//	}
//
//	// Lookup by cross-reference
//	person := doc.GetIndividual("@I1@")
//	if person != nil {
//	    fmt.Printf("Found: %s\n", person.FullName())
//	}
//
// # Multi-line Text
//
// A GEDCOM payload that is free text may continue onto CONT lines (and, in
// 5.5 and 5.5.1, CONC lines). The decoder folds them into the typed field:
// each CONT line is joined with "\n" and each CONC line is concatenated. So
// any free-text string field may contain "\n" — not only notes and source
// text, but also event and attribute details such as Cause and Agency, every
// PHRASE, name pieces such as [PersonalName].Given, place names, address
// lines, contact fields, UIDs and the header's free-text fields. The doc
// comment of each type names its free-text fields. The encoder writes a "\n"
// in any of them as CONT. Payloads that are not free text (dates, ages,
// times, enumerations, languages, media types and pointers) are read from
// their own line. FEATURES.md, under "Multi-line Text", lists every tag this
// covers.
package gedcom
