# oarch — OpenArch language core (Phase 0)

Pure-Go, zero-dependency implementation of the OpenArch language core: parse a
`.oarch.md` file into a typed model and render the model back to canonical
source. This is Phase 0 of the roadmap in `OpenArch-spec-v2.oarch.md` — the
describe/analyze/diff phases build on top of this.

## Layout

```
cmd/oarch/            CLI: check | fmt
internal/model/       core graph types (Component, Flow, Deploy, UI, DataDecl, Milestone, Edge)
internal/parser/      line-oriented Markdown-superset parser -> model
internal/writer/      model -> canonical .oarch.md (round-trip safe)
testdata/             sample.oarch.md fixture
```

No external modules — only the Go standard library (`go 1.22`).

## Use

```bash
go run ./cmd/oarch check testdata/sample.oarch.md   # parse + model summary + derived edges
go run ./cmd/oarch fmt   testdata/sample.oarch.md   # canonical re-render to stdout
go test ./...                                       # round-trip + fixture tests
```

## What Phase 0 covers

- `# Heading` → system scope; `## Milestone…` + task list → milestones with `{annotations}`.
- Fenced ```openarch blocks containing `data` / `event` / `error`, and brace
  declarations `component` / `flow` / `deploy` / `ui`.
- Edges (`calls`, `drives`, `needs`) are **derived** via `model.DeriveEdges`, not
  authored, and are excluded from round-trip equality.

## Round-trip guarantee

The acceptance test is `parse(write(m)) == m` (positions cleared). Two further
tests confirm the hand-authored fixture lowers to the same model as the
canonical writer output, and that `write → parse → write` is byte-stable.

## Design note

The parser is line-oriented rather than a CommonMark (goldmark) parse. The
formal layer lives in fenced blocks and a few native constructs, so a line
scanner gives exact source spans and deterministic round-tripping — the
property the managed-regions design depends on. goldmark can be introduced
later if richer prose handling is wanted; it is not needed for the core.

## Next (Phase 1)

Wrap ArchScope behind `internal/extract/` so `oarch describe ./repo` emits a real
`.oarch.md` from any codebase.
