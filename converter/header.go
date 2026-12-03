package converter

import (
	"slices"

	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/internal/gedcvers"
	"github.com/cacack/gedcom-go/v3/internal/headergrammar"
)

// transformHeader updates the header for the target version.
func transformHeader(doc *gedcom.Document, targetVersion gedcom.Version, report *gedcom.ConversionReport) {
	if doc.Header == nil {
		doc.Header = &gedcom.Header{}
	}

	switch targetVersion {
	case gedcom.Version70:
		upgradeHeaderTo70(doc.Header, report)
	case gedcom.Version55, gedcom.Version551:
		downgradeHeaderFrom70(doc.Header, targetVersion, report)
	}

	updateEncoding(doc.Header, targetVersion, report)
	updateVersionTag(doc.Header, targetVersion)

	// GEDC.FORM is required by 5.5 and 5.5.1. upgradeHeaderTo70 strips it on
	// the way up; without this a downgrade never put it back (issue #465).
	if headergrammar.RequiresGEDCForm(targetVersion) && addGEDCForm(doc.Header) {
		report.AddTransformation(gedcom.Transformation{
			Type:        "GEDC_FORM_ADDED",
			Description: "Added GEDC.FORM " + headergrammar.GEDCForm + " (required by GEDCOM " + targetVersion.String() + ")",
			Count:       1,
		})
	}

	// The steps above add structures (GEDC, CHAR, FORM) at the end, and the
	// source's order was its own version's grammar, not the target's -- a 5.x
	// header puts GEDC eighth where 7.0 requires it first. A conversion
	// rewrites the header for the target version, so it takes the target's
	// order too. A same-version encode never comes through here, so its
	// byte-identical round trip is untouched.
	doc.Header.Tags = headergrammar.Sort(doc.Header.Tags, targetVersion)
}

// addGEDCForm adds "2 FORM LINEAGE-LINKED" under GEDC, after VERS as the 5.x
// grammar orders them, reporting whether it had to. A FORM already there is
// kept as it is. It runs after updateVersionTag, which guarantees the GEDC and
// VERS of any header that has raw tags.
func addGEDCForm(header *gedcom.Header) bool {
	if len(header.Tags) == 0 {
		// Written from the typed fields; the encoder adds FORM there.
		return false
	}

	inGEDC := false
	insertAt := -1

	for i, tag := range header.Tags {
		if tag == nil {
			continue
		}
		if tag.Level <= 1 {
			if inGEDC {
				break // left the GEDC structure without finding FORM
			}
			inGEDC = tag.Level == 1 && tag.Tag == "GEDC"
			if inGEDC {
				insertAt = i + 1
			}
			continue
		}
		if !inGEDC || tag.Level != 2 {
			continue
		}
		switch tag.Tag {
		case "FORM":
			return false
		case "VERS":
			insertAt = i + 1
		}
	}

	if insertAt < 0 {
		return false
	}
	header.Tags = slices.Insert(header.Tags, insertAt,
		&gedcom.Tag{Level: 2, Tag: "FORM", Value: headergrammar.GEDCForm})
	return true
}

// gedcNeedsVers reports whether the raw header tags have a level-1 GEDC whose
// VERS the same-version path must write: none under it (#615), or one holding
// a vendor spelling such as 5.51 that is read as the version it means but is
// not a conforming version string (#741). A header with no GEDC at all is not
// reported: on the same-version path there is no structure to complete.
func gedcNeedsVers(header *gedcom.Header) bool {
	if header == nil {
		return false
	}
	inGEDC, hasGEDC := false, false
	for _, tag := range header.Tags {
		if tag == nil {
			continue
		}
		if tag.Level <= 1 {
			inGEDC = tag.Level == 1 && tag.Tag == "GEDC"
			hasGEDC = hasGEDC || inGEDC
			continue
		}
		if inGEDC && tag.Level == 2 && tag.Tag == "VERS" {
			return gedcvers.Resolve(tag.Value).Normalized
		}
	}
	return hasGEDC
}

