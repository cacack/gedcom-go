# Decoding Contract

This document describes the strict vs lenient decoding behavior of gedcom-go, helping you predict what happens when parsing messy vendor GEDCOMs.

`DecodeOptions.StrictMode` means the same thing for every entry point. `Decode`,
`DecodeWithOptions` and `DecodeWithDiagnostics` differ only in what they return:
`DecodeWithDiagnostics` also returns the diagnostics. `Decode` takes no options
and always decodes in lenient mode, the default.

## Strict Mode

Enable strict mode when you need files to be fully valid or rejected entirely:

```go
opts := &decoder.DecodeOptions{StrictMode: true}
doc, err := decoder.DecodeWithOptions(r, opts)
if err != nil {
    // File rejected on first parse error
}
```

### Behavior

- **First error stops parsing**: Any syntax error returns immediately
- **No partial documents**: Either full success or complete failure
- **No diagnostics collected**: Use the returned `error` for failure details

### What Causes Rejection

| Issue | Example |
|-------|---------|
| Invalid level number | `XYZ NAME John` (non-numeric level) |
| Missing tag | `0 @I1@` (XRef without tag) |
| Malformed XRef | `0 @BAD XREF@ INDI` (space inside the identifier), `0 @I1 INDI` (no closing `@`) |
| Empty lines | Blank lines in the GEDCOM stream |

### When to Use Strict Mode

- Validating files before archival
- Testing spec compliance
- Processing files from known-good sources
- When partial data is worse than no data

## Lenient Mode (Default)

Lenient mode continues parsing after errors. `Decode` and `DecodeWithOptions`
return the recovered document with a nil error; use `DecodeWithDiagnostics` to
see what was recovered. An error still accompanies the document when no line
could be parsed at all (it wraps the first `*parser.ParseError`) or when a read
fails partway through:

```go
result, err := decoder.DecodeWithDiagnostics(r, nil)
if err != nil {
    // Only returned if no valid records could be parsed
}

// Access partial document
doc := result.Document

// Check what went wrong
for _, d := range result.Diagnostics {
    fmt.Printf("Line %d: %s - %s\n", d.Line, d.Code, d.Message)
}
```

### Behavior

