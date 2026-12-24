# Features

This document provides a comprehensive list of all features implemented in gedcom-go.

For planned features, see [GitHub Issues](https://github.com/cacack/gedcom-go/issues).

## Convenience API

Single-import facade for common GEDCOM operations:

```go
import gedcomgo "github.com/cacack/gedcom-go/v3"

doc, err := gedcomgo.Decode(file)           // Parse GEDCOM
err = gedcomgo.SyncTags(doc)                // Carry typed edits into raw Tags before encoding
err = gedcomgo.Encode(writer, doc)          // Write GEDCOM
errs := gedcomgo.Validate(doc)              // Validation as []error (*Issue elements)
issues := gedcomgo.ValidateAll(doc)         // Comprehensive validation
converted, report, err := gedcomgo.Convert(doc, gedcomgo.Version70)  // Version conversion
```

| Function | Description |
|----------|-------------|
| `Decode(r)` | Parse GEDCOM file with default options |
| `DecodeWithDiagnostics(r)` | Parse with error collection for lenient mode |
| `Encode(w, doc)` | Write GEDCOM file with default options; a decoded record is written from its raw `Tags`, so call `SyncTags` first after typed edits |
| `SyncTags(doc)` | Carry typed edits on a decoded document into its raw `Tags` (`encoder.SyncTags`); returns `ErrSyncReorder` or `ErrSyncBaseline`, changing nothing, when it cannot |
| `CheckEntityTags(doc)` | The `ENTITY_TAGS_DIVERGED` check alone, at every severity: the records whose typed edits `Encode` would drop (`validator.Validator.ValidateEntityTags` runs it with a validator's strictness) |
| `Validate(doc)` | `ValidateAll` as `[]error`; each element is a `*validator.Issue` |
| `ValidateAll(doc)` | Comprehensive validation with severity levels (returns `[]Issue`) |
| `WithoutDiagnosed(issues, diagnostics)` | Validation issues minus those the decode diagnostics already report (`DUPLICATE_XREF`, and the file-structure codes `StreamingValidator` shares), for callers that report both lists |
| `Convert(doc, version)` | Convert between GEDCOM versions |

Re-exported types for single-import convenience:
- `Document`, `Individual`, `Family` - Core data types
- `Version`, `Version55`, `Version551`, `Version70` - Version constants
- `DecodeResult`, `Issue`, `ConversionReport` - Result types
- `DecodeOptions`, `EncodeOptions`, `ValidateOptions` - Options types

For advanced use cases (custom options, progress callbacks, streaming), import the underlying packages directly. See README.md for examples.

## Configurable Options

Each core operation exposes a dedicated options struct with safe defaults and an explicit `*WithOptions` entry point:

| Operation | Options type | Facade entry point | Common knobs |
|-----------|--------------|--------------------|--------------|
| Decode | `decoder.DecodeOptions` | `gedcomgo.DecodeWithOptions` | `Context`, `StrictMode`, `OnProgress`, `TotalSize`, `ANSIEncoding`, `PreserveLayout`, `MaxValues` |
| Encode | `encoder.EncodeOptions` | `gedcomgo.EncodeWithOptions` | `LineEnding`, `MaxLineLength`, `DisableLineWrap`, `TargetVersion`, `DropUnknownTags`, `Context`, `PreserveLayout` |
| Validate | `validator.ValidateOptions` | `gedcomgo.ValidateAllWithOptions` | `Strictness`, `MaxErrors`, `SkipRules`, `DateLogic`, `Duplicates`, `TagRegistry`, `ValidateCustomTags`, `SkipEncodingValidation`, `SkipDuplicateDetection`, `Context` |

`gedcomgo.DefaultDecodeOptions()`, `DefaultEncodeOptions()`, and `DefaultValidateOptions()` return populated defaults you can tweak. `validator.ValidateOptions` is an alias for the original `validator.ValidatorConfig`; both names work interchangeably. The `[]error` validation path has its own configurable entry point, `gedcomgo.ValidateWithOptions(doc, opts)`, alongside `ValidateAllWithOptions`; both run the same checks and honour every `ValidateOptions` field, including `MaxErrors` and `SkipRules`.

## Lenient Parsing & Diagnostics

`DecodeWithDiagnostics` parses real-world GEDCOM exports that don't strictly conform to the spec, collecting issues as `Diagnostic`s rather than aborting on the first error. Recovered conditions include:

| Code | Meaning | Recovery |
|------|---------|----------|
| `EMPTY_LINE` | Blank or whitespace-only line in the data, which no GEDCOM version's grammar allows (the Perl Gedcom.pm module writes one after every record); a warning, since nothing is lost. Reported line by line up to `MaxEmptyLineDiagnostics` (10) times, then once more counting the remaining blank lines | Skipped; strict mode still fails on it |
| `INVALID_ENCODING` | A byte that is not valid UTF-8 in input read as UTF-8 (declared `UTF-8` or `ASCII`, or no recognized `CHAR`), such as a stray Windows-1252 `é` | Byte replaced with U+FFFD and the rest of the line and file kept; one diagnostic per byte, with its line and column, up to 100 bytes, then one counting the rest |
| `AMBIGUOUS_CODEPAGE` | `CHAR ANSI` over a byte that Windows-1252 and Windows-1250 read differently (`0xE8`: `è` or `č`); a warning | File still read as Windows-1252; one diagnostic, at the first such byte, naming both readings. Not emitted when `DecodeOptions.ANSIEncoding` names the code page |
| `SYNTAX_ERROR` | A line the parser rejects for any reason other than its level, its cross-reference identifier or being blank | Line skipped (`SKIPPED_RECORD` follows when it was a level-0 line) |
| `INVALID_LEVEL` | Unparseable, negative, or over-99 level number | Line skipped |
| `INVALID_XREF` | Cross-reference identifier that is malformed (contains a space in a document whose header does not declare GEDCOM 5.5 or 5.5.1, contains a tab or other whitespace in any version, or has no closing `@`) or that the grammar forbids where it appears (`0 @X1@ HEAD`, `0 @X1@ TRLR`) | Identifier recovered verbatim so the record and its subordinate lines survive; because nothing is invented, an unterminated `@I1` is stored as `@I1` and ordinary `@I1@` pointers elsewhere do not resolve to it. An XRef on `HEAD`/`TRLR`, well-formed or recovered (`0 @I1 HEAD`), makes the line an ordinary record (`Type` `"HEAD"`/`"TRLR"`, `Entity == nil`) instead of the document's header or trailer, so the real header is never overwritten. Reported but *not* recovered when a level-0 identifier has no usable record tag after it (`0 @I1@`, `0 @I 1@`, `0 @I1`): the line keeps its pre-existing parse, so the record survives, owning its subordinate lines, but with `Type` set to the identifier and an empty `XRef`, absent from `XRefMap` — see [compatibility.md](docs/governance/policies/compatibility.md#encoding-and-grammar-limitations). An identifier recovered on a level >= 1 line (`1 @I 1@ NOTE x`) is kept on the raw `gedcom.Tag.XRef` and re-encoded verbatim |
| `BAD_LEVEL_JUMP` | Indentation skips one or more levels (e.g., `1 BIRT` → `4 DATE`) | Level clamped to `prev + 1` so the subordinate attaches to its natural parent |
| `UNKNOWN_TAG` | Tag the document's version does not define (or one the decoder does not read where the grammar allows it, or a defined tag whose parent's tag allows it under another structure) in a record or the header, or a level-0 record type outside the standard set (`0 @X1@ FOO`, lower-case `0 @I1@ indi`); underscore-prefixed extension tags and records are not reported. Each tag name is reported line by line up to `MaxUnknownTagDiagnosticsPerTag` (10) times, then once more counting its remaining lines | Preserved in raw form (`Record.Tags`, `Header.Tags`); an unknown record keeps its `Type` as written, with no entity |
| `MISPLACED_TAG` | A tag the document's GEDCOM version defines, under a parent no structure with that tag allows it under (`1 MARR` on `INDI`, `1 EMAIL` on a 5.5.1 `INDI`, `1 DATE` on an `OBJE` record); the message names the parent (`MARR is not allowed under INDI`). Parents are matched by tag, from the vendored specification tables. Capped per tag name like `UNKNOWN_TAG`, with its own allowance | Preserved in raw form (`Record.Tags`, `Header.Tags`); the fix is to move the line, not rename it. A family event on an `INDI` (`1 MARR`, `1 DIV` and the rest) is also decoded into `Individual.Events`, so its date and place survive a typed rewrite |
| `DUPLICATE_XREF` | A level-0 record redefines an XRef an earlier record defined (error). The one code the validator reports too, on the same line; `gedcomgo.WithoutDiagnosed` drops the repeat (see [decoding](docs/guides/decoding.md#diagnostics-and-validation-issues)) | Both records kept in `Records`; `XRefMap`, so every pointer, resolves to the first definition |
| `INVALID_VALUE` | Value doesn't match the expected format | Raw value preserved |
| `NONSTANDARD_DATE` | A `DATE` spelled out in English (`June 1880`, `about 1873`) instead of GEDCOM keywords; a warning naming the GEDCOM form it was read as (`read as "JUN 1880"`). See [Date Formats](#date-formats) | Parsed into `ParsedDate`; raw value preserved and written back unchanged |
| `MISSING_REQUIRED` | Required subordinate tag is missing | Reserved: the code is defined but the decoder does not currently emit it (the validator reports missing structures) |
| `SKIPPED_RECORD` | A record's level-0 line was dropped, so its subordinate lines are skipped instead of attaching to the preceding record | Record dropped; decoding continues |
| `DIAGNOSTICS_TRUNCATED` | More diagnostics than `DecodeOptions.MaxDiagnostics` (default 100,000; `decoder.UnlimitedDiagnostics` removes the bound) | The first ones are kept and this one, last, counts the rest; the document is unaffected |
| `CHARSET_MISMATCH` | The input was decoded in an encoding other than its `HEAD.CHAR` declares: a UTF-8 BOM overrode the declaration, or bytes declared `ANSEL`, `ANSI`/`LATIN1` or `ASCII` were valid UTF-8 | Decoded as UTF-8; `Header.Encoding` keeps the declared value and `Header.DetectedEncoding` names the applied one. Reported as a warning on the `CHAR` line |
| `MISSING_HEAD` | The file has no `0 HEAD` line: empty input, or a file that starts mid-way (error, `Line` 0) | Decoded as before: an empty header, so no declared version |
| `DUPLICATE_HEAD` | A second `0 HEAD` line (error, on that line; the message names the first) | Its lines are read into the one `Header` |
| `MISSING_TRLR` | The file has no `0 TRLR` line, the usual mark of a truncated upload (error, `Line` 0; the message names the last line) | Decoded as before |
| `CONTENT_AFTER_TRLR` | Lines after the first `0 TRLR`, reported once, on the first of them (error) | A record there is kept in `Records`; a line subordinate to `TRLR` is not kept |

The last four are checked for a whole file only (not `DecodeRecords` or `DecodeHeader`), and not for input whose every line was rejected. A `HEAD` or `TRLR` carrying an XRef is a record, not the header or trailer.

Each diagnostic names where its `Line` is: `XRef` is the identifier of the enclosing level-0 record (`@I1@`; empty in the header, on the trailer and outside any record) and `Path` the tags from that record down to the line (`INDI.BURI.DATE`, `HEAD.CHAR`). See [Working with Diagnostics](docs/guides/decoding.md#working-with-diagnostics).

A diagnostic's `Message`, `Context` and `Path`, and a `parser.ParseError`'s `Message` and `Context`, echo at most `parser.MaxContextBytes` (256) bytes of the input, followed by `…` when clipped, so a malformed 1 MiB line does not yield a 1 MiB error string.

Strict mode (`DecodeOptions{StrictMode: true}`) disables recovery and returns the first syntax error, or the first invalid UTF-8 byte as a `*charset.InvalidUTF8Error` (matchable with `errors.Is(err, charset.ErrInvalidUTF8Sequence)`).

## Multi-Version Support

| Version | Decoding | Typed coverage | Notes |
|---------|----------|----------------|-------|
| GEDCOM 5.5 | Every readable line preserved | [949 of 998 structures](docs/reference/gedcom-5.5-coverage.md) (95.1%) | Legacy format |
| GEDCOM 5.5.1 | Every readable line preserved | [1,263 of 1,316 structures](docs/reference/gedcom-5.5-coverage.md) (96.0%) | Most common format |
| GEDCOM 7.0 | Every readable line preserved | [1,353 of 1,389 structures](docs/reference/gedcom-7-coverage.md) (97.4%) | Latest standard |

- Automatic version detection from header (GEDCOM 7 patch and minor versions such as `VERS 7.0.14` or `7.1` detect as 7.0, with `Header.DeclaredVersion` keeping `7.1`; vendor spellings `5.51`, `551`, `5.5.5`, `55`, `7` and a version followed by text such as `5.5.1 (GEDCOM)` read as the version they mean, with an `INVALID_VALUE` diagnostic on `GEDC.VERS`; a `0 @X1@ HEAD` record is not the header and never sets the version)
- Heuristic-based detection for malformed headers
- `version.DetectVersion(lines)` runs that detection on parsed lines (header, then tag heuristics, then 5.5 as the default); `version.DeclaredVersion(lines)` returns only what the header declares, `""` when it declares nothing recognized
- Version-aware validation rules

The table separates three claims that are easy to run together, because this
library is much stronger on the first than on the third.

**Decoding.** Every line the parser can read is kept, whether or not the decoder
understands it: unrecognized tags land in `Record.Tags` rather than being
dropped ([ADR 0003](docs/decisions/0003-lossless-dual-storage.md)). Lines the
parser *cannot* read are skipped and reported as diagnostics — see the lenient
parsing table above, which says which shapes those are.

**Typed coverage.** How much of a version reaches typed fields rather than raw
tags. All three versions are measured, not estimated. Every structure each
specification defines, in every context it defines it, is derived by decoding a
document built for it: 1,353 of 7.0's structures reach the typed model, 949 of
5.5's, and 1,263 of 5.5.1's.
The reports say which, and why the rest do not —
[gedcom-7-coverage.md](docs/reference/gedcom-7-coverage.md) and
[gedcom-5.5-coverage.md](docs/reference/gedcom-5.5-coverage.md).
A structure without typed access is read from `Record.Tags`, which is a
supported access path, not a workaround, read by path with
`Record.Find`, `FindAll` and `Subtree` (and the same on `Header`), with a
continued value read whole by `Record.FullValue` and replaced, re-split for the
document's version, by `Record.SetFullValue` — see
[Reading Data the Typed Model Does Not Cover](docs/guides/decoding.md#reading-data-the-typed-model-does-not-cover).

Read each percentage against its own version, not against the others. The three
specifications define different structure sets — 7.0 defines the most, and much
of what it added is what this library has yet to type — so the shares rank the
work left per version, not the versions.

**Re-encoding.** Not byte-for-byte, and this is measured too. Of 166 corpus
fixtures, 0 do not survive decode and encode at all; of the 166 that do, 153
reproduce their header byte for byte and 140 reproduce their record body.
`byte_roundtrip_test.go` names the reason behind every exception. What remains
in the body count is not a defect but a limit of byte comparison itself: a
source that was not UTF-8 has been transcoded, so its bytes cannot match
whatever the encoder does, and eight fixtures with malformed lines are rewritten by lenient
recovery rather than preserved — a difference kept on the list so that the
decision to accept it stays explicit.

**Layout-preserving re-encoding.** With `PreserveLayout` set on both the
decoder and the encoder, an unmodified UTF-8 document comes back byte for
byte — byte order mark, CRLF or mixed terminators, indentation, blank lines and
whitespace-only values included — and an edit changes only the lines it
touches. `layout_roundtrip_test.go` compares every fixture with no
normalization and names the reason behind every exception: a non-UTF-8 source,
a `CHAR` other than UTF-8 (always written as UTF-8), a header the encoder has
to supply, or a level lenient recovery clamped. See
[preserving-layout.md](docs/guides/preserving-layout.md).

The recorded layout is `Document.Layout` (a `*gedcom.Layout`, nil unless the
decoder was asked for it): `BOM`, `Lines` (one `LayoutLine` per source line,
with what it parsed to, its exact `Text`, its `Terminator` and the skipped
lines `Before` it), the `Head` and `Trailer` line numbers and the `Tail` after
the last parsed line. `Layout.Line(n)` returns line n. It describes the source
and is never updated as the document is edited; treat it as read-only.

### Version-Aware Export

`Document.MinimumVersion()` reports the lowest GEDCOM version that can losslessly
represent the document — the canonical way to pick a target version for export.
`Document.RequiresGEDCOM7()` is the underlying boolean check.

```go
opts := &encoder.EncodeOptions{TargetVersion: doc.MinimumVersion()}
encoder.EncodeWithOptions(w, doc, opts)
```

`MinimumVersion` returns `Version551` by default and `Version70` when the document
uses any 7.0-only feature the library models: `SCHMA`, `SNOTE` records, `EXID`,
`CREA`, negative events (`NO`), event sort dates (`SDATE`), name transliterations
(`TRAN`), `INIL` ordinances, a family's `ASSO`, association `PHRASE` and the other typed `PHRASE` fields, media
`CROP`, media-file `TRAN`, `SNOTE` references, on source citations
`TEXT.MIME`/`LANG`, `EVEN`/`ROLE` `PHRASE`, `DATA.DATE` `TIME`/`PHRASE` and
media `CROP`, `PLAC` `EXID`, `LANG` and `TRAN`, `TIME` beneath an event,
attribute or LDS ordinance `DATE` or `SDATE`, any substructure under an LDS ordinance `PLAC`,
repeated name pieces, and the `MIME`/`LANG`/`TRAN`/`SOUR`
of an inline `NOTE` under any owner (5.5 has the `SOUR`, 5.5.1 does not). INT (interpreted) dates and non-Gregorian calendars are **not** 7.0
triggers — both are valid in 5.5.1.

## Vendor Detection

Automatic detection of the originating software from `HEAD.SOUR`, then
`HEAD.SOUR.NAME`, then `HEAD.SOUR.CORP` (`gedcom.DetectVendorFromHeader`).
Recognized: Ancestry (including Family Tree Maker), FamilySearch, RootsMagic,
Legacy, Gramps, MyHeritage (including Family Tree Builder's empty-`SOUR`
exports, via `HEAD.SOUR._RTLSAVE`), PAF, Ancestris, Heredis, Family Historian,
Brother's Keeper, The Master Genealogist, Family Origins, EasyTree, GEDitCOM,
webtrees, Geneanet, My Roots, webtreeprint.com, Reunion and MacFamilyTree. The
strings each matches are in the
[vendor extensions guide](docs/guides/vendor-extensions.md#vendor-detection).

- Case-insensitive; spacing and punctuation ignored; short codes (`FTM`, `PAF`, `TMG`) match whole words only
- Exposed via `Document.Vendor` field
- Helper methods: `Vendor.String()`, `Vendor.IsKnown()`
- Unknown sources return `VendorUnknown` (never errors)

```go
doc, _ := decoder.Decode(reader)
if doc.Vendor == gedcom.VendorAncestry {
    // Handle Ancestry-specific extensions
}
```

## Vendor Extensions

Structured parsing for vendor-specific GEDCOM extensions. For the complete
reference — every supported tag, typed vs preserved-raw handling, validation,
and the lossless guarantee — see [docs/guides/vendor-extensions.md](docs/guides/vendor-extensions.md).

Extension tags without a typed field stay on the entity that holds them: a
record's in its `Tags`, and a source citation's (such as an application's
`_RESN`) in `SourceCitation.Tags`, at levels relative to the citation, and
one under a citation's `DATA` (such as Ancestry's `_WWW`) in
`SourceCitationData.Tags`, at levels relative to `DATA`. An event's and an
attribute's are in `Event.Tags` and `Attribute.Tags`, at levels relative to
the event or attribute line, and a family `CHIL`'s other than `_FREL` and
`_MREL` in `Family.ChildExtensions`, at levels relative to `CHIL`. Those under
a citation's `EVEN`, a `TEXT` or an `ADDR` are in `SourceCitation.EventTags`,
`SourceCitationData.TextTags` and, for a 5.x inline citation's own `TEXT`,
`SourceCitation.TextTags` (one entry per `TEXT`), `Source.TextTags` and
the owner's `AddressTags` (event, attribute, repository, submitter), at levels
relative to that line. Those under a name, a family link (`FAMC`, `FAMS`), an
association, a place, an inline note, a media link and each of its files, an
ordinance, `CHAN` and `CREA`, and a source record's `DATA` and `REPO` are in
that structure's own `Tags` (`PersonalName.Tags`, `FamilyLink.Tags` and so
on), and those under a family's `HUSB` and `WIFE` (Legacy's `_PREF`) and a
file's `FORM` (Ancestry's `_MTYPE`, `_SIZE`) in `Family.HusbandTags`,
`Family.WifeTags` and `MediaFile.FormTags`, each at levels relative to its
line. Those under a payload a structure holds as a string are in a field
beside it: a `DATE` (`DateTags` on an event, attribute, ordinance, citation
`DATA` and `CHAN`/`CREA`), `AGE` and `SDATE` (`AgeTags`, `SortDateTags`), a
family event's `HUSB` and `WIFE` and their `AGE` (`HusbandTags`,
`HusbandAgeTags`, `WifeTags`, `WifeAgeTags`), an event's `FAMC` and its `ADOP`
(`FamilyXRefTags`, `AdoptedByTags`), a name's `TYPE`, a family link's `PEDI`
and `STAT`, an association's `ROLE` or `RELA`, a citation's `EVEN.ROLE`, an
ordinance's `STAT` and `STAT.DATE`, a file's `MEDI`, and a source's `TITL`,
`AUTH` and `PUBL`. Those under a structure whose type is comparable are in an
index-aligned holder on its owner, entry `i` for element `i`: an `ALIA`, `REFN`
or `EXID` (`AliasTags`, `RefNumberTags`, `ExternalIDTags`), a name's or a
place's `TRAN`, `FONE` and `ROMN` (`TransliterationTags` or `TranslationTags`,
`PhoneticTags`, `RomanizedTags`), a note's or a file's `TRAN`
(`TranslationTags`), a source's `DATA.EVEN` and its `DATE` (`EventTags`,
`EventDateTags`) and a `REPO` link's `CALN` and its `MEDI` (`CallNumberTags`,
`CallNumberMediaTypeTags`), and a place's `MAP` and a media link's `CROP` in
`PlaceDetail.CoordinatesTags` and `MediaLink.CropTags`; and a 5.5 `BLOB`'s
in `MediaObject.BlobTags`. The encoder writes
them all back when a record is written from its entity.

### Ancestry.com Extensions

| Tag | Location | Description |
|-----|----------|-------------|
| `_APID` | Source Citation | Ancestry Permanent ID linking to database record |
| `_TREE` | Header | Ancestry tree reference |

```go
// Access Ancestry APID on source citations
for _, cite := range individual.SourceCitations {
    if cite.AncestryAPID != nil {
        fmt.Println(cite.AncestryAPID.Database)  // "7602"
        fmt.Println(cite.AncestryAPID.Record)    // "2771226"
        fmt.Println(cite.AncestryAPID.URL())     // Full Ancestry URL
    }
}

// Access tree ID from header
fmt.Println(doc.Header.AncestryTreeID)  // "@T123@"
```

`gedcom.ParseAPID(value)` parses an `_APID` value on its own (`1,7602::2771226`, or `7602::2771226` without the prefix) into an `*AncestryAPID`, and returns nil for a value in neither form.

Ancestry writes one `_APID` per record a citation matched. The first is in `AncestryAPID` and the second and later in `AdditionalAncestryAPIDs`, in file order; the encoder writes them all, in that order.

### FamilySearch Extensions

| Tag | Location | Description |
|-----|----------|-------------|
| `_FSFTID` | Individual | FamilySearch Family Tree ID |

```go
// Access FamilySearch ID on individuals
indi := doc.GetIndividual("@I1@")
if indi.FamilySearchID != "" {
    fmt.Println(indi.FamilySearchID)      // "KWCJ-QN7"
    fmt.Println(indi.FamilySearchURL())   // "https://www.familysearch.org/tree/person/details/KWCJ-QN7"
}
```

### `_UID` (MyHeritage, PAF, RootsMagic, Legacy, Family Historian)

