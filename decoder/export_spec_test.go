package decoder

// export_spec_test.go hands the generated specification cases to
// spec_paths_test.go, which runs in package decoder_test so it can import the
// encoder, validator and converter -- each of which imports this package.

import (
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// SpecCases returns every generated case of every version the vendored tables
// cover: 7.0, 5.5 and 5.5.1.
func SpecCases(t *testing.T) []SpecCase {
	t.Helper()

	var cases []SpecCase
	for _, v := range specCaseVersions(t) {
		cases = append(cases, v.cases...)
	}
	return cases
}

// SpecTypedModel renders everything a caller can reach in doc without walking
// raw tags, as the coverage probe compares documents by.
func SpecTypedModel(doc *gedcom.Document) string {
	return specTypedModel(doc)
}
