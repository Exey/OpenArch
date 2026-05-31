// Package parser lowers a .oarch.md source file into a model.Model.
//
// It is intentionally line-oriented rather than a full CommonMark parse: the
// formal layer of OpenArch lives in fenced ```openarch blocks and a few native
// Markdown constructs (level-1 heading = system, "Milestone…" heading + task
// list = milestone). Everything else is prose the model ignores. This keeps
// source spans exact and round-tripping deterministic.
package parser

import (
	"fmt"
	"strings"

	"github.com/openarch/oarch/internal/model"
)

// Parse reads OpenArch source and returns the model.
func Parse(src []byte) (*model.Model, error) {
	lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	m := &model.Model{}
	var cur *model.Milestone // milestone currently collecting task items

	i := 0
	for i < len(lines) {
		raw := lines[i]
		line := strings.TrimRight(raw, " \t")
		trimmed := strings.TrimSpace(line)

		switch {
		case strings.HasPrefix(trimmed, "```openarch"):
			end := findFenceEnd(lines, i+1)
			if end == -1 {
				return nil, fmt.Errorf("line %d: unterminated ```openarch block", i+1)
			}
			if err := parseBlock(lines[i+1:end], i+2, m); err != nil {
				return nil, err
			}
			cur = nil
			i = end + 1

		case isHeading(line):
			level, text := splitHeading(line)
			text, anns := splitTrailingAnnotation(text)
			if strings.HasPrefix(strings.ToLower(text), "milestone") {
				m.Milestones = append(m.Milestones, model.Milestone{
					Name:        text,
					Annotations: anns,
					Src:         model.SourceRef{Line: i + 1},
				})
				cur = &m.Milestones[len(m.Milestones)-1]
			} else {
				if level == 1 && m.System.Name == "" {
					m.System.Name = text
				}
				cur = nil
			}
			i++

		case cur != nil && isTaskItem(trimmed):
			done, text := splitTaskItem(trimmed)
			text, anns := splitTrailingAnnotation(text)
			cur.Items = append(cur.Items, model.MilestoneItem{
				Done: done, Text: text, Annotations: anns,
			})
			i++

		default:
			// prose / blank — ignored by the model
			i++
		}
	}
	m.DeriveEdges()
	return m, nil
}

func findFenceEnd(lines []string, from int) int {
	for j := from; j < len(lines); j++ {
		if strings.TrimSpace(lines[j]) == "```" {
			return j
		}
	}
	return -1
}

// ---- openarch block parsing ---------------------------------------------

func parseBlock(body []string, startLine int, m *model.Model) error {
	k := 0
	for k < len(body) {
		line := strings.TrimSpace(body[k])
		if line == "" {
			k++
			continue
		}
		kw := firstWord(line)
		switch kw {
		case "data", "event", "error":
			d, err := parseDataDecl(line)
			if err != nil {
				return fmt.Errorf("line %d: %w", startLine+k, err)
			}
			d.Src = model.SourceRef{Line: startLine + k}
			m.Data = append(m.Data, d)
			k++

		case "component", "flow", "deploy", "ui":
			end := matchBrace(body, k)
			if end == -1 {
				return fmt.Errorf("line %d: unterminated %s block", startLine+k, kw)
			}
			if err := parseBraceDecl(kw, body[k:end+1], startLine+k, m); err != nil {
				return err
			}
			k = end + 1

		default:
			return fmt.Errorf("line %d: unknown declaration %q", startLine+k, kw)
		}
	}
	return nil
}

// matchBrace returns the index (within body) of the line holding the closing
// "}" for a brace declaration that opens at body[start].
func matchBrace(body []string, start int) int {
	for j := start; j < len(body); j++ {
		if strings.TrimSpace(body[j]) == "}" {
			return j
		}
	}
	return -1
}

func parseDataDecl(line string) (model.DataDecl, error) {
	kw := firstWord(line)
	rest := strings.TrimSpace(line[len(kw):])
	d := model.DataDecl{Kind: model.DeclKind(kw)}
	if i := strings.IndexByte(rest, '{'); i >= 0 {
		d.Name = strings.TrimSpace(rest[:i])
		inner := rest[i+1:]
		if j := strings.IndexByte(inner, '}'); j >= 0 {
			inner = inner[:j]
		}
		d.Fields = splitList(inner)
	} else {
		d.Name = strings.TrimSpace(rest)
	}
	if d.Name == "" {
		return d, fmt.Errorf("%s declaration missing name", kw)
	}
	return d, nil
}

