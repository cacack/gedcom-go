# Compatibility Matrix

This document describes gedcom-go's compatibility with various GEDCOM sources. We aim to be transparent about what has been tested and at what confidence level.

## Vendor Compatibility

The following table shows which genealogy software exports have been tested with this library.

| Software | Version Tested | Import | Notes |
|----------|---------------|--------|-------|
| RootsMagic | 11 Essentials (2026) | ✅ | Real export tested; `_UID`, `_TMPLT` source templates, `_EVDEF` event defs |
| RootsMagic | 7.0.2.2 (2015) | ⚠️ | Older version; inline/xref note patterns work |
| Legacy Family Tree | 10.0 (2025) | ✅ | Real export tested (vendored corpus); UTF-8+BOM, real-world junk DATE values tolerated with diagnostics |
| Legacy Family Tree | 8.0 (2016) | ⚠️ | Older version; custom tags preserved (`_TODO`, `_UID`, `_PRIV`) |
| Family Tree Maker | 22.2.5 (2016) | ⚠️ | Older version; Ancestry format with custom tags |
| Family Tree Maker | 17.0 (2005) | ✅ | Real export tested (vendored corpus); `CHAR ANSI` decoded as Windows-1252 (with one `AMBIGUOUS_CODEPAGE` warning, since `ñ` is `ń` in Windows-1250); the export's high bytes (ñ, ó, £) convert correctly, and 0x80–0x9F punctuation, which this export lacks, is pinned by `encoding/ansi-cp1252-c1-range.ged` |
| Family Historian | 7.0.24 (2026), UTF-8 | ✅ | Real export tested (ged-merge corpus); UTF-8+BOM, strict and lenient decode; address parts written directly under `RESI` flagged as unknown tags |
| Family Historian | 7.0.24 (2026), ANSI | ✅ | Real export tested (ged-merge corpus); `CHAR ANSI` over Windows-1250 bytes: with `DecodeOptions.ANSIEncoding` set to `charset.EncodingWindows1250`, `č`/`Č` decode correctly; by default it is read as Windows-1252 (`č` → `è`) and one `AMBIGUOUS_CODEPAGE` warning names the first differing byte; pinned by `TestCorpusVendorANSIOver1250` |
| Family Historian | 6.2.2 | ⚠️ | Custom tags preserved (`_ATTR`, `_USED`, `_SHAN`, `_SHAR`) |
| HEREDIS | 14 PC | ⚠️ | French locales work; non-standard PLAC FORM handled |
| Gramps | 6.0.6 (2025) | ✅ | Real export tested; `CHAN` records, `TYPE birth`, note refs |
| MyHeritage | 5.5.1 (2025) | ✅ | Real export tested; `_UID`, `RIN`, HTML notes, `QUAY` tags |
| MyHeritage Family Tree Builder | 8 (desktop) | ✅ | Real export tested (vendored corpus); empty `HEAD.SOUR` handled, `MH:` RINs, level-0 `_PUBLISH` record preserved |
| Ancestry.com | 2025.08 | ✅ | Real exports tested (two, one from the ged-merge corpus); `_TREE` parsed, long XRefs, nickname handling; full month names (`June 1950`) parsed and reported as `NONSTANDARD_DATE` |
| FamilySearch | 2025 | ✅ | Real export tested (GEDCOM 5.5.1); `_HASH`/`_LHASH` tags, standardizer note |
| Ancestris | 11 (2025) | ✅ | Real export tested (vendored corpus); 5.5.1 UTF-8, French data, OBJE FILE refs |
| PAF (Personal Ancestral File) | 5.2.18.0 | ✅ | Real export tested (vendored corpus); decodes clean, zero diagnostics |
| Family Origins | 5.0 | ✅ | Real export tested (vendored corpus); AFN tags preserved, DATE trailing qualifiers flagged with diagnostics |
| The Master Genealogist | 1.2a | ✅ | Real export tested (vendored corpus); `CHAR IBMPC` (ASCII payload), custom NUMB tags |
| My Roots (Palm OS) | 4.00 | ✅ | Real export tested (vendored corpus); ANSEL encoding |
| webtreeprint.com | 1.0 | ✅ | Real export tested (vendored corpus); ALIA usage preserved, full month name DATE parsed and reported as `NONSTANDARD_DATE` |
| EasyTree | V1.0 | ✅ | Real export tested (vendored corpus); nonstandard `CHAR IBM WINDOWS` preserved verbatim |
| MacFamilyTree (Synium) | 11.2.3 | ✅ | Real **GEDCOM 7.0.3** export tested (ged-merge corpus), the only real desktop 7.0 export located; strict and lenient decode; 5.5.1-style `GEDC.FORM` tolerated silently and kept in `Header.Tags`; mixed-case months (`10 Dec 1868`) parse; `Abt.`/`Bef.`/`about` qualifiers flagged with diagnostics; undeclared `_FID`/`_SMC`/`_SIF` (no `SCHMA`) preserved raw, `_FID` not mapped to `Individual.FamilySearchID` |
| Reunion | 14 (2026) | ✅ | Real export tested (ged-merge corpus); classic-Mac CR-only line endings, diagnostics report the physical line |
| Geneanet | 7.0.0 (2026), UTF-8 | ✅ | Real export tested (ged-merge corpus); 5.5-style `ASSO.TYPE` flagged in a 5.5.1 file |
| Geneanet | 7.0.0 (2026), ANSI | ✅ | Real export tested (ged-merge corpus); `CHAR ANSI` over Windows-1250 bytes: correct with `ANSIEncoding: charset.EncodingWindows1250`; by default read as Windows-1252 (`č` → `è`) with one `AMBIGUOUS_CODEPAGE` warning; pinned by `TestCorpusVendorANSIOver1250` |
| webtrees | 2.1.27 (2026) | ✅ | Real export tested (ged-merge corpus); `RESN` on `SOUR` flagged, non-numeric `MAP` coordinates flagged with diagnostics |
| Brother's Keeper | 7.5.4 WINDOWS (2026) | ✅ | Real export tested (ged-merge corpus); decodes in strict and lenient mode; `CHAR ANSI` over Windows-1250 bytes: correct with `ANSIEncoding: charset.EncodingWindows1250`; by default read as Windows-1252 (`č` → `è`) with one `AMBIGUOUS_CODEPAGE` warning; BK placeholder dates (`__.<>.1680`) flagged with diagnostics; pinned by `TestCorpusVendorANSIOver1250` |
| Brother's Keeper | 5.2 | ✅ | Real export (vendored corpus); `CHAR IBMPC` decoded as CP437 in strict and lenient mode (`Frémont` intact); pinned by `TestCorpusVendorCP437` |

