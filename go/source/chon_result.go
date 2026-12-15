//ff:type feature=parse type=util
//ff:what 촌수 탐색 결과를 담는 구조체
package source

// ChonResult holds the traversal result with chon distance.
type ChonResult struct {
	Name string
	Chon int
	Rel  string // "calls", "called-by", "calls-2depth", "called-by-2depth", "co-called", "caller-peer", "peer-calls"
}
