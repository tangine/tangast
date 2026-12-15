//ff:func feature=parse type=util control=sequence
//ff:what 승인, 실패, 건너뜀 수를 출력한다
package source

import (
	"fmt"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func PrintScores(ctx toulmin.Context, b toulmin.Backing) error {
	stats, err := toulmin.Arg[map[string]int](ctx, b, "stats")
	if err != nil {
		return err
	}
	label, _ := toulmin.OptArg[string](ctx, b, "label")
	fmt.Printf("\n%s: %d passed, %d failed, %d skipped\n", label, stats["passed"], stats["failed"], stats["total"]-stats["passed"]-stats["failed"])
	return b.Set(ctx, "failed", int64(stats["failed"]))
}
