//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseFile
package tangoast

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParseFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "example_test.go")
	src := []byte(`package foo
// Pair holds two values.
type Pair[A, B any] struct{}
func init() {}
func (p *Pair[A, B]) Run() { if true { for {} } }
`)
	f, err := ParseFile(path, src)
	if err != nil {
		t.Fatal(err)
	}
	if f.Package != "foo" || !f.IsTest || !f.HasInit || f.MaxDepth != 2 || f.Lines != 5 ||
		!slices.Equal(f.Methods, []string{"Pair.Run"}) || len(f.Syntax.Comments) != 1 ||
		f.Positions.Position(f.Syntax.Comments[0].Pos()).Line != 2 {
		t.Fatalf("unexpected measurements %#v", f)
	}
	if _, err = ParseFile(path, nil); !os.IsNotExist(err) {
		t.Fatalf("missing path: %v", err)
	}
	if err = os.WriteFile(path, src, 0600); err != nil {
		t.Fatal(err)
	}
	fromDisk, err := ParseFile(path, nil)
	if err != nil || !slices.Equal(fromDisk.Source, src) {
		t.Fatalf("read file: %v", err)
	}
	if _, err = ParseFile(path, []byte{}); err == nil {
		t.Fatal("empty source must not fall back to disk")
	}
}
