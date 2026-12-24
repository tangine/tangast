# tangast

[![version](https://img.shields.io/badge/version-v1.0.1-blue)](https://github.com/tangine/tangast/releases)

[filefunc](https://github.com/park-jun-woo/filefunc)에서 분리한 MIT 라이선스의 Go 소스 측정 도구입니다.

루트 패키지는 Go 표준 라이브러리를 사용합니다. 선택 패키지 `source`는 Tangine과 YAML을 사용합니다. `go/`에서 `go test ./...`을 실행합니다.

- `ParseFile(path, src)`는 src가 nil일 때 파일을 한 번 읽습니다. 바이트 슬라이스를 전달하면 그대로 쓰므로 스냅샷을 사용하는 중에는 수정하지 마세요.
- `File`은 소스, 구문, 위치, 패키지, 선언, 줄 수, 최대 제어문 중첩 깊이를 제공합니다. else-if 연쇄는 같은 깊이로 계산하고 switch의 case와 일반 블록은 깊이를 늘리지 않습니다. 선언된 함수와 메서드 본문을 순회하며 중첩된 함수 리터럴은 제외합니다.
- `BuildImportMap`은 모듈 안의 import 별칭을 경로의 마지막 요소와 연결합니다. 모듈 경로가 비어 있으면 이름이 있는 모든 import를 포함합니다.
- `CollectCallsFromFunc`와 `CollectTypeRefs`는 프로젝트 이름과 import 별칭을 바탕으로 구문에서 찾은 후보를 호출자의 맵에 추가합니다. 이름 가림, 메서드 디스패치, 선택자 타입은 별도의 타입 분석이 필요합니다.

검사할 선언 선택, 도구별 주석 해석, 임계값 적용은 호출자가 맡습니다.

## Go로 시작하기

새 상위 디렉터리에서 Go 1.27.5를 사용합니다. 워크스페이스는 로컬 엔진을 선택합니다.

```sh
git clone https://github.com/tangine/tangine.git
git clone https://github.com/tangine/tangast.git
go work init ./tangine/go ./tangast/go
cd tangast/go
go test . -run '^TestParseFile$'
```

같은 모듈에서 다음 예제를 실행합니다.

```go
package main

import (
    "fmt"
    "github.com/tangine/tangast/go/pkg/tangast"
)

func main() {
    file, err := tangast.ParseFile("demo.go", []byte("package demo\nfunc Run() {}"))
    if err != nil { panic(err) }
    fmt.Println(file.Package, file.Funcs) // demo [Run]
}
```

## TANGDOWN 소스 분석 동작

TANGDOWN 문서에서 `tangstd/source`를 사용하면 Go 생성기가 `github.com/tangine/tangast/go/pkg/source`를 가져옵니다. 공개 진입점은 `Funcs`와 등록된 동작 16개입니다. 내부 구조가 공개되지 않은 결과는 다음 동작에 그대로 전달합니다.

| 동작 | 입력과 처리 방식 |
| --- | --- |
| `ReadProject` | `request.root`(기본은 작업 디렉터리)와 `prefix`를 지정합니다. 루트에는 `go.mod`가 있어야 합니다. `marker`를 지정하면 해당 파일도 필요합니다. `ignore`에는 gitignore 형식 파일을 지정하며 파일이 없어도 됩니다. 한 번 순회해 Go 스냅샷과 공백으로 구분한 `extensions`에 해당하는 경로를 요청 순서대로 모읍니다. 심볼릭 링크와 `testdata` 디렉터리는 건너뜁니다. |
| `ReadBook`, `MeasureFile` | 어휘집을 읽고 스냅샷을 측정합니다. 프로젝트 행의 `parsed`를 `file`로 전달합니다. 기본 소스는 스냅샷의 바이트입니다. `thresholds`는 `limits`로 반환하며 정수 `gap`을 주면 `facts.iterationLimit`도 생성합니다. 판단은 호출자가 내립니다. |
| `CallGraphOf`, `ResolveSymbol`, `FeatureSymbols`, `Trace`, `PrintTrace` | 메서드 등 선언별 호출을 추적합니다. 테스트와 패키지 초기화 함수는 제외합니다. 패키지명과 구문으로 간선 후보를 찾고, `PrintTrace`에 프롬프트를 주면 요약을 재순위 모델로 보낼 수 있습니다. |
| `SelectSources`, `RankSources`, `PrintSources` | 태그로 필터링하거나 모델로 기능을 고릅니다. 지정한 비율로 요약이나 함수 본문의 순위를 매깁니다. |
| `EnsureModel`, `ReviewInputs`, `ScoreSummary`, `RecordScore`, `PrintScores` | 모델을 준비하고 요약을 검토합니다. 검토 해시와 본문 순위에는 본문이 있고 init이 아닌 첫 함수의 동일한 스냅샷을 씁니다. `RecordScore`는 명시적인 승인 후 소스가 여전히 일치하는지 확인하고 서명을 기록합니다. |

모델을 사용하는 동작은 설정된 엔드포인트에 소스, 메타데이터, 프롬프트를 보낼 수 있습니다. 파싱과 측정은 로컬에서 처리합니다.

## 기여자

[박준우](https://github.com/park-jun-woo)가 설계와 개발을 이끌고 [OpenAI Codex](https://github.com/codex)가 구현과 문서 작성에 참여했습니다.

## 라이선스

[MIT](LICENSE). 제외 경로 처리 도구의 출처와 의존성 고지는 [NOTICE](NOTICE)를 참조하세요.
