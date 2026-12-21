# 호출 관계 조사

request의 root는 go.mod가 있는 경로다. 대상 함수에서 호출하는 함수만 두 단계까지 탐색한다.

## tangdown:주제
- 이 문서는 `astdemo` 의 `Chain` 이다

## tangdown:참조
- `source` 는 `tangstd/source` 에서 참조한다

## tangdown:업무
- `ShowCalls` 를 한다면
  1. `request` 는 필수다
  2. `name` 는 필수다
  3. {request: 맥락["request"], prefix: "//ff:", ignore: "", extensions: "", marker: ""} 로 `source`.`ReadProject` 해서 {files: 맥락["files"]} 에 쓴다
  4. {files: 맥락["files"], root: 맥락["request"]["root"]} 로 `source`.`CallGraphOf` 해서 {graph: 맥락["graph"], index: 맥락["index"]} 에 쓴다
  5. {name: 맥락["name"], graph: 맥락["graph"], package: ""} 로 `source`.`ResolveSymbol` 해서 {name: 맥락["target"]} 에 쓴다
  6. {graph: 맥락["graph"], name: 맥락["target"], distance: 2, child-depth: 2, parent-depth: 0, package: ""} 로 `source`.`Trace` 해서 {rows: 맥락["rows"]} 에 쓴다
  7. {rows: 맥락["rows"], name: 맥락["target"], index: 맥락["index"], meta: "", separator: false} 로 `source`.`PrintTrace` 한다
