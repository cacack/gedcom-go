package encoder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// Issue #1016: a field the decoder read under a spelling the writer does not
// use for the output version is edited and removed in place by SyncTags,
// rather than written a second time beside the stale line.

const (
	spellingHead55  = "0 HEAD\n1 GEDC\n2 VERS 5.5\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n"
	spellingHead551 = "0 HEAD\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n"
	spellingHead70  = "0 HEAD\n1 GEDC\n2 VERS 7.0\n"
)

// TestSyncTagsAlternateSpellings enumerates every alternate spelling the
// decoder reads into a typed field -- _UID/UID on records and events,
// RELA/ROLE beneath ASSO, MEDI/TYPE beneath FORM, SNOTE/NOTE pointers, and
// FORM beside or beneath an inline link's FILE -- in each version whose
// writer uses the other, and asserts that an edit and a removal through
// SyncTags each read back as the typed field and nothing else.
// TestSpellingKeyMatchesDecoderAliases checks that the list is complete.
func TestSyncTagsAlternateSpellings(t *testing.T) {
	indi := func(doc *gedcom.Document) *gedcom.Individual { return doc.GetIndividual("@I1@") }
	uids := func(doc *gedcom.Document) any { return indi(doc).UIDs }
	eventUIDs := func(doc *gedcom.Document) any { return indi(doc).Events[0].UIDs }
	role := func(doc *gedcom.Document) any { return indi(doc).Associations[0].Role }
	notes := func(doc *gedcom.Document) any { return indi(doc).NoteXRefs }
	forms := func(doc *gedcom.Document) any {
		var out []string
		for _, f := range indi(doc).Media[0].Files {
			out = append(out, f.Form)
		}
		return out
	}
	mediaRecord := func(doc *gedcom.Document) *gedcom.MediaObject {
		media, _ := doc.GetRecord("@O1@").GetMediaObject()
		return media
	}
	recordMediaType := func(doc *gedcom.Document) any { return mediaRecord(doc).Files[0].MediaType }
	linkMediaType := func(doc *gedcom.Document) any { return indi(doc).Media[0].Files[0].MediaType }

	tests := []struct {
		name       string
		head, in   string
		field      func(*gedcom.Document) any
		edit       func(*gedcom.Document)
		wantEdit   string
		remove     func(*gedcom.Document)
		wantRemove string
	}{
		{
			name:       "7.0 record _UID",
			head:       spellingHead70,
			in:         "0 @I1@ INDI\n1 _UID abc\n1 SEX M\n",
			field:      uids,
			edit:       func(doc *gedcom.Document) { indi(doc).UIDs[0] = "zzz" },
			wantEdit:   "0 @I1@ INDI\n1 UID zzz\n1 SEX M\n",
			remove:     func(doc *gedcom.Document) { indi(doc).UIDs = nil },
			wantRemove: "0 @I1@ INDI\n1 SEX M\n",
		},
		{
			name:       "5.5.1 record UID",
			head:       spellingHead551,
			in:         "0 @I1@ INDI\n1 UID abc\n1 SEX M\n",
			field:      uids,
			edit:       func(doc *gedcom.Document) { indi(doc).UIDs[0] = "zzz" },
			wantEdit:   "0 @I1@ INDI\n1 _UID zzz\n1 SEX M\n",
			remove:     func(doc *gedcom.Document) { indi(doc).UIDs = nil },
			wantRemove: "0 @I1@ INDI\n1 SEX M\n",
		},
		{
			name:       "7.0 event _UID",
			head:       spellingHead70,
			in:         "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n2 _UID abc\n",
			field:      eventUIDs,
			edit:       func(doc *gedcom.Document) { indi(doc).Events[0].UIDs[0] = "zzz" },
			wantEdit:   "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n2 UID zzz\n",
			remove:     func(doc *gedcom.Document) { indi(doc).Events[0].UIDs = nil },
			wantRemove: "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n",
		},
		{
			name:       "5.5.1 event UID",
			head:       spellingHead551,
			in:         "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n2 UID abc\n",
			field:      eventUIDs,
			edit:       func(doc *gedcom.Document) { indi(doc).Events[0].UIDs[0] = "zzz" },
			wantEdit:   "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n2 _UID zzz\n",
			remove:     func(doc *gedcom.Document) { indi(doc).Events[0].UIDs = nil },
			wantRemove: "0 @I1@ INDI\n1 BIRT\n2 DATE 1900\n",
		},
		{
			name:       "7.0 ASSO RELA",
			head:       spellingHead70,
			in:         "0 @I1@ INDI\n1 ASSO @I2@\n2 RELA friend\n2 _X 1\n0 @I2@ INDI\n",
			field:      role,
			edit:       func(doc *gedcom.Document) { indi(doc).Associations[0].Role = "WITN" },
			wantEdit:   "0 @I1@ INDI\n1 ASSO @I2@\n2 ROLE WITN\n2 _X 1\n0 @I2@ INDI\n",
			remove:     func(doc *gedcom.Document) { indi(doc).Associations[0].Role = "" },
			wantRemove: "0 @I1@ INDI\n1 ASSO @I2@\n2 _X 1\n0 @I2@ INDI\n",
		},
		{
			name:       "5.5.1 ASSO ROLE",
			head:       spellingHead551,
			in:         "0 @I1@ INDI\n1 ASSO @I2@\n2 ROLE friend\n2 _X 1\n0 @I2@ INDI\n",
			field:      role,
			edit:       func(doc *gedcom.Document) { indi(doc).Associations[0].Role = "witness" },
			wantEdit:   "0 @I1@ INDI\n1 ASSO @I2@\n2 RELA witness\n2 _X 1\n0 @I2@ INDI\n",
			remove:     func(doc *gedcom.Document) { indi(doc).Associations[0].Role = "" },
			wantRemove: "0 @I1@ INDI\n1 ASSO @I2@\n2 _X 1\n0 @I2@ INDI\n",
		},
		{
			name:       "7.0 SNOTE naming no shared note",
			head:       spellingHead70,
			in:         "0 @I1@ INDI\n1 SNOTE @N8@\n1 SNOTE @N9@\n",
			field:      notes,
			edit:       func(doc *gedcom.Document) { indi(doc).NoteXRefs[1] = "@N7@" },
			wantEdit:   "0 @I1@ INDI\n1 SNOTE @N8@\n1 NOTE @N7@\n",
			remove:     func(doc *gedcom.Document) { indi(doc).NoteXRefs = indi(doc).NoteXRefs[1:] },
			wantRemove: "0 @I1@ INDI\n1 SNOTE @N9@\n",
		},
		{
			name:       "7.0 NOTE naming a shared note",
			head:       spellingHead70,
			in:         "0 @I1@ INDI\n1 NOTE @N1@\n1 NOTE @N2@\n0 @N1@ SNOTE One\n0 @N2@ SNOTE Two\n0 @N3@ SNOTE Three\n",
			field:      notes,
			edit:       func(doc *gedcom.Document) { indi(doc).NoteXRefs[1] = "@N3@" },
			wantEdit:   "0 @I1@ INDI\n1 NOTE @N1@\n1 SNOTE @N3@\n0 @N1@ SNOTE One\n0 @N2@ SNOTE Two\n0 @N3@ SNOTE Three\n",
			remove:     func(doc *gedcom.Document) { indi(doc).NoteXRefs = indi(doc).NoteXRefs[1:] },
			wantRemove: "0 @I1@ INDI\n1 NOTE @N2@\n0 @N1@ SNOTE One\n0 @N2@ SNOTE Two\n0 @N3@ SNOTE Three\n",
		},
		{
			name:       "5.5.1 FORM beside FILE",
			head:       spellingHead551,
			in:         "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n2 FORM jpg\n2 FILE b.jpg\n2 TITL Photos\n",
			field:      forms,
			edit:       func(doc *gedcom.Document) { indi(doc).Media[0].Files[0].Form = "png" },
			wantEdit:   "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n3 FORM png\n2 FILE b.jpg\n3 FORM jpg\n2 TITL Photos\n",
			remove:     func(doc *gedcom.Document) { indi(doc).Media[0].Files[0].Form = "" },
			wantRemove: "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n2 FILE b.jpg\n3 FORM jpg\n2 TITL Photos\n",
		},
		{
			// #1059: MEDI and TYPE beneath FORM, written TYPE in a 5.x OBJE
			// record and MEDI elsewhere.
			name:       "5.5.1 record FORM.MEDI",
			head:       spellingHead551,
			in:         "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM jpg\n3 MEDI photo\n3 _X 1\n",
			field:      recordMediaType,
			edit:       func(doc *gedcom.Document) { mediaRecord(doc).Files[0].MediaType = "book" },
			wantEdit:   "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM jpg\n3 TYPE book\n3 _X 1\n",
			remove:     func(doc *gedcom.Document) { mediaRecord(doc).Files[0].MediaType = "" },
			wantRemove: "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM jpg\n3 _X 1\n",
		},
		{
			name:       "7.0 record FORM.TYPE",
			head:       spellingHead70,
			in:         "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n3 TYPE PHOTO\n3 _X 1\n",
			field:      recordMediaType,
			edit:       func(doc *gedcom.Document) { mediaRecord(doc).Files[0].MediaType = "BOOK" },
			wantEdit:   "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n3 MEDI BOOK\n3 _X 1\n",
			remove:     func(doc *gedcom.Document) { mediaRecord(doc).Files[0].MediaType = "" },
			wantRemove: "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n3 _X 1\n",
		},
		{
			name:       "5.5.1 link FORM.TYPE",
			head:       spellingHead551,
			in:         "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n3 FORM jpg\n4 TYPE photo\n4 _X 1\n",
			field:      linkMediaType,
			edit:       func(doc *gedcom.Document) { indi(doc).Media[0].Files[0].MediaType = "book" },
			wantEdit:   "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n3 FORM jpg\n4 MEDI book\n4 _X 1\n",
			remove:     func(doc *gedcom.Document) { indi(doc).Media[0].Files[0].MediaType = "" },
			wantRemove: "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n3 FORM jpg\n4 _X 1\n",
		},
		{
			name:     "5.5 FORM beneath FILE",
			head:     spellingHead55,
			in:       "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n3 FORM jpg\n2 TITL Photo\n",
			field:    forms,
			edit:     func(doc *gedcom.Document) { indi(doc).Media[0].Files[0].Form = "png" },
			wantEdit: "0 @I1@ INDI\n1 OBJE\n2 FORM png\n2 FILE a.jpg\n2 TITL Photo\n",
			remove:   func(doc *gedcom.Document) { indi(doc).Media[0].Files[0].Form = "" },
			// A FORM with no FILE decodes as a file with no FileRef, so
			// removing the only form removes the FORM line alone.
			wantRemove: "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n2 TITL Photo\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name+"/edit", func(t *testing.T) {
			spellingCase(t, tt.head, tt.in, tt.edit, tt.field, tt.wantEdit)
		})
		t.Run(tt.name+"/remove", func(t *testing.T) {
			spellingCase(t, tt.head, tt.in, tt.remove, tt.field, tt.wantRemove)
		})
	}
}

