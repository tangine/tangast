//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestWalkDir (제외 디렉토리로 내려가지 않음, 루트 자신은 판정하지 않음, MatchWithParents와 같은 결과)
package ignore_test

import (
	"io/fs"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

func TestWalkDir(t *testing.T) {
	root := writeWalkTree(t)
	all := []string{".", "a.tmp", "drafts", "drafts/keep.md", "index.md", "notes", "notes/keep.md", "notes/other.md", "sub", "sub/notes", "sub/notes/in.md"}
	for _, c := range []struct {
		text string
		want []string
	}{
		{"", all},
		{"drafts/\n!drafts/keep.md\n*.tmp\n/notes/*\n!/notes/keep.md\n", []string{".", "index.md", "notes", "notes/keep.md", "sub", "sub/notes", "sub/notes/in.md"}},
		{"*", []string{"."}},
		{"*\n!*/", []string{".", "drafts", "notes", "sub", "sub/notes"}},
		{"/notes", []string{".", "a.tmp", "drafts", "drafts/keep.md", "index.md", "sub", "sub/notes", "sub/notes/in.md"}},
	} {
		m := ignore.Parse(c.text)
		var got []string
		err := m.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			rel, _ := filepath.Rel(root, path)
			got = append(got, filepath.ToSlash(rel))
			return err
		})
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%q: walked %q, %v; want %q", c.text, got, err, c.want)
		}
		judged := slices.DeleteFunc(slices.Clone(all), func(rel string) bool {
			isDir := filepath.Ext(rel) == ""
			return rel != "." && m.MatchWithParents(rel, isDir)
		})
		if !slices.Equal(judged, c.want) {
			t.Errorf("%q: MatchWithParents keeps %q, want %q", c.text, judged, c.want)
		}
	}
}
