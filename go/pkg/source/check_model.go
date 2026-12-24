//ff:func feature=parse type=util control=sequence
//ff:what ollama에 모델이 존재하는지 확인하고 없으면 pull 여부를 질의
package source

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// checkModel verifies the model exists on the ollama endpoint.
// If not found, prompts the user to pull it. Returns error if user declines or pull fails.
func checkModel(endpoint, model string) error {
	found, err := modelExists(endpoint, model)
	if err != nil {
		return err
	}
	if found {
		return nil
	}

	fmt.Printf("Model %s not found. Pull it? [y/N] ", model)
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}
	if strings.TrimSpace(strings.ToLower(answer)) != "y" {
		return fmt.Errorf("model %s not available", model)
	}

	return pullModel(endpoint, model)
}
