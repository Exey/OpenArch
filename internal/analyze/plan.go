package analyze

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/openarch/oarch/internal/model"
)

var (
	codeSpanRe = regexp.MustCompile("`([^`]+)`")
	linkRe     = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
)

// Update records one rewritten annotation.
type Update struct {
	Line   int
	Target string
	Before string
	After  string
}

// PlanResult is the outcome of a plan pass.
type PlanResult struct {
	Source  []byte
	Updates []Update
	Warns   []string
}

// Plan fills tool-owned annotations on milestone task items, in place. Only the
// matched annotation on matched lines changes; all other bytes (prose, headings,
// fenced blocks, authored annotations) are preserved. Tool-owned keys are
// `blast`, `depth`, `dependents` (always recomputed) and `risk` (only when its
// value is `auto`, so an authored `{risk: high}` is never clobbered).
func Plan(src []byte, m *model.Model) PlanResult {
	g := New(m)
	lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	res := PlanResult{}

	for i, line := range lines {
		rt := strings.TrimRight(line, " \t")
		if !isTaskItem(strings.TrimSpace(rt)) || !strings.HasSuffix(rt, "}") {
			continue
		}
		open := strings.LastIndexByte(rt, '{')
		if open < 0 {
			continue
		}
		prefix := rt[:open]
		oldAnn := rt[open:] // includes braces
		pairs := parsePairs(rt[open+1 : len(rt)-1])
		if !hasToolOwned(pairs) {
			continue
		}

		target, ok := extractTarget(prefix, g)
		if !ok {
			res.Warns = append(res.Warns, fmt.Sprintf(
				"line %d: tool-owned annotation but no resolvable component reference", i+1))
			continue
		}

		newAnn := render(recompute(pairs, g, target))
		if newAnn == oldAnn {
			continue // idempotent: nothing to change
		}
		lines[i] = prefix + newAnn
		res.Updates = append(res.Updates, Update{Line: i + 1, Target: target, Before: oldAnn, After: newAnn})
	}

	res.Source = []byte(strings.Join(lines, "\n"))
	return res
}

type kv struct{ Key, Value string }

func parsePairs(inner string) []kv {
	var out []kv
	for _, part := range strings.Split(inner, ",") {
		i := strings.IndexByte(part, ':')
		if i < 0 {
			continue
		}
		out = append(out, kv{
			Key:   strings.TrimSpace(part[:i]),
			Value: strings.TrimSpace(part[i+1:]),
		})
	}
	return out
}

func render(pairs []kv) string {
	parts := make([]string, len(pairs))
	for i, p := range pairs {
		parts[i] = p.Key + ": " + p.Value
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func hasToolOwned(pairs []kv) bool {
	for _, p := range pairs {
		switch p.Key {
		case "blast", "depth", "dependents":
			return true
		case "risk":
			if p.Value == "auto" {
				return true
			}
		}
	}
	return false
}

// recompute returns a new pair list with tool-owned keys refreshed from the
// graph. `blast` carries the dependents count and is followed by a `depth` key
// when depth > 0 (matching the spec form `{blast: N dependents, depth: D}`).
func recompute(pairs []kv, g *Graph, target string) []kv {
	b := g.BlastRadius(target)
	var out []kv
	for i := 0; i < len(pairs); i++ {
		p := pairs[i]
		switch p.Key {
		case "blast":
			out = append(out, kv{"blast", fmt.Sprintf("%d dependents", b.Dependents)})
			if i+1 < len(pairs) && pairs[i+1].Key == "depth" {
				i++ // absorb the existing depth pair; we re-emit below
			}
			if b.Depth > 0 {
				out = append(out, kv{"depth", strconv.Itoa(b.Depth)})
			}
		case "depth":
			if b.Depth > 0 {
				out = append(out, kv{"depth", strconv.Itoa(b.Depth)})
			}
		case "dependents":
			out = append(out, kv{"dependents", strconv.Itoa(b.Dependents)})
		case "risk":
			if p.Value == "auto" {
				out = append(out, kv{"risk", RiskBand(b)})
			} else {
				out = append(out, p)
			}
		default:
			out = append(out, p)
		}
	}
	return out
}

// extractTarget pulls the first component reference out of a task-item prefix:
// it looks at inline code spans first, then markdown links, strips any method
// suffix (`X.method` -> `X`) and strikethrough/backtick markers, and validates
// against known components.
func extractTarget(prefix string, g *Graph) (string, bool) {
	for _, m := range codeSpanRe.FindAllStringSubmatch(prefix, -1) {
		if t, ok := normalizeTarget(m[1], g); ok {
			return t, true
		}
	}
	for _, m := range linkRe.FindAllStringSubmatch(prefix, -1) {
		if t, ok := normalizeTarget(m[1], g); ok {
			return t, true
		}
	}
	return "", false
}

func normalizeTarget(s string, g *Graph) (string, bool) {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "~` ")
	if i := strings.IndexByte(s, '.'); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	if g.Has(s) {
		return s, true
	}
	return "", false
}

func isTaskItem(s string) bool {
	return strings.HasPrefix(s, "- [ ]") || strings.HasPrefix(s, "- [x]") || strings.HasPrefix(s, "- [X]")
}
