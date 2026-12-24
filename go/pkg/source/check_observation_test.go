//ff:func feature=parse type=util control=sequence
//ff:what 측정 맥락의 키 존재와 원래 자료형·값 보존을 확인한다
package source

import (
	"reflect"
	"testing"
)

func checkObservation(t *testing.T, ctx map[string]any, key string, want any) {
	t.Helper()
	got, found := ctx[key]
	if !found || !reflect.DeepEqual(got, want) {
		t.Errorf("%s got %#v (found %v), want %#v", key, got, found, want)
	}
}
