//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestParseFeatures
package source

import "testing"

func TestParseFeatures(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{`["validate", "chain"]`, 2},
		{`some text ["validate"]`, 1},
		{`invalid`, 0},
		{`[]`, 0},
	}
	for _, tt := range tests {
		got := parseFeatures(tt.input)
		if len(got) != tt.want {
			t.Errorf("parseFeatures(%q) len = %d, want %d", tt.input, len(got), tt.want)
		}
	}
}
