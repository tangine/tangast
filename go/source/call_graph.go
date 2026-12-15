//ff:type feature=parse type=util
//ff:what 양방향 호출 관계를 담는 그래프 구조체
package source

// callGraph holds bidirectional call relationships.
type callGraph struct {
	Children map[string][]string // func → callees
	Parents  map[string][]string // func → callers
}
