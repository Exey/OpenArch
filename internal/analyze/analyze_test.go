package analyze

import (
	"os"
	"strings"
	"testing"

	"github.com/openarch/oarch/internal/model"
	"github.com/openarch/oarch/internal/parser"
)

func authModel() *model.Model {
	m := &model.Model{
		Components: []model.Component{
			{Name: "Gateway", Calls: []model.Call{model.NewCall("AuthService")}},
			{Name: "UserService", Calls: []model.Call{model.NewCall("AuthService")}},
			{Name: "BillingService", Calls: []model.Call{model.NewCall("AuthService")}},
			{Name: "AuthService", Calls: []model.Call{model.NewCall("TokenStore")}},
			{Name: "TokenStore"},
		},
	}
	m.DeriveEdges()
	return m
}

func TestBlastRadius(t *testing.T) {
	g := New(authModel())

	auth := g.BlastRadius("AuthService")
	if auth.Dependents != 3 || auth.Depth != 1 {
		t.Errorf("AuthService blast = %d deps depth %d; want 3/1 (%v)", auth.Dependents, auth.Depth, auth.List)
	}

	tok := g.BlastRadius("TokenStore")
	if tok.Dependents != 4 || tok.Depth != 2 {
		t.Errorf("TokenStore blast = %d deps depth %d; want 4/2 (%v)", tok.Dependents, tok.Depth, tok.List)
	}

	gw := g.BlastRadius("Gateway")
	if gw.Dependents != 0 {
		t.Errorf("Gateway blast = %d; want 0", gw.Dependents)
	}
}

func TestFanInOut(t *testing.T) {
	g := New(authModel())
	if g.FanIn("AuthService") != 3 {
		t.Errorf("AuthService fan-in = %d; want 3", g.FanIn("AuthService"))
	}
	if g.FanOut("AuthService") != 1 {
		t.Errorf("AuthService fan-out = %d; want 1", g.FanOut("AuthService"))
	}
}

func TestPlanFillsBlast(t *testing.T) {
	src, err := os.ReadFile("../../testdata/plan.oarch.md")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	m, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	res := Plan(src, m)
	got := string(res.Source)

	for _, want := range []string{
		"`AuthService.rotate`  {blast: 3 dependents, depth: 1, risk: high}",
		"[TokenStore](#tokenstore)  {blast: 4 dependents, depth: 2}",
		"`Gateway`  {blast: 0 dependents}",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("plan output missing %q", want)
		}
	}

	// authored, non-tool-owned annotation is untouched
	if !strings.Contains(got, "Write the migration runbook  {owner: alice}") {
		t.Errorf("authored annotation was altered")
	}
	// prose / headings preserved
	if !strings.Contains(got, "A fixture with a real dependency graph") {
		t.Errorf("prose was not preserved")
	}
}

func TestPlanIdempotent(t *testing.T) {
	src, _ := os.ReadFile("../../testdata/plan.oarch.md")
	m, _ := parser.Parse(src)

	first := Plan(src, m).Source
	m2, _ := parser.Parse(first)
	second := Plan(first, m2)

	if string(second.Source) != string(first) {
		t.Errorf("plan not idempotent on second run")
	}
	if len(second.Updates) != 0 {
		t.Errorf("second plan reported %d updates; want 0", len(second.Updates))
	}
}

func TestPlanWarnsUnresolved(t *testing.T) {
	src := []byte("## Milestone x\n- [ ] do a thing  {blast: auto}\n")
	m, _ := parser.Parse(src)
	res := Plan(src, m)
	if len(res.Warns) != 1 {
		t.Errorf("expected 1 warning for unresolved target; got %v", res.Warns)
	}
	if string(res.Source) != string(src) {
		t.Errorf("unresolved annotation should be left unchanged")
	}
}
