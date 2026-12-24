//ff:func feature=parse type=util control=sequence
//ff:what test: TestIsFFIgnored (루트 자신은 제외하지 않고, 하위 경로는 루트 기준으로 판정)
package source

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

func TestIsFFIgnored(t *testing.T) {
	rules := ignore.Parse("*")
	root := filepath.Join("some", "root")
	if isIgnored(root, root, true, rules) {
		t.Error("root itself must never be ignored")
	}
	if !isIgnored(root, filepath.Join(root, "a", "b.go"), false, rules) {
		t.Error("expected root/a/b.go to be ignored by *")
	}
	anchored := ignore.Parse("/src")
	if !isIgnored(root, filepath.Join(root, "src"), true, anchored) {
		t.Error("/src should be anchored at the walk root")
	}
	if isIgnored(root, filepath.Join(root, "a", "src"), true, anchored) {
		t.Error("/src must not match a/src")
	}
}
