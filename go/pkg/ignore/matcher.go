//ff:type feature=parse type=util
//ff:what 컴파일된 gitignore 형식 패턴 목록 (영값과 nil은 아무것도 맞추지 않음)

// Package ignore matches paths against gitignore-format pattern files
// (git help gitignore, PATTERN FORMAT).
//
// [Matcher.Match] judges one path at a time and does not look at its parents.
// The gitignore rule that nothing inside an excluded directory can be
// re-included with "!" is the caller's to keep: do not descend into a
// directory that Match reports as excluded (return [io/fs.SkipDir] from
// the walk function).
package ignore

// Matcher is a compiled list of gitignore-format patterns. The zero value and
// a nil *Matcher match nothing.
type Matcher struct {
	rules []ignoreRule
}
