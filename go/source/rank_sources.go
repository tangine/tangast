//ff:func feature=parse type=util control=sequence
//ff:what 요약 또는 코드 본문에 대한 관련도 점수를 구한다
package source

import (
	"fmt"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func RankSources(ctx toulmin.Context, b toulmin.Backing) error {
	s, err := toulmin.Arg[*selection](ctx, b, "selection")
	if err != nil {
		return err
	}
	body, err := toulmin.Arg[bool](ctx, b, "body")
	if err != nil {
		return err
	}
	rate, err := toulmin.Arg[float64](ctx, b, "rate")
	if err != nil {
		return err
	}
	score, label := ScoreWhat, "[3/4] what"
	if body {
		score, label = ScoreBody, "[4/4] body"
	}
	before := len(s.files)
	var removed int
	s.files, s.scores, removed, err = score(s.files, s.prompt, rate, s.provider.Generate)
	if err != nil {
		return err
	}
	fmt.Printf("%s scoring: %d → %d (rate≥%.1f, %d removed)\n", label, before, len(s.files), rate, removed)
	return nil
}
