//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 상대 경로 자신이나 그 부모 폴더 중 하나가 제외되는지 판별 (훑지 않고 경로 하나만 볼 때 WalkDir과 같은 결과)
package ignore

// MatchWithParents reports whether rel or any of its parent directories is
// excluded: whether WalkDir would leave rel out. Use it to judge a path that
// was not reached by walking. rel and isDir are as in Match.
func (m *Matcher) MatchWithParents(rel string, isDir bool) bool {
	for i := range len(rel) {
		if rel[i] == '/' && m.Match(rel[:i], true) {
			return true
		}
	}
	return m.Match(rel, isDir)
}
