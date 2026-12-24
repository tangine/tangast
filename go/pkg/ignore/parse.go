//ff:func feature=parse type=util control=sequence
//ff:what ignore 파일 내용을 선택에 따라 Matcher로 컴파일
package ignore

import (
	"slices"
	"strings"
)

// Parse compiles the text of an ignore file (gitignore PATTERN FORMAT).
// Invalid patterns, such as one with an unterminated "[", match nothing.
func Parse(text string, options ...Option) *Matcher {
	if slices.Contains(options, TrimBOM) {
		text = strings.TrimPrefix(text, "\uFEFF")
	}
	return &Matcher{rules: compileIgnorePatterns(patternLines(text), slices.Contains(options, FoldCase))}
}
