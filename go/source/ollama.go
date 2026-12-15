//ff:type feature=parse type=util
//ff:what ollama Provider 구현체
package source

// OllamaProvider implements Provider using the ollama /api/generate endpoint.
type OllamaProvider struct {
	Endpoint string
	Model    string
}
