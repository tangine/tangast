//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 중간 노드를 거쳐 도달하는 func 목록 수집 (2촌+, 3촌용)
package source

// expandThrough collects funcs reachable by going through intermediates.
func expandThrough(intermediates []string, lookup func(string) []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, mid := range intermediates {
		addUnique(lookup(mid), seen, &result)
	}
	return result
}
