package extract

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/openarch/oarch/internal/model"
)

// Native is the Phase 1 extractor: a dependency-free tree walker driven by the
// registered LanguageSpecs.
type Native struct{}

// NewNative returns the native extractor.
func NewNative() *Native { return &Native{} }

// pkg aggregates parsed files sharing one directory (one component).
type pkg struct {
	rel     string // directory relative to root ("." for root)
	name    string // declared package/namespace name
	owns    map[string]struct{}
	imports map[string]struct{}
	files   int
}

// Describe walks root and builds a model.
func (Native) Describe(root string) (*model.Model, error) {
	root = filepath.Clean(root)
	modulePath := readGoModule(root) // "" if none
	systemName := baseName(modulePath)
	if systemName == "" {
		systemName = filepath.Base(root)
	}

	pkgs := map[string]*pkg{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDir(d.Name()) && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		spec := specFor(path)
		if spec == nil {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return nil // unreadable file: skip, don't fail the whole walk
		}
		pr, err := spec.Parse(path, src)
		if err != nil {
			return nil // unparsable file: skip
		}
		rel := relDir(root, path)
		p := pkgs[rel]
		if p == nil {
			p = &pkg{rel: rel, name: pr.Package, owns: map[string]struct{}{}, imports: map[string]struct{}{}}
			pkgs[rel] = p
		}
		if p.name == "" {
			p.name = pr.Package
		}
		p.files++
		for _, dcl := range pr.Decls {
			if dcl.Exported && isDataKind(dcl.Kind) {
				p.owns[dcl.Name] = struct{}{}
			}
		}
		for _, imp := range pr.Imports {
			p.imports[imp] = struct{}{}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// name(rel) maps a package directory to its component name.
	name := func(rel string) string {
		if rel == "." {
			return systemName
		}
		return rel
	}

	m := &model.Model{System: model.System{Name: systemName}}
	for _, p := range pkgs {
		c := model.Component{Name: name(p.rel), Tags: []string{"go"}}
		c.Owns = sortedKeys(p.owns)

		// internal imports -> calls/edges to sibling components
		targets := map[string]struct{}{}
		for imp := range p.imports {
			rel, ok := internalTarget(modulePath, imp)
			if !ok {
				continue
			}
			if _, exists := pkgs[rel]; !exists {
				continue
			}
			if rel == p.rel {
				continue // self-import (shouldn't happen, but be safe)
			}
			targets[name(rel)] = struct{}{}
		}
		for _, t := range sortedKeys(targets) {
			c.Calls = append(c.Calls, model.NewCall(t))
		}
		m.Components = append(m.Components, c)
	}

	sort.Slice(m.Components, func(i, j int) bool { return m.Components[i].Name < m.Components[j].Name })
	m.DeriveEdges()
	return m, nil
}

// ---- helpers --------------------------------------------------------------

func isDataKind(k string) bool {
	switch k {
	case "struct", "interface", "type":
		return true
	}
	return false
}

func skipDir(name string) bool {
	switch name {
	case ".git", "node_modules", "vendor", ".idea", ".vscode":
		return true
	}
	return strings.HasPrefix(name, ".") && name != "."
}

func relDir(root, file string) string {
	rel, err := filepath.Rel(root, filepath.Dir(file))
	if err != nil {
		return "."
	}
	return filepath.ToSlash(rel)
}

// internalTarget reports whether imp is internal to module and returns the
// package directory relative to the module root.
func internalTarget(module, imp string) (string, bool) {
	if module == "" {
		return "", false
	}
	if imp == module {
		return ".", true
	}
	if strings.HasPrefix(imp, module+"/") {
		return strings.TrimPrefix(imp, module+"/"), true
	}
	return "", false
}

func readGoModule(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}

func baseName(modulePath string) string {
	if modulePath == "" {
		return ""
	}
	return modulePath[strings.LastIndexByte(modulePath, '/')+1:]
}

func sortedKeys(m map[string]struct{}) []string {
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
