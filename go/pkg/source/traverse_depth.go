//ff:func feature=parse type=util control=sequence
//ff:what 단방향 깊이 탐색 (child-depth 또는 parent-depth)
package source

// traverseDepth traverses the call graph in one direction up to maxDepth.
// direction is "calls" or "called-by".
func traverseDepth(g *callGraph, start string, direction string, maxDepth int) []chonResult {
	var results []chonResult
	seen := map[string]bool{start: true}
	traverseDepthRecur(g, start, direction, 0, maxDepth, seen, &results)
	return results
}
