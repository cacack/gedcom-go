# Vendor Extensions

Genealogy platforms extend GEDCOM with proprietary, underscore-prefixed tags
(e.g. `_APID`, `_FSFTID`) that carry information the base specification has no
field for. This document is the single reference for how gedcom-go handles those
extensions: which tags are parsed into typed Go fields, which are preserved
as-is, and how to validate them.

For the broader "which vendors are supported and how" picture, see
[compatibility](../governance/policies/compatibility.md). For the exhaustive feature list, see
[FEATURES.md](../../FEATURES.md).

## Two ways extensions are handled

gedcom-go follows a **lossless** principle (one of the project's two
non-negotiable guarantees — see [constitution](../../CONSTITUTION.md)): no data is ever dropped
on decode/encode. Vendor extensions are handled in one of two ways:

1. **Typed accessors** — A handful of high-value, widely-used tags are parsed
   into dedicated Go fields with helper methods (e.g. `_APID` →
   `SourceCitation.AncestryAPID`). These give you structured, convenient access.
2. **Preserved raw tags** — Every other custom tag is retained verbatim in the
   `Tags []*gedcom.Tag` slice on the entity it belongs to. Nothing is lost; the
   data is just not promoted to a typed field.

Both paths round-trip: a decode followed by an encode reproduces the vendor tags.

### The raw `Tags` escape hatch

Any tag without a typed accessor is available on the owning entity's `Tags`
field. `Tags` is a flat slice in file order; a tag's subordinates are the tags
that follow it at a deeper `Level`:

```go
type Tag struct {
    Level      int
    Tag        string // e.g. "_MILT", "_HASH"
    Value      string
    XRef       string // e.g. "@I1@", if any
    LineNumber int
}
```

Example — reading a tag that has no typed field (FamilySearch `_HASH`):

```go
for _, t := range indi.Tags {
    if t.Tag == "_HASH" {
        fmt.Println("change-detection checksum:", t.Value)
    }
}
```

A source citation keeps its own untyped extension subtags in
`SourceCitation.Tags`, each with its subordinate lines, at levels relative to
the citation (its `SOUR` line is level 0). `_APID` is not among them, since it
has a typed field. The encoder writes them after the citation's typed lines,
re-levelled under `SOUR`, so an application's `_RESN` on a citation survives
export and re-import. On a decoded document, `Record.Tags` is still what the
encoder writes, so an edit made through `SourceCitation.Tags` reaches the
output after `encoder.SyncTags`:

```go
for _, cite := range event.SourceCitations {
    for _, t := range cite.Tags {
        if t.Level == 1 && t.Tag == "_RESN" {
            fmt.Println("citation restriction:", t.Value)
        }
    }
}
```

Extension subtags under a citation's `DATA`, such as the `_WWW` link
Ancestry writes there, are kept the same way in `SourceCitationData.Tags`,
at levels relative to `DATA` (its `DATA` line is level 0), and written back
under `DATA` after its `DATE` and `TEXT`:

```go
if cite.Data != nil {
    for _, t := range cite.Data.Tags {
        if t.Level == 1 && t.Tag == "_WWW" {
            fmt.Println("record link:", t.Value)
        }
    }
}
```

Events and attributes keep theirs the same way, in `Event.Tags` and
`Attribute.Tags`, at levels relative to the event or attribute line (`_UID`
is not among them, since `UIDs` types it), written back after the typed lines.
A family's `CHIL` line keeps its extension subtags other than `_FREL` and
`_MREL` in `Family.ChildExtensions`, one `ChildExtension` per `CHIL` that has
any, naming the child by `XRef` and holding the subtags at levels relative to
`CHIL`. The encoder writes each under the first `CHIL` of that child not
already given one, after its `_FREL` and `_MREL`:

```go
for _, e := range indi.Events {
    for _, t := range e.Tags {
        if t.Level == 1 && t.Tag == "_XYZ" {
            fmt.Println(e.Type, "extension:", t.Value)
        }
    }
}
for _, ext := range fam.ChildExtensions {
    fmt.Println(ext.XRef, "has", len(ext.Tags), "extension lines")
}
```

