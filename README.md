# tangoast

Go source measurements extracted from [filefunc](https://github.com/park-jun-woo/filefunc), under the MIT license.

The root package uses the Go standard library. The optional `source` package uses Toulmin and YAML. Run `go test ./...` in `go/`.

- `ParseFile(path, src)` reads the path once if src is nil. An explicit byte slice is used as supplied. Keep it immutable while using the snapshot.
- `File` exposes source, syntax, positions, package, declarations, line count and maximum control nesting. An else-if chain stays at the same depth. Switch cases and plain blocks add no level. The metric traverses statement bodies of declared functions and methods, excluding nested function literals.
- `BuildImportMap` maps import aliases in a module to the last path segment. An empty module path includes all named imports.
- `CollectCallsFromFunc` and `CollectTypeRefs` add syntax-based candidates to a caller-owned map. They use supplied project names and import aliases. Name shadowing, method dispatch and selector types require separate type analysis.

Consumers choose which declarations to inspect, parse tool-specific annotations and apply thresholds.

## TANGO source actions

Use `tangostd/source` in a TANGO document. The Go generator imports `github.com/toulminhq/tangoast/go/source`.
`ReadProject` collects immutable Go source snapshots for the supplied annotation prefix and ignore file.
`ReadBook` reads an annotation vocabulary. `MeasureFile` exposes file, declaration, annotation and control-flow observations.
`CallGraphOf`, `ResolveSymbol`, `FeatureSymbols` and `Trace` support call traversal.
`SelectSources`, `RankSources` and `ScoreSummary` can send source or annotations to the selected model endpoint.
`RecordScore` writes a signature only for an explicitly accepted result. The calling TANGO document defines acceptance and diagnostic thresholds.
