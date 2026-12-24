//ff:func feature=parse type=util control=sequence
//ff:what 태그 또는 모델의 기능 선택으로 파일 집합을 좁힌다
package source

import (
	"fmt"
	"github.com/tangine/tangine/go/pkg/tangine"
	"strings"
)

func SelectSources(ctx tangine.Context, b tangine.Backing) error {
	files, err := snapshots(ctx, b)
	if err != nil {
		return err
	}
	book, err := tangine.Arg[*codebook](ctx, b, "book")
	if err != nil || book == nil {
		return fmt.Errorf("invalid codebook")
	}
	prompt, _ := tangine.OptArg[string](ctx, b, "prompt")
	search, _ := tangine.OptArg[string](ctx, b, "search")
	endpoint, _ := tangine.OptArg[string](ctx, b, "endpoint")
	model, _ := tangine.OptArg[string](ctx, b, "model")
	s := &selection{prompt: prompt, provider: &ollamaProvider{Endpoint: endpoint, Model: model}}
	if search != "" {
		s.files = filterSearch(files, parseSearch(search))
		fmt.Printf("search filter: %s → %d files\n", search, len(s.files))
	} else {
		features, err := selectFeature(prompt, book, s.provider.Generate)
		if err != nil {
			return err
		}
		s.files = filterFeature(files, features)
		fmt.Printf("feature selection: %s (LLM)\nfeature filter: %d → %d\n", strings.Join(features, ", "), len(files), len(s.files))
	}
	return b.Set(ctx, "selection", s)
}