Extension subtags under a citation's `EVEN`, a `TEXT` and an `ADDR` are kept
at levels relative to that line, on the structure that owns it, so that
`SourceCitationEvent`, `SourceText` and `Address` stay comparable with `==`:

| Under | Field |
|-------|-------|
| citation `EVEN` | `SourceCitation.EventTags` |
| citation `DATA.TEXT` | `SourceCitationData.TextTags[i]`, for `Text[i]` |
| source record `TEXT` | `Source.TextTags` |
| `ADDR` | `AddressTags` on the `Event`, `Attribute`, `Repository` or `Submitter` |

The other substructures whose types are not comparable hold theirs in their
own `Tags`, at levels relative to their line, and a family's spouse pointers
and a file's `FORM` on their owner:

| Under | Field |
|-------|-------|
| `NAME` | `PersonalName.Tags` (`_MARNM` is `MarriedName`, not among them) |
| `FAMC`, `FAMS` | `FamilyLink.Tags` |
| `ASSO` | `Association.Tags` |
| `PLAC` | `PlaceDetail.Tags` |
| an inline `NOTE` | `InlineNoteDetail.Tags` |
| `OBJE` link | `MediaLink.Tags` |
| `FILE` | `MediaFile.Tags` |
| `FILE.FORM` (Ancestry's `_MTYPE`, `_SIZE`) | `MediaFile.FormTags` |
| `BAPL`, `CONL`, `ENDL`, `INIL`, `SLGC`, `SLGS` | `LDSOrdinance.Tags` |
| `CHAN`, `CREA` | `ChangeDate.Tags` |
| source record `DATA` | `SourceData.Tags` |
| source record `REPO` | `SourceRepositoryLink.Tags` |
| family `HUSB`, `WIFE` (Legacy's `_PREF`) | `Family.HusbandTags`, `Family.WifeTags` |
| 5.5 media record `BLOB` | `MediaObject.BlobTags` |

Those under a payload a structure holds as a string sit in a field beside
the payload, at levels relative to that payload's line:

| Under | Field |
|-------|-------|
| `DATE` | `DateTags` on the `Event` (a 7.0 `NO`'s too), `Attribute`, `LDSOrdinance`, `SourceCitationData` and `ChangeDate` |
| `AGE`, `SDATE` | `AgeTags`, `SortDateTags` on the `Event` or `Attribute` |
| a family event's `HUSB`, `WIFE` and their `AGE` | `HusbandTags`, `HusbandAgeTags`, `WifeTags`, `WifeAgeTags` on the `Event` or `Attribute` |
| an event's `FAMC` and its `ADOP` | `Event.FamilyXRefTags`, `Event.AdoptedByTags` |
| `NAME.TYPE` | `PersonalName.TypeTags` |
| `FAMC.PEDI`, `FAMC.STAT` | `FamilyLink.PedigreeTags`, `FamilyLink.StatusTags` |
| `ASSO.ROLE` (`RELA`) | `Association.RoleTags` |
| a citation's `EVEN.ROLE` | `SourceCitation.EventRoleTags` |
| an ordinance's `STAT` and `STAT.DATE` | `LDSOrdinance.StatusTags`, `LDSOrdinance.StatusDateTags` |
| `FILE.FORM.MEDI` (5.5.1 `FORM.TYPE`) | `MediaFile.MediaTypeTags` |
| source record `TITL`, `AUTH`, `PUBL` | `Source.TitleTags`, `Source.AuthorTags`, `Source.PublicationTags` |

A structure whose type is comparable with `==` has no `Tags` of its own,
since a slice there would end its comparability. Its owner holds its
extension subtags in a field named after the slice and index-aligned with it
(`RefNumberTags[i]` belongs to `RefNumbers[i]`), each entry at levels
relative to the element's line and nil when the element has none; a single
`MAP` or `CROP` has a plain field:

| Under | Field |
|-------|-------|
| `REFN`, `EXID` | `RefNumberTags`, `ExternalIDTags` on each record type that has them, and `PlaceDetail.ExternalIDTags` |
| `ALIA` | `Individual.AliasTags` |
| a name's `TRAN`, `FONE`, `ROMN` | `PersonalName.TransliterationTags`, `PhoneticTags`, `RomanizedTags` |
| a place's `TRAN`, `FONE`, `ROMN` | `PlaceDetail.TranslationTags`, `PhoneticTags`, `RomanizedTags` |
| a place's `MAP` | `PlaceDetail.CoordinatesTags` |
| a shared or inline note's `TRAN` | `SharedNote.TranslationTags`, `InlineNoteDetail.TranslationTags` |
| a file's `TRAN` | `MediaFile.TranslationTags` |
| a media link's `CROP` | `MediaLink.CropTags` |
| source record `DATA.EVEN` and its `DATE` | `SourceData.EventTags`, `SourceData.EventDateTags` |
| source record `REPO.CALN` and its `MEDI` | `SourceRepositoryLink.CallNumberTags`, `CallNumberMediaTypeTags` |
| a 5.x inline citation's `TEXT` (outside `DATA`), held as a string | `SourceCitation.TextTags` |

Keep a holder in step with its slice when removing or reordering elements:
the encoder writes entry `i` beneath element `i` and never past the end of
the slice, and the validator reports a holder longer than its slice as
`UNPAIRED_TAGS` (a citation's `TextTags` as `UNPAIRED_TEXT_TAGS`).

The encoder writes each after the typed lines of its parent, and only
beneath a line it writes. A few typed structures do not hold theirs: a 5.5
`NOTE` pointer and a payload that has no standard substructure (an event's
`TYPE`, `CAUS` or `AGNC`, for instance). Those survive in `Record.Tags`, but
not when a record is written from its entity. `TestSpecPaths` lists the
first under [#1110](https://github.com/cacack/gedcom-go/issues/1110).

## Vendor detection

The originating software is detected from the header's `HEAD.SOUR` subtree and
exposed on `Document.Vendor`:

```go
doc, _ := decoder.Decode(file)

switch doc.Vendor {
case gedcom.VendorAncestry:
    // handle Ancestry extensions
case gedcom.VendorFamilySearch:
    // handle FamilySearch extensions
}

fmt.Println(doc.Vendor.String())  // "ancestry", "familysearch", ... or "unknown"
fmt.Println(doc.Vendor.IsKnown()) // false for VendorUnknown
```

`gedcom.DetectVendorFromHeader` (which the decoder calls) tries `HEAD.SOUR`,
then `HEAD.SOUR.NAME`, then `HEAD.SOUR.CORP`, and returns the first vendor
found; `gedcom.DetectVendor` matches one string. A name matches anywhere in the
value once case, spaces and punctuation are dropped (`Family Tree Maker`,
`FamilyTreeMaker` and `FAMILY_TREE_MAKER` are all `familytreemaker`); a short
code such as `FTM` matches only as a whole word. Rules are checked in table
order. Unrecognized sources return `VendorUnknown` — never an error.

| Constant | Matches (case, spacing and punctuation ignored) | Real exports in `testdata/` |
|----------|------------------------------------------------|-----------------------------|
| `VendorAncestry` | `ancestry`, `familytreemaker`, word `FTM` | Ancestry.com Family Trees, Family Tree Maker (`SOUR FTM`) |
| `VendorFamilySearch` | `familysearch` | |
| `VendorRootsMagic` | `rootsmagic` | RootsMagic |
| `VendorLegacy` | `legacy` | Legacy |
| `VendorGramps` | `gramps` | Gramps |
| `VendorMyHeritage` | `myheritage`; `HEAD.SOUR._RTLSAVE` when nothing else matches | `MYHERITAGE`, Family Tree Builder 8 (empty `SOUR`) |
| `VendorPAF` | `personalancestralfile`, word `PAF` | `PAF`, `PAF 2.2` |
| `VendorAncestris` | `ancestris` | `ANCESTRIS` |
| `VendorHeredis` | `heredis` | `HEREDIS 14 PC` |
| `VendorFamilyHistorian` | `familyhistorian` | `FAMILY_HISTORIAN` |
| `VendorBrothersKeeper` | `broskeep`, `brotherskeeper` | `BROSKEEP` |
| `VendorTMG` | `mastergenealogist`, word `TMG` | `TMG 1.2a` |
| `VendorFamilyOrigins` | `familyorigins` | `FamilyOrigins` |
| `VendorEasyTree` | `easytree` | `EasyTree` |
| `VendorGEDitCOM` | `geditcom` | `GEDitCOM` |
| `VendorWebtrees` | `webtrees` | `webtrees` |
| `VendorGeneanet` | `geneanet` | `Geneanet` |
| `VendorMyRoots` | `myroots` | `My_Roots` |
| `VendorWebTreePrint` | `webtreeprint` | `webtreeprint.com` |
| `VendorReunion` | `reunion` | `Reunion` |
| `VendorMacFamilyTree` | `macfamilytree`, `syniumfamilytree` | `SyniumFamilyTree` |

> **Note:** Some vendors do not claim authorship in `HEAD.SOUR`. FamilySearch,
> for example, preserves the *original* authoring system, so a FamilySearch
> export may report a different (or unknown) vendor. Its extensions are still
> parsed and preserved regardless of detection.

## Ancestry.com

| Tag | Location | Access |
|-----|----------|--------|
| `_APID` | source citation | **typed:** `SourceCitation.AncestryAPID` |
| `_WWW` | source citation `DATA` | raw `SourceCitationData.Tags` |
| `_TREE` | header (`HEAD.SOUR`) | **typed:** `Header.AncestryTreeID` |
| `_FREL`, `_MREL` | family `CHIL` | **typed:** `Family.ChildLinks` (see [`_FREL` / `_MREL`](#_frel--_mrel--child-relationships)) |
| `_MILT` | individual | raw `Tags` (validated by registry) |
| `_DEST` | individual, emigration/immigration event | raw `Tags` (validated by registry) |
| `_PRIM` | media object | raw `Tags` (validated by registry, Y/N) |
| `_PHOTO` | individual | raw `Tags` (validated by registry) |

### `_APID` — Ancestry Permanent ID

The `_APID` is Ancestry's stable identifier for an attached record, distinct
from the `SOUR` cross-reference (which can change between exports). It appears on
source citations and has the form `1,DATABASE::RECORD` (the `1,` prefix is a
type indicator). gedcom-go parses it into an `AncestryAPID` and can reconstruct
the original record URL:

```go
type AncestryAPID struct {
    Raw      string // original value, e.g. "1,7602::2771226"
    Database string // "7602"
    Record   string // "2771226"
}
```

```go
// Source citations live on individuals, events, attributes, and associations.
indi := doc.GetIndividual("@I1@")
for _, ev := range indi.Events {
    for _, cite := range ev.SourceCitations {
        if cite.AncestryAPID != nil {
            fmt.Println(cite.AncestryAPID.Database) // "7602"
            fmt.Println(cite.AncestryAPID.Record)   // "2771226"
            fmt.Println(cite.AncestryAPID.URL())    // https://www.ancestry.com/discoveryui-content/view/2771226:7602
        }
    }
}
```

You can also parse an APID string directly with `gedcom.ParseAPID`, which
returns `nil` for unparseable input.

> `_APID` tags only appear when records are attached to individuals in the
> source tree, not in basic exports.

### `_TREE` — tree reference

Found under `HEAD.SOUR`, identifying the originating Ancestry tree:

```go
fmt.Println(doc.Header.AncestryTreeID) // "12345678"
```

## FamilySearch

| Tag | Location | Access |
|-----|----------|--------|
| `_FSFTID` | individual | **typed:** `Individual.FamilySearchID` |
| `EXID` | most records, place | **typed:** `ExternalIDs` (GEDCOM 7.0) |
| `_FSORD` | individual | raw `Tags` (validated by registry) |
| `_FSTAG` | any | raw `Tags` (validated by registry) |
| `_HASH`, `_LHASH` | individual | raw `Tags` (change-detection checksums) |

### `_FSFTID` — FamilySearch Family Tree ID

The stable person identifier in the FamilySearch shared tree (e.g. `KWCJ-QN7`):

```go
if indi.FamilySearchID != "" {
    fmt.Println(indi.FamilySearchID)    // "KWCJ-QN7"
    fmt.Println(indi.FamilySearchURL()) // https://www.familysearch.org/tree/person/details/KWCJ-QN7
}
```

`FamilySearchID` is the logical identifier. If an id begins with `@` (e.g. an
EXID downgraded to `_FSFTID`), the raw tag value on disk is escaped as `@@…` so
it is not misread as an XRef pointer; the decoder unescapes it like any typed
text (see [At-Sign Escaping](../../FEATURES.md#at-sign-escaping)), so
`FamilySearchID` always holds the unescaped value.

### `_HASH` / `_LHASH`

FamilySearch emits per-record change-detection checksums. These have no typed
field but are preserved in raw `Tags` (see the escape-hatch example above).

## MyHeritage

MyHeritage exports are detected (`VendorMyHeritage`) and preserved losslessly.
Apart from `_UID` and `_MARNM` (below), none of its extensions have typed
accessors; all are reachable via raw `Tags` (records) and `Header.Tags` (header).

| Tag | Location | Notes |
|-----|----------|-------|
| `_UID` | individual, family, event | **typed:** `UIDs` (see [`_UID`](#_uid--record-and-event-identifiers)) |
| `_MARNM` | individual `NAME` | **typed:** `PersonalName.MarriedName` (see [`_MARNM`](#_marnm--married-names)) |
| `RIN` | individual | per-record identifier, preserved in raw `Tags` |
| `_RTLSAVE`, `_PROJECT_GUID`, `_EXPORTED_FROM_SITE_ID` | header | preserved in `Header.Tags` |

> **Behavioral note:** MyHeritage exports omit `REPO` (repository) records, so a
> decoded MyHeritage document typically has zero repositories. This reflects the
> source file, not a gedcom-go limitation.

## RootsMagic

Detected (`VendorRootsMagic`) and preserved. Its tags are covered by the
validation registry; apart from `_UID` (below), none have typed accessors.

| Tag | Location | Notes |
|-----|----------|-------|
| `_UID` | individual | **typed:** `Individual.UIDs` (see [`_UID`](#_uid--record-and-event-identifiers)) |
| `_PRIM` | any | primary indicator (Y/N) — more permissive than Ancestry's `_PRIM` |
| `_SDATE` | any | sort date, separate from the display date |
| `_TMPLT` | source | source-template reference |

## Other vendors

Gramps, Legacy Family Tree, Heredis, Family Historian, Family Tree Maker and
the other vendors in the [detection table](#vendor-detection) are parsed and
their custom tags preserved losslessly via raw `Tags`. Exports from software
that detection does not recognize fall through to `VendorUnknown` but are still
fully preserved. Legacy's `_FREL`/`_MREL` are typed, as for Family Tree Maker
(see [`_FREL` / `_MREL`](#_frel--_mrel--child-relationships)). See [compatibility](../governance/policies/compatibility.md) for the per-vendor support
matrix and tested fixtures.

## `_UID` — record and event identifiers

`_UID` is the most common extension tag in the test corpus: 19,242 occurrences
across exports from MyHeritage Family Tree Builder, MyHeritage web, PAF,
RootsMagic, Legacy Family Tree and Family Historian. It carries a stable
per-record (and, for MyHeritage, per-event) identifier, which is exactly what
GEDCOM 7.0 standardised as `UID`. The library treats the two as one
identifier under two spellings:

- **Decoding** fills `UIDs` from either tag on `Individual`, `Family`,
  `Source`, `MediaObject`, `Repository`, `Submitter`, `Note`, `SharedNote`,
  `Event` and `Attribute`, in file order. The raw `_UID` tag stays in `Tags`.
- **Encoding** a record from its entity writes `UIDs` as `_UID` when the
  output version is 5.5 or 5.5.1, and as `UID` for 7.0 (or when the version is
  unknown). `Document.MinimumVersion` therefore does not count UIDs as a 7.0
  feature.
- **Converting** renames the tag in `Record.Tags` in both directions: `_UID`
  becomes `UID` on an upgrade to 7.0 wherever 7.0 defines `UID` (level 1 of a
  record, level 2 under an event or attribute), and `UID` becomes `_UID` at
  any level on a downgrade, each reported as a `Normalized` note under a
  `UID_FROM_VENDOR_TAG` or `UID_TO_VENDOR_TAG` transformation. A downgrade no
  longer reports `UID` as data loss.

```go
for _, uid := range indi.UIDs { // "_UID" in a 5.5.1 export, "UID" in 7.0
    fmt.Println(uid)
}
```

## `_FREL` / `_MREL` — child relationships

Family Tree Maker, Ancestry and Legacy record a child's relationship to each
parent beneath the family's `CHIL` line: 1,245 `_FREL` and 1,183 `_MREL` in
`pres2020.ged` alone. GEDCOM itself has only `PEDI` on the child's `FAMC`,
which these exports rarely write, so this is where adoption, step and foster
relationships live.

```
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 CHIL @I3@
2 _FREL Natural
2 _MREL Step
```

- **Decoding** adds a `gedcom.ChildLink{XRef, FatherRelation, MotherRelation}`
  to `Family.ChildLinks` for each `CHIL` with either tag, in file order, with
  the values as written (`Natural`, `Adopted`, `Step`, `Foster`, `Guardian`,
  ...). A `CHIL` with neither has no entry; `Children` is unchanged.
  `Family.LinkForChild(xref)` returns a child's link, or nil.
- **Encoding** a family from its entity writes each link as `_FREL`/`_MREL`
  under the first `CHIL` of its `XRef`. A link whose `XRef` is not in
  `Children` is not written.
- **Converting** to a later version adds a `PEDI` to the child's `FAMC` when
  the mapping is unambiguous: each parent the family names (`HUSB` for
  `_FREL`, `WIFE` for `_MREL`) has a relationship, every one maps to the same
  `PEDI` value (`Adopted` → `adopted`, `Foster` → `foster`, `Sealing` →
  `sealing`; upper case for 7.0), and that value is not birth. So
  `_FREL Adopted` with `_MREL Adopted` adds `PEDI adopted`, while
  `Natural`/`Step`, or Legacy's `_FREL Adopted` alone in a family with a wife,
  adds nothing. An existing `PEDI` is kept, and the vendor tags stay. Each
  `PEDI` added is a `Normalized` note under `PEDIGREE_FROM_VENDOR_TAG`.

```go
fam := doc.GetFamily("@F1@")
if link := fam.LinkForChild("@I3@"); link != nil {
    fmt.Println(link.FatherRelation, link.MotherRelation) // "Natural Step"
}
```

## `_MARNM` — married names

MyHeritage Family Tree Builder writes a married surname as `_MARNM` beneath the
`NAME` (724 in `mhftb8-export.ged`), the only place it survives in those
exports.

```
1 NAME Margaret Agnes /Franke/
2 GIVN Margaret Agnes
2 SURN Franke
2 _MARNM Gascoigne
```

- **Decoding** fills `PersonalName.MarriedName` ("Gascoigne"), as written.
- **Encoding** a name from its entity writes it back as `_MARNM`.
- **Converting** to 7.0 adds a `NAME` with `TYPE MARRIED` after the name, which
  is how 7.0 records a married name: `1 NAME Margaret Agnes /Gascoigne/` with
  `2 TYPE MARRIED`. The `_MARNM` value replaces the name's surname; a value
  holding a slash is taken as a full name and used as it is. A matching
  `TYPE MARRIED` name already present is not added again, and `_MARNM` stays.
  Each name added is a `Normalized` note under `MARRIED_NAME_FROM_VENDOR_TAG`.

As with every converter transform, these act on `Record.Tags`; a hand-built
record with no `Tags` is not changed.

## Typed vs preserved-raw — quick reference

| Tag | Vendor | Typed field / method | Preserved raw |
|-----|--------|----------------------|:-------------:|
| `_APID` | Ancestry | `SourceCitation.AncestryAPID` (`.URL()`) | ✓ |
| `_TREE` | Ancestry | `Header.AncestryTreeID` | ✓ |
| `_FSFTID` | FamilySearch | `Individual.FamilySearchID` (`.FamilySearchURL()`) | ✓ |
| `EXID` | FamilySearch (7.0) | `ExternalIDs` on `Individual`, `Family`, `Source`, `Repository`, `Submitter`, `Note`, `SharedNote`, `MediaObject` and `PlaceDetail` | ✓ |
| `_MILT`, `_DEST`, `_PRIM`, `_PHOTO` | Ancestry | — | ✓ |
| `_FSORD`, `_FSTAG`, `_HASH`, `_LHASH` | FamilySearch | — | ✓ |
| `_FREL`, `_MREL` | Family Tree Maker, Ancestry, Legacy | `Family.ChildLinks` (`.LinkForChild()`) | ✓ |
| `_MARNM` | MyHeritage | `PersonalName.MarriedName` | ✓ |
| `_UID` | MyHeritage, PAF, RootsMagic, Legacy, Family Historian | `UIDs` on `Individual`, `Family`, `Source`, `MediaObject`, `Event`, `Attribute` | ✓ |
| `RIN`, header exts | MyHeritage | — | ✓ |
| `_PRIM`, `_SDATE`, `_TMPLT` | RootsMagic | — | ✓ |
| any other `_`-prefixed tag | any | — | ✓ |

Everything is preserved; the typed column lists the convenience accessors.

## GEDCOM 7.0: `EXID` and `SCHMA`

GEDCOM 7.0 standardizes two mechanisms relevant to extensions:

- **`EXID`** (external identifier) — links a record to an external system. It is
  parsed into a typed `ExternalID`:

  ```go
  type ExternalID struct {
      Value string // the identifier, e.g. "9876543210"
      Type  string // the system URI from the TYPE subordinate
  }
  ```

  Available as `ExternalIDs` on `Individual`, `Family`, `Source`, `Repository`, `Submitter`, `Note`, `SharedNote`, `MediaObject` and `PlaceDetail`. This is the
  spec-compliant successor to vendor-specific ID tags like `_FSFTID`.

- **`SCHMA`** — the header schema block that maps extension tags to their URI
  definitions, enabling interoperability of custom tags between applications.
  Schema definitions are preserved in the header.

## Validating vendor tags

The `validator` package ships pre-built registries describing the legal
placement (and value pattern, where applicable) of common vendor tags. A
registry turns "unknown custom tag" warnings into informed validation.

```go
import "github.com/cacack/gedcom-go/v3/validator"

// Validate against a single vendor's known tags:
registry := validator.AncestryRegistry()
tv := validator.NewTagValidator(registry, true) // strict mode
issues := tv.Validate(doc)

// Or cover all known vendors at once:
registry = validator.DefaultVendorRegistry()

// Or pick the registry matching the detected vendor:
registry = validator.RegistryForVendor(doc.Vendor)
```

Available registries: `AncestryRegistry()`, `FamilySearchRegistry()`,
`RootsMagicRegistry()`, `MyHeritageRegistry()`, `DefaultVendorRegistry()` (all merged), and
`RegistryForVendor(vendor)`. Combine custom registries with
`MergeRegistries(...)`.

Registry contents:

| Vendor | Registered tags |
|--------|-----------------|
| Ancestry | `_APID`, `_TREE`, `_MILT`, `_DEST`, `_PRIM`, `_PHOTO`, plus the media, citation and Family Tree Maker fact tags its exports under `testdata` carry (such as `_OID`, `_USER`, `_CLON`, `_HPID`, `_LINK`, `_DCAUSE`) |
| FamilySearch | `_FSFTID`, `_FSORD`, `_FSTAG` |
| RootsMagic | `_PRIM`, `_SDATE`, `_TMPLT`, `_SUBQ`, `_BIBL` |
| MyHeritage | `_MHID`, `_MHPID`, `_MHSID`, `_MHTAG`, `_PHOTO`, `_PHOTO_RIN`, `_UPD`, `_USERNAME`, `_DISABLED` |

Each of these also knows the cross-vendor tags the decoder reads into typed
fields: `_UID`, `_MARNM`, `_FREL` and `_MREL`. See the source for each tag's
allowed parents.

## Lossless guarantee

Vendor extensions — whether promoted to a typed field or kept in raw `Tags` —
survive a full decode → encode round-trip unchanged. Lossless representation is
a non-negotiable project principle ([constitution](../../CONSTITUTION.md)); if you find a vendor
tag that is dropped or altered, that is a bug worth reporting.
