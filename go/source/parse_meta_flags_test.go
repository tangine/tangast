//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseMetaFlags
package source

import (
	"reflect"
	"testing"
)

func TestParseMetaFlags(t *testing.T) {
	if got := parseMetaFlags(""); got != nil {
		t.Errorf("empty should be nil, got %v", got)
	}

	all := map[string]bool{"meta": true, "what": true, "why": true, "checked": true}
	if got := parseMetaFlags("all"); !reflect.DeepEqual(got, all) {
		t.Errorf("all = %v", got)
	}

	got := parseMetaFlags("what, why")
	want := map[string]bool{"what": true, "why": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("csv = %v, want %v", got, want)
	}
}
