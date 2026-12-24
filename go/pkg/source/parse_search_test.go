//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseSearch
package source

import "testing"

func TestParseSearch(t *testing.T) {
	got := parseSearch("feature=validate type=rule")
	if got["feature"] != "validate" || got["type"] != "rule" {
		t.Errorf("parseSearch = %v", got)
	}
	empty := parseSearch("")
	if len(empty) != 0 {
		t.Errorf("parseSearch empty = %v", empty)
	}
}
