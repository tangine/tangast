//ff:func feature=parse type=util control=sequence
//ff:what ignore 파일 내용을 Matcher로 컴파일
package ignore

// Parse compiles the text of an ignore file (gitignore PATTERN FORMAT).
// Invalid patterns, such as one with an unterminated "[", match nothing.
func Parse(text string) *Matcher {
	return &Matcher{rules: compileIgnorePatterns(patternLines(text))}
}
