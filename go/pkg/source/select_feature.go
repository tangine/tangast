//ff:func feature=parse type=util control=sequence
//ff:what LLM으로 codebook feature를 선택하여 반환
package source

// selectFeature asks LLM to select relevant features from codebook.
func selectFeature(prompt string, cb *codebook, generate func(string) (string, error)) ([]string, error) {
	llmPrompt := buildFeaturePrompt(prompt, cb)
	resp, err := generate(llmPrompt)
	if err != nil {
		return nil, err
	}
	features := parseFeatures(resp)
	if len(features) == 0 {
		return nil, nil
	}
	return features, nil
}
