//ff:type feature=parse type=util
//ff:what ollama /api/generate 요청 구조체
package source

type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}
