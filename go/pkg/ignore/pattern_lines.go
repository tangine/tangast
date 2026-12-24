//ff:func feature=parse type=util control=iteration dimension=1
//ff:what ignore 파일 내용에서 빈 줄·주석을 뺀 패턴 줄 목록을 반환
//ff:why gitignore 명세대로 앞 공백은 남기고 끝 공백만 지운다(\ 로 이스케이프한 공백은 남김)
package ignore

import "strings"

// patternLines returns the pattern lines of an ignore file's text in order.
// Blank lines and lines starting with '#' are skipped; unescaped trailing
// spaces are removed.
func patternLines(text string) []string {
	var patterns []string
	for _, line := range strings.Split(text, "\n") {
		line = trimIgnoreTrailingSpaces(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}
	return patterns
}