- **Skips or recovers malformed lines**: Invalid lines are recorded as diagnostics; where a line can be recovered (see the table below) it is kept, so a diagnostic does not always mean the data is gone
- **Preserves valid records**: All parseable data is kept
- **Collects all issues**: Every problem is recorded with line number and context, up to `DecodeOptions.MaxDiagnostics` (see [Bounds on Diagnostics](#bounds-on-diagnostics))
- **Returns error only if completely unparseable**: Empty or fully-corrupt files

### Diagnostic Codes

Parse-level errors (severity: ERROR):

| Code | Meaning |
|------|---------|
| `SYNTAX_ERROR` | General syntax problem |
| `INVALID_LEVEL` | Level number could not be parsed, is negative, or exceeds 99 (line dropped) |
| `INVALID_XREF` | Cross-reference identifier that is malformed (contains a space in a document whose header does not declare GEDCOM 5.5 or 5.5.1, contains a tab or other whitespace in any version, or has no closing `@`) or that the grammar forbids where it appears (`0 @X1@ HEAD`, `0 @X1@ TRLR`); the line is kept as a record wherever recovery is possible — see [FEATURES.md](../../FEATURES.md#lenient-parsing--diagnostics) |
| `INVALID_ENCODING` | Byte that is not valid UTF-8 in input read as UTF-8 (declared `UTF-8` or `ASCII`, or no recognized `CHAR`); replaced with U+FFFD and decoding continues. One per byte, up to `MaxInvalidEncodingDiagnostics` (100), then one diagnostic counting the rest; the message names the byte and its column |
| `DUPLICATE_XREF` | A level-0 record redefines an XRef an earlier record defined; both records are kept and `XRefMap` resolves to the first. The validator reports it too: see [Diagnostics and Validation Issues](#diagnostics-and-validation-issues) |
| `MISSING_HEAD` | The file has no `0 HEAD` line (empty input, or a file that starts mid-way); `Line` 0. The header is empty, so the file declares no version |
| `DUPLICATE_HEAD` | A second `0 HEAD` line, on that line; `Decode` reads its lines into the one header, `DecodeStream` yields it as its own item |
| `MISSING_TRLR` | The file has no `0 TRLR` line, the usual mark of a truncated file; `Line` 0, and the message names the last line |
| `CONTENT_AFTER_TRLR` | Lines after the first `0 TRLR`, reported once, on the first of them; a record there is kept, a line subordinate to `TRLR` is not |

The last four describe a whole file, so `DecodeRecords` and `DecodeHeader` do not report them, nor does a decode whose every line was rejected. `StreamingValidator` reports the same codes for a streamed file (see [Diagnostics and Validation Issues](#diagnostics-and-validation-issues)).

Parse-level warnings (severity: WARNING):

| Code | Meaning |
|------|---------|
| `EMPTY_LINE` | Blank or whitespace-only line, skipped. No GEDCOM version's grammar has one, so strict mode fails on it, but skipping it loses nothing. One per line for the first `MaxEmptyLineDiagnostics` (10) blank lines, then one diagnostic, at the next blank line, counting the rest |
| `AMBIGUOUS_CODEPAGE` | `CHAR ANSI` over a byte that reads differently in Windows-1252 and Windows-1250 (`0xE8` is `è` or `č`). The file is read as Windows-1252; one diagnostic at the first such byte. Set `DecodeOptions.ANSIEncoding` to `charset.EncodingWindows1250` for Central European files (Geneanet, Family Historian, Brother's Keeper), or `charset.EncodingLATIN1` to confirm Windows-1252 |
| `CHARSET_MISMATCH` | The input was decoded in an encoding other than its `HEAD.CHAR` declares (a UTF-8 BOM, or valid UTF-8 under a legacy declaration). Decoded as UTF-8; `Header.Encoding` keeps the declared value and `Header.DetectedEncoding` names the applied one |

Entity-level warnings (severity: WARNING):

| Code | Meaning |
|------|---------|
| `BAD_LEVEL_JUMP` | Invalid level increment (e.g., 0 to 2); line clamped to `prev + 1` and kept |
| `UNKNOWN_TAG` | Tag the document's version does not define (preserved in raw form), a standard tag the decoder does not read where the grammar allows it, or a defined tag whose parent's tag allows it under another structure (`2 HUSB` under an individual's `RESI`, allowed under a family's), including a level-0 record type outside the standard set that is not `_`-prefixed. One per line for the first `MaxUnknownTagDiagnosticsPerTag` (10) lines of each tag name, then one diagnostic, at the next such line, counting that tag's remaining lines; level-0 record types are not capped |
| `MISPLACED_TAG` | A tag the document's version defines, but not under the line's parent (`1 MARR` on `INDI`); the message names the parent: `MARR is not allowed under INDI`. Move the line rather than rename it. A family event on an `INDI` is also decoded into `Individual.Events`, so its date and place are not lost. Before v3.11.0 these lines were `UNKNOWN_TAG`, so a filter on `UNKNOWN_TAG` must also take this code. Capped per tag name as `UNKNOWN_TAG` is, with its own allowance |
| `INVALID_VALUE` | Value doesn't match expected format |
| `NONSTANDARD_DATE` | A `DATE` spelled out in English (`June 1880`, `about 1873`), parsed and kept as written; the message names the GEDCOM form it was read as (`read as "JUN 1880"`). Before v3.12.0 these were `INVALID_VALUE` and unparsed. The spellings are listed on `gedcom.ParseDateLenient` |
| `MISSING_REQUIRED` | Required subordinate tag is missing |
| `SKIPPED_RECORD` | A record's level-0 line was dropped, so its subordinate lines (up to the next level-0 line, range in the message) were skipped rather than attached to the preceding record. Emitted alongside the dropped line's own parse diagnostic |

Reported last, with Line 0:

| Code | Meaning |
|------|---------|
| `DIAGNOSTICS_TRUNCATED` | `DecodeOptions.MaxDiagnostics` was reached; the message counts the diagnostics left out. Its severity is the highest among them, so `HasErrors()` stays true when an error was left out |

### Working with Diagnostics

```go
result, _ := decoder.DecodeWithDiagnostics(r, nil)

// Check if any errors occurred
if result.Diagnostics.HasErrors() {
    // At least one ERROR-level diagnostic
}

// Filter by severity
errors := result.Diagnostics.Errors()     // ERROR only
warnings := result.Diagnostics.Warnings() // WARNING only

// Human-readable summary
fmt.Println(result.Diagnostics.String())
```

Each diagnostic also says where its line is, so a caller need not re-scan the
file to find the record: `XRef` is the identifier of the enclosing level-0
record and `Path` the tags from that record down to the line.

```go
// 0 @I1@ INDI
// 1 BURI
// 2 DATE Example Memorial Gardens
for _, d := range result.Diagnostics {
    fmt.Printf("%s %s line %d: %s\n", d.XRef, d.Path, d.Line, d.Code)
    // @I1@ INDI.BURI.DATE line 3: INVALID_VALUE
}
```

| Line is | `XRef` | `Path` |
|---------|--------|--------|
| In a record | The record's identifier (`@I1@`); empty if it has none | `INDI.BURI.DATE` |
| A record's level-0 line | That line's identifier | `INDI` |
| In the header or on the trailer | Empty | `HEAD.CHAR`, `TRLR` |
| A line the parser dropped, or a blank line: its own tag is not known | The record it falls in | The record's tag alone (`INDI`) |
| Before the first level-0 line, or in a record skipped with `SKIPPED_RECORD` | Empty | Empty |
| 0 (`DIAGNOSTICS_TRUNCATED`) | Empty | Empty |

`Path` follows the levels the decoder read the lines at, so a line clamped by
`BAD_LEVEL_JUMP` is shown under the parent it was attached to. A diagnostic
that counts further lines (the closing `UNKNOWN_TAG`, `MISPLACED_TAG`,
`EMPTY_LINE` and `INVALID_ENCODING` ones) is located at its `Line`, the first
of them. `String()` does not print either field. `Path` holds at most
`parser.MaxContextBytes` (256) bytes, then `…`: a path of overlong extension
tags keeps the tags nearest the record (see
[Bounds on Diagnostics](#bounds-on-diagnostics)).

### Diagnostics and Validation Issues

A finding can appear both in `DecodeResult.Diagnostics` and in the validator's
result (`ValidateAll`, `QualityReport`, `StreamingValidator`). The only code for
which it can is `DUPLICATE_XREF`: the decoder reports a redefined XRef where it
reads it, and the validator reports the same record on the same line, because it
also covers documents built in code or decoded in strict mode. The file-structure
codes (`MISSING_HEAD`, `DUPLICATE_HEAD`, `MISSING_TRLR`, `CONTENT_AFTER_TRLR`)
come from the decoder for a decoded file and from `StreamingValidator` for a
streamed one, never from `ValidateAll`, so the two lists share them only when one
file is both decoded and streamed. Every other code comes from one package only. One finding is reported by both under different
codes: a `DATE` that `gedcom.ParseDate` cannot read is the decoder's
`INVALID_VALUE` (or `NONSTANDARD_DATE`, for an English date it read) and the
validator's `INVALID_DATE`, so a caller that validates without reading the
diagnostics still sees it.

If you report both lists, pass the issues through `gedcomgo.WithoutDiagnosed`,
which drops each `DUPLICATE_XREF` issue whose record and line a diagnostic
already reports:

```go
result, err := decoder.DecodeWithDiagnostics(r, nil)
if err != nil {
    log.Fatal(err)
}
issues := validator.New().ValidateAll(result.Document)
issues = gedcomgo.WithoutDiagnosed(issues, result.Diagnostics)
// result.Diagnostics and issues now hold one finding per duplicated XRef
```

An issue the decoder did not report is kept: a duplicate with no line (a record
added in code), or one whose diagnostic `MaxDiagnostics` cut off. `QualityReport`
counts are not adjusted; filter its issue lists the same way if you merge them.

### When to Use Lenient Mode

- Importing files from unknown sources
- Processing vendor GEDCOMs with quirks
- Maximizing data recovery from corrupt files
- Production systems where some data is better than none

## Line Length Limit

Every line-reading path — `decoder.Decode` and its variants, `DecodeRecords`,
`DecodeHeader`, `parser.Parse`,
`parser.ParseWithOptions`, the streaming iterators, and `LazyParser` index
building and `FindRecord` — accepts a single line of up to
`parser.MaxLineBytes` (1 MiB), not counting its line terminator. GEDCOM 7 sets no line-length limit, so long
`SNOTE` text or embedded data on one line is valid; the ceiling exists only to
stop hostile or corrupt input from exhausting memory.

A longer line is not a syntax problem but a read failure, so it fails the whole
read in both strict and lenient mode — it is never skipped or recorded as a
diagnostic. The error wraps `bufio.ErrTooLong`, except from the
offset-reporting iterators (`RecordIteratorWithOffset`, `RecordsWithOffset`)
and `LazyParser.BuildIndex`, which wrap `parser.ErrLineTooLong`; test for it
with `errors.Is`.

`DecodeRecords` and `DecodeHeader` read a fragment for a document whose
encoding is single-byte (ANSEL or a code page) into memory first, to choose
between UTF-8 and that encoding. That read stops at a line longer than twice
`MaxLineBytes` — the most bytes a line within the limit takes in any encoding,
UTF-16 included — so an endless line is abandoned rather than read whole. The
line is reported as any line over the limit is, and a lenient decode returns
the records or header before it; the decoded lines are held to `MaxLineBytes`
as above. Only one line's length is bounded: the fragment as a whole is still
held in memory. A fragment for any other document is streamed.

One bound sits below the line scanner. ANSEL writes a combining mark before
its base character and Unicode after, so the ANSEL reader holds marks until
the base arrives; a file declaring `CHAR ANSEL` whose body is one long run of
marks would otherwise be held in memory whole before a single byte reached the
line limit. The reader buffers at most `charset.MaxPendingCombining` (16)
marks, and writes a longer run out standalone in groups of that size rather
than rejecting it. Real text never approaches the bound (ANSEL allows two
marks on a base), so this applies only to hostile or corrupt input, which the
line limit then handles as above.

## Bounds on Diagnostics

[Decoding Untrusted Input](untrusted-input.md) lists every bound in one table,
with the dimensions that remain unbounded and the memory each API needs.

Two bounds keep what a lenient decode reports from growing with hostile or
corrupt input, alongside the line limit above. Both apply only to what is
reported: the document is the same whatever they are.

- **How many.** `DecodeOptions.MaxDiagnostics` caps the diagnostics returned.
  Zero means `decoder.DefaultMaxDiagnostics` (100,000);
  `decoder.UnlimitedDiagnostics` (any negative value) removes the cap. The
  first ones, in reported order, are kept, and one `DIAGNOSTICS_TRUNCATED`
  diagnostic is appended counting the rest, so the result holds at most
  `MaxDiagnostics+1`. The cap is applied while decoding, not afterwards: 18 MB
  of garbage lines, which produced 1,000,000 diagnostics and about 400 MB of
  memory unbounded, decodes in about 60 MB. One kind of error is held whole
  past the cap: an XRef containing a space, whose line the parser keeps, so
  those errors grow with the document, as its lines do. Real files come nowhere near the
  default: the most in the test corpus is 14,597, from a 2.4 MB MyHeritage
  export full of vendor tags.
- **How much of the input each echoes.** A diagnostic's `Message`,
  `Context` and `Path`, and a `parser.ParseError`'s `Message` and `Context`,
  hold at most `parser.MaxContextBytes` (256) bytes of input, cut back to a UTF-8 character boundary and followed by
  `…`. The full line is not retained, so a malformed line at the 1 MiB limit
  yields an error string of a few hundred bytes, safe to log or return to a
  user. The typed and raw values in the document are never clipped.

## Reading Data the Typed Model Does Not Cover

**Reading `Record.Tags` is a supported access path, not a workaround.**

Every record carries two views of the same data
([ADR 0003](../decisions/0003-lossless-dual-storage.md)). `Record.Tags` is
complete: every line the parser read, in document order. `Record.Entity` is a
typed projection over the structures this library models. Neither loses data;
the typed view is simply narrower. When a structure has no typed field, its
value is in `Tags`, and reading it from there is the intended answer. The same
holds for `Header.Tags`.

Which structures are typed and which are `Tags`-only is published per version,
per context, and regenerated from the decoder so it cannot drift:
[gedcom-7-coverage.md](../reference/gedcom-7-coverage.md) and
[gedcom-5.5-coverage.md](../reference/gedcom-5.5-coverage.md). A
`raw (accepted)` structure is one the decoder recognizes and deliberately leaves
untyped (`RIN` and `AFN` on an individual, for example).

`Tags` holds the record's subordinate lines (level 1 and deeper) as a flat
slice; `Level` gives the nesting. Read it by path with `Find`, `FindAll` and
`Subtree` rather than tracking levels by hand:

```go
rec := doc.XRefMap["@I1@"]
if rin := rec.Find("RIN"); rin != nil {       // level-1 RIN only
    fmt.Println("RIN:", rin.Value)
}
if plac := rec.Find("BIRT", "PLAC"); plac != nil { // the PLAC under a level-1 BIRT
    fmt.Println("Birth place:", plac.Value)
}
for _, resi := range rec.FindAll("RESI") {     // every level-1 RESI, in order
    for _, tag := range rec.Subtree(resi) {    // the RESI line and all lines beneath it
        fmt.Println(tag.Level, tag.Tag, tag.Value)
    }
}
```

A tag's `Value` is a single physical line: the decoder keeps `CONT` and `CONC`
lines as child tags, so a continued value's remaining text is in its `Subtree`,
not in `Value`. `rec.FullValue(tag)` returns the whole value with those lines
folded in (a `CONT` as a line break, a `CONC` joined directly), and
`rec.SetFullValue(tag, value, doc.Header.Version)` replaces the value and its
continuation lines, split as the encoder splits a typed value for that version.
The tag's other children, such as a `PLAC`'s `MAP`, are kept, so with a
[layout-preserving encode](preserving-layout.md) only that tag and its
continuation lines change:

```go
plac := rec.Find("BIRT", "PLAC")
full := rec.FullValue(plac) // "Springfield, Sangamon County, Illinois"
rec.SetFullValue(plac, strings.Replace(full, "County", "Co.", 1), doc.Header.Version)
```

Both work on the wire form, as `Value` does: an escaped `@@` is not unescaped.

A path starts at level 1 and each element is one level deeper, so
`Find("NAME")` is a name of the record, never a `NAME` nested under another
structure. A tag's parent is the nearest earlier tag at a shallower level, so
a level jump kept by a strict decode (`1 BIRT` then `3 DATE`) still nests the
`DATE` under the `BIRT`: `Find("BIRT", "DATE")` finds it, and `Diff`,
`MoveSubstructure`, `RemoveRecord`'s references and the encoder read it the
same way. `Find` returns the first match in document order, or nil;
`FindAll` returns every match. The tags returned are the record's own, so
editing one edits the record. `Header` has the same three methods:
`doc.Header.Find("SOUR", "VERS")` is `HEAD.SOUR.VERS`.

If you need a structure often enough that a typed field would help, open an
issue: falling back to `Tags` silently keeps that demand invisible.

## Round-trip Expectations

When encoding a decoded document back to GEDCOM format, here's what to expect.

### Modifying a decoded document

**Editing a typed field on a decoded record does not change what it encodes to.**

`Record.Tags` is authoritative on encode: the encoder writes it verbatim
whenever it is non-empty, and builds tags from the typed `Entity` only for a
record that has none. A decoded record always has tags, so:

```go
indi := doc.GetIndividual("@I1@")
if name := indi.Name(); name != nil {
    name.Full = "Jane /Roe/"   // succeeds in memory...
}
// ...and is absent from the encoded output: Encode writes rec.Tags.
```

Call `encoder.SyncTags` after editing. It brings `Record.Tags` and
`Header.Tags` in step with the typed fields, changing only the structures the
edit touched:

```go
indi := doc.GetIndividual("@I1@")
if name := indi.Name(); name != nil {
    name.Full = "Jane /Roe/"
    name.Given, name.Surname = "Jane", "Roe" // edit fields filled from NAME together
}
doc.Header.SourceSystem = "MyApp"

if err := encoder.SyncTags(doc); err != nil {
    return err
}
err := encoder.Encode(w, doc) // writes "1 NAME Jane /Roe/" and "1 SOUR MyApp"
```

`SyncTags` compares what the typed fields encode to now with what the raw tags
decode and encode to, and applies the difference:

- A structure the edit did not touch keeps its raw lines exactly, including
  every tag the typed model does not represent and its original CONT/CONC
  split. On an unmodified document it changes nothing.
- A structure whose value changed takes the new value and keeps its unchanged
  substructures: the header `SOUR` above keeps its `VERS`, `NAME` and `CORP`.
- A structure added to the typed model is inserted after the structure it
  follows there, of whatever tag; one removed from it is removed, with
  everything beneath it.
- Structures of one tag reordered in the typed model (`Individual.Events`
  holding two `RESI` swapped, or `Names` sorted) are written in the new order
  in the places that tag's structures held, each with its own raw lines,
  untyped tags included.
- Structures of different tags reordered relative to each other (a `DEAT`
  moved before a `BIRT`) cannot be placed, since raw structures are matched to
  typed ones tag by tag: `SyncTags` returns `encoder.ErrSyncReorder`, as an
  `*encoder.SyncReorderError` naming the record, and changes nothing. Move the lines with `Record.MoveSubstructure` instead (see
  [editing lines within a record](editing-and-merging.md#editing-lines-within-a-record)).
- A line the decoder read under a spelling the writer does not use for the
  output version (`_UID` in a 7.0 file, `UID` in a 5.5.1 one, `RELA` under a
  7.0 `ASSO`, `MEDI` under a 5.x `OBJE` record's `FORM` or `TYPE` under any
  other `FORM`, a `SNOTE` pointer naming no shared note record) is edited in
  place, under the writer's spelling, and removed with its field, rather than
  left beside the line written for the edit. A line left unedited keeps the
  spelling it was read under. `SNOTE` under a `SUBN` or `OBJE` record is not
  paired with `NOTE`, since those records read the two differently. A `FORM`
  beside an inline `OBJE` link's `FILE` (the 5.5 layout) or beneath it
  (5.5.1) is moved to the output version's layout, with the lines beneath it,
  when the files' forms change; for 5.5 output only the first `FILE`'s
  `FORM` is kept, as the 5.5 writer keeps it.
- Afterwards the tags read back as the typed fields. The decoder fills
  `PersonalName.Given`, `Surname` and `Suffix` from the `NAME` value when
  there is no `GIVN`, `SURN` or `NSFX`, so editing `Full` alone writes the old
  given name, surname and suffix as `GIVN`, `SURN` and `NSFX`. Edit them
  together; `gedcom.SplitPersonalName(name.Full)` gives the parts a new value
  states.

The header fields it carries are those a hand-built header is written from:
`SourceSystem`, `Date`, `Submitter`, `Language`, `Version`, and whether
`Encoding` is set. The encoder always writes `CHAR UTF-8`, so the value of
`Encoding` is not carried, and for GEDCOM 7.0, which has no `CHAR`, neither is
its presence. `PlaceForm` is the exception: a hand-built header writes it as
`PLAC.FORM`, but `SyncTags` does not carry it.

`SyncTags` makes the typed fields win. It cannot tell a typed edit from an
edit made to `Tags` alone, so it writes the typed fields back over the latter.
Use one route per document: after editing `Tags`, call
`decoder.SyncEntities(doc)` before making typed edits, so the typed fields read
as the tags. `converter.Convert` does this on its output (#772).

With `ValidateOptions.CheckEntityTags` set, `ValidateAll` reports a record or
header whose typed fields and tags disagree as `ENTITY_TAGS_DIVERGED` (a
warning), so the edit can be caught before writing. A record whose structures
of different tags were reordered gets a warning of its own, and the other
records are still compared; if `SyncTags` fails on the document for another
reason, one Info issue under the same code says the comparison was not made.
The check reads the raw tags back through the decoder, which made
`ValidateAll` about eight times slower on the 2,322-individual file measured
in [performance](performance.md#entity-tags-check) (duplicate detection off),
and cannot fire on a document no one has edited, so it is off by default. Set it
when validating an edited document before encoding it; `QualityReport` honors
it too, and `validator.WithEntityTagsCheck()` turns it on for a
`QualityAnalyzer`.

Two lower-level alternatives:

```go
// 1. Edit the raw tag. FindAll("NAME") yields only the level-1 NAME lines,
//    the record's names; a NAME deeper down belongs to something else.
for _, tag := range rec.FindAll("NAME") {
    if tag.Value == "John /Doe/" {
        tag.Value = "Jane /Roe/"
    }
}

// 2. Clear Tags so the record is rebuilt from the typed model. This drops any
//    standard tag the typed model does not represent, so it trades losslessness
//    for the typed view.
rec.Tags = nil
```

After editing `Tags` (option 1), `decoder.SyncEntities(doc)` rebuilds each
tagged record's typed `Entity` from them, so reads through the typed model see
the edit too. The converter does this on its output, so a converted document's
two views always agree and it is the safe option when changing version.

This is the trade the library makes for Lossless Representation: what was read
is what is written. It applies to every record type, not just the header.

### Preserved Exactly

| Element | Notes |
|---------|-------|
| Record hierarchy | All records and their nested structure |
| XRef identifiers | `@I1@`, `@F1@`, etc. |
| Tag names | Including vendor custom tags (`_APID`, `_MHID`) |
| Tag values | Original content preserved |
| Custom tags | Kept in `Record.Tags` and on the entity's own `Tags` |

### Normalized (May Change)

| Element | Default Behavior |
|---------|------------------|
| Line endings | Converted to `\n` (configurable via `EncodeOptions.LineEnding`) |
| Character encoding | Output as UTF-8 (input ANSEL/UTF-16 converted) |
| Long lines | A decoded record keeps its lines as read. A record written from its typed entity (hand-built, or `Tags` cleared) may be split with CONC tags at 248 chars (configurable) |

### Known Transformations

**CONT/CONC Handling**

The decoder processes CONT (continuation with newline) and CONC (concatenation without newline) tags and joins the text in the typed model. A decoded record is written back from `Record.Tags`, so its original CONT/CONC split is kept. A record written from its typed entity (hand-built, or with `Tags` cleared) is split afresh:

- Multi-line text is split with CONT tags at newlines
- Lines exceeding `MaxLineLength` (default 248), or too long to fit 255 bytes with their level, XRef and tag, are split with CONC tags (never in GEDCOM 7.0 output)

Example decode:
```
0 @N1@ NOTE First line
1 CONT Second line
1 CONC  with more text
```

Becomes `Note.Text`: `"First line\nSecond line with more text"`

The same folding now applies to notes on substructures, not only to the `NOTE`
record. Ten substructures expose `NoteXRefs` (pointers to `NOTE`/`SNOTE`
records) and `InlineNotes` (text, with `CONT`/`CONC` folded):

| Substructure | Split since |
|---|---|
| `Event`, `Attribute`, `SourceCitation`, `LDSOrdinance`, `ChangeDate` | v2.4.0 |
| `MediaLink`, `FamilyLink`, `PlaceDetail`, `Association`, `SourceRepositoryLink` | v3.0.0 |

`FEATURES.md` carries the authoritative list; this table is a convenience.

**Behaviour change.** An event note previously received the raw `NOTE` value
with no folding, so a multi-line event note read back as its first line only;
`InlineNotes` now carries the whole folded text. A `SNOTE` pointer on an event
is also no longer reported as an unknown tag; it lands in `NoteXRefs`. Notes on
`SourceCitation`, `LDSOrdinance` and `ChangeDate` were previously dropped
entirely and are now kept.

**Behaviour change in v3.0.0.** Notes on the five substructures in the second
row were previously dropped from the typed model as well — a `NOTE` under an
inline `OBJE` was reported as an unknown tag, and notes on `ASSO`, `PLAC`,
`FAMC` and `REPO` links had nowhere typed to go. They are now kept. Reading
them from `Record.Tags` is no longer necessary.

Re-encoded from the typed entity (a decoded record is written back as it was read):
```
0 @N1@ NOTE First line
1 CONT Second line with more text
```

**Value Whitespace**

GEDCOM separates a tag from its value with exactly one space. The decoder consumes
that one space and keeps everything after it, so a value that an exporter padded
with extra spaces arrives padded:

```
1 ADDR   123 Main St     ->  Full = "  123 Main St"
2 CONC  and then left    ->  the leading space is the word separator
```

That padding is payload, not formatting — dropping it merges words across a `CONC`
continuation. Callers that want tidy display strings should `strings.TrimSpace`
the fields they render; the library does not trim on your behalf, because it
cannot tell a cosmetic space from a significant one.

A value that is nothing but spaces is reported as empty: `1 CONT ` and `1 CONT`
both yield `""`.

**Address Text**

`Address.Full` holds the `ADDR` payload and `Line1`-`Line3` hold `ADR1`-`ADR3`
only; the decoder never copies one into the other. GEDCOM 7.0 and most exports
write the payload, but some files carry only `ADR1`-`ADR3`. To read the address
text whichever form the file used, call `Text()`: it returns `Full` when set,
otherwise the non-empty lines joined by `"\n"`, and `""` for a nil address.

```go
fmt.Println(event.Address.Text()) // "" when the event has no ADDR
```

**Header Reconstruction**

A decoded header is written from `Header.Tags`, so every sub-tag round-trips, non-standard ones included. Only a hand-built header (no `Tags`) is built from the typed fields.

**Empty Values**

Tags with empty values are preserved: `1 BIRT` becomes `1 BIRT` (not `1 BIRT ` with trailing space).

## API Summary

| Function | Strict Mode | Lenient Mode |
|----------|-------------|--------------|
| `Decode(r)` | N/A — use `DecodeWithOptions` | Always; no diagnostics |
| `DecodeWithOptions(r, opts)` | `opts.StrictMode=true`: returns error on first issue | `opts.StrictMode=false`: returns document, no diagnostics |
| `DecodeWithDiagnostics(r, opts)` | `opts.StrictMode=true`: returns error on first issue | `opts.StrictMode=false`: returns `DecodeResult` with diagnostics |
| `DecodeRecords(r, doc, opts)` | `opts.StrictMode=true`: returns error on first issue | `opts.StrictMode=false`: returns the fragment's records and their diagnostics |
| `DecodeHeader(r, doc, opts)` | `opts.StrictMode=true`: returns error on first issue | `opts.StrictMode=false`: returns the fragment's header and its diagnostics |
| `DecodeRecord(raw, ver, opts)` | `opts.StrictMode=true`: level jumps kept as written | `opts.StrictMode=false`: level jumps clamped; one typed record, no diagnostics |
| `DecodeStream(r, opts)` | `opts.StrictMode=true`: yields an error at the first syntax error, no diagnostics | `opts.StrictMode=false`: yields each record with its diagnostics, past a malformed line |

`DecodeRecords` decodes a records-only fragment (no `HEAD` or `TRLR`) against an
existing document, returning `ErrNotRecords` for anything else; `DecodeHeader`
does the same for a header-only fragment (`0 HEAD` and its lines), returning
`ErrNotHeader` for anything else. See
[Editing One Record as Text](editing-and-merging.md#editing-one-record-as-text).
`DecodeRecord` decodes one `*parser.RawRecord` from a streaming parser into the
typed `*gedcom.Record` `Decode` would produce for it; see
[Typed Streaming](performance.md#typed-streaming-decoderdecoderecord).

`DecodeStream` is the way to read a file one record at a time and still get
what `DecodeWithDiagnostics` reports. `parser.Records` stops at the first line
it cannot parse and `DecodeRecord` reports no diagnostics; `DecodeStream` reads
leniently, reports a malformed line as a diagnostic with its line number,
and goes on:

```go
for item, err := range decoder.DecodeStream(r, nil) {
    if err != nil {
        return err // the input could not be read; nothing follows
    }
    for _, d := range item.Diagnostics {
        report(d)
    }
    if item.Header != nil {
        useEncodingAndVersion(item.Header) // the HEAD, as Decode builds it
    }
    if item.Record != nil && item.Record.Type != "HEAD" && item.Record.Type != "TRLR" {
        store(item.Record)
    }
}
```

Each item holds one typed record and the diagnostics for it, with their `XRef`
and `Path`. The last item has a nil `Record` and carries the diagnostics that
belong to no record: a missing `HEAD` or `TRLR`, the closing counts of
repeated unknown tags, and the `DIAGNOSTICS_TRUNCATED` notice. The same file
read through `DecodeStream` and `DecodeWithDiagnostics` reports the same
diagnostics, and the same records and header, with these differences, all
because a stream cannot look ahead:

- When the header declares no recognized version, `Decode` may guess one from
  tags anywhere in the file. `DecodeStream` guesses from the header's own tags,
  and otherwise reads as GEDCOM 5.5, as `DecodeRecord` does.
- A second `HEAD` yields its own item and `Header`; `Decode` merges its lines
  into one header. Both report `DUPLICATE_HEAD`.
- Records before a `HEAD` that is not the file's first record are read with no
  declared version.
- The order of diagnostics follows the records, not the order `Decode` lists
  them in, so the caps (`MaxDiagnostics`, the per-tag allowance) cut a different
  set when they are reached. The counting diagnostics at the end have no `XRef`
  or `Path`.
- `PreserveLayout` is ignored.

A redefined XRef is found by holding every XRef seen so far; see the
[memory cost](untrusted-input.md#unbounded-dimensions).

## Related Documentation

- [compatibility](../governance/policies/compatibility.md) - Vendor compatibility matrix
- [gedcom-versions](../reference/gedcom-versions.md) - Version-specific differences
- [api-stability](../governance/policies/api-stability.md) - API compatibility guarantees
