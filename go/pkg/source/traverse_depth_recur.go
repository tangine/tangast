//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 단방향 깊이 탐색의 재귀 헬퍼
package source

func traverseDepthRecur(g *callGraph, current string, direction string, depth int, maxDepth int, seen map[string]bool, results *[]chonResult) {
	if depth >= maxDepth {
		return
	}

	if direction != "calls" && direction != "called-by" {
		return
	}

	var nexts []string
	if direction == "calls" {
		nexts = g.Children[current]
	} else {
		nexts = g.Parents[current]
	}

	for _, next := range nexts {
		if seen[next] {
			continue
		}
		seen[next] = true
		*results = append(*results, chonResult{next, depth + 1, direction})
		traverseDepthRecur(g, next, direction, depth+1, maxDepth, seen, results)
	}
}
