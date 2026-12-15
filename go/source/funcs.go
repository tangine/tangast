//ff:type feature=parse type=model
//ff:what 측정 업무의 입력과 출력 목록
package source

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

var Funcs = toulmin.Registry{
	"EnsureModel": {Fn: EnsureModel, Usage: `
in:
  endpoint: any
  model: any
`},
	"PrintScores": {Fn: PrintScores, Usage: `
in:
  stats: any
  label: any
out:
  failed: any
`},
	"RecordScore": {Fn: RecordScore, Usage: `
in:
  item: any
  stats: any
  score: any
  model: any
  accepted: any
  tag: any
`},
	"ScoreSummary": {Fn: ScoreSummary, Usage: `
in:
  item: any
  provider: any
  endpoint: any
  model: any
out:
  score: any
`},
	"ReviewInputs": {Fn: ReviewInputs, Usage: `
in:
  files: any
out:
  items: any
  stats: any
`},
	"PrintSources": {Fn: PrintSources, Usage: `
in:
  selection: any
`},
	"RankSources": {Fn: RankSources, Usage: `
in:
  selection: any
  body: any
  rate: any
`},
	"SelectSources": {Fn: SelectSources, Usage: `
in:
  files: any
  search: any
  prompt: any
  endpoint: any
  model: any
  book: any
out:
  selection: any
`},
	"PrintTrace": {Fn: PrintTrace, Usage: `
in:
  rows: any
  name: any
  index: any
  meta: any
  prompt: any
  endpoint: any
  model: any
  rate: any
  separator: any
  default-rate: any
`},
	"Trace": {Fn: Trace, Usage: `
in:
  graph: any
  name: any
  child-depth: any
  parent-depth: any
  distance: any
  package: any
out:
  rows: any
`},
	"FeatureSymbols": {Fn: FeatureSymbols, Usage: `
in:
  files: any
  feature: any
out:
  names: any
`},
	"ResolveSymbol": {Fn: ResolveSymbol, Usage: `
in:
  graph: any
  name: any
  package: any
out:
  name: any
`},
	"CallGraphOf": {Fn: CallGraphOf, Usage: `
in:
  files: any
  root: any
out:
  graph: any
  index: any
`},
	"ReadBook": {Fn: ReadBook, Usage: `
in:
  name: any
  request: any
out:
  book: any
  required: any
  occurrences: any
  values: any
  descriptions: any
`},
	"ReadProject": {Fn: ReadProject, Usage: `
in:
  request: any
  prefix: any
  marker: any
  ignore: any
  extensions: any
out:
  files: any
  groups: any
`},
	"MeasureFile": {Fn: MeasureFile, Usage: `
in:
  file: any
  source: any
  thresholds: any
  book: any
out:
  limits: any
  path: any
  facts: any
  functions: any
  blocks: any
  declarations: any
  annotation-values: any
  required-keys: any
`},
}
