# ArchScope integration

## The constraint

ArchScope is pure Go (`github.com/exey/archscope`) and its design is a great fit
for OpenArch's `describe` direction. But two facts block linking it as a library:

1. **Everything useful is under `internal/`.** The analyzer (`internal/result`,
   with `Run` / `RunWithProgress`), the universal parser (`internal/parser`), the
   tree/module scanner (`internal/scanner`), the dependency graph
   (`internal/graph`), and the `LanguageSpec` registry (`internal/langspec`) all
   live under `internal/`. Go forbids importing another module's `internal/`
   packages, so `import "github.com/exey/archscope/internal/result"` will not
   compile from this module.
2. **The CLI emits only HTML and SARIF.** `--format` is `html | sarif | both`.
   There is no JSON dump of `AnalysisResult`. SARIF carries security findings and
   their file locations — not the components, modules, declarations, or
   dependency graph that `describe` needs.

So "map `AnalysisResult` → model" is not reachable today via either import or
subprocess.

## What Phase 1 ships instead

A native extractor behind a stable boundary (`internal/extract.Extractor`) that
mirrors ArchScope's architecture — one self-registering `LanguageSpec` per
language (`extract.Register` from each `init()`, just like ArchScope's
`internal/lang/`). Go support uses the standard-library `go/ast`, so extraction
is accurate and dependency-free. `oarch describe ./repo` produces a real
`.oarch.md`.

## Routes to actually use ArchScope (any of these keeps the same boundary)

1. **Add a JSON exporter to ArchScope (recommended, smallest change).** A
   `--format json` that marshals `AnalysisResult` makes the data reachable by
   subprocess. Then add `extract.archscopeExtractor` implementing `Extractor`:
   it shells out to the `archscope` binary, reads the JSON, and maps it to
   `model.Model`. No change to the OpenArch core.

2. **Vendor the needed packages.** Copy ArchScope's `internal/parser`,
   `internal/scanner`, and `internal/graph` into this module (MIT license, keep
   the copyright header). Heavier, and tracks upstream by hand, but gives full
   in-process access to the model.

3. **SARIF complement (additive, available now).** Even without the model,
   ArchScope's SARIF is useful: run `archscope <dir> --format sarif`, then fold
   findings into the model as component `tags`/annotations (e.g.
   `{security: 3 findings}`) keyed by file location. This enriches a model the
   native extractor already produced; it does not replace it.

## The boundary

```go
// internal/extract
type Extractor interface {
    Describe(root string) (*model.Model, error)
}
```

`Native` implements it today. An `Archscope` implementation (route 1 or 2) drops
in beside it with no changes to `parser`, `writer`, `model`, or the CLI — the CLI
would just gain a `--engine native|archscope` flag.