// updateVersionTag rewrites GEDC.VERS in the raw header tags to the target
// version.
//
// The typed Header.Version is set by the caller, but the encoder writes a
// decoded document's header from Header.Tags -- so leaving the tag alone would
// emit a converted document still declaring its source version. Conversion owns
// the version change, so it owns the tag that states it.
//
// VERS is matched under GEDC only: it also appears under SOUR as the source
// system's own version, which a conversion must not touch.
//
// encoder.writeHeaderTags walks the same structure for its TargetVersion
// override, and gedcNeedsVers decides whether the same-version path calls this;
// all three must agree on what "inside GEDC" means. The encoder's walk is
// deliberately not shared -- see the note there -- so a change to any of them
// should be checked against the others.
func updateVersionTag(header *gedcom.Header, targetVersion gedcom.Version) {
	// Nothing to keep in sync: a header with no raw tags is written from the
	// typed fields, which the caller already set.
	if len(header.Tags) == 0 {
		return
	}

	inGEDC := false
	updated := false
	gedcIndex := -1

	for i, tag := range header.Tags {
		// A nil tag has no level to read; it also cannot open or close a GEDC
		// structure, so the surrounding context carries across it unchanged.
		if tag == nil {
			continue
		}

		if tag.Level <= 1 {
			inGEDC = tag.Level == 1 && tag.Tag == "GEDC"
			if inGEDC && gedcIndex < 0 {
				gedcIndex = i
			}
		}

		if inGEDC && tag.Level == 2 && tag.Tag == "VERS" {
			tag.Value = targetVersion.String()
			updated = true
		}
	}

	if updated {
		return
	}

	vers := &gedcom.Tag{Level: 2, Tag: "VERS", Value: targetVersion.String()}

	// GEDC without VERS is common in sloppy exports. VERS goes under the GEDC
	// already there, first among its children, so the header keeps a single
	// GEDC and whatever else it carried (FORM, for 5.x targets).
	if gedcIndex >= 0 {
		header.Tags = slices.Insert(header.Tags, gedcIndex+1, vers)
		return
	}

	// Some 5.5 files carry no GEDC block at all (royal92.ged is one). A
	// conversion has to leave the target version stated somewhere the encoder
	// will write it, so the structure is added rather than assumed. It is
	// appended here and moved to its grammar position by transformHeader.
	header.Tags = append(header.Tags,
		&gedcom.Tag{Level: 1, Tag: "GEDC"},
		vers,
	)
}

// upgradeHeaderTo70 prepares the header for GEDCOM 7.0.
func upgradeHeaderTo70(header *gedcom.Header, report *gedcom.ConversionReport) {
	// GEDCOM 7.0 requires UTF-8 encoding
	if header.Encoding != gedcom.EncodingUTF8 {
		oldEncoding := header.Encoding
		header.Encoding = gedcom.EncodingUTF8
		report.AddTransformation(gedcom.Transformation{
			Type:        "ENCODING_UPDATED",
			Description: "Updated encoding to UTF-8 (required for GEDCOM 7.0)",
			Count:       1,
			Details:     []string{"From: " + string(oldEncoding), "To: UTF-8"},
		})
	}

	// GEDC.FORM ("2 FORM LINEAGE-LINKED") is a 5.5.x structure that 7.0
	// removed. The old encoder never wrote it, so an upgraded document lost it
	// silently; now the tag would be carried into 7.0 output that a strict 7.0
	// validator rejects. CHAR is the same story and is handled by updateCharTag.
	if removeGEDCForm(header) {
		report.AddTransformation(gedcom.Transformation{
			Type:        "GEDC_FORM_REMOVED",
			Description: "Removed GEDC.FORM (not a structure in GEDCOM 7.0)",
			Count:       1,
		})
	}

	// Note: SCHMA is only required if there are extension tags.
	// Future enhancement could analyze for custom tags and add SCHMA as needed.
	_ = hasHeaderTag(header.Tags, "SCHMA") // Used in potential future enhancements
}

