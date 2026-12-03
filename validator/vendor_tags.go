// vendor_tags.go provides pre-built tag registries for common genealogy software vendors.
//
// These registries provide out-of-the-box validation for the most common vendor-specific
// GEDCOM extensions, saving users from having to define these tags themselves.
//
// # Usage
//
// Use a vendor-specific registry:
//
//	registry := validator.AncestryRegistry()
//	tv := validator.NewTagValidator(registry, true)
//	issues := tv.Validate(doc)
//
// Or use a combined registry with all vendors:
//
//	registry := validator.DefaultVendorRegistry()
//	tv := validator.NewTagValidator(registry, true)
//	issues := tv.Validate(doc)
//
// Select registry based on detected vendor:
//
//	registry := validator.RegistryForVendor(doc.Vendor)
//	tv := validator.NewTagValidator(registry, true)

package validator

import "github.com/cacack/gedcom-go/v3/gedcom"

// AncestryRegistry returns a TagRegistry containing common Ancestry.com custom tags.
//
// Ancestry.com (and FamilyTreeMaker) use various custom tags to track proprietary
// identifiers and metadata. This registry covers the most commonly encountered tags.
func AncestryRegistry() *TagRegistry {
	r := NewTagRegistry()

	// _APID - Ancestry Permanent ID
	// Format: "database_id,record_id" (e.g., "7602,2771226")
	// Used to link source citations back to specific records in Ancestry databases
	_ = r.Register("_APID", TagDefinition{
		Tag:            "_APID",
		AllowedParents: []string{"SOUR"},
		Description:    "Ancestry Permanent ID linking to database record (format: database_id,record_id)",
	})

	// _TREE - Ancestry tree reference
	// Found in the header, references the Ancestry tree the GEDCOM was exported from
	_ = r.Register("_TREE", TagDefinition{
		Tag:            "_TREE",
		AllowedParents: []string{"HEAD"},
		Description:    "Ancestry tree reference identifier",
	})

	// _MILT - Military service
	// Used to record military service information for individuals
	_ = r.Register("_MILT", TagDefinition{
		Tag:            "_MILT",
		AllowedParents: []string{"INDI"},
		Description:    "Military service record",
	})

	// _DEST - Destination
	// Used as a subordinate to emigration/immigration events; Family Tree
	// Maker also writes it directly under INDI (#1077)
	_ = r.Register("_DEST", TagDefinition{
		Tag:            "_DEST",
		AllowedParents: []string{"INDI", "EMIG", "IMMI"},
		Description:    "Destination location for an individual or an emigration/immigration event",
	})

	// _PRIM - Primary flag
	// Indicates whether a media object is the primary/preferred one
	_ = r.Register("_PRIM", TagDefinition{
		Tag:            "_PRIM",
		AllowedParents: []string{"OBJE"},
		ValuePattern:   YesNoPattern,
		Description:    "Primary flag for photos (Y/N)",
	})

	// _PHOTO - Photo indicator
	// Indicates individual has an associated photo
	_ = r.Register("_PHOTO", TagDefinition{
		Tag:            "_PHOTO",
		AllowedParents: []string{"INDI"},
		Description:    "Photo indicator for individual",
	})

	// Tags seen in the Ancestry and Family Tree Maker exports under testdata
	// (#1033). A tag whose parents vary is not restricted.
	_ = r.RegisterBatch(map[string]TagDefinition{
		// Media object metadata written by Ancestry
		"_OID":   {Description: "Ancestry object identifier (GUID)"},
		"_CREA":  {AllowedParents: []string{"OBJE"}, Description: "Media object creation timestamp"},
		"_USER":  {Description: "Encoded identifier of the user who added the media object"},
		"_ENCR":  {AllowedParents: []string{"_USER"}, Description: "Flag that the _USER value is encrypted"},
		"_CLON":  {AllowedParents: []string{"OBJE"}, Description: "Source of a media object cloned from another tree"},
		"_TID":   {AllowedParents: []string{"_CLON"}, Description: "Ancestry tree ID of a cloned media object"},
		"_PID":   {AllowedParents: []string{"_CLON"}, Description: "Ancestry person ID of a cloned media object"},
		"_DATE":  {Description: "Timestamp, such as when a media object was cloned or attached"},
		"_ORIG":  {Description: "Origin: of a media object (OBJE) or an individual (INDI fact)"},
		"_URL":   {AllowedParents: []string{"_ORIG"}, Description: "URL of a media object's origin"},
		"_MSER":  {AllowedParents: []string{"OBJE"}, Description: "Media service link"},
		"_LKID":  {AllowedParents: []string{"_MSER"}, Description: "Media service link identifier"},
		"_ATL":   {AllowedParents: []string{"OBJE"}, ValuePattern: YesNoPattern, Description: "Media object attached to the tree (Y/N)"},
		"_MTYPE": {AllowedParents: []string{"FORM"}, Description: "Media category, such as portrait"},
		"_STYPE": {AllowedParents: []string{"FORM"}, Description: "Stored file type"},
		"_SIZE":  {AllowedParents: []string{"FORM"}, Description: "File size in bytes"},
		"_WDTH":  {AllowedParents: []string{"FORM"}, Description: "Image width in pixels"},
		"_HGHT":  {AllowedParents: []string{"FORM"}, Description: "Image height in pixels"},
		"_TEXT":  {Description: "Text, such as attached to a media file"},
		// Citation detail
		"_HPID": {AllowedParents: []string{"SOUR"}, Description: "Ancestry record ID of the husband in a family citation"},
		"_WPID": {AllowedParents: []string{"SOUR"}, Description: "Ancestry record ID of the wife in a family citation"},
		"_LINK": {AllowedParents: []string{"SOUR"}, Description: "Web link for a source citation"},
		"_JUST": {AllowedParents: []string{"SOUR"}, Description: "Justification for a source citation"},
		"_ABBR": {AllowedParents: []string{"SOUR"}, Description: "Short form of a source's citation"},
		"_FOOT": {AllowedParents: []string{"SOUR"}, Description: "Footnote form of a source's citation"},
		// Family Tree Maker facts
		"_CIRC":   {AllowedParents: []string{"INDI"}, Description: "Circumcision"},
		"_DCAUSE": {AllowedParents: []string{"INDI"}, Description: "Cause of death"},
		"_DEG":    {AllowedParents: []string{"INDI"}, Description: "Degree"},
		"_DNA":    {AllowedParents: []string{"INDI"}, Description: "DNA marker"},
		"_ELEC":   {AllowedParents: []string{"INDI"}, Description: "Elected office"},
		"_EMPLOY": {AllowedParents: []string{"INDI"}, Description: "Employment"},
		"_EXCM":   {AllowedParents: []string{"INDI"}, Description: "Excommunication"},
		"_FUN":    {AllowedParents: []string{"INDI"}, Description: "Funeral"},
		"_HEIG":   {AllowedParents: []string{"INDI"}, Description: "Height"},
		"_INIT":   {AllowedParents: []string{"INDI"}, Description: "Initiatory (LDS)"},
		"_MDCL":   {AllowedParents: []string{"INDI"}, Description: "Medical condition"},
		"_MILTID": {AllowedParents: []string{"INDI"}, Description: "Military serial number"},
		"_MISN":   {AllowedParents: []string{"INDI"}, Description: "Mission (LDS)"},
		"_NAMS":   {AllowedParents: []string{"INDI"}, Description: "Namesake"},
		"_ORDI":   {AllowedParents: []string{"INDI"}, Description: "Ordinance"},
		"_WEIG":   {AllowedParents: []string{"INDI"}, Description: "Weight"},
		"_SEPR":   {AllowedParents: []string{"FAM"}, Description: "Separation"},
	})

	registerDecoderTags(r)
	return r
}

