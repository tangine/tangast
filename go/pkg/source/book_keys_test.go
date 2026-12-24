//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 원문에 처음 나온 키와 모든 반복 출현을 순서대로 기록하고 섹션 변경 시 초기화하는지 검증
package source

import "testing"

func TestBookKeys(t *testing.T) {
	source := "required:\n  feature:\n    # ignore\n    x: a\n    y: b\n    x: c\n    x: d\n\n  type:\n    x: e\n"
	rows := bookFacts(nil, source)["occurrences"]
	if len(rows) != 5 {
		t.Fatalf("got %d occurrences", len(rows))
	}
	for i, want := range []int{1, 1, 2, 3, 1} {
		checkObservation(t, rows[i], "occurrence", want)
	}
	checkObservation(t, rows[1], "key", "y")
	checkObservation(t, rows[2], "section", "feature")
	checkObservation(t, rows[4], "section", "type")
}