// spellingCase decodes head+in, edits it, runs SyncTags, and checks that the
// record lines are want, that field reads back from them as edited, and that a
// second SyncTags changes nothing.
func spellingCase(t *testing.T, head, in string, edit func(*gedcom.Document), field func(*gedcom.Document) any, want string) {
	t.Helper()
	doc := decodeGEDCOM(t, head+in+"0 TRLR\n")
	edit(doc)
	syncTags(t, doc)
	out := encodeToString(t, doc)
	if got := strings.TrimSuffix(strings.TrimPrefix(out, head), "0 TRLR\n"); got != want {
		t.Errorf("after SyncTags:\n%s\nwant:\n%s", got, want)
	}
	back := decodeGEDCOM(t, out)
	if got, wantField := field(back), field(doc); !reflect.DeepEqual(got, wantField) {
		t.Errorf("reads back as %#v, want %#v", got, wantField)
	}
	syncTags(t, doc)
	if again := encodeToString(t, doc); again != out {
		t.Errorf("second SyncTags changed the output:\n%s", firstDiff(out, again))
	}
}

// TestSyncTagsSpellingScope pins where an alternate spelling is not one, and
// the FORM layouts around the edits TestSyncTagsAlternateSpellings covers.
func TestSyncTagsSpellingScope(t *testing.T) {
	tests := []struct {
		name     string
		head, in string
		edit     func(*gedcom.Document)
		want     string
	}{
		{
			// SUBN reads NOTE alone: its SNOTE is an untyped line to keep.
			name: "SUBN SNOTE is not a note",
			head: spellingHead551,
			in:   "0 @U1@ SUBN\n1 SNOTE @N1@\n1 NOTE @N2@\n",
			edit: func(doc *gedcom.Document) {
				subn, _ := doc.GetRecord("@U1@").GetSubmission()
				subn.NoteXRefs = nil
			},
			want: "0 @U1@ SUBN\n1 SNOTE @N1@\n",
		},
		{
			// An OBJE record reads SNOTE and NOTE into separate fields.
			name: "OBJE record SNOTE and NOTE are separate fields",
			head: spellingHead70,
			in: "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n1 SNOTE @N1@\n1 NOTE @N2@\n" +
				"0 @N1@ SNOTE One\n",
			edit: func(doc *gedcom.Document) {
				media, _ := doc.GetRecord("@O1@").GetMediaObject()
				media.SharedNoteXRefs = nil
			},
			want: "0 @O1@ OBJE\n1 FILE a.jpg\n2 FORM image/jpeg\n1 NOTE @N2@\n0 @N1@ SNOTE One\n",
		},
		{
			name: "file edit keeps a FORM beside FILE",
			head: spellingHead551,
			in:   "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n2 FORM jpg\n",
			edit: func(doc *gedcom.Document) {
				doc.GetIndividual("@I1@").Media[0].Files[0].FileRef = "b.jpg"
			},
			want: "0 @I1@ INDI\n1 OBJE\n2 FILE b.jpg\n2 FORM jpg\n",
		},
		{
			name: "FORM with no FILE",
			head: spellingHead551,
			in:   "0 @I1@ INDI\n1 OBJE\n2 FORM jpg\n2 TITL T\n",
			edit: func(doc *gedcom.Document) {
				doc.GetIndividual("@I1@").Media[0].Files[0].Form = "png"
			},
			want: "0 @I1@ INDI\n1 OBJE\n2 FILE\n3 FORM png\n2 TITL T\n",
		},
		{
			name: "5.5 FORM beside FILE takes the edit",
			head: spellingHead55,
			in:   "0 @I1@ INDI\n1 OBJE\n2 FORM jpg\n2 FILE a.jpg\n3 FORM gif\n",
			edit: func(doc *gedcom.Document) {
				doc.GetIndividual("@I1@").Media[0].Files[0].Form = "png"
			},
			want: "0 @I1@ INDI\n1 OBJE\n2 FORM png\n2 FILE a.jpg\n",
		},
		{
			// A moved FORM takes the lines beneath it along; a later FORM
			// beside FILE, which the decoder does not read, stays.
			name: "5.5.1 FORM beside FILE moves with its substructure",
			head: spellingHead551,
			in:   "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n2 FORM jpg\n3 _X keep\n2 FORM gif\n2 TITL T\n",
			edit: func(doc *gedcom.Document) {
				doc.GetIndividual("@I1@").Media[0].Files[0].Form = "png"
			},
			want: "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n3 FORM png\n4 _X keep\n2 FORM gif\n2 TITL T\n",
		},
		{
			name: "FORM with no FILE moves with its substructure",
			head: spellingHead551,
			in:   "0 @I1@ INDI\n1 OBJE\n2 FORM jpg\n3 _X keep\n2 TITL T\n",
			edit: func(doc *gedcom.Document) {
				doc.GetIndividual("@I1@").Media[0].Files[0].Form = "png"
			},
			want: "0 @I1@ INDI\n1 OBJE\n2 FILE\n3 FORM png\n4 _X keep\n2 TITL T\n",
		},
		{
			name: "5.5 FORM beneath FILE moves with its substructure",
			head: spellingHead55,
			in:   "0 @I1@ INDI\n1 OBJE\n2 FILE a.jpg\n3 FORM jpg\n4 _X keep\n2 TITL T\n",
			edit: func(doc *gedcom.Document) {
				doc.GetIndividual("@I1@").Media[0].Files[0].Form = "png"
			},
			want: "0 @I1@ INDI\n1 OBJE\n2 FORM png\n3 _X keep\n2 FILE a.jpg\n2 TITL T\n",
		},
		{
			// NOTE and SNOTE share one group; interleaved, an edit to one
			// inline note leaves the others, and their order, as they were.
			name: "7.0 interleaved NOTE and SNOTE",
			head: spellingHead70,
			in: "0 @I1@ INDI\n1 NOTE first\n2 _X a\n1 SNOTE @N1@\n1 NOTE second\n2 _X b\n" +
				"0 @N1@ SNOTE Shared\n",
			edit: func(doc *gedcom.Document) {
				doc.GetIndividual("@I1@").InlineNotes[1] = "changed"
			},
			want: "0 @I1@ INDI\n1 NOTE first\n2 _X a\n1 SNOTE @N1@\n1 NOTE changed\n2 _X b\n" +
				"0 @N1@ SNOTE Shared\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := decodeGEDCOM(t, tt.head+tt.in+"0 TRLR\n")
			tt.edit(doc)
			syncTags(t, doc)
			out := encodeToString(t, doc)
			if got := strings.TrimSuffix(strings.TrimPrefix(out, tt.head), "0 TRLR\n"); got != tt.want {
				t.Errorf("after SyncTags:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}
