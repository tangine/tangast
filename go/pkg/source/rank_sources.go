//ff:func feature=parse type=util control=sequence
//ff:what 요약 또는 코드 본문에 대한 관련도 점수를 구한다
package source

import (
	"fmt"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func RankSources(ctx tangine.Context, b tangine.Backing) error {
	s, err := tangine.Arg[*selection](ctx, b, "selection")
	if err != nil {
		return err
	}
	body, err := tangine.Arg[bool](ctx, b, "body")
	if err != nil {
		return err
	}
	rate, err := tangine.Arg[float64](ctx, b, "rate")
	if err != nil {
		return err
	}
	label := "what"
	if body {
		label = "body"
	}
	before := len(s.files)
	files, scores, removed, err := rankFiles(s.files, s.prompt, body, rate, s.provider.Generate)
	if err != nil {
		return err
	}
	s.files, s.scores = files, scores
	fmt.Printf("%s scoring: %d → %d (rate≥%.1f, %d removed)\n", label, before, len(s.files), rate, removed)
	return nil
}
