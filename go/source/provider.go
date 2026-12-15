//ff:type feature=parse type=util
//ff:what LLM API 제공자의 인터페이스 정의
package source

// Provider is the interface for LLM API providers.
type Provider interface {
	Generate(prompt string) (string, error)
}
