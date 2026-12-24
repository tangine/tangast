//ff:type feature=parse type=util
//ff:what 컴파일된 gitignore 형식 패턴 목록 (영값과 nil은 아무것도 맞추지 않음)

// Package ignore matches paths against gitignore-format pattern files
// (git help gitignore, PATTERN FORMAT).
//
// [Matcher.WalkDir] walks a folder without entering excluded directories, so
// nothing inside one can be re-included with "!", as gitignore specifies.
// [Matcher.MatchWithParents] gives the same answer for a single path, and
// [Matcher.Match] judges one path without looking at its parents.
package ignore

// Matcher is a compiled list of gitignore-format patterns. The zero value and
// a nil *Matcher match nothing.
type Matcher struct {
	rules []ignoreRule
}
