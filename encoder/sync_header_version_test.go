package encoder

import (
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
)

// undetectedVersionDoc has a header whose VERS the decoder does not
// recognize, so it takes its version, 7.0, from the 7.0-only SCHMA record,
// which SyncTags does not sync (#1018). The note's "@@" reads differently
// under 7.0 and 5.5, the version the other records alone give.
const undetectedVersionDoc = "0 HEAD\n1 GEDC\n2 VERS 5.6\n2 FORM LINEAGE-LINKED\n" +
	"0 @X@ SCHMA\n" +
	"0 @I1@ INDI\n1 NAME John /Doe/\n1 NOTE a@@b\n" +
	"0 TRLR\n"

// TestSyncTagsNoOpKeepsUndetectedVersionHeader checks that with no typed
// edit SyncTags leaves such a document as it was, VERS and FORM included.
func TestSyncTagsNoOpKeepsUndetectedVersionHeader(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader(undetectedVersionDoc))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	before := encodeToString(t, doc)
	syncTags(t, doc)
	if after := encodeToString(t, doc); after != before {
		t.Errorf("no-op SyncTags changed the output:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// TestSyncTagsCarriesVersionEditOnUndetectedHeader checks that an edit to
// Header.Version on such a document still reaches GEDC.VERS.
func TestSyncTagsCarriesVersionEditOnUndetectedHeader(t *testing.T) {
	doc, err := decoder.Decode(strings.NewReader(undetectedVersionDoc))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	doc.Header.Version = gedcom.Version551
	syncTags(t, doc)
	if out := encodeToString(t, doc); !strings.Contains(out, "1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n") {
		t.Errorf("Version edit not written:\n%s", out)
	}
}
