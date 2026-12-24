//ff:func feature=parse type=util control=sequence
//ff:what 모델에 원본과 요약의 일치 점수를 요청한다
package source

import (
	"fmt"
	"github.com/tangine/tangine/go/pkg/tangine"
	"os"
)

func ScoreSummary(ctx tangine.Context, b tangine.Backing) error {
	row, err := tangine.Arg[map[string]any](ctx, b, "item")
	if err != nil {
		return err
	}
	f, ok := row["file"].(*snapshot)
	if !ok || f == nil || f.Annotation == nil {
		return fmt.Errorf("missing snapshot")
	}
	endpoint, _ := tangine.OptArg[string](ctx, b, "endpoint")
	model, _ := tangine.OptArg[string](ctx, b, "model")
	kind, _ := tangine.OptArg[string](ctx, b, "provider")
	provider, err := newProvider(kind, endpoint, model)
	if err != nil {
		return err
	}
	score, err := verifyWhat(provider, f.Annotation.What, string(extractFuncSource(f.File)))
	if err != nil {
		fmt.Fprintf(os.Stderr, "[ERROR] %s: %v\n", f.Path, err)
		score = -1
	}
	return b.Set(ctx, "score", score)
}
