//ff:func feature=parse type=util control=sequence
//ff:what 선별한 파일을 출력한다
package source

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"os"
)

func PrintSources(ctx tangine.Context, b tangine.Backing) error {
	s, err := tangine.Arg[*selection](ctx, b, "selection")
	if err != nil {
		return err
	}
	formatResult(os.Stdout, s.files, s.scores)
	return nil
}
