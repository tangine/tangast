//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestOption (FoldCase와 TrimBOM은 준 것만 적용하고, 주지 않으면 대소문자를 가리고 BOM을 남긴다)
package ignore_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

func TestOption(t *testing.T) {
	fold := []ignore.Option{ignore.FoldCase}
	trim := []ignore.Option{ignore.TrimBOM}
	both := []ignore.Option{ignore.TrimBOM, ignore.FoldCase}
	path := filepath.Join(t.TempDir(), ".kmdignore")
	for _, c := range []struct {
		text    string
		options []ignore.Option
		rel     string
		isDir   bool
		want    bool
	}{
		{"*.GO", nil, "a.go", false, false},
		{"*.GO", fold, "a.go", false, true},
		{"/SRC/Foo", fold, "src/foo", true, true},
		{"/SRC/Foo", fold, "x/src/foo", true, false},
		{"*.txt\n!KEEP.txt", fold, "keep.TXT", false, false},
		{"Build/", fold, "a/BUILD", true, true},
		{"Build/", fold, "a/BUILD", false, false},
		{"É", fold, "é", false, true},
		// classes and ranges fold too, negated ones included
		{"[a-c]x", fold, "BX", false, true},
		{"[!a]", fold, "A", false, false},
		{"[!a]", nil, "A", false, true},
		{"[[:upper:]]", fold, "a", false, true},
		{"[[:upper:]]", nil, "a", false, false},
		{"[![:lower:]]", fold, "A", false, false},
		// every segment around ** folds
		{"A/**/B", fold, "a/x/Y/b", false, true},
		{"A/**", fold, "a", true, false},
		{"A/**", fold, "a/b", false, true},
		// BOM
		{"\uFEFF*.txt\r\n!keep.txt\r\n", trim, "a.txt", false, true},
		{"\uFEFF*.txt\r\n!keep.txt\r\n", trim, "keep.txt", false, false},
		{"\uFEFF*.txt\r\n!keep.txt\r\n", trim, "A.TXT", false, false},
		{"\uFEFF*.txt\r\n!keep.txt\r\n", both, "A.TXT", false, true},
		{"\uFEFF*.txt", nil, "a.txt", false, false},
		{"\uFEFF*.txt", fold, "a.txt", false, false},
		{"\uFEFF# note", trim, "# note", false, false},
		{"\uFEFF\uFEFFx", trim, "x", false, false},
		{"y\n\uFEFFx", trim, "x", false, false},
	} {
		if got := ignore.Parse(c.text, c.options...).Match(c.rel, c.isDir); got != c.want {
			t.Errorf("Parse(%q, %v).Match(%q, %v) = %v, want %v", c.text, c.options, c.rel, c.isDir, got, c.want)
		}
		if err := os.WriteFile(path, []byte(c.text), 0o644); err != nil {
			t.Fatal(err)
		}
		m, err := ignore.ReadFile(path, c.options...)
		if err != nil {
			t.Fatal(err)
		}
		if got := m.Match(c.rel, c.isDir); got != c.want {
			t.Errorf("ReadFile(%q, %v).Match(%q, %v) = %v, want %v", c.text, c.options, c.rel, c.isDir, got, c.want)
		}
	}
}
