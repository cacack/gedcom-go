# Decoding Untrusted Input

What `gedcom-go` guarantees when the input is hostile, and what it leaves to
the caller. Read this before decoding uploads in a server.

Two guarantees hold for any input:

- **No panic.** Malformed input is an error or a diagnostic, never a panic
  ([ADR 0007](../decisions/0007-error-transparency.md)). The parser, line
  parser, charset readers, date parser, decoder, encoder, decode-encode round
  trip, validate-and-convert path and GEDZIP reader are fuzzed nightly.
- **Bounded per-line work.** No single line, diagnostic or charset buffer can
  grow without limit; the bounds are listed below.

What is **not** bounded is the total: how many lines, records and
continuation lines a file has. Memory grows with the input, by the multipliers
measured below, so the caller has to cap the input size. Like `archive/zip`
and `encoding/xml`, the library reads what it is given; the size limit is
yours to set.

## Bounds

| Bound | Value | Configurable | When it is hit |
|-------|-------|--------------|----------------|
| Line length | `parser.MaxLineBytes` (1 MiB, excluding the terminator) | No | The whole read fails, in strict and lenient mode. The error wraps `bufio.ErrTooLong`, or `parser.ErrLineTooLong` from the offset-reporting iterators and `LazyParser.BuildIndex`. `decoder.DecodeRecords` and `DecodeHeader` hold a fragment for a document in a single-byte encoding in memory to choose its encoding, and stop reading it at a line past twice `MaxLineBytes`, the most a line within the limit takes in any encoding; the fragment's total size is not bounded. See [Line Length Limit](decoding.md#line-length-limit). |
| Nesting depth | `parser.MaxNestingDepth` (100: levels 0–99) | No; fixed by the two-digit level field | The line is a parse error. Strict mode fails; lenient mode drops the line with an `INVALID_LEVEL` diagnostic. |
| Charset header probe | 64 KiB | No | `CHAR` is looked for in the first 64 KiB only. A `CHAR` line past that is not seen, so the encoding falls back to detection from the bytes ([ADR 0004](../decisions/0004-encoding-detection-cascade.md)). The rest of the file is still read. |
| ANSEL combining marks held | `charset.MaxPendingCombining` (16) | No | A longer run of marks is written out standalone in groups of 16, not rejected. |
| Diagnostics returned | `DecodeOptions.MaxDiagnostics`, default `decoder.DefaultMaxDiagnostics` (100,000) | Yes; a negative value (`decoder.UnlimitedDiagnostics`) removes it | The first ones are kept and one `DIAGNOSTICS_TRUNCATED` diagnostic counts the rest. Errors for an XRef containing a space are held past the cap while decoding, but the returned list is still capped. See [Bounds on Diagnostics](decoding.md#bounds-on-diagnostics). |
| Typed values built from one input | `DecodeOptions.MaxValues`, default 0 (no limit) | Yes; zero or a negative value | The decode stops with no document and an error wrapping `decoder.ErrTooManyValues`. Per call for `Decode*` and `DecodeRecords`; per record for `DecodeRecord` and `DecodeStream`, whose stream ends with the error. See [Sizing `io.LimitReader`](#sizing-iolimitreader). |
| Unknown-tag diagnostics per tag name | `decoder.MaxUnknownTagDiagnosticsPerTag` (10) | No | The rest of that tag's lines are counted in one closing diagnostic. Every line stays in `Record.Tags`. Unknown level-0 record types are not capped. |
| Empty-line diagnostics | `decoder.MaxEmptyLineDiagnostics` (10) | No | Every blank line is still skipped; the rest are counted in one closing diagnostic. |
| Invalid-UTF-8 diagnostics | `decoder.MaxInvalidEncodingDiagnostics` (100) | No | Every invalid byte is still replaced; the rest are counted in one closing diagnostic. |
| Input echoed per diagnostic or `ParseError` | `parser.MaxContextBytes` (256) | No | `Message` and `Context` are clipped at a UTF-8 boundary and end in `…`. Values in the document are never clipped. |
| Tag path per diagnostic | `parser.MaxContextBytes` (256) | No | `Diagnostic.Path` is clipped the same way, keeping the tags nearest the record. Only overlong extension tags or deep nesting reach it. `Diagnostic.XRef` is not clipped: it is the record's own identifier, shared, not copied per diagnostic. |
| Parse errors kept by `parser.ParseWithOptions` | `ParseOptions.MaxErrors` | Yes; the default, 0, is unlimited | Parsing continues; further errors are not collected. |
| Duplicate-detection group size | `DuplicateConfig.MaxGroupSize`, default 1000 | Yes; 0 means the default, negative is unlimited | The surname group is skipped whole, with one `DUPLICATE_DETECTION_LIMITED` warning. See [Bounding Untrusted Input](performance.md#bounding-untrusted-input). |
| Given-name runes compared | `DuplicateConfig.MaxNameRunes`, default 64 | Yes; as above | Longer names are compared on their first 64 runes and counted on the same warning. |
| Relatives read per individual (`DuplicateConfig.CompareRelatives` only) | 64 spouse links and 64 child links | No | The rest are not read; the individuals cut are counted on the same warning (`truncated_relatives`). Spouse-name groups are bounded by `MaxGroupSize` like surname groups. Each relative's name is normalized once per document, and cut to `MaxNameRunes` runes per part. |
| Ancestry read for duplicate detection | 16,384 parent links followed from one individual; 2^24 plus 256 per individual in the document over all of them, past which each still has 64; 1,024 entries (`FAMC`, the families' `CHIL`, the partners' `FAMS`) to read one individual's parents | No; `DuplicateConfig.DisableAncestorVeto` turns the check off | The rest is not read. A pair whose ancestor link lies past the bound is still reported, and its individuals whose ancestry was cut are counted on the same warning (`truncated_ancestries`). See [ADR 0009](../decisions/0009-bounded-duplicate-detection.md). |
| GEDZIP entry count | `gedzip.ReadOptions.MaxEntries`, default `gedzip.DefaultMaxEntries` (100,000), directories included | Yes; in every `ReadOptions` field 0 means the default and a negative value is unlimited | `gedzip.NewReader`/`OpenReader` fail for the whole archive with an error wrapping `gedzip.ErrLimitExceeded`, before anything is inflated. See [GEDZIP Archives](#gedzip-archives). |
| GEDZIP dataset size | `ReadOptions.MaxDocumentBytes`, default `gedzip.DefaultMaxDocumentBytes` (256 MiB), on the uncompressed size `gedcom.ged` declares | Yes; as above | As above. |
| GEDZIP media entry size | `ReadOptions.MaxEntryBytes`, default `gedzip.DefaultMaxEntryBytes` (1 GiB), on the uncompressed size each other entry declares | Yes; as above | As above: one oversized entry refuses the archive, whether or not the dataset references it. |
| GEDZIP total size | `ReadOptions.MaxTotalBytes`, default `gedzip.DefaultMaxTotalBytes` (4 GiB), on the sum of declared uncompressed sizes | Yes; as above | As above. |
| GEDZIP compression ratio | `ReadOptions.MaxCompressionRatio`, default `gedzip.DefaultMaxCompressionRatio` (200), for each entry declaring more than `gedzip.CompressionRatioMinBytes` (1 MiB) | Yes; as above | As above. |
| GEDZIP entry name length | `ReadOptions.MaxNameBytes`, default `gedzip.DefaultMaxNameBytes` (4096 bytes), on every entry's name, directories included | Yes; as above | As above. |
| Time | `Context` on `DecodeOptions`, `ValidateOptions`, `ConvertOptions`, `EncodeOptions`, `merge.CombineOptions`, `merge.RecordMergeOptions`; `LazyParser.BuildIndexContext` | Yes; none by default | The call stops shortly after the context is done and returns its error wrapped. |

## GEDZIP Archives

`gedzip.NewReader` checks the limits above against the sizes the archive's
central directory declares and inflates nothing. An entry that inflates to a
different size than it declares fails the read with `archive/zip`'s error, and
`Reader.Open` and `Reader.Decode` also stop with `ErrLimitExceeded` rather
than return more than the limit, so no entry is ever returned short or long.
Entries that are encrypted, symbolic links, compressed with anything but Store
or Deflate, duplicated or unsafely named cannot be opened; the
[GEDZIP guide](gedzip.md#untrusted-uploads) lists the rules.

Two things stay with the caller:

- **The archive's own size.** `NewReader` takes an `io.ReaderAt` and a length,
  so an upload has to be held in memory or spooled to a file first. Cap it
  before that, with `http.MaxBytesReader` or the equivalent. That cap is also
  what bounds the memory of the archive's directory: `archive/zip` reads every
  directory record before `MaxEntries` can be applied.
- **Decode memory.** `Reader.Decode` passes `gedcom.ged` to the ordinary
  decoder, so the dataset costs what any decode costs. Set `MaxDocumentBytes`
  by the rule in [Sizing `io.LimitReader`](#sizing-iolimitreader): for a memory
  budget *M*, *M* / 225. The 256 MiB default is a ceiling against decompression
  bombs, not a memory budget; by that rule it allows for about 56 GiB.

## Unbounded Dimensions

Each of these grows with the input. The costs were measured on synthetic
files with Go 1.27 on arm64: peak is the highest in-use heap sampled during
the call, retained is the heap still held after it returns. Real exports fall
between the typical and worst cases;
[performance](performance.md) has benchmarks on real files. The worst-case
figures for `Decode`, `DecodeRecord`, the parser and the index were measured
again on 2026-12-21 with Go 1.25, and two tests in
`decoder/memory_claims_test.go` hold the decoder to the retained ones: a
change that makes a typed value larger fails them until the figures and the
rule below are raised.

| Dimension | Limited only by | Measured cost |
|-----------|-----------------|---------------|
| File size and record count, batch | Your input limit | `Decode`: peak about 18× the input and 15× retained for typical records (98 MB → 1.8 GB peak). Worst case, a short line that becomes a typed value: 20 MB of `1 CHR` lines in one individual, each an event, peaked at 197× and retained 183× (3.9 GB peak). One-line attributes reached 176×, bare `0 FAM` records 135×, and bare `0 INDI` records and `1 NAME` lines about 116×. Short lines the decoder has no type for cost far less: 20 MB of 4-byte lines peaked at about 44×. A file of 16-byte lines (people with events and family links) retained 28× and allocated 44× over one call (4.4 MB → 124 MB retained); `BenchmarkDecodeMemory` reports both, and the [1139 record](../archive/decode-memory-1139.md) has the heap profile. |
| Lines in one record | Your input limit | Streaming APIs hold one whole record, and one record can be the whole file. `parser.Records` peaked at 11× the record's size for a 2 M-line record (18 MB → 206 MB), and 25× for 4-byte lines; adding `DecodeRecord` raised those to 35× and 55×, and one record of `1 CHR` lines to 199× (20 MB → 4.0 GB), with 195× still held by the raw record and its typed form. |
| `CONC`/`CONT` chain length | Your input limit | Each line is under 1 MiB, but a chain has no length limit, and its joined value is held next to its raw lines. `Decode` of one note with 2 M `CONC` lines: 36 MB → 453 MB peak, 214 MB retained. |
| Name and value length | `MaxLineBytes`, or a `CONC` chain | Duplicate detection compares only `MaxNameRunes`; nothing else shortens them. |
| `LazyParser` index entries | Your input limit | About 170 bytes per record with an XRef. 2 M minimal records (27 MB) → 466 MB peak, 333 MB retained. Records without an XRef are not indexed. Building the index over one 20 MB record of 4-byte lines peaked at 39×, none of it retained. |
| `StreamingValidator` with `StreamingOptions.CrossRecordChecks` | Every individual and family, kept until `Finalize` | About 520 bytes per individual (sex, birth, death, a `FAMC` and a `FAMS` link) and 310 per family (two partners, two children, one marriage), measured on 20,000 of each with Go 1.25 by `TestStreamingValidator_CrossRecordMemory`, each record decoded, validated and dropped, with the cross-reference table the validator keeps anyway left out. `Finalize` adds under 100 bytes per individual at its peak, measured on 20,000 people by `TestStreamingValidator_CrossRecordFinalizeMemory`, on top of the findings it returns. No decoded record is kept: a summary holds ids, line numbers and copies of the dates the checks read, and each date costs about 190 bytes plus the length of its text, which only the line limit bounds. Off by default, and with it off nothing is kept. Only the first birth and death of a person are kept, so extra events cost nothing; each extra `FAMC` or `FAMS` link costs 12 or 8 bytes, and each extra `CHIL` 8. Memory of the XRefs a file declares is counted in the validator's cross-reference table, which is not part of these figures. `Finalize` time grows with the links between records, except that each individual reusing one XRef rereads every child of the families that XRef is a partner in: 4,000 such records and 4,000 children (392 KB) took 18 s, against 2.4 s in `ValidateAll`. |
| Parse errors for XRefs containing a space, held while decoding | Your input limit | Held past `MaxDiagnostics` until decoding ends, as the parser keeps their lines; the returned `Diagnostics` are still capped at `MaxDiagnostics+1`. |
| XRefs held by `DecodeStream` | Your input limit | One map entry per record with an XRef, kept so a redefined XRef is reported exactly, as `Decode` does. About 50 bytes per XRef at 50,000 records and 72 at 1,000,000 for identifiers like `@I1234@` (a map of cloned strings to line numbers, Go 1.25, amd64), so 50,000 people cost about 2.5 MB. Everything else `DecodeStream` holds is one whole record, whose lines are limited only by your input limit (a record can be the whole file), and diagnostics bounded by `MaxDiagnostics`: parse errors are counted against it as they are read, and the diagnostics carried to the next record are capped. The figure holds for typical identifiers; a long XRef costs its length. |

Validation, conversion, encoding and merging work on a decoded `Document`, so
their memory follows the document's; give them a `Context` deadline.

## Time per API

A `Context` deadline bounds a call only as tightly as the work between two of
its checks, so what matters is the cost of that work, above all within one
record, which can be the whole input. The linear rows are guarded by scale
tests on a single record of 100,000 lines, and `Reader.FS` by one entry name
30,000 segments deep.

| API | Time | `Context` checked |
|-----|------|-------------------|
| `decoder.Decode`, `DecodeWithOptions`, `DecodeWithDiagnostics` | Linear in the input | On every read and before each record's entity is built |
| `validator.Validator.ValidateAll` and its checks | Linear in the lines, one record's included; duplicate detection is bounded as above | Between checks, and within a check per record |
| `converter.Convert`, `ConvertWithOptions` | Linear in the lines, one record's included | Before each conversion step, a pass over the whole document; per record while copying and validating |
| `encoder.Encode`, `EncodeWithOptions`, `EncodeStreamingWithOptions` | Linear in the lines | Before each record |
| `merge.Combine` (every `CollisionStrategy`, `ZipSharedXRefs` zipping a shared record included) | Linear in the lines | Before each record compared, remapped or copied |
| `gedcom.Diff` | Linear in the lines of both documents, records sharing a type and XRef and long `CONC`/`CONT` chains included. Aligning a run of same-tag siblings builds a table of at most 2<sup>20</sup> cells per run; past that the run is compared by position | Takes no `Context` |
| `gedcom.Document.Citations` | Linear in the lines, one record's included | Takes no `Context` |
| The relationship helpers: `Individual.Parents`, `ParentLinks`, `Spouses`, `Children`, `Siblings`, `FamiliesAsChild`, `FamiliesAsSpouse`; `Document.Ancestors`, `Descendants` and their `WithGenerations` forms | Linear in the families and individuals walked, and in one individual's own FAMC and FAMS links. Each spouse or child a family names costs a scan of that person's links (the reciprocal-link rule, `IsSpouseIn` and `IsChildIn`), so a person reached through *k* families, with *k* links of their own, costs *k*² | Takes no `Context` |
| `gedzip.Reader.FS` | Linear in the total length of the media entry names, however deeply they nest | Takes no `Context` |
| `merge.Individuals`, `Families`, `Sources`, `Repositories`, `Media` | Quadratic in the level-1 substructures of the two records merged, and in the lines under two substructures folded together | Before each record and each substructure of `drop`, and before returning |
| `merge.FoldRepeatedEventsContext`, `RepeatedEventsContext` | Quadratic in one record's same-tag events: they are compared pairwise | Before each record and each level-1 substructure compared; the folds also while copying and before returning. `FoldRepeatedEvents` and `RepeatedEvents` take no `Context` |
| `merge.FoldRepeatedNamesContext`, `RepeatedNamesContext` | Quadratic in one individual's names | As the event searches. `FoldRepeatedNames` and `RepeatedNames` take no `Context` |

A call that takes a `Context` returns its error at its next check after the
deadline has passed. The merges of two records, and the searches for
repeated events and names, also check once more before returning, so they
never return a result after it. For them the deadline is what bounds a large
record: they return within about one substructure's comparison of it, which a
scale test holds to on one individual of 50,000 events or names. The calls that take no `Context` need a cap on the record's size, or on
the input's.

## Sizing `io.LimitReader`

Choose a memory budget per request, then cap the input it may read. The rule
differs by API because what is held differs:

| API | Holds | Worst case measured | Input limit for a memory budget *M* |
|-----|-------|---------------------|-------------------------------------|
| `decoder.Decode`, `DecodeWithOptions`, `DecodeWithDiagnostics` | The whole document | 200× peak, 185× retained | *M* / 225 |
| With `MaxValues` set to *M* / 4096 and `MaxDiagnostics` to 1000: `decoder.DecodeWithOptions`, `DecodeWithDiagnostics`, and each record passed to `DecodeRecord` | The input's lines, and at most that many typed values | 105× peak, 85× retained, 0× after an error | *M* / 125 |
| With `MaxValues` set to *M* / 4096 and `MaxDiagnostics` to 1000: `decoder.DecodeRecords`, and each record of `DecodeStream` | As above; `DecodeRecords` builds each typed value twice | 200× peak, 95× retained, 0× after an error | *M* / 250 |
| `decoder.DecodeRecords` | The whole fragment's records, built twice, and, when the target document's encoding is single-byte (ANSEL, a code page), the fragment's bytes as read (1× more) | 375× peak, 185× retained | *M* / 425 |
| `decoder.DecodeHeader` | The fragment's header, and its bytes as read, as `DecodeRecords` | As `Decode`, plus 1× for those bytes | *M* / 225 |
| `parser.Parse`, `ParseWithOptions` | Every line | 25× | *M* / 30 |
| `parser.Records`, `RecordIterator`, `RecordsWithOffset`, `LazyParser.FindRecord` | One record at a time | 25× | *M* / 30 |
| The same, each record passed to `decoder.DecodeRecord` | One record and its typed form | 200× peak, 195× retained | *M* / 225 |
| `parser.LazyParser.BuildIndex` | One index entry per record with an XRef | 39× | *M* / 45 |

The "225" rule exists because a file of short lines that each become a typed
value (`1 CHR`, `1 SSN`, `1 NAME`, a bare `0 FAM`) costs up to 200× its size,
and it rejects large honest files, which cost 15–20×. `DecodeOptions.MaxValues`
eases that trade. It counts the typed records, events, attributes, names,
family links, citations, associations and LDS ordinances a decode builds, and
stops with `decoder.ErrTooManyValues` and no document once it passes the
limit. The worst input is then one that stays just under it: as many
`1 CHR` lines as it allows, some with a bare `ADDR` and `PLAC`, and the rest
lines it does not count (addresses, places, media links, unknown tags). Lines
that each raise a diagnostic cost as much again until `MaxDiagnostics` is
reached, so set both. A 1 GB budget then allows an 8 MB input and 250,000
values, not 4.4 MB. `decoder/memory_claims_test.go` holds the decoder to
these rows.

`PreserveLayout` is outside every figure in the table: a file of blank lines
peaked at up to 420× with it set, with or without `MaxValues`. Allow
*M* / 450 for untrusted input, or leave it unset.

The streaming rows need a limit as strict as the batch ones. They hold one
record at a time, but nothing stops one record being the whole input, so only
the input limit bounds the largest record. Their advantage is the typical
case: a 24 MB file of ordinary records peaked at about 4 MB through
`parser.Records` and 89 MB through `parser.Records` and `DecodeRecord`,
against 443 MB through `Decode`.

```go
const budget = 512 << 20 // 512 MiB per request
const limit = budget / 225

lr := &io.LimitedReader{R: upload, N: limit + 1}
doc, err := decoder.DecodeWithOptions(lr, opts)
if lr.N == 0 { // read past the limit
    return nil, errors.New("upload too large")
}
if err != nil {
    return nil, err
}
```

Read one byte past the limit, as above, so a file that is too large is
reported as such rather than decoded truncated: `io.LimitReader` alone stops
silently, and a truncated GEDCOM file usually still decodes.
