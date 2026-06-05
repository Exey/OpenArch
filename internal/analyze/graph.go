// Package analyze computes the derived facts OpenArch planning needs: a
// component dependency graph, and per-component blast radius (how much of the
// system transitively depends on a node). This is the Go reimplementation of the
// Codesorb-style analysis the spec calls for (§5), at component granularity.
package analyze

import (
	"math"
	"sort"

	"github.com/openarch/oarch/internal/model"
)

// Graph is the component call graph, with forward and reverse adjacency.
type Graph struct {
	nodes   map[string]bool
	callees map[string][]string // forward: nodes X depends on
	callers map[string][]string // reverse: nodes that depend on X
}

// New builds a graph from a model. Only edges whose endpoints are both declared
// components are included (external/dangling targets are ignored here).
func New(m *model.Model) *Graph {
	g := &Graph{
		nodes:   map[string]bool{},
		callees: map[string][]string{},
		callers: map[string][]string{},
	}
	for _, c := range m.Components {
		g.nodes[c.Name] = true
	}
	for _, e := range m.Edges {
		if e.Kind != model.EdgeCalls || !g.nodes[e.From] || !g.nodes[e.To] {
			continue
		}
		g.callees[e.From] = append(g.callees[e.From], e.To)
		g.callers[e.To] = append(g.callers[e.To], e.From)
	}
	return g
}

// Has reports whether name is a known component.
func (g *Graph) Has(name string) bool { return g.nodes[name] }

// Nodes returns component names sorted.
func (g *Graph) Nodes() []string {
	out := make([]string, 0, len(g.nodes))
	for n := range g.nodes {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// FanIn is the number of direct dependents (callers).
func (g *Graph) FanIn(name string) int { return len(uniq(g.callers[name])) }

// FanOut is the number of direct dependencies (callees).
func (g *Graph) FanOut(name string) int { return len(uniq(g.callees[name])) }

// Blast is the result of a blast-radius computation.
type Blast struct {
	Target     string
	Dependents int      // count of transitive dependents (excludes target)
	Depth      int      // max reverse-BFS distance
	Score      float64  // depth-decayed risk score
	List       []string // dependent component names, sorted
}

// BlastRadius computes the transitive set of components that depend on target,
// via reverse BFS. Closer dependents weigh more (depth decay): a dependent at
// distance d contributes 0.5^(d-1) to Score.
func (g *Graph) BlastRadius(target string) Blast {
	dist := map[string]int{target: 0}
	queue := []string{target}
	maxDepth := 0
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		for _, caller := range uniq(g.callers[n]) {
			if _, seen := dist[caller]; seen {
				continue
			}
			dist[caller] = dist[n] + 1
			if dist[caller] > maxDepth {
				maxDepth = dist[caller]
			}
			queue = append(queue, caller)
		}
	}

	var list []string
	var score float64
	for n, d := range dist {
		if n == target {
			continue
		}
		list = append(list, n)
		score += math.Pow(0.5, float64(d-1))
	}
	sort.Strings(list)
	return Blast{
		Target:     target,
		Dependents: len(list),
		Depth:      maxDepth,
		Score:      score,
		List:       list,
	}
}

// RiskBand maps a blast Score to a coarse band: high / medium / low.
func RiskBand(b Blast) string {
	switch {
	case b.Score >= 2.0:
		return "high"
	case b.Score >= 0.5:
		return "medium"
	default:
		return "low"
	}
}

func uniq(xs []string) []string {
	if len(xs) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}
