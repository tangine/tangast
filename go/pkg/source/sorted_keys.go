//ff:func feature=parse type=util control=iteration dimension=1
//ff:what bool 맵의 키를 정렬된 문자열 슬라이스로 반환
package source

import "sort"

// sortedKeys returns the keys of a map[string]bool as a sorted slice.
func sortedKeys(m map[string]bool) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
