package decoder_test

// spec_paths_gaps_test.go lists the failures TestSpecPaths finds today. Each
// entry names the issue that tracks it; TestSpecPaths fails on a failure no
// entry explains and on an entry, path or message that explains nothing, so
// fixing a gap means deleting its line here.

var specKnownGaps = []specKnownGap{
	// An extension child of a typed structure is lost when the record is
	// written from its entity: each structure listed has no field that holds
	// its extension subtags yet, so they survive only in Record.Tags. #1081
	// gave one to a citation's EVEN (SourceCitation.EventTags), TEXT
	// (SourceCitationData.TextTags, Source.TextTags) and ADDR (the owner's
	// AddressTags); the rest stay listed here under it.
	{
		check: checkExtension, version: "7.0", issue: "#1081",
		paths: []string{
			"FAM.ANUL.HUSB", "FAM.ANUL.PLAC.EXID", "FAM.ANUL.PLAC.MAP", "FAM.ANUL.PLAC.TRAN",
			"FAM.ANUL.WIFE", "FAM.ASSO.ROLE", "FAM.CHAN", "FAM.CHAN.DATE", "FAM.CREA", "FAM.HUSB",
			"FAM.NO.DATE", "FAM.NOTE.TRAN", "FAM.OBJE.CROP", "FAM.REFN", "FAM.SLGS", "FAM.WIFE",
			"INDI.ADOP.AGE", "INDI.ADOP.ASSO", "INDI.ADOP.DATE", "INDI.ADOP.FAMC",
			"INDI.ADOP.FAMC.ADOP", "INDI.ADOP.NOTE", "INDI.ADOP.OBJE", "INDI.ADOP.PLAC",
			"INDI.ADOP.SDATE", "INDI.ALIA", "INDI.BAPL", "INDI.BAPL.STAT", "INDI.CONL", "INDI.ENDL",
			"INDI.FAMC", "INDI.FAMC.PEDI", "INDI.FAMC.STAT", "INDI.FAMS", "INDI.INIL", "INDI.NAME",
			"INDI.NAME.TRAN", "INDI.NAME.TYPE", "INDI.SLGC", "OBJE.FILE", "OBJE.FILE.FORM",
			"OBJE.FILE.TRAN", "SOUR.DATA", "SOUR.DATA.EVEN", "SOUR.DATA.EVEN.DATE", "SOUR.REPO",
			"SOUR.REPO.CALN", "SOUR.REPO.CALN.MEDI",
		},
	},
	{
		check: checkExtension, version: "5.5.1", issue: "#1081",
		paths: []string{
			"FAM.ANUL.HUSB", "FAM.ANUL.OBJE", "FAM.ANUL.PLAC", "FAM.ANUL.PLAC.FONE",
			"FAM.ANUL.PLAC.MAP", "FAM.ANUL.PLAC.ROMN", "FAM.ANUL.WIFE", "FAM.CHAN", "FAM.CHAN.DATE",
			"FAM.OBJE.FILE", "FAM.OBJE.FILE.FORM", "FAM.REFN", "FAM.SLGS", "FAM.SLGS.STAT",
			"FAM.SOUR.TEXT", "INDI.ADOP.FAMC", "INDI.ASSO", "INDI.ASSO.NOTE", "INDI.BAPL",
			"INDI.BAPL.STAT", "INDI.CONL", "INDI.ENDL", "INDI.ENDL.STAT", "INDI.FAMC", "INDI.FAMS",
			"INDI.NAME", "INDI.NAME.FONE", "INDI.NAME.ROMN", "INDI.REFN", "INDI.SLGC", "INDI.SLGC.STAT",
			"NOTE.REFN", "OBJE.FILE", "OBJE.FILE.FORM", "OBJE.REFN", "REPO.REFN", "SOUR.AUTH",
			"SOUR.DATA", "SOUR.DATA.EVEN", "SOUR.PUBL", "SOUR.REFN", "SOUR.REPO", "SOUR.REPO.CALN",
			"SOUR.TITL",
		},
	},
	{
		check: checkExtension, version: "5.5", issue: "#1081",
		paths: []string{
			"FAM.ANUL.HUSB", "FAM.ANUL.OBJE", "FAM.ANUL.PLAC", "FAM.ANUL.WIFE", "FAM.CHAN",
			"FAM.CHAN.DATE", "FAM.REFN", "FAM.SLGS", "FAM.SOUR.TEXT", "INDI.ADOP.FAMC", "INDI.ASSO",
			"INDI.ASSO.NOTE", "INDI.BAPL", "INDI.CONL", "INDI.ENDL", "INDI.FAMC", "INDI.FAMS",
			"INDI.NAME", "INDI.REFN", "INDI.SLGC", "NOTE.REFN", "OBJE.BLOB", "OBJE.REFN", "REPO.REFN",
			"SOUR.AUTH", "SOUR.DATA", "SOUR.DATA.EVEN", "SOUR.PUBL", "SOUR.REFN", "SOUR.REPO",
			"SOUR.REPO.CALN", "SOUR.TITL",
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
