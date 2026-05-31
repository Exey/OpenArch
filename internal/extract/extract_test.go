package extract

import (
	"reflect"
	"testing"

	"github.com/openarch/oarch/internal/model"
)

func TestGoRegistered(t *testing.T) {
	langs := Languages()
	if len(langs) != 1 || langs[0] != "go" {
		t.Fatalf("languages = %v; want [go]", langs)
	}
}

func TestDescribeSampleApp(t *testing.T) {
	m, err := NewNative().Describe("../../testdata/sampleapp")
	if err != nil {
		t.Fatalf("describe: %v", err)
	}

	if m.System.Name != "sampleapp" {
		t.Errorf("system name = %q; want sampleapp", m.System.Name)
	}

	got := map[string]model.Component{}
	for _, c := range m.Components {
		got[c.Name] = c
	}

	// store: owns User + Repo, no internal calls
	store, ok := got["store"]
	if !ok {
		t.Fatalf("missing component 'store'; got %v", componentNames(m))
	}
	if !reflect.DeepEqual(store.Owns, []string{"Repo", "User"}) {
		t.Errorf("store.Owns = %v; want [Repo User]", store.Owns)
	}
	if len(store.Calls) != 0 {
		t.Errorf("store.Calls = %v; want none", store.Calls)
	}

	// api: owns Handler, calls store
	api, ok := got["api"]
	if !ok {
		t.Fatalf("missing component 'api'")
	}
	if !reflect.DeepEqual(api.Owns, []string{"Handler"}) {
		t.Errorf("api.Owns = %v; want [Handler]", api.Owns)
	}
	if !hasCall(api, "store") {
		t.Errorf("api should call store; calls=%v", api.Calls)
	}

	// root (sampleapp): calls api and store
	root, ok := got["sampleapp"]
	if !ok {
		t.Fatalf("missing root component 'sampleapp'")
	}
	if !hasCall(root, "api") || !hasCall(root, "store") {
		t.Errorf("root should call api and store; calls=%v", root.Calls)
	}

	// edges derived: api->store, sampleapp->api, sampleapp->store = 3 calls edges
	calls := 0
	for _, e := range m.Edges {
		if e.Kind == model.EdgeCalls {
			calls++
		}
	}
	if calls != 3 {
		t.Errorf("derived call edges = %d; want 3 (%v)", calls, m.Edges)
	}
}

func componentNames(m *model.Model) []string {
	var n []string
	for _, c := range m.Components {
		n = append(n, c.Name)
	}
	return n
}

func hasCall(c model.Component, target string) bool {
	for _, call := range c.Calls {
		if call.Target == target {
			return true
		}
	}
	return false
}
