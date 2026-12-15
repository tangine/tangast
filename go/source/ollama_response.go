//ff:type feature=parse type=util
//ff:what ollama /api/generate 응답 구조체
package source

type ollamaResponse struct {
	Response string `json:"response"`
}
