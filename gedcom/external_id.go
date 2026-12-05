package gedcom

// ExternalID represents an external identifier (GEDCOM 7.0 EXID tag).
// Links a record to an external system like FamilySearch, Ancestry, etc.
//
// GEDCOM 7.0 structure:
//
//	n EXID <Text>
//	  +1 TYPE <URI>
//
// Example:
//
//	1 EXID 9876543210
//	  2 TYPE http://www.familysearch.org/ark
//
// Value is free text and may contain "\n", where the file continued the
// value on a CONT line; see "Multi-line Text" in the package documentation
// and FEATURES.md.
type ExternalID struct {
	// Value is the external identifier string
	Value string `json:",omitempty"`

	// Type is the URI identifying the external system (from TYPE subordinate)
	Type string `json:",omitempty"`
}
