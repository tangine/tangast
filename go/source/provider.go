//ff:type feature=parse type=util
//ff:what LLM API 제공자의 인터페이스 정의
package source

// textProvider is the interface for LLM API providers.
type textProvider interface {
	Generate(prompt string) (string, error)
}
