# Editing and Merging Documents

How to change a decoded document record by record, see what changed between
two documents, combine files, merge duplicate records, and cut a branch out
and put it back.

Seven tasks, each a section below:

| Task | Use |
|------|-----|
| [Edit one record as text](#editing-one-record-as-text) | `encoder.EncodeRecord`, `decoder.DecodeRecords`, `Document.ReplaceRecord`; for the header, `decoder.DecodeHeader`, `Document.ReplaceHeader` |
| [Edit lines within a record](#editing-lines-within-a-record) | `Record.MoveSubstructure`, `Record.MoveToParent`, `Record.SetChild`, `Record.RemoveChildren`, `merge.FoldSubstructure` |
| [Add a record](#adding-a-record) | `Document.FreeXRef`, `Document.AddRecord`, `Record.AddMediaLink`, `Document.AttachMedia` |
| [See what changed](#seeing-what-changed) | `gedcom.Diff` |
| [Combine two files](#combining-two-files) | `merge.Combine` |
| [Merge duplicate records](#merging-duplicate-records) | `merge.Individuals`, `merge.Families`, `merge.RepeatedEvents`, `merge.FoldRepeatedEvents`, `merge.FoldEvent`, `merge.RepeatedNames`, `merge.FoldRepeatedNames`, `merge.Sources`, `merge.Repositories`, `merge.Media` |
| [Cut a branch and zip it back](#cutting-a-branch-and-zipping-it-back) | `Document.BoundedSubset`, `merge.ZipSharedXRefs` |

Two rules hold throughout:

- **`Record.Tags` is what gets written and compared.** The encoder, `Diff`,
  the record merges and the zip all work on a record's raw tags. After editing
  typed fields, call `encoder.SyncTags(doc)` first; see
  [Modifying a decoded document](decoding.md#modifying-a-decoded-document).
- **The library does the bookkeeping, not the policy.** Nothing here decides
  that two records are the same person or which of two values is right. That
  stays with the caller.

`EncodeRecord`, `DecodeRecords`, `ReplaceRecord`, `RemoveRecord`, `Diff`,
`Individuals`, `Families`, `BoundedSubset` and `ZipSharedXRefs` are available
since v3.11.0, and `merge.ZipOptions` since v3.13.0.

## Editing One Record as Text

Use this to let a person, or another program, edit a record as GEDCOM text:
write the record out, take the edited text back, and put the result in the
record's place.

```go
var buf bytes.Buffer
if err := encoder.EncodeRecord(&buf, doc, doc.GetRecord("@I1@"), nil); err != nil {
    return err
}

edited := edit(buf.String()) // your editor, form or patch

records, diags, err := decoder.DecodeRecords(strings.NewReader(edited), doc, nil)
if err != nil {
    return err
}
if diags.HasErrors() || len(records) != 1 {
    return fmt.Errorf("edit rejected:\n%s", diags)
}
if err := doc.ReplaceRecord(records[0]); err != nil {
    return err
}
```

`EncodeRecord` writes the record's level-0 line and everything beneath it,
with no `HEAD` and no `TRLR`. The document argument supplies what a whole-file
encode would know, chiefly the GEDCOM version, so a decoded record passed with
its document is written as `Encode` writes it there under the same options.
The document may be nil; the version then comes from
`EncodeOptions.TargetVersion` alone. A nil record writes nothing.

`DecodeRecords` reads a fragment of level-0 records as if its lines were in
the document: under its version, identifier grammar and encoding. The document
is only read. Things to know:

- **The fragment may hold any number of records**, including none. Check the
  count when you expect one.
- **A `HEAD` or `TRLR` line, or a first line that is not level 0**, is an
  error wrapping `decoder.ErrNotRecords`.
- **Options mean what they mean for `DecodeWithDiagnostics`**: lenient by
  default, so a bad line is skipped and reported in the diagnostics with a nil
  error. Line numbers count from the fragment's first line. Set `StrictMode`
  to get an error instead. `PreserveLayout` is ignored.
- **The records carry no line numbers**, as records built in code do not.

`ReplaceRecord` puts the record where the one with the same XRef was, in
`Records` and in `XRefMap`. Nothing else changes:

- An XRef the document does not hold is an error wrapping
  `gedcom.ErrUnknownXRef`, and the document is unchanged. That is what happens
  when the edit renamed the record. Use `Document.AddRecord` for a new record;
  it wraps `gedcom.ErrDuplicateXRef` when the XRef is taken.
- Pointers are not checked. An edit that adds `1 FAMS @F9@` is accepted
  whether or not `@F9@` exists; run the validator afterwards.
- A family link must be written on both records: `FAMS` or `FAMC` on the
  individual and `HUSB`, `WIFE` or `CHIL` on the family. An edit that adds
  only one side is accepted, but the relationship helpers (`Parents`,
  `Children`, `Descendants` and the rest) ignore the link and the validator
  reports it as `UNRECIPROCATED_FAMS`, `_FAMC`, `_HUSB`, `_WIFE` or `_CHIL`.

`Document.RemoveRecord(xref)` removes a record and returns every pointer still
naming it, as `gedcom.Reference` values (the holding record's XRef and the tag
path, such as `FAM`, `CHIL`). The pointers are reported, not changed, so they
dangle until you edit the records that hold them.

With `PreserveLayout` on both sides, every record that was not replaced or
removed is written byte for byte as read. A record from `DecodeRecords` is
written as new lines. To keep the layout of the lines an edit did not touch,
edit a `Clone` of the old record instead of decoding text; see
[What Changes](preserving-layout.md#what-changes).

### The Header

The header is edited the same way, with `DecodeHeader` and `ReplaceHeader`:

```go
header, diags, err := decoder.DecodeHeader(strings.NewReader(edited), doc, nil)
if err != nil {
    return err // wraps decoder.ErrNotHeader for anything but a header
}
if diags.HasErrors() {
    return fmt.Errorf("edit rejected:\n%s", diags)
}
if err := doc.ReplaceHeader(header); err != nil {
    return err
}
```

- **The fragment is a `0 HEAD` line and the lines beneath it.** Any other
  level-0 line (a record, a `TRLR`, a second `HEAD`), a first line that is not
  `0 HEAD`, or an empty fragment is an error wrapping `decoder.ErrNotHeader`
  that names the line.
- **It is read as the document's header**: under its version, identifier
  grammar and encoding, not the `GEDC.VERS` or `CHAR` the fragment declares.
  The header's `Version`, `DeclaredVersion` and `DetectedEncoding` are the
  document's. Changing the version is a conversion; see the
  [converter guide](converter.md).
- **Options and line numbers** are as for `DecodeRecords`: diagnostics count
  from the fragment's first line, and the header's tags carry none.

`ReplaceHeader` sets `Header`, and the two views the document derives from
it: `Vendor` and, for GEDCOM 7.0, `Schema`. Records are not touched. With
`PreserveLayout` on both sides, the `0 HEAD` line, every record and the
trailer are written byte for byte as read, and the new header's lines as new
lines; for a UTF-8 file whose lines are unindented, replacing the header with
an unedited copy of its own text writes the file unchanged.

## Editing Lines Within a Record

Use this to change some lines of a record and keep the rest as read: reorder
a person's names, set a name's `TYPE` or `NICK`, drop a vendor tag. Editing
`Individual.Names` and calling `encoder.SyncTags` carries a typed edit, and
reordering names keeps each name's own lines, but the typed fields do not
hold every line (a `_CUSTOM` under a `NAME`, say), so they cannot set or drop
one, and `SyncTags` refuses to move a structure past one of another tag
(`encoder.ErrSyncReorder`). These helpers edit `Record.Tags` directly:

```go
rec := doc.GetRecord("@I1@")
names := rec.FindAll("NAME")
rec.MoveSubstructure(names[1], names[0])                    // second name first, with its lines
rec.MoveToParent(rec.Find("SEX", "SOUR"), nil, doc.Header.Version) // INDI.SEX.SOUR to INDI.SOUR
rec.SetChild(names[1], "TYPE", "birth", doc.Header.Version) // set or add a child line
rec.RemoveChildren(names[1], "_CUSTOM")                     // remove a child and its subtree
merge.FoldSubstructure(rec, names[1], names[0])             // fold the other name into it
```

- **`MoveSubstructure(t, before)`** moves `t` and every line beneath it to
  directly before `before`, which must be a sibling: the same level and the
  same parent. A nil `before` moves `t` after its last sibling.
- **`MoveToParent(t, newParent, version)`** moves `t` and every line beneath
  it to after `newParent`'s last line, shifting each level by the same
  amount: hoisting a citation from `SEX` to the record raises `PAGE` from 3
  to 2. When an identical structure (same lines, line for line) is already
  under `newParent`, `t` is dropped instead, and the call reports `dropped`
  rather than `moved`. A value is re-split for `version` only where the move
  pushes one of its lines past 255 bytes. It refuses a `CONT`/`CONC` line
  and a `newParent` inside `t`'s own subtree.
- **`SetChild(parent, tag, value, version)`** sets the first child of
  `parent` with `tag`, or adds one after `parent`'s last line. The value is
  set as `SetFullValue` sets it: the old `CONT` and `CONC` lines are dropped
  and the new value is split for the version. A second child with the same
  tag is left alone.
- **`RemoveChildren(parent, tag)`** removes every child of `parent` with
  `tag`, with the lines beneath it, and returns how many.
- **`merge.FoldSubstructure(rec, keep, drop)`** moves each line directly under
  `drop` that `keep` does not already hold line for line, after `keep`'s last
  line with that tag, then removes `drop`. An identical citation is kept once.
  No line is matched by value, so a `TYPE` that differs from `keep`'s is
  moved beside it; unlike `FoldEvents`, it does not decide what is the same.

A nil `parent` names the record itself, so `rec.SetChild(nil, "SEX", "F", v)`
sets a level-1 line. Each helper reports whether its tags were in the record
and changes nothing when they were not. They change the order and membership
of `Record.Tags` but no tag they do not set, so every other line keeps its
`LineNumber` and a [layout-preserving encode](preserving-layout.md) writes it
as read. `Record.Entity` is not updated: rebuild it with
`decoder.SyncEntities` before reading typed fields, and do not follow these
edits with `encoder.SyncTags`, which would revert them from the stale entity.

## Adding a Record

A new record needs an XRef nothing in the document uses.
`Document.FreeXRef(prefix)` returns the first free `@<prefix><n>@`:

```go
xref := doc.FreeXRef("O")
err := doc.AddRecord(&gedcom.Record{XRef: xref, Type: gedcom.RecordTypeMedia,
    Entity: &gedcom.MediaObject{XRef: xref,
        Files: []*gedcom.MediaFile{{FileRef: "photos/ada.jpg", Form: "image/jpeg"}}}})
if err != nil {
    return err
}
```

- **An XRef that only a pointer names is in use.** A file can hold
  `1 OBJE @O3@` with no `@O3@` record; a new record given that XRef would
  become the pointer's target. `FreeXRef` counts every XRef a record defines
  and every pointer in the records and the header, read under the version the
  header declares.
- **`FreeXRef` reserves nothing.** Two calls return the same XRef until a
  record takes it. To add several records, take one
  `doc.NewXRefAllocator()` and call `Next(prefix)` for each; it never returns
  an XRef twice. An allocator is a snapshot, so make a new one after changing
  the document some other way.
- **The prefix is not checked.** Use one the document's version allows; for
  GEDCOM 7.0 that is uppercase letters, digits and `_`.

To link the new media record from an individual, family, source or submitter record,
append to its record-level media links and bring the raw tags in step:

```go
person := doc.GetRecord("@I1@")
if err := person.AddMediaLink(&gedcom.MediaLink{MediaXRef: xref}); err != nil {
    return err
}
if err := encoder.SyncTags(doc); err != nil {
    return err
}
```

`Record.MediaLinks()` reads the same links, for any of the four record types,
and reports with its second result whether the record type can carry them at
all. Links deeper in a record, on an event or a source citation, are not
included.

| Error | When |
|-------|------|
| wraps `gedcom.ErrNoMediaLinks` | The record's type cannot carry record-level media links (a `NOTE` record, say), or the record has no `Entity` |
| `gedcom.ErrNilMediaLink` | The link is nil |

`AddMediaLink` does not look for an equal link already present: adding one
twice links it twice. Check `MediaLinks()` first when that matters.

### Attaching a Media File

`Document.AttachMedia` does the three steps above for one file: find the
`OBJE` record that names it or add one, then link it once.

```go
res, err := doc.AttachMedia("@I1@", `photos\ada.jpg`)
if err != nil {
    return err
}
fmt.Println(res.MediaXRef, res.Status) // "@O1@ created", "@O1@ linked" or "@O1@ already linked"
if err := encoder.SyncTags(doc); err != nil {
    return err
}
```

- **An existing record is reused.** An `OBJE` record whose `FILE` is the path
  is linked rather than duplicated. Paths are compared as written, except that
  `\` reads as `/`: `photos\ada.jpg` matches `photos/ada.jpg`, `Photos/ada.jpg`
  does not.
- **A new record gets a FORM for the document's version.** The extension
  decides it, under the version the header declares:

  | Version | `.jpg` | `.tif` | Unknown extension (`.heic`) |
  |---------|--------|--------|-----------------------------|
  | 7.0 (or none declared) | `image/jpeg` | `image/tiff` | `application/octet-stream` |
  | 5.5.1 | `jpg` | `tif` | the extension in lowercase (`heic`) |
  | 5.5 | `jpeg`, written beside `FILE` | `tiff` | the extension in lowercase |

  The 7.0 media types are the ones the converter maps 5.x formats to. Edit the
  record (`doc.GetMediaObject(res.MediaXRef)`) for another value.
- **A 5.x path needs an extension.** A path with no extension gets
  `application/octet-stream` in 7.0. In 5.5 and 5.5.1 `FORM` is required and
  has no value for an unknown format, so `AttachMedia` returns an error rather
  than add a record without one. Add the `OBJE` record yourself with the `FORM`
  you know; `AttachMedia` then links it.
- **The link is added once.** A second call with the same arguments reports
  `gedcom.AttachAlreadyLinked` and changes nothing. Only pointer links are
  looked at, not inline 5.x links.

| Error | When |
|-------|------|
| wraps `gedcom.ErrUnknownXRef` | No record is indexed under the XRef |
| wraps `gedcom.ErrNoMediaLinks` | The record's type cannot carry record-level media links |
| wraps `gedcom.ErrNoMediaFormat` | A 5.5 or 5.5.1 document needs a new `OBJE` record for a path with no extension |
| `gedcom.ErrEmptyMediaPath` | The path is empty |

The document is unchanged when an error is returned.

## Seeing What Changed

`gedcom.Diff` compares two documents record by record. Use it to review an
edit before saving, or to compare two exports of one tree, where a line diff
is mostly noise.

```go
before := doc.Clone()
// ... edit doc ...

d := gedcom.Diff(before, doc, &gedcom.DiffOptions{
    IgnoreTags: []string{"CHAN"}, // skipped with everything under them
})
if d.IsEmpty() {
    return nil
}
for _, r := range d.Added {
    fmt.Println("added", r.XRef)
}
for _, r := range d.Removed {
    fmt.Println("removed", r.XRef)
}
for _, m := range d.Modified {
    for _, c := range m.Changes {
        for _, t := range c.Removed {
            fmt.Printf("%s %v - %d %s %s\n", m.XRef, c.Path, t.Level, t.Tag, t.Value)
        }
        for _, t := range c.Added {
            fmt.Printf("%s %v + %d %s %s\n", m.XRef, c.Path, t.Level, t.Tag, t.Value)
        }
    }
}
```

Records are matched by XRef and type. A record that was renumbered, or whose
type changed, is reported as removed and added; finding the same person under
two XRefs is duplicate detection, not diffing. Each modified record lists its
changes as hunks: the old lines, the new lines, and the tag path of their
parent (`["BIRT"]` for a changed `DATE` under a level-1 `BIRT`).

| Not a change | A change |
|--------------|----------|
| The order of records in the file | The order of siblings with the same tag (`NAME`, `CHIL`) |
| A substructure moved past siblings with a different tag | Case or whitespace in a value |
| A value split differently across `CONT`/`CONC` lines | Anything else |
| Line numbers | |

Caveats:

- **The header is left out** unless `DiffOptions.IncludeHeader` is set, since
  it changes on every export.
- **Typed edits are invisible until `encoder.SyncTags` has run**, and a record
  with no `Tags` at all (built in code) compares only its level-0 line. To
  compare what such a document would write, encode it and decode it again.
- **The result points into the two documents.** Its records and tags are not
  copies, so `Tag.LineNumber` in a removed line is the line in the old file.
- Neither document is modified, a nil document compares as an empty one, and
  nil options are the defaults. `Diff` takes no context.

[Record Diff](../../FEATURES.md#record-diff) in FEATURES.md has the full
rules.

## Combining Two Files

`merge.Combine` puts the records of two documents into one. Use it for two
files that describe different people, or to bring a relative's file in before
deduplicating. It returns a new document and never modifies its inputs.

Two unrelated files usually both have an `@I1@`. The collision strategy says
what to do about that:

| `CollisionStrategy` | A doc2 XRef that doc1 also holds |
|---------------------|----------------------------------|
| `ErrorOnCollision` (zero value) | `Combine` fails with `ErrXRefCollision` |
| `PrefixDoc2` | Gets `CombineOptions.Prefix` in front: `@I1@` becomes `@b_I1@` |
| `PrefixAllDoc2` | Gets the prefix too, and so does every other doc2 XRef |
| `RenumberDoc2` | Gets the next free number for its record type: `@I1@` becomes `@I6@` |
| `ZipSharedXRefs` | Is the same record; see [below](#cutting-a-branch-and-zipping-it-back) |

```go
combined, report, err := merge.Combine(doc1, doc2, merge.CombineOptions{
    CollisionStrategy: merge.RenumberDoc2,
    Context:           ctx,
})
if err != nil {
    return err
}
for old, renamed := range report.RemappedXRefs {
    fmt.Printf("%s -> %s\n", old, renamed)
}
for _, c := range report.HeaderConflicts {
    fmt.Printf("header %s: kept %q, dropped %q\n", c.Field, c.Doc1, c.Doc2)
}
```

What to expect:

- **Only colliding XRefs are renamed**, and every pointer to a renamed record
  is rewritten with it. The exception is `PrefixAllDoc2`, which renames every
  doc2 record with a pointer-shaped XRef so that an XRef shows which file its
  record came from. doc1's XRefs never change. `report.RemappedXRefs` maps
  each doc2 XRef that changed to its new one; keep it if anything outside the
  document refers to doc2's records.
- **A broken pointer in doc2 stays broken.** An XRef doc2 points at but does
  not define is renamed with doc2's records when doc1 defines it (always,
  under `PrefixAllDoc2`), so it cannot resolve to a doc1 record and the
  validator still reports it. `RemapXRefs` renames such XRefs too, so
  prefixing doc2 with it before an `ErrorOnCollision` combine is just as safe.
  `ErrorOnCollision` alone leaves them as they are.
- **A broken pointer in doc1 stays broken too.** `PrefixDoc2` and
  `RenumberDoc2` rename a doc2 record whose XRef doc1 points at but does not
  define (a family a privacy filter left out, say), and `RenumberDoc2` never
  renumbers a record onto such an XRef. When the result does bind one
  document's broken pointer to the other's record, as `ErrorOnCollision` does,
  `report.BoundDanglingXRefs` lists the XRef.
- **Records are doc1's, then doc2's.** Nothing is deduplicated: a person in
  both files is in the result twice. Find candidates with the validator's
  `DuplicateDetector.FindDuplicatesBetween` and
  [merge them](#merging-duplicate-records) afterwards.
- **doc1's header wins.** A header field or structure that doc2 also has is
  dropped and listed in `report.HeaderConflicts`. Expect entries such as
  `Tags.GEDC` and `Tags.CHAR` for any two decoded files, even when the two
  lines are equal, because a header may declare each structure once. Each
  dropped structure is listed once: when its value has a typed field and
  differs from doc1's, the entry is named for the field and gives both values
  (`SourceSystem` for `SOUR`, `Language` for `LANG`, `Encoding` for `CHAR`)
  and there is no `Tags.SOUR` entry beside it. Under the default policy a
  differing `DATE`, `SUBM` or `PLAC` is listed by tag. Two files from
  different recognized vendors also give a `Vendor` entry, for the document's
  detected vendor, beside the `SourceSystem` one. `SourceSystem`,
  `AncestryTreeID` and `Vendor` are read from `SOUR`, so they stay doc1's
  whenever doc1 has a `SOUR` line, even an empty one, and doc2's are listed:
  a file whose vendor is not recognized combined with an Ancestry one gives
  a `Vendor` entry too. doc2's
  submitter record stays in `Records`; the header points at doc1's.
  A doc2 structure doc1 lacks, such as a `NOTE` or a `DEST`, is carried in
  unreported. To keep doc1's header alone, set
  `CombineOptions.KeepFirstHeader`: every doc2 header structure is then
  dropped and listed (`Tags.NOTE`, `Tags.DEST`, ...), with doc2's differing
  typed values by name. The one exception is a doc1 header with no
  `Version`, possible only when built in code, which takes doc2's.
- **GEDCOM 7.0 `SCHMA` mappings are unioned.** doc2's `SCHMA` is merged into
  doc1's rather than dropped: each `TAG` line for a tag doc1 does not map is
  added, so doc2's extension tags stay documented, and `Schema` holds both
  documents' mappings. A tag the two map to different URIs keeps doc1's URI,
  so doc2's lines with that tag are now read under it; each such tag is listed
  as `Schema.<tag>` with doc1's URI as `Doc1` and doc2's as `Doc2`. Rename the
  tag in doc2 first when the two meanings must stay apart. Any other line of
  doc2's `SCHMA` that the result does not hold is listed as `Tags.SCHMA`, one
  entry per line with the line as `Doc2`: a level-2 line that is not a `TAG`,
  a `TAG` that maps nothing, or a line beneath a `TAG` doc1 already maps that
  doc1's `TAG` lacks. So every doc2 `SCHMA` line is either kept or reported.
  `KeepFirstHeader` keeps doc1's `SCHMA` alone and lists doc2's as `Schema`.
- **Versions and encodings must agree.** Two different non-empty values fail
  with `ErrIncompatibleHeader`. Convert one document first with the
  [converter](converter.md). `IgnoreEncodingMismatch` waives the encoding
  check, since decoded text is UTF-8 in memory either way.
- **Encode the result without `PreserveLayout`.** Its lines come from two
  files, so there is no one source layout to keep.

Errors, all for `errors.Is`:

| Error wraps | When |
|-------------|------|
| `merge.ErrNilDocument` | A document is nil |
| `merge.ErrInvalidOptions` | An unknown strategy, or `PrefixDoc2` or `PrefixAllDoc2` with no `Prefix` |
| `merge.ErrIncompatibleHeader` | Versions or encodings differ |
| `merge.ErrXRefCollision` | `ErrorOnCollision` and a shared XRef, or a rename that lands on an XRef already in use |
| `merge.ErrRecordConflict` | `ZipSharedXRefs` and a shared record that differs |
| `context.Canceled`, `context.DeadlineExceeded` | `CombineOptions.Context` is done |

On every error the document and the report are nil. `errors.As` with
`*merge.CombineError` gives the XRefs involved in `Colliding`.

To rename XRefs without combining, for example to move a document into its
own namespace beforehand, `merge.RemapXRefs(doc, transform)` rewrites every
XRef and every pointer through a function and returns the new document with
the mapping. [`examples/merge`](../../examples/merge) is a runnable combine,
and [Merge Primitives](../../FEATURES.md#merge-primitives) lists the header
rules in full.

## Merging Duplicate Records

`merge.Individuals` folds one individual into another in the same document;
`merge.Families` does the same for two families. You name the survivor
(`keep`) and the record to absorb (`drop`).

```go
merged, report, err := merge.Individuals(doc, "@I1@", "@I2@", merge.RecordMergeOptions{})
if err != nil {
    return err
}
fmt.Printf("%s absorbed %s: %d structures moved, %d already held, %d pointers repointed\n",
    report.Keep, report.Drop, len(report.Moved), len(report.Deduplicated), len(report.Repointed))
```

What happens:

- **Every level-1 structure of `drop` moves under `keep`**, after `keep`'s
  last structure with the same tag, unless `keep` already holds one that is
  identical line for line. A second `NAME` is added, and so is a differing
  `SEX` or a second `BIRT`: both claims are kept for you or the validator to
  resolve.
- **A line the record may hold only once is folded when the values match.**
  For `SEX`, `RESN`, `CHAN`, a family's `HUSB` and `WIFE`, and the other
  lines the grammar of the document's version allows once, a `drop` line with
  the value of `keep`'s is folded into it: `1 SEX F` with a `2 SOUR` under it
  adds the citation under `keep`'s `1 SEX F`, and a line `keep`'s already
  holds is not doubled, even when `keep`'s has more lines beneath it. A
  line is held only with its whole value: a `NOTE` whose `CONT` or `CONC`
  lines differ from `keep`'s, even by continuing less far, is added.
  `report.Folded` lists each fold. When a line under it that may occur only
  once differs (two `CHAN` with different `DATE`s, or a `DATE` with a `TIME`
  `keep`'s lacks), it is added as before.
- **With `FoldEvents`, the same event is written once.** Set
  `RecordMergeOptions.FoldEvents` and an event or attribute of `drop` (a
  structure the decoder reads into `Events` or `Attributes`, so not `CHAN`,
  `CREA`, an LDS ordinance or an extension tag) with the tag, value
  and date of one of `keep`'s (dates compared as parsed, so `7 DEC 1977` is
  `07 Dec 1977`; an event's `Y` flag matches an empty value, so `1 BIRT Y`
  is `1 BIRT`, and `keep`'s line is the one kept), the same `TYPE` if any, and the same place or a place only
  one of them has, is folded
  into it: `keep`'s lines stay, and `drop`'s citations, notes and other lines
  `keep`'s lacks are added. A structure without a valid `DATE`, or whose date,
  time, place or `TYPE` differs, is added as before. `report.Folded` lists each fold.
- **Every pointer to `drop` now names `keep`**, in families, associations and
  vendor tags alike. A level-1 line that would then repeat a sibling exactly,
  such as the second `CHIL` of a family that listed both individuals, is
  removed and listed in `report.Collapsed`. A line that would then name
  `keep` from `keep` itself, such as the `ASSO` each of two associates held to
  the other, is kept and listed in `report.SelfPointers`; remove it if the
  association meant nothing once the two are one person.
- **`drop` is gone** from `Records` and `XRefMap`.
- **The input is not modified.** The result is a new document.

Merging two individuals often leaves two families for one couple. Merge those
with `merge.Families(doc, keepFam, dropFam, opts)`; a child both families list
is listed once.

### Events Recorded Twice in One Record

A record can already hold one event twice: merges made without `FoldEvents`,
or an import, leave two `BIRT` lines with one date written two ways.
`merge.RepeatedEvents` reports them and `merge.FoldRepeatedEvents` folds
them, by the same rule `FoldEvents` uses, within each individual and family
record or only those you name:

```go
for _, g := range merge.RepeatedEvents(doc) {
    fmt.Printf("%s: %s recorded %d times\n", g.XRef, g.Members[0].Tags[0].Tag, len(g.Members))
}
folded, report, err := merge.FoldRepeatedEvents(doc)
if err != nil {
    return err
}
fmt.Printf("%d structures folded\n", len(report.Folded))
```

Each group folds into its first member, which keeps its lines and gains the
citations, notes and other lines of the rest; `report.Folded` lists each
structure removed with its record's XRef. Records with no group keep their
lines, so a layout-preserving encode writes them unchanged. Folding the
result again folds nothing. The input is not modified. Events are compared
pairwise, so on untrusted input use `RepeatedEventsContext` and
`FoldRepeatedEventsContext` (and `RepeatedNamesContext`,
`FoldRepeatedNamesContext` below) with a deadline; see
[Time per API](untrusted-input.md#time-per-api).

### Folding Two Events You Name

`FoldRepeatedEvents` folds only events that agree. When you have decided that
two events of one record are one event even though they differ (two births
in different places, say), `merge.FoldEvent` folds the one you name into the
other and reports what differs:

```go
births := doc.GetRecord("@I1@").FindAll("BIRT")
folded, report, err := merge.FoldEvent(doc, "@I1@", births[0], births[1],
    merge.FoldEventOptions{NotePrefix: "Alt: "})
if err != nil {
    return err
}
for _, c := range report.Conflicts {
    fmt.Printf("%s: kept %q, noted %q\n", c.Drop.Tags[0].Tag, c.Keep.Tags[0].Value, c.Drop.Tags[0].Value)
}
```

The lines the GEDCOM grammar allows only once under the event (`PLAC`,
`DATE`, `TYPE`, `AGE`, `CAUS`, a birth's `FAMC`, and the rest, for the
version the header declares) are compared: one only the dropped event has
moves over, one both hold identically is kept once, and one that differs is
a conflict, as is a differing event value (`1 EVEN Fair` and `1 EVEN
Market`). With `NotePrefix` set, each conflict is written under the kept
event as a note naming the dropped line's tag, `NOTE Alt: PLAC Salem`, with
any lines beneath it on `CONT` lines at their levels counted from it (`1
MAP`, `2 LATI N42.5`); with it empty, `FoldEvent` refuses any fold with a
conflict, returning an error wrapping `merge.ErrInvalidMerge` that names
each conflicting tag, and `event value` for the events' own values. Lines that may repeat (`SOUR`, `NOTE`,
`OBJE`, vendor tags) move over as `merge.FoldSubstructure` moves them. The
record's other lines keep their layout, every other record is untouched, and
the input is not modified.

### Names Recorded Twice in One Individual

An import or a merge also leaves one person with two `NAME` lines that say
the same thing, often with different citations under each.
`merge.RepeatedNames` reports them and `merge.FoldRepeatedNames` folds them:

```go
for _, g := range merge.RepeatedNames(doc) {
    fmt.Printf("%s: %q recorded %d times\n", g.XRef, g.Members[0].Tags[0].Value, len(g.Members))
}
folded, report, err := merge.FoldRepeatedNames(doc)
```

Two names are the same when their values are, by `gedcom.SamePersonalName`
(the same words in the same order, ignoring case, spacing, punctuation and
the surname slashes, so "John /Smith/ Jr." and "john  smith, jr" match),
both or neither have a `TYPE`, and each `TYPE` and name piece (`GIVN`,
`SURN`, `NSFX` and the rest) that both have is written identically. A piece
only one has moves over. Each group folds into its first name as
`merge.FoldSubstructure` folds, so a citation both hold line for line is
kept once. As for events, records with no group keep their lines, folding
again folds nothing, and the input is not modified.

### Sources and Repositories

A tree combined from overlapping exports holds the same source, and the same
repository, more than once. `merge.Sources` and `merge.Repositories` fold one
into another and repoint every citation:

```go
merged, report, err := merge.Sources(doc, "@S1@", "@S2@", merge.RecordMergeOptions{})
if err != nil {
    return err
}
for _, c := range report.Conflicts {
    fmt.Printf("kept %s %q, not %q\n", c.Keep.Tags[0].Tag, c.Keep.Tags[0].Value, c.Drop.Tags[0].Value)
}
```

They differ from `Individuals` in one way. Most lines of a source or a
repository may occur only once, so `drop`'s cannot simply be added beside
`keep`'s:

- **A line that may occur only once is carried when `keep` lacks it.** For a
  source that is `TITL`, `AUTH`, `PUBL`, `ABBR`, `TEXT`, `DATA` and `CHAN`;
  for a repository `NAME`, `ADDR` and `CHAN`. The list is the grammar of the
  document's GEDCOM version: `RIN` is on it in 5.5 and 5.5.1, `CREA` in 7.0,
  and a source's `REPO` in 5.5 alone.
- **When both have one and they differ, `keep`'s stays.** `drop`'s is not in
  the merged document; `report.Conflicts` lists the pair, each with all its
  lines, so you can choose the other value or keep it as a note. Two records
  rarely share a `CHAN`, so expect that one.
- **Lines that may repeat are added and deduplicated** as for individuals:
  `NOTE`, `OBJE`, `REFN`, a source's `REPO`, a repository's `PHON`, vendor
  tags.
- **Every citation of `drop` now names `keep`**, wherever it sits: under a
  record, an event, a name, a note, or a vendor tag. `Sources` removes no
  citation, even one that now repeats its neighbor, and leaves the lines under
  each (`PAGE`, `DATA`, `QUAY`) alone. `Repositories` removes a source's `REPO`
  line that would repeat a sibling exactly and lists it in
  `report.Collapsed`.

Caveats:

- The merge works on raw tags and rebuilds the typed fields of the records it
  changed from them. Typed edits not yet synced are lost on those records, so
  call `encoder.SyncTags` first.
- A record built in code with no `Tags` cannot take part: if `keep`, `drop`
  or a record pointing at `drop` has none, the merge fails.
- Every failure wraps `merge.ErrInvalidMerge`: merging a record into itself,
  a missing record (which also wraps `gedcom.ErrUnknownXRef`), one of the
  wrong type, one defined twice, or one without `Tags`. A nil document wraps
  `merge.ErrNilDocument`. `RecordMergeOptions.Context` cancels as it does for
  `Combine`.

### Media

An importer that made one `OBJE` record for each place a picture was attached
leaves several records for one file. `merge.Media` folds one into another as
`Sources` does, with two differences:

```go
merged, report, err := merge.Media(doc, "@O1@", "@O2@", merge.RecordMergeOptions{})
```

- **`FILE` may repeat.** A `FILE` of `drop` with the value of one of `keep`'s
  is folded into it when the `FORM` and `TITL` under them agree; `keep`'s
  may hold more beneath them, such as a `MEDI` under its `FORM`, but not
  less or otherwise. Any other is
  added beside `keep`'s and also listed in `report.Conflicts` with
  `Carried` set, since the record now names two files; which one belongs is
  your call.
- **A link beside a link to `keep` is folded into it.** Every link to `drop`,
  under a record, an event or a citation, is repointed to `keep`, except one
  that sits beside a link to `keep` under the same parent. That one is
  removed and listed in `report.Collapsed`, and the lines under it that the
  link to `keep` does not hold identically (`CROP`, `TITL`, vendor tags) are
  added under it, except a line the link may hold only once (`CROP` and
  `TITL` in 7.0) that the link to `keep` holds differently: that one stays
  `keep`'s and the pair is listed in `report.Conflicts`.

The caveats and errors are those of `Sources`.

## Cutting a Branch and Zipping It Back

Use this to hand part of a tree to someone else, or to another tool, and take
their edits back without the rest of the tree leaving your hands.

`Document.Subset(xrefs)` is the simpler cut: the named records plus everything
they reference, transitively. Because individuals reference families and
families reference individuals, one seed usually pulls in the whole connected
tree. It suits `doc.Subset(doc.Descendants("@I1@"))`-style extracts that are
not coming back.

`Document.BoundedSubset(individuals)` stops at people. The result holds the
named individuals, every family any of them belongs to, and the sources,
notes, media and other records those reference. A pointer to a person or
family outside the set is removed, and each removal is reported as a
`gedcom.DroppedPointer`.

```go
branch, droppedFromBranch, err := master.BoundedSubset(branchPeople)
if err != nil {
    return err
}
rest, _, err := master.BoundedSubset(everyoneElse)
if err != nil {
    return err
}
// Write branch to a file and send it out. Keep droppedFromBranch (it
// marshals as JSON) and rest, or the master to cut rest from again.

// Later: edited is the branch file, decoded.
whole, report, err := merge.Combine(rest, edited, merge.CombineOptions{
    CollisionStrategy: merge.ZipSharedXRefs,
    Zip:               &merge.ZipOptions{DroppedFromDoc2: droppedFromBranch},
})
if errors.Is(err, merge.ErrRecordConflict) {
    var ce *merge.CombineError
    errors.As(err, &ce)
    for _, c := range ce.Conflicts {
        fmt.Printf("%s differs on both sides (%s)\n", c.XRef, c.Reason)
    }
}
if err != nil {
    return err
}
```

Zip the edited branch with **the rest**, not with the master. The master
still holds the branch's records as they were, and every edited one would
conflict.

With `ZipSharedXRefs` a shared XRef means the same record, and nothing is
renamed. For each record both documents hold:

| The two copies | Result |
|----------------|--------|
| Are identical | One copy |
| Differ only in pointer lines naming an individual or family | The union of both, which is how a boundary family gets back the `HUSB`, `WIFE` and `CHIL` lines each cut dropped |
| Differ in any other way | A conflict |

So an edit to a record only the branch holds (its people, and a family whose
members are all in it) comes back untouched. An edit to a record both sides
hold is a conflict: a boundary family's own events, a source or note cited
from both sides, the submitter. `Combine` then fails with `ErrRecordConflict`
and returns nothing. To take one side's version, set `KeepFirstOnConflict` and
pass that side as doc1; the conflicts are then listed in
`report.RecordConflicts` instead:

```go
whole, report, err := merge.Combine(edited, rest, merge.CombineOptions{
    CollisionStrategy:   merge.ZipSharedXRefs,
    KeepFirstOnConflict: true,
    Zip:                 &merge.ZipOptions{DroppedFromDoc2: droppedFromRest},
})
```

Caveats:

- **Pass the report of whichever subset is doc2.** A subset decoded from a
  file has that file's line numbers, and without the report a family split
  between the two can get its `CHIL` lines back in a different order. The
  report belongs to the subset as it was cut; one that no longer fits a record
  is ignored for that record. It affects the order of pointer lines only,
  never which lines the result holds.
- **Not every dropped pointer comes back.** `DroppedPointer.Restorable` is
  true for a family's `HUSB`, `WIFE` and `CHIL`. Another pointer across the
  boundary, such as an `ASSO` naming someone outside the set, is restored only
  if the other subset holds the record it sat in. Check the report at cut
  time, and keep both ends in one set to be sure.
- **Record order is not the master's.** The result holds doc1's records in
  order, then the records only doc2 has. `Diff` ignores record order, so
  `gedcom.Diff(master, whole, nil)` is a direct check that the zip changed
  only what was edited.
- **Records without an XRef** (such as a vendor's level-0 `_EVDEF`
  definitions) are matched by their lines: a doc2 copy of one doc1 holds is
  held once, and only the ones doc1 lacks are added.
- **A record added in the branch needs an XRef the master does not use.** If
  it reuses one that the rest holds, it is taken for that record.
- **Seeds must be individuals** (`gedcom.ErrNotIndividual` otherwise) that
  exist (`gedcom.ErrUnknownXRef`). A dangling pointer in an included record is
  also `ErrUnknownXRef`, for `Subset` and `BoundedSubset` alike.
- **Every subset carries the header's submitter record**, with whatever
  address, phone and email the source file recorded. Clear or replace it
  before sharing a branch if that is not wanted.
- **Records need raw `Tags`** to be unioned, as every decoded record has. A
  document built in code without them does not round-trip. A record the cut
  left with no lines at all (a family whose only line was a dropped `WIFE`)
  is fine: it zips back as a record with no lines.
- A subset has no layout of its own. Encode it, and the zipped result, without
  `PreserveLayout`.

More than two subsets zip as a chain: combine two, then combine the result
with the third as doc2, passing the third's report. The full rules are in
[Bounded Subset](../../FEATURES.md#bounded-subset) and
[Merge Primitives](../../FEATURES.md#merge-primitives).

## Related Documentation

- [Preserving Layout](preserving-layout.md): writing an edited file back so it
  differs only where it was edited
- [Decoding Contract](decoding.md): diagnostics, strict and lenient mode, and
  `encoder.SyncTags`
- [Converter](converter.md): bringing two documents to one GEDCOM version
  before combining them
- [Context Support](../../FEATURES.md#context-support): where each operation
  checks for cancellation