`_UID` fills the same `UIDs` fields as GEDCOM 7.0's `UID`, on `Individual`,
`Family`, `Source`, `MediaObject`, `Repository`, `Submitter`, `Note`,
`SharedNote`, `Event` and `Attribute`; the raw tag stays in `Tags`. The encoder writes `UIDs` as `_UID` for 5.5/5.5.1 output and `UID`
for 7.0. See [vendor extensions](docs/guides/vendor-extensions.md#_uid--record-and-event-identifiers).

### `_FREL`/`_MREL` (Family Tree Maker, Ancestry, Legacy) and `_MARNM` (MyHeritage)

`_FREL` and `_MREL` under a family's `CHIL` fill `Family.ChildLinks` (`XRef`,
`FatherRelation`, `MotherRelation`; `Family.LinkForChild(xref)` looks one up),
leaving `Children` unchanged. `_MARNM` under `INDI.NAME` fills
`PersonalName.MarriedName`. The encoder writes both back as the vendor tags. On
an upgrade the converter adds `FAMC.PEDI` from an unambiguous non-natural
relationship, and on an upgrade to 7.0 a `TYPE MARRIED` name from `_MARNM`. See
[vendor extensions](docs/guides/vendor-extensions.md#_frel--_mrel--child-relationships).

### Round-Trip Preservation

All vendor extensions are preserved during encode/decode cycles. Custom tags not explicitly parsed are retained in the raw `Tags` field on each entity.

## GEDCOM 7.0 Features

### External Identifiers (EXID)

GEDCOM 7.0 external identifiers link records to external systems like FamilySearch, Ancestry, FindAGrave, etc.

```go
// Access external identifiers on any entity
for _, exid := range individual.ExternalIDs {
    fmt.Println(exid.Value)  // "123"
    fmt.Println(exid.Type)   // "http://example.com" (URI identifying the system)
}
```

| Field | Description |
|-------|-------------|
| Value | The external identifier string |
| Type | URI identifying the external system |

Supported on: Individual, Family, Source, Repository, Submitter, Note, SharedNote, MediaObject, and `PlaceDetail`

### Schema Definition (SCHMA)

GEDCOM 7.0 schema definitions map extension tags to their URI identifiers, enabling interoperability with custom tags from other applications.

```go
// Access schema mappings from header
if doc.Schema != nil {
    for tag, uri := range doc.Schema.TagMappings {
        fmt.Printf("%s -> %s\n", tag, uri)
        // _SKYPEID -> http://xmlns.com/foaf/0.1/skypeID
    }
}
```

| Field | Description |
|-------|-------------|
| TagMappings | Map of tag names to URIs (e.g., `_SKYPEID` → `http://xmlns.com/foaf/0.1/skypeID`) |

The schema is parsed from the GEDCOM 7.0 header's SCHMA structure and stored in `Document.Schema`. For GEDCOM 5.5/5.5.1 files, `Document.Schema` is nil.

A document built in memory (a header with no `Tags`) declares its extension
tags by setting `Document.Schema`: 7.0 output writes it as `1 SCHMA` right after
`GEDC`, with one `2 TAG <tag> <uri>` line per mapping sorted by tag, and
decoding the output gives back the same `Schema`. 5.5 and 5.5.1 output writes
no `SCHMA`.

### Shared Notes (SNOTE)

GEDCOM 7.0 shared notes are distinct from inline NOTE tags, supporting MIME types, language tags, and translations for multi-language note content.

```go
// Access shared notes
for _, snote := range doc.SharedNotes() {
    fmt.Println(snote.XRef)      // "@N1@"
    fmt.Println(snote.Text)      // "Note content"
    fmt.Println(snote.MIME)      // "text/html"
    fmt.Println(snote.Language)  // "en"

    // Access translations
    for _, tran := range snote.Translations {
        fmt.Println(tran.Value)     // "Translated content"
        fmt.Println(tran.Language)  // "es"
        fmt.Println(tran.MIME)      // "text/plain"
    }
}

// Lookup by XRef
snote := doc.GetSharedNote("@N1@")
```

| Field | Description |
|-------|-------------|
| XRef | Cross-reference identifier |
| Text | Note content |
| MIME | Media type (text/plain, text/html) |
| Language | BCP 47 language tag |
| Translations | Translated versions with their own MIME/Language |
| SourceCitations | Source citations on the note |
| RefNumbers | User reference numbers (REFN) with their TYPE |
| UIDs | Unique identifiers (UID) |
| ExternalIDs | External identifiers (EXID) |
| ChangeDate | Last modification date (CHAN) |
| CreationDate | Creation date (CREA) |

Supported on: Document (as top-level records accessible via `SharedNotes()` and `GetSharedNote()`), MediaObject (as `SharedNoteXRefs`)

### Encoding Validation

GEDCOM 7.0 encoding compliance validation:

- **UTF-8 Enforcement**: Validates that GEDCOM 7.0 files use UTF-8 encoding exclusively. ANSEL and UTF-16 encodings are rejected for 7.0 files (they remain valid for 5.5/5.5.1).
- **Control Character Validation**: Detects banned C0 control characters (U+0000-U+001F) in 7.0 files, except for allowed whitespace: TAB (U+0009), LF (U+000A), and CR (U+000D).

```go
// Run encoding validation
validator := validator.New()
issues := validator.ValidateEncoding(doc)

// Or as part of full validation
allIssues := validator.ValidateAll(doc)
```

| Error Code | Severity | Description |
|------------|----------|-------------|
| INVALID_ENCODING_FOR_VERSION | Error | Non-UTF-8 encoding in GEDCOM 7.0 file |
| BANNED_CONTROL_CHARACTER | Error | Banned C0 control character found in 7.0 file |

### Negative Assertions (NO)

GEDCOM 7.0 negative assertions record that an event did NOT occur - explicit statements like "never married" or "no death record found." This is different from simply having no information about an event.

Negative assertions decode into `Individual.Events` and `Family.Events` alongside the events that happened, with `IsNegative` set. Two helpers on both types separate them, so a reader that treats events as facts cannot pick up a `NO` by accident:

```go
// Events that happened (NO assertions and nil entries left out)
for _, event := range individual.OccurredEvents() {
    fmt.Println(event.Type, event.Date)
}

// Negative assertions only
for _, event := range individual.NegativeAssertions() {
    fmt.Printf("NO %s", event.Type)  // "NO MARR"
    if event.Date != "" {
        fmt.Printf(" during %s", event.Date)
    }
}
```

The library's own readers skip negative assertions: `BirthEvent`, `DeathEvent`, `BirthDate`, `DeathDate`, `BirthPlace`, `DeathPlace`, `EventOf` and `Family.MarriageEvent`; the date-logic rules (`DEATH_BEFORE_BIRTH`, `MARRIAGE_BEFORE_BIRTH`, lifespan and parent-age checks) and the quality report's completeness counts; and duplicate detection's birth-date comparison. Converting to GEDCOM 5.5 or 5.5.1, which have no `NO` structure, drops every negative assertion (the `NO` line and its subordinates, and the negated event from the typed model) and reports it as data loss. Code that ranges over `Events` directly must check `IsNegative` or use the helpers.

| Field | Description |
|-------|-------------|
| IsNegative | True if this is a NO assertion (event did not occur) |
| Type | The event type that did not occur (MARR, DEAT, DIV, etc.) |
| Date | Optional date range when non-event was known |
| SourceCitations | Evidence supporting the negative assertion |
| NoteXRefs / InlineNotes | Notes explaining the negative assertion |

Supported on: Individual events (NO MARR, NO DEAT, NO NATU, NO EMIG, etc.) and Family events (NO DIV, NO ANUL)

### Phrases (PHRASE)

A `PHRASE` qualifying a typed value is decoded into a `<Value>Phrase` field
beside it, and written back beneath that value
([ADR 0010](docs/decisions/0010-phrase-typed-access.md)):

| PHRASE under | Field |
|--------------|-------|
| `NAME.TYPE` | `PersonalName.TypePhrase` |
| `FAMC.PEDI` | `FamilyLink.PedigreePhrase` |
| `ASSO` | `Association.Phrase` |
| `ASSO.ROLE` | `Association.RolePhrase` |
| `ADOP.FAMC.ADOP` | `Event.AdoptedByPhrase` |
| Event/attribute `AGE` | `Event.AgePhrase`, `Attribute.AgePhrase` (an empty `AGE` with a `PHRASE` is a phrase-only age, with `Age` empty; the encoder writes it as an empty `AGE` for 7.0 output only) |
| Family event/attribute `HUSB.AGE`, `WIFE.AGE` | `HusbandAgePhrase`, `WifeAgePhrase` on `Event` and `Attribute` (a phrase-only spouse age is written like a phrase-only `AGE`, with its `HUSB`/`WIFE` line, for 7.0 output only) |
| Event/attribute `SDATE` | `Event.SortDatePhrase`, `Attribute.SortDatePhrase` |
| `FAM.HUSB`, `FAM.WIFE` | `Family.HusbandPhrase`, `Family.WifePhrase` |
| `FILE.FORM.MEDI` | `MediaFile.MediaPhrase` |
| `CALN.MEDI` | `CallNumber.MediaPhrase` |
| `DATE` | `Date.Phrase` (an empty `DATE`, or one whose value does not parse, with a `PHRASE` is a phrase-only date). `Date.PhraseSubstructure` tells a `PHRASE` apart from a 5.5.1 `(text)` value; the encoder writes it beneath event, attribute and LDS ordinance dates for 7.0 output only |

`PHRASE` under a value with no typed field (`CHIL` and others listed in the
ADR) stays in `Record.Tags`. The `PHRASE` under `ALIA` is `Alias.Phrase`,
and under `FAMC.STAT` `FamilyLink.StatusPhrase`.

### GEDZIP Archives (.gdz)

The `gedzip` package reads and writes GEDZIP, the GEDCOM 7 packaging format: a
zip archive holding the dataset as `gedcom.ged` plus the local files its `FILE`
and `FILE.TRAN` payloads name. See the [GEDZIP guide](docs/guides/gedzip.md)
and [ADR 0012](docs/decisions/0012-gedzip-archive-model.md).

**Read**

- `gedzip.OpenReader(name, opts)` and `gedzip.NewReader(r, size, opts)` read
  the archive's directory and inflate nothing
- `Reader.Decode` and `Reader.DecodeWithDiagnostics` stream `gedcom.ged` through
  the ordinary decoder, so `DecodeOptions`, line-length, character-set and BOM
  handling are those of decoding the file on its own
- `Reader.Open(fileRef)` opens one media file by the `FILE` or `FILE.TRAN`
  payload that names it; media is read lazily and never loaded as a whole
- `Reader.Entries()` lists every file entry, with the reason for any that
  cannot be read; `Reader.FS()` exposes the readable media as an `fs.FS`
- `Reader.CheckRefs(doc)` reports the references the archive does not satisfy:
  a local file with no entry or an unreadable one, a reference to `gedcom.ged`,
  a `file:` URL, an invalid path. Web references (`ftp`, `http`, `https`) have
  no entry and are never a problem. `FILE` payloads of inline `OBJE`
  structures are checked as well as those of `OBJE` records
- `gedzip.ClassifyFileRef(ref)` applies the GEDCOM 7 File Path rules to a
  payload: local (with its entry name), web, `file:` URL or invalid

**Write**

- `gedzip.Write(w, doc, media, opts)` streams a GEDCOM 7.x document and the
  local files it references, from any `fs.FS` (`os.DirFS`, `fstest.MapFS`, or
  another archive's `Reader.FS()`), to an `io.Writer`
- The archive holds `gedcom.ged` first, then one entry per distinct local file
  the written dataset names, sorted by name. Unreferenced files in the source
  are not written
- The same document and media give the same bytes: timestamps and modes are
  fixed
- Text (the dataset and media with a text extension) is deflated; other media
  is stored
- Non-ASCII entry names are written as UTF-8 and marked so that Info-ZIP
  `unzip` keeps them
- Strict: a document that is not written as GEDCOM 7.x
  (`ErrNotGEDCOM7`), a `file:` URL or invalid payload (`ErrNotLocal`), a
  reference to `gedcom.ged` (`ErrReservedName`) and a local reference with no
  regular file in the source (`ErrMissingMedia`) are refused before anything
  is written, every refused reference in one joined error
- `WriteOptions.Encode` (an `*encoder.EncodeOptions`; nil means the encoder's
  defaults) sets how the dataset is encoded. Its `TargetVersion`, when set,
  decides the version the dataset is written as, and so whether `Write` accepts
  the document

**Bounded**

- `ReadOptions` caps entry count (`MaxEntries`), the dataset's uncompressed
  size (`MaxDocumentBytes`), each media entry's (`MaxEntryBytes`), the declared
  total (`MaxTotalBytes`), the compression ratio of larger entries
  (`MaxCompressionRatio`) and the length of each entry's name
  (`MaxNameBytes`). Zero means the default (the `gedzip.Default*`
  constants) and a negative value means unlimited
- The limits are checked against the names and sizes the archive declares when
  it is opened; an archive over any of them is refused whole with
  `ErrLimitExceeded`. The size limits are held again while inflating
- An entry that is encrypted, a symbolic link or other special file, compressed
  with anything but Store or Deflate, duplicated, or not named with a clean
  relative UTF-8 path can never be opened (`ErrUnusableEntry`). It does not
  stop the dataset or other media from being read, unless it is `gedcom.ged`
- `FuzzGEDZipReader` runs nightly

**Deliberately not done**

- No extraction to disk: the package never writes to the filesystem, and never
  touches it with a path taken from an archive or a payload
- No encryption: encrypted entries are neither read (`ErrEncrypted`) nor
  written
- Strict name matching: the dataset must be named exactly `gedcom.ged`, and a
  local reference matches its percent-decoded entry name byte for byte. No case
  folding, Unicode normalisation, backslash repair or fallback to another
  `.ged` entry; a missing-dataset error names any other root `.ged` entries
- No automatic conversion: `Write` does not convert a 5.5 or 5.5.1 document to
  7.0 and does not rewrite `FILE` payloads; use the `converter` package first

## Character Encoding

| Encoding | Status | Notes |
|----------|--------|-------|
| UTF-8 | Full | With BOM detection |
| ASCII | Full | Subset of UTF-8 |
| LATIN1 / ANSI / ISO-8859-1 / WINDOWS-1252 / CP1252 / WIN-1252 | Full | Decoded as Windows-1252 (curly quotes, dashes, `€`); the five bytes Windows-1252 leaves undefined keep their ISO-8859-1 code points. `ANSI` alone can be read as another code page (see below) |
| Windows-1250 | Full | Central European; no `CHAR` value declares it. Named for `CHAR ANSI` with `DecodeOptions.ANSIEncoding`, or passed to `charset.NewReaderWithEncoding` |
| IBMPC / IBM PC / CP437 / IBM-437 | Full | IBM code page 437 (Brother's Keeper, The Master Genealogist) |
| CP850 / IBM-850 | Full | IBM code page 850 (DOS Latin-1) |
| MACINTOSH / MAC / MACROMAN | Full | Mac OS Roman |
| UTF-16 LE/BE | Full | With BOM detection; without a BOM, recognised by the first line's `0 ` (as GEDCOM 5.5 `CHAR UNICODE` files are written) |
| ANSEL | Full | With combining diacritical reordering; a mark with no base character stays on the line it came from |

A byte that is not valid UTF-8 in input read as UTF-8 fails a strict decode; lenient decoding replaces it with U+FFFD and reports `INVALID_ENCODING` (see [Lenient Parsing & Diagnostics](#lenient-parsing--diagnostics)). `charset.NewReaderWithOptions` with `ReaderOptions.OnInvalidUTF8` gives the same recovery outside the decoder.

An invalid byte is reported as a `*charset.InvalidUTF8Error` or `*charset.InvalidANSELError` (recover the byte and position with `errors.As`), which match `charset.ErrInvalidUTF8Sequence` and `charset.ErrInvalidANSELByte` with `errors.Is`. The former type names `ErrInvalidUTF8` and `ErrInvalidANSEL` remain as deprecated aliases.

`CHAR ANSI` names no code page: it is whatever Windows code page the producing system used, and Central European producers (Geneanet, Family Historian 7, Brother's Keeper 7) write it over Windows-1250 bytes. Set `DecodeOptions.ANSIEncoding` (or `charset.ReaderOptions.ANSI`) to `charset.EncodingWindows1250` for such files. Left unset, `ANSI` is read as Windows-1252 and a lenient decode emits one `AMBIGUOUS_CODEPAGE` warning at the first byte the two code pages read differently; set `charset.EncodingLATIN1` to read Windows-1252 without it. The declared value is kept in `Header.Encoding` either way.

`CHAR` values are matched without regard to case, and the whole value is read, so `IBM PC` is one value; `UTF8` is accepted for `UTF-8`. An unrecognised value (`IBM WINDOWS`, say) is read as UTF-8 and kept as written in `Header.Encoding`.

The charset declaration is `HEAD.CHAR` at level 1 only. Charset detection, `Header.Encoding` and the encoder's rewrite of `CHAR` to `UTF-8` all read that one line; a `CHAR` nested deeper in the header (`2 CHAR` under `SOUR`, say) is not a declaration, is kept in `Header.Tags` and written back verbatim.

Bytes win over labels where they are unambiguous. A UTF-8 BOM overrides any `CHAR` value, and a `CHAR` of `ANSEL`, `ANSI`/`LATIN1`/`ISO-8859-1` or `ASCII` is overridden when the first 64 KiB of input hold at least one valid multi-byte UTF-8 sequence and no invalid one — the common "declares ANSEL, writes UTF-8" defect. Either override emits `CHARSET_MISMATCH`; `Header.Encoding` keeps what the file declares and `Header.DetectedEncoding` records what it was decoded as. `charset.NewDetectingReader` exposes the same decision (`charset.Detection`) below the decoder.

The individual probes are exported too. `charset.DetectBOM(r)` reports a UTF-8 or UTF-16 LE/BE byte order mark (`EncodingUnknown` when there is none), and `charset.DetectEncodingFromHeader(r)` reads `HEAD.CHAR`, probing no further than the header or 64 KiB (`EncodingUnknown` when it is absent or unrecognised). Each returns a reader that replays the input, minus a BOM `DetectBOM` consumed. `charset.ValidateBytes` and `charset.ValidateString` report whether a value is valid UTF-8.

## Document Operations

### Building Documents

`gedcom.NewDocument(version)` returns an empty document ready to fill: a
header with `Version` set, and `DeclaredVersion` too when the version is one
the library recognizes (so the document uses that version's pointer grammar),
an empty `Records` slice, an empty `XRefMap` and a `Trailer`.

```go
doc := gedcom.NewDocument(gedcom.Version70)
err := doc.AddRecord(&gedcom.Record{XRef: "@I1@", Type: gedcom.RecordTypeIndividual,
    Entity: &gedcom.Individual{XRef: "@I1@", Names: []*gedcom.PersonalName{{Full: "Ada /Lovelace/"}}}})
```

- `Document.AddRecord` appends a record and indexes it in `XRefMap`, so
  `GetIndividual`, `Parents` and the other lookups find it
- A record whose XRef is already indexed is rejected with an error wrapping
  `gedcom.ErrDuplicateXRef`, leaving the document unchanged; a nil record or
  document returns `gedcom.ErrNilRecord` / `gedcom.ErrNilDocument`
- A record with an empty XRef is appended but not indexed
- `Document.FreeXRef(prefix)` returns the first `@<prefix><n>@` that no record
  defines and no pointer names, in the records or the header, so a new record
  never takes the XRef of a dangling pointer and becomes its target. Pointers
  are matched under the version the header declares. It reserves nothing; to
  add several records, take one `Document.NewXRefAllocator()` and call
  `XRefAllocator.Next(prefix)` for each. An allocator is a snapshot: it does
  not see records added to the document after it was made
- `Document.ReindexXRefs` rebuilds `XRefMap` from `Records` after direct
  edits; the first record wins when two share an XRef, as in the decoder

### Editing Records

Replace or remove a record of a decoded document with `Records` and `XRefMap`
kept in step, and decode edited GEDCOM text back into records:

```go
records, diags, err := decoder.DecodeRecords(strings.NewReader(edited), doc, nil)
err = doc.ReplaceRecord(records[0])     // same position in Records
refs, err := doc.RemoveRecord("@I2@")   // pointers to @I2@ left behind
```

- `Document.ReplaceRecord` puts a record in place of the one indexed under its
  XRef, at the same position in `Records`; `XRefMap` and the typed lookups
  return the new record. An XRef the document does not index is an error
  wrapping `gedcom.ErrUnknownXRef`, leaving the document unchanged
- `Document.RemoveRecord` removes the record from `Records` and `XRefMap` and
  returns each pointer still naming it, as a `gedcom.Reference` (holding
  record's XRef and tag path, such as `FAM.CHIL` or `HEAD.SUBM`); the pointers
  are reported, not changed
- `Document.Citations(sourceXRef)` lists every citation of a source, in
  document order, as a `gedcom.CitationRef`: its holder and tag path (as
  `RemoveRecord` reports them, such as `INDI.DEAT.SOUR` or `HEAD.NOTE.SOUR`),
  its `SOUR` line, the folded `PAGE`, and the pointers of the `OBJE` lines
  under it. It reads raw `Tags`, nesting a level-jumped line under the
  citation by SI-023, so a record built in code with no `Tags` is not searched
- `Record.MoveSubstructure(t, before)` moves a structure, with every line
  beneath it, before a sibling (or after its last sibling when `before` is
  nil); `Record.MoveToParent(t, newParent, version)` moves one under a
  different parent, shifting its levels, re-splitting a value only where the
  move pushes a line past 255 bytes, and dropping it when an identical one is
  already there; `Record.SetChild(parent, tag, value, version)` sets a structure's first
  child with that tag, replacing its value and its old `CONT`/`CONC` lines as
  `SetFullValue` does, or adds one; `Record.RemoveChildren(parent, tag)`
  removes each such child with its subtree. A nil parent is the record itself.
  `merge.FoldSubstructure(rec, keep, drop)` folds a structure into a sibling,
  moving the lines keep lacks and keeping an identical citation once. All five
  edit `Record.Tags` in place and keep every untouched line's `LineNumber`, so
  a layout-preserving encode changes only the lines edited — see
  [Editing Lines Within a Record](docs/guides/editing-and-merging.md#editing-lines-within-a-record)
- `Record.MediaLinks()` returns the record-level media links (the `OBJE`
  structures directly under the record) of an individual, family, source or
  submitter record, with no switch over the entity type. Its second result is
  false for a record type whose typed entity holds none, which tells that
  apart from a record that has none.
  `Record.AddMediaLink(link)` appends one. It returns an error
  wrapping `gedcom.ErrNoMediaLinks` for a record type that cannot carry links
  or a record with no `Entity`, and `gedcom.ErrNilMediaLink` for a nil link.
  It does not look for a link already present, and on a record with raw `Tags`
  the new link is written only after `encoder.SyncTags`
- `Document.AttachMedia(xref, path)` links a media file from an individual,
  family or source record in one call: it reuses the `OBJE` record whose `FILE`
  names the path (`\` read as `/`), or adds one under a free XRef with a `FORM`
  for the declared version (`image/jpeg` for 7.0, `jpg` for 5.5.1, `jpeg` for
  5.5; `application/octet-stream`, or the lowercase extension for 5.x, when the
  extension is unknown), then links it unless the record already does. The
  `gedcom.AttachMediaResult` names the `OBJE` record and says whether it was
  created, linked or already linked. An unknown XRef wraps
  `gedcom.ErrUnknownXRef`, a record type without media links
  `gedcom.ErrNoMediaLinks`, and a 5.5 or 5.5.1 path with no extension that
  needs a new record `gedcom.ErrNoMediaFormat` (`FORM` is required there and
  nothing names the format); the document is unchanged on error
- `decoder.DecodeRecords` decodes a fragment of level-0 records (no `HEAD`,
  no `TRLR`) under the target document's version, identifier grammar and
  encoding, to the records the whole-file decoder gives the same lines, with
  diagnostics counted from the fragment's first line. A `HEAD`, `TRLR` or
  leading subordinate line is an error wrapping `decoder.ErrNotRecords`
- `decoder.DecodeHeader` decodes a header-only fragment (`0 HEAD` and its
  lines) the same way, under the target document's version, identifier grammar
  and encoding, to the header the whole-file decoder gives the same lines. A
  record, `TRLR`, second `HEAD` or missing `0 HEAD` is an error wrapping
  `decoder.ErrNotHeader` that names the line. `Document.ReplaceHeader` puts
  the header in place and sets `Vendor` and `Schema` from it
- With a layout-preserving encode, every record not replaced or removed is
  written byte for byte as read, and so is every line outside a replaced
  header: decoded records and headers carry no line numbers, so they never
  borrow the layout of the source's lines

### Graph Traversal

Transitive walks across family links, returning XRef sets that compose into other operations (e.g., `Subset`):

```go
descendants := doc.Descendants("@I1@")  // BFS through FAMS → children
ancestors   := doc.Ancestors("@I1@")    // BFS through FAMC → parents
```

Convenience wrappers on `*Individual` that resolve XRefs to records:

```go
for _, child := range ind.Descendants(doc) { /* ... */ }
for _, parent := range ind.Ancestors(doc)   { /* ... */ }
```

Generation-aware variants (Document methods) report each relative's
generation (1 = parents or children) and take a depth limit. Zero **or any
negative value** means unlimited, so clamp a computed limit before passing
it if it can reach 0:

```go
for _, rel := range doc.AncestorsWithGenerations("@I1@", 3) {
    fmt.Println(rel.Generation, rel.XRef) // parents, grandparents, great-grandparents
}
rels := doc.DescendantsWithGenerations("@I1@", 0) // every generation
```

`BirthAncestorsWithGenerations` takes the same arguments but follows only
birth links (`PEDI BIRTH` in any case, or no `PEDI`; see `IsBirthPedigree`),
so step, adoptive and foster parents and their ancestors are left out. A
parent reached by both a birth and a non-birth link is kept:

```go
birthLine := doc.BirthAncestorsWithGenerations("@I1@", 0)
```

`BirthDescendantsWithGenerations` is the same walk downward: it follows a
child only through a birth link to the family, so adopted, foster and step
children and their descendants are left out.

- BFS ordering: closer generations precede farther ones
- Follows a family link only when both sides record it (see
  [Relationship Traversal](#relationship-traversal)), so a stray `FAMS` does not
  pull an unrelated family's children in as descendants
- Cycle-safe via visited-set termination
- Results exclude the seed individual
- Missing or non-individual XRefs return nil
- A person reachable by more than one path (pedigree collapse) appears
  once, at the generation of the shortest path
- No application-level policy baked in (no "include spouses" knob) —
  callers compose that by unioning seed sets

### Presumed Living

One documented test for who is presumed living, which consumers that share
tree data can adopt before redacting (it compares whole years and consults
close relatives, so it can differ from a consumer's own birth-date rule):

```go
living, reason := ind.PresumedLiving(doc, gedcom.LivingConfig{ReferenceYear: 2026})
```

- Not living: a death, burial or cremation event (dated or not, including
  `1 DEAT Y`), or a dated event more than `MaxAge` years (default 110) before
  the reference year — the individual's own events and attributes, events of
  families they are a spouse in, and their children's events and attributes
- Otherwise presumed living, including an individual with no dates at all
  (the protective default)
- `reason` (`LivingReason`) names the deciding rule; `ReferenceYear` (default
  the current year) makes results reproducible
- `PresumedLivingDecision` applies the same rules and also names the deciding
  event: its tag (`DEAT` when present, otherwise `BURI` or `CREM` for a death),
  its date as written and the xref of the individual, spouse family or child
  it is on
- Parents' and spouses' dates, negative assertions and LDS ordinances are not
  consulted; only parsed dates (`ParsedDate`) count
- With a nil `doc` only the individual's own record is read

### Subset Extraction

Build a self-contained sub-document from a seed set of XRefs. Performs
transitive reference closure (FAM, SOUR, NOTE, OBJE, REPO, SUBM, SNOTE)
and emits a valid document. The source is not mutated.

```go
sub, err := doc.Subset(doc.Descendants("@I1@"))
```

- Header carries Version, DeclaredVersion, Encoding, DetectedEncoding,
  SourceSystem, SourceVersion, SourceName, SourceCorporation, Destination, Date, Time,
  Language, Copyright, PlaceForm, AncestryTreeID, and Schema from the source
- Spaced pointers (`@N 1@`) are followed in a document whose header
  declares GEDCOM 5.5 or 5.5.1 (`Header.DeclaredVersion`), as they are by
  `merge` and the validator's broken-pointer check
- `Header.Submitter` is always carried across: the submitter record it
  names (and anything that record references) is pulled into the
  closure, even for an empty seed set. Only a pointer that resolves to
  an actual `SUBM` record is followed — one naming a different record
  type, or nothing at all, is cleared rather than reported as an error.
  A value that is not pointer-shaped, such as 7.0's `@VOID@` null pointer,
  is carried through unchanged so the typed field and the raw tag agree
- **Privacy note:** the submitter record carries whatever `Address`,
  `Phone` and `Email` the source file recorded for whoever produced it.
  Every subset therefore includes those contact details, even when the
  seeds are unrelated. Clear or replace the submitter record before
  sharing an extract if that is not wanted
- Raw header tags with XRef fields are filtered: kept only when the
  pointer target is in the closure
- Strict mode: unknown seeds and dangling references during closure
  walking return errors wrapping `gedcom.ErrUnknownXRef`
- `@VOID@` is skipped as the null pointer (not treated as a missing ref)
  when `Header.Version` is 7.0, or when no version is declared and no
  record is named `@VOID@`; this is the rule `gedcom.Apply` uses
  (`Document.IsRecordPointer`); in a 5.5/5.5.1 document it is an ordinary
  identifier, followed like any other pointer and accepted as a seed
- XRefs are preserved exactly — callers needing fresh IDs apply an
  XRef remap as a separate step

### Bounded Subset

Cut a branch out of a document along the boundary of a set of individuals.
`Subset` follows every reference, so a seed usually pulls in the whole
connected tree; `BoundedSubset` stops at individuals and families.

```go
branch, dropped, err := doc.BoundedSubset([]string{"@I3@", "@I7@"})
```

- Holds exactly the given individuals, every family with one of them as a
  member (HUSB, WIFE, CHIL, or named by their FAMC/FAMS), and everything
  those records reference that is not an individual or family, plus every
  such record the header points at
- A pointer to an individual or family outside the result is removed with
  its subordinate lines, from the raw Tags and the typed Entity alike, so
  the result is self-contained; each one is reported as a `DroppedPointer`,
  with the `Position` a level-1 line had among the record's level-1 lines
- Seeds must be individuals (`gedcom.ErrNotIndividual`) that resolve
  (`gedcom.ErrUnknownXRef`); a dangling reference is an error, as in `Subset`
- Zips back together with `merge.ZipSharedXRefs`: the bounded subsets of
  S1 and S2 combine into the bounded subset of S1 ∪ S2. A family's HUSB,
  WIFE and CHIL lines are always restored (`DroppedPointer.Restorable`); a
  pointer only one subset's records hold, such as an `ASSO` naming someone
  outside the set, is lost from the cut. Round-tripping needs raw Tags, as a
  decoded document has; a record the cut left with no lines zips back too.
  A conflict's reason is a `merge.ConflictReason`
- Subsets written to files and read back zip into the master's line order,
  children of a split family included, when the second subset's
  dropped-pointer report is passed in `ZipOptions.DroppedFromDoc2`

### Pointer Classification and Walking

The rules `Subset`, `merge` and the validator use to tell a pointer from
other text, and to find the pointers a record holds, are exported:

| Function | Description |
|----------|-------------|
| `gedcom.IsPointerXRef(s)` | `s` is shaped like `@xref@` under the GEDCOM 7.0 grammar (no whitespace, no interior `@`) and is not `@VOID@` |
| `gedcom.IsPointerXRefForVersion(s, v)` | The same, also accepting the spaced identifiers 5.5 and 5.5.1 allow (`@N 1@`) when `v` is one of them |
| `Document.IsPointerXRef(s)` | `IsPointerXRefForVersion` with the version the header declares |
| `Document.IsRecordPointer(s)` | `s` names a record identifier in this document: a pointer, or `@VOID@` where it is not the null pointer |
| `Document.IsNullPointer(s)` | `s` is `@VOID@` and is the 7.0 null pointer in this document |
| `gedcom.Visit(record, fn)` | Calls `fn` for every pointer reachable from the record's `Entity` and raw `Tags`, 7.0 grammar; `@VOID@` is not visited |
| `gedcom.VisitForVersion(record, v, fn)` | `Visit` under the grammar of version `v`; for 5.5/5.5.1, `@VOID@` is visited as an ordinary identifier |

```go
for _, record := range doc.Records {
    gedcom.VisitForVersion(record, doc.Header.DeclaredVersion, func(xref string) {
        fmt.Println(record.XRef, "->", xref)
    })
}
```

`Visit` skips definition sites (`Record.XRef` and entity `XRef` fields) and
calls `fn` once per occurrence, so a pointer held by both the entity and the
raw tags is visited more than once. Pass the declared version
(`Header.DeclaredVersion`), not the possibly guessed `Header.Version`.

### Deep Copy

Public `Clone()` methods on `Document`, `Header`, `HeaderSourceData`, `Corporation`, `Trailer`, `Record`,
`Tag`, `Individual`, `Family`, `Source`, `Repository`, `Note`,
`MediaObject`, `Submitter`, `Submission`, and `SharedNote`. All return nil for a nil
receiver and share no pointers with the original.

```go
copy := doc.Clone()  // pure function; original unchanged
```

`gedcom.CloneTags([]*Tag) []*Tag` is the slice complement to
`Tag.Clone()`.

### JSON Struct Tags

The document model (`Document`, `Header`, `Record`, `Tag`, the nine entity
types and the value types they hold) carries `json` struct tags, so
`encoding/json` writes a document at a small multiple of the file:
`pres2020.ged` (1.1 MB) marshals to 8.3 MB, where it was 29.0 MB.

- `Document.XRefMap` is `json:"-"`. It indexes the records already in
  `Records`, and used to write every record a second time.
- Every other field is `omitempty` where its zero value means absent. Member
  names are the Go field names.
- `Tag.Level`, `Date.Calendar` and `Date.Modifier` are always written: level 0,
  Gregorian and "no modifier" are values. `SourceCitation.Quality` is a
  pointer, so a quality of 0 is written and only a missing one is omitted.

No value is lost: reading the JSON back gives the model that was written,
`Tags` included, with one difference in form. An empty slice or map is omitted
like a nil one, so it reads back as nil: `len` is 0 either way, but
`reflect.DeepEqual` tells them apart (a new document's `Records`, or the
`TagMappings` of a 7.0 header whose `SCHMA` has no `TAG`). Two steps are the caller's, because the library has no JSON
reader of its own. `Record.Entity` is an interface, so `encoding/json` reads it
as a `map[string]interface{}` — unmarshal that member into the type
`Record.Type` names — and `XRefMap` is rebuilt with `Document.ReindexXRefs()`.
This is struct metadata, not a JSON export format: the shape follows the Go
types and gains a member whenever a type gains a field.

### Merge Primitives

The `merge` package provides mechanical building blocks for combining
documents. It handles the bookkeeping (XRef remapping, header
compatibility, collision resolution) without imposing record-level
merge policy — that belongs in the consuming application.

```go
// Remap every XRef through a caller-supplied transform.
remapped, mapping, err := merge.RemapXRefs(doc, func(old string) string {
    return "@a_" + old[1:]  // prefix into a disjoint namespace
})

// Combine two documents with a chosen collision strategy.
combined, report, err := merge.Combine(doc1, doc2, merge.CombineOptions{
    CollisionStrategy: merge.PrefixDoc2,
    Prefix:            "b_",
})
```

| Function | Description |
|----------|-------------|
| `merge.RemapXRefs(doc, transform)`, `merge.RemapXRefsContext(ctx, doc, transform)` | Pure XRef rewrite preserving referential integrity; original document unchanged. The `Context` form stops with an error wrapping `ctx.Err()` once ctx is done. Records whose XRef is not pointer-shaped (e.g. recovered from a malformed line) are left as-is |
| `merge.Combine(doc1, doc2, opts)` | Merge two documents with a configurable collision strategy (`ErrorOnCollision`, `PrefixDoc2`, `PrefixAllDoc2`, `RenumberDoc2`, `ZipSharedXRefs`) |
| `merge.Individuals(doc, keep, drop, opts)` | Fold the individual `drop` into `keep`, which the caller names; original document unchanged. A line the record may hold once (`SEX`, `CHAN`) with keep's value is folded into keep's, listed in `RecordMergeReport.Folded`. `RecordMergeOptions.FoldEvents` folds an event or attribute recording the same event (same tag, value, parsed date and `TYPE`; same place or one missing; an event's `Y` flag matches an empty value) into keep's, listed in `RecordMergeReport.Folded`. A pointer the merge leaves naming keep from keep itself (each associate's `ASSO` to the other) is kept and listed in `RecordMergeReport.SelfPointers` |
| `merge.Families(doc, keep, drop, opts)` | The same for two family records; a child both list is listed once |
| `merge.RepeatedEvents(doc, xrefs...)`, `merge.FoldRepeatedEvents(doc, xrefs...)` | Find, within each individual or family record (or those named), the events and attributes recorded more than once by the `FoldEvents` rule, as `EventGroup`s; fold each group into its first member, keeping every citation and note, with one `RecordFold` per structure removed in `FoldReport.Folded`. Records with no group keep their lines; original document unchanged. `RepeatedEventsContext` and `FoldRepeatedEventsContext` take a `Context`, checked per substructure, to bound the pairwise comparison of a large record |
| `merge.RepeatedNames(doc, xrefs...)`, `merge.FoldRepeatedNames(doc, xrefs...)` | Find, within each individual record (or those named), the `NAME` structures that are the same name (values equal by `gedcom.SamePersonalName`, `TYPE` and name pieces agreeing), as `NameGroup`s; fold each group into its first member as `FoldSubstructure` does, so each distinct citation is kept once, with one `RecordFold` per name removed in `FoldReport.Folded`. Records with no group keep their lines; original document unchanged. `RepeatedNamesContext` and `FoldRepeatedNamesContext` take a `Context`, checked per substructure |
| `merge.FoldSubstructure(rec, keep, drop)` | Fold one substructure of a record into a sibling, in place: each line under drop that keep does not hold identically moves under keep, and drop is removed. No line is matched by value, so it works for any tag at any level (a repeated `NAME`, two citations of one source) |
| `merge.FoldEvent(doc, xref, keep, drop, opts)` | Fold one named event or attribute of an individual or family into another with the same tag. Lines the version's grammar allows once under the event (`PLAC`, `DATE`, `TYPE`, `AGE`, ...) and the event's own value are compared: one keep lacks moves, an identical one is kept once, and one that differs is a conflict, listed in `FoldReport.Conflicts` and written under keep as `NOTE <prefix><TAG> <value>` (lines beneath it following at their relative levels) with `FoldEventOptions.NotePrefix`, or refused with an error wrapping `ErrInvalidMerge` without it. Repeatable lines (`SOUR`, `NOTE`, `OBJE`) move as `FoldSubstructure` moves them; other lines keep their layout; original document unchanged |
| `merge.Sources(doc, keep, drop, opts)` | Fold the source `drop` into `keep` and repoint every citation of it, at any depth. A line that may occur only once (`TITL`, `AUTH`, ...) is carried when keep lacks it; one that differs stays keep's and is listed in `RecordMergeReport.Conflicts` |
| `merge.Repositories(doc, keep, drop, opts)` | The same for two repository records and the `REPO` pointers of sources |
| `merge.Media(doc, keep, drop, opts)` | The same for two multimedia (`OBJE`) records and every link to them, at any depth. A `FILE` of drop with keep's value is folded into keep's; a different one is added and listed in `RecordMergeReport.Conflicts` with `Carried` set. A link to drop beside a link to keep is folded into it and listed in `RecordMergeReport.Collapsed`; a `CROP` or `TITL` under it that differs from the kept link's is a conflict, naming that link in `Conflict.Link` |

`PrefixDoc2` and `RenumberDoc2` rename only the doc2 records whose XRef doc1
also holds, and the XRefs doc2 points at but does not define that doc1 holds,
so a broken pointer in doc2 stays broken instead of resolving to doc1's record.
`RemapXRefs` passes such dangling XRefs to its transform after the records'
and rewrites the pointers to them. `PrefixAllDoc2` puts `CombineOptions.Prefix` in front of every
doc2 XRef, colliding or not, so a record's XRef shows which document it came
from; `CombineReport.RemappedXRefs` then lists every doc2 record with a
pointer-shaped XRef. An XRef doc2 points at but does not define is prefixed
too, so a broken pointer in doc2 stays broken instead of resolving to the doc1
record of that XRef. A broken pointer in doc1 stays broken as well:
`PrefixDoc2` and `RenumberDoc2` rename a doc2 record whose XRef doc1 points at
but does not define, and `RenumberDoc2` never renumbers a record onto such an
XRef. Where a strategy leaves one document's broken pointer resolving to the
other's record (`ErrorOnCollision` always, a prefixed XRef doc1 already points
at otherwise), `CombineReport.BoundDanglingXRefs` lists the XRef.

`ZipSharedXRefs` is for documents cut from one master, such as bounded
subsets: a shared XRef is one record. Identical records collapse to one;
records that differ only in lines pointing at individuals or families are
unioned, merging each run of such lines in source line order. Subsets read
back from files carry their own line numbers, so pass what `BoundedSubset`
reported dropping from doc2 in `CombineOptions.Zip` (a
`ZipOptions.DroppedFromDoc2`) to merge a record's level-1 pointer lines by
`DroppedPointer.Position` instead, which puts a split family's `CHIL` lines
back in the master's order. doc1 needs no
report, so each step of a chain of zips passes the report of the subset it
adds. A report that does not fit a record (another master's, or a
hand-edited file) is ignored for it. With no report, a record takes doc2's
order when doc2 holds every level-1 pointer line of doc1's. Any other
difference is a `RecordConflict`: `Combine` fails with `ErrRecordConflict`
and no output, or keeps doc1's record and reports the conflict in
`CombineReport.RecordConflicts` when `CombineOptions.KeepFirstOnConflict`
is set. A record without an XRef that doc1 also holds, with the same type,
value and lines, is held once.

`Combine` returns a `CombineReport` describing the XRefs that were
remapped on doc2 and any header fields where doc1's value was kept
over a differing doc2 value. Both inputs are deep-copied; neither is
mutated. The typed views of header substructures (`SourceVersion`,
`SourceName`, `SourceCorporation`, `Destination`, `Time`, `PlaceForm`) follow
the raw structure that holds them, so a doc2 `SOUR`, `DEST`, `DATE` or `PLAC`
dropped in favour of doc1's is reported as a `Tags.<tag>` conflict.
A `PlaceForm` set on a header with no raw `PLAC` (a document assembled in
memory) counts as that document's `PLAC`: doc1's keeps doc2's out, doc2's is
used when doc1 states none, and either way the combined header carries it as
`PLAC.FORM`. The combined document has one default place form, so places from
the other input with no `FORM` of their own are read under it.
A GEDCOM 7.0 `SCHMA` is the union of the two documents' tag mappings: doc2's
`TAG` lines for tags doc1 does not map are added to doc1's `SCHMA`, and a tag
the two map to different URIs keeps doc1's URI and is reported as a
`Schema.<tag>` conflict naming both URIs. Any other doc2 `SCHMA` line the
result does not hold (a level-2 line other than `TAG`, a `TAG` that maps
nothing, a line beneath a `TAG` doc1 already maps) is reported as a
`Tags.SCHMA` conflict giving the line.
Set `CombineOptions.KeepFirstHeader` to keep doc1's header alone, under any
strategy: every level-1 structure of doc2's header, including those doc1 lacks
(a `NOTE`, a `DEST`) and vendor extensions, is dropped and reported as a
`Tags.<tag>` conflict, and doc2's differing typed header values (and its
`Schema` and `Vendor`) are reported by name. Under either policy a dropped
structure is listed once: one whose value has a typed field and differs from
doc1's (`SOUR` as `SourceSystem`, `LANG` as `Language`) is listed under the
field with both values, not as `Tags.<tag>` too (`DATE`, `SUBM` and `PLAC`
have typed entries under `KeepFirstHeader` only). A `Vendor` entry, the
document's detected vendor, accompanies `SourceSystem` when the files come
from different recognized vendors. `SourceSystem`, `AncestryTreeID` and
`Vendor` are read from `SOUR`, so when doc1 has a raw `SOUR`, even an empty
one, they stay doc1's and doc2's differing values are reported. The only exception is the
version: a doc1 header with no `Version` (built in code) takes doc2's.
Differing non-empty header versions or encodings are refused
with `ErrIncompatibleHeader`; set `CombineOptions.IgnoreEncodingMismatch`
to merge documents whose declared encodings differ (text is UTF-8 in
memory either way) — doc1's encoding is kept and the difference is
reported as a `HeaderConflict`. Argument errors wrap `merge.ErrNilDocument`
(a nil document) or `merge.ErrInvalidOptions` (an unknown strategy, a
`PrefixDoc2` or `PrefixAllDoc2` with no `Prefix`, a nil transform), so `errors.Is` separates
them from the data errors `ErrIncompatibleHeader`, `ErrXRefCollision` and
`ErrInvalidRemap`.

`Individuals` and `Families` merge two records the caller has decided are
one; deciding that stays with the caller. Every level-1 substructure of
`drop` is added under `keep` (after `keep`'s last one with the same tag)
unless `keep` already holds one with the same lines. Every pointer to `drop`,
typed or raw (FAMS, FAMC, HUSB, WIFE, CHIL, ASSO, ALIA, vendor tags), is
repointed to `keep`, except a level-1 line that would then repeat a sibling
line for line, such as a second CHIL for the same child, which is removed;
`drop` leaves `Records` and `XRefMap`. A line that may occur only once in
the record for the document's version (`SEX`, `RESN`, `CHAN`, `HUSB`,
`WIFE`) with the same value as `keep`'s is folded into it: the lines under
`drop`'s that `keep`'s lacks are added under `keep`'s and the fold is listed
in `RecordMergeReport.Folded`, unless a line under it that may occur only
once (a `CHAN`'s `DATE`) differs. No other policy applies: a differing
`SEX` or `HUSB` is added too, for the validator to report. The raw Tags are
authoritative, so the edited records' typed Entities are rebuilt from them;
call `encoder.SyncTags` first to keep typed edits not yet in the Tags.
The `RecordMergeReport` lists what was moved, what was deduplicated, every
pointer repointed and every line collapsed. Merging a record into itself, a
missing record (also `gedcom.ErrUnknownXRef`), one of the wrong type, one
defined twice, or where a record involved has no raw Tags returns an error
wrapping `merge.ErrInvalidMerge`.

`Sources` and `Repositories` do the same for two source or two repository
records, with one rule more: a level-1 line the document's GEDCOM version
allows only once in the record (`TITL`, `AUTH`, `PUBL`, `ABBR`, `TEXT`, `DATA`
and `CHAN` of a source, `NAME`, `ADDR` and `CHAN` of a repository, `RIN` in
5.5 and 5.5.1, `CREA` in 7.0, a source's `REPO` in 5.5 alone) is not added
beside `keep`'s. It is carried when `keep` has none and deduplicated when the
two are identical; when they differ `keep`'s stays and the pair is listed in
`RecordMergeReport.Conflicts`, `drop`'s lines included, for the caller to
choose. Lines that may repeat (`NOTE`, `OBJE`, `REFN`, `REPO`, `PHON`, vendor
tags) are added and deduplicated as in `Individuals`. Every citation of
`drop`, under any record or substructure and in vendor tags, is repointed to
`keep`; `Sources` removes none, so the citation count and each citation's own
lines (`PAGE`, `DATA`, `QUAY`) are unchanged. `Repositories` removes a `REPO`
line of a source that would repeat a sibling line for line, as `Individuals`
does a `CHIL`.

`Media` does the same for two multimedia (`OBJE`) records. A `FILE` of `drop`
with the value of one of `keep`'s is folded into it when the `FORM` and
`TITL` under them agree; any other is added beside `keep`'s and also listed in
`RecordMergeReport.Conflicts`, since the record then names two files. Every
link to `drop`, under a record, an event or a citation, is repointed to
`keep`, except one beside a link to `keep` under the same parent: that one is
removed, listed in `RecordMergeReport.Collapsed`, and the lines under it
(`CROP`, `TITL`, vendor tags) that the link to `keep` does not hold
identically are added under that link, except a line the link may hold only
once (`CROP` and `TITL` in 7.0) that the link to `keep` holds differently:
that one stays `keep`'s and the pair is listed in
`RecordMergeReport.Conflicts`, with `Conflict.Link` naming the removed link's
record and path. A `FILE` conflict, whose line is in the merged
document, has `Conflict.Carried` set.

### Record Diff

`gedcom.Diff` compares two documents record by record, for questions such
as "what changed between two exports of the same tree?" where a line-based
diff is mostly noise. Neither document is modified.

```go
d := gedcom.Diff(oldDoc, newDoc, &gedcom.DiffOptions{
    IgnoreTags: []string{"CHAN", "_UID"}, // skipped with their subtrees, at any level
})
for _, m := range d.Modified {
    for _, c := range m.Changes {
        _ = c.Removed // old lines, the old document's own tags (LineNumber included)
        _ = c.Added   // new lines
    }
}
```

- Records are matched by XRef and type: `Added`, `Removed` and `Modified`
  (each with the record's changed lines, grouped into hunks under a tag path
  such as `["BIRT"]`). A renumbered record is removed and added; duplicate
  XRefs are matched by occurrence
- Not a change: substructures moved past siblings with a different tag, a
  value split differently across `CONT`/`CONC` lines, line numbers
- A change: everything else, including the order of siblings with the same
  tag (the first `NAME` is preferred, `CHIL` is in birth order) and case or
  whitespace in a value
- `IgnoreTags` also skips whole records of an ignored type (e.g. `_USER`)
- The header is compared only with `IncludeHeader`, since it changes on
  every export
- Records compare by `Record.Tags`, which govern encoding: run
  `encoder.SyncTags` first after editing typed fields. A record with no
  `Tags` (built in code, or edited by clearing them) compares only its
  level-0 line and `SyncTags` skips it; encode and re-decode the document
  to compare what it would write
- Time is linear in the lines of both documents; see
  [Time per API](docs/guides/untrusted-input.md#time-per-api)

## Record Types

### Header (HEAD)

- Version (`GEDC.VERS`), encoding (`CHAR`), transmission date and time
  (`DATE`, `DATE.TIME`), language (`LANG`), copyright (`COPR`), submitter
  pointer and SCHMA, each read at level 1 only, so a nested `NOTE.LANG` or
  `SOUR.DATA.COPR` does not set them
- Source software (`SOUR`): system ID, `VERS` (`SourceVersion`), product
  `NAME` (`SourceName`), `CORP` (`SourceCorporation`, with its address and
  `PHON`/`EMAIL`/`FAX`/`WWW` contact slices) and `DATA` (`SourceData`: the
  source data's name, `DATE`, `DATE.TIME` and `COPR`)
- Destination system (`DEST`) and default place hierarchy (`PLAC.FORM`,
  `PlaceForm`)
- Every typed field is a read view filled by the decoder: `Header.Tags` is
  what a decoded header is encoded from (see the `encoder` package docs)
- A header built in memory, with no `Tags`, is encoded from its scalar fields
  and `PlaceForm`, which is written as `PLAC.FORM` after `LANG`, so a
  document can state its default place hierarchy once; for 7.0 output the
  document's `Schema` is written as `SCHMA` after `GEDC`

### Individuals (INDI)

- Cross-reference ID (`@I1@`)
- Restriction notice (`Restriction`, RESN: `confidential`, `locked`, `privacy`;
  a 7.0 list such as `CONFIDENTIAL, LOCKED`)
- Names with components (given, surname, prefix, suffix, nickname)
- Name types (birth, married, aka)
- Sex (M/F/X/U), with the source citations, notes and `PHRASE` producers write beneath `SEX` in `SexDetail` (no GEDCOM version defines them; the opt-in grammar check reports them as `UNEXPECTED_SUBSTRUCTURE`)
- Events (see Events section)
- Attributes (see Attributes section)
- Family links (FAMC, FAMS) with per-link notes; pedigree types and the 5.5.1/7.0 link status (`STAT`, `FamilyLink.Status`, with its 7.0 `PHRASE`) on FAMC
- Associations (ASSO) with roles (`RELA`/`ROLE`) and the 5.5 record `TYPE` (`Association.RecordType`)
- Aliases (`ALIA`, `Aliases`, with the 7.0 `PHRASE`) and the submitters interested in the person's ancestors and descendants (`ANCI`, `DESI`: `AncestorInterestXRefs`, `DescendantInterestXRefs`)
- LDS ordinances (BAPL, CONL, ENDL, SLGC, and the 7.0 INIL as `LDSInitiatory`, which the encoder drops for 5.x output), with the 7.0 `DATE.TIME` (`DateTime`), the status date (`STAT.DATE`, `StatusDate`/`StatusTime`), the place's substructures (`PLAC` `MAP`/`LATI`/`LONG`, `FORM`, `EXID`, `NOTE` in `PlaceDetail`) and the source citations (`SOUR`, `SourceCitations`; on a family's SLGS too)
- Source citations
- Notes and multimedia references
- Change dates (CHAN)

### Families (FAM)

- Cross-reference ID (`@F1@`)
- Restriction notice (`Restriction`, RESN)
- Husband/Wife references
- Children references
- Family events (see Events section)
- Family attributes (`Family.Attributes`, the counterpart of
  `Individual.Attributes`) — see Attributes section
- Associations (`ASSO`, GEDCOM 7.0, `Family.Associations`), with the same
  `Association` shape as an individual's; written for 7.0 output only
- LDS ordinances (SLGS)
- Source citations
- Notes

### Sources (SOUR)

- Cross-reference ID (`@S1@`)
- Title, author, publication info, and the filing abbreviation
  (`Abbreviation`, ABBR)
- Source text (`Text`) with its GEDCOM 7.0 `MIME`/`LANG` (`TextMIME`,
  `TextLanguage`)
- What the source records (`Data`, DATA): each recorded event set
  (`Events`, one per EVEN) with its period (DATE, plus 7.0 PHRASE) and
  jurisdiction (PLAC), the responsible agency (AGNC), and notes
- Every repository link (`RepositoryLinks`, one per `REPO`) — by XRef or inline
  by name — with its per-link notes (NOTE/SNOTE) and its call numbers
  (`CallNumbers`), each CALN keeping its own MEDI media type and 7.0 MEDI
  PHRASE
- Notes and multimedia

### Repositories (REPO)

- Cross-reference ID (`@R1@`)
- Name and address
- Contact details as ordered slices, every repeat kept (each is `{0:3}`):
  `Phone` (PHON), `Email` (EMAIL), `Fax` (FAX) and `Website` (WWW)
- Notes
- `ChangeDate` (CHAN), `CreationDate` (CREA, 7.0), `RefNumbers` (REFN) and
  `UIDs` (UID)

### Submitters (SUBM)

- Cross-reference ID (`@U1@`)
- Name, address, contact details (`Phone`, `Email`, `Fax`, `Website`), language
- Media links (`OBJE`, `Media`), listed by `Record.MediaLinks` and added with
  `AddMediaLink`
- `ChangeDate` (CHAN), `CreationDate` (CREA, 7.0), `RefNumbers` (REFN, 7.0)
  and `UIDs` (UID)

### Submissions (SUBN, GEDCOM 5.5/5.5.1)

- Cross-reference ID, `SubmitterXRef` (SUBM)
- `FamilyFileName` (FAMF), `TempleCode` (TEMP), `AncestorGenerations` (ANCE),
  `DescendantGenerations` (DESC), `OrdinanceProcessFlag` (ORDI) and
  `AutomatedRecordID` (RIN), each stored as written
- Notes and `ChangeDate` (CHAN)

### Notes (NOTE)

- Cross-reference ID (`@N1@`)
- Text content with continuation
- `SourceCitations` (SOUR), `ChangeDate` (CHAN), `RefNumbers` (REFN) and
  `UIDs` (the vendor `_UID`; 5.5.1 defines no UID)
- Split note fields on note-bearing records (Individual, Family, Source,
  Repository, Submitter, Submission, MediaObject) and on the note-bearing substructures
  (PersonalName, Event, Attribute, SourceCitation, LDSOrdinance, ChangeDate, Association,
  SourceRepositoryLink, MediaLink, FamilyLink, PlaceDetail): `NoteXRefs` holds
  XRef pointers to shared NOTE/SNOTE records, `InlineNotes` holds note text
  written directly on the structure, with `CONT`/`CONC` folded. A 7.0
  `SNOTE @VOID@` is a void pointer in `NoteXRefs` (`SharedNoteXRefs` on a
  MediaObject), written back as `SNOTE @VOID@`; in 5.5/5.5.1, where `@VOID@`
  is an ordinary identifier, `NOTE @VOID@` is likewise a pointer.
- GEDCOM 7.0 `MIME`, `LANG` and `TRAN`, and the `SOUR` citations 5.5 and 7.0
  allow, beneath the inline notes of every structure whose grammar gives
  them (records, events, attributes, names, family links, associations, LDS
  ordinances, places, citations, `CHAN`, a source's `DATA` and `REPO` links,
  and media links): `InlineNoteDetails[i]` (`InlineNoteDetail`) describes
  `InlineNotes[i]`;
  5.5.1 output drops the citations. The 5.5 citations beneath a `NOTE`
  pointer stay in `Record.Tags` by decision (see the 5.5 coverage report)
- `AllNotes(doc)` helper returns inline note text plus the resolved text of
  any shared notes referenced by XRef; also available on `Event` and
  `Attribute`

### Multimedia (OBJE)

- Cross-reference ID (`@M1@`)
- File references and formats
- Titles
- The GEDCOM 5.5 record layout (`FORM` and `TITL` at level 1, beside `FILE`
  rather than under it): `MediaObject.Form` and `MediaObject.Title`, written
  back at level 1. The 5.5.1 and 7.0 layout stays on each `MediaFile`
- The GEDCOM 5.5 embedded `BLOB`: `MediaObject.Blob`, its `CONT` lines joined
  by `"\n"` and held as written (not decoded), with its extension subtags in
  `BlobTags`; written back for 5.5 output only
- Inline media links (5.5/5.5.1 `OBJE` with no pointer): `MediaLink.Files` holds
  each `FILE` with its `FORM` and `MEDI`, in the 5.5.1 layout (`FORM` under
  `FILE`) and the 5.5 one (`FORM` beside it). Encoding from the typed model
  writes the output version's layout, and for 7.0, which has no inline link,
  an `OBJE` record the link points to

### Multi-line Text

Every typed field whose payload is free text holds it with its `CONT` lines
joined by `\n` and, in 5.5/5.5.1, its `CONC` lines concatenated: notes,
source and citation text, event and attribute values, `CAUS`, `AGNC`, `RELI`,
event `TYPE`, every `PHRASE`, `TITL`, `ABBR`, `CALN`, `REFN` and its `TYPE`,
`UID`, `EXID`, the contact tags, the address lines, place names and `FORM`,
name pieces and variations, `TEMP`, the `SUBM`/`REPO` `NAME`, the `SUBN`
fields, and the header's `SOUR`, `VERS`, `NAME`, `CORP`, `DATA`, `DEST`,
`COPR` and `PLAC.FORM`. The encoder writes a line break in any of them as
`CONT`. Payloads that are not free text (dates, ages, times, enumerations,
languages, media types, pointers) are read from their own line.

## Events

### Individual Events

| Tag | Event | Subordinates |
|-----|-------|--------------|
| BIRT | Birth | DATE, PLAC, TYPE, CAUS, AGE, AGNC, ADDR, SOUR, NOTE, FAMC |
| DEAT | Death | DATE, PLAC, TYPE, CAUS, AGE, AGNC, ADDR, SOUR, NOTE |
| BURI | Burial | DATE, PLAC, TYPE, CAUS, AGE, AGNC, ADDR, SOUR, NOTE |
| CREM | Cremation | DATE, PLAC, TYPE, CAUS, AGE, AGNC, ADDR, SOUR, NOTE |
| ADOP | Adoption | DATE, PLAC, FAMC with ADOP type (`Event.FamilyXRef`, `AdoptedBy`) |
| BAPM | Baptism | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| CHR | Christening | DATE, PLAC, TYPE, CAUS, AGE, AGNC, FAMC |
| CHRA | Adult Christening | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| BARM | Bar Mitzvah | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| BASM | Bas Mitzvah | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| BLES | Blessing | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| CONF | Confirmation | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| FCOM | First Communion | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| ORDN | Ordination | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| GRAD | Graduation | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| RETI | Retirement | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| NATU | Naturalization | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| EMIG | Emigration | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| IMMI | Immigration | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| CENS | Census | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| PROB | Probate | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| WILL | Will | DATE, PLAC, TYPE, CAUS, AGE, AGNC |
| EVEN | Generic Event (`gedcom.EventGeneric`) | DATE, PLAC, TYPE, CAUS, AGE, AGNC |

`EVEN` is the only event tag whose own payload the specification makes data
rather than a `[Y|<NULL>]` flag, but exporters write text on named events too
(FTM and Ancestry put census-row detail on `RESI`). Any event's payload other
than the bare `Y` flag is decoded into `Event.Description`, with its
`CONT`/`CONC` lines folded in, and written back out on the event line with
continuation lines for the output version. An attribute's `CONT`/`CONC` lines
fold into `Attribute.Value` the same way. The `Y` flag on a named event
(`1 DEAT Y`: the event happened, details unknown) sets `Event.Occurred`, which
the encoder writes back as `Y` in every version when `Description` is empty.

A family event written on an individual (`1 MARR` on an `INDI`, as Ancestry
exports it; any of the family event tags below) is reported as `MISPLACED_TAG`
and also decoded into `Individual.Events`, so its date and place survive when
the record is written from the typed model; the encoder writes it back on the
individual. A `HUSB`/`WIFE` spouse age beneath it is not typed, as on any
individual event.

### Family Events

| Tag | Event | Subordinates |
|-----|-------|--------------|
| MARR | Marriage | DATE, PLAC, TYPE, HUSB.AGE, WIFE.AGE |
| MARB | Marriage Bann | DATE, PLAC |
| MARC | Marriage Contract | DATE, PLAC |
| MARL | Marriage License | DATE, PLAC |
| MARS | Marriage Settlement | DATE, PLAC |
| ENGA | Engagement | DATE, PLAC |
| DIV | Divorce | DATE, PLAC |
| DIVF | Divorce Filed | DATE, PLAC |
| ANUL | Annulment | DATE, PLAC |
| CENS | Family Census | DATE, PLAC, plus the full EVENT_DETAIL below |
| RESI | Family Residence | DATE, PLAC, ADDR, plus the full EVENT_DETAIL below |
| EVEN | Generic Event | DATE, PLAC, TYPE |

### Event Detail

Beyond the subordinates named per tag above, every event — individual or
family — decodes the shared `EVENT_DETAIL` structure into typed fields:

| Tag | Field |
|-----|-------|
| DATE | `Event.Date`, `Event.ParsedDate`, with its 7.0 `TIME` in `Event.DateTime` |
| PLAC | `Event.PlaceDetail` (FORM, MAP/LATI/LONG, EXID, LANG, TRAN, FONE, ROMN), read via `Event.PlaceName()`, written via `Event.SetPlaceName()` |
| TYPE | `Event.EventTypeDetail` |
| CAUS | `Event.Cause` |
| AGE | `Event.Age`, `Event.AgePhrase` |
| AGNC | `Event.Agency` |
| RELI | `Event.ReligiousAffiliation` |
| ADDR | `Event.Address` |
| PHON, EMAIL, FAX, WWW | `Event.Phone`, `Email`, `Fax`, `Website` |
| RESN | `Event.Restriction` |
| UID | `Event.UIDs` (repeatable, in file order) |
| SDATE | `Event.SortDate`, with its `TIME` in `Event.SortDateTime` |
| ASSO | `Event.Associations` |
| NOTE, SNOTE | `Event.NoteXRefs`, `Event.InlineNotes`, `Event.AllNotes(doc)` |
| SOUR | `Event.SourceCitations` |
| OBJE | `Event.Media` |

`gedcom.Attribute` names the same fields, so an attribute reads the same way as
an event.

`HUSB` and `WIFE` (spouse ages, `FAMILY_EVENT_DETAIL`) under a family's events
and attributes decode their `AGE` into `HusbandAge`/`WifeAge` (with
`HusbandAgePhrase`/`WifeAgePhrase`) on `Event` and `Attribute`, and are written
back directly beneath the event or attribute line. Under an individual's events
or attributes, where the grammar has no such position, they are reported as
`UNKNOWN_TAG`, left untyped, and never written from the entity.

## Attributes

| Tag | Attribute | Constant | Notes |
|-----|-----------|----------|-------|
| OCCU | Occupation | `AttributeOccupation` | With DATE for periods |
| RESI | Residence | `EventResidence` | Modeled as an Event (lands in `Events`, not `Attributes`); with ADDR structure |
| EDUC | Education | `AttributeEducation` | |
| RELI | Religion | `AttributeReligion` | |
| TITL | Title | `AttributeTitle` | Nobility, professional |
| NATI | Nationality | `AttributeNationality` | |
| CAST | Caste | `AttributeCaste` | |
| DSCR | Physical Description | `AttributePhysicalDescription` | |
| IDNO | ID Number | `AttributeIDNumber` | |
| SSN | Social Security Number | `AttributeSSN` | |
| NCHI | Number of Children | `AttributeNumberOfChildren` | |
| NMR | Number of Marriages | `AttributeNumberOfMarriages` | |
| PROP | Property | `AttributeProperty` | |
| FACT | Generic Fact | `AttributeFact` | INDI and FAM; its meaning is the TYPE (5.5.1+) |

Each attribute's subordinate `TYPE` lands in `Attribute.TypeDetail`, alongside
the full `EVENT_DETAIL` set listed under Events — `gedcom.Attribute` carries the
same fields as `gedcom.Event`.

At the `FAM` level, `NCHI` and `FACT` decode into `Family.Attributes` and
`CENS` and `RESI` into `Family.Events`, each with its `EVENT_DETAIL`.
`Family.Attributes` is the single store for `NCHI`; read it through
`Family.NumberOfChildren()` and write it through `SetNumberOfChildren`.

### File Order of Events and Attributes

`Events` and `Attributes` are each in file order, but two slices cannot say
which of an event and an attribute came first. A decoded `Event` and
`Attribute` carry `LineNumber`, the source line of their own tag, so sorting a
record's events and attributes together by it gives their file order (an
`OCCU` with its `PLAC` before the `BIRT` that follows it). It is 0 on an event
or attribute built in code or decoded by `decoder.DecodeRecords`, is not
updated by edits, and is never read by the encoder, so output is unchanged.

## Source Citations

- Embedded citations (within records)
- Referenced citations (via @SOUR@ xref)
- PAGE - Specific location in source
- QUAY - Quality/certainty assessment (0-3)
- DATA - Citation data with DATE (and its GEDCOM 7.0 `TIME` and `PHRASE` as
  `SourceCitationData.Time` and `DatePhrase`) and every repeated TEXT
  (`SourceCitationData.Text []*SourceText`, in document order), each with
  CONT/CONC folded into `Value` and GEDCOM 7.0 `MIME`/`LANG` typed
- TEXT of a GEDCOM 5.5/5.5.1 inline citation (outside `DATA`): every repeated
  TEXT in `SourceCitation.Text []string`, in document order, with CONT/CONC
  folded in, beside the description in `InlineText`; written back for 5.x
  output only, since 7.0 quotes a source only under `DATA`
- EVEN - The event type the source records and the subject's ROLE in it
  (`SourceCitationEvent`), with GEDCOM 7.0 PHRASEs on both
- OBJE - Multimedia links on the citation (`Media`)
- Notes on citations

## Place Structure

- Place name with hierarchy (comma-separated)
- MAP coordinates (LATI, LONG)
- EXID external identifiers (GEDCOM 7.0, `PlaceDetail.ExternalIDs`)
- Language of the name and its translations (GEDCOM 7.0 `LANG` and `TRAN`
  with its `LANG`, `PlaceDetail.Language` and `PlaceDetail.Translations`),
  written for 7.0 output only
- Phonetic and romanized variations (GEDCOM 5.5.1 `FONE` and `ROMN` with
  their `TYPE`, `PlaceDetail.Phonetic` and `PlaceDetail.Romanized`), written
  for 5.5.1 output only; a conversion to 7.0 maps each whose `TYPE` names a
  language to a `TRAN` and removes the rest, a conversion to 5.5 removes them
- Place notes

### Place Name Accessors

`Event.PlaceDetail` and `Attribute.PlaceDetail` are pointers, so reading a name
off them needs a nil check and writing one needs an allocation. These accessors
do both for you:

| Accessor | Behaviour |
|----------|-----------|
| `Event.PlaceName()` | Place name, or `""` when no place is recorded |
| `Attribute.PlaceName()` | Place name, or `""` when no place is recorded |
| `Event.SetPlaceName(name)` | Sets the name, allocating `PlaceDetail` if absent |
| `Attribute.SetPlaceName(name)` | Sets the name, allocating `PlaceDetail` if absent |

```go
// Nil-safe on the receiver and on PlaceDetail.
fmt.Printf("Born at %s\n", person.BirthEvent().PlaceName())

// Allocates PlaceDetail on a freshly built event; preserves Form and
// Coordinates on one that already has them.
ev := &gedcom.Event{Type: gedcom.EventBirth}
ev.SetPlaceName("Boston, MA")
```

On events and attributes, `PlaceDetail` is the sole place carrier: both readers
return `PlaceDetail.Name`, and the encoder writes a `PLAC` line whenever
`PlaceDetail` is non-nil -- an empty `Name` still writes a valueless `PLAC`,
which is what a bare `2 PLAC` line decodes to. The corollary is the reason
`SetPlaceName` exists: a nil `PlaceDetail` means *no place*, so a writer that
leaves it nil emits no `PLAC` line at all, in memory-visible silence. Setting an
empty name on an event that has no carrier is therefore a no-op; to clear a place
that is already recorded, assign `PlaceDetail = nil`.

An LDS ordinance carries its place differently. `LDSOrdinance.Place` is
authoritative for the `PLAC` line: the encoder writes it only when `Place` is
non-empty, with `Place` as its value, so clearing `Place` clears the line.
`LDSOrdinance.PlaceDetail` holds the 7.0 substructures beneath it (`FORM`,
`MAP` with `LATI`/`LONG`, `EXID`, `NOTE`); the decoder fills both from the same
line, and the encoder writes the substructures beneath the `PLAC` and ignores
`PlaceDetail.Name`.

### Place Parts and FORM Labels

`PlaceDetail.Parts(defaultForm)` splits a place name on commas and pairs each
part, in file order, with the label the file states for that position.
`Document.PlaceParts(place)` does the same with `Header.PlaceForm`
(`HEAD.PLAC.FORM`) as the default form. Both are nil-safe.

- The place's own `FORM` is used when it has one, otherwise the default form,
  otherwise the parts come back unlabeled; `PlaceParts.Source` says which
  (`PlaceFormOwn`, `PlaceFormHeader`, `PlaceFormNone`)
- Parts and labels are trimmed; empty parts are kept so positions stay aligned
  (`, , Utah, USA` is four parts)
- Labels are never inferred from position: when the form's label count differs
  from the part count, `Mismatch` is true, no part carries a label, and
  `Labels` still holds what the file said
- A comma inside a part cannot be told from a separator, since GEDCOM defines
  no escape for it

```go
for _, part := range doc.PlaceParts(event.PlaceDetail).Parts {
    fmt.Printf("%s: %s\n", part.Label, part.Name)
}
```

### Coordinate Conversion

Convert GEDCOM-format coordinates (direction-prefixed, e.g. `N42.3601`) to signed decimal degrees. A coordinate is a direction letter (`N`/`S` for latitude, `E`/`W` for longitude, case-insensitive) followed by an unsigned decimal number — digits with at most one decimal point, so `N.5` and `N5.` both parse. Surrounding whitespace is ignored.

```go
// place.Coordinates is *Coordinates and is nil when the place has no MAP tag.
// AsDecimal is nil-safe (a nil receiver yields 0, 0, nil), but guarding makes
// the intent explicit:
if !place.Coordinates.IsEmpty() {
    // Whole pair, with axis + range validation
    // (lat must use N/S ∈ [-90,90]; long must use E/W ∈ [-180,180]).
    lat, long, err := place.Coordinates.AsDecimal()
}

// Single component, axis known: direction + range enforced.
lat, err := gedcom.ParseLatitude("N42.3601")    // 42.3601
_, err = gedcom.ParseLatitude("E42.3601")       // error: latitude must use N/S
long, err := gedcom.ParseLongitude("W71.0589")  // -71.0589

// Single component, axis unknown: pure format conversion, no range/axis check.
lat, err = gedcom.ParseCoordinate("N42.3601")   // 42.3601
_, err = gedcom.ParseCoordinate("N-42.3601")    // error: value must be unsigned
```

Every coordinate error wraps `gedcom.ErrEmptyCoordinate` (an empty or blank component) or `gedcom.ErrInvalidCoordinate` (anything else), so callers branch with `errors.Is` rather than on the message.

`AsDecimal` returns `(0, 0, nil)` when the pair is empty (nil receiver or both components blank) and an error when only one is present. Valid coordinates at the origin (`N0`/`E0`) also return `(0, 0, nil)` — use `IsEmpty` to distinguish the absent case.

The sign is carried by the direction letter, so an explicitly signed value such as `N-42.3601` is rejected rather than silently inverted. Only plain decimals parse: numeric spellings that `strconv.ParseFloat` would otherwise accept — `NaN`, infinities (`inf`, `infinity`), hexadecimal float literals (`0x1p3`), exponent notation (`1e2`) and Go underscore separators (`1_000`) — are all errors. A `nil` error from `AsDecimal` therefore guarantees both values are finite and within `[-90, 90]` and `[-180, 180]`.

`ParseCoordinate` accepts any direction letter by design: a lone component carries no information about which axis it belongs to, so it cannot tell a latitude from a longitude. When the axis is known, prefer `ParseLatitude` or `ParseLongitude` — they add exactly the direction and range check that `AsDecimal` applies to a complete pair.

Decoding reports bad coordinates rather than deferring them. Wherever the decoder builds a typed `PlaceDetail` — event and attribute `PLAC` structures — a `MAP` whose `LATI` or `LONG` fails any of the three checks produces an `INVALID_VALUE` warning naming the offending line:

| Check | Example that warns |
|-------|--------------------|
| Value syntax | `4 LATI Nnan`, `4 LONG E0x1p3` |
| Axis direction | `4 LATI E42.3601` (E/W on a latitude) |
| Range | `4 LATI N95` (beyond `[-90, 90]`) |

The raw text is preserved on the record regardless (ADR 0003), so the warning is the signal, not a dropped value. Decoding never fails on one — these are warnings, and `HasErrors` counts only errors.

Before v3.0.0 `LATI` and `LONG` received no decode-time validation at all, so a document with out-of-range or axis-swapped coordinates produces warnings it did not produce before. Callers asserting on exact diagnostic counts should expect this.

A `MAP` under an LDS ordinance `PLAC` is typed in `LDSOrdinance.PlaceDetail` and checked the same way.

## Address Structure

- ADDR payload - The address text on the ADDR line, with its CONT/CONC lines (`Full`)
- ADR1, ADR2, ADR3 - Address lines (`Line1`-`Line3`)
- CITY - City
- STAE - State/Province
- POST - Postal code
- CTRY - Country
`gedcom.Address` holds the payload and these seven `{0:1}` subordinates, and is
comparable with `==`.

The payload and ADR1-ADR3 are independent fields: `Full` is filled only from
the ADDR line and its continuations, `Line1`-`Line3` only from ADR1-ADR3, and
the entity writer writes each tag from its own field. An exporter that writes
both (RootsMagic, GEDitCOM) round-trips both. GEDCOM 7.0 deprecates ADR1-ADR3,
so `Full` is the address text to read. `Address.Text()` returns `Full` when set,
otherwise the non-empty `Line1`-`Line3` joined by newlines, for callers that want
the address text whichever form the exporter wrote. ADR1-ADR3 and the other
lines fold their `CONT`/`CONC` lines like any free-text field (see
[Multi-line text](#multi-line-text)), so a line break in `Line1`-`Line3` is
written as `CONT`.

The contact tags PHON, EMAIL, FAX and WWW are siblings of ADDR in the
grammar, not part of it, and each is `{0:3}`. They are typed on the owning
structure as `[]string` fields named `Phone`, `Email`, `Fax` and `Website`:

- `Event` and `Attribute` — all four
- `Repository` — all four
- `Submitter` — all four (FAX and WWW are 5.5.1 and 7.0)

## Name Structure

- Full name with surname delimiters (`/surname/`)
- GIVN - Given name
- SURN - Surname
- NPFX - Name prefix (Dr., Rev.)
- NSFX - Name suffix (Jr., III)
- SPFX - Surname prefix (de, van, von)
- NICK - Nickname
- Repeated name pieces (GEDCOM 7.0 allows each to repeat): the first value
  in `Given`, `Surname`, `Prefix`, `Suffix`, `Nickname` or `SurnamePrefix`,
  the rest in file order in `AdditionalGiven`, `AdditionalSurnames`, and so on
- TYPE - Name type (birth, married, aka)
- SOUR - Source citations on the name (`PersonalName.SourceCitations`)
- NOTE, SNOTE - Notes on the name (`PersonalName.NoteXRefs`, `PersonalName.InlineNotes`)
- `gedcom.SplitPersonalName(full)` splits a NAME value into the given name,
  surname and suffix it states. The decoder fills `Given`, `Surname` and
  `Suffix` from it and then lets GIVN, SURN and NSFX override them, so
  calling it on `PersonalName.Full` tells what the value says apart from what
  the part lines say (a GIVN that disagrees with the value, say)
- `gedcom.SamePersonalName(a, b)` reports whether two NAME values are the
  same name: the same words in the same order, ignoring case, spacing,
  punctuation and the surname slashes ("John /Smith/ Jr." and
  "john  smith, jr")

### Transliterations (TRAN)

Support for alternative name representations in different scripts/languages (GEDCOM 7.0):

```go
// Access name transliterations
for _, name := range individual.Names {
    for _, tran := range name.Transliterations {
        fmt.Println(tran.Value)     // "Johann /Müller/"
        fmt.Println(tran.Language)  // "de"
        fmt.Println(tran.Given)     // "Johann"
        fmt.Println(tran.Surname)   // "Müller"
    }
}
```

| Field | Description |
|-------|-------------|
| Value | Full transliterated name |
| Language | BCP 47 language tag (e.g., "en-GB", "ja-Latn") |
| Given | Transliterated given name |
| Surname | Transliterated surname |
| Prefix | Transliterated name prefix |
| Suffix | Transliterated name suffix |
| Nickname | Transliterated nickname |
| SurnamePrefix | Transliterated surname prefix |

### Phonetic and Romanized Variations (FONE, ROMN)

GEDCOM 5.5.1's `FONE` and `ROMN` under `NAME` decode into
`PersonalName.Phonetic` and `PersonalName.Romanized` (`[]*gedcom.NameVariation`).
They are kept apart from `Transliterations` because they name their scheme with
a required `TYPE` (e.g. `kana`, `romaji`) rather than 7.0's `LANG`:

```go
for _, v := range name.Romanized {
    fmt.Println(v.Value)   // "Yamada /Taro/"
    fmt.Println(v.Type)    // "romaji"
    fmt.Println(v.Surname) // "Yamada"
}
```

`NameVariation` carries `Value`, `Type` and the six name pieces (`Given`,
`Surname`, `Prefix`, `Suffix`, `Nickname`, `SurnamePrefix`). `NOTE` and `SOUR`
beneath a variation are kept in `Record.Tags` only. The encoder writes the
typed variations only for 5.5.1 output. `converter.Convert` to 7.0 turns each
whose `TYPE` names a language into a `TRAN` with that `LANG` (`romaji` becomes
`ja-Latn`; see the [converter guide](docs/guides/converter.md#name-variations-fone-romn)),
and removes the rest with a data-loss report; to 5.5 it removes them all.

## Pedigree (PEDI) Support

- FAMC with pedigree linkage type
- Supported types: birth, adopted, foster, sealing

## LDS Ordinances

| Tag | Ordinance |
|-----|-----------|
| BAPL | Baptism (LDS) |
| CONL | Confirmation (LDS) |
| ENDL | Endowment |
| SLGC | Sealing to Parents |
| SLGS | Sealing to Spouse |

Each includes: DATE, PLAC, TEMP (temple), STAT (status)

## Associations (ASSO)

- Link individuals with roles
- Supported roles: GODP (godparent), WITN (witness), custom roles
- PHRASE - Human-readable description (GEDCOM 7.0); `RolePhrase` holds the
  PHRASE under ROLE
- Source citations on associations (GEDCOM 7.0)
- Notes on associations

```go
// Access GEDCOM 7.0 association features
for _, assoc := range individual.Associations {
    fmt.Println(assoc.Role)    // "GODP"
    fmt.Println(assoc.Phrase)  // "Godparent at baptism"
    for _, cite := range assoc.SourceCitations {
        fmt.Println(cite.SourceXRef)  // "@S1@"
    }
}
```

## Date Parsing

Structured date parsing for GEDCOM date strings with full support for:

### Date Formats

| Format | Example | Notes |
|--------|---------|-------|
| Exact | `25 DEC 2020` | Full day, month, year |
| Month-Year | `JAN 1900` | Partial date |
| Year only | `1850` | Partial date |
| About | `ABT 1850` | Approximate |
| Calculated | `CAL 1875` | Mathematically derived |
| Estimated | `EST 1820` | Algorithm-based estimate |
| Before | `BEF 1900` | Upper bound |
| After | `AFT 1850` | Lower bound |
| Range | `BET 1850 AND 1860` | Between two dates |
| Period | `FROM 1880 TO 1920` | Duration/interval |
| Interpreted | `INT 1850 (about eighteen fifty)` | User-clarified ambiguous date |

### Edge Cases

| Format | Example | Notes |
|--------|---------|-------|
| B.C. dates | `44 BC`, `753 B.C.E.` | IsBC flag set |
| Dual dating | `21 FEB 1750/51` | Both years accessible |
| Date phrases | `(unknown)` | GEDCOM 5.5 format |
| PHRASE subordinate | `3 PHRASE Afternoon` | GEDCOM 7.0 human-readable description; an empty or unparseable `DATE` with a `PHRASE` gives a phrase-only date (`IsPhrase`, `Original` the raw value) |

### Validation

```go
// Validate complete dates using stdlib
err := date.Validate()
// Returns nil for valid dates
// Returns clear error for invalid: "invalid date: February has 28 days in 2023, got day 30"
```

- Uses `time.Date()` normalization (no reimplemented calendar math)
- Skips validation for partial dates (lossless representation)
- Julian, Hebrew and French Republican dates are checked against their own calendar (`@#DJULIAN@ 30 FEB 1700`, `@#DHEBREW@ 1 ADS 5785` or month-only `@#DHEBREW@ ADS 5785` in a common year, `@#DFRENCH R@ 6 COMP 5` are invalid), with the bound `Bounds` uses; `ToGregorian` returns an error for them instead of rolling them over
- Detects invalid day/month combinations (Feb 30, Jun 31)
- Handles leap years correctly (Feb 29 2000 valid, 1900 invalid)
- Checks both endpoints of ranges and periods (`BET 1900 AND 31 FEB 1901` is invalid)
- Rejects a range or period that ends before it starts (`BET 1860 AND 1850`, `FROM 1860 TO 1850`); endpoints of differing precision that overlap (`BET JAN 1850 AND 1850`) are valid
- Rejects a year more than 1,000,000 either side of the epoch, so arithmetic on a hand-built `Date` cannot overflow
- BCE dates use the proleptic Gregorian calendar with astronomical years (1 BCE = year 0, so Feb 29 1 BCE is valid and Feb 29 4 BCE is not)

`ParseDate` itself rejects a day or year written as `0` (`0 JAN 1850`, `1 JAN 0`, `0 BC`) — no calendar has one, and `0` is the "absent" value — and a signed day or year (`-1850`, `+1850`, `-5 JAN 1850`); write a B.C. year with a `BC` suffix. The decoder reports such a value as `INVALID_VALUE` and keeps it in the raw tags; the validator reports it as `INVALID_DATE`, as not a GEDCOM date.

`ParseDate` reads month codes, keywords and calendar names in any case, and a day or year with leading zeros, in every version. `Date.WrittenForm(v)` returns `Original` spelled as version `v` writes it: letters in capitals and, for `Version70` only, a day or year without its leading zeros (`07 Jun 1882` is `7 JUN 1882`); a dual-year suffix (`1699/00`), phrase text, whitespace and the calendar form are kept, and a value `ParseDate` rejects comes back unchanged.

`ParseDateLenient` is `ParseDate` plus a fixed list of English spellings, for exporters that pass a date through as typed (Ancestry, MacFamilyTree). It returns the date and the GEDCOM form the value was read as (`""` for a date `ParseDate` accepts); `Date.Original` stays the value as given. Matched case-insensitively:

| Spelling | Example | Read as |
|----------|---------|---------|
| Full English month name | `June 1880`, `12 December 1846` | `JUN 1880`, `12 DEC 1846` |
| Month code with a trailing period | `3 Jan. 1900` | `3 JAN 1900` |
| Leading `about`, `before`, `after` | `about 1873` | `ABT 1873` |
| Leading `between` … `and` … | `between 1880 and 1885` | `BET 1880 AND 1885` |
| `ABT`, `BEF`, `AFT`, `EST`, `CAL`, `BET` with a trailing period | `Abt. 1790` | `ABT 1790` |

Nothing else is read: `1935-1993`, `December 12, 1846`, `circa 1850` and `summer` still fail with `ParseDate`'s error, as does a value with a parenthesis or one naming the Hebrew or French Republican calendar. The decoder parses event, attribute and LDS ordinance dates this way and reports each recovered value as a `NONSTANDARD_DATE` warning; the raw value is written back byte for byte. `ParseDate`, which the validator and converter use to decide whether a value is a GEDCOM date, does not accept these spellings.

Every `ParseDate` error wraps `gedcom.ErrEmptyDate` (empty or blank input) or `gedcom.ErrInvalidDate` (anything else), so `errors.Is` tells an absent date from a malformed one; the message still says what is wrong.

Three functions check a pair of dates against each other, returning nil when a date is nil or there is too little to decide:

| Function | Returns an error when |
|----------|-----------------------|
| `gedcom.ValidateBirthBeforeDeath(birth, death)` | The death date is before the birth date, by `IsBefore`'s order (a partial date read as its first day, modifiers ignored) |
| `gedcom.ValidateParentChildDates(parentBirth, childBirth, minParentAge)` | The parent was younger than `minParentAge` at the child's birth, or the child's birth is provably before the parent's |
| `gedcom.ValidateMarriageDates(marriage, spouseBirth1, spouseBirth2, minMarriageAge)` | Either spouse was younger than `minMarriageAge` at the marriage, or the marriage is provably before that spouse's birth; only the first failure is returned |

The last two compute ages with `AgeAt`, so a parent or spouse is too young only when even the oldest age the dates allow is below the minimum. Their errors wrap `gedcom.ErrBelowMinimumAge` or `gedcom.ErrEventBeforeBirth` for `errors.Is`.

### Calendar Systems

Full parsing support for historical calendars used in genealogical records:

| Calendar | 5.5.x Escape | 7.0 Keyword | Month Codes |
|----------|--------------|-------------|-------------|
| Gregorian | `@#DGREGORIAN@` (default) | `GREGORIAN` (default) | JAN, FEB, MAR, APR, MAY, JUN, JUL, AUG, SEP, OCT, NOV, DEC |
| Julian | `@#DJULIAN@` | `JULIAN` | JAN, FEB, MAR, APR, MAY, JUN, JUL, AUG, SEP, OCT, NOV, DEC |
| Hebrew | `@#DHEBREW@` | `HEBREW` | TSH, CSH, KSL, TVT, SHV, ADR, ADS, NSN, IYR, SVN, TMZ, AAV, ELL |
| French Republican | `@#DFRENCH R@` | `FRENCH_R` | VEND, BRUM, FRIM, NIVO, PLUV, VENT, GERM, FLOR, PRAI, MESS, THER, FRUC, COMP |

`ParseDate` accepts either form regardless of file version, anywhere an escape is accepted. The 7.0 keywords are case-sensitive, as the 7.0 grammar specifies. Extension calendars (`_XXX`) are not recognized: such a date fails to parse, keeps its raw value, and is reported as `INVALID_VALUE`. The converter rewrites the four standard calendars between the two forms when converting to or from 7.0 (see [Version Conversion](#version-conversion)).

```go
// Parse a Hebrew calendar date
date, _ := gedcom.ParseDate("@#DHEBREW@ 15 NSN 5785")
date.Calendar  // CalendarHebrew
date.Month     // 8 (Nisan)
date.Year      // 5785

// Parse a French Republican date
date, _ := gedcom.ParseDate("@#DFRENCH R@ 1 VEND 1")
date.Calendar  // CalendarFrenchRepublican
date.Month     // 1 (Vendémiaire)
date.Year      // 1 (Year I of the Republic)

// GEDCOM 7 writes the calendar as a bare keyword
date, _ := gedcom.ParseDate("JULIAN 1 JAN 1750")
date.Calendar  // CalendarJulian

// The escape is part of <date>, so it follows the modifier keyword
date, _ := gedcom.ParseDate("ABT @#DJULIAN@ MAR 1066")
date.Calendar  // CalendarJulian
date.Modifier  // ModifierAbout

// Each <date> in a range or period carries its own escape
date, _ := gedcom.ParseDate("BET 1700 AND @#DJULIAN@ 1750")
date.Calendar          // CalendarGregorian (no escape of its own)
date.EndDate.Calendar  // CalendarJulian
```

### Features

- Case-insensitive month parsing (`Jan`, `JAN`, `jan`) for all calendars
- Whitespace tolerance (leading, trailing, multiple spaces)
- Original string preserved for round-trip fidelity
- B.C. date comparison (100 BC > 200 BC chronologically)
- Calendar escapes compose with every modifier (`ABT`, `CAL`, `EST`, `BEF`,
  `AFT`, `BET`/`AND`, `FROM`/`TO`, `INT`), per date; a date with no escape
  is Gregorian, so the end of `BET JULIAN 1700 AND 1750` is Gregorian, unless
  the escape is written ahead of the modifier, when it applies to both dates
- GEDCOM 7.0 extension calendars, months and epochs (`_MAYAN 5 _KIN 2000`,
  `FRENCH_R 2 _JOUR 8`) kept as written in `CalendarTag`, `MonthTag` and
  `EpochTag`, with `Calendar` `CalendarExtension` for an extension calendar; no
  `SCHMA` is consulted, and `Date.HasExtension` reports a date the library
  cannot place in time (`Bounds` not ok, `ToGregorian` an error, `Compare`
  sorting it last)

### API

```go
// Parse a GEDCOM date string
date, err := gedcom.ParseDate("25 DEC 2020")

// Access parsed components
date.Day      // 25
date.Month    // 12
date.Year     // 2020
date.Modifier // ModifierNone

// Edge case fields
date.IsBC           // true for B.C. dates
date.DualYear       // second year from "1750/51" format
date.Phrase         // text from "(unknown)" format
date.IsPhrase       // true for date phrases
date.EndDate        // *Date: end of a range (BET...AND) or period (FROM...TO)
date.IsInterpreted  // true for INT dates
date.InterpretedFrom // original phrase captured from an INT date

// Validate complete dates
err := date.Validate()  // nil if valid

// Compare dates for sorting (dual dates read in New Style: 11 FEB 1731/32 == 11 FEB 1732)
result := date1.Compare(date2)  // -1, 0, or 1
isAfter := date1.IsAfter(date2)
isBefore := date1.IsBefore(date2)
isEqual := date1.IsEqual(date2)

// Earliest and latest day a date can denote, as Julian Day Numbers: a partial
// date spans its period, BEF/AFT/FROM/TO are open-ended (math.MinInt/MaxInt),
// BET/FROM...TO span both endpoints, and dual dates read in New Style
earliest, latest, ok := date.Bounds()
// a is provably before b when aLatest < bEarliest

// Calculate years between dates
years, exact, err := gedcom.YearsBetween(birthDate, deathDate)
// exact is true if both dates are complete (day/month/year); dual dates count in New Style;
// dates in different calendars are converted to Gregorian first (Hebrew 1 TSH 5660 to 1 JAN 1950 is 50);
// a year-only date converts from its first day, so Hebrew 5660 counts as Gregorian 1899

// Age in completed years as the range both dates allow (Bounds semantics):
// "1900" to "1950" is 49..50; exact when youngest == oldest; open-ended dates
// leave oldest at math.MaxInt; ok is false when the event is provably before birth
youngest, oldest, ok := gedcom.AgeAt(birthDate, deathDate)

// Convert to time.Time (complete, valid Gregorian dates only; 31 FEB errors; BCE uses astronomical years, 44 BCE -> -43)
t, err := date.ToTime()

// Get original string
s := date.String()  // "25 DEC 2020"
```

### Calendar Conversion

Convert dates from any calendar to Gregorian:

```go
hebrewDate, _ := gedcom.ParseDate("@#DHEBREW@ 15 NSN 5785")
gregorian, err := hebrewDate.ToGregorian()
// gregorian.Year, gregorian.Month, gregorian.Day in Gregorian calendar

// Ranges and periods convert as a unit, endpoint included
r, _ := gedcom.ParseDate("@#DJULIAN@ BET 1 JAN 1700 AND 1 JAN 1750")
g, err := r.ToGregorian()
// g.Modifier          // ModifierBetween (preserved)
// g.Day               // 11 (Julian 1 JAN 1700)
// g.EndDate.Day       // 12 (Julian 1 JAN 1750)
// g.EndDate.Calendar  // CalendarGregorian
```

Supports conversion from Julian, Hebrew, and French Republican calendars to
Gregorian. Only the calendar-dependent fields change: the modifier, phrase and
interpreted-date fields carry over unchanged. A dual date converts from its New
Style year and loses its dual year (`@#DJULIAN@ 11 FEB 1731/32` becomes
`22 FEB 1732`), so it orders as before and passes `Validate`. When the New
Style year is unknown (`1731/32`, `MAR 1731/32`, an invalid suffix such as
`1750/53`, or a non-Julian dual date such as `@#DHEBREW@ 1 TSH 5660/61`) it
converts from `Year` and still loses its dual year,
so validate the source to catch an invalid one. An endpoint too
incomplete to convert (year 0) fails the whole conversion rather than dropping
silently.

The arithmetic underneath is exported as conversions to and from Julian Day
Numbers, one pair per calendar:

```go
jdn := gedcom.HebrewToJDN(5785, 8, 15)          // 15 Nisan 5785 = 2460779
year, month, day := gedcom.JDNToGregorian(jdn)  // 2025, 4, 13
```

| Calendar | To JDN | From JDN | Helpers |
|----------|--------|----------|---------|
| Gregorian | `GregorianToJDN` | `JDNToGregorian` | |
| Julian | `JulianToJDN` | `JDNToJulian` | |
| Hebrew | `HebrewToJDN` | `JDNToHebrew` | `IsHebrewLeapYear`, `HebrewDaysInMonth` |
| French Republican | `FrenchToJDN` | `JDNToFrench` | `IsFrenchLeapYear` |

Gregorian and Julian years are astronomical (0 is 1 BC);
`gedcom.AstronomicalYear(year, isBC)` converts a GEDCOM year (44 BC is -43).
Hebrew months use GEDCOM numbering (Tishrei is 1, Elul 13) and French month 13
is the complementary days.

## Metadata

- REFN - Reference numbers with their `TYPE` subordinate, as `[]gedcom.RefNumber` on
  `Individual`, `Family`, `Source`, `MediaObject`, `Repository`, `Submitter`, `Note`
  and `SharedNote` (`RefNumbers`); every occurrence is kept in file order
- UID - Unique identifiers, as `UIDs []string` on `Individual`, `Family`, `Source`,
  `MediaObject`, `Repository`, `Submitter`, `Note`, `SharedNote`, `Event` and `Attribute`;
  every occurrence is kept in file order
- CHAN - Change date with DATE and TIME, as `ChangeDate` on every record type
  except `Header`
- CREA - Creation date (GEDCOM 7.0), as `CreationDate` on every 7.0 record type

## Validation

### Structural Validation
- Valid line format (level, tag, value, xref)
- Proper hierarchy (levels increment by 1)
- Header and trailer present: one `0 HEAD` and one `0 TRLR`, with nothing after the `TRLR`. A `Document` keeps neither line, so `ValidateAll` cannot see them; a lenient decode reports `MISSING_HEAD`, `DUPLICATE_HEAD`, `MISSING_TRLR` and `CONTENT_AFTER_TRLR` (errors; see [Lenient Parsing & Diagnostics](#lenient-parsing--diagnostics)), and `StreamingValidator` reports the same codes for a streamed file: a second `HEAD` record and a record or line after `TRLR` from `ValidateRecord`, and from `Finalize` a missing `TRLR` when the stream had a `HEAD` or a missing `HEAD` when it had a `TRLR` (a stream with neither is taken to be records alone and draws neither)
- Valid cross-references: every pointer in a record's raw tags must name an existing record (`BROKEN_XREF`, with the pointing line; the typed `ORPHANED_*` codes cover FAMC/FAMS/SOUR/HUSB/WIFE/CHIL). `@VOID@` is exempt as the null pointer when `Header.Version` is 7.0, or when no version is declared and no record is named `@VOID@`; in a document declaring 5.5/5.5.1 a dangling `@VOID@` is reported
- XRefs defined by more than one record (`DUPLICATE_XREF`, error, on each record after the first, with its line); also reported by `StreamingValidator`. For a decoded file the decoder's `DUPLICATE_XREF` diagnostic reports the same line, the only finding `ValidateAll` shares with the decoder; `gedcomgo.WithoutDiagnosed(issues, result.Diagnostics)` drops the issue the diagnostic already covers and keeps it for a document built in code
- Data-quality heuristics, not spec rules (every GEDCOM version allows both records): individuals with no NAME (`MISSING_NAME`, warning) and families with no HUSB/WIFE/CHIL (`EMPTY_FAMILY`, warning), each with the record's line. `MISSING_REQUIRED_FIELD` is deprecated and no longer reported

### Version-Specific Validation
- Tag validity per GEDCOM version, required subordinate tags, cardinality, enumerations, payload datatypes and 7.0 deprecations: the opt-in grammar conformance check (see Grammar Conformance below)
- XRef length validation (20-char limit for GEDCOM 5.5/5.5.1, unlimited for 7.0; `XREF_TOO_LONG`, warning)
- Header SUBM cardinality (required for 5.5/5.5.1, optional for 7.0; `MISSING_SUBM`, warning). A header is held to its `Version`, except a decoded one that declares no version (`DeclaredVersion` empty): a file with no `HEAD`, no `GEDC.VERS` or an unknown version, whose `Version` is only the decoder's guess

### Error Reporting
- Line numbers (`Issue.LineNumber`) on a decoded file: checks that walk raw tags give the offending line; the date-logic codes give the line of the event they are about (see Date Logic Validation below); `MISSING_SUBM` gives the `0 HEAD` line (`Header.LineNumber`). A document built in code has no lines, so its issues report 0; duplicate detection and the typed header fields have no single line and report 0 too
- Error categorization (error, warning)
- Clear error messages with context

### Enhanced Data Validation

Comprehensive data quality validation beyond structural correctness:

**Date Logic Validation:**

| Check | Severity | Description |
|-------|----------|-------------|
| Death before birth (`DEATH_BEFORE_BIRTH`) | Error / Warning | Death date precedes birth date |
| Child before parent (`CHILD_BEFORE_PARENT`) | Error / Warning | Child born before a birth parent; a parent linked only by a non-birth `PEDI` (`ADOPTED`, `FOSTER`, `OTHER`, ...) is skipped |
| Marriage before birth (`MARRIAGE_BEFORE_BIRTH`) | Error / Warning | Marriage date before spouse's birth |
| Impossible age (`IMPOSSIBLE_AGE`) | Warning | Age exceeds configurable maximum (default: 120) |
| Unreasonable parent age (`UNREASONABLE_PARENT_AGE`) | Warning | Birth parent's age at child's birth outside normal range; a child linked only by a non-birth `PEDI` (`ADOPTED`, `FOSTER`, `OTHER`, ...) is skipped |
| Burial before death (`BURIAL_BEFORE_DEATH`) | Error / Warning | A `BURI` or `CREM` dated before the death |
| Christening before birth (`CHRISTENING_BEFORE_BIRTH`) | Error / Warning | A `CHR` or `BAPM` dated before the birth |
| Marriage after death (`MARRIAGE_AFTER_DEATH`) | Error / Warning | A marriage dated after a spouse's death |
| Birth after parent's death (`BIRTH_AFTER_PARENT_DEATH`) | Error / Warning | A child born after their birth mother's death, or more than 300 days (about ten months) after their birth father's; a parent of unknown sex gets the father's allowance, and a non-birth `PEDI` is skipped |
| Ancestry cycle (`ANCESTRY_CYCLE`) | Error | A person who is their own ancestor, such as one who is both `HUSB` and `CHIL` of a family; one issue per person on the cycle, naming a parent on it as `RelatedXRef` |

The first three ordering checks are an error when `gedcom.Date.Bounds` proves the order and a warning when the dates are too imprecise to prove it. The four event-order checks (`BURIAL_BEFORE_DEATH` to `BIRTH_AFTER_PARENT_DEATH`) report only an order `Bounds` proves, so a burial in `1850` against a death on `5 MAR 1850` is not reported. All seven are capped at a warning when either date is approximate (`ABT`, `CAL`, `EST`).

On a decoded file each issue carries the line of the event that is out of place (`Event.LineNumber`): the death for `DEATH_BEFORE_BIRTH` and `IMPOSSIBLE_AGE`, the child's birth for `CHILD_BEFORE_PARENT`, `UNREASONABLE_PARENT_AGE` and `BIRTH_AFTER_PARENT_DEATH`, the marriage, in the family record, for `MARRIAGE_BEFORE_BIRTH` and `MARRIAGE_AFTER_DEATH`, and the burial or christening for `BURIAL_BEFORE_DEATH` and `CHRISTENING_BEFORE_BIRTH`. An event built in code has no line, so its issue reports 0. `ANCESTRY_CYCLE` carries the individual's record line, and is reported by `Validate`, not `ValidateIndividual`, since it needs the whole document.

```go
v := validator.New()
issues := v.ValidateDateLogic(doc)
for _, issue := range issues {
    fmt.Printf("[%s] %s: %s\n", issue.Severity, issue.Code, issue.Message)
}
```

The three ordering checks are an Error only when `Date.Bounds` proves the order on every
reading of both dates. When the dates are too imprecise to prove it — death `1503` against
birth `2 FEB 1503`, or `AFT 1078` against `ABT 1090` — the same code is a Warning that
says "possibly before". An approximate date (`ABT`, `CAL`, `EST`) on either side caps
the check at Warning, even when the periods the dates name do not overlap: death
`ABT 1849` against birth `ABT 1850` is a Warning, while `1849` against `1850` is an
Error. An interpreted date (`INT`) names an exact date and can still prove the order.

**Date Validity:**

`ValidateAll` reports every date that does not exist on its calendar — `31 FEB 1900`,
`29 FEB 1900`, or the end of `BET 1900 AND 31 FEB 1901` — as `INVALID_DATE` (warning),
using `gedcom.Date.Validate`. Every `DATE` is checked: events, attributes, LDS
ordinances, citations, `CHAN` and `HEAD.DATE`. Each issue carries the DATE line and,
in `Details`, the tag holding the date (`tag`, e.g. `BIRT`), its path below the record
(`path`, e.g. `BIRT.SOUR.DATA.DATE`) and the raw `value`. Partial dates (`ABT 1900`,
`FEB 1900`) are not checked for their day. Julian, Hebrew and French Republican dates are
checked on their own calendar, so `@#DJULIAN@ 30 FEB 1700` and `@#DHEBREW@ 30 ADR 5785` are
reported; a dual-dated Julian date is checked in its New Style year. A dual-dated (Old Style)
Gregorian value such as `29 FEB 1723/24` is checked only against the longest its month can be,
so its leap day passes but `30 FEB 1723/24` is reported. A dual year that is not the
year following the first, such as `1750/53` or `1850/1860`, is reported too, even on a
partial date. A range or period that ends before it starts, such as
`BET 1860 AND 1850`, is reported too. A one- or two-digit dual year resolves forward, so
`1699/00` is 1699 and 1700. A non-empty value `gedcom.ParseDate` cannot read at all —
`FOO BAR`, `0 JAN 1850`, or an English `June 1880` the decoder read leniently — is reported
as `INVALID_DATE` too, with a message saying it is not a GEDCOM date; an empty `DATE`,
which 7.0 permits beside a `PHRASE`, is not. A record built in code, with no raw tags, is
checked through its typed events, attributes and LDS ordinances, reading a nil
`ParsedDate` from the `Date` string; those issues carry line 0 and a `path` of just
`<TYPE>.DATE`. A `DATE` in an extension record (`0 _EVDEF BIRT` / `1 DATE Y`) or below an
extension structure (`1 _MILT` / `2 DATE Y`), or a typed event (other than a 7.0 `NO` assertion) or attribute of an
underscore-prefixed type, is not checked by this or the written-form checks below: its
extension defines its payload. `ValidateAll`, `Validate`, `QualityReport` and the streaming validator's
`ValidateRecord` (on every record type) run this check; `ValidateDateLogic` does not.

In a GEDCOM 7.0 document, a date that parses and is not `INVALID_DATE` is also compared
with its written form, `gedcom.Date.WrittenForm(gedcom.Version70)`: `abt 1923` is
`DATE_CASE` and `07 JUN 1882` is `DATE_LEADING_ZERO`, each with the `written` form in
`Details`. The value judged is the one written: the raw `DATE` value, or a typed record's
`Date` string. 5.5, 5.5.1 and unknown-version documents are not checked; the streaming
validator checks them under `StreamingOptions.Version`. `QualityReport` applies no
strictness or `SkipRules`, so it reports both codes. With `CheckGrammar` on, an exact date
in `HEAD.DATE` or `CHAN.DATE` not in capitals is also an `INVALID_PAYLOAD` error. The
converter writes dates in this form when converting to 7.0, so a converted 5.5.1 file
carries no `DATE_CASE` or `DATE_LEADING_ZERO` for them.

A 7.0 date that parses and is not `INVALID_DATE` is also reported as `DATE_V5_FORM` when it
holds a 5.5/5.5.1 form 7.0 removed: a dual year (`21 FEB 1750/51`), a `B.C.`, `BC` or
`B.C.E.` epoch, an `@#D…@` calendar escape, a date phrase (`(unknown)`) or an `INT` date.
One issue per value names every form it holds, in the message and `Details["forms"]`, and,
where every form has a 7.0 equivalent, gives the 7.0 `DATE` value in `Details["v7"]`
(`44 BCE` for `44 BC`, `JULIAN 1 JAN 1700` for `@#DJULIAN@ 1 JAN 1700`, `""` for a date
phrase) and the `PHRASE` beside it in `Details["phrase"]` (`about then` for
`INT 1850 (about then)`). A dual year has no 7.0 form, so `v7` is absent, as it is on a
`DateExact` slot (`HEAD.DATE`, `HEAD.SOUR.DATA.DATE`, `CHAN.DATE`, `CREA.DATE`), where 7.0
takes only an exact Gregorian date. Version scope and
streaming are as for `DATE_CASE`. The converter rewrites escapes, epochs and the phrases it
can move, but leaves a dual year, so a 5.5.1 file with one converted to 7.0 carries a
`DATE_V5_FORM` warning in `ConversionReport.ValidationIssues`.

| Error Code | Severity | Description |
|------------|----------|-------------|
| INVALID_DATE | Warning | Date (or range/period end date) names a day its month does not have, or a dual year that is not the following year, or a range or period ends before it starts, or the value is not a GEDCOM date |
| DATE_CASE | Warning | GEDCOM 7.0 only: a month, keyword, calendar name or epoch is not in capitals |
| DATE_LEADING_ZERO | Info | GEDCOM 7.0 only: a day or year has a leading zero; hidden at the default `StrictnessNormal` (not by `QualityReport`) |
| DATE_V5_FORM | Warning | GEDCOM 7.0 only: a dual year, `B.C.`/`BC`/`B.C.E.` epoch, `@#D…@` calendar escape, date phrase or `INT` date, forms 7.0 removed |

**Orphaned Reference Detection:**

Typed detection for all GEDCOM reference types, each issue carrying the line of the pointing tag when the record was decoded:

| Error Code | Reference Type | Description |
|------------|----------------|-------------|
| ORPHANED_FAMC | FAMC | Individual references non-existent family (as child) |
| ORPHANED_FAMS | FAMS | Individual references non-existent family (as spouse) |
| ORPHANED_HUSB | HUSB | Family references non-existent husband |
| ORPHANED_WIFE | WIFE | Family references non-existent wife |
| ORPHANED_CHIL | CHIL | Family references non-existent child |
| ORPHANED_SOUR | SOUR | Citation references non-existent source |

**Unreferenced Records:**

The reverse of an orphaned reference is a record nothing leads to. `UNREFERENCED_RECORD` (Info, with the record's XRef and line, filed under `ReferenceIssues` by `QualityReport`) reports a `SOUR`, `REPO`, `OBJE` or shared note (`NOTE`, or `SNOTE` in 7.0) that no chain of pointers leads to from a root. The roots are `HEAD` and every record of another type: `INDI`, `FAM`, `SUBM`, `SUBN` and vendor records, so none of those is ever reported. One walk over the pointers marks what the roots reach, so a repository cited only by an unreferenced source is reported with it, as are records that point only at each other. It is a data-quality heuristic, since every GEDCOM version allows such a record, and Info because some files keep a source library on purpose. `@VOID@` is treated as the `ORPHANED_*` checks treat it. Pointers are read from the raw `Tags` and from the typed fields, so a record built or edited in code counts.

**Non-Reciprocated Family Links:**

GEDCOM records each family membership on both sides: a `FAMS` or `FAMC` on the
individual and a `HUSB`, `WIFE` or `CHIL` on the family. A pointer whose target
exists but does not point back is reported as a warning under the code of the
side that records it, so each one-way link is reported once. The issue carries the
individual as `RecordXRef`, the family as `RelatedXRef` and the line of the pointer
that is there. The rule is `Individual.IsSpouseIn` / `IsChildIn`, the one the
[relationship helpers](#relationship-traversal) follow. `ValidateAll`,
`FindOrphanedReferences` and `QualityReport` (under `ReferenceIssues`) report these;
the streaming validator does not, since it needs both records.

| Error Code | Severity | Description |
|------------|----------|-------------|
| UNRECIPROCATED_FAMS | Warning | Individual's `FAMS` names a family that does not name them as `HUSB` or `WIFE` |
| UNRECIPROCATED_FAMC | Warning | Individual's `FAMC` names a family that does not name them as `CHIL` |
| UNRECIPROCATED_HUSB | Warning | Family's `HUSB` names an individual with no `FAMS` to it |
| UNRECIPROCATED_WIFE | Warning | Family's `WIFE` names an individual with no `FAMS` to it |
| UNRECIPROCATED_CHIL | Warning | Family's `CHIL` names an individual with no `FAMC` to it |

```go
issues := v.FindOrphanedReferences(doc)
```

**Note Pointer Validation:**

`MediaObject.NoteXRefs` (NOTE pointers) and `.SharedNoteXRefs` (SNOTE pointers)
partition a record's note pointers and never overlap. A hand-built or migrated
media object can still list the same pointer in both, which duplicates the note
in `AllNotes` and on typed-path re-encode.

Only that overlap is reported, and only for media objects. A pointer repeated
*within* one slice is not a violation — the file named the note twice, and
reproducing it is lossless representation working as intended. No other entity
splits `NOTE` from `SNOTE`, so no other entity carries this invariant.

| Error Code | Severity | Description |
|------------|----------|-------------|
| OVERLAPPING_NOTE_POINTERS | Warning | Media object lists the same note pointer in both NoteXRefs and SharedNoteXRefs |

```go
issues := v.ValidateNotePointers(doc)
```

**Nil Element Detection:**

A document built in code can hold a nil where an element belongs: a nil record in
`Document.Records`, a nil element in any slice of a record, its entity or the header
(`Tags`, `Names`, `Events`, `SourceCitations`, at any depth), or a `Record.Entity`
holding a typed nil pointer. The encoder and every other check skip such a nil
silently, so `ValidateAll` reports each one. `Details["field"]` is the path to it —
`Records[7]`, `Tags[3]`, `Entity`, `Entity.Events[2].SourceCitations[1]`,
`Header.Tags[0]` — relative to the record named by `RecordXRef`, or prefixed with
`Records[N]` for a record with no XRef or one whose XRef another record shares. An unset optional field, a nil `Header` and a
record with no entity mean "absent" and are not reported. A decoded document never
holds a nil, so this rule only ever fires on hand-built input; skip it with
`ValidateOptions.SkipRules`.

| Error Code | Severity | Description |
|------------|----------|-------------|
| NIL_ELEMENT | Error | Nil record, nil slice element or typed-nil entity in a hand-built document |
| UNPAIRED_TEXT_TAGS | Error | A citation's `Data.TextTags` longer than its `Data.Text`, or its own `TextTags` longer than its `Text`, so the extra entries have no TEXT to be written under |
| UNPAIRED_TAGS | Error | Any other index-aligned holder of extension subtags (`RefNumberTags`, `ExternalIDTags`, `TranslationTags` and the like) longer than the slice it is aligned with, so the extra entries have no line to be written under |

**Typed Edits the Encoder Would Not Write:**

`Record.Tags` and `Header.Tags` are authoritative on encode, so a typed field
edited on a decoded document is absent from the output until
`encoder.SyncTags` carries it into the tags. `ValidateAll` reports the header
and each record whose typed fields would encode differently from its raw tags
— exactly those `SyncTags` would change — with `RecordXRef` and `LineNumber`
of the record, and `Details["record"]` holding the record type or `HEAD`. The
check reads the raw tags back through the decoder, about doubling
`ValidateAll`'s time, so it is opt-in: `ValidateOptions.CheckEntityTags` turns
it on for `ValidateAll` and `QualityReport` (which lists the findings under
`ConformanceIssues`), and `validator.WithEntityTagsCheck()` for a
`QualityAnalyzer`. `Validator.ValidateEntityTags(doc)` runs it alone, opt-in
or not, and `gedcomgo.CheckEntityTags(doc)` does so at every severity. The
check has no direction: `Tags` edited without the typed fields (by hand) are
reported too.

| Error Code | Severity | Description |
|------------|----------|-------------|
| ENTITY_TAGS_DIVERGED | Warning | Typed fields and raw Tags of a decoded record or header disagree; `encoder.SyncTags` rewrites Tags from the typed fields; also a record whose structures of different tags were reordered, which `SyncTags` cannot carry (`Details["error"]` holds the error) |
| ENTITY_TAGS_DIVERGED | Info | `encoder.SyncTags` fails on the document for a reason other than a reorder, so the comparison was not made; `Details["error"]` holds the error |

**Grammar Conformance:**

`ValidateOptions.CheckGrammar` holds every structure in the header and records
against the structure tables of the version the header declares — the
specification inventories under `testdata/spec`, turned into Go tables by
`go generate ./validator` (`internal/cmd/gengrammar`). It is opt-in, and
`QualityReport` honors it too, listing the findings under `GrammarIssues`
(`validator.WithGrammarCheck()` for a `QualityAnalyzer`). Extension tags
(`_X`) and their substructures are not checked; `CONT` is accepted anywhere,
and so is `CONC` in 5.5/5.5.1. 7.0 enumeration values are compared
case-sensitively and extension values are accepted; 5.5.x values are compared
without regard to case. A declared version the tables do not cover (7.1,
which `Header.DeclaredVersion` keeps though the file is read as 7.0) is not
checked. A header with no `GEDC.VERS` is not held to the decoder's guessed
version: only the missing `VERS` (or `GEDC`) is reported, with an empty
`Details["version"]`. The check stops early once `ValidateOptions.Context` is
done, and is not run when `SkipRules` lists all of its codes. Every issue
carries `Details["version"]` and `Details["tag"]`.

| Error Code | Severity | Description |
|------------|----------|-------------|
| UNEXPECTED_SUBSTRUCTURE | Error | A standard tag the version does not permit where it stands (`Details["superstructure"]`), or at level 0 |
| VERSION_FOREIGN_STRUCTURE | Error | A tag only another version defines: `SNOTE`, `EXID`, `UID`, `CREA`, `SDATE` in 5.5.1; `CONC` in 7.0 (`Details["defined_in"]`) |
| MISSING_REQUIRED_SUBSTRUCTURE | Error | A required substructure is absent: `HEAD.GEDC.VERS`, 5.5.x `HEAD.SOUR`/`CHAR`/`GEDC.FORM`, 7.0 `SUBM.NAME`, ordinance `STAT.DATE`. 5.5.x `HEAD.SUBM` stays `MISSING_SUBM` |
| CARDINALITY_EXCEEDED | Error | A substructure repeated past its cardinality, e.g. a second `SEX` or `GEDC` (`Details["cardinality"]`) |
| INVALID_ENUM_VALUE | Error | An enumerated payload outside its set: `SEX`, `PEDI`, `RESN`, `ROLE`, `MEDI`, `ADOP`, `STAT`, `NAME.TYPE`, `QUAY`, 5.5.x `CHAR` and `LANG` (`Details["value"]`, `Details["allowed"]`) |
| INVALID_PAYLOAD | Error | A payload not of its datatype: exact date (`CHAN.DATE`, `HEAD.DATE`), time, age, language tag, integer, pointer, `Y`, and in 7.0 a `FORM` or `MIME` that is not a media type, a personal name (`INDI.NAME`, `NAME.TRAN`), latitude, longitude and tag definition (`SCHMA.TAG`) (`Details["datatype"]`) |
| INVALID_RECORD_XREF | Error | A 7.0 record identifier outside `A-Z 0-9 _` or `@VOID@`; a 5.5.x record with no identifier |
| DEPRECATED_STRUCTURE | Warning | A 7.0 deprecation: `ADR1`-`ADR3`, `HEAD.SOUR.DATA`, `EXID` without `TYPE`, ordinance statuses `COMPLETED`, `EXCLUDED`, `INFANT`, `PRE_1970`, `SUBMITTED`, `UNCLEARED` |

gedcom.io's 7.0 test files report nothing but `warnings70.ged`'s designed
deprecations, and gedcom7code's `5/age-invalid.ged` one `INVALID_PAYLOAD` per
malformed `AGE`. Design: [ADR 0011](docs/decisions/0011-grammar-conformance-check.md).

**Personal-Name Style Checks:**

`ValidateOptions.StyleChecks` turns on, by code, checks for habits in an
individual's NAME that are valid GEDCOM but usually worth tidying.
`validator.AllStyleChecks()` lists every check with its code, severity and
description; a listed code that names no style check is ignored. Each check
reads the raw level-1 NAME lines of INDI records, splitting the value with
`gedcom.SplitPersonalName`, so `GIVN`/`SURN`/`NSFX` never mask what the value
says, and reports at most once per NAME line, with the record as
`RecordXRef`, the NAME line as `LineNumber` and the value under
`Details["value"]`. The checks only report; choosing the spelling is the
user's job. A record built in code without raw `Tags` is not checked, and
`QualityReport` does not run them.

`validator.ValidatePersonalNames(names, checks)` runs the same checks over
typed `gedcom.PersonalName` values keyed by individual xref, reading each
name's `Full` as the NAME value, for a caller holding a document built in code
or rebuilt from a database. Its issues match `ValidateAll`'s for the same value
(code, severity, message, `RecordXRef`, `Details`) with `LineNumber` 0.
`NAME_PART_PUNCTUATION`, `NAME_VENDOR_TAG` and `NAME_PART_MISMATCH` read the raw
lines under NAME and are raw-line only; they never report there.

| Error Code | Severity | Description |
|------------|----------|-------------|
| NAME_ALL_CAPS | Warning | A given name or surname with a word of two or more letters all in capitals (`John /SMITH/`); single initials are fine, and so is a Roman numeral after the first word of the given name (`Edward VIII`, `Louis XIV`) |
| NAME_TEXT_AFTER_SURNAME | Warning | Text after the closing slash (`John /Smith/ Jr`) |
| NAME_SPACING | Warning | A leading, trailing or doubled space, or a space just inside the surname slashes |
| NAME_QUOTES_OR_PARENS | Warning | A double quote (straight or curly) or a parenthesis in the value |
| NAME_UNCERTAIN_MARK | Warning | `?`, `*`, a digit, or `or` between two words (`/Smith or Smyth/`) |
| NAME_PART_PUNCTUATION | Warning | An `NSFX` or `NICK` directly under the NAME whose value starts or ends with punctuation or a space (`Details["tags"]`) |
| NAME_VENDOR_TAG | Warning | An extension (`_X`) tag directly under the NAME (`Details["tags"]`) |
| NAME_PART_MISMATCH | Warning | A `GIVN` or `SURN` directly under the NAME that is not the value's given name or surname, allowing for `NPFX`/`SPFX`/`NSFX`, repeated lines, spacing, commas, case, quoted or parenthesized text and a value with no slashes (`Details["tags"]`, each piece's text under its tag, the value's under `given`/`surname`) |

**Duplicate Detection:**

Configurable matching based on name similarity, birth and death dates and places:

```go
config := &validator.DuplicateConfig{
    MinNameSimilarity: 0.8,
    MaxBirthYearDiff:  2,
    MinConfidence:     0.7,
    MaxGroupSize:      1000, // per-surname-group ceiling
    MaxNameRunes:      64,   // given names compared on at most this many runes
}
v := validator.NewWithOptions(&validator.ValidateOptions{Duplicates: config})
pairs := v.FindPotentialDuplicates(doc)
for _, pair := range pairs {
    fmt.Printf("Potential duplicate: %s and %s (%.0f%% confidence)\n",
        pair.Individual1.XRef, pair.Individual2.XRef, pair.Confidence*100)
}
```

Every field's zero value is its default, so a partial literal such as `&validator.DuplicateConfig{MinConfidence: 0.9}` keeps the other thresholds and name normalization in force. `MinNameSimilarity`, `MinConfidence` and `MaxBirthYearDiff` treat `0` as "use the default" (0.8, 0.7 and 2) and any negative value — spelled `validator.ZeroThreshold` — as an explicit zero. Name normalization (trim, lowercase, accent folding) is on unless `DisableNameNormalization` is set. Given-name similarity is the Levenshtein distance divided by the longer name's length, both counted in characters (runes) rather than bytes, so names in non-Latin scripts score on the same scale as ASCII ones. `DefaultDuplicateConfig()` returns a `*DuplicateConfig` with every default spelled out. Birth years are compared as astronomical years, so 44 BCE and 44 CE are 87 years apart and 1 BCE and 1 CE are one year apart; a birth date with no real year (a phrase, year 0, `0 BC`) earns no birth-year credit. Birth dates in different calendars are each placed on their first day (a dual date read in New Style, a modifier or range end ignored, a day or month the calendar does not have dropped) and compared as Gregorian years, so Hebrew 5660 and Gregorian 1899 are the same year while Hebrew 1900 and Gregorian 1900 are not; two dates in the same calendar compare `Year` as written, so a dual date counts from its Old Style year. Contradictions veto a pair outright rather than merely withholding credit: when both birth dates are exact (no `ABT`, `BEF`, `AFT`, `BET`, `FROM` or other modifier) and their years differ by more than `MaxBirthYearDiff`, or both sexes are known (`M`, `F` or `X`, compared case-insensitively) and differ, the pair is never reported, so a namesake father and son born decades apart are not flagged. An approximate or range birth date outside the window only withholds credit, since its first year need not contradict the other date. A missing birth year neither vetoes nor earns credit, and a missing or `U` sex neither vetoes nor costs credit (it earns the sex weight, as a sex both sides record alike does). Death dates follow the birth-year veto: two exact death dates whose years differ by more than `MaxBirthYearDiff` rule the pair out, and an approximate, bounded, range or missing death date does not.

Nobody is their own ancestor, so within one document a pair the file links as ancestor and descendant is not reported either, however many generations apart, which keeps a namesake parent and child off the list when one of them has no birth date. Every parent link counts whatever its `PEDI` (birth, adopted, foster, sealing or other), when both sides record it, as in `Document.Ancestors`. Set `DisableAncestorVeto` to see such pairs, for example to find duplicates that were wrongly linked to each other. The walk is bounded: at most 16,384 parent links are followed from one individual, all the walks of one document share a budget that grows with its individuals (each always has 64 links, so a parent or grandparent is ruled out in any case), and the parents of someone in a family of more than about 1,000 children are not read. A pair whose link lies past a bound is still reported, and its individuals whose ancestry was cut are counted on the `DUPLICATE_DETECTION_LIMITED` warning (`truncated_ancestries`). `FindDuplicatesBetween` does not apply this veto, since no link joins two documents.

`Confidence` is the sum of the weights of the signals a pair agrees on, and each adds a line to `MatchReasons`:

| Signal | Weight | Earned when |
|--------|--------|-------------|
| Surname | 0.30 | equal |
| Given name | 0.30 × similarity | similarity at or above `MinNameSimilarity` |
| Birth year | 0.20 / 0.10 | same year / within `MaxBirthYearDiff` |
| Sex | 0.10 | both known and equal, or unknown on one side or both |
| Full birth date | 0.04 | both exact, in one calendar, same day, month and year |
| Death year | 0.03 | both death dates exact, same year |
| Birth place | 0.02 | both recorded and equal |
| Death place | 0.01 | both recorded and equal |

The maximum is 1.0. A pair that agrees on name, birth year and sex alone scores 0.9, so a pair agreeing on the whole recorded life ranks above a same-name relative born the same year. Nothing is subtracted for a signal that differs or is not recorded, and a value recorded on one side only never costs more than one neither side records. Places are compared whole (`Springfield` is not `Springfield, Example County`) after the same normalization as names.

Relatives are an opt-in signal: with `CompareRelatives` set, a pair earns 0.20 when a spouse's name matches (`same spouse name`) and 0.10 for each child's name both share, up to two (`1 shared child name`, `N shared child names`), with the sum capped at 1.0. Relatives are read through each individual's `FAMS` families and compared on given name and surname after the usual normalization; a relative with no given name is ignored. Individuals that share a spouse's name are also compared when their surnames differ (earning no surname weight), so a woman under her married name in one file and her maiden name in the other is reported: given name, sex, spouse and two children score 0.80. Every other gate and veto still applies, so a dropped middle name still has to clear `MinNameSimilarity`. Spouse-name groups are bounded by `MaxGroupSize` like surname groups, and at most 64 spouse and 64 child links are read per individual, both reported on the warning below. Off by default, which leaves scoring as in the table.

Comparison is quadratic within a surname group, and the input controls the surnames, so `MaxGroupSize` bounds it: any normalized-surname group larger than the cap is skipped whole and reported as one `DUPLICATE_DETECTION_LIMITED` warning (available as `DuplicateReport.LimitIssues` from `FindDuplicatesReport`, and included in `ValidateAll` and `QualityReport` output). Each pair's cost is quadratic in the given-name length too, so `MaxNameRunes` bounds that: a longer given name is compared on its first 64 runes and the individuals so compared are counted on the same warning. Both fields are tri-state and **zero is not unlimited** — `0` selects the default (`validator.DefaultMaxGroupSize` 1000, `validator.DefaultMaxNameRunes` 64), a negative value (`UnlimitedGroupSize`, `UnlimitedNameRunes`) disables the cap, and a positive value is used as given, so a partial config literal stays bounded. `ValidateOptions.SkipDuplicateDetection` drops duplicate detection from the `ValidateAll` sweep; `QualityReport`, `FindPotentialDuplicates` and `FindPotentialDuplicatesReport` still run it, bounded by `MaxGroupSize`. See [performance](docs/guides/performance.md#bounding-untrusted-input) for the worst-case bound and [ADR 0009](docs/decisions/0009-bounded-duplicate-detection.md) for the rationale. Within those bounds a rejected pair allocates nothing: each call reuses its own similarity buffers and writes `MatchReasons` only for reported pairs, so one `DuplicateDetector` is safe to share between goroutines.

Duplicates between two documents: `DuplicateDetector.FindDuplicatesBetween(a, b)` (and `FindDuplicatesBetweenReport` for the limit issue) reports only pairs taking one individual from each document (passing the same document twice yields none, and an individual both documents share as the same `*gedcom.Individual` is never paired with itself), for reconciling overlapping files before combining them. `Individual1` always comes from `a` and `Individual2` from `b`, each with its own document's XRef, so files that reuse the same XRefs for different people are not confused. Apart from the ancestor veto, scoring, vetoes, thresholds and limits are those of `FindDuplicates` on the two documents combined, with `MaxGroupSize` applied to a surname's individuals in both documents together. Only surnames present in both documents are compared, at aᵢ·bᵢ pairs each — roughly what two single-document runs spend on those surnames, and never more than one run on the combined documents.

Two notes for callers upgrading. `DUPLICATE_DETECTION_LIMITED` is a `Warning`, so unlike the `Info`-level `POTENTIAL_DUPLICATE` it appears at the default `StrictnessNormal` — a document with an oversized surname group gains a warning where duplicate detection previously contributed nothing at that strictness. Suppress it like any other code via `ValidateOptions.SkipRules`; a rule skipping `POTENTIAL_DUPLICATE` does **not** cover it. It also lands in `QualityReport.DuplicateIssues` (JSON `duplicate_issues`) alongside the pairs, so count pairs by filtering on `POTENTIAL_DUPLICATE` rather than taking the length of that slice.

**Quality Report:**

Comprehensive quality assessment with metrics and issue aggregation. The report runs every check `ValidateAll` runs except the opt-in name style checks, so its counts are never clean for a document `ValidateAll` flags. The spec-conformance checks — header, broken pointers, nil elements, date validity, XRef length, note pointers and encoding — land in `ConformanceIssues` (JSON `conformance_issues`) beside the record-quality categories; the nameless-individual (`MISSING_NAME`) and memberless-family (`EMPTY_FAMILY`) heuristics land in `CompletenessIssues`. Unlike `ValidateAll`, the report reports every severity and applies none of `Strictness`, `SkipRules`, `MaxErrors`, `SkipDuplicateDetection` or `SkipEncodingValidation`; filter its issues yourself if you need those.

```go
report := v.QualityReport(doc)
fmt.Println(report.String())
// Output:
// GEDCOM Quality Report
// =====================
// Records: 150 individuals, 45 families, 12 sources
//
// Data Completeness:
// - Birth dates: 89% (134/150)
// - Sources: 45% (68/150)
//
// Issues Found: 23 total
// - Errors: 3
// - Warnings: 8
// - Info: 12
```

Additional QualityReport methods:

| Method | Return Type | Description |
|--------|-------------|-------------|
| `JSON()` | `([]byte, error)` | Returns report in JSON format |
| `IssuesForRecord(xref)` | `[]Issue` | Get all issues affecting a specific record |
| `IssuesByCode(code)` | `[]Issue` | Get all issues with a specific error code |

Two completeness findings are reported only here, at Info, in `CompletenessIssues`: an individual with no birth date (`MISSING_BIRTH_DATE`) and one with no source citations (`NO_SOURCES`). A citation counts toward `IndividualsWithSources` and `SourceCoverage` when it is directly on the individual, a name, an event (a 7.0 `NO <EVENT>` included) or an attribute; one on the person's families, or beneath any other structure such as `SEX` or `ASSO`, does not. `MISSING_DEATH_DATE` is defined as a code, but no check reports it; death dates are counted in `IndividualsWithDeathDate` and `DeathDateCoverage` only.

**Issue Filtering:**

Utility functions for filtering validation issues:

```go
// Filter by severity
errors := validator.FilterBySeverity(issues, validator.SeverityError)
warnings := validator.FilterBySeverity(issues, validator.SeverityWarning)

// Filter by error code
orphaned := validator.FilterByCode(issues, "ORPHANED_FAMC")
```

**Fluent Issue Builder:**

Create validation issues with a fluent API:

```go
issue := validator.NewIssue(validator.SeverityError, "CUSTOM_ERROR", "Custom error message", "@I1@").
    WithRelatedXRef("@I2@").
    WithDetail("field", "NAME").
    WithLineNumber(42)
```

**Configurable Strictness:**

Control which severity levels are reported:

| Level | Reports |
|-------|---------|
| StrictnessNormal | Errors + Warnings (the zero value) |
| StrictnessRelaxed | Errors only |
| StrictnessStrict | All issues including Info |

```go
v := validator.NewWithOptions(&validator.ValidateOptions{
    Strictness: validator.StrictnessStrict,
})
issues := v.ValidateAll(doc)  // Returns all severity levels
```

**Standalone Validators:**

Each check `Validator` composes is also a type of its own, for running one check without the rest:

| Constructor | Runs with | Reports |
|-------------|-----------|---------|
| `NewDateLogicValidator(config)` | `Validate(doc)`, `ValidateIndividual(doc, ind)` | The date logic codes above; a nil config means the defaults |
| `NewReferenceValidator()` | `Validate(doc)`, `Report(doc)` | The `ORPHANED_*` codes; `Report` returns a `*ReferenceReport` counting total, valid and orphaned references, overall and by type |
| `NewDuplicateDetector(config)` | `FindDuplicates(doc)`, `FindDuplicatesReport(doc)` and the `Between` forms | Duplicate pairs; a nil config means the defaults |
| `NewEncodingValidator()` | `Validate(doc)`, `ValidateEncoding(doc)`, `ValidateControlCharacters(doc)` | The 7.0 encoding codes |
| `NewHeaderValidator()` | `ValidateHeader(doc)` | `MISSING_SUBM` |
| `NewXRefValidator()` | `ValidateXRefs(doc)` | `XREF_TOO_LONG` |
| `NewTagValidator(registry, validateUnknown)` | `Validate(doc)` | The custom tag codes; unknown tags only when `validateUnknown` is set |
| `NewNoteValidator()` | `ValidateNotePointers(doc)` | `OVERLAPPING_NOTE_POINTERS` |
| `NewQualityAnalyzer(opts...)` | `Analyze(doc)` | A `*QualityReport`; options `WithDateLogicConfig`, `WithDuplicateConfig`, `WithTagRegistry` (enables custom tag validation), `WithEntityTagsCheck` and `WithGrammarCheck` |

### Streaming Validator

Memory-efficient validation for very large files without loading the entire document into memory:

| Method | Description |
|--------|-------------|
| `NewStreamingValidator(opts)` | Create validator with options |
| `ValidateRecord(record)` | Validate single record, returns immediate issues |
| `Finalize()` | Check cross-references, returns deferred issues |
| `Reset()` | Reset for reuse with another file |
| `SeenXRefCount()` | Number of cross-reference declarations seen |
| `UsedXRefCount()` | Number of cross-reference usages seen |

```go
// Validate records incrementally during parsing
var v *validator.StreamingValidator
var ver gedcom.Version
for raw, err := range parser.Records(charset.NewReader(file)) {
    if err != nil {
        return err
    }
    if raw.Type == "HEAD" {
        ver = version.DeclaredVersion(raw.Lines) // the header comes first
    }
    if v == nil {
        v = validator.NewStreamingValidator(validator.StreamingOptions{Version: ver})
    }
    record, err := decoder.DecodeRecord(raw, ver, nil) // typed Entity
    if err != nil {
        return err
    }
    for _, issue := range v.ValidateRecord(record) { // Immediate issues (dates, date logic, duplicate XRefs)
        fmt.Printf("[%s] %s\n", issue.Severity, issue.Message)
    }
}

// Check cross-references after all records processed
finalIssues := v.Finalize()  // Pointers that name no record
```

`ValidateRecord` reads the record's typed `Entity` and its raw `Tags`. The
streaming parsers yield raw lines only, so decode each record with
`decoder.DecodeRecord` first (see [Typed Records](#typed-records)): a record
holding only raw `Tags` has its `DATE` lines and raw pointers checked, but no
typed pointers or date logic.

Set `StreamingOptions.Version` to the document's GEDCOM version: the streaming
validator never sees the header, and `Finalize` needs it to treat `@VOID@` as
the 7.0 null pointer (never orphaned) or as a 5.5/5.5.1 identifier that must be
declared. Left empty, `@VOID@` is taken as the null pointer.

**Two-Phase Validation**:
- **Immediate**: `DUPLICATE_XREF`, `DUPLICATE_HEAD` and `CONTENT_AFTER_TRLR`; on the `HEAD` record, `MISSING_SUBM` (5.5 and 5.5.1, from the header's own `SUBM` pointer), `INVALID_ENCODING_FOR_VERSION` and `BANNED_CONTROL_CHARACTER`; on every other record, `MISSING_NAME`, `EMPTY_FAMILY`, `XREF_TOO_LONG`, `OVERLAPPING_NOTE_POINTERS`, `NIL_ELEMENT`, `UNPAIRED_TEXT_TAGS`, `UNPAIRED_TAGS` and `BANNED_CONTROL_CHARACTER`; `INVALID_DATE` on every record type, and `DATE_CASE`, `DATE_LEADING_ZERO` and `DATE_V5_FORM` when `Version` is 7.0; and on an individual the date logic of that individual alone, `DEATH_BEFORE_BIRTH`, `IMPOSSIBLE_AGE`, `BURIAL_BEFORE_DEATH` and `CHRISTENING_BEFORE_BIRTH`
- **Deferred**: in `Finalize()`, each typed `FAMC`, `FAMS`, `SOUR` (on an individual), `HUSB`, `WIFE` and `CHIL` that names no record of the kind it must, under its `ORPHANED_*` code, and every other pointer in the raw `Tags` that names no record, as `BROKEN_XREF`, each with the line of the pointer; `UNREFERENCED_RECORD` (Info, so only at `StrictnessStrict`); then `MISSING_TRLR` and `MISSING_HEAD`

For these checks the streaming validator reports what `ValidateAll` reports on
the same file: the same code for the same record and line, which a test holds
over every testdata file. The rest of `ValidateAll` needs more than one record or is not a
per-record conformance check, and does not run in streaming mode: the checks
across records (unless opted in below), duplicate detection and the opt-in
checks.

The header checks read `StreamingOptions.Version` as the header's version. Where
the header declares none, leave it empty: `MISSING_SUBM` and the 7.0 encoding
and control-character checks then do not run, while `ValidateAll` may use the
decoder's guess. A stream with no `HEAD` gets no header finding. In a
`NIL_ELEMENT` path a record is named by its XRef when it is the first to declare
it, and by its index in the stream otherwise.

**Checks across records (opt-in)**: set `StreamingOptions.CrossRecordChecks` and `Finalize()` also reports `CHILD_BEFORE_PARENT`, `MARRIAGE_BEFORE_BIRTH`, `UNREASONABLE_PARENT_AGE`, `MARRIAGE_AFTER_DEATH`, `BIRTH_AFTER_PARENT_DEATH`, `ANCESTRY_CYCLE`, and `UNRECIPROCATED_FAMC`, `_FAMS`, `_HUSB`, `_WIFE` and `_CHIL`, the same code for the same record and line as `ValidateAll`, whether a family comes before or after its people. `ValidateRecord` keeps a small summary of each individual and family (never the decoded record) until `Finalize`; this costs about 520 bytes per individual and 310 per family, and `Finalize` adds under 100 bytes per individual while it runs (see [Decoding Untrusted Input](docs/guides/untrusted-input.md)), so it is off by default, and with it off findings and memory are unchanged.

**Memory**: O(declared XRefs) not O(records) - with `CrossRecordChecks` off, keeps each declared XRef once, compactly, and only the references to XRefs not yet declared; a reference to a record already seen is checked and dropped. At `StrictnessStrict` only, `UNREFERENCED_RECORD` also keeps the pointers of sources, repositories, media objects and notes, and the targets of other records' pointers, until `Finalize`; below that the check keeps nothing. About 136 MB peak RSS for a 1.5 M-record file (see `docs/guides/performance.md`).

**Custom Tag Registry:**

Register and validate vendor-specific custom tags (underscore-prefixed):

| Function | Description |
|----------|-------------|
| `NewTagRegistry()` | Create empty registry for custom tag definitions |
| `AncestryRegistry()` | Pre-built registry for Ancestry.com tags |
| `FamilySearchRegistry()` | Pre-built registry for FamilySearch tags |
| `RootsMagicRegistry()` | Pre-built registry for RootsMagic tags |
| `MyHeritageRegistry()` | Pre-built registry for MyHeritage tags |
| `MergeRegistries()` | Combine multiple registries |
| `DefaultVendorRegistry()` | Merged registry with all vendor tags |
| `RegistryForVendor()` | Get registry for detected vendor |

```go
// Register custom tags
registry := validator.NewTagRegistry()
registry.Register("_MILT", validator.TagDefinition{
    AllowedParents: []string{"INDI"},
    Description:    "Military service",
})

// Or several at once: if any tag is already registered, none is added
err := registry.RegisterBatch(map[string]validator.TagDefinition{
    "_DNA":  {AllowedParents: []string{"INDI"}},
    "_HASH": {AllowedParents: []string{"OBJE"}},
})

// Or use pre-built vendor registry
registry := validator.AncestryRegistry()

// Or use combined registry for all vendors
registry := validator.DefaultVendorRegistry()

// Configure validator
v := validator.NewWithOptions(&validator.ValidateOptions{
    TagRegistry:        registry,
    ValidateCustomTags: true,
})
issues := v.ValidateCustomTags(doc)
```

Custom tag validation error codes:

| Error Code | Severity | Description |
|------------|----------|-------------|
| UNKNOWN_CUSTOM_TAG | Warning | Underscore-prefixed tag not in registry (and, in 7.0, not declared in `HEAD.SCHMA`) |
| INVALID_TAG_PARENT | Error | Custom tag used under wrong parent |
| INVALID_TAG_VALUE | Error | Custom tag value doesn't match pattern |

Pre-built vendor registry tags:

| Vendor | Tags |
|--------|------|
| Ancestry | `_APID`, `_TREE`, `_MILT`, `_DEST`, `_PRIM`, `_PHOTO` |
| FamilySearch | `_FSFTID`, `_FSORD`, `_FSTAG` |
| RootsMagic | `_PRIM`, `_SDATE`, `_TMPLT` |

## Decoder Configuration

Full control over decoding behavior with `DecodeOptions`:

| Option | Type | Description |
|--------|------|-------------|
| `Context` | `context.Context` | Cancellation and timeout control |
| `StrictMode` | `bool` | Fail on the first syntax error or invalid UTF-8 byte instead of recovering |
| `OnProgress` | `ProgressCallback` | Progress reporting callback |
| `TotalSize` | `int64` | Expected file size for progress percentage |
| `ANSIEncoding` | `charset.Encoding` | Code page for `CHAR ANSI` (zero: Windows-1252, with an `AMBIGUOUS_CODEPAGE` warning when bytes differ from Windows-1250) |
| `MaxDiagnostics` | `int` | Cap on diagnostics a lenient decode reports (zero: 100,000; `decoder.UnlimitedDiagnostics` removes it) |
| `PreserveLayout` | `bool` | Record the input's physical layout in `Document.Layout` for a layout-preserving encode |
| `MaxValues` | `int` | Stop with `decoder.ErrTooManyValues` once a decode builds more typed values (records, events, attributes, names, family links, citations, associations, LDS ordinances); zero is no limit; per call, or per record for `DecodeRecord` and `DecodeStream` |

The nesting ceiling is not an option: the GEDCOM grammar's two-digit level
field fixes it at `parser.MaxNestingDepth-1` (99).

### Progress Reporting

Optional progress callbacks for monitoring large file processing:

```go
// Track decoding progress for large files
opts := &decoder.DecodeOptions{
    TotalSize: fileInfo.Size(),
    OnProgress: func(bytesRead, totalBytes int64) {
        if totalBytes > 0 {
            fmt.Printf("\rProgress: %d%%", bytesRead*100/totalBytes)
        }
    },
}
doc, err := decoder.DecodeWithOptions(reader, opts)
```

- Zero overhead when `OnProgress` is nil (no wrapper created)
- Reports `-1` for total size when unknown (streaming inputs)
- Callback receives cumulative bytes read on each read operation

### Context Support

Cancel long-running decodes with context. The decode checks the context on
every read of the input and before building each record's entity, so it stops
shortly after the context is done, having read little more of the input:

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

opts := &decoder.DecodeOptions{Context: ctx}
doc, err := decoder.DecodeWithOptions(reader, opts)
if errors.Is(err, context.DeadlineExceeded) {
    log.Println("Decode timed out")
}
```

The later stages take the same context, so one deadline can bound the whole
pipeline. Each checks it as it goes and returns its error wrapped, so
`errors.Is` matches it as above:

| Operation | Where the context goes | Checked |
|-----------|------------------------|---------|
| `validator.Validator.ValidateAllWithError` | `ValidateOptions.Context` | Between checks, and per record in date logic, nil-element and duplicate detection. `ValidateAll` and `Validate` stop early too but cannot report it |
| `converter.ConvertWithOptions` | `ConvertOptions.Context` | Per conversion step, and per record while copying the document and validating the result |
| `encoder.EncodeWithOptions`, `EncodeStreamingWithOptions`, `EncodeRecord`, `StreamEncoder.WriteRecord` | `EncodeOptions.Context` | Per record |
| `merge.Combine` | `CombineOptions.Context` | Per record compared, remapped and copied |
| `merge.Individuals`, `merge.Families`, `merge.Sources`, `merge.Repositories`, `merge.Media` | `RecordMergeOptions.Context` | Per record copied |
| `parser.LazyParser.BuildIndexContext` | its `ctx` argument | Per record indexed |

## Version Conversion

Bidirectional conversion between GEDCOM versions with transformation tracking.

### Supported Conversions

| From | To | Type |
|------|-----|------|
| 5.5 | 5.5.1 | Upgrade |
| 5.5 | 7.0 | Upgrade |
| 5.5.1 | 5.5 | Downgrade |
| 5.5.1 | 7.0 | Upgrade |
| 7.0 | 5.5 | Downgrade |
| 7.0 | 5.5.1 | Downgrade |

### Features

- **Transformation tracking**: Every change recorded in `ConversionReport`
- **Data loss reporting**: Every structure a conversion removes as data loss is a `Dropped` note at its full path, carrying the removed lines (`ConversionNote.Removed.Lines`); `DataLoss` summarizes them by feature and also names losses within a value, which remove no structure
- **Post-conversion validation**: Optional validation of converted document
- **Non-destructive**: Original document unchanged (deep copy)
- **Strict mode**: Fail on any data loss with `StrictDataLoss` option

### Automatic Transformations

| Transformation | Direction | Description |
|---------------|-----------|-------------|
| CONC removal | Upgrade to 7.0 | Merges continuation tags into values, at any depth and including a level-0 `NOTE` record's text |
| CONT kept | Upgrade to 7.0 | CONT lines are written unchanged (7.0 keeps CONT) and not reported as a transformation |
| XRef normalization | To 7.0 (including from 7.0) | Rewrites cross-references to valid, collision-free 7.0 identifiers (uppercase, `_` for spaces and other invalid characters); a 5.5/5.5.1 record named `@VOID@`, the 7.0 null pointer, is renamed too |
| Note records → `SNOTE` | Upgrade to 7.0 | `NOTE` records become `SNOTE` shared note records, and `NOTE` pointers to them become `SNOTE` pointers |
| Dual-year dates | Upgrade to 7.0 | Kept as written (`1731/32`, which 7.0 cannot express) and reported as DataLoss and a Preserved note per date |
| Media types | Both | Maps between legacy (JPG) and IANA (image/jpeg) |
| Date calendars | Both | Maps calendar escapes (`@#DJULIAN@`) to 7.0 keywords (`JULIAN`) and back, per date in ranges and periods; non-standard calendars are left unchanged and reported as Preserved. A non-Gregorian calendar on a header date converted to 7.0 (`HEAD.DATE`, `HEAD.SOUR.DATA.DATE`, which 7.0 types as calendar-free `DateExact`) is left unchanged and reported as Preserved, needing attention |
| Date epochs and phrases | Both | Spells the B.C. epoch `BCE` for 7.0 (from `B.C.`, `BC`, `B.C.E.`) and `B.C.` for 5.x; moves `INT <date> (<phrase>)` to `DATE <date>` + `PHRASE` and `(<phrase>)` to an empty `DATE` + `PHRASE` for 7.0, and folds a `DATE` + `PHRASE` back into those forms for 5.x. A phrase with no target form is reported (DataLoss `Date phrases` and a Preserved note on the upgrade; the `PHRASE tags` DataLoss on the downgrade) |
| Date written form | Upgrade to 7.0 | Writes each date `ParseDate` reads in capitals without leading zeros, as `gedcom.Date.WrittenForm(gedcom.Version70)` gives it (`abt 1923` → `ABT 1923`, `07 Jun 1882` → `7 JUN 1882`); phrase text is kept as written. A `Normalized` note each. 5.x targets keep case and digits as written |
| Newlines to CONT | Downgrade from 7.0 | Expands embedded newlines to CONT tags |
| Long lines to CONC | Downgrade from 7.0 | Splits a value line past 5.x's 255-character limit onto CONC tags, between two non-spaces, so the encoded output has no over-length line and decodes back to the same text |
| `SNOTE` → Note records | Downgrade from 7.0 | `SNOTE` records become `NOTE` records, and `SNOTE` pointers become `NOTE` pointers; the record's `MIME` and `LANG` are removed and reported as data loss; an entity-only `SUBM`'s `RefNumbers` (`REFN`, which 5.5.1 `SUBM` lacks) are cleared and reported as `SUBM.REFN structures` |
| 7.0-only tags removed | Downgrade from 7.0 | `EXID`, `TRAN`, `PHRASE` and `CREA` are removed from `Record.Tags` with their subordinates, and from the typed entity's record-level fields, and reported as data loss |
| `RESN` values | Both | Restriction keywords at any level are upper-cased for 7.0 and lower-cased for 5.x (`RESTRICTION_VALUES_MAPPED`); a 7.0 list downgrades to its most protective keyword (privacy, confidential, locked), the rest reported as data loss |
| `UID` ↔ `_UID` | Both | `_UID`, the extension every 5.5.x desktop producer writes for the identifier 7.0 standardised as `UID`, is renamed to `UID` on an upgrade wherever 7.0 defines `UID` (level 1 of a record, level 2 under an event or attribute) and `UID` to `_UID` at any level on a downgrade (`UID_FROM_VENDOR_TAG`, `UID_TO_VENDOR_TAG`); neither is data loss |
| `FONE`/`ROMN` → `TRAN` | To 7.0 | A 5.5.1 phonetic or romanized variation under an individual's `NAME` or a `PLAC` whose `TYPE` names a language (`hangul`, `kana`, `pinyin`, `romaji`, `wadegiles`) becomes a `TRAN` with the matching `LANG`, keeping its name pieces, in `Record.Tags` and the typed `Transliterations`/`Translations` (`NAME_VARIATION_TO_TRAN`, a `Normalized` note each); a `NOTE` or `SOUR` beneath it is dropped and reported |
| `FONE`/`ROMN` removed | To 7.0 or 5.5 | Every other variation (to 7.0: a user-defined or missing `TYPE`, or no `TRAN` at that place; to 5.5: all) is removed from `Record.Tags` with its subordinates, and from `PersonalName.Phonetic`/`Romanized` and `PlaceDetail.Phonetic`/`Romanized`, and reported as data loss, a `Dropped` note per occurrence |
| `@` escaping | 5.5/5.5.1 ↔ 7.0 | Every raw text value (`Tags`, a record's level-0 value) is re-escaped from the source version's `@` rule to the target's, so it reads as the same text: 5.x `a@@b` becomes 7.0 `a@b` and back, and a leading `@@` stays doubled. Pointers and 5.x escape sequences (`@#DROMAN@`) are left as they are (`AT_SIGN_REESCAPED`) |
| `@VOID@` pointers removed | Downgrade from 7.0 | 5.x has no null pointer, so each structure whose pointer is `@VOID@` (`FAMC`, `CHIL`, `SOUR` citation, `SNOTE`, ...) is removed with its subordinates from `Tags` and the typed entity; `HUSB`, `WIFE`, LDS `FAMC` and header `SUBM` fields are cleared. Reported as data loss |
| `_FREL`/`_MREL` → `FAMC.PEDI` | Upgrade | A child's `FAMC` gains the `PEDI` (`adopted`, `foster`, `sealing`) that every relationship the family's parents have agrees on, when that is not birth; reported as `PEDIGREE_FROM_VENDOR_TAG` |
| `_MARNM` → `TYPE MARRIED` name | Upgrade to 7.0 | A `NAME` carrying `_MARNM` is followed by a new `NAME` with `TYPE MARRIED`; reported as `MARRIED_NAME_FROM_VENDOR_TAG` |
| FamilySearch ARK EXID → `_FSFTID` | Downgrade from 7.0 | Maps to the vendor tag instead of dropping the ID (when `MapEXIDToVendorTags`) |
| Header grammar order | Both | Level-1 `HEAD` structures, including any the conversion adds (`GEDC`, `CHAR`), are placed in the target version's grammar order (`GEDC` first for 7.0, after `COPR` for 5.x); structures the target grammar does not define go last, in source order |
| `GEDC.VERS` | All, including same-version | `VERS` set to the target under `GEDC`; added under an existing `GEDC` that has none, even when source and target versions match |
| Typed entities | All, and a same-version conversion that rewrites a copy (7.0 XRef normalization, `GEDC.VERS` repair) | Every record with `Tags` has its `Entity` re-derived from the converted `Tags` (`decoder.SyncEntities`), so the typed model reads what the output encodes; a record with no `Tags` keeps its `Entity` |
| `GEDC.FORM` | To 5.5/5.5.1 | `2 FORM LINEAGE-LINKED` added under `GEDC` when missing (`GEDC_FORM_ADDED`), as both versions require; removed on the way to 7.0 (`GEDC_FORM_REMOVED`) |
| Version-foreign structures | 7.0 ↔ 5.5.1, 7.0 ↔ 5.5, 5.5 → 5.5.1 | Every structure the source version defines and the target does not (7.0 `SDATE`, `INIL`, `CROP`, `FAM.FACT`, event `ASSO`, `NOTE.LANG`; 5.5.1 `HEAD.FILE`; 5.5 `BLOB`, family event `AGE`, a note's `SOUR` to 5.5.1, ...) is removed from `Tags` with its subordinates and reported as data loss, per a table generated from the vendored specification files (`go generate ./converter`) |
| Required substructures | 5.5 → 5.5.1, 5.5 → 7.0 | A `REPO` record with no `NAME`, an `OBJE` record with no `FILE` and an ordinance `STAT` with no `DATE`, which the target requires and the source gives nothing for, are kept and reported as a `Preserved` note at the missing structure's path |
| Inline media link `FORM` | 5.5 → 5.5.1 | A 5.5 link's `FORM` moves under its `FILE`, and `jpeg`/`tiff` become 5.5.1's `jpg`/`tif` |
| Inline media links → `OBJE` records | Upgrade to 7.0 | A pointer-less `OBJE` link carrying its `FILE` becomes a new `OBJE` record and a pointer to it (`INLINE_OBJE_TO_RECORD`) |
| Inline source citations → `SOUR` records | Upgrade to 7.0 | A `SOUR <description>` citation points to a new `SOUR` record whose `NOTE` is the description, its `TEXT` moved under `DATA` (`INLINE_SOUR_TO_RECORD`); an empty `SOUR` points to `@VOID@` (`EMPTY_SOUR_TO_VOID`) |
| `OBJE` records → inline media links | Downgrade to 5.5 | 5.5's `OBJE` record has no `FILE`, so each pointer to a 7.0 record becomes one inline link per `FILE` with its `FORM`, `TITL` and the record's `NOTE`s, and the record is removed; what a link cannot hold is reported (`OBJE_RECORD_TO_INLINE`) |
| `AFN`/`RFN`/`RIN` ↔ `EXID` | Both | Each becomes an `EXID` with its registered `TYPE` URI (`https://gedcom.io/terms/v7/AFN`, `RIN#<HEAD.SOUR>`, `RFN#<resource>`) on an upgrade (`IDENTIFIER_TO_EXID`), and such an `EXID` becomes its tag again on a downgrade where the 5.x record defines it (`EXID_TO_IDENTIFIER`), so the identifiers round-trip; any other `EXID` is still dropped |
| `LANG` names ↔ BCP 47 | Both | `HEAD.LANG` and `SUBM.LANG` map between 5.x language names and BCP 47 tags (`English` ↔ `en`); a lossy or unknown mapping is an `Approximated` note |
| Required 5.x header | Downgrade from 7.0 | `HEAD.SOUR` (`gedcom-go`) and `HEAD.SUBM` added when missing, with a `SUBM` record (`NAME Unknown`) when the document has none |

### API

```go
// Simple conversion with defaults
converted, report, err := converter.Convert(doc, gedcom.Version70)

// With options
opts := &converter.ConvertOptions{
    Validate:            true,
    StrictDataLoss:      true,  // Fail on any data loss
    ReportPreservedTags: true,  // Itemise preserved vendor tags in the report
    MapEXIDToVendorTags: true,  // Map a 7.0 EXID to _FSFTID on downgrade
}
converted, report, err := converter.ConvertWithOptions(doc, gedcom.Version55, opts)

// Check report
if report.HasDataLoss() {
    for _, item := range report.DataLoss {
        fmt.Printf("Lost: %s - %s\n", item.Feature, item.Reason)
    }
}
```

Failures are matchable with `errors.Is`: `converter.ErrNilDocument`, `ErrInvalidVersion` (target), `ErrUnsupportedConversion` (no path from the source version) and `ErrDataLoss` (refused under `StrictDataLoss`; the report returned with it lists the loss).

See [docs/guides/converter.md](docs/guides/converter.md) for detailed documentation.

## Encoder

- Write valid GEDCOM files
- Configurable line endings (LF, CRLF)
- GEDCOM 5.5, 5.5.1, 7.0 output; a GEDCOM 7 patch or minor version (`TargetVersion: "7.0.14"` or `"7.1"`, or such a `Header.Version`) is written as 7.0 by every version-specific rule, and a vendor spelling such as `"5.51"` as the version it means, by the same rule the decoder reads `GEDC.VERS` with, while `GEDC.VERS` keeps the value as given
- Header written from the source's `Header.Tags` in source order, so a same-version re-encode is byte-identical; a `GEDC` the encoder has to add for `TargetVersion` is placed where the target grammar puts it, and a 5.5/5.5.1 `GEDC` it writes (added, or from a hand-built header) carries `FORM LINEAGE-LINKED`; a hand-built header (no `Tags`) is written from its typed fields in grammar order, with a non-empty `PlaceForm` as `1 PLAC` / `2 FORM`
- UTF-8 output

### Streaming Encoder

Memory-efficient encoding for very large files (1M+ records) without loading the entire document into memory:

| Method | Description |
|--------|-------------|
| `NewStreamEncoder(w)` | Create encoder with default options |
| `NewStreamEncoderWithOptions(w, opts)` | Create encoder with custom options |
| `WriteHeader(h)` | Write GEDCOM header (must be called first) |
| `WriteRecord(r)` | Write individual record (can be called 0+ times) |
| `WriteTrailer()` | Write GEDCOM trailer (completes the document) |
| `Flush()` | Flush buffered data to writer |
| `Close()` | Ensure trailer written and flush |
| `State()` | Returns current encoder state for debugging |
| `Err()` | Returns any sticky encoding error |

```go
// Stream records to file with constant memory usage
f, _ := os.Create("large.ged")
enc := encoder.NewStreamEncoder(f)

enc.WriteHeader(header)
for _, record := range records {
    enc.WriteRecord(record)  // Memory stays constant
}
enc.WriteTrailer()
enc.Close()
```

**State Machine**: Enforces valid GEDCOM structure (HEAD → records → TRLR). Invalid transitions return descriptive errors.

**Memory**: O(1) regardless of record count - suitable for generating files with millions of records.

**Note pointers**: a record passed to `WriteRecord` is written without the rest of the document, so a note pointer cannot be resolved to an `SNOTE` record and is always written as `NOTE` (see [High-Level Type Encoding](#high-level-type-encoding)). `EncodeStreaming` has the whole document and writes pointers as `Encode` does.

Convenience functions for streaming a complete document:

```go
// Stream an entire document with streaming encoder internally
err := encoder.EncodeStreaming(writer, doc)

// With options
err := encoder.EncodeStreamingWithOptions(writer, doc, opts)
```

### Single Record

`EncodeRecord(w, doc, r, opts)` writes one record's lines with no `HEAD` and no `TRLR`, for showing, diffing or logging a record. `doc` (may be nil) supplies the context `Encode` would use: the output version (`TargetVersion`, else `doc.Header.Version`), which decides CONC wrapping and the other version rules, and the `SNOTE` records a 7.0 note pointer is resolved against. Passed with its document, a decoded record encodes to the bytes `Encode` writes for it there. An inline media link is written inline, never promoted to an `@INLINE_OBJEn@` record. A nil record writes nothing.

```go
err := encoder.EncodeRecord(os.Stdout, doc, doc.GetRecord("@I1@"), nil)
```

### High-Level Type Encoding

Full support for encoding typed entities back to GEDCOM format:

| Entity Type | Supported Fields |
|-------------|------------------|
| Individual | Names, sex, events, attributes, family links, associations, LDS ordinances, citations, notes, media |
| Family | Spouse/child refs, events, attributes, LDS ordinances, citations, notes, media |
| Source | Data (events recorded, agency, notes), title, abbreviation, author, publication, text (with MIME/LANG), repository ref/inline, notes, media |
| Repository | Name, address, contact info (phone, email, fax, website), notes, change/creation dates, REFN, UID |
| Submitter | Name, address, contact info, languages, change/creation dates, REFN, UID |
| Submission | Submitter ref, FAMF, TEMP, ANCE, DESC, ORDI, RIN, notes, change date |
| Note | Text with continuation lines, citations, REFN, UID, change date |
| MediaObject | Files, formats, translations, citations |
| SharedNote | Text, MIME type, language, translations, citations, REFN, UID, EXID, change/creation dates |

A line break in a value is written as `CONT` lines. A line break in a tag name or identifier (`Tag.Tag`, `Tag.XRef`, `Record.Type`, `Record.XRef`, `Header.Submitter`, or an entity field that becomes a tag name such as `Event.Type`) has no GEDCOM spelling, so encoding returns `encoder.ErrLineBreak` rather than writing a line that could re-decode as a forged record.

The encoder does not write what its decoder cannot read back (issue #726). A subordinate `Tag.Level` outside 1-99 (including the zero value 0, which would open a record mid-record) or at 99 with a multi-line value, an empty tag name or one containing whitespace, a `Record.XRef` that does not open with `@`, a `Tag.XRef` not closed by `@` (other than a lone `@`), an identifier whose whitespace the parser would split differently (`@A@ SUBM @B@`; a 5.5 `@I 1@` is still accepted), and a `HEAD`/`TRLR` record with no XRef return `encoder.ErrMalformedLine`; a value, tag name or identifier that is not valid UTF-8 returns `encoder.ErrInvalidUTF8`. Both errors name the record (or `HEAD`). A decoded document never trips them -- the unterminated `@I1`, tagless `0 @I 1@` and lone subordinate `@` (`1 @ NOTE x`) a lenient decode recovers are still written back verbatim. A hand-built header declares `1 CHAR UTF-8` even with `Encoding` unset, except for 7.0 output, which has no `CHAR`. A nightly fuzz target (`FuzzEncodeRoundTrip`) checks that whatever the encoder writes without error re-decodes with the same record count.

Nil values in a hand-built document are written as nothing instead of panicking: a nil element in any slice (a record, a tag, a name, an event, a citation) is skipped, a nil `Header` encodes as an empty one, and a nil `Document` returns `encoder.ErrNilDocument`. The same skip-rather-than-panic rule applies library-wide — see [ADR 0007](docs/decisions/0007-error-transparency.md#nil-values) for the full policy, and the `encoder` package documentation for what the encoder writes for each shape.

Structures whose shape differs by version are written for the output version (issue #740), when a record is encoded from its entity. An association's role is `RELA` for 5.5/5.5.1 output and `ROLE` otherwise, and 5.5 output carries the `TYPE` it requires (`Association.RecordType`, `INDI` when unset); 5.5.1 and 7.0 output drop `RecordType`. An LDS `STAT` is written with its `DATE` (and, for 7.0, `TIME`) from `StatusDate`/`StatusTime`; a `Status` with no `StatusDate` is written alone rather than dropped (5.5.1 and 7.0 require the `DATE`, so set `StatusDate` for valid output), and 5.5 output, which has no `STAT.DATE`, writes `STAT` alone. A `BIRT`, `CHR` or `ADOP` event writes its `FAMC` from `Event.FamilyXRef`, and an `ADOP` event the `ADOP` beneath it from `AdoptedBy`; neither is written on any other event or on a `NO` assertion. A `MediaLink` with no pointer and nothing else is skipped rather than written as a bare `OBJE`; one with no pointer and no `Files` but a title, crop or note is still written, without the `FILE` every 5.x version requires.

Note pointers (`NoteXRefs`, and `MediaObject.SharedNoteXRefs`) are written by what they point at. When the output is GEDCOM 7.0 (`TargetVersion`, or `Header.Version` when no target is set), a pointer to a document `SNOTE` record is written as `SNOTE @X@`; any other pointer -- to a `NOTE` record or to nothing -- stays `NOTE @X@`. A 5.5/5.5.1 output has no `SNOTE`, so every pointer is `NOTE`. This applies only to records encoded from their entities; a decoded record re-encodes from `Record.Tags` and keeps the tag it was read with.

### At-Sign Escaping

A literal `@` in a line value is escaped so it is not read as a pointer, by the
rule of the output version: GEDCOM 7.0 doubles a leading `@` (`@@start`, and the
same at the start of each `CONT` line), GEDCOM 5.5/5.5.1 double every `@`
(`a@@b.com`) except the `@` of an escape such as `@#DJULIAN@`. An unknown output
version takes the 7.0 rule. The encoder escapes every value it writes from a
typed field, so `InlineNotes: ["@I1@"]` is written `NOTE @@I1@` and re-decodes as
the same text rather than as a link to `@I1@`; the decoder undoes the escaping of
`Header.Version` for every typed text field -- the declared version, or for a file
that declares none the detected one, which is also the version the encoder
writes it as. A `CONC` split is measured on the escaped value, so doubling never
pushes a line past `MaxLineLength`, and never falls inside an `@@` pair. Pointer fields (`NoteXRefs`,
`Family.Husband`, `SourceCitation.SourceXRef`, ...) and raw `Tags` are written
and read as they are, so a decoded record re-encodes byte for byte and a `Tags`
value must already be in its wire form. A one-line `NOTE`/`SNOTE` record whose
`Record.Value` still reads as its entity's `Text` keeps that value as written.
`converter.Convert` between 5.5/5.5.1 and 7.0 rewrites every raw text value from
the source rule to the target's (`a@@b` ↔ `a@b`; `@@lead` stays), leaving
pointers and 5.x escape sequences as they are.

For a raw `Tag` value written by hand, `gedcom.EscapeLeadingAt` doubles a
leading `@` (any leading `@`, not only a well-formed pointer) and
`gedcom.UnescapeLeadingAt` reverses it. Do not pass a typed field through
them: the encoder escapes those itself, and the `@` would be doubled twice.

### Round-Trip Encoding

Decode → modify → encode workflow:
- Lossless by default: original tags preserved when present
- Entity conversion: generates tags from typed fields when tags are empty
- All nested structures supported: events, names, citations, addresses, coordinates
- `encoder.SyncTags(doc)` carries typed edits on a decoded document into `Record.Tags` and `Header.Tags`, which the encoder writes verbatim. It applies only the difference between what the typed fields encode to now and what the raw tags decode and encode to, structure by structure: untouched structures keep their raw lines (unmodelled tags and original CONT/CONC split included), so an unmodified document is left line-for-line unchanged; a changed value keeps its unchanged substructures; added and removed structures are inserted (after the structure they follow in the typed fields) and removed; structures of one tag reordered in the typed fields are written in the new order, each with its own raw lines; a line read under a spelling the writer does not use for the output version (`_UID`/`UID`, `RELA`/`ROLE` under `ASSO`, `TYPE`/`MEDI` under `FORM`, `SNOTE`/`NOTE` pointers, `FORM` beside or beneath an inline link's `FILE`) is edited in place under the writer's spelling and removed with its field; a reorder across tags (a `DEAT` moved before a `BIRT`) returns `encoder.ErrSyncReorder`, as an `*encoder.SyncReorderError` naming the record, and changes nothing. Afterwards the tags read back as the typed fields. Header fields carried: `SourceSystem`, `Date`, `Submitter`, `Language`, `Version`, and whether `Encoding` is set (the encoder always writes `CHAR UTF-8`; not carried for 7.0, which has no `CHAR`). The typed fields win: an edit made to `Tags` alone is reverted, so call `decoder.SyncEntities` after editing `Tags` and before making typed edits (`converter.Convert` output already agrees). See [docs/guides/decoding.md](docs/guides/decoding.md#modifying-a-decoded-document)

### Line Continuation (CONT/CONC)

Automatic handling of multiline and long text per GEDCOM specification:

- **CONT (continuation)**: Multiline text automatically split on `\n` into CONT tags
- **CONC (concatenation)**: For GEDCOM 5.5/5.5.1, long lines (>248 bytes) are split between two non-space characters, never inside a UTF-8 character, so readers that trim lines lose no space. GEDCOM 7.0 removed CONC, so 7.0 output (`TargetVersion`, else `Header.Version`) is never split

```go
// Multiline text becomes CONT continuation
note := "Line one\nLine two\nLine three"
// Encodes as:
// 1 NOTE Line one
// 2 CONT Line two
// 2 CONT Line three

// In 5.x, long lines become CONC concatenation (split between non-spaces)
longText := "Very long text exceeding 248 characters..."
// Encodes as:
// 1 NOTE Very long text exceeding... the 248 charac
// 2 CONC ter limit...
```

Configurable via `EncodeOptions`:

| Option | Default | Description |
|--------|---------|-------------|
| `MaxLineLength` | 248 | Maximum value length (bytes) before CONC split; a value is also cut so its whole line, level, XRef and tag included, fits 255 bytes, as the converter cuts it. Applies to the typed fields 5.x continues with CONC (notes, `TEXT`, event and attribute payloads, a source's `TITL`, `AUTH` and `PUBL`, a citation's `PAGE`); `NAME`, `PLAC`, `TYPE` and the like stay on one line; ignored for 7.0 |
| `DisableLineWrap` | false | Disable automatic CONC splitting; implied for 7.0 |

### Inline Repository Support

Sources support both XRef references and inline repository definitions:

```go
// XRef reference to separate repository record
source.RepositoryLinks = []*gedcom.SourceRepositoryLink{{XRef: "@R1@"}}
// Encodes as: 1 REPO @R1@

// Inline repository definition (no separate record needed)
source.RepositoryLinks = []*gedcom.SourceRepositoryLink{{
    Inline: &gedcom.InlineRepository{Name: "State Archives"},
}}
// Encodes as:
// 1 REPO
// 2 NAME State Archives

// Several links, each call number paired with its own media type
source.RepositoryLinks = []*gedcom.SourceRepositoryLink{
    {XRef: "@R1@", CallNumbers: []*gedcom.CallNumber{
        {Value: "MS-1234", MediaType: "MANUSCRIPT"},
        {Value: "MS-1234", MediaType: "FILM"},
    }},
    {XRef: "@R2@"},
}
// Encodes as:
// 1 REPO @R1@
// 2 CALN MS-1234
// 3 MEDI MANUSCRIPT
// 2 CALN MS-1234
// 3 MEDI FILM
// 1 REPO @R2@
```

Useful for sources imported from GEDCOM files where repository names are stored inline rather than as separate records.

## Incremental Parsing

Memory-efficient parsing for very large files with on-demand record access.

### Range-Over-Func Iterators

Modern Go 1.23 range-over-func support for idiomatic streaming:

```go
// Range-over-func pattern (Go 1.23+)
for record, err := range parser.Records(reader) {
    if err != nil {
        return fmt.Errorf("parse error: %w", err)
    }
    fmt.Printf("Record: %s %s\n", record.Type, record.XRef)
}

// Every record carries ByteOffset and ByteLength for indexing

// LazyParser also supports range-over-func
lp := parser.NewLazyParser(file)
for record, err := range lp.AllRecords() {
    if err != nil {
        return err
    }
    // process record
}
```

| Function | Description |
|----------|-------------|
| `Records(r)` | Iterate records from reader using range-over-func |
| `LazyParser.Records()` | Iterate from current position |
| `LazyParser.AllRecords()` | Iterate all records from beginning |
| `LazyParser.RecordsFrom(offset)` | Iterate from specific byte offset |

**Benefits**:
- Clean, idiomatic Go 1.23 syntax
- Early termination with `break` stops iteration
- Error handling via second return value
- Zero overhead compared to classic iterator

The classic iterator API (`RecordIterator.Next()/Record()/Err()`) remains available
for backward compatibility.

### Record Iterator (Classic API)

Stream records one at a time without loading all into memory:

```go
// Iterate records with minimal memory
it := parser.NewRecordIterator(reader)
for it.Next() {
    rec := it.Record()
    fmt.Printf("Record: %s %s\n", rec.XRef, rec.Type)
    // Process rec.Lines...
}
if err := it.Err(); err != nil {
    log.Fatal(err)
}
```

| Field | Description |
|-------|-------------|
| `RawRecord.XRef` | Cross-reference ID (e.g., "@I1@") |
| `RawRecord.Type` | Record type tag (INDI, FAM, SOUR, etc.) |
| `RawRecord.Lines` | All parsed lines for this record |
| `RawRecord.ByteOffset` | Starting byte position: absolute in the file for `LazyParser` iterators, relative to the start of the reader for `Records`/`NewRecordIterator` |
| `RawRecord.ByteLength` | Total bytes for this record |

`parser.RecordsWithOffset(r)` and `parser.NewRecordIteratorWithOffset(r)` are deprecated: they yield the same records with the same `ByteOffset` and `ByteLength` as `Records` and `NewRecordIterator`, and differ only in reporting an over-long line as `parser.ErrLineTooLong` rather than `bufio.ErrTooLong` (see the [Exported-Name Review](docs/governance/policies/api-stability.md#exported-name-review)).

### Typed Records

`parser.Records`, `RecordIterator` and `LazyParser` yield `*parser.RawRecord`:
raw lines, with no typed entity. `decoder.DecodeRecord` turns one into the
`*gedcom.Record` `decoder.Decode` would give it — same `Entity`, `Tags` and
fields — without building a `Document`:

```go
// ver is the version the header declares: version.DeclaredVersion(head.Lines)
raw, err := lp.FindRecord("@I1@")
if err != nil {
    return err
}
record, err := decoder.DecodeRecord(raw, ver, nil)
if err != nil {
    return err
}
person, _ := record.GetIndividual()
```

| Behaviour | Detail |
|-----------|--------|
| Version | The declared version decides the identifier grammar and `@@` unescaping; `""` reads text by the 5.5 rule |
| Options | `StrictMode` and `Context` only; lenient mode clamps level jumps as `Decode` does, on a copy |
| HEAD / TRLR | A `Record` of that `Type` with its `Tags` and no `Entity` |
| Errors | Nil or empty record, or a first line that is not level 0 |
| Diagnostics | Not reported; use `DecodeWithDiagnostics` for those |

### Lenient Streaming with Diagnostics

`parser.Records` stops at the first line it cannot parse, and `DecodeRecord`
reports no diagnostics. `decoder.DecodeStream` reads a file one record at a
time as `DecodeWithDiagnostics` reads it whole: a malformed line becomes a
diagnostic with its line number and reading goes on. Each `StreamItem` holds a
typed record, the diagnostics for it, and on the `HEAD` the decoded `Header`
(encoding from `CHAR`, declared version). It reports the same findings as the
batch decoder, including duplicate XRefs, which it finds by holding every XRef
seen so far. See [Decoding](docs/guides/decoding.md#api-summary).

```go
for item, err := range decoder.DecodeStream(r, nil) {
    if err != nil {
        return err
    }
    for _, d := range item.Diagnostics {
        log.Print(d)
    }
}
```

Costs are in [the performance guide](docs/guides/performance.md#typed-streaming-decoderdecoderecord).

### Record Index

Build an index for O(1) random access by cross-reference ID:

```go
// Build index (one-time O(n) scan)
index, err := parser.BuildIndex(file)

// O(1) lookup
entry, found := index.Lookup("@I1@")
if found {
    fmt.Printf("Record at byte %d\n", entry.ByteOffset)
}

// Records without an XRef (HEAD, TRLR) are looked up by type
head, found := index.LookupByType("HEAD")

// Persist index for faster subsequent access
index.Save(indexFile)

// Load pre-built index (skip O(n) scan)
index, _ = parser.LoadIndex(indexFile)
```

### Lazy Parser

Combines iteration and indexed random access:

```go
// Create lazy parser
lp := parser.NewLazyParser(file)  // file must be io.ReadSeeker

// Build or load index
lp.BuildIndex()  // Or: lp.LoadIndex(indexReader)

// Random access by XRef - O(1) after indexing
rec, err := lp.FindRecord("@I1@")

// Access special records by type
header, _ := lp.FindRecordByType("HEAD")
trailer, _ := lp.FindRecordByType("TRLR")

// Stream all records
it, err := lp.IterateAll()
if err != nil {
    log.Fatal(err)
}
for it.Next() {
    rec := it.Record()
    // Process...
}

// Save index for next time
lp.SaveIndex(indexWriter)
```

Additional LazyParser methods:

| Method | Return Type | Description |
|--------|-------------|-------------|
| `HasIndex()` | `bool` | Returns true if index is loaded |
| `Index()` | `*RecordIndex` | Returns the current RecordIndex |
| `RecordCount()` | `int` | Total indexed records |
| `XRefs()` | `[]string` | List of all indexed cross-references |
| `IterateFrom(offset)` | `*RecordIterator` | Resume iteration from byte offset |

`LazyParser` reads raw bytes, so it skips a UTF-8 BOM at the start of the file itself; offsets stay absolute, so a BOM-prefixed file's HEAD record starts at byte 3. `Records`, `RecordIterator`, `RecordsWithOffset`, `Parser.Parse` and `Parser.ParseWithOptions` skip one at the start of their reader the same way. Other encodings (ANSEL, UTF-16) need the decoder or `charset.NewReader`, which `LazyParser` cannot use because it needs to seek.

**Use Cases**:
- Quick validation of file structure without full parse
- Finding specific individuals by ID in large files
- Extracting metadata without loading entire document
- Memory-constrained environments

**Memory**: O(index entries) for indexed access, O(1) per record during iteration.

### Line Parser (Low-Level API)

`parser.Parser` turns input into `[]*parser.Line` with no records, entities or
version handling; the decoder is built on it.

```go
p := parser.NewParser()

// Strict: stops at the first malformed line with a *parser.ParseError
lines, err := p.Parse(reader)

// One line at a time
line, err := p.ParseLine("1 NAME John /Smith/")

// Lenient: collect syntax errors and keep going
p.Reset()
lines, parseErrors, fatalErr := p.ParseWithOptions(reader, &parser.ParseOptions{
    Lenient:   true,
    MaxErrors: 100, // 0 collects every error
})
```

| `ParseOptions` field | Description |
|----------------------|-------------|
| `Lenient` | Collect line errors in `parseErrors` and continue; false fails on the first error |
| `MaxErrors` | Stop collecting (but keep parsing) after this many errors; 0 is unlimited |
| `TolerateOnly` | Tolerate only errors matching this one with `errors.Is` (such as `parser.ErrXRefContainsSpace`); the first other error is collected and parsing stops, with a nil fatal error |
| `Filter` | A `parser.ErrorFilter` whose `KeepError(pe, text)` decides, per line error and before `MaxErrors`, whether it is collected; `text` is the whole rejected line |

`fatalErr` is for unrecoverable failures such as I/O errors. A line recovered
from a reported error (a spaced or unterminated XRef) is returned in `lines`
alongside its error, so an error does not mean its line is missing. `Reset()`
clears the parser's state for reuse.

## Performance

- Benchmark coverage across parser, decoder, encoder, and validator hot paths.
  Run `make bench` to reproduce figures on your own hardware — absolute numbers
  are hardware- and warmup-dependent, so they are not quoted here.

## API Design

- Clean, idiomatic Go API
- Comprehensive godoc documentation
- Example code for common use cases
- Single dependency: `golang.org/x/text` (Go's extended standard library) for encoding transforms; no third-party dependencies

### Record Lookup

O(1) lookup by cross-reference ID for all record types:

| Method | Return Type | Description |
|--------|-------------|-------------|
| `GetRecord(xref)` | `*Record` | Generic record lookup |
| `GetIndividual(xref)` | `*Individual` | Individual lookup |
| `GetFamily(xref)` | `*Family` | Family lookup |
| `GetSource(xref)` | `*Source` | Source lookup |
| `GetRepository(xref)` | `*Repository` | Repository lookup |
| `GetSubmitter(xref)` | `*Submitter` | Submitter lookup |
| `GetSubmission(xref)` | `*Submission` | Submission lookup |
| `GetNote(xref)` | `*Note` | Note lookup |
| `GetMediaObject(xref)` | `*MediaObject` | Media object lookup |
| `GetSharedNote(xref)` | `*SharedNote` | Shared note lookup (GEDCOM 7.0) |

All methods return `nil` if the record is not found (consistent with Go map behavior).

### Collection Accessors

| Method | Return Type | Description |
|--------|-------------|-------------|
| `Individuals()` | `[]*Individual` | All individuals |
| `Families()` | `[]*Family` | All families |
| `Sources()` | `[]*Source` | All sources |
| `Repositories()` | `[]*Repository` | All repositories |
| `Submitters()` | `[]*Submitter` | All submitters |
| `Submissions()` | `[]*Submission` | All submissions |
| `Notes()` | `[]*Note` | All notes |
| `MediaObjects()` | `[]*MediaObject` | All media objects |
| `SharedNotes()` | `[]*SharedNote` | All shared notes (GEDCOM 7.0) |

### Relationship Traversal

Navigate family relationships with convenience methods that eliminate manual cross-reference resolution:

**Individual Methods:**

| Method | Return Type | Description |
|--------|-------------|-------------|
| `Parents(doc)` | `[]*Individual` | Parents from FAMC families |
| `Spouses(doc)` | `[]*Individual` | Spouses from FAMS families (handles remarriage) |
| `Children(doc)` | `[]*Individual` | Children from all FAMS families |
| `FamiliesAsChild(doc)` | `[]*Family` | Families where individual is a child |
| `FamiliesAsSpouse(doc)` | `[]*Family` | Families where individual is a spouse |
| `ParentLinks(doc)` | `[]ParentLink` | Parents with the linking family and the child's `Pedigree` (birth, adopted, ...) |
| `Siblings(doc)` | `[]Sibling` | Full siblings (same FAMC family), then half siblings (a parent's other families), each with `Family`, `Half`, the shared `Parent` of a half sibling, and `Pedigree`, the individual's own link to that parent (or family), empty for birth, so a step-parent's child is told from a blood half sibling |
| `IsSpouseIn(fam)` | `bool` | Individual has a `FAMS` to the family and the family names them as `HUSB` or `WIFE` |
| `IsChildIn(fam)` | `bool` | Individual has a `FAMC` to the family and the family names them as `CHIL` |

**Family Methods:**

| Method | Return Type | Description |
|--------|-------------|-------------|
| `HusbandIndividual(doc)` | `*Individual` | Husband of the family |
| `WifeIndividual(doc)` | `*Individual` | Wife of the family |
| `ChildrenIndividuals(doc)` | `[]*Individual` | Children in GEDCOM order |
| `AllMembers(doc)` | `[]*Individual` | Husband, wife, and children |

All methods:
- Take `*Document` for O(1) cross-reference lookup
- Return `nil` or empty slice for missing/invalid references (never error)
- Preserve order from GEDCOM file
- Follow one rule for family links: a link counts only when both sides record
  it, the individual's `FAMS` or `FAMC` and the family's `HUSB`, `WIFE` or
  `CHIL`. A link only one side records is ignored, here, in the graph
  traversals and in the validator's date checks, and the validator reports it
  ([`UNRECIPROCATED_*`](#enhanced-data-validation)).
  `Individual.IsSpouseIn(fam)` and `IsChildIn(fam)` are the rule

```go
// Navigate from individual to relatives
person := doc.GetIndividual("@I1@")
for _, parent := range person.Parents(doc) {
    fmt.Println(parent.FullName())
}
for _, spouse := range person.Spouses(doc) {
    fmt.Println(spouse.FullName())
}
for _, child := range person.Children(doc) {
    fmt.Println(child.FullName())
}

// Navigate from family to members
family := doc.GetFamily("@F1@")
husband := family.HusbandIndividual(doc)
wife := family.WifeIndividual(doc)
children := family.ChildrenIndividuals(doc)
```

### Event and Date Access

Convenience methods for accessing names, parsed events and dates on individuals.
All are safe on a nil receiver and on nil slice entries; use `Name()` or
`FullName()` instead of indexing `Names[0]`, which panics on a nameless
individual:

| Method | Return Type | Description |
|--------|-------------|-------------|
| `Name()` | `*PersonalName` | First name (nil if none) |
| `FullName()` | `string` | `Full` of the first name (`""` if none) |
| `BirthEvent()` | `*Event` | First birth event (nil if none) |
| `DeathEvent()` | `*Event` | First death event (nil if none) |
| `BirthDate()` | `*Date` | Parsed birth date (nil if no event or no date) |
| `DeathDate()` | `*Date` | Parsed death date (nil if no event or no date) |
| `BirthPlace()` | `string` | Birth place name (`""` if no event or no place) |
| `DeathPlace()` | `string` | Death place name (`""` if no event or no place) |
| `EventOf(eventType)` | `*Event` | First event of that type (nil if none) |
| `AttributeOf(attributeType)` | `*Attribute` | First attribute of that type (nil if none) |
| `OccurredEvents()` | `[]*Event` | Events that happened: `Events` without negative assertions or nil entries (also on `Family`) |
| `NegativeAssertions()` | `[]*Event` | GEDCOM 7.0 `NO <EVENT>` assertions only (also on `Family`) |
| `Family.MarriageEvent()` | `*Event` | First marriage event of a family (nil if none) |

The event accessors skip GEDCOM 7.0 negative assertions: a `NO DEAT` is not a death, so `DeathEvent()` never returns one. See [Negative Assertions (NO)](#negative-assertions-no).

```go
// Access birth and death events directly
person := doc.GetIndividual("@I1@")
if birth := person.BirthEvent(); birth != nil {
    fmt.Printf("Born: %s at %s\n", birth.Date, birth.PlaceName())
}
if death := person.DeathEvent(); death != nil {
    fmt.Printf("Died: %s\n", death.Date)
}

// Access parsed dates for calculations
if birthDate := person.BirthDate(); birthDate != nil {
    fmt.Printf("Birth year: %d\n", birthDate.Year)
}
```

### Record Type Helpers

Convenience methods on `Record` for type checking and casting:

| Method | Return Type | Description |
|--------|-------------|-------------|
| `IsIndividual()` | `bool` | True if record contains an Individual |
| `IsFamily()` | `bool` | True if record contains a Family |
| `IsSource()` | `bool` | True if record contains a Source |
| `IsSharedNote()` | `bool` | True if record contains a SharedNote |
| `GetIndividual()` | `(*Individual, bool)` | Type assertion (`(nil, false)` if wrong type or a typed-nil entity) |
| `GetFamily()` | `(*Family, bool)` | Type assertion (`(nil, false)` if wrong type or a typed-nil entity) |
| `GetSource()` | `(*Source, bool)` | Type assertion (`(nil, false)` if wrong type or a typed-nil entity) |
| `GetRepository()` | `(*Repository, bool)` | Type assertion (`(nil, false)` if wrong type or a typed-nil entity) |
| `GetSubmitter()` | `(*Submitter, bool)` | Type assertion (`(nil, false)` if wrong type or a typed-nil entity) |
| `GetSubmission()` | `(*Submission, bool)` | Type assertion (`(nil, false)` if wrong type or a typed-nil entity) |
| `GetNote()` | `(*Note, bool)` | Type assertion (`(nil, false)` if wrong type or a typed-nil entity) |
| `GetMediaObject()` | `(*MediaObject, bool)` | Type assertion (`(nil, false)` if wrong type or a typed-nil entity) |
| `GetSharedNote()` | `(*SharedNote, bool)` | Type assertion (`(nil, false)` if wrong type or a typed-nil entity) |

All thirteen are nil-receiver safe: on a nil `*Record` every `Is*` returns `false` and every `Get*` returns `(nil, false)`. See [ADR 0007](docs/decisions/0007-error-transparency.md#nil-values).

```go
for _, record := range doc.Records {
    if indi, ok := record.GetIndividual(); ok {
        fmt.Printf("Individual: %s\n", indi.XRef)
    }
}
```

## Testing

- Per-package test coverage floor of ≥85% enforced in CI (currently ~96% measured; run `make test-coverage`)
- Multi-platform CI (Linux, macOS, Windows)
- Multi-version Go testing (the `go.mod` floor and the two most recent Go releases)
- Benchmark regression testing
- Real-world GEDCOM file testing

### Round-Trip Test Helper

The `gedcom/testing` package provides helpers to verify encode/decode cycles preserve data:

```go
import gedcomtesting "github.com/cacack/gedcom-go/v3/gedcom/testing"

func TestMyGEDCOM(t *testing.T) {
    data, _ := os.ReadFile("family.ged")
    gedcomtesting.AssertRoundTrip(t, data)
}
```

For programmatic use:

```go
report, err := gedcomtesting.CheckRoundTrip(file)
if !report.Equal {
    fmt.Println(report.String())
}
```

**Fidelity Contract** - what is preserved:
- All tags, values, and hierarchical structure
- Unknown/vendor tags
- XRef identifiers
- Record and tag order
- The header: `Header.Tags` is compared like a record's tags, since the encoder writes a decoded header from them
- `CONC`/`CONT` lines, which are raw tags like any other: a line split differently is reported as a difference

**What may change** (not compared):
- Line numbers
- Byte-level formatting (line endings, indentation)
- The declared charset: the encoder always writes UTF-8, so `HEAD.CHAR` is expected to come back as `UTF-8`, and any other value is a difference

Both decodes are strict, so a malformed line is returned as an error instead of being recovered and compared with itself.
