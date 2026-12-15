//ff:type feature=parse type=util
//ff:what vLLM /v1/score 응답 구조체
package source

type scoreResponse struct {
	Data []scoreData `json:"data"`
}
