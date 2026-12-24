# ADR-009: Bounded Duplicate Detection

**Status**: Accepted
**Date**: 2026-09-20 (name-length bound added 2026-11-09, [#717](https://github.com/cacack/gedcom-go/issues/717); ancestor veto added 2026-12-23, [#1169](https://github.com/cacack/gedcom-go/issues/1169))
**Context**: Duplicate detection work bounds in the validator package

## Decision

Bound duplicate detection with a **per-surname-group cap** (`DuplicateConfig.MaxGroupSize`,
default 1000). A group larger than the cap is skipped whole, never truncated. The cap is
tri-state: zero means "use the default", negative means "unlimited". When any group is
skipped, the detector emits one aggregate `DUPLICATE_DETECTION_LIMITED` issue at
**Warning** severity so the caller learns the analysis was incomplete.

Bound the **length of the given names compared** too (`DuplicateConfig.MaxNameRunes`,
default 64), with the same tri-state rule. A longer given name is compared on its first
`MaxNameRunes` runes, and the individuals so compared are counted on the same aggregate
issue. The group cap bounds how many pairs are compared; this bounds what one pair costs.

## Context

`DuplicateDetector.FindDuplicates` buckets individuals by normalized surname and then
compares every pair within a bucket. That inner comparison is O(k²) in the bucket size k,
with no bound on k, and `Validator.ValidateAll` calls it unconditionally.

[#529](https://github.com/cacack/gedcom-go/issues/529) cut the constant factor by
pre-normalizing names once per individual instead of once per comparison. It did not change
the shape of the curve, which is what [#530](https://github.com/cacack/gedcom-go/issues/530)
is about: the input controls the surnames, so the input controls the group sizes.

Measured on the corpus:

| Observation | Value |
|-------------|-------|
| Largest normalized-surname group in all of `testdata/` | 519 (`testdata/gedcom-5.5.1/longsword.ged` — 203,154 individuals, 55,801 groups, 48 MB) |
| Next largest group anywhere in the corpus | 70 |
| That fixture's detection run | ~1.1s over ~3.06M candidate pairs (~0.36 µs/pair) |

Measured on crafted adversarial input (#530), where every individual shares one surname and
given names are long and mutually near-miss — the expensive case, because a near-miss forces
the full Levenshtein DP and then fails the confidence threshold, so the cost is paid with no
early exit:

| n | Candidate pairs | Elapsed | Cost per pair |
|---|-----------------|---------|---------------|
| 2,000 | 1,999,000 | 2.76s | 1.38 µs |
| 4,000 | 7,998,000 | 11.06s | 1.38 µs |
| 8,000 | 31,996,000 | 44.52s | 1.39 µs |

Per-pair cost is flat across the three sizes, which confirms the curve is cleanly quadratic
within a group — so the pair count is the whole story. Note the two per-pair figures differ
by ~4x: the corpus is cheaper per pair because its given names are short and mostly
dissimilar, while the adversarial shape is chosen to maximise DP work. The attacker picks
which of those they hand you. Crafted input exploits this directly: ~3 MB buys ~29 minutes
of single-core CPU, and ~6 MB buys ~2 hours.

The question: how do we put a ceiling on that work without making results depend on
something the caller cannot see?

### The second axis: name length

The group cap was set on the assumption that one pair comparison is cheap. It is not when
the names are long: `compareGivenNames` is Levenshtein distance, O(len₁ · len₂), and nothing
bounded a name's length except `parser.MaxLineBytes` (1 MiB). Measured for
[#717](https://github.com/cacack/gedcom-go/issues/717):

| Input | `ValidateAll` |
|-------|---------------|
| Two individuals, 100,000-character given names (a 200 KB file) | 51.4 s, all in `stringSimilarity` |
| Six such individuals | killed after 120 s |
| One pair at the 1 MiB line limit | ~85 min (extrapolated) |

Equal-length names defeat the length-difference early exit, so the group cap alone leaves a
pair cost the input controls.

## Decision Drivers

1. **Deterministic results** - the same document must produce the same findings
2. **Explainable omissions** - a caller can say exactly what was not compared, and why
3. **Safe by default** - a partially-filled config must not opt back into unbounded work
4. **One rule to document** - a second, overlapping limit is cost without capability

## Considered Options

### Option A: No Bound (Status Quo)

- **Pros**: nothing to configure, nothing to explain
- **Cons**: a ~3 MB file is a CPU exhaustion vector in any caller that validates untrusted uploads
- **Verdict**: Rejected - this is the defect

### Option B: Global Pair Budget (`MaxComparisons`)

Cap total pair comparisons across the whole document.

- **Pros**: caps total work directly, and is arguably the quantity a caller most wants to reason about
- **Cons**: to stay deterministic it must fix an iteration order over the surname groups and stop mid-sweep, so *which* groups got compared depends on that ordering. Go map iteration is randomized, so the order would have to be invented and maintained purely to make the budget reproducible — and results end up partial in a way that is hard to explain
- **Verdict**: Rejected - deterministic only by accident of ordering, and not explainable

### Option C: Truncate Oversized Groups to the First N

- **Pros**: every group still contributes some findings
- **Cons**: "the first N" is record-order dependent, so the same document reordered gives different results; worse, the output looks complete while silently being partial
- **Verdict**: Rejected - non-deterministic and quietly misleading

### Option D: Per-Group Cap, Oversized Groups Skipped Whole (Selected)

- **Pros**: order-independent (a group's size does not depend on iteration order), and crisply explainable — "the 'smith' bucket had 20,000 members and was skipped". Gives a derived bound of **O(n · MaxGroupSize / 2)** pair comparisons, i.e. linear in document size
- **Verdict**: Accepted

## Consequences

### Positive

- Worst-case work is linear in document size, with a constant the caller chooses
- Results are reproducible regardless of record order or map iteration order
- Omissions are reported, with the surnames and counts involved

### Negative

- A legitimately skewed real dataset — a tree where one very common surname dominates, or a
  culture with a small surname pool — can exceed the cap and get reduced detection. This is
  an **accepted trade-off**, not a defect: it is why the cap is configurable (raise it, or
  set it negative for the old unbounded behaviour) and why the notice is a Warning rather
  than silence.
- Duplicate detection now has a knob whose semantics must be read, because they are not the
  conventional ones (below).

## Implementation

### Configuration

```go
// MaxGroupSize caps the number of individuals in one normalized-surname group
// that will be compared pairwise. Groups larger than this are skipped whole.
//   0        → DefaultMaxGroupSize (NOT unlimited)
//   negative → unlimited
//   positive → that value
// Default: DefaultMaxGroupSize (1000)
MaxGroupSize int
```

The tri-state rule lives in exactly one place, an unexported `maxGroupSize()` resolver on
the detector, so no call site special-cases it.

```go
// MaxNameRunes bounds the length of the given names compared. A longer given
// name is compared on its first MaxNameRunes runes and counted on the notice.
//   0        → DefaultMaxNameRunes (NOT unlimited)
//   negative → unlimited (UnlimitedNameRunes)
//   positive → that value
// Default: DefaultMaxNameRunes (64)
MaxNameRunes int
```

`maxNameRunes()` resolves it the same way. The cut is made once per individual in
`buildCandidates`, after normalization and before any pair is scored, so the similarity
never sees more than `MaxNameRunes²` cells. Surnames are not cut: they are compared by
equality, which is linear.

### Why Zero Means the Default, Not Unlimited

This breaks the Go zero-value convention, and it is inconsistent with
`ValidatorConfig.MaxErrors` in the same package, where 0 does mean unlimited. The
inconsistency is deliberate and is recorded here rather than hidden.

`ValidatorConfig.Duplicates` is a `*DuplicateConfig`, and callers routinely pass a partial
literal:

```go
&validator.ValidatorConfig{
    Duplicates: &validator.DuplicateConfig{MinConfidence: 0.7},
}
```

Under the conventional reading, `MaxGroupSize` is 0 there and that caller silently reverts
to the unbounded path — reopening exactly the hole this ADR closes, for the callers most
likely to be tuning duplicate detection. The rejected alternative (0 = unlimited, matching
`MaxErrors`) buys convention consistency and pays for it with a silent loss of the bound.
Safety wins; the cost is one documented rule, and "unlimited" stays reachable by asking for
it explicitly with a negative value.

### Why the Limit Notice Is a Warning

`POTENTIAL_DUPLICATE` is `SeverityInfo`, so duplicate findings only surface at
`StrictnessStrict`. The rejected alternative was to match it and file the limit notice as
Info too. But a notice that the analysis was *incomplete* is different in kind from a
finding: a caller running at the default `StrictnessNormal` is not reading duplicate
findings, yet must still learn that the detector gave up on part of the document. As #530
puts it, silently returning fewer duplicates than exist is its own defect. The notice is
therefore `SeverityWarning`, and one aggregate issue rather than one per group, so an
adversary cannot turn it into its own output amplifier.

### Why 1000

The largest normalized-surname group anywhere in `testdata/` is 519, in a 48 MB, 203,154-
individual real-world file; the next largest is 70. A default of 1000 gives ~2x headroom
over the worst real observation, so the cap does not fire on realistic genealogical data
while still holding the adversarial case to a linear bound.

### Why 64

Of the 216,186 individuals in `testdata/`, 64 have a given name longer than 64 runes, all
in two files that store titles and epithets in `GIVN` (the longest is 146 runes, in the
MyHeritage Family Tree Builder export). Comparing those on their first 64 runes changes no
pair the detector reports on either file (86,235 and 89 pairs, identical with and without
the bound), so the bound costs real detection nothing; the files do gain the notice, which
is the honest price of comparing on a prefix.

The worst case is now `n × MaxGroupSize / 2 × MaxNameRunes²` cell updates. At the defaults
that is 2 × 10⁹ per 1000 same-surname individuals with distinct 64-rune names, about ten
seconds on the development machine, against 51 s for *two* individuals before. A service
validating hostile uploads at scale should lower `MaxNameRunes` or `MaxGroupSize` further;
both are the caller's to set. The two-individual probe above completes in under a
millisecond.

### Relatives (`CompareRelatives`)

The opt-in relatives signal ([#932](https://github.com/cacack/gedcom-go/issues/932)) adds a
second blocking key: individuals sharing a spouse's name are compared even when their
surnames differ. Each spouse-name group obeys the same rule as a surname group — larger than
`MaxGroupSize`, it is skipped whole and counted on the same notice, its sample entry written
`spouse:<name>` — and a pair met in several groups is compared only in the group of the first spouse name it
shares, and not at all when its surname group owns it, so no set of seen pairs is kept. Group memberships are bounded by the spouse links in the input, so the pair
bound keeps its form, linear in input size times `MaxGroupSize`.

Reading relatives has a cost of its own: many individuals can name one family with many
children, so a document could make that the product of the two. At most 64 spouse links and
64 child links are read per individual (a fixed constant, `maxRelativesRead`: no real person
has more), and the individuals cut are counted on the notice as `truncated_relatives`.

The link cap alone does not bound the work, because many individuals can name the same
relative: thousands of individuals each linking one family whose husband has a very long name
would normalize that name once per link, the document's size times the name's length. So each
relative's name key is derived once per document and remembered, each individual's spouse keys
are read once and shared by the spouse groups and its candidate, and a key's given name and
surname are each cut to `MaxNameRunes` runes. Name normalization is then linear in the input,
and the rest of the relatives work is bounded by the links read. Building the spouse groups
checks the context, as the surname pass does.

### Ancestor Veto (`DisableAncestorVeto`)

A pair the document links as ancestor and descendant is not reported ([#1169](https://github.com/cacack/gedcom-go/issues/1169)):
nobody is their own ancestor, and a parent and child, or grandparent and grandchild, often
share a name. Two points were decided:

- **Every parent link counts, whatever its `PEDI`** (birth, adopted, foster, sealing, other).
  Nobody is their own adoptive or foster parent either. A link counts as
  `Document.Ancestors` counts it, when both sides record it, so there is one notion of parent.
- **The veto can be switched off**, with `DuplicateConfig.DisableAncestorVeto`. A duplicate
  that was wrongly linked to its other half would otherwise be hidden for good. The zero
  value keeps the veto on.

`FindDuplicatesBetween` never applies it: no link joins two documents.

Links are pointers the document's author controls, so the walk is bounded like the rest:

- **Only pairs every other gate accepts are tested**, so a document without such pairs reads
  no links.
- **One individual's parents are read once per document, and only up to 1,024 entries**
  (`maxParentLinkReads`), counting the `FAMC` links, each family's `CHIL` and each partner's
  `FAMS`, which the reciprocal-link rule searches. Past that they are not read at all.
  Without it the children of one huge family cost the square of its size.
- **One walk follows at most 16,384 parent links** (`maxAncestryLinks`), breadth-first, so a
  cut walk has met the nearest ancestors. It counts links rather than people, so repeated and
  tangled links are paid for too, and it reaches each person once, so a cycle ends.
- **Each individual is walked at most once per group.** The walk remembers only the ancestors
  that are members of the group being compared, as positions, and the next group reuses their
  memory. Further pairs of that individual cost a binary search.
- **All the walks of one sweep share a budget** of 2^24 links plus 256 per individual in the
  document (`baseSweepAncestryLinks`, `sweepAncestryLinksPerIndividual`). The other bounds
  leave many small groups that share one deep ancestry each repeating the longest walk: about
  a billion links for a 5 MB file. Once the budget is spent a walk still follows 64 links
  (`minAncestryLinks`), so a parent or grandparent, the usual namesakes, is always ruled out.
  Groups are compared in sorted order, so which walks are cut does not vary between runs.

The added work is therefore linear in document size with a small constant, and the memory
held at most `MaxGroupSize` positions per member of one group plus one entry per person
reached. The worst case for one group, 1,000 namesakes who share one ancestry 16,384
generations deep, is `BenchmarkFindDuplicates_DeepAncestry`; many small groups that spend the whole
budget, 20,000 surname pairs under such an ancestry, are
`BenchmarkFindDuplicates_DeepAncestryManyGroups`. Each adds a few tenths of a second on a
loaded development machine.

A shared budget was rejected for the pair sweep itself, because which groups were compared
would depend on an arbitrary order. It is acceptable here because no group goes uncompared: a
spent budget can only leave in a pair with a distant ancestor link, and the notice says so.

A bound that cuts a walk **fails open**: the pair is still reported, and its individuals
whose ancestry was cut are counted on the notice as `truncated_ancestries`. A cut that leaves
no reported pair in doubt is not counted. A false pair a person can dismiss is better
than a duplicate dropped on a guess. The message says which way the error goes, since the
other limits hide pairs and this one adds them.

The bounds are fixed constants, set from the corpus. The longest walk any reported pair
needs in `testdata/` follows 6,100 links and the costliest individual takes 66 entries to
read, both in `longsword.ged`; that file's sweep follows 16 million links of a budget of 69
million. So no bound cuts anything there. The veto drops 5,533 of
that file's 55,259 pairs (10%), and 72 of 178 in `pres2020.ged`.

### Streaming Validation (`StreamingValidator`)

[#1150](https://github.com/cacack/gedcom-go/issues/1150) asked whether `StreamingValidator`
should report `POTENTIAL_DUPLICATE` and `DUPLICATE_DETECTION_LIMITED` as `ValidateAll` does.
**Decision: do not build it. Duplicate detection stays in-memory only, by design.** The
`ValidateRecord` godoc says so.

A stream could keep one summary per person and compare at `Finalize`. The summary holds what
`comparePair` reads: XRef, normalized surname, given name (cut to `MaxNameRunes`), sex, birth
and death dates, and birth and death place keys. Under `CompareRelatives` it also holds each
person's `FAMS` XRefs and each family's `HUSB`, `WIFE` and `CHIL` XRefs, resolved at
`Finalize`, because a relative's name can arrive after the person.

Measured as retained heap after a forced collection, with every string copied so none pins
the decoded document. The synthetic file has 100,000 people and 50,000 families.
`longsword.ged` has 203,154 people and 90,085 families.

| File | Decoded `Document` | Summary per person | Plus `CompareRelatives` | Summary total (with relatives) |
|------|--------------------|--------------------|-------------------------|--------------------------------|
| Synthetic, 100,000 people | 6,026 B | 591 B | +104 B | ~70 MB |
| `longsword.ged`, 203,154 people | 7,449 B | 447 B | +95 B | ~110 MB |

The summary is about 9 to 17 times smaller than the document, but it grows with the number
of people. A `StreamingValidator` already keeps a small entry per XRef, so its memory grows
with the record count; this check would add a much larger entry per person. The synthetic
names are short and its dates complete, so a file with long names or many places costs more
per person (names are cut at 64 runes, which bounds that). Unmeasured: the cost of the state `StreamingValidator` already keeps, and the
`Finalize` time, which is the ~1.1s the in-memory detector takes on `longsword.ged`.

Why not build it:

1. **No caller needs it.** my-family's
   [ADR-017](https://github.com/cacack/my-family/blob/main/docs/adr/017-gedcom-import-shape.md)
   allows running duplicate detection after the import, on the stored people, if keeping it
   in the first pass costs more than that pass's index, so nothing is blocked.
2. **It undoes the point of streaming.** About 0.45 to 0.7 KB per person, retained until
   `Finalize`, is a new cost that scales with the file.
3. **It needs a second result path.** `Finalize` would have to return pairs with the
   individuals' own records, and a stream no longer holds those.

A caller who wants duplicates from a large file decodes it into a `Document` and calls
`FindDuplicatesReport`, or runs the detector on the people it has stored. No follow-up issue
is needed. Reopen this if a caller shows it must find duplicates without a `Document`; the
summary above is the design to cost.

### What Was Left Out

A document-level `MaxIndividuals` gate was considered and deliberately omitted. That gate is
already expressible — `ValidatorConfig.SkipDuplicateDetection` turns the whole pass off, and
a caller who wants a size threshold can check `len(doc.Individuals())` itself. A second cap
would be a second rule to document, test, and reconcile with the first, for no capability
the caller does not already have.

## References

- [#530](https://github.com/cacack/gedcom-go/issues/530) - unbounded duplicate detection
- [#529](https://github.com/cacack/gedcom-go/issues/529) - the prior constant-factor fix
- [#717](https://github.com/cacack/gedcom-go/issues/717) - unbounded name length per pair
- `validator/duplicates.go` - `MaxGroupSize`, `maxGroupSize()`, `MaxNameRunes`, `maxNameRunes()`, `FindDuplicatesReport`
- `validator/issue.go` - `CodeDuplicateDetectionLimited`
- `validator/validator.go` - `SkipDuplicateDetection`, limit issues in `ValidateAll`
- [#1150](https://github.com/cacack/gedcom-go/issues/1150) - streaming duplicate detection
- [#1169](https://github.com/cacack/gedcom-go/issues/1169) - ancestor veto; `validator/duplicates_ancestry.go`
- [ADR-008](0008-validator-architecture.md) - validator architecture, strictness levels
