//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 코드북 원문에서 각 섹션의 키와 누적 출현 횟수를 입력 순서대로 수집한다
package source

import (
	"strings"
)

// bookKeys retains each occurrence in the source, including the first.
// Two spaces start a value section and four introduce its entries.
func bookKeys(source string) []map[string]any {
	var out []map[string]any
	section := ""
	var counts map[string]int
	for line := range strings.SplitSeq(source, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if indent == 2 && strings.HasSuffix(trimmed, ":") {
			section = strings.TrimSuffix(trimmed, ":")
			counts = make(map[string]int)
			continue
		}
		if indent != 4 || section == "" {
			continue
		}
		key := extractYAMLKey(trimmed)
		ctx := map[string]any{}
		ctx["section"] = section
		ctx["key"] = key
		counts[key]++
		ctx["occurrence"] = counts[key]
		out = append(out, ctx)
	}
	return out
}
