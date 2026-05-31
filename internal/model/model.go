// Package model defines the OpenArch core graph: the typed form a .oarch.md
// file is lowered into by the parser and rendered from by the writer.
//
// Phase 0 scope: enough of the language to round-trip (parse(write(m)) == m)
// for the constructs in the v2 spec — data/event/error, components, flows,
// deploys, ui blocks, and milestones. Edges are *derived* (see DeriveEdges)
// and therefore excluded from round-trip equality.
package model

// SourceRef records where a declaration came from in the source file.
// It is populated by the parser (for later drift attribution / editor links)
// and is positional, so it is cleared via ClearSource before round-trip
// comparison.
type SourceRef struct {
	Line int // 1-based line of the declaration's opening line; 0 = unknown
}

// Model is the whole parsed document.
type Model struct {
	System     System
	Data       []DataDecl // data | event | error declarations, in source order
	Components []Component
	Flows      []Flow
	Deploys    []Deploy
	UIs        []UI
	Milestones []Milestone
	Edges      []Edge // derived; not authored, not round-tripped
}

// System is the top-level scope, taken from the level-1 (#) heading.
type System struct {
	Name string
}

// DeclKind distinguishes the vocabulary declarations sharing one syntax family.
type DeclKind string

const (
	KindData  DeclKind = "data"
	KindEvent DeclKind = "event"
	KindError DeclKind = "error"
)

// DataDecl is a data/event/error declaration. error decls carry no Fields.
type DataDecl struct {
	Kind   DeclKind
	Name   string
	Fields []string
	Src    SourceRef
}

// Contract is an inbound interface, e.g. "GET /users/:id -> UserDTO".
type Contract struct {
	Verb    string // GET, POST, RPC, SUB, ...
	Path    string // /users/:id, AuthService.Verify, queue name, ...
	Returns string // UserDTO; "" if none
}

// Call is an outbound dependency. Raw is the source of truth for rendering;
// Target is a best-effort extraction used to build edges. Always construct via
// NewCall so Target stays consistent with Raw across a round-trip.
type Call struct {
	Raw    string
	Target string
}

// NewCall extracts the call target deterministically from the raw expression
// (the identifier before the first '.', '(' or space).
func NewCall(raw string) Call {
	return Call{Raw: raw, Target: callTarget(raw)}
}

func callTarget(raw string) string {
	for i, r := range raw {
		if r == '.' || r == '(' || r == ' ' {
			return raw[:i]
		}
	}
	return raw
}

// Binding is a persistence binding, e.g. Postgres "users".
type Binding struct {
	Kind string // Postgres, Redis, S3, ...
	Name string // logical store name
}

// Component is a unit of the system (service, module, package).
type Component struct {
	Name     string
	Owns     []string
	Exposes  []Contract
	Calls    []Call
	Emits    []string
	Consumes []string
	Stores   []Binding
	Tags     []string
	Src      SourceRef
}

// Flow describes data movement and is the unit the simulator (Phase 2) checks.
// Steps are kept as canonical trimmed strings in Phase 0.
type Flow struct {
	Name     string
	Consumes []string
	Produces []string
	Errors   []string
	Steps    []string
	Src      SourceRef
}

// Deploy describes infrastructure for a component.
type Deploy struct {
	Name    string
	Runtime string
	Scales  string
	Needs   []string
	Env     []string
	SLA     string
	Src     SourceRef
}

// UI models a generative-UI surface (OpenUI), linking it to the flow it drives.
type UI struct {
	Name    string
	Renders []string
	Drives  string // a flow name
	Spec    string // raw value, e.g. openui "ui/checkout.ui.json"
	Src     SourceRef
}

// Annotation is a {key: value} pair on a heading or task item, order-preserving.
type Annotation struct {
	Key   string
	Value string
}

// Milestone is a planning unit: a heading (name starts with "Milestone") plus a
// Markdown task list.
type Milestone struct {
	Name        string
	Annotations []Annotation
	Items       []MilestoneItem
	Src         SourceRef
}

// MilestoneItem is one task-list entry.
type MilestoneItem struct {
	Done        bool
	Text        string
	Annotations []Annotation
}

// EdgeKind classifies a derived relationship.
type EdgeKind string

const (
	EdgeCalls  EdgeKind = "calls"
	EdgeDrives EdgeKind = "drives"
	EdgeNeeds  EdgeKind = "needs"
)

// Edge is a derived relationship in the graph.
type Edge struct {
	From string
	To   string
	Kind EdgeKind
}

// DeriveEdges computes the relationship graph from authored fields. It is
// idempotent and replaces any existing edges.
func (m *Model) DeriveEdges() {
	var edges []Edge
	for _, c := range m.Components {
		for _, call := range c.Calls {
			if call.Target != "" {
				edges = append(edges, Edge{From: c.Name, To: call.Target, Kind: EdgeCalls})
			}
		}
	}
	for _, u := range m.UIs {
		if u.Drives != "" {
			edges = append(edges, Edge{From: u.Name, To: u.Drives, Kind: EdgeDrives})
		}
	}
	for _, d := range m.Deploys {
		for _, n := range d.Needs {
			edges = append(edges, Edge{From: d.Name, To: n, Kind: EdgeNeeds})
		}
	}
	m.Edges = edges
}

// ClearSource zeroes all positional SourceRefs. Used before round-trip equality
// checks, where line numbers are expected to differ.
func (m *Model) ClearSource() {
	for i := range m.Data {
		m.Data[i].Src = SourceRef{}
	}
	for i := range m.Components {
		m.Components[i].Src = SourceRef{}
	}
	for i := range m.Flows {
		m.Flows[i].Src = SourceRef{}
	}
	for i := range m.Deploys {
		m.Deploys[i].Src = SourceRef{}
	}
	for i := range m.UIs {
		m.UIs[i].Src = SourceRef{}
	}
	for i := range m.Milestones {
		m.Milestones[i].Src = SourceRef{}
	}
}