// MyHeritageRegistry returns a TagRegistry containing common MyHeritage
// custom tags, as seen in the MyHeritage exports under testdata.
func MyHeritageRegistry() *TagRegistry {
	r := NewTagRegistry()

	_ = r.RegisterBatch(map[string]TagDefinition{
		"_MHID":      {Description: "MyHeritage identifier of a record or event"},
		"_MHPID":     {AllowedParents: []string{"INDI"}, Description: "MyHeritage person identifier"},
		"_MHSID":     {AllowedParents: []string{"SOUR"}, Description: "MyHeritage source identifier"},
		"_MHTAG":     {AllowedParents: []string{"INDI"}, Description: "MyHeritage tag"},
		"_PHOTO":     {AllowedParents: []string{"INDI"}, Description: "Pointer to the individual's photo"},
		"_PHOTO_RIN": {AllowedParents: []string{"OBJE"}, Description: "Record number of a photo"},
		"_UPD":       {Description: "Last-updated timestamp"},
		"_USERNAME":  {AllowedParents: []string{"_PUBLISH"}, Description: "MyHeritage user name in the _PUBLISH record"},
		"_DISABLED":  {AllowedParents: []string{"_PUBLISH"}, ValuePattern: YesNoPattern, Description: "Publishing disabled (Y/N)"},
	})

	registerDecoderTags(r)
	return r
}

