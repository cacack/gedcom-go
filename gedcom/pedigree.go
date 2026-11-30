package gedcom

import "strings"

// IsBirthPedigree reports whether a FAMC link's pedigree (FamilyLink.Pedigree
// or ParentLink.Pedigree) makes the family's parents the child's birth
// parents: true for BIRTH in any case or for no PEDI at all, false for
// ADOPTED, FOSTER, SEALING, OTHER and any other value.
func IsBirthPedigree(pedigree string) bool {
	return pedigree == "" || strings.EqualFold(pedigree, "BIRTH")
}
