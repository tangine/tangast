//ff:func feature=parse type=util control=sequence
//ff:what test: TestWalkDir (filepath.WalkDir에서 제외 디렉토리로 내려가지 않는 쓰임)
package ignore_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

func TestWalkDir(t *testing.T) {
	root := t.TempDir()
	fsys := map[string]string{
		".mdcignore":      "drafts/\n!drafts/keep.md\n*.tmp\n/notes/*\n!/notes/keep.md\n",
		"index.md":        "",
		"a.tmp":           "",
		"drafts/keep.md":  "",
		"notes/keep.md":   "",
		"notes/other.md":  "",
		"sub/notes/in.md": "",
	}
	for name, text := range fsys {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	m, err := ignore.ReadFile(filepath.Join(root, ".mdcignore"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == root {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if m.Match(rel, d.IsDir()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			got = append(got, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{".mdcignore", "index.md", "notes/keep.md", "sub/notes/in.md"}
	if !slices.Equal(got, want) {
		t.Errorf("walked %q, want %q", got, want)
	}
}
