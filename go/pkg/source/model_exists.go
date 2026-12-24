//ff:func feature=parse type=util control=iteration dimension=1
//ff:what ollama 엔드포인트에 모델이 존재하는지 API로 확인
package source

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// modelExists checks if the given model is available on the ollama endpoint.
func modelExists(endpoint, model string) (bool, error) {
	resp, err := http.Get(endpoint + "/api/tags")
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("model lookup: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}

	var tags ollamaTagsResponse
	if err := json.Unmarshal(body, &tags); err != nil {
		return false, err
	}

	if tags.Models == nil {
		return false, fmt.Errorf("model lookup: missing models")
	}
	for _, m := range tags.Models {
		if m.Name == model || strings.HasPrefix(m.Name, model+":") {
			return true, nil
		}
	}
	return false, nil
}
