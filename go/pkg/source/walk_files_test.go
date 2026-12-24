//ff:func feature=parse type=util control=sequence
//ff:what test: TestWalkFiles (루트 자신은 판정하지 않음, 제외·testdata 디렉토리와 심볼릭 링크는 건너뜀, 읽기 오류는 중단)
package source

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

func TestWalkFiles(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"a.go", "b.md", "src/s.go", "x/src/deep.go", "gen/g.go", "gen/keep.go", "testdata/t.go", "x/testdata/t.go", "x/y.go", "x/z_gen.go"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{"link.go": "a.go", "linked": "x"} {
		if err := os.Symlink(filepath.Join(root, target), filepath.Join(root, link)); err != nil {
			t.Skip(err)
		}
	}
	in := func(names ...string) (paths []string) {
		for _, name := range names {
			paths = append(paths, filepath.Join(root, filepath.FromSlash(name)))
		}
		return paths
	}

	matcher := ignore.Parse("/src\ngen/\n!gen/keep.go\n*_gen.go")
	got, err := walkFiles(root, []string{".go", ".md"}, matcher)
	want := map[string][]string{".go": in("a.go", "x/src/deep.go", "x/y.go"), ".md": in("b.md")}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("walkFiles = %v, %v; want %v", got, err, want)
	}

	got, err = walkFiles(root, []string{".go"}, nil)
	want = map[string][]string{".go": in("a.go", "gen/g.go", "gen/keep.go", "src/s.go", "x/src/deep.go", "x/y.go", "x/z_gen.go")}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("nil matcher: walkFiles = %v, %v; want %v", got, err, want)
	}

	got, err = walkFiles(root, []string{".go"}, ignore.Parse("*\n!*/\n!a.go"))
	want = map[string][]string{".go": in("a.go")}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("* with re-includes: walkFiles = %v, %v; want %v", got, err, want)
	}

	if got, err := walkFiles(filepath.Join(root, "none"), []string{".go"}, nil); err == nil || got != nil {
		t.Errorf("missing root: walkFiles = %v, %v; want an error", got, err)
	}
	locked := filepath.Join(root, "x")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) })
	if _, readErr := os.ReadDir(locked); readErr != nil {
		if got, err := walkFiles(root, []string{".go"}, nil); err == nil || got != nil {
			t.Errorf("unreadable directory: walkFiles = %v, %v; want an error", got, err)
		}
	}
}
