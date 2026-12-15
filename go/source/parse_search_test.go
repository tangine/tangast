//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseSearch
package source

import "testing"

func TestParseSearch(t *testing.T) {
	got := ParseSearch("feature=validate type=rule")
	if got["feature"] != "validate" || got["type"] != "rule" {
		t.Errorf("ParseSearch = %v", got)
	}
	empty := ParseSearch("")
	if len(empty) != 0 {
		t.Errorf("ParseSearch empty = %v", empty)
	}
}
