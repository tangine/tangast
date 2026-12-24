//ff:func feature=parse type=util control=sequence
//ff:what 선택한 메타데이터 및 관련 점수와 함께 탐색 결과를 표시한다
package source

import (
	"fmt"
	"github.com/tangine/tangine/go/pkg/tangine"
	"os"
)

func PrintTrace(ctx tangine.Context, b tangine.Backing) error {
	rows, err := tangine.Arg[[]chonResult](ctx, b, "rows")
	if err != nil {
		return err
	}
	name, err := tangine.Arg[string](ctx, b, "name")
	if err != nil {
		return err
	}
	index, err := tangine.Arg[map[string]*snapshot](ctx, b, "index")
	if err != nil {
		return err
	}
	meta, _ := tangine.OptArg[string](ctx, b, "meta")
	prompt, _ := tangine.OptArg[string](ctx, b, "prompt")
	rate, _ := tangine.OptArg[float64](ctx, b, "rate")
	endpoint, _ := tangine.OptArg[string](ctx, b, "endpoint")
	model, _ := tangine.OptArg[string](ctx, b, "model")
	sep, _ := tangine.OptArg[bool](ctx, b, "separator")
	var scores map[int]float64
	removed := 0
	if rate == 0 {
		rate, _ = tangine.OptArg[float64](ctx, b, "default-rate")
	}
	if prompt != "" {
		scores, err = scoreRelevance(rows, prompt, endpoint, model, index)
		if err != nil {
			return err
		}
		rows, scores, removed = filterByRate(rows, scores, rate)
	}
	formatChain(os.Stdout, name, rows, parseMetaFlags(meta), index, scores, removed)
	if sep {
		fmt.Println()
	}
	return nil
}
