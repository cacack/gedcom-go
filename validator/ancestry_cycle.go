// ancestry_cycle.go reports people who are their own ancestor
// (CodeAncestryCycle): those whose parent links, followed upward, lead back to
// them. One person who is both HUSB (or WIFE) and CHIL of a family is the
// shortest such cycle.

package validator

import (
	"context"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// checkAncestryCycles returns one SeverityError issue for each individual on
// a cycle of parent links, in document order. Parents are read with
// gedcom.Individual.Parents, so every pedigree counts and a link counts only
// when both sides record it. RelatedXRef names a parent of the individual on
// the same cycle; the line is the individual's record line. It stops early,
// with no issues, once ctx is done.
//
// It finds the cycles as the strongly connected components of the
// child-to-parent graph (Tarjan's algorithm, iterative so a deep pedigree
// cannot exhaust the stack): a component of two or more people, or one person
// who is their own parent.
func checkAncestryCycles(ctx context.Context, doc *gedcom.Document) []Issue {
	if doc == nil {
		return nil
	}
	people, parents := parentGraph(ctx, doc)
	if ctx.Err() != nil {
		return nil
	}

	return cycleIssues(parents, func(i int) (string, int) {
		return people[i].XRef, doc.GetRecord(people[i].XRef).LineNumber
	})
}

// cycleIssues returns one CodeAncestryCycle issue for each person on a cycle
// of the parent graph, in order. parents lists each person's parents by
// number, and node gives a person's XRef and record line. It is the rule
// checkAncestryCycles and the StreamingValidator's cross-record check share.
func cycleIssues(parents [][]int, node func(i int) (xref string, line int)) []Issue {
	component := stronglyConnected(parents)
	size := make([]int, len(parents)) // people in each component, which are numbered below len(parents)
	for _, c := range component {
		size[c]++
	}

	var issues []Issue
	for i := range parents {
		for _, j := range parents[i] {
			if component[j] != component[i] || (j != i && size[component[i]] == 1) {
				continue
			}
			xref, line := node(i)
			related, _ := node(j)
			issues = append(issues, NewIssue(
				SeverityError,
				CodeAncestryCycle,
				"individual is their own ancestor",
				xref,
			).
				WithLineNumber(line).
				WithRelatedXRef(related))
			break
		}
	}
	return issues
}

// parentGraph numbers the individuals doc.GetIndividual resolves, in document
// order (a later record with a taken XRef is left out), and returns each
// one's parents by number. It stops early once ctx is done.
func parentGraph(ctx context.Context, doc *gedcom.Document) (people []*gedcom.Individual, parents [][]int) {
	index := map[string]int{}
	for _, ind := range doc.Individuals() {
		if _, dup := index[ind.XRef]; dup || ind.XRef == "" || doc.GetIndividual(ind.XRef) != ind {
			continue
		}
		index[ind.XRef] = len(people)
		people = append(people, ind)
	}
	parents = make([][]int, len(people))
	for i, ind := range people {
		if ctx.Err() != nil {
			return people, parents
		}
		for _, parent := range ind.Parents(doc) {
			if j, ok := index[parent.XRef]; ok {
				parents[i] = append(parents[i], j)
			}
		}
	}
	return people, parents
}

// stronglyConnected labels each node of the graph edges describes with its
// strongly connected component: two nodes share a label exactly when each is
// reachable from the other. It is Tarjan's algorithm with an explicit stack.
func stronglyConnected(edges [][]int) []int {
	n := len(edges)
	const unvisited = -1
	order := make([]int, n) // discovery index, or unvisited
	low := make([]int, n)
	onStack := make([]bool, n)
	component := make([]int, n)
	for i := range order {
		order[i] = unvisited
	}

	type frame struct{ node, next int }
	var stack []int
	var frames []frame
	counter, label := 0, 0

	for root := 0; root < n; root++ {
		if order[root] != unvisited {
			continue
		}
		frames = append(frames, frame{root, 0})
		order[root], low[root] = counter, counter
		counter++
		stack = append(stack, root)
		onStack[root] = true

		for len(frames) > 0 {
			top := &frames[len(frames)-1]
			v := top.node
			if top.next < len(edges[v]) {
				w := edges[v][top.next]
				top.next++
				switch {
				case order[w] == unvisited:
					order[w], low[w] = counter, counter
					counter++
					stack = append(stack, w)
					onStack[w] = true
					frames = append(frames, frame{w, 0})
				case onStack[w]:
					low[v] = min(low[v], order[w])
				}
				continue
			}
			// v is finished: close its component if it is the root, then
			// pass its low link to its caller.
			if low[v] == order[v] {
				for {
					w := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					onStack[w] = false
					component[w] = label
					if w == v {
						break
					}
				}
				label++
			}
			frames = frames[:len(frames)-1]
			if len(frames) > 0 {
				caller := frames[len(frames)-1].node
				low[caller] = min(low[caller], low[v])
			}
		}
	}
	return component
}
