package decoder_test

// spec_paths_gaps_test.go lists the failures TestSpecPaths finds today. Each
// entry names the issue that tracks it; TestSpecPaths fails on a failure no
// entry explains and on an entry, path or message that explains nothing, so
// fixing a gap means deleting its line here.

// Gaps found building the harness (issue #1079) that have no issue of their
// own yet. Each is to be filed and replaced by its number.
const (
	specUnfiled55Upgrade = "unfiled: 5.5 -> 5.5.1 and 5.5 -> 7.0 output is not held to the target grammar"
	specUnfiled551To55   = "unfiled: 5.5.1 -> 5.5 output is not held to the 5.5 grammar"
	specUnfiled551To70   = "unfiled: 5.5.1 -> 7.0 leaves EVEN, FACT and IDNO without the TYPE 7.0 requires"
	specUnfiled70To551   = "unfiled: 7.0 -> 5.5.1 keeps a citation EVEN DSCR and exact-date years 5.5.1 rejects"
	specUnfiledNameSpace = "unfiled: a NAME surname with surrounding spaces loses them on the typed write path"
)

var specKnownGaps = []specKnownGap{
	// A typed field keeps only the first line of a continued value.
	{
		check: checkMultiline, version: "7.0", issue: "#1080",
		paths: []string{
			"FAM.ANUL.PLAC.EXID", "FAM.REFN", "HEAD.COPR", "HEAD.DEST", "HEAD.SOUR", "HEAD.SOUR.CORP",
			"HEAD.SOUR.DATA", "HEAD.SOUR.NAME", "HEAD.SOUR.VERS", "INDI.ADOP.AGE.PHRASE",
			"INDI.ADOP.AGNC", "INDI.ADOP.CAUS", "INDI.ADOP.EMAIL", "INDI.ADOP.FAX", "INDI.ADOP.PHON",
			"INDI.ADOP.RELI", "INDI.ADOP.TYPE", "INDI.ADOP.UID", "INDI.ADOP.WWW", "INDI.BAPL.TEMP",
			"INDI.NAME.GIVN", "INDI.NAME.NICK", "INDI.NAME.NPFX", "INDI.NAME.NSFX", "INDI.NAME.SPFX",
			"INDI.NAME.SURN", "OBJE.FILE.TITL", "REPO.ADDR.ADR1", "REPO.ADDR.ADR2", "REPO.ADDR.ADR3",
			"REPO.ADDR.CITY", "REPO.ADDR.CTRY", "REPO.ADDR.POST", "REPO.ADDR.STAE", "SOUR.ABBR",
			"SOUR.REPO.CALN",
		},
	},
	{
		check: checkMultiline, version: "5.5.1", issue: "#1080",
		paths: []string{
			"FAM.ANUL.AGNC", "FAM.ANUL.CAUS", "FAM.ANUL.FAX", "FAM.ANUL.PHON", "FAM.ANUL.PLAC",
			"FAM.ANUL.PLAC.FONE", "FAM.ANUL.PLAC.FORM", "FAM.ANUL.PLAC.ROMN", "FAM.ANUL.RELI",
			"FAM.ANUL.TYPE", "FAM.OBJE.TITL", "FAM.REFN", "FAM.REFN.TYPE", "FAM.SLGS.PLAC",
			"FAM.SLGS.TEMP", "HEAD.COPR", "HEAD.DEST", "HEAD.PLAC.FORM", "HEAD.SOUR", "HEAD.SOUR.CORP",
			"HEAD.SOUR.DATA", "HEAD.SOUR.NAME", "HEAD.SOUR.VERS", "INDI.ASSO.RELA", "INDI.BAPL.PLAC",
			"INDI.BAPL.TEMP", "INDI.ENDL.PLAC", "INDI.ENDL.TEMP", "INDI.NAME.FONE", "INDI.NAME.GIVN",
			"INDI.NAME.NICK", "INDI.NAME.NPFX", "INDI.NAME.NSFX", "INDI.NAME.ROMN", "INDI.NAME.SPFX",
			"INDI.NAME.SURN", "INDI.REFN", "INDI.REFN.TYPE", "INDI.SLGC.PLAC", "INDI.SLGC.TEMP",
			"NOTE.REFN", "NOTE.REFN.TYPE", "OBJE.FILE.TITL", "OBJE.REFN", "OBJE.REFN.TYPE",
			"REPO.ADDR.ADR1", "REPO.ADDR.ADR2", "REPO.ADDR.ADR3", "REPO.ADDR.CITY", "REPO.ADDR.CTRY",
			"REPO.ADDR.POST", "REPO.ADDR.STAE", "REPO.NAME", "REPO.REFN", "REPO.REFN.TYPE", "SOUR.ABBR",
			"SOUR.DATA.AGNC", "SOUR.DATA.EVEN.PLAC", "SOUR.REFN", "SOUR.REFN.TYPE", "SOUR.REPO.CALN",
			"SUBM.NAME", "SUBN.FAMF", "SUBN.RIN", "SUBN.TEMP",
		},
	},
	{
		check: checkMultiline, version: "5.5", issue: "#1080",
		paths: []string{
			"FAM.ANUL.AGNC", "FAM.ANUL.CAUS", "FAM.ANUL.PHON", "FAM.ANUL.PLAC", "FAM.ANUL.PLAC.FORM",
			"FAM.ANUL.TYPE", "FAM.OBJE.TITL", "FAM.REFN", "FAM.REFN.TYPE", "FAM.SLGS.PLAC",
			"FAM.SLGS.TEMP", "HEAD.COPR", "HEAD.DEST", "HEAD.PLAC.FORM", "HEAD.SOUR", "HEAD.SOUR.CORP",
			"HEAD.SOUR.DATA", "HEAD.SOUR.NAME", "HEAD.SOUR.VERS", "INDI.ASSO.RELA", "INDI.BAPL.PLAC",
			"INDI.BAPL.TEMP", "INDI.ENDL.PLAC", "INDI.ENDL.TEMP", "INDI.NAME.GIVN", "INDI.NAME.NICK",
			"INDI.NAME.NPFX", "INDI.NAME.NSFX", "INDI.NAME.SPFX", "INDI.NAME.SURN", "INDI.REFN",
			"INDI.REFN.TYPE", "INDI.SLGC.PLAC", "INDI.SLGC.TEMP", "NOTE.REFN", "NOTE.REFN.TYPE",
			"OBJE.REFN", "OBJE.REFN.TYPE", "OBJE.TITL", "REPO.ADDR.ADR1", "REPO.ADDR.ADR2",
			"REPO.ADDR.CITY", "REPO.ADDR.CTRY", "REPO.ADDR.POST", "REPO.ADDR.STAE", "REPO.NAME",
			"REPO.REFN", "REPO.REFN.TYPE", "SOUR.ABBR", "SOUR.DATA.AGNC", "SOUR.DATA.EVEN.PLAC",
			"SOUR.REFN", "SOUR.REFN.TYPE", "SOUR.REPO.CALN", "SUBM.NAME", "SUBN.FAMF", "SUBN.RIN",
			"SUBN.TEMP",
		},
	},
	// An extension child of a typed structure is lost when the record is
	// written from its entity.
	{
		check: checkExtension, version: "7.0", issue: "#1081",
		paths: []string{
			"FAM.ANUL.HUSB", "FAM.ANUL.PLAC.EXID", "FAM.ANUL.PLAC.MAP", "FAM.ANUL.PLAC.TRAN",
			"FAM.ANUL.WIFE", "FAM.ASSO.ROLE", "FAM.CHAN", "FAM.CHAN.DATE", "FAM.CREA", "FAM.HUSB",
			"FAM.NO.DATE", "FAM.NOTE.TRAN", "FAM.OBJE.CROP", "FAM.REFN", "FAM.SLGS",
			"FAM.SOUR.DATA.TEXT", "FAM.SOUR.EVEN", "FAM.WIFE", "INDI.ADOP.ADDR", "INDI.ADOP.AGE",
			"INDI.ADOP.ASSO", "INDI.ADOP.DATE", "INDI.ADOP.FAMC", "INDI.ADOP.FAMC.ADOP",
			"INDI.ADOP.NOTE", "INDI.ADOP.OBJE", "INDI.ADOP.PLAC", "INDI.ADOP.SDATE", "INDI.ALIA",
			"INDI.BAPL", "INDI.BAPL.STAT", "INDI.CONL", "INDI.ENDL", "INDI.FAMC", "INDI.FAMC.PEDI",
			"INDI.FAMC.STAT", "INDI.FAMS", "INDI.INIL", "INDI.NAME", "INDI.NAME.TRAN", "INDI.NAME.TYPE",
			"INDI.SLGC", "OBJE.FILE", "OBJE.FILE.FORM", "OBJE.FILE.TRAN", "SOUR.DATA", "SOUR.DATA.EVEN",
			"SOUR.DATA.EVEN.DATE", "SOUR.REPO", "SOUR.REPO.CALN", "SOUR.REPO.CALN.MEDI",
		},
	},
	{
		check: checkExtension, version: "5.5.1", issue: "#1081",
		paths: []string{
			"FAM.ANUL.ADDR", "FAM.ANUL.HUSB", "FAM.ANUL.OBJE", "FAM.ANUL.PLAC", "FAM.ANUL.PLAC.FONE",
			"FAM.ANUL.PLAC.MAP", "FAM.ANUL.PLAC.ROMN", "FAM.ANUL.WIFE", "FAM.CHAN", "FAM.CHAN.DATE",
			"FAM.OBJE.FILE", "FAM.OBJE.FILE.FORM", "FAM.REFN", "FAM.SLGS", "FAM.SLGS.STAT",
			"FAM.SOUR.DATA.TEXT", "FAM.SOUR.EVEN", "FAM.SOUR.TEXT", "INDI.ADOP.FAMC", "INDI.ASSO",
			"INDI.ASSO.NOTE", "INDI.BAPL", "INDI.BAPL.STAT", "INDI.CONL", "INDI.ENDL", "INDI.ENDL.STAT",
			"INDI.FAMC", "INDI.FAMS", "INDI.NAME", "INDI.NAME.FONE", "INDI.NAME.ROMN", "INDI.REFN",
			"INDI.SLGC", "INDI.SLGC.STAT", "NOTE.REFN", "OBJE.FILE", "OBJE.FILE.FORM", "OBJE.REFN",
			"REPO.REFN", "SOUR.AUTH", "SOUR.DATA", "SOUR.DATA.EVEN", "SOUR.PUBL", "SOUR.REFN",
			"SOUR.REPO", "SOUR.REPO.CALN", "SOUR.TEXT", "SOUR.TITL",
		},
	},
	{
		check: checkExtension, version: "5.5", issue: "#1081",
		paths: []string{
			"FAM.ANUL.ADDR", "FAM.ANUL.HUSB", "FAM.ANUL.OBJE", "FAM.ANUL.PLAC", "FAM.ANUL.WIFE",
			"FAM.CHAN", "FAM.CHAN.DATE", "FAM.REFN", "FAM.SLGS", "FAM.SOUR.DATA.TEXT", "FAM.SOUR.EVEN",
			"FAM.SOUR.TEXT", "INDI.ADOP.FAMC", "INDI.ASSO", "INDI.ASSO.NOTE", "INDI.BAPL", "INDI.CONL",
			"INDI.ENDL", "INDI.FAMC", "INDI.FAMS", "INDI.NAME", "INDI.REFN", "INDI.SLGC", "NOTE.REFN",
			"OBJE.BLOB", "OBJE.REFN", "REPO.REFN", "SOUR.AUTH", "SOUR.DATA", "SOUR.DATA.EVEN",
			"SOUR.PUBL", "SOUR.REFN", "SOUR.REPO", "SOUR.REPO.CALN", "SOUR.TEXT", "SOUR.TITL",
		},
	},
	// Converted output fails the target grammar with no report entry. The
	// messages are fragments of each validator error, values left out.
	{
		check: checkConvert, version: "5.5", target: "5.5.1", issue: specUnfiled55Upgrade,
		messages: []string{
			"AGE is not permitted under", "BLOB is a GEDCOM 5.5", "FILE requires a FORM",
			"FORM is not permitted under", "NOTE is not permitted under", "OBJE is not permitted under",
			"OBJE requires a FILE", "REPO requires a NAME", "SOUR is not permitted under",
			"STAT requires a DATE", `STAT value "`, "TITL is not permitted under",
			"TYPE is not permitted under",
		},
	},
	{
		check: checkConvert, version: "5.5", target: "7.0", issue: specUnfiled55Upgrade,
		messages: []string{
			"EVEN requires a TYPE", "IDNO requires a TYPE", "OBJE requires a FILE",
			"REPO requires a NAME", "SOUR is not permitted under", "STAT requires a DATE",
		},
	},
	{
		check: checkConvert, version: "5.5.1", target: "5.5", issue: specUnfiled551To55,
		messages: []string{
			"ADR3 is a GEDCOM 5.5.1", "ASSO requires a TYPE", "CHAN is not permitted under",
			`CHAR value "`, "DATE is not permitted under", "EMAIL is a GEDCOM 5.5.1",
			"FAX is a GEDCOM 5.5.1", "FILE is not permitted under", "FORM is not permitted under",
			"NOTE is not permitted under", "OBJE is not permitted under", "OBJE requires a BLOB",
			"OBJE requires a FORM", "QUAY is not permitted under", "RELI is not permitted under",
			"RESI is not permitted under", "RESN is not permitted under", `RESN value "`,
			`SEX value "`, "SOUR is not permitted under", "STAT is not permitted under",
			`STAT value "`, "TYPE is not permitted under", "WWW is a GEDCOM 5.5.1",
		},
	},
	{
		check: checkConvert, version: "5.5.1", target: "7.0", issue: specUnfiled551To70,
		messages: []string{
			"EVEN requires a TYPE", "FACT requires a TYPE", "IDNO requires a TYPE",
		},
	},
	{
		check: checkConvert, version: "7.0", target: "5.5", issue: "#1075",
		messages: []string{
			"ASSO requires a TYPE", `CHAR value "`, `EVEN value "`, "FILE is not permitted under",
			"is not a valid exact date", `MEDI value "`, "OBJE requires a BLOB", `SEX value "`,
		},
	},
	{
		check: checkConvert, version: "7.0", target: "5.5.1", issue: "#1074",
		messages: []string{`MEDI value "`},
	},
	{
		check: checkConvert, version: "7.0", target: "5.5.1", issue: specUnfiled70To551,
		messages: []string{`EVEN value "`, "is not a valid exact date"},
	},
	// A typed write changes the typed model.
	{
		check: checkTyped, version: "7.0", issue: specUnfiledNameSpace,
		paths: []string{"INDI.NAME"},
	},
}
