package simulate

import (
	"os"
	"sort"
	"testing"

	"github.com/openarch/oarch/internal/model"
	"github.com/openarch/oarch/internal/parser"
)

// cleanFlow mirrors the CheckoutOrder flow from the spec; it must pass.
func cleanModel() *model.Model {
	m := &model.Model{
		Components: []model.Component{
			{Name: "UserService", Owns: []string{"User"}, Calls: []model.Call{model.NewCall("AuthService")}},
			{Name: "AuthService", Exposes: []model.Contract{{Verb: "RPC", Path: "Verify"}}},
		},
		Flows: []model.Flow{{
			Name:     "CheckoutOrder",
			Consumes: []string{"Cart", "PaymentToken"},
			Produces: []string{"OrderConfirmation"},
			Errors:   []string{"PaymentDeclined", "InventoryShortage"},
			Steps: []string{
				"Cart -> InventoryService.reserve -> Reservation | InventoryShortage",
				"PaymentToken -> PaymentService.charge -> Receipt | PaymentDeclined",
				"(Reservation, Receipt) -> OrderService.create -> OrderConfirmation",
			},
		}},
	}
	m.DeriveEdges()
	return m
}

func TestCleanModelPasses(t *testing.T) {
	rep := Check(cleanModel())
	if !rep.OK() {
		t.Fatalf("expected clean model to pass; got:\n%s", join(rep))
	}
	if len(rep.Diagnostics) != 0 {
		t.Errorf("expected no diagnostics; got:\n%s", join(rep))
	}
}

func TestStarvationAndErrors(t *testing.T) {
	m := &model.Model{
		Flows: []model.Flow{{
			Name:     "BadCheckout",
			Consumes: []string{"Cart"},
			Produces: []string{"Receipt", "GiftWrap"},
			Errors:   []string{"PaymentDeclined"},
			Steps: []string{
				"Cart -> Pay.charge -> Receipt | CardExpired",
				"Token -> Verify.run -> Claims",
			},
		}},
	}
	m.DeriveEdges()
	got := rules(Check(m))

	want := map[string]bool{
		"starvation":        true, // Token not produced upstream
		"unhandled-error":   true, // CardExpired not declared
		"unproduced-output": true, // GiftWrap never produced
		"phantom-error":     true, // PaymentDeclined never raised
	}
	for w := range want {
		if !got[w] {
			t.Errorf("expected rule %q to fire; rules=%v", w, keys(got))
		}
	}
}

func TestCycleDetected(t *testing.T) {
	m := &model.Model{
		Components: []model.Component{
			{Name: "Aye", Owns: []string{"Thing"}, Calls: []model.Call{model.NewCall("Bee")}},
			{Name: "Bee", Owns: []string{"Other"}, Calls: []model.Call{model.NewCall("Aye")}},
		},
	}
	m.DeriveEdges()
	if !rules(Check(m))["cycle"] {
		t.Errorf("expected cycle between Aye and Bee")
	}
}

func TestDanglingRef(t *testing.T) {
	m := &model.Model{
		Components: []model.Component{
			{Name: "Aye", Owns: []string{"Thing"}, Calls: []model.Call{model.NewCall("Ghost")}},
		},
	}
	m.DeriveEdges()
	if !rules(Check(m))["dangling-ref"] {
		t.Errorf("expected dangling-ref for Ghost")
	}
}

func TestBrokenFixture(t *testing.T) {
	src, err := os.ReadFile("../../testdata/broken.oarch.md")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	m, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	rep := Check(m)
	got := rules(rep)
	for _, w := range []string{"starvation", "unhandled-error", "unproduced-output", "phantom-error", "cycle", "dangling-ref"} {
		if !got[w] {
			t.Errorf("broken fixture: expected %q; got %v", w, keys(got))
		}
	}
	if rep.OK() {
		t.Errorf("broken fixture should not be OK")
	}
}

// helpers
func rules(r *Report) map[string]bool {
	out := map[string]bool{}
	for _, d := range r.Diagnostics {
		out[d.Rule] = true
	}
	return out
}

func keys(m map[string]bool) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

func join(r *Report) string {
	var s string
	for _, d := range r.Diagnostics {
		s += d.String() + "\n"
	}
	return s
}
