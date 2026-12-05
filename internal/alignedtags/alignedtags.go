// Package alignedtags reads and fills an index-aligned holder of extension
// subtags, such as gedcom.Individual.RefNumberTags (issue #1111): a
// [][]*gedcom.Tag whose entry i holds the extension subtags of element i of
// the slice it is aligned with. The holder may stop short of its slice, or be
// nil, when the later elements have none; see "Index-aligned Tags" in the
// gedcom package documentation.
package alignedtags

import "github.com/cacack/gedcom-go/v3/gedcom"

// At returns entry i of holder, or nil when holder stops short of it.
func At(holder [][]*gedcom.Tag, i int) []*gedcom.Tag {
	if i < len(holder) {
		return holder[i]
	}
	return nil
}

// Append returns holder with ext stored as the entry of element n-1 of the
// slice it is aligned with, the element just appended to a slice now n long,
// padding the entries before it with nil. With ext nil, holder is returned as
// it is, so it stays nil, or short of its slice, while the elements have none.
func Append(holder [][]*gedcom.Tag, n int, ext []*gedcom.Tag) [][]*gedcom.Tag {
	if ext == nil {
		return holder
	}
	for len(holder) < n-1 {
		holder = append(holder, nil)
	}
	return append(holder, ext)
}
