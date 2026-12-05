# GEDCOM Version Converter

The converter package provides bidirectional conversion between GEDCOM versions 5.5, 5.5.1, and 7.0.

## Overview

The GEDCOM specification has evolved through multiple versions, each with different features and requirements. This converter enables:

- **Upgrading** documents to newer versions (5.5 -> 5.5.1 -> 7.0)
- **Downgrading** documents to older versions (7.0 -> 5.5.1 -> 5.5)
- **Tracking** all transformations and data loss in a detailed report

## Quick Start

```go
import (
    "github.com/cacack/gedcom-go/v3/converter"
    "github.com/cacack/gedcom-go/v3/decoder"
    "github.com/cacack/gedcom-go/v3/gedcom"
)

// Load a GEDCOM 5.5 file
doc, _ := decoder.Decode(reader)

// Convert to GEDCOM 7.0
converted, report, err := converter.Convert(doc, gedcom.Version70)
if err != nil {
    log.Fatal(err)
}

// Check what changed
fmt.Println(report)
```

## API Reference

### Convert

```go
func Convert(doc *gedcom.Document, targetVersion gedcom.Version) (*gedcom.Document, *gedcom.ConversionReport, error)
```

Converts a document to the target version using default options. The original document is not modified; a deep copy is created for conversion.

