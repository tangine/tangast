//ff:func feature=parse type=util control=sequence
//ff:what 태그 또는 모델의 기능 선택으로 파일 집합을 좁힌다
package source

import (
	"fmt"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"strings"
)

func SelectSources(ctx toulmin.Context, b toulmin.Backing) error {
	files, err := snapshots(ctx, b)
	if err != nil {
		return err
	}
	book, err := toulmin.Arg[*codebook](ctx, b, "book")
	if err != nil || book == nil {
		return fmt.Errorf("invalid codebook")
	}
	prompt, _ := toulmin.OptArg[string](ctx, b, "prompt")
	search, _ := toulmin.OptArg[string](ctx, b, "search")
	endpoint, _ := toulmin.OptArg[string](ctx, b, "endpoint")
	model, _ := toulmin.OptArg[string](ctx, b, "model")
	s := &selection{prompt: prompt, provider: &ollamaProvider{Endpoint: endpoint, Model: model}}
	if search != "" {
		s.files = filterSearch(files, parseSearch(search))
		fmt.Printf("[1/4] search filter: %s → %d files\n[2/4] (skipped — direct search)\n", search, len(s.files))
	} else {
		features, err := selectFeature(prompt, book, s.provider.Generate)
		if err != nil {
			return err
		}
		s.files = filterFeature(files, features)
		fmt.Printf("[1/4] feature selection: %s (LLM)\n[2/4] feature filter: %d → %d\n", strings.Join(features, ", "), len(files), len(s.files))
	}
	return b.Set(ctx, "selection", s)
}
