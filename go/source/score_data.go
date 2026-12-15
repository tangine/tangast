//ff:type feature=parse type=util
//ff:what vLLM /v1/score 응답의 개별 점수 데이터
package source

type scoreData struct {
	Index int     `json:"index"`
	Score float64 `json:"score"`
}