When the document is already at the target version, it is returned as-is and the report is empty. The exception is 7.0 → 7.0: XRefs the 7.0 grammar rejects (`0 @i 2@ INDI`) are normalized on a copy exactly as in [XRef normalization](#upgrade-to-gedcom-70), pointers included, and each rename is a `Normalized` note, so converting to 7.0 always yields valid 7.0 identifiers. No other transformation runs. A dangling pointer containing a space (`1 NOTE @X 9@`) is not a pointer under the 7.0 grammar a 7.0 header declares, so it is left as-is. A 7.0 → 7.0 call therefore returns the input itself when nothing needs renaming and a copy otherwise, so do not rely on the result's pointer identity.

### ConvertWithOptions

```go
func ConvertWithOptions(doc *gedcom.Document, targetVersion gedcom.Version, opts *ConvertOptions) (*gedcom.Document, *gedcom.ConversionReport, error)
```

Converts a document with custom options for fine-grained control over the conversion process.

A document already at the target version is handled as described under [Convert](#convert); apart from `Context`, the options do not apply on that path.

### ConvertOptions

| Option | `DefaultOptions` | Description |
|--------|------------------|-------------|
| `Context` | `nil` | Cancellation and timeout control (checked on the same-version path too) |
| `Validate` | `true` | Run validation on converted document |
| `StrictDataLoss` | `false` | Fail if any data would be lost |
| `ReportPreservedTags` | `true` | Itemise each preserved vendor/unknown tag in the report. Report-only — tags are preserved either way |
| `MapEXIDToVendorTags` | `true` | On a 7.0 downgrade, map a FamilySearch ARK EXID to `_FSFTID` instead of recording it as data loss |

Vendor and unknown tags are always preserved; `ReportPreservedTags` only
controls whether the report lists them. The converter does remove what the
target version cannot represent: on a downgrade from 7.0, negative assertions,
`@VOID@` pointers, 7.0-only tags and other structures the target does not
define; on an upgrade, submission records and structures 7.0 does not define
(see [Data Loss Reference](#data-loss-reference)). None of the options turns
that off. Each removal is a `Dropped` note whose `Removed.Lines` holds the
lines taken out, so a caller can show or keep them; `StrictDataLoss` refuses
the conversion instead.

`nil` and a wholly zero `&converter.ConvertOptions{}` both mean "use the
defaults". A **partially** populated literal does not — each field you leave
out takes its own zero value, so start from `DefaultOptions()` to change one
setting:

```go
opts := converter.DefaultOptions()
opts.StrictDataLoss = true  // Fail on any data loss
converted, report, err := converter.ConvertWithOptions(doc, gedcom.Version70, opts)
```

## Version-Specific Transformations

### Upgrade to GEDCOM 7.0

| Transformation | Type | Description |
|---------------|------|-------------|
| CONC removal | `CONC_REMOVED` | Line continuations merged into single values, at any depth, including those continuing a level-0 line such as a 5.x `NOTE` record's text |
| XRef normalization | `XREF_UPPERCASE` | Cross-references rewritten to the 7.0 form `@[A-Z0-9_]+@`: uppercased, other characters (such as 5.5.1 spaces) replaced by `_`, and a `_2`, `_3`, ... suffix added on collision with an existing record or pointer (never `@VOID@`); pointers follow, and each rewrite is a `Normalized` note. A record named `@VOID@`, an ordinary 5.5/5.5.1 identifier but the 7.0 null pointer, is renamed the same way (`@VOID_2@`) so its pointers do not become null; a `@VOID@` pointer no record defines stays the null pointer. A pointer to an undefined XRef joins a record only when they differ by ASCII case alone, otherwise it gets its own identifier. A dangling spaced pointer (`1 NOTE @X 9@`) is rewritten only when the source header declares 5.5 or 5.5.1 in `GEDC.VERS`; without that declaration it is left as-is. `Count` includes rewritten dangling pointers |
| Note records | `NOTE_RECORD_TO_SNOTE` | `0 @N1@ NOTE` records become `0 @N1@ SNOTE` shared note records (the typed `Note` becomes a `SharedNote`); each is a `Normalized` note |
| Note pointers | `NOTE_POINTER_TO_SNOTE` | `NOTE @N1@` pointers to a converted note record become `SNOTE @N1@`, at any level; inline note text and pointers no record defines stay `NOTE` |
| Media types | `MEDIA_TYPE_MAPPED` | Legacy formats (JPG) converted to IANA (image/jpeg) |
| Date calendars | `DATE_CALENDAR_CONVERTED` | Calendar escapes (`@#DJULIAN@`) converted to keywords (`JULIAN`) |
| Date epochs | `DATE_EPOCH_CONVERTED` | `B.C.`, `BC` and `B.C.E.` spelled `BCE`; see [Date epochs and phrases](#date-epochs-and-phrases) |
| Date phrases | `DATE_PHRASE_CONVERTED` | `INT <date> (<phrase>)` becomes `DATE <date>` + `PHRASE`, `(<phrase>)` an empty `DATE` + `PHRASE` |
| Date written form | `DATE_WRITTEN_FORM_CONVERTED` | Dates written in capitals without leading zeros (`abt 1923` → `ABT 1923`, `07 Jun 1882` → `7 JUN 1882`); see [Date epochs and phrases](#date-epochs-and-phrases) |
| Enumerations | `ENUMERATION_CONVERTED` | Enumerated payloads translated to the 7.0 vocabulary (`PEDI birth` → `PEDI BIRTH`, `ASSO.RELA` → `ROLE`, `AGE CHILD` → `AGE < 8y` + `PHRASE`); see [Enumeration Mappings](#enumeration-mappings) |
| Vendor `_UID` | `UID_FROM_VENDOR_TAG` | A `_UID` tag becomes the 7.0 `UID` it standardised wherever 7.0 defines `UID`: at level 1 of an `INDI`, `FAM`, `SOUR`, `REPO`, `OBJE`, `SNOTE` or `SUBM` record, and at level 2 under an individual or family event or attribute. A `_UID` elsewhere (under `NAME`, say) stays an extension. The value is carried unchanged, as 7.0 asks for an existing identifier; each rename is a `Normalized` note, naming the enclosing event for a nested one |
| `RESN` | `RESTRICTION_VALUES_MAPPED` | Restriction notice keywords at any level become upper case (`privacy` -> `PRIVACY`); a `Normalized` note each. A value that is not `confidential`, `locked` or `privacy` is left as written |
| Vendor `_FREL`/`_MREL` | `PEDIGREE_FROM_VENDOR_TAG` | A child's `FAMC` gains a `PEDI` from the `_FREL`/`_MREL` under the family's `CHIL` when the mapping is unambiguous: each parent the family names has a relationship, all map to one value (`Adopted`, `Foster`, `Sealing`), and it is not `Natural`/`Birth`. `Step`, `Guardian` and other values have no `PEDI` and add none; a `FAMC` that already has a `PEDI` is kept. The vendor tags stay; each `PEDI` added is a `Normalized` note |
| Vendor `_MARNM` | `MARRIED_NAME_FROM_VENDOR_TAG` | A `NAME` with `_MARNM` is followed by a new `NAME` with `TYPE MARRIED`: the original name with the `_MARNM` surname in place of its own, or the `_MARNM` value itself when it is a full name (has a slash). A matching `TYPE MARRIED` name already present is not added again. `_MARNM` stays; each name added is a `Normalized` note |
| Inline source citations | `INLINE_SOUR_TO_RECORD`, `EMPTY_SOUR_TO_VOID` | A citation whose payload is a source description rather than a pointer (5.5/5.5.1 `SOUR <description>`) becomes a pointer to a new `SOUR` record at the first free `@S<n>@`, placed just before the citing record, whose `NOTE` holds the description; the citation's `TEXT` lines move, in order, under its `DATA` (added if absent), and everything else stays on the citation, as the gedcom7code suite (`sour-1.ged`) gives. An empty `SOUR` citation cites no record and points to `@VOID@` instead. A `SOUR` in an extension record or beneath an extension tag (`_TAG`) is not a citation and is left as it is. Each is a `Normalized` note at the citation's path |
| Inline media links | `INLINE_OBJE_TO_RECORD` | An `OBJE` link with no pointer, carrying its `FILE` in place (5.5.1 `FILE`/`FORM`/`TITL`, or 5.5 `FORM` beside `FILE`), becomes a new `OBJE` record at the first free `@O<n>@` and a pointer to it, as the 7.0 migration guide gives; a link-level `TITL` and `FORM` go under the first `FILE`, `NOTE` and extensions stay at record level. A link with no `FILE` is left as it is, less what 7.0 does not define under it (from 5.5, its `FORM`). An `OBJE` in an extension record or beneath an extension tag (`_TAG`) is left as it is too, since the specification does not define its substructures. Each is a `Normalized` note at the link's path |
| `AFN`, `RFN`, `RIN` | `IDENTIFIER_TO_EXID` | A record's level-1 `AFN`, `RFN` or `RIN` becomes an `EXID` with the registered `TYPE`: `https://gedcom.io/terms/v7/AFN`; `.../RIN#<HEAD.SOUR>` (no fragment when the header names no source system); `.../RFN#<resource>` with the value after the resource's colon (`RFN Resource:5431` -> `EXID 5431`), or the bare `RFN` URI and the whole value when there is no colon. Each is a `Normalized` note |
| `FONE`, `ROMN` | `NAME_VARIATION_TO_TRAN` | A phonetic or romanized variation whose `TYPE` names a language becomes a `TRAN` with that `LANG` (`ROMN` + `TYPE romaji` -> `TRAN` + `LANG ja-Latn`), a `Normalized` note each; the rest are dropped. See [Name variations](#name-variations-fone-romn) |
| `LANG` | -- | `HEAD.LANG` and `SUBM.LANG` language names become BCP 47 tags (`English` -> `en`, case-insensitive), a `Normalized` note each. A value already tag-shaped is left alone; any other name is kept verbatim with an `Approximated` note |
| 5.5 `OBJE` records | -- | From 5.5, or from a 5.5.1 file written in the 5.5 layout: a record written with a `FILE` beside its level-1 `FORM` and `TITL` (5.5 itself has no `FILE` in the record; producers such as Family Historian add one) gets the `FORM` and `TITL` moved under its first `FILE`, a `Normalized` note per record (for a record with no `Tags`, `MediaObject.Form` and `.Title` move to the first file, each where that file has none of its own). From 5.5, a record with no `FILE` is left to the next row, which drops its `BLOB`, `FORM` and `TITL` (for a record with no `Tags`, whatever `MediaObject.Form` and `.Title` could not move); from 5.5.1, which does not define them, what could not move is kept as written |
| Empty repository citations | `EMPTY_REPO_TO_VOID` | A source record's `REPO` with no pointer (5.5.1 allows one to carry a `NOTE` or `CALN` for an unrecorded repository) points to `@VOID@`, the 7.0 null pointer, keeping its substructures; a `Normalized` note each |
| Version-foreign structures | `FOREIGN_STRUCTURES_DROPPED` | See [Version-foreign structures](#version-foreign-structures) |
| `@` escaping | `AT_SIGN_REESCAPED` | 5.x doubles every literal `@` in text, 7.0 only a leading one, so every raw text value is rewritten for 7.0 (`a@@b` -> `a@b`; `@@lead` and a leading `@@` on a `CONT` line stay). Pointers, tag names, XRefs and 5.x escape sequences such as an unmapped `@#DROMAN@` are left as they are; each rewrite is a `Normalized` note |
| Header update | `VERSION_UPGRADE` | Header version updated to 7.0 |

### Upgrade 5.5 to 5.5.1

| Transformation | Type | Description |
|---------------|------|-------------|
| Header update | `VERSION_UPGRADE` | Header version updated to 5.5.1 |
| Vendor `_FREL`/`_MREL` | `PEDIGREE_FROM_VENDOR_TAG` | As for the upgrade to 7.0, with the `PEDI` value in lower case (`adopted`) |
| GEDC.FORM | `GEDC_FORM_ADDED` | `2 FORM LINEAGE-LINKED` added under `GEDC` when missing |
| Inline multimedia links | -- | 5.5 gives a link's `FORM` beside its `FILE`, 5.5.1 beneath it: the `FORM` moves under the link's first `FILE`, a `Normalized` note per link; the link's `TITL` stays |
| 5.5 `OBJE` records | -- | As for the upgrade to 7.0: a record's level-1 `FORM` and `TITL` move under its first `FILE`, and a record with no `FILE` is left to the version-foreign row |
| Media types | `MEDIA_TYPE_MAPPED` | The 5.5 formats 5.5.1 respells become its spelling (`jpeg` -> `jpg`, `tiff` -> `tif`), a `Normalized` note each |
| LDS ordinance `STAT` | -- | 5.5.1 removed 5.5's `CLEARED` and `QUALIFIED` and `CONL`'s `INFANT`; such a value is kept, a `Preserved` note and `Enumerated values` data loss |
| Version-foreign structures | `FOREIGN_STRUCTURES_DROPPED` | See [Version-foreign structures](#version-foreign-structures) |

### Downgrade from GEDCOM 7.0

| Transformation | Type | Description |
|---------------|------|-------------|
| Newlines to CONT | `CONT_EXPANDED` | Embedded newlines expanded to CONT tags |
| `@` escaping | `AT_SIGN_REESCAPED` | Every literal `@` in a raw text value doubled for 5.x (`a@b` -> `a@@b`, `@@lead` stays), before `CONC` splitting so no pair is split; pointers are left as they are. Each rewrite is a `Normalized` note |
| Long lines to CONC | `CONC_ADDED` | A value line too long for 5.x's 255-character limit split onto CONC tags, between two non-spaces, including a level-0 `SNOTE` record's text; each split value is a `Normalized` note |
| Media types | `MEDIA_TYPE_MAPPED` | IANA formats converted to legacy |
| Date calendars | `DATE_CALENDAR_CONVERTED` | Calendar keywords (`JULIAN`) converted to escapes (`@#DJULIAN@`) |
| Date epochs | `DATE_EPOCH_CONVERTED` | `BCE` spelled `B.C.` |
| Date phrases | `DATE_PHRASE_CONVERTED` | `DATE <date>` + `PHRASE` becomes `INT <date> (<phrase>)`, an empty `DATE` + `PHRASE` becomes `(<phrase>)` |
| Exact date digits | `DATE_EXACT_DIGITS_CONVERTED` | An exact date (`HEAD.DATE`, `HEAD.SOUR.DATA.DATE`, `CHAN.DATE`, `CREA.DATE`, an ordinance's `STAT.DATE`) is written with the 1- or 2-digit day and 3- or 4-digit year 5.x allows: `1 JAN 02000` becomes `1 JAN 2000`, `9 FEB 23` becomes `9 FEB 023`; a `Normalized` note each. A year of more than 4 digits is kept and is a `Preserved` note |
| `ASSO.TYPE` | `ASSO_TYPE_ADDED` | To 5.5 only, which requires it: `TYPE INDI` added beneath each individual's `ASSO` that has none |
| `RESN` | `RESTRICTION_VALUES_MAPPED` | Restriction notice keywords at any level become lower case (`LOCKED` -> `locked`); a `Normalized` note each. 5.x takes one value, so a 7.0 list (`CONFIDENTIAL, LOCKED`) keeps its most protective keyword (privacy, then confidential, then locked) and the rest is reported as `DataLoss` (`RESN restriction lists`). 5.5 defines `locked` and `privacy` only, so to 5.5 a kept `confidential` is a `Preserved` note in place of the `Normalized` one and `RESN restriction values` data loss |
| Enumerations | `ENUMERATION_CONVERTED` | Enumerated payloads translated to the 5.x vocabulary (`PEDI BIRTH` → `PEDI birth`, `ASSO.ROLE` → `RELA`); see [Enumeration Mappings](#enumeration-mappings) |
| `EXID` to `AFN`, `RFN`, `RIN` | `EXID_TO_IDENTIFIER` | The inverse of the upgrade's `IDENTIFIER_TO_EXID`, so the identifiers survive 5.x -> 7.0 -> 5.x: a record's level-1 `EXID` whose only standard subordinate is a `TYPE` of `https://gedcom.io/terms/v7/AFN`, `.../RFN` or `.../RFN#<resource>` (`EXID 5431` -> `RFN Resource:5431`), or `.../RIN` with no fragment or the header's `SOUR` as fragment, becomes that tag, keeping any extension structures beside the `TYPE` (the upgrade carries a 5.x tag's own `_` structures onto its `EXID`), where the target grammar defines it on the record (`AFN` on an `INDI`, `RFN` on an `INDI` or `SUBM`, `RIN` on every record). 5.x allows each tag once per record, so only the first such `EXID` per tag is mapped, and none when the record already has the tag. Each is a `Normalized` note, and not data loss. Any other `EXID` (another `TYPE`, a `RIN` from another system, another standard subordinate or one beneath the `TYPE`, a second `EXID` for the same tag) is still dropped. A record built in code (no `Tags`) whose `ExternalIDs` hold such an identifier is first given the `Tags` the encoder writes for it, read back as `Decode` reads them, since only `Tags` can carry `AFN`, `RFN` and `RIN`; it then converts as a decoded record does, and its converted record has `Tags` |
| Repository citations of `@VOID@` | `VOID_REPO_TO_EMPTY` | The inverse of the upgrade's `EMPTY_REPO_TO_VOID`: a source record's `REPO @VOID@` with substructures becomes a `REPO` with no pointer, keeping its `NOTE` and `CALN`, so a 5.x round trip through 7.0 keeps them. A `Normalized` note each to 5.5.1; 5.5 requires the pointer, so there the `REPO` is kept with none and each is a `Preserved` note. A bare `REPO @VOID@` has nothing to keep and is dropped as every other `@VOID@` pointer is |
| `UID` to vendor `_UID` | `UID_TO_VENDOR_TAG` | Every `UID` tag, at any level, becomes `_UID`, the extension 5.5.x producers use for the same identifier; each is a `Normalized` note, and `UID` is not data loss |
| `LANG` | -- | `HEAD.LANG` and `SUBM.LANG` BCP 47 tags become 5.x language names by primary subtag: `de` -> `German` is `Normalized`, `en-US` -> `English` (region lost) is `Approximated`. A value already a 5.x name is left alone; a tag with no name is kept verbatim with an `Approximated` note |
| `HEAD.SOUR` | `HEAD_SOUR_ADDED` | Added as `gedcom-go` when the header names no source system (required by 5.5 and 5.5.1) |
| `HEAD.SUBM` | `HEAD_SUBM_ADDED`, `SUBM_RECORD_ADDED` | Added when missing (required by 5.5 and 5.5.1), pointing at the first `SUBM` record; when there is none, a `SUBM` record with `NAME Unknown` is added at the first free `@SUBM<n>@` |
| Version-foreign structures | `FOREIGN_STRUCTURES_DROPPED` | See [Version-foreign structures](#version-foreign-structures) |
| `OBJE` records to inline links | `OBJE_RECORD_TO_INLINE` | To 5.5 only. A 5.5 `OBJE` record has no `FILE` (it embeds a `BLOB`), so each pointer to a record with a `FILE` becomes one inline link per `FILE`, in the 5.5 order `FORM`, `TITL` (the pointer's own, else the file's), `FILE`, then the record's `NOTE`s, and the record is removed. A `Normalized` note per pointer. What no inline link holds (the record's `REFN`, `RIN`, `CHAN`, extensions; a file's `FORM.MEDI`; a file's `TITL` when every pointer has its own) is a `Dropped` note and `OBJE record structures` data loss; a record no structure points to is a `Dropped` note and `Unlinked OBJE records` data loss. A record with no `FILE`, or no `Tags`, is left as it is. So is one a record with no `Tags` points to, since that pointer is written from the entity and would dangle (`OBJE records with typed pointers` data loss; a record the downgrade emptied of every tag is not one, as it is written as its XRef alone), and one whose links would take the document past about a million copied tags (`Oversized OBJE records` data loss); each is a `Preserved` note, as its `FILE` is not valid 5.5 |
| `TIME` zone | -- | 5.x has no UTC marker, so a `TIME`'s trailing `Z` (`15:43:20.48Z`) is removed from every `TIME` left in the header's and each record's `Tags` (the typed `Header.Time` of a header with no `Tags`), an `Approximated` note each |
| Header update | `VERSION_DOWNGRADE` | Header version updated |
| GEDC.FORM | `GEDC_FORM_ADDED` | `2 FORM LINEAGE-LINKED` added under `GEDC` when missing (required by 5.5 and 5.5.1) |

### Version-foreign structures

Between 7.0 and either 5.x version, and from 5.5 to 5.5.1, after every mapping above, the converter removes each
structure the source version defines and the target does not, with its
subordinate lines, from the header and every record's `Tags`: 7.0's `SDATE`,
`INIL`, `CROP`, `FAM.FACT`, `ASSO` under an event or a family, `TIME` on an
event date, `NOTE.LANG`/`MIME`/`SOUR`, `TEXT.LANG`/`MIME`, `PLAC.LANG`,
`SUBM.REFN`, `OBJE.RESN`, `NCHI` substructures and the header note's
`TRAN`, `MIME` and `LANG` on a downgrade; to 5.5 also every event's and the
family record's `RESN` (5.5 has `RESN` on the individual record only), event
`EMAIL`/`FAX`/`WWW`/`RELI`, and `PLAC.MAP`; to 5.5.1 also a multimedia
pointer's `TITL`, since 5.5.1 gives `TITL` to an inline link only. On an upgrade, 5.5.1's and 5.5's
`HEAD.FILE`; from 5.5 also a family event's `AGE`, `PLAC.SOUR`, `ASSO.TYPE`
and an `OBJE` record's `BLOB`, `FORM` and `TITL`, and to 7.0 the `SOUR`
beneath a note pointer, which becomes an `SNOTE` that has no substructures.
From 5.5 to 5.5.1, the same family event `AGE`, `PLAC.SOUR`, `ASSO.TYPE`
and `OBJE` record `BLOB`, `FORM` and `TITL`, plus a record's chained `OBJE`,
an inline link's `NOTE` and every note's `SOUR`
([#1091](https://github.com/cacack/gedcom-go/issues/1091)).
Each is a `Dropped` note at its full path (`Family @F1@ > MARR > SDATE`), and
each parent.tag pair one data loss entry (`MARR.SDATE structures`) naming the
records it was dropped from.

GEDCOM 7.0 requires a `TYPE` under an individual's `EVEN`, `FACT` and `IDNO`
and a family's `EVEN` and `FACT`; 5.x does not. On an upgrade, each one
with no `TYPE` is kept as written, since nothing in the source says what the
`TYPE` would be, and is a `Preserved` note at the path its `TYPE` belongs
(`Individual @I1@ > IDNO > TYPE`): the output is not valid 7.0 there.
Likewise, from 5.5 to 5.5.1 or 7.0, a `REPO` record with no `NAME`, an
`OBJE` record with no `FILE` (a 5.5 record embeds a `BLOB` instead) and an
LDS ordinance's `STAT` with no `DATE` are kept and each is a `Preserved` note
at the missing structure's path (`Repository @R1@ > NAME`).

What counts as foreign is generated from the vendored specification files
(`testdata/spec/*/substructures.tsv`) into `converter/structures_gen.go` by
`go generate ./converter`: the pairs (superstructure, tag) the target has no
structure for wherever their superstructure is reached, and, where that
depends on where the superstructure sits (7.0 allows `TIME` on every exact
date, 5.5.1 only on a `CHAN` date), the triples with the superstructure's
parent. A tag is read in its source context, so an extension tag, a
nonconforming tag and everything under either are kept, as are `CONT` and
`CONC`. Two pairs are left to the enumeration translation, which maps rather
than drops them: `ASSO.RELA`/`ROLE` and, between 7.0 and 5.5.1, the record
`FILE.FORM.TYPE`/`MEDI` (5.5 has no `FORM.TYPE`, so `MEDI` is dropped).
An inline source citation's `TEXT` is not dropped: it has moved under the
citation's `DATA` by then (`INLINE_SOUR_TO_RECORD`). A
record with no `Tags` is written from its entity and not walked. To 5.5, an
`OBJE` record's `FILE` is kept for the inline-link conversion above rather
than dropped ([#794](https://github.com/cacack/gedcom-go/issues/794)).

Every conversion sets the header's `GEDC.VERS` to the target version, rewriting
any existing `VERS` under any `GEDC`. If no `GEDC` has a `VERS`, one is added
under the first `GEDC`, keeping its other children (`FORM` is kept for 5.5 and
5.5.1 targets but dropped for 7.0, which removed it). A header with no `GEDC`
gets one added. A 5.5 or 5.5.1 target's `GEDC` always carries
`FORM LINEAGE-LINKED`, after `VERS`.

The header's level-1 structures are then put in the target version's grammar
order -- `SOUR, DEST, DATE, SUBM, SUBN, FILE, COPR, GEDC, CHAR, LANG, PLAC,
NOTE` for 5.5/5.5.1, `GEDC, SCHMA, SOUR, DEST, DATE, SUBM, COPR, LANG, PLAC,
NOTE` for 7.0 -- each moving with its subordinate lines. Structures the target
grammar does not define (extensions, or `FILE` in 7.0) go last in source order.
A same-version conversion returns the document unchanged, so its header keeps
the source's order. The one header repair it makes is `VERS`: a `GEDC` with no
`VERS` (such a header is detected by tag fallback) gets `2 VERS <target>` added
as its first child, on a copy. A header with no `GEDC`, or one that already
declares `VERS`, is left as it is.

## Media Type Mappings

When converting between versions, the `FORM` of each multimedia record's
`FILE` (and, to 7.0, of each `FILE.TRAN`) is mapped in `Record.Tags`, so the
output and the re-derived `MediaFile.Form` carry it. To 5.x, so is the `FORM` of
each inline `OBJE` link, including the links a 7.0 -> 5.5 conversion makes from
`OBJE` records. A changed value is an `Approximated` note. A value with no
mapping is left as it is and is a `Preserved` note, since it is not a valid
`FORM` in the target: to 7.0, a legacy value with no IANA media type (5.5.1's
`pcx` and `ole`); to 5.x, a media type with no legacy format (`audio/mp3`).
To 5.5, whose `MULTIMEDIA_FORMAT` spells it in full, `image/jpeg` becomes
`JPEG` rather than `JPG`:

| Legacy (5.5/5.5.1) | IANA (7.0) |
|-------------------|------------|
| JPG, JPEG | image/jpeg |
| PNG | image/png |
| GIF | image/gif |
| TIFF, TIF | image/tiff |
| BMP | image/bmp |
| MP3 | audio/mpeg |
| WAV | audio/wav |
| MP4 | video/mp4 |
| MPEG, MPG | video/mpeg |
| AVI | video/x-msvideo |
| PDF | application/pdf |
| TXT, TEXT | text/plain |

## Date Calendar Mappings

GEDCOM 5.5/5.5.1 marks a date's calendar with an escape; GEDCOM 7.0 uses a
keyword. Converting to or from 7.0 rewrites each one:

| 5.5/5.5.1 escape | 7.0 keyword |
|------------------|-------------|
| `@#DGREGORIAN@` | `GREGORIAN` |
| `@#DJULIAN@` | `JULIAN` |
| `@#DHEBREW@` | `HEBREW` |
| `@#DFRENCH R@` | `FRENCH_R` |

A calendar belongs to each date, so both endpoints of a range or period are
translated (`BET @#DJULIAN@ 1700 AND @#DGREGORIAN@ 1710` becomes
`BET JULIAN 1700 AND GREGORIAN 1710`); date phrase text in parentheses is left
alone. Every `DATE` and `SDATE` value in `Record.Tags` and `Header.Tags` (such
as `HEAD.SOUR.DATA.DATE`) is rewritten, as are `Header.Date` and
`Date`/`SortDate` on individual and family events, attributes and LDS
ordinances (with `ParsedDate.Original` kept in step), and the `Data.Date` of
source citations on individual, family, media and shared note records and on
their events, attributes and associations. Each rewrite is a Normalized note.

A calendar with no standard equivalent -- a 5.x escape such as `@#DROMAN@` or
`@#DUNKNOWN@`, or a 7.0 extension calendar such as `_MAYAN` -- is left
unchanged and reported as a Preserved note, so the output may not be valid in
the target version for that date. This is not data loss, so `StrictDataLoss`
does not reject it: check `report.Preserved` for these notes when the output
must conform to the target version.

## Date Epochs and Phrases

GEDCOM 7.0 spells the B.C. epoch only `BCE`, and has neither the `INT`
modifier nor a parenthesized date phrase: a phrase goes in a `PHRASE`
substructure of the `DATE`. Converting to or from 7.0 rewrites each date:

| 5.5/5.5.1 | 7.0 |
|-----------|-----|
| `44 B.C.` (also `BC`, `B.C.E.`) | `44 BCE` |
| `INT 1850 (about eighteen fifty)` | `DATE 1850` + `PHRASE about eighteen fifty` |
| `INT 1850` | `DATE 1850` |
| `(unknown)` | empty `DATE` + `PHRASE unknown` |

The downgrade writes `B.C.` and folds a `PHRASE` back into the value, so both
lossless 5.x forms survive a round trip. Each rewrite is a Normalized note
whose `Original` or `Result` shows the phrase as `1850 + PHRASE about
eighteen fifty`. Typed dates follow: `Event.Date`, `Attribute.Date` and
`LDSOrdinance.Date` change with the raw tag, and their `ParsedDate` is
re-parsed as decoding the output would give it, with `Phrase` holding a 7.0
`PHRASE`. An `SDATE` phrase moves the same way, between `SortDate` and
`SortDatePhrase`.

Converting to 7.0 also writes each date `gedcom.ParseDate` reads in its 7.0
written form, `gedcom.Date.WrittenForm(gedcom.Version70)`: in capitals, with
no leading zeros on a day or year (`bet 1 jan 1900 and 05 feb 1901` becomes
`BET 1 JAN 1900 AND 5 FEB 1901`). Phrase text is kept as written, so
`INT 7 jun 1882 (about then)` becomes `DATE 7 JUN 1882` + `PHRASE about
then`. Each such date is a Normalized note and counts in
`DATE_WRITTEN_FORM_CONVERTED`; a value `ParseDate` rejects (`June 1880`) is
left as written. Converting to 5.5 or 5.5.1 keeps case and digits as
written, as those grammars allow, except in an exact date whose day or year
has more digits, or year fewer, than 5.x allows (`DATE_EXACT_DIGITS_CONVERTED`).

A phrase with no target form is reported rather than guessed at:

- To 7.0, a phrase that is neither `INT <date> (<phrase>)` nor the whole value
  (`ABT 1850 (circa)`), or that sits where 7.0 allows no `PHRASE` (an exact
  date such as `CHAN.DATE` or `HEAD.DATE`, a `DATE` that already has a
  `PHRASE`, or a typed citation or header date on a record built in code), is
  left in the value. The output is not valid 7.0 for that date: it is a
  `Preserved` note and part of the `Date phrases` DataLoss item.
- To 5.x, a `PHRASE` beside a value `INT` cannot qualify (a range, period or
  approximation such as `ABT 1850`), one whose text holds a parenthesis or a
  line break, or one that would push the `DATE` line past 255 characters is
  dropped and reported under `PHRASE tags`.

## Enumeration Mappings

Converting to or from 7.0 translates every enumerated payload in
`Record.Tags` between the 5.5/5.5.1 spelling and the 7.0 enumeration
(`testdata/spec/gedcom-7.0/enumerationsets.tsv`). Each rewrite is a
`Normalized` note. `RESN` is translated by its own step (`RESTRICTION_VALUES_MAPPED`, above).

| Structure | 5.5/5.5.1 | 7.0 |
|-----------|-----------|-----|
| `INDI.SEX` | `M`, `F`, `U` | `M`, `F`, `U`, `X` |
| `INDI.NAME.TYPE` | `aka`, `birth`, `immigrant`, `maiden`, `married`, free text | `AKA` ... `MARRIED`, `PROFESSIONAL`, `OTHER` + `PHRASE` |
| `FAMC.PEDI` | `adopted`, `birth`, `foster`, `sealing` | `ADOPTED` ... `SEALING`, `OTHER` (a 5.x value outside the set is kept as is) |
| `FAMC.STAT` | `challenged`, `disproven`, `proven` | `CHALLENGED`, `DISPROVEN`, `PROVEN` |
| LDS ordinance `STAT` | `PRE-1970`, `DNS/CAN`, ... | `PRE_1970`, `DNS_CAN`, ... |
| `MEDI` (and 5.5.1 `OBJE.FILE.FORM.TYPE`) | `audio`, `photo`, ... | `AUDIO`, `PHOTO`, ..., `OTHER` (`OBJE.FILE.FORM.MEDI`; a 5.x value outside the set is kept as is) |
| `ASSO` role | `RELA <text>` | `ROLE <enum>` |
| `SOUR.EVEN.ROLE` | `CHIL` ... `SPOU`, `(<descriptor>)` | `ROLE <enum>` |
| `AGE` | `CHILD`, `INFANT`, `STILLBORN`, `<8`, `11m99y` | `< 8y`, `< 1y`, `0y` + `PHRASE <keyword>`; `< 8y`, `99y 11m` |

To 7.0, a value matching an enumeration case-insensitively takes its 7.0
spelling; a value an open set (one with `OTHER`) does not list becomes `OTHER`
with the value as its `PHRASE` when 5.x admits it as free text (`NAME.TYPE`).
A value outside a closed 5.x set (`PEDI`, `MEDI`, such as Ancestry's
`TYPE image`, or a lowercase `other`, which those sets lack) is not valid in the source either, so it is left unchanged (a
5.5.1 `FORM.TYPE` still becomes `FORM.MEDI`), a `Preserved` note only, and a
downgrade gives it back as the source wrote it. A `RELA` or role descriptor that is a role
name (`friend` → `FRIEND`) maps to it directly; one that is a role's word
(`neighbor`, `godparent`, `witness`) maps to that role with the word kept as
`PHRASE` (`NGHBR` + `PHRASE neighbor`), as the gedcom7code `rela_1` test pair
does; anything else is `OTHER` + `PHRASE`. A 5.x age is rewritten in 7.0
syntax: a bare count is years, units are lowercased and ordered, and the bound
is followed by a space.

To 5.x, a 7.0 value takes the 5.x spelling. `OTHER` + `PHRASE` in a payload
that admits free text (`NAME.TYPE`) becomes the phrase; a 7.0 value
5.x does not define but whose payload admits free text (`NAME.TYPE
PROFESSIONAL`) is kept as that text. 5.x `SOURCE_MEDIA_TYPE` is closed and
has no `OTHER`, so a `MEDI OTHER` (exactly; a lowercase `other` is kept) is removed with its `PHRASE`, a `Dropped`
note and `MEDI OTHER` data loss. `ASSO.ROLE` becomes `RELA`, written as
its `PHRASE` when it has one and the role's word (`WITN` → `witness`)
otherwise; a `SOUR.EVEN.ROLE` other than `CHIL`, `HUSB`, `WIFE`, `MOTH`,
`FATH`, `SPOU` becomes a parenthesised descriptor (`CLERGY` → `(clergy)`). An
`AGE` whose `PHRASE` is `CHILD`, `INFANT` or `STILLBORN` (any case) becomes
that keyword; any other age loses the space after its bound and has its weeks
counted as days. A `PHRASE` folded in this way is removed; any other is
removed and reported as `PHRASE tags` data loss.

A valid source value with no equivalent in the target -- `SEX X` or `PEDI
OTHER` to 5.x, a citation's `EVEN DSCR`, `IDNO`, `NCHI`, `NMR` or `SSN`,
which 5.x's `EVENT_TYPE_CITED_FROM` lacks, `SEX U` or `EVEN FACT` to 5.5,
whose `SEX_VALUE` is `M` or `F`, or a 7.0 extension value such as `MEDI _MICROFILM` in a set 5.x closes -- is left unchanged and reported as a `Preserved` note and,
once per conversion, as `Enumerated values` data loss naming the affected
records, so `StrictDataLoss` rejects the conversion. A value the source version does not define either -- an unknown value in a
closed set, or an age that does not parse, such as a 5.x `AGE Abt 45` -- is
left unchanged and reported as a `Preserved` note only: the conversion loses
nothing, so `StrictDataLoss` does not reject it. Payloads in an extension
record or beneath an extension tag (`_FOO.AGE`) are not translated, and
records without `Tags` (built in code) are written from their entity and are
not translated either.

## Data Loss Reference

### 5.5 / 5.5.1 -> 7.0

| Feature | Reason |
|---------|--------|
| Date phrases | A 5.x date phrase with no 7.0 form (`ABT 1850 (circa)`, or one where no `PHRASE` can go) is left in the value, so the output is not valid 7.0 for it; each is also a `Preserved` note. See [Date epochs and phrases](#date-epochs-and-phrases) |
| Dual-year dates | 7.0 has no dual-year syntax (`11 FEB 1731/32`); the date is left unchanged, so the output is not valid 7.0 for it. Each such date is also a `Preserved` note at its path, and `AffectedRecords` lists each record holding one. Dual years inside a date phrase (`(born 1799/00)`) are not flagged |
| `SUBN records` | 7.0 has no submission record. Every `0 @S1@ SUBN` record and the `HEAD.SUBN` pointer are removed before any other step; `AffectedRecords` lists the removed records, and each record (`Submission @S1@`) and the pointer (`Header > SUBN`) is also a `Dropped` note. The submitter (`SUBM`) records stay |
| `HEAD.FILE structures` (and any other 5.5.1 or 5.5 structure 7.0 does not define) | Removed with its subordinates; see [Version-foreign structures](#version-foreign-structures) |
| `FONE tags`, `ROMN tags` | 5.5.1 phonetic and romanized variations (under `NAME` or `PLAC`) whose `TYPE` names no language; 7.0 replaced them with `TRAN`, which names a language rather than the scheme. Those whose `TYPE` does are mapped to `TRAN`, and a `NOTE` or `SOUR` beneath one is a `FONE.NOTE structures` (etc.) item. See [Name variations](#name-variations-fone-romn) |
| Enumerated values | Not data loss: every valid 5.x value has a 7.0 equivalent. A value 5.x does not define either (an unknown `SEX` or `FAMC.STAT` value, an `AGE` that does not parse) is kept unchanged, is not valid 7.0, and is a `Preserved` note only. See [Enumeration Mappings](#enumeration-mappings) |

The `SNOTE` records this direction produces become `NOTE` records again when
converted back down to 5.x (see below).

### 7.0 -> 5.5.1 / 5.5

| Feature | Reason |
|---------|--------|
| NO tags | Negative assertions not supported; removed from the output (the `NO` line and its subordinates, and the negated event from `Individual.Events` / `Family.Events`) |
| EXID tags | External identifiers not supported, unless mapped back to `AFN`, `RFN` or `RIN` (`EXID_TO_IDENTIFIER`) |
| TRAN tags | Translation records not supported |
| PHRASE tags | Phrase annotations not supported. A date `PHRASE` is folded into the value instead where 5.x has a form for it (see [Date epochs and phrases](#date-epochs-and-phrases)) |
| CREA tags | Creation date not supported |
| `@VOID@` null pointers | 5.x has no null pointer; a kept `@VOID@` would dangle |
| SCHMA schema definitions | 5.x has no `SCHMA`; the header's `SCHMA` and its `TAG` lines are removed, a `Dropped` note at `Header > SCHMA` |
| `<parent>.<tag> structures` (`MARR.SDATE`, `INDI.INIL`, `NOTE.LANG`, ...) | To 5.5.1 or 5.5: a structure the target does not define, removed with its subordinates; see [Version-foreign structures](#version-foreign-structures) |
| Enumerated values | A valid 7.0 value with no 5.x equivalent (`SEX X`, `PEDI OTHER`; `SEX U` to 5.5) is kept unchanged and is not valid 5.x; each is a `Preserved` note. So is an ordinance status the target defines for other ordinances only, since 5.x gives each ordinance its own statuses (`CONL.STAT INFANT` in 5.5.1), written in its 5.x spelling. One 7.0 does not define either (an age that does not parse) is a `Preserved` note only, not data loss. See [Enumeration Mappings](#enumeration-mappings) |
| MEDI OTHER | 5.x `SOURCE_MEDIA_TYPE` has no `OTHER` and no place for its phrase; the `MEDI` (5.5.1 `FORM.TYPE`) and its `PHRASE` are removed, a `Dropped` note each |
| RESN restriction values | To 5.5 only: 5.5 defines `locked` and `privacy`, not `confidential`; a kept `confidential` is not valid 5.5 and is a `Preserved` note |
| SOUR.REPO repeats | To 5.5 only: a 5.5 source record takes one `REPO`, where 5.5.1 and 7.0 take any number; each `REPO` after the first is kept, is not valid 5.5, and is a `Preserved` note |

To 5.5, the header's `CHAR UTF-8` is a `Preserved` note but not data loss:
5.5's `CHARACTER_SET` has no UTF-8, but the output is UTF-8 and declares it,
as 5.5.1 does.

Each `EXID`, `TRAN`, `PHRASE` and `CREA` is removed from the record's
`Record.Tags` with its subordinate lines, at any level, so the output matches
the report; a match nested inside a removed block is covered by the outer
entry. The typed entity's record-level fields for them (`CreationDate`,
`ExternalIDs`, and a shared note's `Translations`) are cleared too, because
the encoder writes a record without `Tags` from its entity; a record built in
code without `Tags` is reported from those fields. Nested entity fields are
not cleared, so a record built in code can still write them. A FamilySearch
ARK `EXID` mapped to `_FSFTID` (`MapEXIDToVendorTags`) is not data loss, nor
is an `EXID` mapped back to `AFN`, `RFN` or `RIN` (`EXID_TO_IDENTIFIER`), and
neither is `UID`, which is renamed to the vendor tag `_UID`
(`UID_TO_VENDOR_TAG`) and written as such by the encoder for a 5.x target.

Each `@VOID@` pointer, other than a repository citation with substructures
(`VOID_REPO_TO_EMPTY`), is removed with the structure that holds it: a tag whose
value is `@VOID@` (`1 FAMC @VOID@`, `2 SOUR @VOID@`, ...) goes with its
subordinate lines, and the matching typed structure (a `FamilyLink`,
citation, media link, association, repository link or note pointer) is
removed from the entity; `HUSB`, `WIFE`, an LDS `FAMC` and the header `SUBM`
are cleared. Each is a `Dropped` note, and the conversion reports one
`@VOID@ null pointers` data loss entry, so `Subset` and the validator never
meet a dangling `@VOID@` in the output.

Shared notes are not lost: `0 @N1@ SNOTE` records become `0 @N1@ NOTE`
records (the typed `SharedNote` becomes a `Note`) and every `SNOTE` tag becomes
`NOTE`, reported as a `Normalized` note per record and the
`SNOTE_RECORD_TO_NOTE` and `SNOTE_POINTER_TO_NOTE` transformations. A shared
note's level-1 `MIME` and `LANG`, which a 5.x `NOTE` record does not define,
are removed and reported as `Shared note MIME` and `Shared note LANG` data
loss.

Only the converter's 7.0 downgrade removes negative assertions. The encoder
writes a negated event as `1 NO <EVENT>` whatever the header version, so a
document built in code with `IsNegative` events and a 5.5/5.5.1 header, or a
5.5.1 -> 5.5 conversion of a document that carries `NO`, still produces `NO`
lines. For a document built in code, set `Events` to `OccurredEvents()` on
each individual and family before encoding for a 5.x target; a decoded 5.x
document encodes from `Record.Tags`, so remove its level-1 `NO` tags there.

### 5.5.1 -> 5.5

| Feature | Reason |
|---------|--------|
| `FONE tags`, `ROMN tags` | Phonetic and romanized variations introduced in 5.5.1; removed (see below) |

The other tags 5.5.1 introduced (`EMAIL`, `FAX`, `WWW`, `FACT`, `MAP`,
`LATI`, `LONG`) are kept, so they are not data loss, but strict 5.5 parsers
may not recognize them. Each is a `Preserved` note per record that has it, in
tag then record order (`Individual @I1@ > EMAIL`).

Every other structure 5.5.1 defines that 5.5 does not allow where it is is
kept too, and is a `Preserved` note at its full path: the header's
`SOUR.CORP` `EMAIL`, `FAX` and `WWW`, an address's `ADR3`, `RELI` and `RESN`
under an event or attribute, a family's `RESI` and `RESN`, `NAME.TYPE`,
`FAMC.STAT`, an ordinance's `STAT.DATE`, an inline citation's `QUAY` and
`OBJE`, an inline multimedia link's `FILE.FORM`, an `OBJE` record's `FILE`
and `SOUR`, a submitter's `NOTE` and a submission's `NOTE` and `CHAN`
(`Individual @I1@ > BIRT > RELI`). A 5.5 `OBJE` record embeds its object in a
`BLOB` with a `FORM` beside it; a 5.5.1 one is kept with its `FILE` instead,
and each of the two it lacks is a `Preserved` note (`MediaObject @O1@ >
BLOB`).

Three things are rewritten or reported as on a 7.0 -> 5.5 conversion: each
individual's `ASSO` gets the `TYPE INDI` 5.5 requires (`ASSO_TYPE_ADDED`), and
a value 5.5 does not define -- `RESN confidential`, `SEX U`, an ordinance's
`STAT` 5.5 lacks for it (`EXCLUDED`) -- is kept and is a `Preserved` note and
`RESN restriction values` or `Enumerated values` data loss. A `RESN` keyword
in another case is written in lower case, a `Normalized` note.

### Name variations (FONE, ROMN)

GEDCOM 7.0 replaced 5.5.1's `FONE` and `ROMN`, which name the scheme of a
variation in `TYPE`, with `TRAN`, which names its language in `LANG`. On a
conversion to 7.0, a `FONE` or `ROMN` under an individual's `NAME` or under a
`PLAC` whose `TYPE` is one 5.5.1 defines becomes a `TRAN` in place, its `TYPE`
line becoming the `LANG`:

| `TYPE` (any case) | `LANG` |
|-------------------|--------|
| `hangul` | `ko-Hang` |
| `kana` | `ja-Hrkt` |
| `pinyin` | `zh-Latn-pinyin` |
| `romaji` | `ja-Latn` |
| `wadegiles` | `zh-Latn-wadegile` |

```
2 ROMN Wang /Xiaoming/          2 TRAN Wang /Xiaoming/
3 TYPE pinyin           ->      3 LANG zh-Latn-pinyin
3 GIVN Xiaoming                 3 GIVN Xiaoming
```

The name pieces (`GIVN`, `SURN`, ...) and extensions beneath it are kept; a
`NOTE` or `SOUR`, which 7.0's `TRAN` does not define, is removed and reported
as a `FONE.NOTE structures` (etc.) data loss entry with a `Dropped` note each.
The typed fields follow: each mapped `PersonalName.Phonetic`/`Romanized` entry
is appended to `Transliterations`, and each mapped `PlaceDetail` one to
`Translations`. Each mapping is a `Normalized` note, counted by one
`NAME_VARIATION_TO_TRAN` transformation.

Every other variation is removed from `Record.Tags` with its subordinate lines,
at any level, and from the typed `Phonetic` and `Romanized` fields, because
the encoder writes a record without `Tags` from its entity: on a conversion to
7.0, one whose `TYPE` is user-defined or missing, or that sits where 7.0 has
no `TRAN` (a nonconforming `FONE` under a submitter's `NAME`); on a conversion
to 5.5, all of them. Each tag is a `FONE tags` / `ROMN tags` data loss entry
listing the affected records, with a `Dropped` note per occurrence; a record
built in code without `Tags` is reported from those fields. This covers a
nonconforming 5.5 source on a conversion to 7.0, and a nonconforming 7.0
source on a conversion to 5.5, as well as 5.5.1. Both happen before the text
and pointer steps, so no other report entry describes a line inside a removed
block. A conversion to 5.5.1 keeps them; a 7.0 `TRAN` is not mapped back to
`FONE` or `ROMN` on a downgrade, since its `LANG` names no scheme.

## ConversionReport Structure

The `ConversionReport` provides detailed information about what changed during conversion:

```go
type ConversionReport struct {
    SourceVersion    Version          // Original GEDCOM version
    TargetVersion    Version          // Converted GEDCOM version
    Transformations  []Transformation // All changes made
    DataLoss         []DataLossItem   // Features lost (typically downgrades)
    ValidationIssues []string         // Problems found after conversion
    Success          bool             // Whether conversion completed successfully

    Dropped      []ConversionNote // Data the target version cannot represent
    Normalized   []ConversionNote // Representation changed, meaning kept
    Approximated []ConversionNote // Near, not exact, equivalents
    Preserved    []ConversionNote // Unknown tags carried through unchanged
}
```

The report has two channels. The notes (`Dropped`, `Normalized`,
`Approximated`, `Preserved`) are authoritative: one per occurrence, at its
full path. `DataLoss` and `Transformations` summarize the same changes by
feature, so a removal appears both as a `DataLoss` item and as a `Dropped`
note. Count or recover removed structures from `Dropped`. `DataLoss` also
names losses that remove no structure (a dual-year date, a `RESN` list cut to
one value), which have no `Dropped` note.

### ConversionNote

```go
type ConversionNote struct {
    Path     string            // "Individual @I1@ > BIRT > AGE > PHRASE"
    Original string            // Value before the change
    Result   string            // Value after the change; empty when dropped
    Reason   string            // Why it changed
    Removed  *RemovedStructure // On a Dropped note: what was removed
}

type RemovedStructure struct {
    Lines []*Tag // The structure's line, then its subordinate lines
}
```

Each removed structure is its own `Dropped` note: two `PHRASE`s in one record
are two notes, each at its own path. `Removed.Lines` holds the structure's
line and its subordinate lines, in document order at their original levels.
`Removed` is nil on the other notes, and for a typed field cleared from a
record with no `Tags` (a document built in code), which has no lines to give.
A pass reports its notes in document order. Since `Removed` is a pointer, `==`
on two notes compares the pointers; compare `Removed.Lines` instead.

```go
for _, n := range report.Dropped {
    if n.Removed == nil {
        continue
    }
    for _, line := range n.Removed.Lines {
        fmt.Printf("%d %s %s\n", line.Level, line.Tag, line.Value)
    }
}
```

### Transformation

```go
type Transformation struct {
    Type        string   // Short identifier (e.g., "XREF_UPPERCASE")
    Description string   // Human-readable explanation
    Count       int      // Number of instances transformed
    Details     []string // Optional specific information
}
```

### DataLossItem

```go
type DataLossItem struct {
    Feature         string   // Name of lost feature
    Reason          string   // Why the feature was lost
    AffectedRecords []string // XRefs of affected records
}
```

### Report Methods

| Method | Description |
|--------|-------------|
| `HasDataLoss()` | Returns true if any data was lost |
| `AllNotes()` | Every note from the four categories in one slice |
| `String()` | Human-readable summary of the conversion |

Example output from `report.String()`:

```
Conversion: 5.5 -> 7.0
Success: true
Transformations: 2
  - CONC_REMOVED: Consolidated CONC continuation tags into parent values (15 instances)
  - XREF_UPPERCASE: Normalized XRefs to uppercase letters, digits and underscore (required for GEDCOM 7.0) (8 instances)
```

## Strict Mode

When `StrictDataLoss` is enabled, the conversion fails if any data would be lost:

```go
opts := converter.DefaultOptions()
opts.StrictDataLoss = true
converted, report, err := converter.ConvertWithOptions(doc, gedcom.Version55, opts)
if errors.Is(err, converter.ErrDataLoss) {
    // Refused: report.DataLoss lists what would have been lost
}
```

## Related Documentation

- [GEDCOM Versions](../reference/gedcom-versions.md) - Detailed version specifications
- [Encoding Implementation](../archive/encoding-implementation-plan.md) - Character encoding details (archived)
