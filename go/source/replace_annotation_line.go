//ff:func feature=parse type=util control=sequence
//ff:what 기존 annotation 라인을 새 값으로 교체하거나 제거하여 결과 라인 반환
package source

import "strings"

// replaceAnnotationLine processes a single line, replacing or removing matching annotation annotations.
// Returns the replacement line (empty string means remove), and whether a match was found.
func replaceAnnotationLine(trimmed string, prefix string, key string, newLine string, value string) (replacement string, matched bool) {
	if !strings.HasPrefix(trimmed, prefix) && trimmed != strings.TrimSpace(prefix) {
		return trimmed, false
	}
	if value == "" {
		return "", true
	}
	return newLine, true
}
