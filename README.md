# oarch — OpenArch language core (Phase 0–3)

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
internal/simulate/    static checks (Phase 2): starvation, cycle, unhandled-error, dangling, orphan
internal/analyze/     dependency graph + blast radius (Phase 3); the plan rewriter
testdata/             sample.oarch.md + broken.oarch.md + plan.oarch.md + sampleapp/ (Go fixture)
docs/                 archscope-integration.md
```

No external modules — only the Go standard library (`go 1.22`).

## Use

```bash
go run ./cmd/oarch describe ./your-repo -o arch.oarch.md  # extract a model from a Go tree
go run ./cmd/oarch describe .                             # describe THIS repo (dogfood) to stdout
go run ./cmd/oarch check testdata/sample.oarch.md         # summary + static checks (exit 0 = clean)
go run ./cmd/oarch check testdata/broken.oarch.md         # fires every rule; exits 1
go run ./cmd/oarch analyze testdata/plan.oarch.md         # fan-in/out, dependents, depth, risk table
go run ./cmd/oarch plan  testdata/plan.oarch.md           # fill {blast: auto}; -w writes in place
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

## Phase 2 — check / simulate (done)

`internal/simulate` runs the spec §6 static checks and `oarch check` exits
non-zero on any error-severity finding (CI-friendly):

- **starvation** — a flow step consumes data nothing upstream produces.
- **unproduced-output** — a flow declares `produces:` X, but no step produces X.
- **unhandled-error** — a step may fail with an error the flow does not declare.
- **phantom-error** *(warning)* — a flow declares an error no step raises.
- **cycle** — the component call graph has a circular dependency (Tarjan SCC).
- **dangling-ref** — a `calls:`/`drives:` target matches no component/flow.
- **orphan** *(warning)* — a component is fully disconnected and exposes nothing.

Diagnostics print as `scope:line: severity[rule]: message`. Note: `orphan` is
intentionally stricter than the spec's literal wording so genuine entry points
(outgoing calls, no incoming) are not flagged.

## Phase 3 — analyze / plan (done)

`internal/analyze` builds the component dependency graph and computes blast
radius by reverse BFS (a node's transitive dependents), with depth and a
depth-decayed risk score (a dependent at distance d contributes 0.5^(d-1)).

- `oarch analyze <file>` prints a per-component table: fan-in, fan-out,
  dependents, depth, risk band.
- `oarch plan <file>` fills tool-owned annotations on milestone task items in
  place: `{blast: auto}` becomes `{blast: 3 dependents, depth: 1}`. It rewrites
  only the matched annotation — all prose, headings, fenced blocks, and authored
  annotations stay byte-identical — and is idempotent (re-running changes
  nothing). `-w` writes back; `-o` writes elsewhere; default previews to stdout.

Tool-owned keys: `blast`, `depth`, `dependents` (always recomputed) and `risk`
(only when its value is `auto`, so an authored `{risk: high}` is never clobbered).
The target of each annotation is resolved from the task item's first code span or
link (`AuthService.rotate` -> `AuthService`).

This is the first piece of the spec's "managed regions" machinery (§7): `plan`
edits an existing human-authored file rather than regenerating it.

## Next (Phase 4)

`internal/diff`: compare an authored (as-intended) model against a `describe`d
(as-built) one and emit drift as SARIF for PR/CI surfacing.
