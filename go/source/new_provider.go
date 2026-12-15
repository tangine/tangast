//ff:func feature=parse type=util control=selection
//ff:what provider 문자열로 적절한 textProvider 구현체를 생성
package source

import "fmt"

// newProvider creates a textProvider implementation based on the provider name.
func newProvider(provider, endpoint, model string) (textProvider, error) {
	switch provider {
	case "ollama":
		return &ollamaProvider{Endpoint: endpoint, Model: model}, nil
	}
	return nil, fmt.Errorf("unsupported provider: %s", provider)
}
