//ff:func feature=parse type=util control=sequence
//ff:what 승인, 실패, 건너뜀 수를 출력한다
package source

import (
	"fmt"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func PrintScores(ctx tangine.Context, b tangine.Backing) error {
	stats, err := tangine.Arg[map[string]int](ctx, b, "stats")
	if err != nil {
		return err
	}
	label, _ := tangine.OptArg[string](ctx, b, "label")
	fmt.Printf("\n%s: %d passed, %d failed, %d skipped\n", label, stats["passed"], stats["failed"], stats["total"]-stats["passed"]-stats["failed"])
	return b.Set(ctx, "failed", int64(stats["failed"]))
}
