package gedcom

import "testing"

func TestIsBirthPedigree(t *testing.T) {
	tests := map[string]bool{
		"":        true,
		"BIRTH":   true,
		"birth":   true,
		"ADOPTED": false,
		"FOSTER":  false,
		"SEALING": false,
		"OTHER":   false,
		"step":    false,
	}
	for pedi, want := range tests {
		if got := IsBirthPedigree(pedi); got != want {
			t.Errorf("IsBirthPedigree(%q) = %v, want %v", pedi, got, want)
		}
	}
}
