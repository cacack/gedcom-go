# Decode memory, measured (issue #1139)

**Date:** 2026-12-20
**Report Type:** Point-in-time measurement. No library behavior changed.

## Result

`decoder.Decode` retains about 28 bytes of heap per input byte on a file of
short lines (16 bytes a line), and allocates about 44 bytes per input byte
over one call. Nothing was changed. The reduction candidates below need their
own design and review, because most of them touch the dual storage of ADR 0003
(each line kept as a `Tag` and as typed fields).

## Benchmark

`BenchmarkDecodeMemory` in `decoder/memory_bench_test.go` decodes a generated
file of 20,000 individuals and 20,000 families: 4,381,042 bytes, 270,006 lines.
The file has the shape described in the issue. Each individual has `NAME`,
`SEX`, `BIRT` with `DATE` and `PLAC`, `DEAT` with `DATE`, a `FAMC` and a `FAMS`.
Each family has `HUSB` and one or two `CHIL`. It reports, beside B/op:

- `alloc-B/in-B`: bytes allocated by one decode, per input byte.
- `retained-B/in-B`: heap still held after the decode returns, per input byte,
  read after a collection with the document kept live.

```
go test -bench BenchmarkDecodeMemory -run '^$' -benchmem -count 3 ./decoder/
```

Go 1.25.11, linux/amd64, three runs, identical in the metrics:

| Metric | Value |
|--------|-------|
| Allocated per decode | 194.7 MB, 1,701,470 allocations |
| `alloc-B/in-B` | 44.4 |
| `retained-B/in-B` | 28.3 (about 124 MB retained) |

Unverified: peak memory. The benchmark does not sample it. The 43× in the issue
is peak resident memory of the CLI process on a 37 MB file.

## Heap profile

Regenerate with:

```
go test -bench BenchmarkDecodeMemory -run '^$' -benchtime 1x -memprofile mem.out -memprofilerate 1 -o decoder.test ./decoder/
go tool pprof -sample_index=inuse_space -top decoder.test mem.out
```

Top holders by retained bytes (129.5 MB in use):

| Flat | Share | Function |
|------|-------|----------|
| 40.0 MB | 30.9% | `decoder.parseEvent` |
| 21.7 MB | 16.8% | `decoder.parseIndividual` |
| 14.4 MB | 11.1% | `decoder.newTag` |
| 13.0 MB | 10.0% | `decoder.parseFamily` |
| 12.5 MB | 9.7% | `decoder.parsePersonalName` |
| 7.5 MB | 5.8% | `decoder.parsePlaceDetail` |
| 6.9 MB | 5.3% | `gedcom.parseDate` |
| 4.7 MB | 3.6% | `bufio.(*Scanner).Text` |
| 3.8 MB | 2.9% | `decoder.newRecord` |
| 3.3 MB | 2.6% | `decoder.buildRecords` |

By cumulative size, `populateEntities` holds 101.6 MB (78%): the typed
entities. Building the records holds 23.2 MB (18%): the `Tag` tree. The typed
side is about four times the line side.

By allocation (`alloc_space`, 389 MB, includes garbage), the largest are
`parseEvent` 78 MB, `parseIndividual` 43 MB, `strings.Fields` 39 MB,
`Parser.ParseLine` 33 MB and `newTag` 28 MB.

## Reconciling with 43×

`docs/guides/untrusted-input.md` states about 18× peak and 15× retained for
typical records, and about 35× peak for 4-byte lines. This file sits between
them.

- **Input shape.** At 16 bytes a line, retained heap is 28×, against 15× for
  typical records. Per-line and per-entity overhead does not shrink with short
  lines, so the ratio rises as lines get shorter. The issue's file averages 14
  bytes a line, so it is shorter still.
- **Resident memory against heap.** The issue's figure is process peak resident
  memory. The Go runtime holds more than the live heap: garbage not yet
  collected, and freed spans not yet returned to the system. This record does
  not measure that gap. Unverified: run the CLI on a regenerated 37 MB file.
- **New.** Nothing found. Retained heap here is consistent with the existing
  table once line length is accounted for.

## Reduction candidates

Sizes are the profile's flat bytes on this file, an upper bound on what a
change could save. None is built.

1. **Typed event structs and their strings** (`parseEvent`, 40.0 MB of 129.5).
   Largest single holder. Each event carries its date text, parsed date and
   place detail beside the `Tag` lines it came from. Sharing the strings with
   the `Tag` values, or parsing dates lazily, could save part of it. Touches
   ADR 0003 and the Lossless Representation principle.
2. **`Tag` allocation** (`newTag`, 14.4 MB). One struct per line. Interning
   repeated tag names and values would shrink the strings but not the struct.
3. **`parseIndividual` and `parseFamily`** (34.7 MB together). Slice growth and
   per-record fields. Presizing slices from counts of child lines could save
   some of it.
4. **`bufio.Scanner.Text`** (4.7 MB retained). Each line's text is copied from
   the scanner buffer and retained by the `Tag`. Substring sharing is possible
   but would pin larger buffers.
5. **`strings.Fields` in allocation** (39 MB allocated, none retained). Not a
   retention cost, but 10% of bytes allocated.

## Follow-up issue

Suggested title: Reduce retained memory of Decode on short-line files.

Scope: take candidates 1 and 3 first. Measure with `BenchmarkDecodeMemory`,
and compare `retained-B/in-B` before and after (28.3 now). Do not drop any
line or text that round-trip tests rely on. Review against ADR 0003.
