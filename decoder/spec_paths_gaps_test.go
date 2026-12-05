package decoder_test

// spec_paths_gaps_test.go lists the failures TestSpecPaths finds today. Each
// entry names the issue that tracks it; TestSpecPaths fails on a failure no
// entry explains and on an entry, path or message that explains nothing, so
// fixing a gap means deleting its line here.

var specKnownGaps = []specKnownGap{
	// An extension child of a typed structure is lost when the record is
	// written from its entity (Record.Tags cleared) where the structure has no
	// field for its extension subtags, so they survive only in Record.Tags.
	// #1081 gave a citation's EVEN, a TEXT and an ADDR one, and #1105 gave
	// every substructure type that is not comparable its own Tags (a name, a
	// family link, an association, a place, an inline note, a media link and
	// its file, an ordinance, CHAN and CREA, a source's DATA and REPO), plus
	// a family's HUSB and WIFE and a file's FORM, which real exports fill
	// (Legacy's and webtrees' _PREF, Ancestry's _MTYPE and _SIZE). The
	// structures still listed fall in three groups, one entry per version
	// each, and no file in testdata/ but the synthetic
	// vendor-customtags-torture.ged writes an extension under any of them in
	// a standard record.
	//
	// First, a structure whose payload its parent holds in a string field:
	// a DATE, AGE, SDATE, TYPE, PEDI, STAT, ROLE or MEDI, a family event's
	// spouse ages, an event's FAMC with its ADOP, a 5.x source's AUTH, PUBL
	// and TITL, and a 5.5 NOTE pointer (NoteXRefs). A holder for each means
	// a Tags field beside each such string.
	{
		check: checkExtension, version: "7.0", issue: "#1105",
		paths: []string{
			"FAM.ANUL.HUSB", "FAM.ANUL.WIFE", "FAM.ASSO.ROLE", "FAM.CHAN.DATE", "FAM.NO.DATE",
			"INDI.ADOP.AGE", "INDI.ADOP.DATE", "INDI.ADOP.FAMC", "INDI.ADOP.FAMC.ADOP", "INDI.ADOP.SDATE",
			"INDI.BAPL.STAT", "INDI.FAMC.PEDI", "INDI.FAMC.STAT", "INDI.NAME.TYPE", "SOUR.DATA.EVEN.DATE",
			"SOUR.REPO.CALN.MEDI",
		},
	},
	{
		check: checkExtension, version: "5.5.1", issue: "#1105",
		paths: []string{
			"FAM.ANUL.HUSB", "FAM.ANUL.WIFE", "FAM.CHAN.DATE", "FAM.SLGS.STAT", "INDI.ADOP.FAMC",
			"INDI.BAPL.STAT", "INDI.ENDL.STAT", "INDI.SLGC.STAT", "SOUR.AUTH", "SOUR.PUBL", "SOUR.TITL",
		},
	},
	{
		check: checkExtension, version: "5.5", issue: "#1105",
		paths: []string{
			"FAM.ANUL.HUSB", "FAM.ANUL.WIFE", "FAM.CHAN.DATE", "INDI.ADOP.FAMC", "INDI.ASSO.NOTE",
			"SOUR.AUTH", "SOUR.PUBL", "SOUR.TITL",
		},
	},
	// Second, a structure whose type is comparable with ==: Transliteration,
	// NameVariation, PlaceTranslation, PlaceVariation, Coordinates,
	// ExternalID, SharedNoteTranslation, CropRegion, Alias, RefNumber,
	// MediaTranslation, SourceDataEvent and CallNumber. A slice field would
	// end that, a breaking change (api-stability.md), so each holder must
	// live on the owner, index-aligned as SourceCitationData.TextTags is.
	{
		check: checkExtension, version: "7.0", issue: "#1105",
		paths: []string{
			"FAM.ANUL.PLAC.EXID", "FAM.ANUL.PLAC.MAP", "FAM.ANUL.PLAC.TRAN", "FAM.NOTE.TRAN",
			"FAM.OBJE.CROP", "FAM.REFN", "INDI.ALIA", "INDI.NAME.TRAN", "OBJE.FILE.TRAN", "SOUR.DATA.EVEN",
			"SOUR.REPO.CALN",
		},
	},
	{
		check: checkExtension, version: "5.5.1", issue: "#1105",
		paths: []string{
			"FAM.ANUL.PLAC.FONE", "FAM.ANUL.PLAC.MAP", "FAM.ANUL.PLAC.ROMN", "FAM.REFN", "INDI.NAME.FONE",
			"INDI.NAME.ROMN", "INDI.REFN", "NOTE.REFN", "OBJE.REFN", "REPO.REFN", "SOUR.DATA.EVEN",
			"SOUR.REFN", "SOUR.REPO.CALN",
		},
	},
	{
		check: checkExtension, version: "5.5", issue: "#1105",
		paths: []string{
			"FAM.REFN", "INDI.REFN", "NOTE.REFN", "OBJE.REFN", "REPO.REFN", "SOUR.DATA.EVEN", "SOUR.REFN",
			"SOUR.REPO.CALN",
		},
	},
	// Third, a structure the typed model does not hold at all, so its
	// whole subtree, not only the extension, survives only in Record.Tags: a
	// 5.x citation's TEXT and a 5.5 media record's BLOB.
	{
		check: checkExtension, version: "5.5.1", issue: "#1105",
		paths: []string{
			"FAM.SOUR.TEXT",
		},
	},
	{
		check: checkExtension, version: "5.5", issue: "#1105",
		paths: []string{
			"FAM.SOUR.TEXT", "OBJE.BLOB",
		},
	},
	// Converted output fails the target grammar with no report entry. The
	// messages are fragments of each validator error, values left out.
	{
		check: checkConvert, version: "5.5", target: "5.5.1", issue: "#1091",
		messages: []string{
			"AGE is not permitted under", "BLOB is a GEDCOM 5.5", "FILE requires a FORM",
			"FORM is not permitted under", "NOTE is not permitted under", "OBJE is not permitted under",
			"OBJE requires a FILE", "REPO requires a NAME", "SOUR is not permitted under",
			"STAT requires a DATE", `STAT value "`, "TITL is not permitted under",
			"TYPE is not permitted under",
		},
	},
	{
		check: checkConvert, version: "5.5", target: "7.0", issue: "#1091",
		messages: []string{
			"EVEN requires a TYPE", "IDNO requires a TYPE", "OBJE requires a FILE",
			"REPO requires a NAME", "SOUR is not permitted under", "STAT requires a DATE",
		},
	},
	{
		check: checkConvert, version: "5.5.1", target: "5.5", issue: "#1092",
		messages: []string{
			"ADR3 is a GEDCOM 5.5.1", "ASSO requires a TYPE", "CHAN is not permitted under",
			"DATE is not permitted under", "EMAIL is a GEDCOM 5.5.1",
			"FAX is a GEDCOM 5.5.1", "FILE is not permitted under", "FORM is not permitted under",
			"NOTE is not permitted under", "OBJE is not permitted under", "OBJE requires a BLOB",
			"OBJE requires a FORM", "QUAY is not permitted under", "RELI is not permitted under",
			"RESI is not permitted under", "RESN is not permitted under", `RESN value "`,
			`SEX value "`, "SOUR is not permitted under", "STAT is not permitted under",
			`STAT value "`, "TYPE is not permitted under", "WWW is a GEDCOM 5.5.1",
		},
	},
	{
		check: checkConvert, version: "5.5.1", target: "7.0", issue: "#1093",
		messages: []string{
			"EVEN requires a TYPE", "FACT requires a TYPE", "IDNO requires a TYPE",
		},
	},
	{
		check: checkConvert, version: "7.0", target: "5.5", issue: "#1094",
		messages: []string{
			"ASSO requires a TYPE", `EVEN value "`, "FILE is not permitted under",
			"is not a valid exact date", "OBJE requires a BLOB",
		},
	},
	{
		check: checkConvert, version: "7.0", target: "5.5.1", issue: "#1094",
		messages: []string{`EVEN value "`, "is not a valid exact date"},
	},
	// A typed write changes the typed model.
	{
		check: checkTyped, version: "7.0", issue: "#1095",
		paths: []string{"INDI.NAME"},
	},
}
