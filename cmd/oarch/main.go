// Command oarch is the CLI for the OpenArch language core.
//
// Subcommands:
//
//	oarch describe <dir> [-o out.oarch.md]   extract a model from a source tree
//	oarch check    <file.oarch.md>           parse and print a model summary
//	oarch fmt      <file.oarch.md>           rewrite the file in canonical form
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/openarch/oarch/internal/analyze"
	"github.com/openarch/oarch/internal/extract"
	"github.com/openarch/oarch/internal/model"
	"github.com/openarch/oarch/internal/parser"
	"github.com/openarch/oarch/internal/simulate"
	"github.com/openarch/oarch/internal/writer"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "describe":
		cmdDescribe(os.Args[2:])
	case "check":
		cmdCheck(os.Args[2:])
	case "plan":
		cmdPlan(os.Args[2:])
	case "analyze":
		cmdAnalyze(os.Args[2:])
	case "fmt":
		cmdFmt(os.Args[2:])
	default:
		usage()
	}
}

func cmdDescribe(args []string) {
	fs := flag.NewFlagSet("describe", flag.ExitOnError)
	out := fs.String("o", "", "write output to file (default: stdout)")
	fs.Parse(reorderFlags(args))
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: oarch describe <dir> [-o out.oarch.md]")
		os.Exit(2)
	}

	m, err := extract.NewNative().Describe(fs.Arg(0))
	if err != nil {
		die(err)
	}
	src := writer.Write(m)
	if *out == "" {
		os.Stdout.Write(src)
		return
	}
	if err := os.WriteFile(*out, src, 0o644); err != nil {
		die(err)
	}
	fmt.Fprintf(os.Stderr, "wrote %s (%d components, %d edges)\n", *out, len(m.Components), len(m.Edges))
}

func cmdCheck(args []string) {
	m := mustParse(args, "check")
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

	rep := simulate.Check(m)
	fmt.Println()
	if len(rep.Diagnostics) == 0 {
		fmt.Println("✓ no problems found")
		return
	}
	for _, d := range rep.Diagnostics {
		fmt.Println(d)
	}
	fmt.Printf("\n%d error(s), %d total finding(s)\n", rep.Errors(), len(rep.Diagnostics))
	if !rep.OK() {
		os.Exit(1)
	}
}

func cmdFmt(args []string) {
	os.Stdout.Write(writer.Write(mustParse(args, "fmt")))
}

func cmdPlan(args []string) {
	fs := flag.NewFlagSet("plan", flag.ExitOnError)
	write := fs.Bool("w", false, "write changes back to the input file in place")
	out := fs.String("o", "", "write output to file (default: stdout)")
	fs.Parse(reorderFlags(args))
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: oarch plan <file.oarch.md> [-w | -o out.oarch.md]")
		os.Exit(2)
	}
	path := fs.Arg(0)
	src, err := os.ReadFile(path)
	if err != nil {
		die(err)
	}
	m, err := parser.Parse(src)
	if err != nil {
		die(err)
	}

	res := analyze.Plan(src, m)
	for _, w := range res.Warns {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
	for _, u := range res.Updates {
		fmt.Fprintf(os.Stderr, "  line %d [%s]: %s -> %s\n", u.Line, u.Target, u.Before, u.After)
	}
	fmt.Fprintf(os.Stderr, "%d annotation(s) updated\n", len(res.Updates))

	switch {
	case *write:
		if err := os.WriteFile(path, res.Source, 0o644); err != nil {
			die(err)
		}
	case *out != "":
		if err := os.WriteFile(*out, res.Source, 0o644); err != nil {
			die(err)
		}
	default:
		os.Stdout.Write(res.Source)
	}
}

func cmdAnalyze(args []string) {
	m := mustParse(args, "analyze")
	g := analyze.New(m)
	fmt.Printf("%-24s %5s %5s %5s %5s %-7s\n", "component", "in", "out", "deps", "depth", "risk")
	for _, n := range g.Nodes() {
		b := g.BlastRadius(n)
		fmt.Printf("%-24s %5d %5d %5d %5d %-7s\n",
			n, g.FanIn(n), g.FanOut(n), b.Dependents, b.Depth, analyze.RiskBand(b))
	}
}

func mustParse(args []string, name string) *model.Model {
	if len(args) != 1 {
		fmt.Fprintf(os.Stderr, "usage: oarch %s <file.oarch.md>\n", name)
		os.Exit(2)
	}
	src, err := os.ReadFile(args[0])
	if err != nil {
		die(err)
	}
	m, err := parser.Parse(src)
	if err != nil {
		die(err)
	}
	return m
}

// reorderFlags moves flag tokens ahead of positional args so that both
// "describe -o out dir" and "describe dir -o out" parse correctly.
func reorderFlags(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			if a == "-o" && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: oarch <describe|check|plan|analyze|fmt> ...")
	os.Exit(2)
}

func die(err error) {
	fmt.Fprintln(os.Stderr, "oarch:", err)
	os.Exit(1)
}
