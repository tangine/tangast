//ff:type feature=parse type=util
//ff:what ollama textProvider 구현체
package source

// ollamaProvider implements textProvider using the ollama /api/generate endpoint.
type ollamaProvider struct {
	Endpoint string
	Model    string
}
