//ff:func feature=parse type=util control=sequence
//ff:what test: TestMatcherEmpty (nil과 영값 Matcher는 아무것도 맞추지 않음)
package ignore_test

import (
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

func TestMatcherEmpty(t *testing.T) {
	var none *ignore.Matcher
	if none.Match("a", false) {
		t.Error("nil Matcher must match nothing")
	}
	var zero ignore.Matcher
	if zero.Match("a", true) {
		t.Error("zero Matcher must match nothing")
	}
}
