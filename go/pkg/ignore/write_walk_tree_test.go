//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test helper: 훑기 시험용 폴더를 만들고 루트 경로를 반환
package ignore_test

import (
	"os"
	"path/filepath"
	"testing"
)

func writeWalkTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"a.tmp", "drafts/keep.md", "index.md", "notes/keep.md", "notes/other.md", "sub/notes/in.md"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
