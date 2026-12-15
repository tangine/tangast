//ff:func feature=parse type=util control=sequence
//ff:what 선택한 메타데이터 및 관련 점수와 함께 탐색 결과를 표시한다
package source

import (
	"fmt"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"os"
)

func PrintTrace(ctx toulmin.Context, b toulmin.Backing) error {
	rows, err := toulmin.Arg[[]chonResult](ctx, b, "rows")
	if err != nil {
		return err
	}
	name, err := toulmin.Arg[string](ctx, b, "name")
	if err != nil {
		return err
	}
	index, err := toulmin.Arg[map[string]*snapshot](ctx, b, "index")
	if err != nil {
		return err
	}
	meta, _ := toulmin.OptArg[string](ctx, b, "meta")
	prompt, _ := toulmin.OptArg[string](ctx, b, "prompt")
	rate, _ := toulmin.OptArg[float64](ctx, b, "rate")
	endpoint, _ := toulmin.OptArg[string](ctx, b, "endpoint")
	model, _ := toulmin.OptArg[string](ctx, b, "model")
	sep, _ := toulmin.OptArg[bool](ctx, b, "separator")
	var scores map[int]float64
	removed := 0
	if rate == 0 {
		rate, _ = toulmin.OptArg[float64](ctx, b, "default-rate")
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
