//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestMatch (README 문법 표의 각 행을 공개 API로 확인)
package ignore_test

import (
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

func TestMatch(t *testing.T) {
	cases := []struct {
		text  string
		rel   string
		isDir bool
		want  bool
	}{
		// blank lines and comments
		{"\n   \n# note\n", "# note", false, false},
		{"# note\r\n\r\nx\r\n", "x", false, true},
		// \# and \!
		{`\#x`, "#x", false, true},
		{`\!x`, "!x", false, true},
		// trailing spaces
		{"foo  ", "foo", false, true},
		{`foo\ `, "foo ", false, true},
		{`foo\ `, "foo", false, false},
		// negation, last match wins
		{"*.go\n!keep.go", "keep.go", false, false},
		{"*.go\n!keep.go", "a.go", false, true},
		{"!keep.go\n*.go", "keep.go", false, true},
		// no slash: any depth
		{"name", "name", false, true},
		{"name", "a/b/name", true, true},
		// leading or middle slash: anchored
		{"/name", "name", false, true},
		{"/name", "a/name", false, false},
		{"a/b", "a/b", false, true},
		{"a/b", "x/a/b", false, false},
		// trailing slash: directories only
		{"name/", "name", true, true},
		{"name/", "a/name", true, true},
		{"name/", "name", false, false},
		// globs stay within one component
		{"*.go", "a/b.go", false, true},
		{"/a*c", "abbc", false, true},
		{"/a*c", "a/c", false, false},
		{"a?c", "abc", false, true},
		{"/a?c", "a/c", false, false},
		{"[abc]", "b", false, true},
		{"[abc]", "d", false, false},
		{"[!a]", "b", false, true},
		{"[!a]", "a", false, false},
		{"[a-z]", "q", false, true},
		{"[a-z]", "Q", false, false},
		{"v[[:digit:]]", "v1", false, true},
		{"v[[:digit:]]", "vx", false, false},
		// double star
		{"**/x", "x", false, true},
		{"**/x", "a/b/x", false, true},
		{"a/**", "a/b/c", false, true},
		{"a/**", "a", true, false},
		{"a/**/b", "a/b", false, true},
		{"a/**/b", "a/x/y/b", false, true},
		{"a/**/b", "x/a/b", false, false},
		// invalid patterns match nothing, the rest still apply
		{"[abc\n*.log", "a", false, false},
		{"[abc\n*.log", "a.log", false, true},
		// a path is judged alone, not by its parents
		{"dir/", "dir/keep.go", false, false},
	}
	for _, c := range cases {
		if got := ignore.Parse(c.text).Match(c.rel, c.isDir); got != c.want {
			t.Errorf("Parse(%q).Match(%q, %v) = %v, want %v", c.text, c.rel, c.isDir, got, c.want)
		}
	}
}
