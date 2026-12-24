//ff:func feature=parse type=util control=sequence
//ff:what test: TestFindSiblings
package source

import "testing"

func TestFindSiblings(t *testing.T) {
	g := buildTestGraph()
	siblings := findSiblings(g, "testdata.HelperA")
	if len(siblings) != 1 || siblings[0] != "testdata.HelperB" {
		t.Errorf("findSiblings = %v, want [testdata.HelperB]", siblings)
	}
}
