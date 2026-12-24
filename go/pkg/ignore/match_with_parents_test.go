//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestMatchWithParents (자신이나 부모가 제외되면 제외, 부모는 디렉토리로 판정, nil은 제외하지 않음)
package ignore_test

import (
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

func TestMatchWithParents(t *testing.T) {
	for _, c := range []struct {
		text  string
		rel   string
		isDir bool
		want  bool
	}{
		{"dir/", "dir/keep.go", false, true},
		{"dir/\n!dir/keep.go", "dir/keep.go", false, true},
		{"dir/*\n!dir/keep.go", "dir/keep.go", false, false},
		{"dir/", "a/dir/b/c.go", false, true},
		{"dir/", "dir", false, false},
		{"dir/", "dir", true, true},
		{"/dir", "a/dir/b.go", false, false},
		{"*.md", "a/b.md", false, true},
		{"b.md/", "a/b.md", false, false},
		{"", "a/b", false, false},
	} {
		if got := ignore.Parse(c.text).MatchWithParents(c.rel, c.isDir); got != c.want {
			t.Errorf("Parse(%q).MatchWithParents(%q, %v) = %v, want %v", c.text, c.rel, c.isDir, got, c.want)
		}
	}
	var none *ignore.Matcher
	if none.MatchWithParents("a/b", false) {
		t.Error("nil Matcher must match nothing")
	}
}
