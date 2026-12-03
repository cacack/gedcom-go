# Migrating from v2 to v3

v3.0.0 removes API that v2 had already marked superseded, and fixes option
fields whose zero value did the opposite of what their documentation
promised. Most migrations are a deletion.

Every entry gives the old form, the new form, and — where the
compiler cannot tell you — the value mapping.

**Upgrade to `v2.5.0` before you start.** It is the last v2 minor, and it exists
to make this migration a staged one: it carries the replacements that postdate
`v2.4.0` and marks almost every symbol v3 removes as `// Deprecated:`, so your
tooling lists the call sites and each one can be converted, tested and shipped
while still on v2. Four exceptions, listed under
[Straight removals](#straight-removals), carry no marker and must be found by
grep. What is left at the v3 upgrade is then the module path and the
changes that genuinely have no v2 form.

> **Read the value mappings, not just the names.** Several changes on this page
> alter what a value *means* — a boolean inverts, a constant is renumbered, an
> empty string stops meaning "empty", an `int` becomes a `*int` so that zero
> stops meaning absent, and a scalar that held the *last* repeated value
> becomes a slice whose index 0 is the *first*. Where the change is a rename,
> the mechanical fix (rename the identifier, keep the value) can produce
> working code with the opposite behaviour and no error.

## Module path

v3 changes the import path, as Go's Semantic Import Versioning requires:

```go
import "github.com/cacack/gedcom-go/v3/decoder"   // was .../v2/decoder
```

`go get github.com/cacack/gedcom-go/v2@latest` will never resolve to v3 — the
`/v2` and `/v3` paths are different modules to the toolchain. Update the import
path, then `go get github.com/cacack/gedcom-go/v3@latest`.

## Changes that invert or remap a value

These are the ones to read carefully. The compiler flags the identifier; it
says nothing about the value.

### `encoder.EncodeOptions.PreserveUnknownTags` → `DropUnknownTags`

The field's polarity is inverted so that the zero value preserves data.

| v2 | v3 |
|----|----|
| `PreserveUnknownTags: true` | **omit the field** — it is now the default |
| `PreserveUnknownTags: false` | `DropUnknownTags: true` |

```go
// v2
opts := &encoder.EncodeOptions{LineEnding: "\n", PreserveUnknownTags: true}

// v3 — the term is gone, not renamed
opts := &encoder.EncodeOptions{LineEnding: "\n"}
```

Renaming the identifier while keeping `true` silently strips every custom tag
and every custom-tag-typed record from your output. There is no error and no
diagnostic; the file just comes back smaller.


### `encoder.EncodeOptions.LineEnding` defaults when empty

| v2 | v3 |
|----|----|
| `LineEnding: ""` wrote every line with no separator | `LineEnding: ""` writes `"\n"` |

In v2 an empty `LineEnding` produced a single unparseable line — the whole
document concatenated — so no correct program relied on it. If you set it
explicitly to `"\r\n"` or `"\n"`, nothing changes.

Together with `DropUnknownTags` above and `MaxLineLength` (which already
defaulted to 248), this makes a bare `&encoder.EncodeOptions{}` lossless in
full: every field's zero value is now the safe one.


### `Document.Subset` always includes the header's submitter

| v2 | v3 |
|----|----|
| Submitter included only if a seeded record referenced it | Submitter always pulled into the closure |
| `Subset(nil)` returned a document with zero records | `Subset(nil)` returns the submitter record, plus anything it references |
| `Header.Submitter` cleared unless already in the closure | `Header.Submitter` preserved whenever it resolves to a `SUBM` record |

A subset's header used to be able to name a submitter the subset did not
contain, so the pointer was dropped to keep the result self-contained. v3 keeps
the pointer and carries the record instead, which is the other way to stay
self-contained and the one that loses nothing.

The consequence is that **every** subset gains a record. If you assert on
`len(sub.Records)`, add one for the submitter. If you used `Subset(nil)` as an
idiom for "empty document with the header", build the document directly instead:

```go
// v2 idiom
shell, _ := doc.Subset(nil)

// v3 equivalent
shell := &gedcom.Document{Header: doc.Header.Clone(), XRefMap: map[string]*gedcom.Record{}}
```

Two narrower changes ride along. A header pointer naming a record that is not a
`SUBM` is now treated as unresolvable and cleared, where v2 would have pulled
that unrelated record in. And a value that is not pointer-shaped — notably
7.0's `@VOID@` — is carried through rather than cleared, so the typed field and
the raw `1 SUBM` tag no longer disagree.

**Privacy:** a submitter record carries whatever `Address`, `Phone` and `Email`
the source recorded. Those details are now in every extract. If you subset in
order to share a branch with someone, clear or replace the submitter record
first.


### `encoder` writes hand-built header fields in grammar order

| v2 | v3 |
|----|----|
| `GEDC, CHAR, SOUR, LANG` | `SOUR, DATE, SUBM, GEDC, CHAR, LANG` (5.5/5.5.1) |
| | `GEDC, SOUR, DATE, SUBM, CHAR, LANG` (7.0) |
| A hand-built `Header.Submitter` emitted no `1 SUBM` line | `1 SUBM` is emitted |
| `Header.Date` was a `time.Time` and emitted no `1 DATE` line | `1 DATE` is emitted verbatim when non-empty (see [`Header.Date` is now `string`](#headerdate-is-now-string)) |

This affects only documents with no raw `Header.Tags` — anything you decoded is
written from its tags and is byte-identical to v2. For a header you assembled in
memory, v2's order violated the 5.5 grammar, and a `Submitter` you set was
silently dropped.

Because SOUR, CHAR and LANG move relative to each other, the bytes change for
every hand-built header, including one that sets no `Submitter`. If you have
golden files or byte-equality assertions over encoder output for hand-built
documents, regenerate them.


### `converter.ConvertOptions.PreserveUnknownTags` split in two

The old field's name was wrong: it never preserved anything. Nothing is dropped
by the converter either way. It gated two unrelated things, which are now
separate fields that each say what they do.

| v2 | v3 |
|----|----|
| `PreserveUnknownTags: true` | `ReportPreservedTags: true` **and** `MapEXIDToVendorTags: true` |
| `PreserveUnknownTags: false` | omit both — `false` is each field's zero value |

- `ReportPreservedTags` — itemises each preserved vendor/unknown tag in the
  conversion report. Report-only; no output byte depends on it.
- `MapEXIDToVendorTags` — on a 7.0 downgrade, maps a FamilySearch ARK EXID to
  `_FSFTID` rather than recording it as data loss.

Note that this field shared a name with `encoder.EncodeOptions.PreserveUnknownTags`
while meaning something entirely different — the encoder's really did drop tags.
After v3 no identifier by that name remains anywhere in the module.

`nil` still means `DefaultOptions()`. Any non-nil pointer is taken exactly as
written, so a literal that omits a field gets that field's zero value — start
from `DefaultOptions()` when changing one setting:

```go
opts := converter.DefaultOptions()
opts.StrictDataLoss = true
```

This is deliberately *not* smart about a wholly zero `&ConvertOptions{}`. An
earlier draft substituted the defaults for it, which read as friendlier but made
"every option off" impossible to express — the literal for it is the zero
struct.

### `SourceCitation.Quality` is now `*int`

| v2 | v3 |
|----|----|
| `cite.Quality` (an `int`) | `cite.Quality` (a `*int`) — nil check, then dereference |
| `Quality: 3` | `q := 3; Quality: &q` |
| absent, or `Quality: 0` | `nil` means absent; `&zero` means a real `QUAY 0` |

`QUAY` is an enumeration whose `0` is a meaningful assertion — "unreliable
evidence or estimated data" — not an absence. As an `int` its Go zero value
collided with that, and the encoder resolved the ambiguity in favour of absent
by emitting the tag only when `Quality > 0`. So `1 QUAY 0` decoded fine and then
vanished on re-encode, and no caller could assert "unreliable" at all.

```go
// v2
if cite.Quality > 0 {
    fmt.Println("quality:", cite.Quality)
}

// v3
if cite.Quality != nil {
    fmt.Println("quality:", *cite.Quality)
}
```

Byte round-trips were never affected, because `Record.Tags` is authoritative on
encode. The loss showed on hand-built documents, the converter, and anything
that clears `Tags`.

> **The compile error has a wrong mechanical fix.** If the value comes from a
> function that returns `0` to mean "no quality recorded", taking its address
> turns that into a *positive* `QUAY 0` — "unreliable evidence or estimated
> data" — on every such citation. v2's `> 0` guard hid the conflation; v3 emits
> it. Keep the pointer nil in the unset branch:
>
> ```go
> // WRONG: 0 might mean "unset", and this now asserts "unreliable".
> q := mapQuality(x)
> cite.Quality = &q
>
> // RIGHT: only take the address when a rating was actually determined.
> if q, ok := mapQuality(x); ok {
>     cite.Quality = &q
> }
> ```
>
> Symmetrically on read, `cite.Quality` is nil for a citation with no `QUAY`,
> so a helper taking a bare `int` must become `*int` and handle nil rather than
> dereferencing.

### `validator.Strictness` renumbered

`StrictnessNormal` is now the zero value, so an options struct that never
mentions `Strictness` reports errors *and* warnings — which is what the
documentation always promised.

| Constant | v2 value | v3 value |
|----------|----------|----------|
| `StrictnessNormal` | 1 | **0** |
| `StrictnessRelaxed` | 0 | **1** |
| `StrictnessStrict` | 2 | 2 |

Code that names the constants needs no change. Code that **persisted the
integer** — a config file, a database column, a JSON payload — must remap it,
because a stored `0` meant Relaxed under v2 and means Normal under v3. There is
no compiler signal for this.

### `MediaObject.NoteXRefs` and `.SharedNoteXRefs` no longer overlap

**Nothing announces this one.** Both fields keep their name and their
`[]string` type, so the compiler is silent and `make api-check` reports no
entry at all. Unlike the `Notes` removal below, which is a compile error
everywhere it bites, a clean build tells you nothing about whether this one
affects you — read the call sites.

| v2 | v3 |
|----|----|
| `NoteXRefs` held `NOTE` **and** `SNOTE` pointers | `NoteXRefs` holds `NOTE` pointers only |
| `SharedNoteXRefs` repeated the `SNOTE` pointers already in `NoteXRefs` | `SharedNoteXRefs` holds the `SNOTE` pointers, and is now the only field that does |

The decoder used to append every `SNOTE` pointer to *both* slices, so the two
overlapped and their concatenation listed every shared note twice. In v3 they
partition a media object's note pointers: disjoint, and together complete.
`MediaObject` is the only type with a `SharedNoteXRefs` field, so nothing else
is affected.

Two caller shapes need attention. Reading `NoteXRefs` alone:

```go
// v2 — this saw shared-note pointers too
for _, x := range obj.NoteXRefs { /* NOTE and SNOTE pointers */ }

// v3 — read both, or the SNOTE pointers are silently lost
for _, x := range obj.NoteXRefs       { use(doc.GetNote(x)) }
for _, x := range obj.SharedNoteXRefs { use(doc.GetSharedNote(x)) }
```

And concatenating the two:

```go
// v2 — the concatenation double-counted every shared note, so callers deduped
all := dedupe(append(slices.Clone(obj.NoteXRefs), obj.SharedNoteXRefs...))

// v3 — keep the concatenation, delete the dedupe
all := append(slices.Clone(obj.NoteXRefs), obj.SharedNoteXRefs...)
```

**Delete the dedupe rather than changing which slices you read.** The
duplication it removed no longer exists, so all it can discard now is a
*genuine* repeat — the same note pointed at twice by one media object.

If you carry media objects that predate the partition — persisted, serialized and
rehydrated, or copied out of a v2 decode — you do not have to audit them by hand.
The validator reports the v2 shape as `OVERLAPPING_NOTE_POINTERS`, a warning
raised once per pointer listed in both slices:

```go
issues := validator.New().ValidateNotePointers(doc) // or ValidateAll(doc)
```

It reports the *overlap* only. The genuine repeat above — one slice naming the
same note twice — is not reported, because it is not a violated invariant: the
file said it twice. Nor is it a v2-only signal; a current decode raises the same
warning for an `OBJE` carrying both `NOTE @N1@` and `SNOTE @N1@`.

Run it through the document-level validator shown above. `StreamingValidator`
handles individual, family and source records only, so it never reports this
code — auditing a large file that way gives a false all-clear.

`obj.AllNotes(doc)` returns the same notes as before, once each. The dedupe it
used to run internally existed only to undo the duplication, and is gone for
the same reason.

Encoder output is unchanged **for a decoded document re-encoded from its
`Record.Tags`**, which is the common case — the raw tags win when non-empty, so
the typed writers are not consulted at all and decode-then-encode still writes
the same bytes. Two qualifications apply on the typed path (a hand-built
document, or one whose `Tags` you cleared):

- The encoder writes `NoteXRefs` before `SharedNoteXRefs`, so a record whose
  source had `SNOTE` ahead of `NOTE` re-encodes with the two reordered.
- A `MediaObject` you carried across from v2 — persisted, serialized to JSON, or
  copied out of a v2 decode — holds each SNOTE pointer in *both* slices, because
  that is what the v2 decoder produced. Nothing detects this, and the dedupe that
  used to absorb it is gone, so it now yields a duplicate note. **Drop the
  duplicates once when you migrate such a value**; a freshly decoded document is
  already correct.

Only code that reads the two fields directly needs a change.

### `DecodeOptions.StrictMode` governs every decode entry point

In v2 only `DecodeWithDiagnostics` read `StrictMode`. `Decode` and
`DecodeWithOptions` ignored it and always failed on the first malformed line —
the opposite of what the field's documentation promised. v3 honours it
everywhere, and `Decode` uses the default (`StrictMode: false`).

For `Decode(r)` and `DecodeWithOptions` with `StrictMode: false`:

| Input | v2 | v3 |
|----|----|----|
| Some lines malformed (skipped by recovery) | `nil, err` | document, `nil` |
| Level jump, e.g. `1 BIRT` then `3 DATE` | document with the original levels, `nil` | document with the level clamped to `2`, `nil` |
| Every line malformed | `nil, *parser.ParseError` | empty document, error wrapping the first `*parser.ParseError` |
| Read or charset failure after some lines | `nil, err` | partial document, `err` |

`DecodeWithOptions` with `StrictMode: true` behaves exactly as v2's `Decode`
did in every row, and `DecodeWithDiagnostics` is unchanged.

No signature changed, so the build passes and `make api-check` is clean. Three
things change silently:

- An error branch you relied on stops firing.
- A document can now arrive together with an error; check `err` before trusting
  the document, not `doc != nil`.
- The level-jump row is the easiest to miss. v2 already returned no error for
  it, so a caller who never saw an error from it is still affected: the tree
  shape now differs from the source. `DecodeWithDiagnostics` reports each
  clamp as `CodeBadLevelJump`.

The every-line-malformed error still unwraps to the parser's structured error
(`errors.As(err, &parseErr)` works); only its message gains a prefix.

If you depended on `Decode` or `DecodeWithOptions` rejecting malformed input or
preserving level jumps, ask for strict mode explicitly:

```go
// v3 — fail on the first malformed line, as v2's Decode did
doc, err := decoder.DecodeWithOptions(r, &decoder.DecodeOptions{StrictMode: true})
```

A lenient decode returns a nil error even when it recovered from or skipped
lines. Use `DecodeWithDiagnostics` to see what was recovered.

#### Known downstream call sites

- my-family `internal/gedcom/exporter.go` (`encodeDowngraded`) re-decodes its
  own encoder output with `decoder.Decode` and treats an error as an export
  failure. Under v3 a malformed line in that output would be recovered
  silently rather than fail the export; switch the call to `StrictMode: true`
  to keep the check.
- This library's own `gedcom/testing.CheckRoundTrip` and `AssertRoundTrip`
  were switched to strict decoding for both passes, so they keep failing on
  malformed input. Lenient recovery would otherwise rewrite the input before
  the comparison and report no loss.

### `validator.DuplicateConfig` zero values now mean the defaults

In v2 a partial literal such as `&validator.DuplicateConfig{MinConfidence: 0.9}`
silently switched off name normalization and the given-name gate, because only
`MaxGroupSize` treated zero as "use the default". In v3 every field does, so a
partial literal changes only the fields it names.

**Name normalization is inverted.** `NormalizeNames` is gone; its opposite
`DisableNameNormalization` takes its place, so the zero value normalizes.

| v2 | v3 |
|----|----|
| `NormalizeNames: true` | **omit the field** — it is now the default |
| `NormalizeNames: false`, written out | `DisableNameNormalization: true` |
| `NormalizeNames` omitted from a literal (so `false`) | **omit the field** — you now get normalization, which is what the field documented; add `DisableNameNormalization: true` only if you relied on case- and accent-sensitive grouping |

Renaming the identifier while keeping `true` turns normalization *off*:
`"Smith"` and `"smith"` land in different surname groups and never pair.

**Numeric thresholds default from zero.** `MinNameSimilarity`,
`MinConfidence` and `MaxBirthYearDiff` follow the rule `MaxGroupSize` already
used: `0` selects the default, a negative value is an explicit zero, and a
positive value is used as given. The new untyped constant
`validator.ZeroThreshold` (`-1`) names the negative case.

| Field | v2 value | v2 meaning | v3 spelling of the same meaning |
|-------|----------|------------|---------------------------------|
| `MinNameSimilarity` | `0` (set or omitted) | no given-name gate | `ZeroThreshold` |
| `MinConfidence` | `0` (set or omitted) | report every pair that passes the gates | `ZeroThreshold` |
| `MaxBirthYearDiff` | `0` (set or omitted) | only an identical birth year earns credit | `ZeroThreshold` |
| any of the three | `0` in v3 | — | the default: `0.8`, `0.7` and `2` respectively |
| any of the three | positive | used as given | unchanged |

Since v3.7.0 `MaxBirthYearDiff` is also a veto
([#728](https://github.com/cacack/gedcom-go/issues/728)): two exact birth years
further apart than it rule a pair out, so under `ZeroThreshold` any difference
between exact years drops the pair rather than only withholding credit. To keep
birth years from ever vetoing, set a large positive value instead.

If you wrote a partial literal, you almost certainly wanted the v3 behaviour
and need to do nothing. Only a literal that set one of these fields to `0` *on
purpose* needs `ZeroThreshold`.

```go
// v2 — the partial literal quietly ran with normalization off and no name gate
cfg := &validator.DuplicateConfig{MinConfidence: 0.9}

// v3 — the same literal now keeps every other default
cfg := &validator.DuplicateConfig{MinConfidence: 0.9}

// v3 — the v2 behaviour, spelled out
cfg := &validator.DuplicateConfig{
    MinConfidence:            0.9,
    MinNameSimilarity:        validator.ZeroThreshold,
    MaxBirthYearDiff:         validator.ZeroThreshold,
    DisableNameNormalization: true,
}
```

**`RequireExactSurname` is removed.** It was never honoured: surnames always
had to match exactly (after normalization) whichever way it was set. Delete the
field; behaviour does not change.

**`DefaultDuplicateConfig()` returns `*DuplicateConfig`**, like
`DefaultDateLogicConfig()` and every `DefaultOptions()` in the library. The
compiler flags each call site; drop the `&`:

```go
// v2
cfg := validator.DefaultDuplicateConfig()
cfg.MinConfidence = 0.9
v := validator.NewWithConfig(&validator.ValidatorConfig{Duplicates: &cfg})

// v3
cfg := validator.DefaultDuplicateConfig()
cfg.MinConfidence = 0.9
v := validator.NewWithConfig(&validator.ValidatorConfig{Duplicates: cfg})
```

#### Known downstream call sites

my-family is not checked out alongside this repository, so its use of
`DuplicateConfig` has not been audited. Search it for `DuplicateConfig`,
`NormalizeNames`, `RequireExactSurname` and `DefaultDuplicateConfig` and apply
the tables above.

### Negative assertions are no longer read as events

A GEDCOM 7.0 negative assertion (`1 NO DEAT`, optionally with a `DATE`
period) records that an event did **not** happen. It decodes into
`Individual.Events` / `Family.Events` as an ordinary `Event` with
`IsNegative: true` — unchanged in v3 — but several library readers ignored the
flag and treated it as the event itself. They now skip it. No signature
changed, so nothing fails to compile; the answers differ for any document
carrying `NO` lines:

| Reader | v2 on `1 NO DEAT` / `2 DATE FROM 1900 TO 1910` | v3 |
|--------|------------------------------------------------|----|
| `Individual.BirthEvent`, `DeathEvent` | the first `BIRT`/`DEAT` event, negated or not | the first one that is not negated; `nil` when only a `NO` exists |
| `Individual.BirthDate`, `DeathDate` | the `NO` event's date period | the date of the first non-negated event, or `nil` |
| `validator` date logic (`DEATH_BEFORE_BIRTH`, `MARRIAGE_BEFORE_BIRTH`, `IMPOSSIBLE_AGE`, `CHILD_BEFORE_PARENT`, `UNREASONABLE_PARENT_AGE`) | fired on a negated death, birth or marriage — e.g. an `ERROR` for "death before birth" on a person merely asserted *not* to have died before birth | negated events are ignored |
| `validator.QualityReport` | a `NO BIRT`/`NO DEAT` counted toward `IndividualsWithBirthDate`/`IndividualsWithDeathDate` (suppressing `MISSING_BIRTH_DATE`), and a place under a `NO` event toward `IndividualsWithPlaces` | not counted |
| `validator` duplicate detection | compared a `NO BIRT` period as a birth year | compares only a real birth |
| `converter` 7.0 → 5.5 / 5.5.1 | reported `NO tags` as data loss but still wrote `1 NO DEAT` into the output, which is invalid 5.x | drops the `NO` line and its subordinates from `Record.Tags` and the negated event from the typed model, and reports it; a document built in code (no raw tags) is now reported too, so with `StrictDataLoss` it now fails where v2 converted it |

If you relied on `DeathEvent()` returning a `NO DEAT`, read
`indi.NegativeAssertions()` instead. Code of your own that ranges over
`Events` and treats each entry as something that happened should switch to
`OccurredEvents()` or test `IsNegative`.

## Retypes

A field keeps its name and its meaning but changes its type. The build fails
wherever a call site names a field of the retyped value, so the compiler hands
you most of the list — apply the mapping below rather than the first fix that
compiles. It does not hand you the whole list; see the caveat in each entry.

### `Individual.SpouseInFamilies` is now `[]FamilyLink`

| v2 | v3 |
|----|----|
| `SpouseInFamilies []string` — family XRefs | `SpouseInFamilies []FamilyLink` — the XRef plus the link's own subordinates |

`ChildInFamilies` made this move in v2; the two halves now match. `FAMC` and
`FAMS` are one `FAM-LINK` structure in both 5.5.1 and 7.0, but only the child
half carried the `NoteXRefs`/`InlineNotes` fields, so a `NOTE` or `SNOTE` under
a `FAMS` line was dropped on the typed path. A spouse link's notes now survive a
decode and re-encode exactly as a child link's do.

Ranging over the slice needs the XRef taken off the link:

```go
// v2
for _, famXRef := range ind.SpouseInFamilies { use(doc.GetFamily(famXRef)) }

// v3
for _, link := range ind.SpouseInFamilies { use(doc.GetFamily(link.FamilyXRef)) }
```

**Every site that names a field is a compile error** — `link.FamilyXRef` has no
`[]string` form, so direct field access cannot survive the retype silently.

**A clean build is still not proof you found them all.** A site that passes the
slice somewhere as a whole — rather than naming a field of it — never stops
compiling, and its output changes underneath:

```go
// Compiles before and after. Was "[@F1@]", now "[{@F1@  [] []}]".
fmt.Printf("%v\n", ind.SpouseInFamilies)
```

The same silence covers any `any`/`interface{}` hand-off and a `text/template`
`{{range .SpouseInFamilies}}` whose body prints the element. Anything
serialising `Individual` with `encoding/json` or `encoding/gob` also changes
wire shape with no build error:

```text
v2: ["@F1@"]
v3: [{"FamilyXRef":"@F1@"}]
```

The JSON on the `v3` lines of this guide is what v3.9.0 and later write. The
model carried no `json` struct tags before v3.9.0, so v3.0.0 to v3.8.0 also
write each empty member (here `"Pedigree":"","NoteXRefs":null,"InlineNotes":null`);
see [JSON Struct Tags](../../FEATURES.md#json-struct-tags).

`len(ind.SpouseInFamilies)` is the reassuring case: still one entry per `FAMS`
line, so a count does not change.

This repository had to hand-fix its own `examples/query` for exactly this — the
compiler flagged nothing. **Grep for `SpouseInFamilies` as well as building.**

`FamiliesAsSpouse(doc)` is unaffected by the retype — it still takes a
`*Document` and returns `[]*Family`. The method is renamed, though; see below.

`FamilyLink.Pedigree` is meaningless on a spouse link: neither 5.5.1 nor 7.0
defines `PEDI` under `FAMS`. It is present only because both link kinds share
one struct, and the encoder still writes it when set, so that malformed input
round-trips. Do not read it off a spouse link. Decoding one now also records an
`INVALID_VALUE` diagnostic, so the anomaly is reportable rather than merely
preserved.

**Expect more decode diagnostics on some files.** In v2 nothing subordinate to a
`FAMS` line was ever visited, so nothing under it could be reported. v3 parses
those subordinates, and any tag there that is not `PEDI`, `NOTE`, `SNOTE`,
`STAT`, or a `_`-prefixed vendor extension now yields an `UNKNOWN_TAG` warning —
once per occurrence. A vendor export carrying, say, `2 SOUR` under every `1 FAMS`
can gain a large number of warnings on input that decoded quietly before. No
data is lost either way: the raw tags were preserved in v2 and still are. If you
surface diagnostics to end users, check the volume before shipping the upgrade.

### `Attribute.Type` is now `AttributeType`

| v2 | v3 |
|----|----|
| `Type string` — the raw GEDCOM tag | `Type AttributeType` — the same tag, as a defined string type |

The value is unchanged; only the static type moves. `Attribute` now has named
constants the way `Event` has `EventType`, so an occupation can be found by
name rather than by a raw tag — see `EventOccupation` under Straight removals.

| Constant | Tag | Constant | Tag |
|----------|-----|----------|-----|
| `AttributeOccupation` | `OCCU` | `AttributeReligion` | `RELI` |
| `AttributeCaste` | `CAST` | `AttributeNumberOfChildren` | `NCHI` |
| `AttributePhysicalDescription` | `DSCR` | `AttributeNumberOfMarriages` | `NMR` |
| `AttributeEducation` | `EDUC` | `AttributeProperty` | `PROP` |
| `AttributeIDNumber` | `IDNO` | `AttributeFact` | `FACT` |
| `AttributeNationality` | `NATI` | | |
| `AttributeSSN` | `SSN` | | |
| `AttributeTitle` | `TITL` | | |

**Most call sites keep compiling.** An untyped literal converts implicitly, so
`attr.Type == "OCCU"`, `case "EDUC":` and `&gedcom.Attribute{Type: "NCHI"}` are
all still valid; switch them to the constants at your leisure. The build breaks
only where a value crosses between a `string` variable and the field:

| v2 | v3 |
|----|----|
| `var tag string = attr.Type` | `tag := string(attr.Type)` |
| `attr.Type == tagVar` (a `string`) | `attr.Type == gedcom.AttributeType(tagVar)` |
| `&gedcom.Attribute{Type: tagVar}` | `&gedcom.Attribute{Type: gedcom.AttributeType(tagVar)}` |
| `m[attr.Type]` with `m map[string]T` | `m[string(attr.Type)]`, or key the map by `AttributeType` |

Every one of those is a compile error, and the conversion is the whole fix — it
changes no value. Output does not change either: `%v`, `encoding/json` and
`text/template` render the field exactly as before.

`AttributeType` does not exist in `v2.5.0`, so this retype cannot be staged;
the conversions above arrive with the upgrade.

### `Header.Date` is now `string`

| v2 | v3 |
|----|----|
| `Date time.Time` — never populated; always the zero value | `Date string` — `HEAD.DATE` verbatim, e.g. `"7 AUG 2026"`; `""` when the header has none |

In v2 the decoder never read `HEAD.DATE` into this field and the encoder never
wrote it, so every decoded document carried `0001-01-01 00:00:00 +0000 UTC` — a
plausible-looking timestamp that meant nothing. v3 keeps it the way every other
GEDCOM date in the model is kept (`Event.Date`, `ChangeDate.Date`, …): the raw
`DATE_EXACT` string, so it round-trips losslessly (ADR 0001). The decoder
populates it, and a hand-built header with no `Tags` now gets a `1 DATE` line
(see [the header-order entry](#encoder-writes-hand-built-header-fields-in-grammar-order)).

Parse it if you want a structured value:

```go
// v2
t := doc.Header.Date // always the zero time.Time

// v3
if doc.Header.Date != "" {
    d, err := gedcom.ParseDate(doc.Header.Date) // *gedcom.Date
    if err == nil {
        if t, err := d.ToTime(); err == nil { // Gregorian, complete dates only
            _ = t
        }
    }
}
```

| v2 call site | v3 |
|----|----|
| `h.Date.IsZero()` | `h.Date == ""` |
| `h.Date.Format(layout)` | `h.Date` as written, or `ParseDate` then format the `*Date` |
| `h.Date.Equal(u)` | `h.Date == s` — compares the text, which is what the file said |
| `Header{Date: time.Now()}` | `Header{Date: strings.ToUpper(time.Now().Format("2 Jan 2006"))}` |

**`HEAD.DATE.TIME` has no typed field.** It stays in `Header.Tags`, which is
what a decoded header is encoded from, so it round-trips byte-identically. A
header you build in memory (no `Tags`) has nowhere to put a time and is written
with `1 DATE` alone.

**Every site that uses the value as a `time.Time` is a compile error.** Sites
that only print or serialise it do not break: `%v` changes from
`0001-01-01 00:00:00 +0000 UTC` to the date text, and `encoding/json` from
`"0001-01-01T00:00:00Z"` to the date text, or to no `Date` member when the
header has none (`""` before v3.9.0). Since v2 only ever held the
zero value there, no real data is lost by the change — but grep for
`Header.Date` as well as building.

`merge.Combine` keeps doc1's `Date` when it has one, and a doc1 `Date` now
blocks doc2's raw `1 DATE` structure from the merged `Tags` the way a doc1
`Submitter` blocks doc2's `1 SUBM`, reported as a `Tags.DATE` header conflict.
When doc1's `Date` exists only in the typed field (a hand-built header) and the
merged `Tags` are non-empty, `Combine` also inserts a `1 DATE` for it into
`Tags` in grammar order, so the encoded file carries the date `Header.Date`
names rather than none.

Hand-built `Header.Date` values are written through the same line-break
handling as every other value: an embedded newline becomes a `2 CONT` line
under `1 DATE`, never a new GEDCOM line.

The string field does not exist in `v2.5.0`, so this retype cannot be staged.

#### Known downstream call sites

- None known. my-family is not checked out here; the issue (#495) records that
  `Header` appears once in my-family and nothing there reads `Header.Date`.

### `SourceCitationData.Text` is now `[]*SourceText`

| v2 | v3 |
|----|----|
| `Text string` — the last `DATA.TEXT` line's value | `Text []*SourceText` — one entry per `DATA.TEXT`, in document order |

`TEXT` under a citation's `DATA` is repeatable (`{0:M}`) in 5.5, 5.5.1 and 7.0,
but v2 kept a single string and overwrote it on each repeat, so a citation
quoting two passages reached the typed model with only the last one. Each entry
is now a `SourceText`:

| Field | GEDCOM | Notes |
|-------|--------|-------|
| `Value` | `TEXT` payload | `CONT` lines folded in, joined with `"\n"`; `CONC` concatenated with no separator |
| `MIME` | `TEXT.MIME` (7.0) | empty when absent |
| `Language` | `TEXT.LANG` (7.0) | empty when absent |

Reading the text:

```go
// v2
if cite.Data != nil && cite.Data.Text != "" { use(cite.Data.Text) }

// v3 — every passage
if cite.Data != nil {
	for _, t := range cite.Data.Text { use(t.Value) }
}

// v3 — the first passage only, when one is all you can display
if cite.Data != nil && len(cite.Data.Text) > 0 { use(cite.Data.Text[0].Value) }
```

Note that `Text[0]` is the *first* `TEXT` line, where v2 held the *last*. For a
citation with a single `TEXT` — the usual case — they are the same line.

Writing it:

| v2 | v3 |
|----|----|
| `&gedcom.SourceCitationData{Text: s}` | `&gedcom.SourceCitationData{Text: []*gedcom.SourceText{{Value: s}}}` |
| `data.Text = ""` (no text) | `data.Text = nil` |

The encoder writes every non-nil entry in slice order, each `Value` split into
`TEXT` + `CONT`/`CONC`, followed by its `MIME` and `LANG`. An entry whose
`Value` is empty still writes a bare `TEXT` line, because on decode that is what
produced it; leave an entry out, rather than blanking it, to write nothing.

**The value changes too, not just the type.** v2 never folded `CONT`/`CONC`
into this field, so a multi-line passage read back as its first line only
(#442). v3 folds them, so code that re-joined continuation lines from
`Record.Tags` itself should read `Value` instead, or it will double them.

**What the compiler does not catch.** Every site that compares `Text` to a
string or assigns one is a compile error. As with `SpouseInFamilies`, a site
that only prints, marshals (`encoding/json`, `encoding/gob`) or templates the
field keeps compiling and changes shape:

```text
v2: "Birth record shows..."
v3: [{"Value":"Birth record shows..."}]
```

`SourceCitationData` is also no longer comparable, so `*a == *b` on two values,
or using one as a map key, stops compiling; compare the fields instead.

**Expect more decode diagnostics on some files.** v2 never visited anything
under `DATA.TEXT`. v3 types `CONT`, `CONC`, `MIME` and `LANG` there; any other
tag that is not `_`-prefixed now yields an `UNKNOWN_TAG` warning. The raw tags
are preserved either way.

`SourceText` does not exist in `v2.5.0`, so this retype cannot be staged.

#### Known downstream call sites

my-family is not checked out alongside this change, so its call sites were not
re-surveyed. The survey behind issue #497 found `SourceCitationData` once in
its hot path and **no** `.Data.Text` access, so no change is expected there;
re-grep for `Data.Text` and `SourceCitationData{` before relying on that.

### `Source.RepositoryLink` is now `RepositoryLinks`, and each call number keeps its media type

| v2 | v3 |
|----|----|
| `Source.RepositoryLink *SourceRepositoryLink` — one link | `Source.RepositoryLinks []*SourceRepositoryLink` — one per `REPO` line, in file order |
| `SourceRepositoryLink.CallNumbers []string` | `SourceRepositoryLink.CallNumbers []*CallNumber` |
| `SourceRepositoryLink.MediaType string` | removed — `CallNumbers[i].MediaType` |
| `SourceRepositoryLink.CallNumberMedia map[string]string` | removed — `CallNumbers[i].MediaType` |
| (not modelled) | `CallNumbers[i].MediaPhrase` — the GEDCOM 7.0 `PHRASE` under `MEDI` |

Unlike the other entries here, the field is renamed as well as retyped, and
two fields go away. A grep for `RepositoryLink\b` (the old name, without the
`s`), `CallNumberMedia` and `.MediaType` on a link finds every site.

`CallNumber` is `{Value, MediaType, MediaPhrase string}`: one `CALN` line, its
`MEDI`, and that `MEDI`'s `PHRASE`. Those are the only substructures 5.5, 5.5.1
or 7.0 define under `CALN`.

A source can carry any number of `REPO` links (5.5.1 and 7.0 both say `0:M`),
but v2 held one, and the decoder overwrote it on every `REPO` line. **The last
link won**; every earlier link was gone from the typed model together with its
call numbers and notes. Inside a link, `CallNumberMedia` was keyed by call-number
text, so several `CALN`s with the same text but different `MEDI` collapsed to
one pairing. `maximal70.ged` loses its whole first link and nine of the ten
pairings on its second in v2. Every `REPO` link now decodes, and the encoder,
`Document.Subset`, `merge.RemapXRefs`, `Clone` and the streaming validator all
visit each one.

```go
// v2
if link := src.RepositoryLink; link != nil {
    use(link.XRef)
    for _, caln := range link.CallNumbers {
        medi := link.CallNumberMedia[caln]
        record(caln, medi)
    }
}

// v3
for _, link := range src.RepositoryLinks {
    use(link.XRef)
    for _, caln := range link.CallNumbers {
        record(caln.Value, caln.MediaType)
    }
}
```

**Range over the links; do not replace `RepositoryLink` with
`RepositoryLinks[0]`.** That is the fix the compiler invites, and it goes wrong
two ways:

- It panics on a source with no `REPO` line. v2's `RepositoryLink` was `nil`
  there, and a `nil` check guarded it; the v3 guard is
  `len(src.RepositoryLinks) > 0`.
- It reads the other end of the list. v2 held the **last** `REPO` line;
  `RepositoryLinks[0]` is the **first**. They agree for a source with one link
  and differ for every source with more — exactly the sources v2 was losing
  data on.

If one link is genuinely all you want, choose it deliberately:
`RepositoryLinks[len(RepositoryLinks)-1]` reproduces v2's pick exactly.

Writing is the same shape. A hand-built source that assigned one link assigns a
slice of one:

```go
// v2
src.RepositoryLink = &gedcom.SourceRepositoryLink{
    XRef:            "@R1@",
    CallNumbers:     []string{"MS-1234"},
    CallNumberMedia: map[string]string{"MS-1234": "MANUSCRIPT"},
}

// v3
src.RepositoryLinks = []*gedcom.SourceRepositoryLink{{
    XRef:        "@R1@",
    CallNumbers: []*gedcom.CallNumber{{Value: "MS-1234", MediaType: "MANUSCRIPT"}},
}}
```

Value mapping for the removed call-number fields, where a v2 value has to be
recovered from v3:

| v2 read | v3 equivalent |
|---------|---------------|
| `link.CallNumbers[i]` | `link.CallNumbers[i].Value` |
| `link.CallNumberMedia[text]` | the `MediaType` of the **last** `CallNumbers` entry whose `Value` is `text` and whose `MediaType` is non-empty — v2 was last-writer-wins. Prefer reading each entry's own `MediaType` |
| `link.MediaType` | the `MediaType` of the **first** `CallNumbers` entry whose `MediaType` is non-empty |

On a write, v2's encoder fell back to `MediaType` only for a single-`CALN` link;
set `MediaType` on each `CallNumber` instead. A `MediaPhrase` is written as
`PHRASE` under `MEDI`; a phrase with no media type still writes a valueless
`MEDI` line so the `PHRASE` has a parent.

**Every site that names a field is a compile error**, including every read of
`RepositoryLink`, `MediaType` or `CallNumberMedia`. **A clean build still does
not prove you found them all:** code that only prints or marshals
`link.CallNumbers` keeps compiling and changes shape (`%v` prints pointers, and
`encoding/json` gives objects rather than strings). `len(link.CallNumbers)` is
unchanged — one entry per `CALN` line, as before.

**Expect more `ORPHANED_REPO` issues from `StreamingValidator`.** It read only
the one typed link, so a dangling pointer on any earlier `REPO` line was never
reported; now each link is checked. The issue's `Details["field"]` reads
`RepositoryLinks[N].XRef` rather than `RepositoryLink.XRef`, where `N` is the
link's position in `RepositoryLinks`. Code matching that string should match
the `"RepositoryLinks["` prefix.
Since v3.26.0 `StreamingValidator` reports these as `BROKEN_XREF` instead; see
the [#1028 row](../governance/policies/api-stability.md#behavior-changes-in-minor-releases).
The batch `Validator.Validate` already checked every `REPO` line through the raw
tags, so its output does not change.

Neither `RepositoryLinks` nor `CallNumber` exists in `v2.5.0`, so this retype
cannot be staged. If you moved off `RepositoryRef` / `Repository` onto
`RepositoryLink` while on v2 (see Straight removals), that code moves again
here.

#### Known downstream call sites

`my-family` was not checked out when this entry was written, so its call sites
were not surveyed. Grep it for `RepositoryLink`, `CallNumberMedia`, and
`MediaType` read off a repository link (`Files[i].MediaType` on a media object is
a different field and is unchanged) before upgrading.

### `REFN` and `UID` are now slices

Unlike the other entries in this section, this one changes the field names
(`RefNumber` becomes `RefNumbers`, `UID` becomes `UIDs`) as well as their
types, and which occurrence a single-value read returns (see below).

`REFN` and `UID` repeat in both 5.5.1 (`INDI.REFN`, `FAM.REFN` and `SOUR.REFN`
are `{0:M}`) and 7.0 (`UID {0:M}` on records and in event and attribute
detail), but v2 typed them as single strings where it typed them at all. The
decoder assigned instead of appending, so only the **last** occurrence reached
the typed model. `REFN.TYPE` was not typed anywhere. v3 keeps every
occurrence in file order and types `TYPE` in a new
`gedcom.RefNumber{Value, Type string}`.

| v2 | v3 |
|----|----|
| `Individual.RefNumber string` | `Individual.RefNumbers []RefNumber` |
| `Family.RefNumber string` | `Family.RefNumbers []RefNumber` |
| `Source.RefNumber string` | `Source.RefNumbers []RefNumber` |
| `MediaObject.RefNumbers []string` | `MediaObject.RefNumbers []RefNumber` |
| `Individual.UID string` | `Individual.UIDs []string` |
| `Family.UID string` | `Family.UIDs []string` |
| `Source.UID string` | `Source.UIDs []string` |
| `Event.UID string` | `Event.UIDs []string` |
| — | `Attribute.UIDs []string` (new; no released v2 field) |

`MediaObject.UIDs` was already a `[]string` and is unchanged. `Attribute` had
no typed `UID` in any v2 release; v3 adds it as a slice from the start.
`MediaObject` already kept every `REFN`; it is retyped only so that all four
record types carry the same element type, and so its `TYPE` is typed too.

```go
// v2
ref := ind.RefNumber
uid := ev.UID
ind.RefNumber = "1234"

// v3
if len(ind.RefNumbers) > 0 { ref = ind.RefNumbers[0].Value }
if len(ev.UIDs) > 0 { uid = ev.UIDs[0] }
ind.RefNumbers = []gedcom.RefNumber{{Value: "1234"}}
// MediaObject: for _, r := range m.RefNumbers { use(r.Value) } // was use(r)
```

**The obvious rewrite changes which value you get.** v2's scalar held the
**last** `REFN` or `UID` in the record; `RefNumbers[0]` and `UIDs[0]` are the
**first**. On a record with one occurrence — nearly every file in the corpus —
they are the same. On a record with several they are not: `maximal70.ged`'s
`@I1@` carries `REFN 1` then `REFN 10`, and v2 reported `"10"` where
`RefNumbers[0].Value` is `"1"`. Code that must reproduce v2 exactly reads the
last element (`s[len(s)-1]`); code that wants "the" identifier should decide
which one it means, or range over all of them.

**Writes that set one value now write exactly the slice you give.** Assigning
`UIDs: []string{x}` on a hand-built record writes one `UID` line; the entity
encoder writes every element in order, with each `RefNumber.Type` as a
`2 TYPE` subordinate when it is non-empty. A decoded record's output is still
governed by `Record.Tags` (see its doc comment), so raw-tag round trips are
unchanged — they already kept every line.

**A clean build is not proof you found every site.** As with
`SpouseInFamilies`, anything that passes the field as a whole — `fmt` verbs,
`any` hand-offs, templates, `encoding/json` — keeps compiling and changes shape:

```text
v2: "RefNumber":"1234","UID":"abc"
v3: "RefNumbers":[{"Value":"1234"}],"UIDs":["abc"]
```

Emptiness checks change form: `x.UID != ""` becomes `len(x.UIDs) > 0`, with
one difference. An empty `REFN` or `UID` line decodes to an element with an
empty value rather than to "absent", so `len > 0` is true for it where v2's
`!= ""` was false. Code that must treat such a line as absent checks the
element's value as well.

`REFN` and `UID` on `Repository`, `Note`, `SharedNote` and `Submitter` records
were never typed and are not typed now; they stay in `Record.Tags`.

`RefNumber` does not exist in `v2.5.0`, so this retype cannot be staged.

#### Known downstream call sites

my-family is not checked out alongside this change, so its call sites were not
audited. Grep it for `RefNumber`, `.UID` and `RefNumbers` before upgrading; any
read of the scalar fields is a compile error, and any read of
`MediaObject.RefNumbers` elements as strings is one too.

## Types that are no longer comparable

Six structs gained `[]string` note fields in v3, and a struct that holds a slice
cannot be compared with `==`:

| Type | Gained | By |
|------|--------|----|
| `gedcom.ChangeDate` | `NoteXRefs`, `InlineNotes` | [#447](https://github.com/cacack/gedcom-go/issues/447) |
| `gedcom.LDSOrdinance` | `NoteXRefs`, `InlineNotes` | [#447](https://github.com/cacack/gedcom-go/issues/447) |
| `gedcom.SourceCitation` | `NoteXRefs`, `InlineNotes` | [#447](https://github.com/cacack/gedcom-go/issues/447) |
| `gedcom.FamilyLink` | `NoteXRefs`, `InlineNotes` | [#472](https://github.com/cacack/gedcom-go/issues/472) |
| `gedcom.MediaLink` | `NoteXRefs`, `InlineNotes` | [#472](https://github.com/cacack/gedcom-go/issues/472) |
| `gedcom.PlaceDetail` | `NoteXRefs`, `InlineNotes` | [#472](https://github.com/cacack/gedcom-go/issues/472) |

No field was removed or renamed; the new fields carry `NOTE` / `SNOTE`
subordinates that v2 dropped. What is lost is value comparison of the struct as
a whole. **Pointer comparison is unaffected**, and five of the six are handed
out as pointers (`*ChangeDate`, `[]*SourceCitation`, and so on), so
`ev.PlaceDetail == nil` and `a.ChangeDate == b.ChangeDate` still compile and
mean what they did. `FamilyLink` is the one held by value, in
`Individual.ChildInFamilies` and `Individual.SpouseInFamilies`, so it is the
likeliest to be compared directly.

These are compile errors, so the build hands you the list:

| v2 | v3 |
|----|----|
| `*a == *b`, `link == other` | compare the fields you mean, e.g. `a.Name == b.Name && a.Form == b.Form` |
| `slices.Contains(ind.ChildInFamilies, link)`, `slices.Index(...)` | `slices.ContainsFunc(ind.ChildInFamilies, func(l gedcom.FamilyLink) bool { return l.FamilyXRef == link.FamilyXRef })` |
| `map[gedcom.FamilyLink]T`, `map[gedcom.PlaceDetail]T` | key by the identifying field — `FamilyXRef` for a link, `Name` for a place — or by pointer |
| a generic `func F[T comparable]` instantiated with one of these | instantiate with the key field instead |

`SourceCitationData` also stops being comparable in v3, because its `Text`
field becomes a slice; see
[its Retypes entry](#sourcecitationdatatext-is-now-sourcetext). The replacements
above apply to it the same way.

`reflect.DeepEqual` still works on all six and now also compares the notes; use
it only where "same notes too" is what you mean.

**One case is not a compile error.** A value stored in an `any` (or any other
interface) still compiles when compared or used as a map key, and **panics at
run time** in v3:

```go
var seen = map[any]bool{}
seen[ind.ChildInFamilies[0]] = true // v2: fine. v3: panic: runtime error: hash of unhashable type gedcom.FamilyLink

var a, b any = *ev1.PlaceDetail, *ev2.PlaceDetail
_ = a == b // v2: fine. v3: panic: runtime error: comparing uncomparable type gedcom.PlaceDetail
```

A generic cache, a dedup set typed `map[any]struct{}`, or a test helper that
compares `interface{}` values can all hit this. Grep for the six type names
where they flow into `any` as well as building.

None of the six changes can be staged on `v2.5.0` — the note fields do not exist
there — but the replacement comparisons above all compile against v2, so they
can be written ahead of the upgrade.

`Transliteration` is not on this list: it stays comparable. A later loss of
`==` was once expected, but #453 typed `FONE`/`ROMN` on a separate
`NameVariation` type instead; see
[Accepted Future Breaks](../governance/policies/api-stability.md#accepted-future-breaks).

### Known downstream call sites

`my-family` was not surveyed for this entry — it is not checked out where this
guide was assembled. Grep it for `==` over these six types, for them used as map
keys or in `slices.Contains` / `slices.Index`, and for them passed into `any`,
before upgrading.

## Renames

### `Individual.ParentalFamilies` / `SpouseFamilies`

| v2 | v3 |
|----|----|
| `ind.ParentalFamilies(doc)` | `ind.FamiliesAsChild(doc)` |
| `ind.SpouseFamilies(doc)` | `ind.FamiliesAsSpouse(doc)` |

The old pair used opposite conventions for the same kind of relation.
`SpouseFamilies` meant "families where I am a spouse", but `ParentalFamilies`
meant "families where I am a **child**" — under the first name's own rule it
reads as the opposite, and "families where I am a parent" is exactly what
`SpouseFamilies` returned.

Both take a `*Document` and return `[]*Family`, so transposing them produced a
wrong-but-plausible tree with no type error and no panic. **If your code had
them swapped, the compiler will not tell you — but your results change.** Check
each call site against the role you meant, rather than mapping the names
mechanically.

### `validator.Issue.Details["line_number"]` removed

| v2 | v3 |
|----|----|
| `strconv.Atoi(issue.Details["line_number"])` | `issue.LineNumber` |

`Issue.LineNumber` is a real field now. It is populated by the checks that walk
raw tags — the custom-tag checks, the control-character checks, and the
XRef-length check — and is `0` elsewhere.

`0` is common and does not mean line 1. Checks that compare whole entities
(date logic, duplicate detection) or the document as a whole (a missing header
`SUBM`) have no single line to point at. Broader population is follow-up work,
not something this release completed.

The compiler cannot help here: a map lookup on a removed key returns the zero
value, so the old code keeps compiling and silently reads `""`. Nor can a
`// Deprecated:` marker, since a map key cannot carry one — the `Details` godoc
says so instead.

`Issue.LineNumber` ships in `v2.5.0`, where both it and the legacy key exist and
agree, so migrate these reads there rather than at upgrade time.

`Details["position"]` is **not** removed. It is a byte offset within a field's
value, not a source line, and `CodeBannedControlCharacter` now carries both:
`LineNumber` for the line, `Details["position"]` for the offset within it.

### `StreamingValidator` reports fewer `ORPHANED_NOTE` issues

Since v3.26.0 `StreamingValidator` reports a dangling note pointer as
`BROKEN_XREF`, not `ORPHANED_NOTE`; see the
[#1028 row](../governance/policies/api-stability.md#behavior-changes-in-minor-releases).

No code change is needed for this one. It is listed because it changes the
issues a document produces, which a caller may have snapshotted or suppressed.

`StreamingValidator` collected note references from the deprecated `Notes`
slice. That slice interleaved shared-note pointers with inline note *text*, and
collection applied no pointer test — so every non-empty entry became a
reference to look up. A record carrying ordinary note prose was therefore
reported as an orphaned reference to a record whose XRef was the prose itself:

```
0 @I1@ INDI
1 NOTE Born at home, per the family bible.
```

In v2 that produces an `ORPHANED_NOTE` issue. In v3 it produces none, because
collection reads `NoteXRefs`, which the decoder fills only with pointer-shaped
values. Genuine dangling pointers are still reported exactly as before.

Two consequences:

- A caller suppressing `ORPHANED_NOTE` wholesale to work around the noise can
  stop, and will start seeing the real ones.
- A test asserting an exact issue count on a document with inline notes will
  need its expected value lowered.

`Issue.Details["field"]` also now reads `NoteXRefs[N]` rather than `Notes[N]`
for these issues. Code matching that string on a `"Notes["` prefix should match
`"NoteXRefs["` instead.

### Coordinate values must be plain decimals

No code change is needed unless you stored coordinates that were never valid.
It is listed because a value that used to parse now returns an error.

`ParseCoordinate` handed the numeric part straight to `strconv.ParseFloat`,
whose syntax is far wider than a GEDCOM coordinate. The direction letter was
consumed first, so the wider spellings only leaked when they followed one:

| Input | v2 | v3 |
|-------|----|----|
| `"Nnan"` | `NaN`, no error | error |
| `"Ninf"`, `"Einf"`, `"Ninfinity"` | `+Inf`, no error | error |
| `"N0x1p3"` | `8` | error |
| `"N1e2"` | `100` | error |
| `"N1_0.5"` | `10.5` | error |

`AsDecimal` was worse, because its range check could not catch what got
through. `NaN < -90` and `NaN > 90` are both false, so a `NaN` passed every
guard:

```go
c := gedcom.Coordinates{Latitude: "Nnan", Longitude: "Enan"}
lat, long, err := c.AsDecimal()
// v2: NaN, NaN, nil  -- a success return outside the documented range
// v3: 0, 0, error
```

A caller that checked `err` and trusted the values was already writing correct
code and needs no change; it now gets the guarantee it was relying on, which is
that a `nil` error means both values are finite and in range. A caller that
stored one of the spellings above has data to fix — the value was never a
GEDCOM coordinate.

The value after the direction letter is now an unsigned decimal number: digits
with at most one decimal point. `"N.5"` and `"N5."` still parse, as before.

### Decoding now reports bad coordinates

No code change is needed for this one. It is listed because it changes the
diagnostics a document produces, which a caller may have snapshotted.

Before v3.0.0, `LATI` and `LONG` received **no** decode-time validation — a
malformed coordinate stayed silent until some caller happened to parse it.
Decoding now checks each one and emits an `INVALID_VALUE` warning naming the
offending line when it fails:

| Check | Example that warns |
|-------|--------------------|
| Value syntax | `4 LATI Nnan`, `4 LONG E0x1p3` |
| Axis direction | `4 LATI E42.3601` (E/W on a latitude) |
| Range | `4 LATI N95` (beyond `[-90, 90]`) |

The axis and range checks are the ones most likely to fire on real data — they
are ordinary data-entry mistakes, not the pathological spellings above. A
caller that asserts an exact issue count, or that suppresses `INVALID_VALUE`
wholesale, should expect more diagnostics on documents containing them.

The raw text is still preserved on the record (ADR 0003), and these are
warnings: `HasErrors` counts only errors, so no document that decoded before
fails to decode now.

These checks run **at decode time only**. A coordinate you already extracted
and persisted is not revalidated — nothing re-reads it — so the warning that
would have flagged it never fires for stored data. If you keep raw coordinate
text and re-parse it on read, that read path is where a previously-accepted
spelling now starts returning an error, and it is worth logging the failure
rather than treating it as "no coordinate": before this change the same value
returned a number, so a silent skip is a behaviour change you will not
otherwise see. Reading with `ParseLatitude`/`ParseLongitude` rather than
`ParseCoordinate` also catches an axis swap in that stored data, which no
amount of decode-time checking can reach retroactively.

### New: `ParseLatitude` and `ParseLongitude`

Additive, but worth knowing about if you parse coordinates one component at a
time. `ParseCoordinate` accepts any direction letter by design — a lone
component carries no information about which axis it belongs to — so it returns
a value for `ParseCoordinate("E42.3601")` even when that is a latitude.

`Coordinates.AsDecimal` has always enforced the axis, but only for a complete
pair. If you parse components separately, use the axis-aware entry points
instead and the check comes with them:

```go
lat, err := gedcom.ParseLatitude(rawLat)   // rejects E/W, enforces [-90, 90]
long, err := gedcom.ParseLongitude(rawLong) // rejects N/S, enforces [-180, 180]
```

## Straight removals

Each of these is superseded by something that already exists in v2, so you can
migrate before upgrading. **Be on `v2.5.0` first.** The place accessors and the
encoder fix that goes with them postdate `v2.4.0` and were released in `v2.5.0`
specifically so these migrations can be staged; against `v2.4.0` or earlier the
replacement does not exist, and the compile break and the behaviour change arrive
together. `v2.5.0` also carries a `// Deprecated:` marker on almost every
symbol listed here, so your tooling will point at the call sites that still need
attention.
Eight symbols are the exception. Three note fields — `Event.Notes`,
`Association.Notes` and `SourceRepositoryLink.Notes` — carry no marker because
their replacement fields exist only in v3. `Address.Phone`, `.Email` and
`.Website` are in the same position: their replacement on `Repository` exists
only in v3 (see [their own entry](#addressphone-email-and-website-in-detail)).
`EventOccupation` and `validator.ValidationError` carry no marker either. See
below; grep for those eight rather than relying on tooling.

The three changes the pre-release API audit added to v3 carry no marker for the
same reason — their replacements exist only in v3: `Source.RepositoryLink`,
`SourceRepositoryLink.MediaType` and `.CallNumberMedia`
([`RepositoryLinks`](#sourcerepositorylink-is-now-repositorylinks-and-each-call-number-keeps-its-media-type));
the scalar `RefNumber` and `UID` fields on `Individual`, `Family`, `Source` and
`Event` ([`REFN` and `UID` are now slices](#refn-and-uid-are-now-slices)); and
`DuplicateConfig.RequireExactSurname` and `.NormalizeNames`
([`DuplicateConfig` zero values](#validatorduplicateconfig-zero-values-now-mean-the-defaults)).

**On `v2.4.0` or earlier your tooling flags only a few of these.** The markers
there cover the six record-level `Notes` fields, `Note.Continuation`,
`DecodeOptions.MaxNestingDepth` and `WithHeaderTagComparison`; every other
marker first shipped in `v2.5.0`. `Event.Place` and `Attribute.Place` in
particular carried only a prose "kept for backward compatibility" comment
through `v2.4.0`, which `go vet`, `staticcheck` and IDEs do not surface. If you
skip `v2.5.0`, this page is the only warning you get for them.

`Source.RepositoryRef` and `Source.Repository` stage in two steps: on `v2.5.0`
they move to `RepositoryLink.XRef` and `RepositoryLink.Inline`, and at the
upgrade `RepositoryLink` becomes the `RepositoryLinks` slice — see
[its Retypes entry](#sourcerepositorylink-is-now-repositorylinks-and-each-call-number-keeps-its-media-type).

| Removed | Replacement |
|---------|-------------|
| `gedcom.Source.RepositoryRef` | `Source.RepositoryLinks[0].XRef` — guard with `len(src.RepositoryLinks) > 0`, and read the Retypes entry: v2 held the *last* `REPO` line, `[0]` is the *first* |
| `gedcom.Source.Repository` | `Source.RepositoryLinks[0].Inline` — same guard and caveat |
| `gedcom.Note.Continuation` | put the whole body in `Note.Text`, newlines included |
| `gedcom.Note.FullText()` | `Note.Text` |
| `decoder.DecodeOptions.MaxNestingDepth` | none needed — the field was never read. The ceiling is fixed at `parser.MaxNestingDepth-1` (99) by the grammar's two-digit level field |
| `gedcom/testing.WithHeaderTagComparison()` | none needed — delete the argument. Header tags have been compared unconditionally since v2 |
| `version.IsValidVersion(v)` | `v.IsValid()` — the same switch, as a method on `gedcom.Version` |
| `gedcom.Event.Tags` | `Record.Tags` — the single store for an event's raw tags |
| The deprecated `Notes []string` on 13 types | `NoteXRefs` + `InlineNotes`, or `AllNotes(doc)` where it exists — see below, the ordering changes |
| `gedcom.Event.Place` | `Event.PlaceName()` to read, `Event.SetPlaceName(name)` to write |
| `gedcom.Attribute.Place` | `Attribute.PlaceName()` to read, `Attribute.SetPlaceName(name)` to write |
| `validator.PlaceConsistencyValidator`, `validator.NewPlaceConsistencyValidator()`, `validator.CodePlaceCarrierMismatch` | none needed — the check compared two place carriers and there is now one. Never shipped in a tagged release |
| `gedcom.EventOccupation` | `gedcom.AttributeOccupation`, matched over `Individual.Attributes` — see below, the v2 constant never matched an ordinary `OCCU` |
| `gedcom.Address.Phone`, `.Email`, `.Website` | `Repository.Phone`, `.Email`, `.Website` — each now a `[]string`, plus a new `Repository.Fax`. No v2 form and no `// Deprecated:` marker; see below |
| `validator.ValidationError` | `*validator.Issue`, which every element of `Validate`'s `[]error` now is — see below, `Validate` also returns more findings |
| `validator.DuplicateConfig.RequireExactSurname` | none needed — delete the field. It was never read: surnames always had to match exactly. See [`DuplicateConfig` zero values](#validatorduplicateconfig-zero-values-now-mean-the-defaults) |

```go
// v2
src.RepositoryRef = "@R1@"
src.Repository = &gedcom.InlineRepository{Name: "State Archives"}

// v3
src.RepositoryLinks = []*gedcom.SourceRepositoryLink{{XRef: "@R1@"}}
src.RepositoryLinks = []*gedcom.SourceRepositoryLink{{
    Inline: &gedcom.InlineRepository{Name: "State Archives"},
}}
```

`SourceRepositoryLink` also carries the call numbers (each with its own media
type) and per-link notes that the flat fields could not represent, and
`RepositoryLinks` holds every `REPO` line where the flat fields held the last,
so it is a strict superset.

```go
// v2 — two carriers for one fact, written apart
ev.Place = "Boston, MA"
ev.PlaceDetail = &gedcom.PlaceDetail{
    Name:        "Boston, MA",
    Coordinates: &gedcom.Coordinates{Latitude: "N42.3601", Longitude: "W71.0589"},
}

// v3 — one carrier
ev.PlaceDetail = &gedcom.PlaceDetail{
    Name:        "Boston, MA",
    Coordinates: &gedcom.Coordinates{Latitude: "N42.3601", Longitude: "W71.0589"},
}
fmt.Println(ev.PlaceName()) // nil-safe read on the receiver and on PlaceDetail
```

#### Migrating a write

**`PlaceDetail` is a pointer, and in v3 a nil one means "no place" — the encoder
writes no `PLAC` line at all.** That makes two otherwise-reasonable repairs of a
`Place` assignment silently wrong, so prefer `SetPlaceName`, which allocates
when needed and leaves any existing `Form` and `Coordinates` untouched:

```go
// v2
ev.Place = name

// v3 — allocates PlaceDetail if absent, nil-safe on the receiver
ev.SetPlaceName(name)
```

Both of these are traps:

```go
ev.PlaceDetail.Name = name   // panics: a freshly built Event has no PlaceDetail
// (deleting the `ev.Place = name` line)  // place silently vanishes on encode
```

The second is the one to watch for, because it compiles. Code that allocated
`PlaceDetail` only inside a conditional -- a coordinates branch, say -- keeps
compiling once the `Place` assignment is deleted, and every place that misses
that branch stops being written. The loss is invisible in memory, since reads
still resolve, and it produces no error and no diagnostic; only a diff of the
exported file shows it. If you assign `PlaceDetail` wholesale instead of calling
`SetPlaceName`, hoist the allocation out of any conditional.

`SetPlaceName` is a safe substitution for an optional value: an empty name on an
event that has no `PlaceDetail` yet does nothing, matching what `ev.Place = ""`
did in v2, so an existing `if place != ""` guard around the call is redundant
rather than load-bearing. Clearing a place that *is* already recorded is the one
thing the setter does not do -- assign `ev.PlaceDetail = nil` for that, since
calling it with an empty name blanks the name but keeps the carrier, and a
carrier with an empty `Name` still encodes as a valueless `PLAC` line.

In a composite literal, where no method call is possible, assign the structured
field directly and keep it out of any conditional:

```go
ev := &gedcom.Event{
    Type:        gedcom.EventBirth,
    PlaceDetail: &gedcom.PlaceDetail{Name: p.BirthPlace},
}
```

`PlaceName()` resolves to `PlaceDetail.Name`, so a read migrated ahead of the
upgrade needs no further change once you are on a release that carries the
accessor (see the note below). A write behaves differently than it did: the
encoder used to prefer the scalar, so code that set only `PlaceDetail` could
lose the place -- name and coordinates both, since `MAP` hangs off the `PLAC`
line. In v3 a non-nil `PlaceDetail` is the whole gate, and an empty `Name` still
writes a valueless `PLAC` line.

> **Minimum version for a staged migration: `v2.5.0`.** `PlaceName()`,
> `SetPlaceName()` and the encoder fix that emits `PLAC` from `PlaceDetail` alone
> all postdate `v2.4.0` and were released together in `v2.5.0`. Against `v2.4.0`
> or earlier the read accessor does not exist, and the compile break and the
> behaviour change arrive together.
>
> One difference to know about while you are still on v2: `SetPlaceName` there
> writes both carriers, because the v2 encoder prefers the scalar and would
> otherwise re-emit the name you just replaced. v3 has one carrier and writes only
> that. Either way the encoded output is the name you set, which is what lets the
> same call site work before and after the upgrade.

#### Known downstream call sites

`my-family` is the documented consumer of this library, and these are the sites
that will not compile against v3. They are listed here so the migration is not
rediscovered at `go get` time:

Counts below are as of `v2.4.0-37-g4369558`; re-grep before relying on them.

| Site | v2 | v3 |
|------|----|----|
| `internal/gedcom/importer.go` (9 read sites) | `event.Place` | `event.PlaceName()` |
| `internal/gedcom/exporter.go` (4 event write sites) | `ev.Place = name` | `ev.SetPlaceName(name)` |
| `internal/gedcom/exporter.go` (attribute write) | `ga.Place = attr.Place` | `ga.SetPlaceName(attr.Place)` |
| `internal/query/validation_service.go` (3 event literals) | `Place: p.BirthPlace` | `PlaceDetail: &gedcom.PlaceDetail{Name: p.BirthPlace}` |

The exporter's event write sites need the closest reading. Each one assigns
`Place` unconditionally but allocates `PlaceDetail` only inside a nested
coordinates branch, so deleting the `Place` line compiles and drops every place
that has no latitude and longitude. Replacing the line with `SetPlaceName` keeps
the coordinates branch working unchanged -- it allocates only when `PlaceDetail`
is still nil, and never clears `Coordinates`. The attribute write site has no
coordinates branch at all, so deleting its line drops the place unconditionally.
Note that the value there comes from a read model with a plain `Place` field and
no accessor, so it stays `attr.Place` on the right-hand side.

`validation_service.go` is the easiest one to get wrong. Its three sites are
**composite literals**, so `SetPlaceName` cannot be used inline and the
structured field has to be assigned directly. The events exist only to be handed
to `ValidateAll`, so silently dropping the field there does not corrupt an
exported file -- it makes the quality analyzer report missing places for records
that have them.

`LDSOrdinance.Place` is a different field. It is unchanged in v3, so leave those
call sites alone: it stays authoritative for the ordinance's `PLAC` line. Since
v3.24.0 `LDSOrdinance.PlaceDetail` sits beside it, holding only the `PLAC`'s
substructures ([#1007](https://github.com/cacack/gedcom-go/issues/1007)).

### `Family.NumberOfChildren` is now a method

| v2 | v3 |
|----|----|
| `fam.NumberOfChildren` (read) | `fam.NumberOfChildren()` |
| `fam.NumberOfChildren = "4"` | `fam.SetNumberOfChildren("4")` |

The field was a second store for a fact `Family.Attributes` already held, and
the attribute is strictly richer — it carries the `NCHI` line's subordinates as
well as its value. The encoder preferred the attribute, so a write to the field
appeared to succeed, survived in memory, and vanished on encode.

`SetNumberOfChildren` updates an existing `NCHI` attribute in place (keeping its
subordinates) or appends one, so the write stays typed and you never need to
know the raw tag name.

**On a decoded family this changes the typed model only.** `Record.Tags` is
authoritative on encode (see the `Record.Tags` godoc), so to change what a
decoded family writes, edit the `NCHI` tag in `Record.Tags`, or clear `Tags` to
rebuild from the typed model.

### `version.DetectVersion` no longer returns an error

| v2 | v3 |
|----|----|
| `ver, err := version.DetectVersion(lines)` | `ver := version.DetectVersion(lines)` |

The error was always nil. Detection cannot fail: a file with no recognisable
version falls back to tag heuristics and then to `gedcom.Version55`, by design
(see [ADR 0005](../decisions/0005-version-detection-strategy.md)). Every caller wrote a
branch that could not be taken.

### `Event.Tags` in detail

`Event.Tags` was dead in both directions. The decoder never assigned it —
unrecognised event subtags go to `Record.Tags` — and the encoder built its
output purely from typed fields, so a tag placed there was cloned and walked but
never written.

There is no mechanical one-line replacement, because `Record.Tags` is not a
side channel the way `Event.Tags` looked like one. Two rules govern it, and the
naive `append` translation breaks both:

**`Record.Tags` is all-or-nothing.** The encoder writes `Tags` verbatim whenever
it is non-empty and derives tags from `Entity` only for a record that has none
(`encoder/encoder.go`, and the `Record.Tags` godoc). So appending a single tag
to a *hand-built* record — one whose `Tags` is empty because you built it from
the typed model — suppresses the whole derivation, and the record encodes to its
level-0 line plus your one tag. Everything else is silently gone.

**Tags are written in slice order, at the level each one stores.** Nothing
renumbers or re-nests them. On a *decoded* record, appending a `Level: 2` tag
puts it at the end of the record, where it nests under whichever level-1
structure happens to be last — not under the event you meant.

```go
// v2 — accepted, and silently dropped on encode
ev.Tags = append(ev.Tags, &gedcom.Tag{Level: 2, Tag: "_EVCUST", Value: "e"})

// v3, decoded record — insert at the event's position, not at the end.
// Find the event's level-1 line, then insert after its subordinates.
i := indexAfterEventSubordinates(rec.Tags, eventIdx) // your own helper
rec.Tags = slices.Insert(rec.Tags, i, &gedcom.Tag{Level: 2, Tag: "_EVCUST", Value: "e"})
```

On a hand-built record there is no typed-model-plus-one-raw-tag mode: either
build the whole record as `Tags`, or accept that the typed model is what gets
written. This is the same rule the `Family.NumberOfChildren` note above
describes, and it is worth reading once — `Record.Tags` reports no error and no
diagnostic when it drops something.

### `Note.Continuation` in detail

`Note` now matches `SharedNote`: one `Text` field holding the whole body.

```go
// v2 — a hand-built multi-line note
note := &gedcom.Note{
    Text:         lines[0],
    Continuation: lines[1:],
}
text := note.FullText()

// v3 — the encoder does the CONT/CONC split for you
note := &gedcom.Note{Text: strings.Join(lines, "\n")}
text := note.Text
```

The old field was broken in both directions. The decoder never populated it, so
reading it on a decoded document always gave `nil` and made every multi-line
note look single-line. And the encoder emitted it *in addition to* `Text`, so a
hand-built note that set both wrote its body twice.

Letting the encoder split `Text` is also safer than splitting it yourself: it
enforces `MaxLineLength` and stops an embedded newline from forging a new
GEDCOM record.

#### Known downstream call sites

`my-family` is the documented consumer of this library, and these are the sites
that will not compile against v3. They are listed here so the migration is not
rediscovered at `go get` time:

| Site | v2 | v3 |
|------|----|----|
| `internal/gedcom/exporter.go` (`toGedcomNoteRecord`) | `&gedcom.Note{Text: first, Continuation: rest}` | `&gedcom.Note{Text: n.Text}` — drop the hand split entirely |
| `internal/gedcom/importer.go` | `note.FullText()` | `note.Text` |
| `internal/gedcom/exporter.go` (citation export) | `citation.Quality = mapGPSToGedcomQuality(...)` | see the `Quality` warning above — the unset branch must leave the pointer nil |
| `internal/gedcom/importer.go` (citation import) | `mapGedcomQualityToGPS(srcCit.Quality)` | take `*int` and return the empty rating for nil |

The exporter's hand split is a net loss to keep: the encoder's split additionally
enforces `MaxLineLength` and guards against newline injection, neither of which
a manual `strings.Split` does.

One behaviour improves silently: `Visit` and `Document.Subset` no longer write
to the `Source` they traverse. In v2 they re-synced `RepositoryRef` from
`RepositoryLink.XRef` on every walk, which blanked a caller-set value on a
document with an inline repository.

### The deprecated `Notes` slices in detail

Thirteen types carried a `Notes []string` next to the `NoteXRefs` /
`InlineNotes` pair that superseded it: `Individual`, `Family`, `Source`,
`Repository`, `Submitter`, `MediaObject`, `Event`, `Attribute`,
`SourceCitation`, `LDSOrdinance`, `ChangeDate`, `Association` and
`SourceRepositoryLink`. All thirteen are gone.

```go
// v2 — one slice, and no way to tell a pointer from prose without re-testing
for _, n := range indi.Notes {
    if gedcom.IsPointerXRef(n) { /* shared note */ } else { /* inline text */ }
}

// v3 — the kinds are separate fields
for _, x := range indi.NoteXRefs { /* pointers to NOTE/SNOTE records */ }
for _, t := range indi.InlineNotes { /* note text, CONT/CONC already folded */ }

// v3 — or let the library resolve the pointers for you
for _, text := range indi.AllNotes(doc) { /* inline text + resolved shared notes */ }
```

`AllNotes(doc)` is defined on the six record types plus `Event` and
`Attribute`. The other five are substructures; read their two fields directly,
and resolve a pointer with `doc.GetNote(x)` or `doc.GetSharedNote(x)`.

**The order changes.** `Notes` interleaved pointers and text in original GEDCOM
order; the split fields group by kind, and the encoder writes every pointer
ahead of every inline note. A structure whose source file read `NOTE text` then
`NOTE @N1@` re-encodes from the typed model with the pointer first. Nothing is
lost, and a decoded record still re-encodes byte-for-byte from `Record.Tags`;
it is the typed-model path — a hand-built document, or one whose `Tags` you
cleared — where the `NOTE` lines come out grouped.

#### Which of the thirteen you can migrate before upgrading

Only nine of the thirteen `Notes` fields ever shipped in a v2 release, so those
are the only ones a v2 codebase can be reading. `Attribute`, `SourceCitation`,
`LDSOrdinance` and `ChangeDate` never carried one in v2 — their `Notes` existed
only inside the v3 line, alongside the split pair that replaced it.

Of the nine, six can be converted while still on `v2.5.0`, which carries both
the replacement pair and a `// Deprecated:` marker on the old field:
`Individual`, `Family`, `Source`, `Repository`, `Submitter` and `MediaObject`.

The other three — **`Event.Notes`, `Association.Notes` and
`SourceRepositoryLink.Notes`** — have no staged path. `v2.5.0` has the field
but not the `NoteXRefs` / `InlineNotes` pair that supersedes it, so the field
carries no deprecation marker there and your tooling will not flag it. For
these three the compile break and its replacement arrive together at the
upgrade.

`Event` at least gains `AllNotes(doc)` in v3; `Association` and
`SourceRepositoryLink` do not.

#### `Association.Notes` in particular

`Association` is the likeliest of the three to bite. It is a substructure, so
nothing about it changed in v2 and no call site has had reason to move; it has
no `AllNotes` to fall back on; and the field it loses is the only note accessor
it ever had.

```go
// v2
for _, n := range assoc.Notes { /* pointers and text, interleaved */ }

// v3
for _, x := range assoc.NoteXRefs   { /* pointers to NOTE/SNOTE records */ }
for _, t := range assoc.InlineNotes { /* note text */ }
```

`Association` and `SourceRepositoryLink` have no `AllNotes(doc)`. Both are
substructures, and the line the API draws is that record-level types plus
`Event` and `Attribute` carry the resolver while substructures do not — v3
does not add one to either. Read the two fields and resolve a pointer with
`doc.GetNote(x)` or `doc.GetSharedNote(x)`.

#### Known downstream call sites

`my-family` has already moved its `Source`, `Individual` and `Repository` reads
to `InlineNotes`, but `Association` was never split before v3, so its two sites
are untouched and will not compile:

| Site | v2 | v3 |
|------|----|----|
| `internal/gedcom/importer.go:1362` (read) | `assoc.Notes` | `assoc.NoteXRefs` and `assoc.InlineNotes` |
| `internal/gedcom/exporter.go:772` (write) | `Notes: notes` | `InlineNotes:` for text, `NoteXRefs:` for pointers |

Line numbers are as of the survey that produced this guide; re-grep before
relying on them.

### `EventOccupation` in detail

`EventOccupation` was a trap rather than a superseded name. The decoder routes
`1 OCCU` to `Individual.Attributes`, never to `Events`, so a loop over
`indi.Events` comparing against it did not match an ordinary occupation in any
file. The code compiled, ran, and found nothing.

```go
// v2 — never matches a decoded "1 OCCU"
for _, ev := range indi.Events {
    if ev.Type == gedcom.EventOccupation { use(ev.Description) }
}

// v3 — occupations are attributes
for _, attr := range indi.Attributes {
    if attr.Type == gedcom.AttributeOccupation { use(attr.Value) }
}
```

If your code already picks `OCCU` out of `Individual.Tags`, it has been
working all along; delete the dead event branch rather than adding this loop
beside it, or you will read each occupation twice.

The one input that did land in `Events` is a GEDCOM 7 negative assertion.
`1 NO OCCU` decodes to `Event{Type: "OCCU", IsNegative: true}` — the `NO` line's
value becomes the event type — and it still does in v3. If you handle "no known
occupation", keep that branch, keyed on `IsNegative` so it cannot be mistaken
for an occupation:

```go
for _, ev := range indi.NegativeAssertions() {
    if ev.Type == "OCCU" { /* asserted: no occupation */ }
}
```

`NegativeAssertions()` (and its complement `OccurredEvents()`, on both
`Individual` and `Family`) is new in v3; on v2, range over `indi.Events` and
test `ev.IsNegative` yourself. See
[Negative assertions are no longer read as events](#negative-assertions-are-no-longer-read-as-events)
for the library readers that now skip them.

The attribute loop can be written while still on v2, comparing
`attr.Type == "OCCU"` — the literal keeps compiling after the upgrade, when you
can switch it to the constant. `v2.5.0` carries no `// Deprecated:` marker on
`EventOccupation`, so grep for it rather than relying on tooling.

#### Known downstream call sites

`my-family` matches `EventOccupation` while ranging over `indi.Events` at two
sites, both dead for ordinary `OCCU` lines — they only ever fired on `NO OCCU`.
Its occupation import still works: `extractAttributesFromIndividual` reads
`OCCU` from `indi.Tags` a few lines further down. So **do not** add an
`indi.Attributes` loop beside that one — both would fire and every occupation
would be imported twice. A third site stops compiling because of the
`Attribute.Type` retype.

| Site | v2 | v3 |
|------|----|----|
| `internal/gedcom/importer.go:989` (`extractCitationsFromIndividual`) | `EventOccupation` case over `indi.Events` | delete the case, or key it on `IsNegative && Type == "OCCU"` if `NO OCCU` citations should keep their occupation fact type. Citations on real occupations live on `Attribute.SourceCitations`, which this function never read |
| `internal/gedcom/importer.go:1260-1265` (`extractAttributesFromIndividual`) | `EventOccupation` case over `indi.Events` | delete the case — occupations already arrive via the `indi.Tags` loop. Alternatively move the whole function to `indi.Attributes` and drop the `OCCU`/`EDUC`/`RELI`/`TITL` cases from the `Tags` loop; never both |
| `internal/gedcom/exporter.go:935-936` (`toGedcomAttribute`) | `&gedcom.Attribute{Type: tagName}` with `tagName string` | `gedcom.AttributeType(tagName)`, or have `mapFactTypeToGedcomTag` return `AttributeType` |

Line numbers are as of the survey that produced this guide; re-grep before
relying on them.

### `Address.Phone`, `.Email` and `.Website` in detail

| v2 | v3 |
|----|----|
| `repo.Address.Phone string` | `repo.Phone []string` |
| `repo.Address.Email string` | `repo.Email []string` |
| `repo.Address.Website string` | `repo.Website []string` |
| — (`FAX` was raw-only) | `repo.Fax []string` |

`PHON`, `EMAIL`, `FAX` and `WWW` are siblings of `ADDR` in the GEDCOM grammar,
not parts of it, and each may appear up to three times. v2 stored a
repository's contact details as scalars on its `Address`, overwriting on each
repeat, so a repository with two phone numbers reached the typed model with
only the last one. v3 keeps them on the `Repository`, one entry per line in
document order. `Address` is left holding exactly the seven `{0:1}` fields of
the `ADDR` structure, and is now guaranteed comparable with `==` by a
compile-time assertion.

```go
// v2
phone := ""
if repo.Address != nil {
    phone = repo.Address.Phone
}

// v3 — the field is a slice, so check the length before indexing
phone := ""
if len(repo.Phone) > 0 {
    phone = repo.Phone[0]
}
```

```go
// v2
repo.Address = &gedcom.Address{City: "Salt Lake City", Phone: "(801) 240-2584"}

// v3
repo.Address = &gedcom.Address{City: "Salt Lake City"}
repo.Phone = []string{"(801) 240-2584"}
```

Three behaviour changes come with the move, none of which the compiler reports:

- **`repo.Address` can now be nil where it was not.** v2 allocated an
  `Address` for a repository that had a `PHON`, `EMAIL` or `WWW` line and no
  `ADDR`, just to hold the contact field. v3 leaves `Address` nil in that
  case. Code that used `repo.Address != nil` as "this repository has contact
  details" must test the four slices as well.
- **Hand-built repositories now write their contact details.** The v2 encoder
  never emitted `Address.Phone`, `.Email` or `.Website` for any owner, so a
  typed-model repository (one with no `Record.Tags`) silently lost them on
  encode. v3 writes every entry of all four slices after `ADDR`, in grammar
  order. A decoded record still re-encodes from `Record.Tags` and is unchanged.
- **On any other owner these fields were always empty.** The decoder only ever
  populated them on a repository. On an `Event`, `Attribute` or `Submitter`
  address they were `""` in every decoded document; the real values have been
  in `Event.Phone`, `Attribute.Phone`, `Submitter.Phone` (and their `Email`,
  `Fax`, `Website` siblings where they exist) all along. A read of
  `ev.Address.Phone` is dead code: delete it, or read `ev.Phone` if the
  intent was the event's contact number.

`Submitter` is unchanged in v3: it keeps `Phone` and `Email` as slices, and its
`FAX` and `WWW` lines remain available only through `Record.Tags`.

**No deprecation marker — a documented exception.** v3 removes symbols that
`v2.5.0` marked `// Deprecated:`. These three fields were not marked, and
their replacement on `Repository` does not exist in any v2 release, so there is
no staged path: the compile break and the replacement arrive together at the
upgrade, and your tooling will not have flagged the call sites in advance. The
maintainer accepted removing them in v3 regardless, because the only
alternative was carrying three misleading fields through all of v3. Grep for
`.Phone`, `.Email` and `.Website` on `Address` values rather than relying on
tooling. The exception is recorded in the
[pre-major release checklist](../governance/policies/api-stability.md#pre-major-release-checklist).

#### Known downstream call sites

`my-family` is not checked out alongside this repository, so these sites come
from the survey recorded in
[#494](https://github.com/cacack/gedcom-go/issues/494), not from a fresh grep.
Re-grep before relying on them.

| Site | v2 | v3 |
|------|----|----|
| `internal/gedcom/importer.go:1242-1244` (`convertGedcomAddress`) | copies `Address.Phone`, `.Email`, `.Website` into scalar `domain.Address` fields | read `repo.Phone[0]` etc. with a length check, in the repository importer rather than the shared address converter |
| `internal/gedcom/exporter.go:922-924` (`convertDomainAddressToGedcom`) | writes the three fields back | delete the three assignments from the shared converter |
| `internal/gedcom/exporter.go:1237-1245` (`toGedcomRepository`) | relies on the shared converter to carry phone/email/website | new logic: peel the three values off `domain.Address` and set `repo.Phone`, `.Email`, `.Website` as one-element slices when non-empty |

The shared converters are also called for submitter and event addresses. On
those the three fields were always empty (see above), so dropping them from the
converters loses nothing there.

### `ValidationError` in detail

`Validator.Validate` (and the facade's `gedcomgo.Validate` and
`ValidateWithOptions`) still returns `[]error`, but it is now
`ValidateAll` in that shape: the same checks, the same options, the same
order, with every element a `*validator.Issue`. `ValidationError` is gone.

| v2 | v3 |
|----|----|
| `err.(*validator.ValidationError)` | `var issue *validator.Issue; errors.As(err, &issue)` |
| `verr.Code` | `issue.Code` |
| `verr.Message` | `issue.Message` |
| `verr.Line` | `issue.LineNumber` |
| `verr.XRef` | `issue.RecordXRef` (for `BROKEN_XREF`, the missing target is `issue.RelatedXRef`) |
| `"BROKEN_XREF"` | `validator.CodeBrokenXRef` |
| `"MISSING_REQUIRED_FIELD"` | `validator.CodeMissingRequiredField` |
| `"EMPTY_FAMILY"` | `validator.CodeEmptyFamily` |

The code strings are unchanged, so a `SkipRules` entry or a stored code keeps
matching. A type assertion on `*validator.ValidationError` stops compiling; a
bare `err.(validator.Issue)` compiles but never matches, since the elements are
pointers.

From v3.7.0 a nameless individual is reported as `validator.CodeMissingName`
(`"MISSING_NAME"`) instead: `INDI.NAME` is optional in every GEDCOM version, so
`CodeMissingRequiredField` is deprecated and no longer emitted. See
[Behavior changes in minor releases](../governance/policies/api-stability.md#behavior-changes-in-minor-releases).

What changes without a compile error is **what `Validate` returns**:

- **Many more findings.** v2's `Validate` ran three rules and read none of its
  options. v3's runs every `ValidateAll` check — header `SUBM`, date logic,
  `ORPHANED_*` references, XRef length, note pointers, duplicates, encoding —
  so a document v2 passed can now fail. At the default `StrictnessNormal` the
  result includes warnings; use `StrictnessRelaxed` for errors only.
- **Options now apply.** `Strictness`, `MaxErrors`, `SkipRules` and every other
  `ValidateOptions` field affect `Validate` exactly as they affect
  `ValidateAll`; v2's `Validate` read none of them.
- **Severities.** `BROKEN_XREF` is `SeverityError`. `MISSING_NAME`
  (`MISSING_REQUIRED_FIELD` before v3.7.0) and `EMPTY_FAMILY` are
  `SeverityWarning` — both are legal per the GEDCOM
  specifications — so `StrictnessRelaxed` drops them.
- **Different code for the six typed pointers, no double reports.** A broken
  level-1 `FAMC`, `FAMS` or `SOUR` on an individual, or `HUSB`, `WIFE` or
  `CHIL` on a family, which v2's `Validate` reported as `BROKEN_XREF`, is now
  reported once as its `ORPHANED_*` code (`ORPHANED_FAMC`, … `ORPHANED_CHIL`),
  not also as `BROKEN_XREF`, and still carries the pointing tag's line. Code
  that matched `BROKEN_XREF` for these must also match the `ORPHANED_*` codes.
  A raw pointer the typed entity does not hold — the first of two level-1
  `HUSB` lines in a malformed family — is still reported as `BROKEN_XREF`.
  `BROKEN_XREF` covers every other raw pointer (`ASSO`, `NOTE`, nested `SOUR`,
  `OBJE`, …) and ignores the 7.0 `@VOID@` sentinel and `CONT`/`CONC` text.
- **Only level-1 tags count.** `MISSING_NAME` (`MISSING_REQUIRED_FIELD` before
  v3.7.0) looks for a level-1 `NAME`; `EMPTY_FAMILY` for a level-1 `HUSB`,
  `WIFE` or `CHIL`. v2 matched at any level, so a family whose only "member" was a `2 HUSB` age structure under
  an event passed. A record built in code with a typed entity and no raw tags
  is judged by the entity.
- **Line numbers and text.** All three codes, and the `ORPHANED_*` codes, now
  carry `LineNumber` (the pointing tag, or the record's level-0 line) for a
  decoded document; an entity built in code has no source line and reports 0.
  `Error()` renders in the `Issue` format,
  `[SEVERITY] CODE: message (@XREF@[ -> @RELATED@]) [line N]` — the
  `-> @RELATED@` part appears whenever the issue names a target, as every
  `BROKEN_XREF` and `ORPHANED_*` does — printing both the XRef and the line
  where v2 printed only the XRef. Code that parses the error text must be
  updated.

`ValidateAll` itself gains the three codes, so a caller of `ValidateAll` also
sees new findings — up to one per individual without a `NAME` and one per
family without members.

`converter`'s post-conversion validation goes through `Validate`, so
`ConversionReport.ValidationIssues` now lists the full `ValidateAll` set (less
duplicate detection, which it skips) in the `Issue` string format.

There is no v2 form of this change: v2's `Validate` cannot return `*Issue`, and
`v2.5.0` carries no `// Deprecated:` marker on `ValidationError`. To stage it,
move to `ValidateAll` while still on v2 — it returns `[]Issue` there too —
bearing in mind that v2's `ValidateAll` does not yet report the three codes
above.

#### Known downstream call sites

None expected: my-family calls `NewWithOptions`, `QualityReport` and
`ValidateAll`, never `Validate` or `ValidationError`, per the survey in #500.
my-family is not checked out for this change, so that was not re-verified;
re-grep for `ValidationError` and `.Validate(` before relying on it. Its
`ValidateAll` results will include the three new codes.

## Checking your upgrade

`make api-check` in this repository reports the apidiff between `main` and the
highest release tag on the current major line, including constant value
changes, so it guards v3 against itself and says nothing about v2. For your own code, the compiler catches every removal and rename on this page, and every site that
*names a field* of a retyped value. It does **not** catch the value changes —
the inverted boolean, the renumbered constant, the `*int` retype (whose compile
error has a mechanical fix that can be wrong), the `RepositoryLinks` retype
(whose tempting `[0]` fix reads the first link where v2 held the last), the
`MediaObject` note-pointer partition, `Decode` and `DecodeWithOptions`
honouring `StrictMode`, `DuplicateConfig`'s zero thresholds and unset
normalization now selecting their defaults, or index 0 of `RefNumbers`, `UIDs`
and `SourceCitationData.Text` now being the first occurrence where v2's scalar
held the last (`MediaObject.RefNumbers` and `.UIDs` were already slices in v2
and already started at the first occurrence). A literal that sets
`MinNameSimilarity`, `MinConfidence` or `MaxBirthYearDiff` to `0` on purpose
still compiles but now gets the default gate, and a partial literal that left
`NormalizeNames` unset now normalizes. The `MediaObject` partition, `StrictMode`
and the `DuplicateConfig` zero values change no signature at all and so produce
no build error anywhere. A clean build is not evidence that those are done.

Nor does it catch a retyped slice that a call site only prints, marshals, or
measures: `SpouseInFamilies`, `SourceCitationData.Text`,
`SourceRepositoryLink.CallNumbers`, `RefNumbers` and `UIDs` change shape for
`%v`, `encoding/json` and `text/template` without ever failing to compile. Grep
for the field names alongside building; the Retypes entries above list the
shapes to look for. The same holds for `Header.Date`, whose printed and JSON
form changes from a zero timestamp to the date text.

Nor does it catch a value of one of the six
[no-longer-comparable types](#types-that-are-no-longer-comparable) compared or
hashed through an `any`. That compiles and panics at run time.

Nor does it catch `Validator.Validate` returning a different set of findings:
code that only prints or counts its `[]error` compiles unchanged and sees more
of them. See the `ValidationError` entry above.

See [`docs/governance/policies/api-stability.md`](../governance/policies/api-stability.md)
for what the project treats as a breaking change, including the semantic breaks
that carry no signature change at all.
