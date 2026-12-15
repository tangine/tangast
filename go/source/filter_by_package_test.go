//ff:func feature=parse type=util control=sequence
//ff:what test: TestFilterByPackage
package source

import "testing"

func TestFilterByPackage(t *testing.T) {
	results := []chonResult{
		{"validate.RuleF1", 1, "child"},
		{"chain.Build", 2, "grandchild"},
	}
	got := filterByPackage(results, "validate")
	if len(got) != 1 || got[0].Name != "validate.RuleF1" {
		t.Errorf("filterByPackage = %v", got)
	}
}