// removeGEDCForm drops the FORM subtag of GEDC and its subtree, reporting
// whether it was there. encoder.withoutGEDCForm drops the same lines from a
// header retargeted to 7.0; change one, check the other.
// FORM is matched under GEDC specifically: PLAC.FORM is a different structure
// and remains valid in 7.0.
func removeGEDCForm(header *gedcom.Header) bool {
	inGEDC := false
	inForm := false
	var kept []*gedcom.Tag
	removed := false

	for _, tag := range header.Tags {
		if tag == nil {
			kept = append(kept, tag)
			continue
		}
		if tag.Level <= 1 {
			inGEDC = tag.Level == 1 && tag.Tag == "GEDC"
		}
		if tag.Level <= 2 {
			inForm = inGEDC && tag.Level == 2 && tag.Tag == "FORM"
		}
		if inForm {
			// FORM and its subtree: a 5.5.5 header's "3 VERS 5.5.5" left
			// behind would read as a VERS under GEDC.VERS.
			removed = true
			continue
		}
		kept = append(kept, tag)
	}

	if removed {
		header.Tags = kept
	}
	return removed
}

// hasHeaderTag reports whether a level-1 header structure is present.
func hasHeaderTag(tags []*gedcom.Tag, name string) bool {
	for _, tag := range tags {
		if tag != nil && tag.Level <= 1 && tag.Tag == name {
			return true
		}
	}
	return false
}

// downgradeHeaderFrom70 prepares the header for GEDCOM 5.x from 7.0.
func downgradeHeaderFrom70(header *gedcom.Header, targetVersion gedcom.Version, report *gedcom.ConversionReport) {
	// Remove the SCHMA structure (not supported in 5.x).
	//
	// Header.Tags is a flat, level-encoded list, so dropping the SCHMA line
	// alone left its "2 TAG _SKYPEID ..." children behind. That was invisible
	// while the encoder discarded header tags; now they would be written out,
	// re-parenting under whichever level-1 structure preceded them -- maximal70
	// downgraded put its URI declarations under HEAD.NOTE, which is not a
	// structure in any version. removeHeaderTag takes the subtree.
	schmaRemoved := hasHeaderTag(header.Tags, "SCHMA")

	if schmaRemoved {
		reason := "SCHMA tag not supported in GEDCOM " + targetVersion.String()
		var removed [][]*gedcom.Tag
		header.Tags, removed = takeHeaderTag(header.Tags, "SCHMA")
		report.AddTransformation(gedcom.Transformation{
			Type:        "SCHMA_REMOVED",
			Description: "Removed SCHMA tag (not supported in GEDCOM 5.x)",
			Count:       1,
		})
		report.AddDataLoss(gedcom.DataLossItem{
			Feature: "SCHMA schema definitions",
			Reason:  reason,
		})
		for _, lines := range removed {
			b := removedBlock{path: []string{"SCHMA"}, lines: lines}
			report.AddDropped(b.droppedNote("HEAD", "", "SCHMA", reason))
		}
	}
}