func parseBraceDecl(kw string, block []string, startLine int, m *model.Model) error {
	name := braceName(block[0])
	if name == "" {
		return fmt.Errorf("line %d: %s missing name", startLine, kw)
	}
	fields := readFields(block) // ordered (key,value), with steps captured specially
	src := model.SourceRef{Line: startLine}

	switch kw {
	case "component":
		c := model.Component{Name: name, Src: src}
		for _, f := range fields {
			switch f.key {
			case "owns":
				c.Owns = append(c.Owns, splitList(f.val)...)
			case "exposes":
				c.Exposes = append(c.Exposes, parseContract(f.val))
			case "calls":
				c.Calls = append(c.Calls, model.NewCall(f.val))
			case "emits":
				c.Emits = append(c.Emits, splitList(f.val)...)
			case "consumes":
				c.Consumes = append(c.Consumes, splitList(f.val)...)
			case "stores":
				c.Stores = append(c.Stores, parseBinding(f.val))
			case "tags":
				c.Tags = append(c.Tags, splitList(f.val)...)
			}
		}
		m.Components = append(m.Components, c)

	case "flow":
		fl := model.Flow{Name: name, Src: src}
		for _, f := range fields {
			switch f.key {
			case "consumes":
				fl.Consumes = append(fl.Consumes, splitList(f.val)...)
			case "produces":
				fl.Produces = append(fl.Produces, splitList(f.val)...)
			case "errors":
				fl.Errors = append(fl.Errors, splitList(f.val)...)
			case "steps":
				fl.Steps = append(fl.Steps, f.steps...)
			}
		}
		m.Flows = append(m.Flows, fl)

	case "deploy":
		d := model.Deploy{Name: name, Src: src}
		for _, f := range fields {
			switch f.key {
			case "runtime":
				d.Runtime = f.val
			case "scales":
				d.Scales = f.val
			case "needs":
				d.Needs = append(d.Needs, splitList(f.val)...)
			case "env":
				d.Env = append(d.Env, splitList(f.val)...)
			case "sla":
				d.SLA = f.val
			}
		}
		m.Deploys = append(m.Deploys, d)

	case "ui":
		u := model.UI{Name: name, Src: src}
		for _, f := range fields {
			switch f.key {
			case "renders":
				u.Renders = append(u.Renders, splitList(f.val)...)
			case "drives":
				u.Drives = f.val
			case "spec":
				u.Spec = f.val
			}
		}
		m.UIs = append(m.UIs, u)
	}
	return nil
}

type field struct {
	key   string
	val   string
	steps []string // populated only when key == "steps"
}

// readFields parses the body between the opening "{" line and the closing "}".
// A "steps:" key consumes following indented step lines (those containing "->")
// until the next key or the closing brace.
func readFields(block []string) []field {
	var out []field
	for i := 1; i < len(block); i++ {
		line := strings.TrimSpace(block[i])
		if line == "" || line == "}" {
			continue
		}
		key, val, ok := splitKeyVal(line)
		if !ok {
			continue
		}
		if key == "steps" {
			f := field{key: "steps"}
			// inline steps on the same line are rare; capture if present
			if val != "" {
				f.steps = append(f.steps, val)
			}
			j := i + 1
			for j < len(block) {
				s := strings.TrimSpace(block[j])
				if s == "}" {
					break
				}
				if s == "" {
					j++
					continue
				}
				// a following typed key that is not itself a step ends the section
				if _, _, isKV := splitKeyVal(s); isKV && !strings.Contains(s, "->") {
					break
				}
				f.steps = append(f.steps, s)
				j++
			}
			i = j - 1 // outer loop's i++ resumes at j
			out = append(out, f)
			continue
		}
		out = append(out, field{key: key, val: val})
	}
	return out
}

func parseContract(s string) model.Contract {
	c := model.Contract{}
	if i := strings.Index(s, "->"); i >= 0 {
		c.Returns = strings.TrimSpace(s[i+2:])
		s = strings.TrimSpace(s[:i])
	}
	parts := strings.Fields(s)
	if len(parts) >= 1 {
		c.Verb = parts[0]
	}
	if len(parts) >= 2 {
		c.Path = strings.Join(parts[1:], " ")
	}
	return c
}

func parseBinding(s string) model.Binding {
	b := model.Binding{}
	if i := strings.IndexByte(s, '"'); i >= 0 {
		b.Kind = strings.TrimSpace(s[:i])
		rest := s[i+1:]
		if j := strings.IndexByte(rest, '"'); j >= 0 {
			b.Name = rest[:j]
		}
	} else {
		b.Kind = strings.TrimSpace(s)
	}
	return b
}

// ---- small lexical helpers ------------------------------------------------

func isHeading(line string) bool {
	return strings.HasPrefix(line, "#")
}

func splitHeading(line string) (level int, text string) {
	for level < len(line) && line[level] == '#' {
		level++
	}
	return level, strings.TrimSpace(line[level:])
}

func isTaskItem(s string) bool {
	return strings.HasPrefix(s, "- [ ]") || strings.HasPrefix(s, "- [x]") || strings.HasPrefix(s, "- [X]")
}

func splitTaskItem(s string) (done bool, text string) {
	done = strings.HasPrefix(s, "- [x]") || strings.HasPrefix(s, "- [X]")
	return done, strings.TrimSpace(s[len("- [ ]"):])
}

// splitTrailingAnnotation peels a trailing {k: v, k2: v2} off a line.
func splitTrailingAnnotation(s string) (string, []model.Annotation) {
	s = strings.TrimSpace(s)
	if !strings.HasSuffix(s, "}") {
		return s, nil
	}
	open := strings.LastIndexByte(s, '{')
	if open == -1 {
		return s, nil
	}
	inner := s[open+1 : len(s)-1]
	var anns []model.Annotation
	for _, part := range strings.Split(inner, ",") {
		kv := strings.SplitN(part, ":", 2)
		if len(kv) != 2 {
			continue
		}
		anns = append(anns, model.Annotation{
			Key:   strings.TrimSpace(kv[0]),
			Value: strings.TrimSpace(kv[1]),
		})
	}
	if len(anns) == 0 {
		return s, nil
	}
	return strings.TrimSpace(s[:open]), anns
}

func splitKeyVal(line string) (key, val string, ok bool) {
	i := strings.IndexByte(line, ':')
	if i == -1 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:i])
	if strings.ContainsAny(key, " \t") {
		return "", "", false // not a "key: value" line (e.g. a stray step)
	}
	return key, strings.TrimSpace(line[i+1:]), true
}

func braceName(line string) string {
	line = strings.TrimSpace(line)
	kw := firstWord(line)
	rest := strings.TrimSpace(line[len(kw):])
	rest = strings.TrimSuffix(strings.TrimSpace(rest), "{")
	return strings.TrimSpace(rest)
}

func firstWord(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i]
	}
	return s
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
