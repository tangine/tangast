//ff:func feature=parse type=util control=sequence
//ff:what 촌수 기반 그래프 탐색 — 최대 3촌까지
package source

// traverseChon traverses the call graph from a starting func up to maxChon distance.
func traverseChon(g *callGraph, start string, maxChon int) []chonResult {
	var results []chonResult
	seen := map[string]bool{start: true}

	results = append(results, collectChon(g.Children[start], 1, "calls", seen)...)
	results = append(results, collectChon(g.Parents[start], 1, "called-by", seen)...)

	if maxChon < 2 {
		return results
	}

	grandparents := expandThrough(g.Parents[start], func(p string) []string { return g.Parents[p] })
	grandchildren := expandThrough(g.Children[start], func(c string) []string { return g.Children[c] })
	results = append(results, collectChon(grandparents, 2, "called-by-2depth", seen)...)
	results = append(results, collectChon(grandchildren, 2, "calls-2depth", seen)...)
	results = append(results, collectChon(findSiblings(g, start), 2, "co-called", seen)...)

	if maxChon < 3 {
		return results
	}

	uncles := expandThrough(g.Parents[start], func(p string) []string { return findSiblings(g, p) })
	nephews := expandThrough(findSiblings(g, start), func(s string) []string { return g.Children[s] })
	results = append(results, collectChon(uncles, 3, "caller-peer", seen)...)
	results = append(results, collectChon(nephews, 3, "peer-calls", seen)...)

	return results
}
