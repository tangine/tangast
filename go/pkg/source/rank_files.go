//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 함수 요약 또는 본문의 관련도 평가
package source

import (
	"fmt"
)

// rankFiles runs relevance scoring per file and filters by rate.
func rankFiles(files []*snapshot, prompt string, body bool, rate float64, generate func(string) (string, error)) ([]*snapshot, map[int]float64, int, error) {
	var kept []*snapshot
	keptScores := make(map[int]float64)
	removed := 0
	for _, sf := range files {
		text := rankText(sf, body)
		if text == "" {
			removed++
			continue
		}
		p := fmt.Sprintf("사용자 작업과 함수의 관련도를 0.0~1.0으로 평가. 직접 수정 대상 0.8+, 영향 0.4~0.7, 무관 0.2 이하.\n\n작업: \"%s\"\n함수:%s\n\n점수만 출력. 예: 0.80", prompt, text)
		resp, err := generate(p)
		if err != nil {
			return nil, nil, 0, err
		}
		scores := parseScores(resp)
		s := 0.0
		if len(scores) > 0 {
			s = scores[0]
		}
		if s >= rate {
			keptScores[len(kept)] = s
			kept = append(kept, sf)
		} else {
			removed++
		}
	}
	return kept, keptScores, removed, nil
}
