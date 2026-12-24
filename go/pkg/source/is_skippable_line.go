//ff:func feature=parse type=util control=sequence
//ff:what 어노테이션 파싱 시 건너뛸 수 있는 라인인지 판별
package source

import "strings"

// isSkippableLine returns true if the line should be skipped during annotation parsing
// (empty lines, regular comments, package declarations).
func isSkippableLine(line string) bool {
	return line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "package ")
}
