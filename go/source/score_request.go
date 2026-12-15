//ff:type feature=parse type=util
//ff:what vLLM /v1/score 요청 구조체
package source

type scoreRequest struct {
	Model string `json:"model"`
	Text1 string `json:"text_1"`
	Text2 string `json:"text_2"`
}
