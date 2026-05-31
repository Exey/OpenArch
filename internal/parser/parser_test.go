package parser

import (
	"os"
	"reflect"
	"testing"

	"github.com/openarch/oarch/internal/model"
	"github.com/openarch/oarch/internal/writer"
)

// sampleModel constructs the model the testdata fixture should parse into, and
// is also the seed for the model round-trip test.
func sampleModel() *model.Model {
	m := &model.Model{
		System: model.System{Name: "ShopPlatform"},
		Data: []model.DataDecl{
			{Kind: model.KindData, Name: "User", Fields: []string{"id", "email", "createdAt"}},
			{Kind: model.KindData, Name: "Session", Fields: []string{"token", "userId", "expiresAt"}},
			{Kind: model.KindEvent, Name: "UserRegistered", Fields: []string{"userId", "email"}},
			{Kind: model.KindError, Name: "AuthError"},
			{Kind: model.KindError, Name: "PaymentDeclined"},
			{Kind: model.KindError, Name: "InventoryShortage"},
		},
		Components: []model.Component{
			{
				Name:    "UserService",
				Owns:    []string{"User", "Session"},
				Exposes: []model.Contract{{Verb: "GET", Path: "/users/:id", Returns: "UserDTO"}},
				Calls:   []model.Call{model.NewCall("AuthService.verify(token) -> Claims | AuthError")},
				Emits:   []string{"UserRegistered"},
				Stores:  []model.Binding{{Kind: "Postgres", Name: "users"}},
				Tags:    []string{"core", "pii"},
			},
			{
				Name:    "AuthService",
				Exposes: []model.Contract{{Verb: "RPC", Path: "Verify(token)", Returns: "Claims | AuthError"}},
				Tags:    []string{"core"},
			},
		},
		Flows: []model.Flow{
			{
				Name:     "CheckoutOrder",
				Consumes: []string{"Cart", "PaymentToken"},
				Produces: []string{"OrderConfirmation"},
				Errors:   []string{"PaymentDeclined", "InventoryShortage"},
				Steps: []string{
					"Cart -> InventoryService.reserve -> Reservation | InventoryShortage",
					"PaymentToken -> PaymentService.charge -> Receipt | PaymentDeclined",
					"(Reservation, Receipt) -> OrderService.create -> OrderConfirmation",
				},
			},
		},
		Deploys: []model.Deploy{
			{
				Name:    "UserService",
				Runtime: "container (go1.22)",
				Scales:  "2..10 replicas",
				Needs:   []string{"postgres-primary", "redis-cache"},
				Env:     []string{"DATABASE_URL", "JWT_SECRET (secret)"},
				SLA:     "p99 < 150ms",
			},
		},
		UIs: []model.UI{
			{
				Name:    "CheckoutPage",
				Renders: []string{"OrderSummary", "PaymentForm"},
				Drives:  "CheckoutOrder",
				Spec:    `openui "ui/checkout-page.ui.json"`,
			},
		},
		Milestones: []model.Milestone{
			{
				Name: "Milestone v1 — Auth hardening",
				Annotations: []model.Annotation{
					{Key: "target", Value: "2026-Q3"},
					{Key: "owner", Value: "platform-team"},
				},
				Items: []model.MilestoneItem{
					{Done: true, Text: "Capture current auth boundary"},
					{Done: false, Text: "Add token rotation", Annotations: []model.Annotation{{Key: "risk", Value: "high"}}},
					{Done: false, Text: "Delete legacy store", Annotations: []model.Annotation{{Key: "blast", Value: "auto"}}},
				},
			},
		},
	}
	m.DeriveEdges()
	return m
}

// TestModelRoundTrip is the Phase 0 acceptance test: parse(write(m)) == m.
func TestModelRoundTrip(t *testing.T) {
	want := sampleModel()

	got, err := Parse(writer.Write(want))
	if err != nil {
		t.Fatalf("parse after write: %v", err)
	}
	got.ClearSource()
	want.ClearSource()

	if !reflect.DeepEqual(got, want) {
		t.Errorf("round-trip mismatch\n--- got ---\n%#v\n--- want ---\n%#v", got, want)
	}
}

// TestFixtureParses checks the hand-authored fixture lowers to the same model
// (modulo source positions), proving the writer's canonical form and a
// human-authored file converge.
func TestFixtureParses(t *testing.T) {
	src, err := os.ReadFile("../../testdata/sample.oarch.md")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	got, err := Parse(src)
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	got.ClearSource()

	want := sampleModel()
	want.ClearSource()

	if !reflect.DeepEqual(got, want) {
		t.Errorf("fixture model mismatch\n--- got ---\n%#v\n--- want ---\n%#v", got, want)
	}
}

// TestWriteStableUnderReparse: write -> parse -> write yields identical bytes.
func TestWriteStableUnderReparse(t *testing.T) {
	first := writer.Write(sampleModel())
	m2, err := Parse(first)
	if err != nil {
		t.Fatalf("reparse: %v", err)
	}
	second := writer.Write(m2)
	if string(first) != string(second) {
		t.Errorf("writer not idempotent under reparse\n--- first ---\n%s\n--- second ---\n%s", first, second)
	}
}

func TestEdgesDerived(t *testing.T) {
	m := sampleModel()
	var calls, drives, needs int
	for _, e := range m.Edges {
		switch e.Kind {
		case model.EdgeCalls:
			calls++
		case model.EdgeDrives:
			drives++
		case model.EdgeNeeds:
			needs++
		}
	}
	if calls != 1 || drives != 1 || needs != 2 {
		t.Errorf("edges: calls=%d drives=%d needs=%d; want 1/1/2", calls, drives, needs)
	}
}
