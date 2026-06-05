// Package simulate implements OpenArch's static checks (spec §6), in the spirit
// of Tect's token simulation:
//
//   - starvation        a flow step consumes data nothing upstream produces
//   - unproduced-output a flow declares it produces X, but no step produces X
//   - unhandled-error   a step may fail with an error the flow does not declare
//   - phantom-error     a flow declares an error no step raises (warning)
//   - cycle             the component call graph has a circular dependency (Tarjan SCC)
//   - dangling-ref      a calls:/drives: target matches no component/flow
//   - orphan            a component is fully disconnected and exposes nothing (warning)
//
// Edges are derived, intent is authored: the simulator reads the model produced
// by the parser (authored) or extractor (as-built) and never mutates it.
package simulate

import (
	"fmt"
	"sort"
	"strings"

	"github.com/openarch/oarch/internal/model"
)

// Severity ranks a diagnostic.
type Severity string

const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

// Diagnostic is one finding.
type Diagnostic struct {
	Severity Severity
	Rule     string
	Scope    string // flow or component name
	Message  string
	Line     int // source line, 0 if unknown
}

// String renders "<scope>:<line>: <severity>[<rule>]: <message>".
func (d Diagnostic) String() string {
	loc := d.Scope
	if d.Line > 0 {
		loc = fmt.Sprintf("%s:%d", d.Scope, d.Line)
	}
	return fmt.Sprintf("%s: %s[%s]: %s", loc, d.Severity, d.Rule, d.Message)
}

// Report is the result of Check.
type Report struct {
	Diagnostics []Diagnostic
}

// Errors reports how many diagnostics are errors.
func (r *Report) Errors() int {
	n := 0
	for _, d := range r.Diagnostics {
		if d.Severity == Error {
			n++
		}
	}
	return n
}

// OK is true when there are no error-severity diagnostics.
func (r *Report) OK() bool { return r.Errors() == 0 }

// Check runs all static checks over the model and returns a sorted report.
func Check(m *model.Model) *Report {
	r := &Report{}
	for _, f := range m.Flows {
		checkFlow(r, f)
	}
	checkCycles(r, m)
	checkDangling(r, m)
	checkOrphans(r, m)

	sort.SliceStable(r.Diagnostics, func(i, j int) bool {
		a, b := r.Diagnostics[i], r.Diagnostics[j]
		if a.Scope != b.Scope {
			return a.Scope < b.Scope
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Message < b.Message
	})
	return r
}

// ---- flow simulation ------------------------------------------------------

type step struct {
	inputs []string
	calls  []string
	output string
	errors []string
}

func checkFlow(r *Report, f model.Flow) {
	add := func(sev Severity, rule, msg string) {
		r.Diagnostics = append(r.Diagnostics, Diagnostic{
			Severity: sev, Rule: rule, Scope: f.Name, Message: msg, Line: f.Src.Line,
		})
	}

	available := map[string]bool{}
	for _, c := range f.Consumes {
		available[c] = true
	}
	declaredErrs := set(f.Errors)
	raisedErrs := map[string]bool{}

	for _, raw := range f.Steps {
		s := parseStep(raw)
		for _, in := range s.inputs {
			if !available[in] {
				add(Error, "starvation",
					fmt.Sprintf("step %q consumes %q, which nothing upstream produces (not a flow input or a prior step's output)", raw, in))
			}
		}
		for _, e := range s.errors {
			raisedErrs[e] = true
			if !declaredErrs[e] {
				add(Error, "unhandled-error",
					fmt.Sprintf("step %q may fail with %q, which the flow does not declare in errors:", raw, e))
			}
		}
		if s.output != "" {
			available[s.output] = true
		}
	}

	for _, p := range f.Produces {
		if !available[p] {
			add(Error, "unproduced-output",
				fmt.Sprintf("flow declares it produces %q, but no step produces it", p))
		}
	}
	for _, e := range f.Errors {
		if !raisedErrs[e] {
			add(Warning, "phantom-error",
				fmt.Sprintf("flow declares error %q that no step raises", e))
		}
	}
}

func parseStep(raw string) step {
	var s step
	left := raw
	if i := strings.Index(raw, "|"); i >= 0 {
		left = raw[:i]
		s.errors = splitTokens(raw[i+1:])
	}
	segs := strings.Split(left, "->")
	for i := range segs {
		segs[i] = strings.TrimSpace(segs[i])
	}
	// drop empty segments (e.g. trailing arrow)
	clean := segs[:0]
	for _, sg := range segs {
		if sg != "" {
			clean = append(clean, sg)
		}
	}
	switch len(clean) {
	case 0:
		// nothing
	case 1:
		s.output = clean[0] // a source with no declared inputs
	default:
		s.inputs = parseInputs(clean[0])
		s.output = clean[len(clean)-1]
		s.calls = clean[1 : len(clean)-1]
	}
	return s
}

func parseInputs(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "(")
	s = strings.TrimSuffix(s, ")")
	return splitTokens(s)
}

