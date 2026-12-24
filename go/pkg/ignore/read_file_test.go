//ff:func feature=parse type=util control=sequence
//ff:what test: TestReadFile (없는 파일은 오류 없이 빈 Matcher, 있는 파일은 컴파일, 읽기 실패는 오류)
package ignore_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

func TestReadFile(t *testing.T) {
	dir := t.TempDir()
	m, err := ignore.ReadFile(filepath.Join(dir, "nope"))
	if err != nil || m == nil || m.Match("a", false) {
		t.Errorf("missing file: got %v, %v; want a Matcher that matches nothing", m, err)
	}

	path := filepath.Join(dir, ".mdcignore")
	if err := os.WriteFile(path, []byte("# comment\n\nvendor/\n*.tmp\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err = ignore.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Match("vendor", true) || !m.Match("a/b.tmp", false) || m.Match("a/b.md", false) {
		t.Error("patterns from the file were not applied")
	}

	if _, err := ignore.ReadFile(dir); err == nil {
		t.Error("reading a directory: want an error")
	}
}
