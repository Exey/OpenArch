// Command oarch is the Phase 0 CLI for the OpenArch language core.
//
// Subcommands:
//
//	oarch check <file.oarch.md>   parse and print a model summary
//	oarch fmt   <file.oarch.md>   rewrite the file in canonical form (stdout)
package main

import (
	"fmt"
	"os"

	"github.com/openarch/oarch/internal/model"
	"github.com/openarch/oarch/internal/parser"
	"github.com/openarch/oarch/internal/writer"
)

func main() {
	if len(os.Args) < 3 {
		usage()
	}
	cmd, path := os.Args[1], os.Args[2]

	src, err := os.ReadFile(path)
	if err != nil {
		die(err)
	}
	m, err := parser.Parse(src)
	if err != nil {
		die(err)
	}

	switch cmd {
	case "check":
		summarize(m)
	case "fmt":
		os.Stdout.Write(writer.Write(m))
	default:
		usage()
	}
}

func summarize(m *model.Model) {
	fmt.Printf("system:     %s\n", orNone(m.System.Name))
	fmt.Printf("data/decls: %d\n", len(m.Data))
	fmt.Printf("components: %d\n", len(m.Components))
	fmt.Printf("flows:      %d\n", len(m.Flows))
	fmt.Printf("deploys:    %d\n", len(m.Deploys))
	fmt.Printf("ui:         %d\n", len(m.UIs))
	fmt.Printf("milestones: %d\n", len(m.Milestones))
	fmt.Printf("edges:      %d (derived)\n", len(m.Edges))
	for _, e := range m.Edges {
		fmt.Printf("  %s --%s--> %s\n", e.From, e.Kind, e.To)
	}
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: oarch <check|fmt> <file.oarch.md>")
	os.Exit(2)
}

func die(err error) {
	fmt.Fprintln(os.Stderr, "oarch:", err)
	os.Exit(1)
}
