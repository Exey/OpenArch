# oarch — OpenArch language core (Phase 0–1)

Pure-Go, zero-dependency implementation of the OpenArch language core: parse a
`.oarch.md` file into a typed model and render the model back to canonical
source. This is Phase 0 of the roadmap in `OpenArch-spec-v2.oarch.md` — the
describe/analyze/diff phases build on top of this.

## Layout

```
cmd/oarch/            CLI: describe | check | fmt
internal/model/       core graph types (Component, Flow, Deploy, UI, DataDecl, Milestone, Edge)
internal/parser/      line-oriented Markdown-superset parser -> model
internal/writer/      model -> canonical .oarch.md (round-trip safe)
internal/extract/     source tree -> model (Phase 1); self-registering LanguageSpec per language
testdata/             sample.oarch.md + sampleapp/ (Go fixture for describe)
docs/                 archscope-integration.md
```

No external modules — only the Go standard library (`go 1.22`).

## Use

```bash
go run ./cmd/oarch describe ./your-repo -o arch.oarch.md  # extract a model from a Go tree
go run ./cmd/oarch describe .                             # describe THIS repo (dogfood) to stdout
go run ./cmd/oarch check testdata/sample.oarch.md         # parse + model summary + derived edges
go run ./cmd/oarch fmt   testdata/sample.oarch.md         # canonical re-render to stdout
go test ./...                                             # round-trip + fixture + extractor tests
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

## Phase 1 — describe (done)

`internal/extract` turns a source tree into a model. Go is parsed with the
stdlib `go/ast`; components are packages, `owns` are exported types, and `calls`
edges come from internal imports. Adding a language is one self-registering file
(`extract.Register` in an `init()`), mirroring ArchScope's `internal/lang/`.

ArchScope cannot be linked directly — its analyzer lives under `internal/` (Go
forbids cross-module `internal/` imports) and its CLI emits only HTML/SARIF, no
JSON model. The `Extractor` interface is the seam where ArchScope plugs in later;
see `docs/archscope-integration.md`.

## Next (Phase 2)

Port the Tect-style flow simulator into `internal/simulate`: starvation, cycles,
and unhandled-error checks over `flow` blocks, surfaced by `oarch check`.