// ---- cycle detection ------------------------------------------------------

func checkCycles(r *Report, m *model.Model) {
	comps := map[string]bool{}
	for _, c := range m.Components {
		comps[c.Name] = true
	}
	line := map[string]int{}
	adj := map[string][]string{}
	var nodes []string
	for _, c := range m.Components {
		nodes = append(nodes, c.Name)
		line[c.Name] = c.Src.Line
		for _, call := range c.Calls {
			t := call.Target
			if comps[t] {
				adj[c.Name] = append(adj[c.Name], t)
				if t == c.Name {
					r.Diagnostics = append(r.Diagnostics, Diagnostic{
						Severity: Error, Rule: "cycle", Scope: c.Name, Line: c.Src.Line,
						Message: "component calls itself",
					})
				}
			}
		}
	}
	for _, comp := range stronglyConnected(nodes, adj) {
		if len(comp) < 2 {
			continue
		}
		r.Diagnostics = append(r.Diagnostics, Diagnostic{
			Severity: Error, Rule: "cycle", Scope: comp[0], Line: line[comp[0]],
			Message: "circular dependency among components: " + strings.Join(comp, " -> "),
		})
	}
}

// ---- model-level checks ---------------------------------------------------

func checkDangling(r *Report, m *model.Model) {
	comps := set(componentNames(m))
	flows := map[string]bool{}
	for _, f := range m.Flows {
		flows[f.Name] = true
	}
	for _, c := range m.Components {
		for _, call := range c.Calls {
			if call.Target != "" && !comps[call.Target] {
				r.Diagnostics = append(r.Diagnostics, Diagnostic{
					Severity: Warning, Rule: "dangling-ref", Scope: c.Name, Line: c.Src.Line,
					Message: fmt.Sprintf("calls %q, which is not a declared component", call.Target),
				})
			}
		}
	}
	for _, u := range m.UIs {
		if u.Drives != "" && !flows[u.Drives] {
			r.Diagnostics = append(r.Diagnostics, Diagnostic{
				Severity: Error, Rule: "dangling-ref", Scope: u.Name, Line: u.Src.Line,
				Message: fmt.Sprintf("drives %q, which is not a declared flow", u.Drives),
			})
		}
	}
}

// checkOrphans flags fully disconnected components that expose/emit/own nothing.
// This is deliberately stricter than the spec's literal wording so that genuine
// entry points (which have outgoing calls but no incoming ones) are not flagged.
func checkOrphans(r *Report, m *model.Model) {
	incoming := map[string]int{}
	for _, e := range m.Edges {
		if e.Kind == model.EdgeCalls {
			incoming[e.To]++
		}
	}
	for _, c := range m.Components {
		isolated := incoming[c.Name] == 0 && len(c.Calls) == 0
		bare := len(c.Exposes) == 0 && len(c.Emits) == 0 && len(c.Owns) == 0
		if isolated && bare {
			r.Diagnostics = append(r.Diagnostics, Diagnostic{
				Severity: Warning, Rule: "orphan", Scope: c.Name, Line: c.Src.Line,
				Message: "component is disconnected and exposes/emits/owns nothing",
			})
		}
	}
}

// ---- small helpers --------------------------------------------------------

func set(xs []string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func componentNames(m *model.Model) []string {
	out := make([]string, 0, len(m.Components))
	for _, c := range m.Components {
		out = append(out, c.Name)
	}
	return out
}

func splitTokens(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
