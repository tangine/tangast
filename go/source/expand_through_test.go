//ff:func feature=parse type=util control=sequence
//ff:what test: TestExpandThrough
package source

import "testing"

func TestExpandThrough(t *testing.T) {
	g := buildTestGraph()
	// From Caller's children, expand their children
	result := expandThrough(g.Children["testdata.Caller"], func(c string) []string {
		return g.Children[c]
	})
	if len(result) != 1 || result[0] != "testdata.Leaf" {
		t.Errorf("expandThrough = %v, want [testdata.Leaf]", result)
	}
}
