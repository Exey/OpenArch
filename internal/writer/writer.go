// Package writer renders a model.Model back to canonical .oarch.md source.
//
// "Canonical" means a fixed section order and a fixed field order per block, so
// that parse(write(m)) == m holds. Headings around fenced blocks are cosmetic:
// the parser keys off the declaration keyword inside the fence, not the heading
// text, so they round-trip safely.
package writer

import (
	"strings"

	"github.com/openarch/oarch/internal/model"
)

// Write renders the model to OpenArch source bytes.
func Write(m *model.Model) []byte {
	var b strings.Builder

	if m.System.Name != "" {
		b.WriteString("# " + m.System.Name + "\n\n")
	}

	if len(m.Data) > 0 {
		b.WriteString("## Types\n\n")
		b.WriteString("```openarch\n")
		for _, d := range m.Data {
			writeDataDecl(&b, d)
		}
		b.WriteString("```\n\n")
	}

	for _, c := range m.Components {
		b.WriteString("## " + c.Name + "\n\n")
		b.WriteString("```openarch\n")
		writeComponent(&b, c)
		b.WriteString("```\n\n")
	}

	for _, f := range m.Flows {
		b.WriteString("## Flow: " + f.Name + "\n\n")
		b.WriteString("```openarch\n")
		writeFlow(&b, f)
		b.WriteString("```\n\n")
	}

	for _, d := range m.Deploys {
		b.WriteString("## Deploy: " + d.Name + "\n\n")
		b.WriteString("```openarch\n")
		writeDeploy(&b, d)
		b.WriteString("```\n\n")
	}

	for _, u := range m.UIs {
		b.WriteString("## UI: " + u.Name + "\n\n")
		b.WriteString("```openarch\n")
		writeUI(&b, u)
		b.WriteString("```\n\n")
	}

	for _, ms := range m.Milestones {
		b.WriteString("## " + ms.Name + annSuffix(ms.Annotations) + "\n")
		for _, it := range ms.Items {
			box := "[ ]"
			if it.Done {
				box = "[x]"
			}
			b.WriteString("- " + box + " " + it.Text + annSuffix(it.Annotations) + "\n")
		}
		b.WriteString("\n")
	}

	return []byte(b.String())
}

func writeDataDecl(b *strings.Builder, d model.DataDecl) {
	b.WriteString(string(d.Kind) + " " + d.Name)
	if d.Kind != model.KindError {
		b.WriteString(" { " + strings.Join(d.Fields, ", ") + " }")
	}
	b.WriteString("\n")
}

func writeComponent(b *strings.Builder, c model.Component) {
	b.WriteString("component " + c.Name + " {\n")
	if len(c.Owns) > 0 {
		b.WriteString("  owns: " + strings.Join(c.Owns, ", ") + "\n")
	}
	for _, e := range c.Exposes {
		b.WriteString("  exposes: " + contractStr(e) + "\n")
	}
	for _, call := range c.Calls {
		b.WriteString("  calls: " + call.Raw + "\n")
	}
	if len(c.Emits) > 0 {
		b.WriteString("  emits: " + strings.Join(c.Emits, ", ") + "\n")
	}
	if len(c.Consumes) > 0 {
		b.WriteString("  consumes: " + strings.Join(c.Consumes, ", ") + "\n")
	}
	for _, s := range c.Stores {
		b.WriteString("  stores: " + bindingStr(s) + "\n")
	}
	if len(c.Tags) > 0 {
		b.WriteString("  tags: " + strings.Join(c.Tags, ", ") + "\n")
	}
	b.WriteString("}\n")
}

func writeFlow(b *strings.Builder, f model.Flow) {
	b.WriteString("flow " + f.Name + " {\n")
	if len(f.Consumes) > 0 {
		b.WriteString("  consumes: " + strings.Join(f.Consumes, ", ") + "\n")
	}
	if len(f.Produces) > 0 {
		b.WriteString("  produces: " + strings.Join(f.Produces, ", ") + "\n")
	}
	if len(f.Errors) > 0 {
		b.WriteString("  errors: " + strings.Join(f.Errors, ", ") + "\n")
	}
	if len(f.Steps) > 0 {
		b.WriteString("  steps:\n")
		for _, s := range f.Steps {
			b.WriteString("    " + s + "\n")
		}
	}
	b.WriteString("}\n")
}

func writeDeploy(b *strings.Builder, d model.Deploy) {
	b.WriteString("deploy " + d.Name + " {\n")
	if d.Runtime != "" {
		b.WriteString("  runtime: " + d.Runtime + "\n")
	}
	if d.Scales != "" {
		b.WriteString("  scales: " + d.Scales + "\n")
	}
	if len(d.Needs) > 0 {
		b.WriteString("  needs: " + strings.Join(d.Needs, ", ") + "\n")
	}
	if len(d.Env) > 0 {
		b.WriteString("  env: " + strings.Join(d.Env, ", ") + "\n")
	}
	if d.SLA != "" {
		b.WriteString("  sla: " + d.SLA + "\n")
	}
	b.WriteString("}\n")
}

func writeUI(b *strings.Builder, u model.UI) {
	b.WriteString("ui " + u.Name + " {\n")
	if len(u.Renders) > 0 {
		b.WriteString("  renders: " + strings.Join(u.Renders, ", ") + "\n")
	}
	if u.Drives != "" {
		b.WriteString("  drives: " + u.Drives + "\n")
	}
	if u.Spec != "" {
		b.WriteString("  spec: " + u.Spec + "\n")
	}
	b.WriteString("}\n")
}

func contractStr(c model.Contract) string {
	s := strings.TrimSpace(c.Verb + " " + c.Path)
	if c.Returns != "" {
		s += " -> " + c.Returns
	}
	return s
}

func bindingStr(b model.Binding) string {
	if b.Name == "" {
		return b.Kind
	}
	return b.Kind + ` "` + b.Name + `"`
}

func annSuffix(anns []model.Annotation) string {
	if len(anns) == 0 {
		return ""
	}
	var parts []string
	for _, a := range anns {
		parts = append(parts, a.Key+": "+a.Value)
	}
	return "  {" + strings.Join(parts, ", ") + "}"
}
