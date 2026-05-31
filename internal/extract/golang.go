package extract

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
)

func init() { Register(goSpec{}) }

// goSpec parses Go source via the standard library AST — accurate, dependency-free.
type goSpec struct{}

func (goSpec) Name() string { return "go" }

func (goSpec) Match(path string) bool {
	return strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go")
}

func (goSpec) Parse(path string, src []byte) (ParseResult, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
	if err != nil {
		return ParseResult{}, err
	}

	res := ParseResult{Package: f.Name.Name}

	for _, imp := range f.Imports {
		if imp.Path == nil {
			continue
		}
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		res.Imports = append(res.Imports, p)
	}

	for _, d := range f.Decls {
		switch decl := d.(type) {
		case *ast.GenDecl:
			if decl.Tok != token.TYPE {
				continue // skip const/var/import groups
			}
			for _, spec := range decl.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				res.Decls = append(res.Decls, Decl{
					Name:     ts.Name.Name,
					Kind:     typeKind(ts.Type),
					Exported: ts.Name.IsExported(),
				})
			}
		case *ast.FuncDecl:
			if decl.Recv != nil {
				continue // methods are part of their type, not standalone owns
			}
			res.Decls = append(res.Decls, Decl{
				Name:     decl.Name.Name,
				Kind:     "func",
				Exported: decl.Name.IsExported(),
			})
		}
	}
	return res, nil
}

func typeKind(t ast.Expr) string {
	switch t.(type) {
	case *ast.StructType:
		return "struct"
	case *ast.InterfaceType:
		return "interface"
	default:
		return "type"
	}
}