// registerDecoderTags adds the extension tags the decoder reads into typed
// fields that many vendors write, so every vendor registry knows them (#1033).
// The decoder's vendor-specific tags (_APID and _TREE from Ancestry, _FSFTID
// from FamilySearch) stay in their own vendor's registry. A tag the vendor
// registry already defines keeps its definition.
func registerDecoderTags(r *TagRegistry) {
	for tag, def := range map[string]TagDefinition{
		"_UID":   {Description: "Unique identifier (read into the typed UID field)"},
		"_MARNM": {AllowedParents: []string{"NAME"}, Description: "Married name"},
		"_FREL":  {AllowedParents: []string{"CHIL"}, Description: "Child's relationship to the father"},
		"_MREL":  {AllowedParents: []string{"CHIL"}, Description: "Child's relationship to the mother"},
	} {
		if !r.IsKnown(tag) {
			_ = r.Register(tag, def)
		}
	}
}

// FamilySearchRegistry returns a TagRegistry containing common FamilySearch custom tags.
//
// FamilySearch uses custom tags to link GEDCOM data back to their Family Tree
// and to record LDS-specific ordinance information.
func FamilySearchRegistry() *TagRegistry {
	r := NewTagRegistry()

	// _FSFTID - FamilySearch Family Tree ID
	// Alphanumeric identifier like "KWCJ-QN7" linking to a person in FamilySearch
	_ = r.Register("_FSFTID", TagDefinition{
		Tag:            "_FSFTID",
		AllowedParents: []string{"INDI"},
		Description:    "FamilySearch Family Tree ID (e.g., KWCJ-QN7)",
	})

	// _FSORD - FamilySearch ordinance
	// Used to record FamilySearch-specific ordinance information
	_ = r.Register("_FSORD", TagDefinition{
		Tag:            "_FSORD",
		AllowedParents: []string{"INDI"},
		Description:    "FamilySearch ordinance information",
	})

	// _FSTAG - FamilySearch tag
	// General-purpose tag used by FamilySearch for various metadata
	_ = r.Register("_FSTAG", TagDefinition{
		Tag:            "_FSTAG",
		AllowedParents: []string{}, // Empty = allowed anywhere
		Description:    "FamilySearch general-purpose tag",
	})

	registerDecoderTags(r)
	return r
}

