//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 어노테이션 블록 뒤에 새 라인을 삽입
package source

import "strings"

// insertAfterAnnotations inserts a new line after the last annotation annotation line.
func insertAfterAnnotations(lines []string, newLine, marker string) []string {
	insertIdx := 0
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, marker) {
			insertIdx = i + 1
		}
	}
	var result []string
	result = append(result, lines[:insertIdx]...)
	result = append(result, newLine)
	result = append(result, lines[insertIdx:]...)
	return result
}
