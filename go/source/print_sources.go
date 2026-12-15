//ff:func feature=parse type=util control=sequence
//ff:what 선별한 파일을 출력한다
package source

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"os"
)

func PrintSources(ctx toulmin.Context, b toulmin.Backing) error {
	s, err := toulmin.Arg[*selection](ctx, b, "selection")
	if err != nil {
		return err
	}
	formatResult(os.Stdout, s.files, s.scores)
	return nil
}
