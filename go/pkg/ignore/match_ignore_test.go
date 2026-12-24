//ff:func feature=parse type=util control=sequence
//ff:what test: TestMatchFFIgnore
package ignore

import "testing"

func TestMatchFFIgnore(t *testing.T) {
	rules := compileIgnorePatterns([]string{"vendor/", "*.log"}, false)
	if !matchIgnore("vendor", true, rules) {
		t.Error("expected vendor/ to match vendor dir")
	}
	if !matchIgnore("a/b.log", false, rules) {
		t.Error("expected *.log to match a/b.log")
	}
	if matchIgnore("a/main.go", false, rules) {
		t.Error("expected main.go not to match any pattern")
	}
}
