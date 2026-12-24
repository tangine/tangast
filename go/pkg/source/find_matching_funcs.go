//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 그래프에서 함수명이 일치하는 모든 qualified name을 수집
package source

import (
	"sort"
)

func findMatchingFuncs(g *callGraph, target string) []string {
	seen := make(map[string]bool)
	for key := range g.Children {
		if nameFromQualified(key) == target {
			seen[key] = true
		}
	}
	for key := range g.Parents {
		if nameFromQualified(key) == target {
			seen[key] = true
		}
	}
	var matches []string
	for k := range seen {
		matches = append(matches, k)
	}
	sort.Strings(matches)
	return matches
}
