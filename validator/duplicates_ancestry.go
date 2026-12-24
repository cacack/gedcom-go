// duplicates_ancestry.go rules out duplicate pairs the document itself links
// as ancestor and descendant (#1169): nobody is their own ancestor.

package validator

import (
	"slices"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// maxAncestryLinks bounds how many parent links one walk up from an
// individual follows. Links are pointers the document's author controls, so
// without it many namesakes with one deep or tangled ancestry would cost the
// product of the two. The longest walk duplicate detection needs anywhere in
// testdata follows 6,100 links (testdata/gedcom-5.5.1/longsword.ged). An
// individual whose ancestry was cut is counted on the
// DUPLICATE_DETECTION_LIMITED notice ("truncated_ancestries").
const maxAncestryLinks = 16384

// baseSweepAncestryLinks and sweepAncestryLinksPerIndividual set how many
// parent links the walks of one sweep follow between them: the base, plus so
// many for each individual in the document. maxAncestryLinks alone would let
// many small groups whose members share one deep ancestry each repeat the
// longest walk, a billion links for a 5 MB file. longsword.ged, with 203,154
// individuals, needs 16 million links and has a budget of 69 million. The
// base pays for a full group of DefaultMaxGroupSize at the longest walk.
const (
	baseSweepAncestryLinks          = 1 << 24
	sweepAncestryLinksPerIndividual = 256
)

// minAncestryLinks is how many links every walk may follow even once the
// sweep's budget is spent, so that a parent or grandparent, the usual
// namesakes, is ruled out in any document.
const minAncestryLinks = 64

// maxParentLinkReads bounds what reading one individual's parents may cost:
// their FAMC links, plus the CHIL of each family and the FAMS of each
// partner that the reciprocal-link rule has to search. Without it, the
// children of one huge family would cost the square of its size. The most any
// individual in testdata needs is 66. The parents of an individual past it
// are not read, which cuts every walk that reaches them.
const maxParentLinkReads = 1024

// ancestryVeto answers whether one of two individuals is the other's
// ancestor. It belongs to one sweep of one document. A nil *ancestryVeto
// rules nothing out: that is DuplicateConfig.DisableAncestorVeto, and
// FindDuplicatesBetween, where no link joins the two documents.
//
// Each individual's parents are read once per document, and only for people
// some otherwise accepted pair leads to. Each individual is walked at most
// once per group, and the walk remembers only the ancestors that are members
// of that group, since no one else can be the other half of a pair; the next
// group reuses their memory. So a sweep holds at most the group's size per
// member of the largest group, and follows at most its budget of links (see
// baseSweepAncestryLinks) plus minAncestryLinks per group membership. The
// budget is spent in the order the groups are started, so that order must not
// vary between runs.
type ancestryVeto struct {
	doc     *gedcom.Document
	skipped *skippedGroups
	nodes   map[*gedcom.Individual]*ancestryNode
	left    int // what remains of the sweep's budget of links; may go below 0

	group   []*gedcom.Individual
	groupID int              // numbers the groups from 1
	marked  bool             // members and the nodes' positions are set for group
	members []memberAncestry // by position in group; may be longer than it

	walkID int // numbers the walks from 1
	queue  []*ancestryNode
}

// memberAncestry is what a walk found for one member of the current group.
type memberAncestry struct {
	walked    bool
	cut       bool  // a bound left some of the ancestry unread
	ancestors []int // sorted positions of its ancestors in the group
}

// ancestryNode is what an ancestryVeto remembers of one individual.
type ancestryNode struct {
	ind     *gedcom.Individual
	parents []*ancestryNode
	read    bool // parents is filled in
	cut     bool // parents was left empty for maxParentLinkReads
	counted bool // on the notice as a cut ancestry

	seenBy   int // the last walk that reached it
	memberOf int // the last group with marked members it is in
	position int // its position there
}

// newAncestryVeto returns the veto for one sweep of doc and its individuals,
// or nil when the configuration turns it off.
func (d *DuplicateDetector) newAncestryVeto(doc *gedcom.Document, individuals int, skipped *skippedGroups) *ancestryVeto {
	if d.config.DisableAncestorVeto {
		return nil
	}
	return &ancestryVeto{
		doc:     doc,
		skipped: skipped,
		nodes:   make(map[*gedcom.Individual]*ancestryNode),
		left:    baseSweepAncestryLinks + sweepAncestryLinksPerIndividual*individuals,
	}
}

// startGroup names the group the next pairs come from, forgetting the
// ancestors found for the one before.
func (v *ancestryVeto) startGroup(group []*gedcom.Individual) {
	if v == nil {
		return
	}
	v.group = group
	v.groupID++
	v.marked = false
}

// linked reports whether the document links one of two members of the current
// group as the other's ancestor. When a bound cut either one's ancestry it
// can miss a link, never invent one, and the individual is counted on the
// notice.
func (v *ancestryVeto) linked(ind1, ind2 *gedcom.Individual) bool {
	if v == nil {
		return false
	}
	// Most groups have no pair that gets this far, so members are marked
	// only when the first one does.
	if !v.marked {
		v.markMembers()
	}
	n1, n2 := v.node(ind1), v.node(ind2)
	if v.descends(n1, n2) || v.descends(n2, n1) {
		return true
	}
	v.countCut(n1)
	v.countCut(n2)
	return false
}

// markMembers gives each member of the current group its position, and an
// ancestry not yet walked that keeps the memory of an earlier group's.
func (v *ancestryVeto) markMembers() {
	if more := len(v.group) - len(v.members); more > 0 {
		v.members = append(v.members, make([]memberAncestry, more)...)
	}
	for i, ind := range v.group {
		n := v.node(ind)
		n.memberOf, n.position = v.groupID, i
		v.members[i] = memberAncestry{ancestors: v.members[i].ancestors[:0]}
	}
	v.marked = true
}

// countCut counts n on the notice, once per sweep, if its ancestry in the
// current group was cut.
func (v *ancestryVeto) countCut(n *ancestryNode) {
	if v.members[n.position].cut && !n.counted {
		n.counted = true
		v.skipped.truncatedAncestries++
	}
}

// descends reports whether ancestor is among n's ancestors.
func (v *ancestryVeto) descends(n, ancestor *ancestryNode) bool {
	m := &v.members[n.position]
	if !m.walked {
		v.walk(n, m)
	}
	_, found := slices.BinarySearch(m.ancestors, ancestor.position)
	return found
}

// walk fills in m, the ancestry of start, going up breadth-first so that a
// walk that is cut has still met the nearest ancestors. It follows the links
// [gedcom.Document.Ancestors] follows, whatever their pedigree, and reaches
// each person once, so a cycle ends.
func (v *ancestryVeto) walk(start *ancestryNode, m *memberAncestry) {
	v.walkID++
	m.walked = true
	start.seenBy = v.walkID
	v.queue = append(v.queue[:0], start)

	limit := min(maxAncestryLinks, max(minAncestryLinks, v.left))
	left := limit
	for head := 0; head < len(v.queue); head++ {
		n := v.queue[head]
		parents := v.parents(n)
		m.cut = m.cut || n.cut
		if len(parents) > left {
			parents, m.cut = parents[:left], true
		}
		left -= len(parents)
		for _, parent := range parents {
			if parent.seenBy == v.walkID {
				continue
			}
			parent.seenBy = v.walkID
			v.queue = append(v.queue, parent)
			if parent.memberOf == v.groupID {
				m.ancestors = append(m.ancestors, parent.position)
			}
		}
	}
	v.left -= limit - left
	slices.Sort(m.ancestors)
}

// parents returns n's parents as [gedcom.Individual.Parents] reads them, read
// once per document, or none when that would cost more than
// maxParentLinkReads.
func (v *ancestryVeto) parents(n *ancestryNode) []*ancestryNode {
	if n.read {
		return n.parents
	}
	n.read = true
	if !v.affordable(n.ind) {
		n.cut = true
		return nil
	}
	for _, parent := range n.ind.Parents(v.doc) {
		n.parents = append(n.parents, v.node(parent))
	}
	return n.parents
}

// affordable reports whether ind's parents can be read within
// maxParentLinkReads.
func (v *ancestryVeto) affordable(ind *gedcom.Individual) bool {
	reads := 0
	for k := range ind.ChildInFamilies {
		reads++
		if fam := v.doc.GetFamily(ind.ChildInFamilies[k].FamilyXRef); fam != nil {
			reads += len(fam.Children)
			for _, partner := range [...]string{fam.Husband, fam.Wife} {
				if p := v.doc.GetIndividual(partner); p != nil {
					reads += len(p.SpouseInFamilies)
				}
			}
		}
		if reads > maxParentLinkReads {
			return false
		}
	}
	return true
}

// node returns what is remembered of ind, starting it if need be.
func (v *ancestryVeto) node(ind *gedcom.Individual) *ancestryNode {
	n, ok := v.nodes[ind]
	if !ok {
		n = &ancestryNode{ind: ind}
		v.nodes[ind] = n
	}
	return n
}
