//ff:func feature=parse type=util control=iteration dimension=1
//ff:what chon=2+ 결과를 vLLM reranker로 스코어링하여 인덱스별 점수 맵 반환
package source

import (
	"fmt"
)

// scoreRelevance scores each chon=2+ result against the prompt using vLLM reranker.
// Returns a map of result index → score.
func scoreRelevance(results []chonResult, prompt string, endpoint string, modelName string, fileMap map[string]*snapshot) (map[int]float64, error) {
	scores := make(map[int]float64)
	for i, r := range results {
		if r.Chon <= 1 {
			continue
		}
		doc := buildScoreInput(r.Name, fileMap)
		score, err := callVLLMScore(endpoint, modelName, prompt, doc)
		if err != nil {
			return nil, fmt.Errorf("score failed for %s: %w", r.Name, err)
		}
		scores[i] = score
	}
	return scores, nil
}
