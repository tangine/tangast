//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestMatchDoubleStar (끝 ** 는 1개 이상, 0개 삼킴, 여러 개 삼킴, 불일치, 여러 ** 의 병적인 패턴)
package ignore

import (
	"strings"
	"testing"
)

func TestMatchDoubleStar(t *testing.T) {
	cases := []struct {
		parts []string
		rest  []string
		want  bool
	}{
		{nil, nil, false},
		{[]string{"a"}, nil, true},
		{[]string{"b"}, []string{"b"}, true},
		{[]string{"a", "c", "b"}, []string{"b"}, true},
		{[]string{"a", "c"}, []string{"b"}, false},
		{nil, []string{"b"}, false},
		{[]string{"b"}, []string{"b", "**"}, false},
		{[]string{"b", "x"}, []string{"b", "**"}, true},
		{[]string{"b", "x", "b"}, []string{"b", "**", "**", "b"}, true},
		{[]string{"b", "b"}, []string{"b", "**", "**", "b"}, true},
		// does not finish in practice when ** is matched by recursion
		{strings.Split(strings.Repeat("a/", 60)+"a", "/"), strings.Split(strings.Repeat("a/**/", 12)+"b", "/"), false},
	}
	for _, c := range cases {
		segs, ok := compileIgnoreSegments(c.rest, false)
		if !ok {
			t.Fatalf("compileIgnoreSegments(%v) failed", c.rest)
		}
		if got := matchDoubleStar(c.parts, segs); got != c.want {
			t.Errorf("matchDoubleStar(%v, %v) = %v, want %v", c.parts, c.rest, got, c.want)
		}
	}
}
