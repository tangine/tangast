//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 그래프에서 관계 목록을 ChonResult로 수집하되 중복 제거
package source

// collectChon appends funcs from names to results if not already seen.
func collectChon(names []string, chon int, rel string, seen map[string]bool) []chonResult {
	var results []chonResult
	for _, name := range names {
		if seen[name] {
			continue
		}
		results = append(results, chonResult{name, chon, rel})
		seen[name] = true
	}
	return results
}