// RootsMagicRegistry returns a TagRegistry containing common RootsMagic custom tags.
//
// RootsMagic uses various custom tags for features like sort dates, templates,
// and primary indicators.
func RootsMagicRegistry() *TagRegistry {
	r := NewTagRegistry()

	// _PRIM - Primary indicator
	// RootsMagic uses this for various "primary" designations
	// Note: More permissive AllowedParents than Ancestry's _PRIM
	_ = r.Register("_PRIM", TagDefinition{
		Tag:            "_PRIM",
		AllowedParents: []string{}, // Empty = allowed anywhere (events, names, etc.)
		ValuePattern:   YesNoPattern,
		Description:    "Primary indicator (Y/N)",
	})

	// _SDATE - Sort date
	// Used to provide a sort order date separate from the display date
	_ = r.Register("_SDATE", TagDefinition{
		Tag:            "_SDATE",
		AllowedParents: []string{}, // Can appear under various event tags
		Description:    "Sort date for ordering events",
	})

	// _TMPLT - Template reference
	// Used to reference source templates in RootsMagic
	_ = r.Register("_TMPLT", TagDefinition{
		Tag:            "_TMPLT",
		AllowedParents: []string{"SOUR"},
		Description:    "Source template reference",
	})

	// Source citation forms, seen in the RootsMagic export under testdata
	_ = r.RegisterBatch(map[string]TagDefinition{
		"_SUBQ": {AllowedParents: []string{"SOUR"}, Description: "Subsequent (short) citation form of a source"},
		"_BIBL": {AllowedParents: []string{"SOUR"}, Description: "Bibliography form of a source"},
	})

	registerDecoderTags(r)
	return r
}

// MergeRegistries combines multiple TagRegistries into a single registry.
//
// If the same tag is defined in multiple registries, the first definition wins.
// Nil registries are safely skipped.
//
// This is useful for creating a combined registry for files that may contain
// tags from multiple vendors (e.g., an Ancestry file imported into RootsMagic).
func MergeRegistries(registries ...*TagRegistry) *TagRegistry {
	merged := NewTagRegistry()

	for _, reg := range registries {
		if reg == nil {
			continue
		}

		for _, tagName := range reg.Tags() {
			def, ok := reg.Get(tagName)
			if !ok {
				continue
			}

			// Attempt to register; ignore error if tag already exists
			// (first definition wins)
			_ = merged.Register(tagName, def)
		}
	}

	return merged
}

// DefaultVendorRegistry returns a merged registry containing tags from all
// known vendors (Ancestry, FamilySearch, RootsMagic, MyHeritage).
//
// This provides convenient out-of-the-box support for validating GEDCOM files
// from any common source without needing to know the vendor in advance.
//
// Note: Where vendors use the same tag differently (e.g., _PRIM), the Ancestry
// definition takes precedence since Ancestry is listed first.
func DefaultVendorRegistry() *TagRegistry {
	return MergeRegistries(
		AncestryRegistry(),
		FamilySearchRegistry(),
		RootsMagicRegistry(),
		MyHeritageRegistry(),
	)
}

// RegistryForVendor returns the appropriate TagRegistry for a detected vendor.
//
// For known vendors (Ancestry, FamilySearch, RootsMagic, MyHeritage),
// returns the vendor-specific registry, which also knows the cross-vendor
// tags the decoder reads into typed fields, such as _UID. For other vendors or
// VendorUnknown, returns an empty registry.
//
// Use this when you want strict validation limited to tags from a specific
// vendor. For more permissive validation, use DefaultVendorRegistry() instead.
func RegistryForVendor(vendor gedcom.Vendor) *TagRegistry {
	switch vendor {
	case gedcom.VendorAncestry:
		return AncestryRegistry()
	case gedcom.VendorFamilySearch:
		return FamilySearchRegistry()
	case gedcom.VendorRootsMagic:
		return RootsMagicRegistry()
	case gedcom.VendorMyHeritage:
		return MyHeritageRegistry()
	case gedcom.VendorLegacy, gedcom.VendorGramps:
		// These vendors are detected but don't have registry definitions yet
		// Return empty registry rather than nil for safe use
		return NewTagRegistry()
	default:
		// Unknown vendor - return empty registry
		return NewTagRegistry()
	}
}