### Legend

| Symbol | Meaning |
|--------|---------|
| ✅ | Verified with a committed fixture and passing test (Notes say whether it is a real export or spec examples) |
| ⚠️ | Tested with older software version; current versions may differ |
| ❌ | Known failure; behavior documented and pinned by a test |
| 🧪 | Synthetic test file only; not a real export |
| ❓ | Vendor detection exists but no test data available |

### Important Notes

- **Export column intentionally omitted**: This library produces standard GEDCOM output, not vendor-specific formats. All encoding is spec-compliant.
- **Older versions**: Test files for FTM 22.2.5, Family Historian, and HEREDIS are from 2015-2016 era software. Current versions may have different export patterns. (Legacy is covered by both a current 10.0 export and the older 8.0 file, and Family Historian by both 7.0.24 exports and the older 6.2.2 file.)
- **"Vendored corpus" rows**: Real exports vendored byte-identical (aside from submitter-contact redaction) from the [D-Jeffrey/gedcom-samples](https://github.com/D-Jeffrey/gedcom-samples) corpus (MIT OR CC0-1.0); several are vintage platforms (PAF, Family Origins, TMG, My Roots, EasyTree, Brother's Keeper) valuable for exercising historical export quirks. Exercised by `decoder/corpus_vendor_test.go`.
- **"ged-merge corpus" rows**: Privacy-scrubbed real exports vendored byte-identical from the [rodoslovje/ged-merge](https://github.com/rodoslovje/ged-merge) corpus (MIT); names, free text and contacts were pseudonymized upstream, structure, dates, places and encoding were kept. Exercised by `decoder/corpus_vendor_test.go`, which decodes each in both strict and lenient mode.
- **FamilySearch**: The ✅ is backed by a real GEDCOM **5.5.1** export from FamilySearch.org (2025). FamilySearch has since retired its own tree-download tool — [familysearch.org/innovate/export](https://www.familysearch.org/innovate/export) states "GEDCOM export is no longer supported using this resource" (verified 2026-08-15) — so no newer first-party export is obtainable. Our GEDCOM 7.0 coverage comes from [official spec examples](https://gedcom.io/tools/).

## GEDCOM Specification Support

| Spec Version | Parse | Encode | Validation | Test Coverage |
|--------------|:-----:|:------:|:----------:|---------------|
| GEDCOM 5.5 | ✅ | ✅ | ✅ | Torture test suite (TGC55*.ged) |
| GEDCOM 5.5.1 | ✅ | ✅ | ✅ | Comprehensive samples (EMAIL, FAX, WWW) |
| GEDCOM 7.0 | ✅ | ✅ | ✅ | FamilySearch spec examples |

### What Each Column Means

- **Parse**: Read GEDCOM files and convert to Document structure
- **Encode**: Write Document structure back to valid GEDCOM format
- **Validation**: Detect structural errors, broken references, invalid dates

## What "Import" Means

When we say a vendor's files are supported for import, we mean:

1. **Parsing**: The file parses without errors
2. **Structure preservation**: Record hierarchy is maintained correctly
3. **Custom tag handling**: Vendor-specific tags (e.g., `_APID`, `_MHID`) are preserved in `Record.Tags` and on the entity's own `Tags`
4. **Character encoding**: ANSEL, UTF-8, and UTF-16 files are decoded correctly
5. **Cross-references**: Links between records (XRefs) resolve correctly

We do **not** mean:

- Semantic interpretation of vendor-specific custom tags
- Format-specific optimizations for export
- Guaranteed compatibility with all versions of the software

## Vendor Detection

The library automatically detects the source software from the header's
`HEAD.SOUR`, `HEAD.SOUR.NAME` and `HEAD.SOUR.CORP` values. This enables:

- Logging which software created a file
- Choosing a validation registry (`validator.RegistryForVendor`)

Detection is implemented in [`gedcom/vendor.go`](../../../gedcom/vendor.go);
the strings each vendor matches are listed in the
[vendor extensions guide](../../guides/vendor-extensions.md#vendor-detection).

Currently detected vendors:
- Ancestry.com (including Family Tree Maker)
- FamilySearch
- RootsMagic
- Legacy Family Tree
- Gramps
- MyHeritage (including Family Tree Builder exports with an empty `HEAD.SOUR`)
- PAF (Personal Ancestral File)
- Ancestris
- Heredis
- Family Historian
- Brother's Keeper
- The Master Genealogist
- Family Origins
- EasyTree
- GEDitCOM
- webtrees
- Geneanet
- My Roots
- webtreeprint.com
- Reunion
- MacFamilyTree

Every real export in `testdata/` is detected except
`edge-cases/bare-header-geo-coords.ged`, whose header is a bare `0 HEAD` with
nothing that names its producer.

## Test Data Sources

All test files are documented in [`testdata/README.md`](../../../testdata/README.md) with:

- Source attribution (where the file came from)
- License information
- What each file tests

Key sources include:

| Source | Files | License |
|--------|-------|---------|
| [FamilySearch GEDCOM 7.0](https://gedcom.io/tools/) | `gedcom-7.0/familysearch-examples/` | Public domain |
| [TestGED Torture Suite](https://www.geditcom.com/gedcom.html) | `gedcom-5.5/torture-test/` | Non-commercial |
| [gedcom4j Project](https://github.com/frizbog/gedcom4j) | `edge-cases/vendor-*.ged` | MIT |
| [Gramps Project](https://github.com/gramps-project/gramps) | `encoding/ansel-lf.ged`, `vendor-rootsmagic.ged`, `vendor-heredis.ged` | GPL-2.0 |
| [D-Jeffrey/gedcom-samples](https://github.com/D-Jeffrey/gedcom-samples) | 12 vendor exports (modern: Legacy 10, Ancestris 11, MyHeritage FTB 8; the rest vintage) in `edge-cases/`+`encoding/`, `gedcom-5.5.1/longsword.ged` | MIT OR CC0-1.0 |
| [rodoslovje/ged-merge](https://github.com/rodoslovje/ged-merge) | 9 scrubbed real exports (MacFamilyTree 7.0, Reunion, Geneanet, webtrees, Family Historian 7, Brother's Keeper 7, Ancestry) in `edge-cases/`+`encoding/` | MIT |
| [gedcom7code/test-files](https://github.com/gedcom7code/test-files) | `edge-cases/atsign-55.ged`, `xref-case.ged`, `age-keywords-551.ged`, `date-dual-years.ged` | Unlicense (public domain) |
| Synthetic (this project) | Various test files | MIT |

## Contributing Test Files

We actively seek real GEDCOM exports from:

- **Ancestry.com** - Real tree exports (not just linked records)
- **FamilySearch** - Actual exports from the FamilySearch website
- **FindMyPast** - No test coverage currently
- **Geni.com** - No test coverage currently
- **Current versions** of RootsMagic, Legacy, FTM, etc.

### How to Contribute

1. Export a GEDCOM from your genealogy software
2. Review it for sensitive personal information
3. Either:
   - Open an issue with the file attached (if small and non-sensitive)
   - Open an issue describing the software/version and any parsing issues encountered

### What We Need

- Software name and version
- Any custom tags your software uses
- Whether the file parses correctly with this library
- Any errors or unexpected behavior

Even failure reports are valuable - they help us understand what needs to be fixed.

## Known Limitations

### Ancestry.com

Tested with real export from Ancestry.com Member Trees (version 2025.08).

**Observed behaviors:**
- `_TREE` tag in header with tree name, RIN, and `_ENV prd` (production environment)
- Long numeric XRef IDs (e.g., `@I152733931767@`) instead of sequential `@I1@`
- Nicknames stored as separate NAME records: `1 NAME Jack //`
- HTML entities in notes: `&apos;` for apostrophe
- XML-like `<line>` tags within ADDR values
- Repository WWW URLs converted to NOTE records
- Source citations may be duplicated at individual level

**`_APID` tags**: Ancestry exports include `_APID` tags that reference their database records when you attach Ancestry hints/records. We parse these and can reconstruct URLs. Note: `_APID` tags only appear when records are attached to individuals, not in basic tree exports.

### MyHeritage

Tested with real export from MyHeritage.com (2025).

**Observed behaviors:**
- UTF-8 with BOM encoding
- `_RTLSAVE RTL` header tag (right-to-left language support indicator)
- `_PROJECT_GUID` and `_EXPORTED_FROM_SITE_ID` header tags
- `DEAT Y` explicit death marker with calculated `AGE` field
- `QUAY 0` quality assessment tags on source citations
- HTML `<p>` tags embedded in notes
- `RIN MH:I1` record identification numbers with MH prefix
- `_UID` tags on individuals for tracking
- Plain text addresses converted to `ADDR/ADR1` structure
- Removes REPO (repository) records from export

### Gramps

Tested with real export from Gramps 6.0.6 (2025).

**Observed behaviors:**
- `COPR` copyright tag in header
- Padded sequential XRef IDs: `@I0001@`, `@F0001@`, `@S0001@`
- `NAME` records with `TYPE birth` subrecord
- `CHAN` (change) records on each INDI/FAM with date and time
- Notes stored as references (`NOTE @N0000@`) to root-level NOTE records
- `SUBM` (submitter) record with empty NAME
- Standard-compliant output with minimal custom tags

### FamilySearch

Tested with real export from FamilySearch.org (2025).

**Observed behaviors:**
- Adds `_HASH` and `_LHASH` tags to each INDI and FAM record (MD5 checksums for change detection)
- Adds header note: `NOTE Unified System GEDCOM Standardizer 1.0`
- Reorders records: REPO, SOUR placed before INDI/FAM records
- Preserves original source header (doesn't claim authorship), so `Document.Vendor` is unknown on the fixture: FamilySearch vendor detection is tested only on `HEAD.SOUR` strings (`gedcom/vendor_test.go`), not on a header FamilySearch wrote
- Removes root-level NOTE records
- Removes SUBM (submitter) records
- Nicknames preserved as NICK subrecord (standard-compliant)

**Note**: Our FamilySearch fixture is GEDCOM 5.5.1, and the GEDCOM 7.0 spec examples in our test suite are from gedcom.io documentation, not real FamilySearch exports.

**Note (2026+)**: FamilySearch has retired its own family-tree download. [familysearch.org/innovate/export](https://www.familysearch.org/innovate/export) now states "GEDCOM export is no longer supported using this resource" and directs users to third-party apps in its Solution Gallery; the tool produced **GEDCOM 7** before it was withdrawn. The 5.5.1 fixture above is therefore the newest first-party FamilySearch export we can obtain, and a real FamilySearch GEDCOM 7 export is no longer acquirable directly — only indirectly, via a Solution Gallery app re-exporting FamilySearch-sourced data (which is what `edge-cases/legacy10-2025-export.ged` is).

### Encoding and Grammar Limitations

- **Recognised `CHAR` values.** Matched without regard to case, reading the whole value (`IBM PC` is one value, not `IBM`): `UTF-8`, `UTF8` and `UNICODE` (UTF-8, or UTF-16 when the bytes are UTF-16); `ASCII`; `ANSEL`; `UTF-16`, `UTF-16LE`, `UTF-16BE`; `ANSI`, `LATIN1`, `ISO-8859-1`, `WINDOWS-1252`, `CP1252`, `WIN-1252` (Windows-1252); `IBMPC`, `IBM PC`, `CP437`, `IBM-437` (CP437); `CP850`, `IBM-850` (CP850); `MACINTOSH`, `MAC`, `MACROMAN` (Mac OS Roman). Any other value, such as EasyTree's `IBM WINDOWS`, is read as UTF-8 and kept verbatim in `Header.Encoding` ([#735](https://github.com/cacack/gedcom-go/issues/735)).
- **`CHAR ANSI` names no code page.** It means the producing system's Windows code page, and Central European producers (Geneanet, Family Historian 7, Brother's Keeper 7) write it over Windows-1250 bytes. The decoder cannot tell the two apart and does not guess: it reads `ANSI` as Windows-1252 unless `DecodeOptions.ANSIEncoding` (`charset.ReaderOptions.ANSI`) names the code page, and `charset.EncodingWindows1250` then decodes `č`, `Č`, `ć`, `đ` correctly. Read as Windows-1252, those letters arrive as `è`, `È`, `æ`, `ð`, so a lenient decode reports one `AMBIGUOUS_CODEPAGE` warning at the first byte the two code pages read differently. That warning also fires on genuine Windows-1252 files holding such a byte (the FTM 17 export's `ñ`, which is `ń` in Windows-1250); naming `charset.EncodingLATIN1` silences it ([#759](https://github.com/cacack/gedcom-go/issues/759)). Pinned by the three `encoding/*-w1250.ged` fixtures and `TestCorpusVendorANSIOver1250`.
- **UTF-16 without a BOM is recognised only by its first line.** A file whose first four bytes are `0` and a space in UTF-16 (`30 00 20 00` or `00 30 00 20`) is read as UTF-16; one that opens with blank lines or leading whitespace before `0 HEAD` is not, and falls through to UTF-8 as before. Pinned by `gedcom7code/5/char_utf16{le,be}-1.ged` ([#735](https://github.com/cacack/gedcom-go/issues/735)).
- **A legacy `CHAR` over UTF-8 bytes is decoded as UTF-8.** When `CHAR` declares `ANSEL`, `ASCII`, or a Windows-1252 value (`ANSI`, `LATIN1`, `ISO-8859-1`, `WINDOWS-1252`, ...) and the first 64 KiB of input hold at least one valid multi-byte UTF-8 sequence and no invalid one, the file is decoded as UTF-8, as it is whenever a UTF-8 BOM is present, whatever `CHAR` says. Each override emits a `CHARSET_MISMATCH` warning on the `CHAR` line; `Header.Encoding` keeps the declared value and `Header.DetectedEncoding` names the encoding applied ([#709](https://github.com/cacack/gedcom-go/issues/709); the output side of the same hazard is [#425](https://github.com/cacack/gedcom-go/issues/425)). Only those 64 KiB are judged: a file that is UTF-8 there and turns to legacy bytes later fails UTF-8 validation at the first such byte.
- **Some standard tags are recognized but not decoded into typed fields.** At the `INDI` level, `ALIA`, `AFN`, `RFN`, `RIN`, `ANCI`, `DESI`, `SUBM`, and `INIL` are preserved in `Individual.Tags` only — no typed accessor yet. `INIL` stays that way by decision ([#386](https://github.com/cacack/gedcom-go/issues/386)): a typed initiatory ordinance needs a sixth `gedcom.LDSOrdinanceType` constant that no consumer reads. At the `FAM` level, `SUBM` and `ASSO` are the same case. `FACT` no longer is: `gedcom.Family` gained an `Attributes` field, so `FAM`-level `FACT` and `NCHI` decode into `Family.Attributes` and `CENS`/`RESI` into `Family.Events`, each with its `EVENT_DETAIL` ([#448](https://github.com/cacack/gedcom-go/issues/448)). None of these produce `UNKNOWN_TAG`, which is reserved for genuinely nonstandard tags ([#375](https://github.com/cacack/gedcom-go/issues/375)). The recognition tables for subordinate structures classify a small, enumerated set of standard tags as `UNKNOWN_TAG`: `FAMC` under `ADOP`/`BIRT`/`CHR`, and `CREA`/`REFN`/`UID` on the `REPO`/`SUBM`/`SNOTE` records. `NOTE` under an inline `OBJE` left this set when `MediaLink` began decoding it ([#470](https://github.com/cacack/gedcom-go/issues/470), [#472](https://github.com/cacack/gedcom-go/issues/472)). `docs/reference/gedcom-7-coverage.md` is the generated inventory — the `raw (flagged)` rows are exactly this set.
- **Levels above 99 are rejected, not clamped.** The GEDCOM level field is at most two digits, so the parser accepts levels 0-99 (`parser.MaxNestingDepth-1`) and drops anything deeper with a `CodeInvalidLevel` error — the line's content is lost. `CodeBadLevelJump` always means the opposite: the line was clamped and *kept*.
- **The nesting ceiling is not configurable.** It is fixed at `parser.MaxNestingDepth-1` (99) by the grammar's two-digit level field. `decoder.DecodeOptions.MaxNestingDepth` was an inert option that never lowered or raised it; v3 removed it ([#383](https://github.com/cacack/gedcom-go/issues/383)).
- **Spaces in identifiers are valid in GEDCOM 5.5 and 5.5.1, not in 7.0.** The 5.5 and 5.5.1 grammars list the space among pointer characters; the 7.0 `Xref` grammar does not. In a 5.5 or 5.5.1 document, `0 @N 1@ NOTE x` is accepted in strict and lenient mode without a diagnostic, and a value that is entirely such a pointer (`1 NOTE @N 1@`) decodes as a pointer — `@N 1@ see above` stays text. `gedcom.IsPointerXRefForVersion` is the rule. The decoder records the header's declared version in `Header.DeclaredVersion` (empty when the header declares none, so a guessed version never relaxes the grammar), and `Document.IsPointerXRef` applies it: `merge`, `Document.Subset` and the validator's broken-pointer check follow spaced pointers in a 5.5 or 5.5.1 document, as does `gedcom.VisitForVersion` given that version; `merge.Combine` gives the combined header doc2's declared version when doc1 declares none and carries no `GEDC` structure of its own, and the combined grammar then applies to doc1's records too, so a doc1 value such as `@home office@` becomes a pointer ([#591](https://github.com/cacack/gedcom-go/issues/591)). `gedcom.IsPointerXRef` and `gedcom.Visit` stay version-blind and reject spaces, as does `Document.IsPointerXRef` on a document built in code without `DeclaredVersion`. `converter.Convert` to 7.0 rewrites every identifier the 7.0 grammar rejects to a valid, collision-free one (`@N 1@` becomes `@N_1@`, or `@N_1_2@` if `@N_1@` is taken), `gedcom.Apply` updates every reference that exactly equals it, and the result declares 7.0 in `Header.DeclaredVersion` ([#590](https://github.com/cacack/gedcom-go/issues/590)). The parser alone does not know the version, so it reports every spaced identifier with an error wrapping `parser.ErrXRefContainsSpace`, and the decoder discards it once the version is known ([#579](https://github.com/cacack/gedcom-go/issues/579)).
- **`INVALID_XREF` covers three different outcomes.** An XRef containing a space in a document whose header does not declare GEDCOM 5.5 or 5.5.1 (`0 @NoTe ref@ NOTE x`), and a level-0 XRef with no closing `@` followed by a tag (`0 @I1 INDI`), are recovered and the record *kept* with a usable `Record.XRef`. A level-0 XRef with no tag — well-formed (`0 @I1@`), containing a space (`0 @I 1@`) or unterminated (`0 @I1`) — has no record type to recover, so the line keeps its pre-existing parse: the record is kept with `Type` set to the identifier (`"@I1@"`, `"@I1"`), `XRef == ""` and `Entity == nil`, absent from `Document.XRefMap`, and `GetIndividual` returns nil. Its subordinate lines stay under it rather than attaching to the preceding record, which is left exactly as written ([#398](https://github.com/cacack/gedcom-go/issues/398)); below level 0 a tagless line (`1 @X1@`) is still dropped, and its own subordinates attach to the line before it. Finally, an XRef on a structural line (`0 @X1@ HEAD`, `0 @X1@ TRLR`) becomes an ordinary record with `Type == "HEAD"`/`"TRLR"`, its identifier in `Document.XRefMap`, its subordinate lines intact, and `Entity == nil`: the GEDCOM grammar gives neither tag an identifier, so the line is not the document's header or trailer and the real header's typed fields are left alone ([#396](https://github.com/cacack/gedcom-go/issues/396)). A malformed identifier there (`0 @I1 HEAD`, `0 @I 1@ TRLR`) is recovered to the same shape ([#416](https://github.com/cacack/gedcom-go/issues/416)) and reported twice, once for the identifier and once for its placement — except a spaced identifier in a document declaring GEDCOM 5.5 or 5.5.1, where the space is valid and only the placement is reported. All of these surface as `CodeInvalidXRef` at `SeverityError`, so severity does not distinguish them — check `Record.Type` and `Document.XRefMap` if you need to know which happened.
- **A `HEAD`- or `TRLR`-typed record is inert downstream.** It carries no `Entity`, so `Document.Individuals()`, `Notes()`, and the other typed accessors skip it; `converter` and `merge` treat it as any other unrecognized record type (`merge` renumbers or prefixes its XRef on collision); `validator` reports nothing for it; and `encoder` writes it back as `0 @X1@ HEAD` after the real header, so decode → encode → decode is stable. `version.DetectVersion` ignores it too: a `GEDC`/`VERS` beneath it never sets `Document.Header.Version` ([#415](https://github.com/cacack/gedcom-go/issues/415)).
- **A recovered XRef is stored verbatim, so it may not be pointer-shaped.** `0 @I1 INDI` is recovered as `Record.XRef == "@I1"` — no closing `@` is invented, so re-encoding is byte-exact but `gedcom.IsPointerXRef` (which requires both delimiters) rejects the identifier. Every `@I1@` pointer elsewhere in the file therefore stays unresolved. `Document.GetIndividual("@I1")` works; `GetIndividual("@I1@")` does not. What the recovery buys is the diagnostic and a correctly typed record, not pointer resolution.
- **An XRef on a level >= 1 line lands on `gedcom.Tag.XRef`, not on a record.** Well-formed GEDCOM never puts an identifier there, so this only happens after recovery (`1 @I 1@ NOTE x`) or on input that was already odd (`1 @N1@ NOTE x`). The identifier is kept on the subordinate raw tag and re-encoded verbatim, so the document round-trips byte-exactly, but it is not a definition site: it never enters `Document.XRefMap` and `GetRecord` will not find it ([#395](https://github.com/cacack/gedcom-go/issues/395)). The re-encoded line stays as malformed as the input was — nothing is invented to make it parse. A subordinate XRef that *is* pointer-shaped and names a real record is remapped by `merge.RemapXRefs` along with every other reference to it. Two callers see the identifier that was previously invisible: `merge.RemapXRefs` rewrites it, and `gedcom.Document.Subset` now reports `unknown xref "@N9@" reachable from included records` for `1 @N9@ NOTE x` where no `@N9@` record exists — a call that used to succeed. That dangling reference was always in the file; dropping the identifier is what hid it, so surfacing it is the fix working, not a new failure.
- **`merge` skips a record whose recovered XRef is not pointer-shaped.** `merge.RemapXRefs` remaps only records whose `Record.XRef` passes `Document.IsPointerXRef`, the same rule `gedcom.Visit` applies to pointers. A recovered `@I1` (or a spaced identifier in a document that does not declare GEDCOM 5.5 or 5.5.1) keeps its identifier, the transform is not called for it and it gets no mapping entry; every other record is remapped as usual. No pointer can name such a record, so leaving it alone loses nothing. `merge.Combine` succeeds the same way, but if doc1 and doc2 both hold the same non-pointer identifier it cannot rename doc2's copy and returns a collision error ([#397](https://github.com/cacack/gedcom-go/issues/397), [#591](https://github.com/cacack/gedcom-go/issues/591)).
- **An unterminated XRef whose line holds a second `@` is not recovered.** Recovery requires exactly one `@` on the line, because every competing reading of a lone `@` carries a second one. `0 @N1 NOTE write to a@b.com` is genuinely ambiguous — the email's `@` could be the terminator — so it keeps its pre-existing parse (`@N1` becomes the tag) with no diagnostic. Widening the rule would let a later pointer pose as the terminator ([#385](https://github.com/cacack/gedcom-go/issues/385)).
- **GEDCOM 7.0 text that is a pointer once trimmed reads back as a pointer.** The decoder trims a `NOTE` (or 5.x `SOUR`) value before its pointer test, so a padded pointer such as `1 NOTE  @N1@` keeps its link ([#426](https://github.com/cacack/gedcom-go/issues/426)). For 5.5 and 5.5.1 the encoder escapes text that would read that way, but the 7.0 rule doubles only a leading `@`, so inline note text `" @I1@ "` is written as `1 NOTE  @I1@ ` and decodes as `NoteXRefs: ["@I1@"]` with no inline note ([#1022](https://github.com/cacack/gedcom-go/issues/1022)). Closing the gap means narrowing the padded-pointer reading for 7.0, which would change how such input decodes.
- **Payload-grammar strictness is deliberately out of scope for the decoder.** Invalid enum casing, malformed media types, out-of-range date parts, and similar payload-grammar violations are tolerated and preserved losslessly per ADR 0007 (error transparency) rather than rejected. Enforcing them is validator territory (ADR 0008 pluggable rules); peer libraries' `*-invalid.ged` strictness fixtures were reviewed and intentionally not vendored.

## How We Test Compatibility

This section explains how compatibility claims in this document are verified, enabling you to audit our process or reproduce tests locally.

### Where Sample GEDCOMs Live

Test files are organized under `testdata/` by GEDCOM version and purpose:

```
testdata/
├── gedcom-5.5/          # GEDCOM 5.5 samples
│   └── torture-test/    # Comprehensive TGC55* validation suite
├── gedcom-5.5.1/        # GEDCOM 5.5.1 samples (EMAIL/FAX/WWW tags; 46 MiB scale fixture longsword.ged)
├── gedcom-7.0/          # GEDCOM 7.0 samples
│   └── familysearch-examples/  # Official FamilySearch edge cases
├── gedcom7code/         # Vendored gedcom7code/test-files suite: matched 5.5.1 (5/) and 7.0 (7/) conversion pairs
├── oxidged/             # Vendored oxidged "every structure" files for 5.5.1 and 7.0
├── spec/                # Vendored specification tables that coverage reports and grammar checks are generated from
├── encoding/            # Character encoding tests (UTF-8, UTF-16, ANSEL, CP1252/CP437 vintage exports)
├── edge-cases/          # Structural edge cases, vendor-specific exports, structural torture fixtures
│   └── vendor-*.ged     # Vendor-specific custom tag tests
└── malformed/           # Invalid files for error handling tests
```

See [`testdata/README.md`](../../../testdata/README.md) for complete attribution, licensing, and descriptions of each file.

### What "Synthetic" Means

Files marked with 🧪 (synthetic) in the compatibility matrix are:

- **Created by this project** specifically to test parsing patterns
- **Not exports from actual software** - they simulate expected patterns based on documentation
- **Privacy-safe** - contain only fictional test data
- **License-clear** - created under this project's MIT license

Why synthetic files? Real exports may contain sensitive personal information, and obtaining properly-licensed samples from every vendor version is impractical. Synthetic files let us test known patterns without these constraints.

**Important**: Synthetic tests verify that we *can* parse documented patterns, not that we *have* parsed real-world exports. When the compatibility matrix shows 🧪, treat it as "expected to work based on documentation" rather than "verified with production files."

### What "Round-Trip Fidelity" Means

Round-trip testing verifies: **decode -> encode -> decode produces semantically equivalent documents**.

**What IS preserved** (semantic equivalence):
- Record hierarchy and nesting structure
- Cross-references (XRefs) and their resolution
- Tag values and data content
- Custom/vendor-specific tags
- All typed entities (individuals, families, sources, etc.)
- The header structure, including `SCHMA`, `SUBM`, `DEST`, `COPR`, the `SOUR`
  subtree and header notes

**Tolerated differences** (not considered failures):
- Line ending normalization (CR/LF/CRLF)
- Whitespace in certain contexts
- Tag ordering within a record (when spec allows)
- The `CHAR` declaration, which always reads `UTF-8`

**On the `CHAR` declaration.** Output is always UTF-8: the encoder transcodes a
non-UTF-8 input on the way in and does not convert back. The `HEAD.CHAR` line
therefore declares `UTF-8` rather than the source charset, in every version. It
used to echo the source, which produced files this library could not re-read —
an ANSEL declaration over UTF-8 bytes had the ANSEL table applied a second time.

GEDCOM 5.5 has no legal token for UTF-8 (`ANSEL`, `ASCII` or `UNICODE` only),
and `UNICODE` conventionally denotes UTF-16, so no in-spec value describes what
a 5.5 file from this library actually contains. Declaring the encoding that was
written is the reading that keeps the file readable; consumers requiring a
strictly in-spec 5.5 charset should convert the output themselves.

**How round-trip is tested**:

Use `gedcomtesting.AssertRoundTrip`, which decodes, re-encodes, decodes again,
and compares the two documents recursively — records, values and subordinate
tags, ignoring only `LineNumber`:

```go
import gedcomtesting "github.com/cacack/gedcom-go/v3/gedcom/testing"

func TestMyGEDCOM(t *testing.T) {
    data, _ := os.ReadFile("family.ged")
    gedcomtesting.AssertRoundTrip(t, data)
}
```

`CheckRoundTrip` is the non-test equivalent, returning a `*RoundTripReport`
that lists each difference.

Both decode in strict mode, so a malformed line fails the check with its
`*parser.ParseError` instead of being recovered. Lenient recovery would rewrite
the input before the comparison and hide the loss.

`Header.Tags` are compared unconditionally. They were gated behind
`WithHeaderTagComparison()` while the encoder rebuilt `HEAD` from a few scalar
fields; that option was removed in v3.

One limit still applies: the comparison is between two decoded documents, so
information lost identically by both decode passes is not visible to it.
`byte_roundtrip_test.go` closes that gap by comparing against the original
bytes.

Round-trip tests exist throughout the codebase:
- `encoder/encoder_test.go` - `TestEncodeRoundtrip`
- `gedcom_api_test.go` - `TestRoundTrip`
- `encoder/entity_writer_test.go` - Various `TestRoundTrip*` tests
- `encoder/streaming_test.go` - `TestStreamEncoder_RoundTrip`

### How to Reproduce Tests Locally

**Run the full test suite** (includes round-trip tests):

```bash
make test
```

**Run round-trip tests specifically**:

```bash
go test ./... -run TestRoundTrip -v
```

**Run tests against a specific GEDCOM version**:

```bash
# GEDCOM 5.5 torture test suite
go test ./decoder -run TestTortureTestSuite -v

# GEDCOM 7.0 tests
go test ./decoder -run "70|Gedcom7" -v
```

**Run with coverage** to see what code paths are exercised:

```bash
make test-coverage
```

### Adding New Vendor Test Files

To contribute a test file from your genealogy software:

1. **Export a GEDCOM** from your software
2. **Review for sensitive data** - remove or anonymize personal information
3. **Place in appropriate directory**:
   - `testdata/edge-cases/vendor-<software>.ged` for vendor-specific tests
   - `testdata/gedcom-<version>/` for version-specific tests
4. **Update `testdata/README.md`** with:
   - Filename and size
   - Source software name and version
   - What the file tests (custom tags, specific features)
   - License/attribution information
5. **Add tests** that exercise the new file:
   ```go
   func TestParseVendorNewSoftware(t *testing.T) {
       f, err := os.Open("testdata/edge-cases/vendor-newsoftware.ged")
       if err != nil {
           t.Fatal(err)
       }
       defer f.Close()

       doc, err := decoder.Decode(f)
       if err != nil {
           t.Fatalf("Decode() error = %v", err)
       }
       // Verify expected custom tags, structure, etc.
   }
   ```

See the "Contributing Test Files" section above for what vendor exports are most needed.

## Related Documentation

- [Vendor Extensions](../../guides/vendor-extensions.md) - Per-tag reference for vendor-specific extensions, typed accessors, and validation
- [GEDCOM Version Differences](../../reference/gedcom-versions.md) - Detailed spec differences
- [Test Data README](../../../testdata/README.md) - Complete test file documentation
- [API Stability](api-stability.md) - Stability guarantees and what may change in a minor release
