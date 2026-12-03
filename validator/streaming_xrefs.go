package validator

import (
	"hash/maphash"
	"math"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// xrefTracker is the StreamingValidator's cross-reference bookkeeping: which
// XRefs records declare, which they reference, and where each reference to
// an XRef not yet declared appears. It is built to stay small on files of
// millions of records (#778):
//
//   - each distinct XRef is stored once, as bytes in one arena, under a
//     dense uint32 id, instead of as a string per map entry;
//   - a reference to an XRef already declared by a record of the kind it
//     wants can never be orphaned, so it is counted and dropped, not kept;
//   - any other reference is kept as three ids and a line, and is discarded
//     once a record of the kind it wants declares that XRef.
type xrefTracker struct {
	xrefs xrefTable

	// info holds each XRef's state, indexed by id.
	info blocks[xrefInfo]

	// pending lists, in reference order, the references not resolved at the
	// time they were made. Entries resolved since are skipped by orphans,
	// and dropped whenever pending reaches compactAt.
	pending   blocks[pendingRef]
	compactAt int

	// sites interns the refSites pending references carry, which repeat
	// across records; siteIDs indexes them.
	sites   []refSite
	siteIDs map[refSite]uint32

	// bigLines holds the declaring line of each XRef whose line does not fit
	// in its xrefInfo.
	bigLines map[uint32]int

	seenCount, usedCount int
}

// xrefInfo is what the tracker knows about one XRef, packed into 32 bits
// because the tracker keeps one per XRef: two flags, the recordKind of the
// record that first declared it, and above them that record's line. A line
// past maxInfoLine, in a file of over 268 million lines, is kept in
// xrefTracker.bigLines instead.
type xrefInfo uint32

const (
	// infoDeclared is set once a record declares the XRef.
	infoDeclared xrefInfo = 1 << iota
	// infoUsed is set once any record references the XRef.
	infoUsed
	infoKindShift = iota
	infoLineShift = infoKindShift + 2
	infoKindMask  = 3 << infoKindShift

	maxInfoLine = math.MaxUint32 >> infoLineShift
)

func (i xrefInfo) declared() bool { return i&infoDeclared != 0 }
func (i xrefInfo) used() bool     { return i&infoUsed != 0 }
func (i xrefInfo) line() int      { return int(i >> infoLineShift) }
func (i xrefInfo) kind() recordKind {
	return recordKind((i & infoKindMask) >> infoKindShift) // #nosec G115 -- two bits
}

// recordKind is the kind of record that declares an XRef, as far as a typed
// pointer cares: a FAMC wants a family, a HUSB an individual, a SOUR
// citation a source. It mirrors gedcom.Document.GetFamily and its kin, which
// read the record's typed Entity, not its Type.
type recordKind uint8

const (
	// kindOther is a record of any other kind. As a wanted kind it accepts
	// a record of any kind, as a raw pointer does.
	kindOther recordKind = iota
	kindIndividual
	kindFamily
	kindSource
)

// kindOf returns the kind of record.
func kindOf(record *gedcom.Record) recordKind {
	if _, ok := record.GetIndividual(); ok {
		return kindIndividual
	}
	if _, ok := record.GetFamily(); ok {
		return kindFamily
	}
	if _, ok := record.GetSource(); ok {
		return kindSource
	}
	return kindOther
}

// pendingRef is a reference, by record, to target that was not resolved when
// it was made; site locates it within the record, and line is the line of
// the pointer (0 when unknown, or past math.MaxUint32).
type pendingRef struct {
	target, record, site, line uint32
}

// refSite is what a reference is and where in a record it appears: the code
// it is reported under when orphaned, the tag that holds it (context), the
// typed field it was read from ("" for a raw tag), and the kind of record it
// must name.
type refSite struct {
	code, context, field string
	want                 recordKind
}

func newXRefTracker() xrefTracker {
	return xrefTracker{xrefs: newXRefTable(), siteIDs: make(map[refSite]uint32), bigLines: make(map[uint32]int)}
}

// declare registers xref as declared by a record of kind at line. When an
// earlier record already declared it, declare reports that record's line and
// dup, and the first declaration stays registered, as Document.XRefMap keeps
// the first record.
func (t *xrefTracker) declare(xref string, line int, kind recordKind) (firstLine int, dup bool) {
	id := t.id(xref)
	info := t.info.at(int(id))
	if info.declared() {
		if big, ok := t.bigLines[id]; ok {
			return big, true
		}
		return info.line(), true
	}
	*info |= infoDeclared | xrefInfo(kind)<<infoKindShift
	switch {
	case line > maxInfoLine:
		t.bigLines[id] = line
	case line > 0:
		*info |= xrefInfo(line) << infoLineShift // #nosec G115 -- 0 < line <= maxInfoLine
	}
	t.seenCount++
	return 0, false
}

// resolves reports whether target is already declared by a record of the
// kind want names (kindOther: of any kind), so a reference to it can never be
// orphaned.
func (t *xrefTracker) resolves(target string, want recordKind) bool {
	id, ok := t.xrefs.lookup(target)
	return ok && resolvedBy(*t.info.at(int(id)), want)
}

// resolvedBy reports whether an XRef in state info satisfies a reference
// wanting a record of kind want.
func resolvedBy(info xrefInfo, want recordKind) bool {
	return info.declared() && (want == kindOther || info.kind() == want)
}

// reference registers that the record named record references target, at
// line, as site describes. When keep is false the reference is only counted,
// never reported as orphaned; the validator passes false for the null
// pointer.
func (t *xrefTracker) reference(target, record string, site refSite, line int, keep bool) {
	targetID := t.id(target)
	info := t.info.at(int(targetID))
	if !info.used() {
		*info |= infoUsed
		t.usedCount++
	}
	if !keep || resolvedBy(*info, site.want) {
		return
	}
	var pendingLine uint32
	if line > 0 && line <= math.MaxUint32 {
		pendingLine = uint32(line) // #nosec G115 -- range checked above
	}
	if t.pending.len() >= t.compactAt {
		t.dropResolved()
		t.compactAt = max(minCompactAt, 2*t.pending.len())
	}
	t.pending.append(pendingRef{
		target: targetID,
		record: t.id(record),
		site:   t.site(site),
		line:   pendingLine,
	})
}

// minCompactAt is the fewest pending references worth compacting.
const minCompactAt = 1 << 12

// orphans calls yield for each kept reference never resolved, in the order
// the references were made.
func (t *xrefTracker) orphans(yield func(xref string, usage usageLocation)) {
	for i := range t.pending.len() {
		p := *t.pending.at(i)
		if t.resolved(p) {
			continue
		}
		s := t.sites[p.site]
		yield(t.xrefs.get(p.target), usageLocation{
			RecordXRef: t.xrefs.get(p.record),
			Code:       s.code,
			Context:    s.context,
			Field:      s.field,
			Line:       int(p.line),
		})
	}
}

// resolved reports whether the pending reference p has been resolved since
// it was made.
func (t *xrefTracker) resolved(p pendingRef) bool {
	return resolvedBy(*t.info.at(int(p.target)), t.sites[p.site].want)
}

// id returns the id of xref, registering xref first if it is new.
func (t *xrefTracker) id(xref string) uint32 {
	id := t.xrefs.intern(xref)
	if int(id) == t.info.len() {
		t.info.append(0)
	}
	return id
}

// dropResolved removes, in place, the pending references resolved since
// they were made.
func (t *xrefTracker) dropResolved() {
	kept := 0
	for i := range t.pending.len() {
		p := *t.pending.at(i)
		if !t.resolved(p) {
			*t.pending.at(kept) = p
			kept++
		}
	}
	t.pending.truncate(kept)
}

// site returns the id of key, interning it if new.
func (t *xrefTracker) site(key refSite) uint32 {
	if id, ok := t.siteIDs[key]; ok {
		return id
	}
	id := uint32(len(t.sites)) // #nosec G115 -- bounded by the number of references, far below 2^32
	t.sites = append(t.sites, key)
	t.siteIDs[key] = id
	return id
}

// xrefTable interns strings as dense ids 0, 1, 2, ... It keeps every
// string's bytes back to back in one arena and indexes them with an
// open-addressed hash table of ids, so a string costs its length plus a few
// words, where a map[string] entry costs a string header, a map slot and a
// separate allocation.
type xrefTable struct {
	seed maphash.Seed

	// arena holds the strings' bytes; string id ends at ends[id] and starts
	// where id-1 ends (at 0 for id 0).
	arena []byte
	ends  blocks[int]

	// slots is the hash index: each slot holds id+1, or 0 when empty. Its
	// length is a power of two, kept above 4/3 the number of ids.
	slots []uint32
}

func newXRefTable() xrefTable {
	return xrefTable{seed: maphash.MakeSeed(), slots: make([]uint32, 64)}
}

// get returns the string interned as id.
func (x *xrefTable) get(id uint32) string {
	return string(x.bytes(id))
}

// bytes returns the bytes of the string interned as id, within the arena.
func (x *xrefTable) bytes(id uint32) []byte {
	start := 0
	if id > 0 {
		start = *x.ends.at(int(id) - 1)
	}
	return x.arena[start:*x.ends.at(int(id))]
}

// lookup returns the id of s, and false when s was never interned.
func (x *xrefTable) lookup(s string) (uint32, bool) {
	mask := uint64(len(x.slots) - 1) // #nosec G115 -- len is a positive power of two
	for i := maphash.String(x.seed, s) & mask; x.slots[i] != 0; i = (i + 1) & mask {
		if id := x.slots[i] - 1; string(x.bytes(id)) == s {
			return id, true
		}
	}
	return 0, false
}

// intern returns the id of s, adding s if it is new.
func (x *xrefTable) intern(s string) uint32 {
	mask := uint64(len(x.slots) - 1) // #nosec G115 -- len is a positive power of two
	i := maphash.String(x.seed, s) & mask
	for ; x.slots[i] != 0; i = (i + 1) & mask {
		if id := x.slots[i] - 1; string(x.bytes(id)) == s {
			return id
		}
	}
	id := uint32(x.ends.len()) // #nosec G115 -- one id per distinct XRef, far below 2^32
	x.arena = append(x.arena, s...)
	x.ends.append(len(x.arena))
	x.slots[i] = id + 1
	if 4*x.ends.len() > 3*len(x.slots) {
		x.rehash(2 * len(x.slots))
	}
	return id
}

// rehash rebuilds the index with n slots.
func (x *xrefTable) rehash(n int) {
	x.slots = make([]uint32, n)
	mask := uint64(n - 1) // #nosec G115 -- n is a positive power of two
	for id := range x.ends.len() {
		// maphash.Bytes hashes as maphash.String does the same bytes.
		i := maphash.Bytes(x.seed, x.bytes(uint32(id))) & mask // #nosec G115 -- id < len(ends), which fits uint32
		for x.slots[i] != 0 {
			i = (i + 1) & mask
		}
		x.slots[i] = uint32(id) + 1 // #nosec G115 -- as above
	}
}

// blockLen is the number of elements in each of a blocks' blocks.
const blockLen = 1 << 12

// blocks is an append-only list kept in fixed-size blocks. Growing it never
// copies what it holds, so a list of millions of elements does not, while it
// grows, briefly need room for two copies of itself, as a slice does.
type blocks[T any] struct {
	b [][]T
	n int
}

func (l *blocks[T]) len() int { return l.n }

// at returns a pointer to element i, which must be below len.
func (l *blocks[T]) at(i int) *T {
	return &l.b[i/blockLen][i%blockLen]
}

func (l *blocks[T]) append(v T) {
	if l.n == len(l.b)*blockLen {
		l.b = append(l.b, make([]T, blockLen))
	}
	l.b[l.n/blockLen][l.n%blockLen] = v
	l.n++
}

// truncate shortens the list to n elements, releasing the blocks past them.
func (l *blocks[T]) truncate(n int) {
	keep := (n + blockLen - 1) / blockLen
	clear(l.b[keep:])
	l.b = l.b[:keep]
	l.n = n
}
