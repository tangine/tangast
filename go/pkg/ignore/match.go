//ff:func feature=parse type=util control=sequence
//ff:what 상대 경로 하나가 제외되는지 판별 (nil Matcher는 아무것도 제외하지 않음)
package ignore

// Match reports whether rel is excluded. rel is the slash-separated path
// relative to the folder the ignore file governs; isDir tells whether it names
// a directory. The last matching pattern wins.
//
// Match judges rel alone, not its parent directories; callers must not descend
// into excluded directories. Do not pass the governed folder itself ("."):
// patterns such as "*" would match it.
func (m *Matcher) Match(rel string, isDir bool) bool {
	if m == nil {
		return false
	}
	return matchIgnore(rel, isDir, m.rules)
}
