package simulate

import "sort"

// stronglyConnected returns the SCCs of a directed graph given its nodes and
// adjacency. Determinism: nodes and each adjacency list are processed in sorted
// order, so the output is stable across runs.
func stronglyConnected(nodes []string, adj map[string][]string) [][]string {
	sorted := append([]string(nil), nodes...)
	sort.Strings(sorted)

	var (
		index   int
		idx     = map[string]int{}
		low     = map[string]int{}
		onStack = map[string]bool{}
		stack   []string
		out     [][]string
		connect func(string)
	)

	connect = func(v string) {
		idx[v] = index
		low[v] = index
		index++
		stack = append(stack, v)
		onStack[v] = true

		succ := append([]string(nil), adj[v]...)
		sort.Strings(succ)
		for _, w := range succ {
			if _, seen := idx[w]; !seen {
				connect(w)
				if low[w] < low[v] {
					low[v] = low[w]
				}
			} else if onStack[w] {
				if idx[w] < low[v] {
					low[v] = idx[w]
				}
			}
		}

		if low[v] == idx[v] {
			var comp []string
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				comp = append(comp, w)
				if w == v {
					break
				}
			}
			sort.Strings(comp)
			out = append(out, comp)
		}
	}

	for _, v := range sorted {
		if _, seen := idx[v]; !seen {
			connect(v)
		}
	}
	return out
}
