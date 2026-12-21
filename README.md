# tangoast

Go source measurements extracted from [filefunc](https://github.com/park-jun-woo/filefunc), under the MIT license.

The root package uses the Go standard library. The optional `source` package uses Toulmin and YAML. Run `go test ./...` in `go/`.

- `ParseFile(path, src)` reads the path once if src is nil. An explicit byte slice is used as supplied. Keep it immutable while using the snapshot.
- `File` exposes source, syntax, positions, package, declarations, line count and maximum control nesting. An else-if chain stays at the same depth. Switch cases and plain blocks add no level. The metric traverses statement bodies of declared functions and methods, excluding nested function literals.
- `BuildImportMap` maps import aliases in a module to the last path segment. An empty module path includes all named imports.
- `CollectCallsFromFunc` and `CollectTypeRefs` add syntax-based candidates to a caller-owned map. They use supplied project names and import aliases. Name shadowing, method dispatch and selector types require separate type analysis.

Consumers choose which declarations to inspect, parse tool-specific annotations and apply thresholds.

## Go quick start

Use Go 1.27.5 in a fresh parent directory. The workspace selects the local engine.

```sh
git clone https://github.com/toulminhq/toulmin.git
git clone https://github.com/toulminhq/tangoast.git
go work init ./toulmin/go ./tangoast/go
cd tangoast/go
go test . -run '^TestParseFile$'
```

Run this example in the same module.

```go
package main

import (
    "fmt"
    "github.com/toulminhq/tangoast/go"
)

func main() {
    file, err := tangoast.ParseFile("demo.go", []byte("package demo\nfunc Run() {}"))
    if err != nil { panic(err) }
    fmt.Println(file.Package, file.Funcs) // demo [Run]
}
```

## TANGO source actions

Use `tangostd/source` in a TANGO document. The Go generator imports `github.com/toulminhq/tangoast/go/source`. The public Go entry points are `Funcs` and its 16 actions. Pass opaque results between actions unchanged.

| Actions | Contract |
| --- | --- |
| `ReadProject` | Supply `request.root` (defaults to the working directory) and `prefix`. The root must contain `go.mod`. Optional `marker` requires an additional file. Optional `ignore` selects a gitignore-style file. Missing ignore files are allowed. A single walk gathers Go snapshots and paths matching space-separated `extensions` in the order requested. Symlinks and `testdata` directories are skipped. |
| `ReadBook`, `MeasureFile` | Read a vocabulary and measure a snapshot. Pass the `parsed` field of a project row as `file`. Source bytes default to the snapshot. Optional `thresholds` are returned as `limits`. A supplied integer `gap` also produces `facts.iterationLimit`. Decisions remain in the caller. |
| `CallGraphOf`, `ResolveSymbol`, `FeatureSymbols`, `Trace`, `PrintTrace` | Trace calls per declaration, including methods. The graph omits tests and package initializers. Package names and syntax provide candidate edges. `PrintTrace` can send summaries to a reranker when given a prompt. |
| `SelectSources`, `RankSources`, `PrintSources` | Filter by tags or select features using the model. Rank summaries or function bodies at the supplied rate. |
| `EnsureModel`, `ReviewInputs`, `ScoreSummary`, `RecordScore`, `PrintScores` | Prepare a model and review summaries. Review hashes and body ranking use the same snapshot of the first non-init function with a body. `RecordScore` writes a signature only after explicit acceptance and checks that the source still matches. |

Model actions may send source text, metadata or prompts to the configured endpoint. The parsing and measurement actions work locally.

## Contributors

[Park Jun Woo](https://github.com/park-jun-woo) leads design and development. [OpenAI Codex](https://github.com/codex) contributed to the implementation and documentation.

## License

[MIT](LICENSE). See [NOTICE](NOTICE) for the ignore matcher attribution and dependency notices.
