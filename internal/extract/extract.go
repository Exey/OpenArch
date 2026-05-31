// Package extract turns a real source tree into a model.Model — the "describe"
// direction of OpenArch.
//
// ArchScope integration note: ArchScope's analyzer and AnalysisResult live under
// its internal/ tree (internal/result, internal/scanner, internal/graph, …),
// which Go forbids importing from another module, and its CLI emits only HTML and
// SARIF — never a JSON model. So ArchScope cannot be linked as a library to obtain
// its model. The Extractor interface below is the seam where ArchScope can later
// be wired in (by vendoring its internal packages, or by adding a `--format json`
// exporter to ArchScope and shelling out to it). Phase 1 ships a native extractor
// that mirrors ArchScope's design: one self-registering LanguageSpec per language.
package extract

import (
	"sort"

	"github.com/openarch/oarch/internal/model"
)

// Extractor produces an OpenArch model from a source directory.
type Extractor interface {
	Describe(root string) (*model.Model, error)
}

// Decl is a top-level declaration found in a source file.
type Decl struct {
	Name     string
	Kind     string // type, struct, interface, func, enum, class, ...
	Exported bool
}

// ParseResult is what a LanguageSpec returns for a single file.
type ParseResult struct {
	Package string   // package/namespace name as declared in the file
	Decls   []Decl   // top-level declarations
	Imports []string // raw import paths/specifiers
}

// LanguageSpec recognizes and parses one language. Implementations register
// themselves from an init() so adding a language is one self-contained file,
// exactly as in ArchScope's internal/lang/.
type LanguageSpec interface {
	Name() string           // "go", "python", ...
	Match(path string) bool // by file extension
	Parse(path string, src []byte) (ParseResult, error)
}

var registry []LanguageSpec

// Register adds a LanguageSpec. Call from init().
func Register(s LanguageSpec) { registry = append(registry, s) }

// specFor returns the first registered spec matching path, or nil.
func specFor(path string) LanguageSpec {
	for _, s := range registry {
		if s.Match(path) {
			return s
		}
	}
	return nil
}

// Languages lists the names of registered language specs (sorted).
func Languages() []string {
	out := make([]string, 0, len(registry))
	for _, s := range registry {
		out = append(out, s.Name())
	}
	sort.Strings(out)
	return out
}
