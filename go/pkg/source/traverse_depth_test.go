//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestTraverseDepth
package source

import "testing"

func TestTraverseDepth(t *testing.T) {
	g := buildTestGraph()
	results := traverseDepth(g, "testdata.Caller", "calls", 3)

	names := make(map[string]bool)
	for _, r := range results {
		names[r.Name] = true
	}
	if !names["testdata.HelperA"] || !names["testdata.HelperB"] || !names["testdata.Leaf"] {
		t.Errorf("traverseDepth = %v, want HelperA, HelperB, Leaf", results)
	}
}