// updateEncoding sets the appropriate encoding for the target version.
//
// The typed field and the raw CHAR tag are both updated, for the reason given
// on updateVersionTag: the encoder writes a decoded document's header from
// Header.Tags, so a typed field the tags contradict never reaches the output.
// CHAR differs from VERS in that its very presence is version-dependent -- 5.5
// and 5.5.1 require the line, 7.0 removed it -- so conversion has to add and
// remove it, not only rewrite its value.
//
// GEDCOM 5.5's CHARACTER_SET is ANSEL, UNICODE or ASCII, but the encoder
// writes UTF-8 and declares it, as 5.5.1 does and 5.5 readers in practice
// accept; declaring UNICODE (read as UTF-16) or ANSEL would misdescribe the
// file. A conversion to 5.5 reports that CHAR as a Preserved note.
func updateEncoding(header *gedcom.Header, targetVersion gedcom.Version, report *gedcom.ConversionReport) {
	switch targetVersion {
	case gedcom.Version70:
		// GEDCOM 7.0 is always UTF-8 (already handled in upgradeHeaderTo70)
		header.Encoding = gedcom.EncodingUTF8
	case gedcom.Version551:
		// GEDCOM 5.5.1 supports UTF-8 (preferred) or ANSEL
		if header.Encoding == "" {
			header.Encoding = gedcom.EncodingUTF8
		}
	case gedcom.Version55:
		// GEDCOM 5.5 typically uses ANSEL, but UTF-8 via UNICODE is possible
		if header.Encoding == "" {
			header.Encoding = gedcom.EncodingANSEL
		}
		report.AddPreserved(gedcom.ConversionNote{
			Path:     BuildPath("Header", "CHAR"),
			Original: string(gedcom.EncodingUTF8),
			Result:   string(gedcom.EncodingUTF8),
			Reason:   "The output is UTF-8 and declares it; GEDCOM 5.5 defines no UTF-8 CHAR value, so this is not valid 5.5",
		})
	}

	updateCharTag(header, targetVersion)
}

// updateCharTag brings the raw CHAR tag into line with the target version:
// present for 5.5 and 5.5.1, absent for 7.0.
//
// Without this, converting a 7.0 document down to 5.x produced a file with no
// CHAR line at all -- 7.0 headers carry no CHAR tag to rewrite, and the encoder
// preserves what the tags say rather than what the typed field says. The
// document looked correct in memory, so conversion-time validation saw nothing
// wrong; only the encoded file was invalid.
//
// The value written is the encoder's, not header.Encoding: Encode always emits
// UTF-8 and declares that, so a tag claiming ANSEL here would be overridden at
// write time anyway. Keeping them consistent avoids a header that says one
// thing in the tag and another in the file.
func updateCharTag(header *gedcom.Header, targetVersion gedcom.Version) {
	if len(header.Tags) == 0 {
		// Written from the typed fields, which are already set.
		return
	}

	if targetVersion == gedcom.Version70 {
		header.Tags = removeHeaderTag(header.Tags, "CHAR")
		return
	}

	for _, tag := range header.Tags {
		if tag != nil && tag.Level == 1 && tag.Tag == "CHAR" {
			tag.Value = string(gedcom.EncodingUTF8)
			return
		}
	}

	// Appended here; transformHeader moves it to its grammar position.
	header.Tags = append(header.Tags,
		&gedcom.Tag{Level: 1, Tag: "CHAR", Value: string(gedcom.EncodingUTF8)},
	)
}

// removeHeaderTag drops a level-1 header structure and everything subordinate
// to it. Removing the parent alone would leave its children orphaned at a level
// the output no longer explains.
func removeHeaderTag(tags []*gedcom.Tag, name string) []*gedcom.Tag {
	kept, _ := takeHeaderTag(tags, name)
	return kept
}

// takeHeaderTag is removeHeaderTag that also returns the lines of each
// structure it removed, in document order.
func takeHeaderTag(tags []*gedcom.Tag, name string) (kept []*gedcom.Tag, removed [][]*gedcom.Tag) {
	skipping := false

	for _, tag := range tags {
		if tag == nil {
			kept = append(kept, tag)
			continue
		}
		// Level <= 1 rather than == 1: a hand-built header may leave Level
		// unset on its top-level structures, and dropping SCHMA for such a
		// document worked before the removal became subtree-aware.
		if tag.Level <= 1 {
			skipping = tag.Tag == name
			if skipping {
				removed = append(removed, nil)
			}
		}
		if skipping {
			removed[len(removed)-1] = append(removed[len(removed)-1], tag)
			continue
		}
		kept = append(kept, tag)
	}

	return kept, removed
}
