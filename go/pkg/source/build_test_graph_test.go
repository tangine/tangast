//ff:func feature=parse type=util control=sequence
//ff:what test: buildTestGraph
package source

func buildTestGraph() *callGraph {
	// Caller -> HelperA, HelperB
	// HelperA -> Leaf
	g := &callGraph{
		Children: map[string][]string{
			"testdata.Caller":  {"testdata.HelperA", "testdata.HelperB"},
			"testdata.HelperA": {"testdata.Leaf"},
		},
		Parents: map[string][]string{
			"testdata.HelperA": {"testdata.Caller"},
			"testdata.HelperB": {"testdata.Caller"},
			"testdata.Leaf":    {"testdata.HelperA"},
		},
	}
	return g
}
