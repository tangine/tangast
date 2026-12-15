//ff:func feature=parse type=util control=sequence
//ff:what Provider로 what-body 일치 점수를 판정
package source

// verifyWhat uses an LLM textProvider to score how well what matches body.
// Returns the score (0.0~1.0) and any error.
func verifyWhat(p textProvider, what string, body string) (float64, error) {
	prompt := buildPrompt(what, body)
	response, err := p.Generate(prompt)
	if err != nil {
		return 0, err
	}
	return parseScore(response)
}
