//ff:func feature=parse type=util control=sequence
//ff:what test: TestPatternLines (주석·빈 줄 제외, 끝 \r 제거)
package ignore

import (
	"slices"
	"testing"
)

func TestPatternLines(t *testing.T) {
	if got := patternLines(""); got != nil {
		t.Errorf("empty text: want nil, got %v", got)
	}
	want := []string{"vendor/", "*.tmp"}
	if got := patternLines("# comment\n\nvendor/\n*.tmp\n"); !slices.Equal(got, want) {
		t.Errorf("patterns = %q, want %q", got, want)
	}
	if got := patternLines("# comment\r\n\r\nvendor/\r\n*.tmp\r\n"); !slices.Equal(got, want) {
		t.Errorf("CRLF patterns = %q, want %q", got, want)
	}
}
