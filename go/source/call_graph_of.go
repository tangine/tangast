//ff:func feature=parse type=util control=sequence
//ff:what 프로젝트 호출 그래프와 이름 색인을 생성한다
package source

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"path/filepath"
)

func CallGraphOf(ctx toulmin.Context, b toulmin.Backing) error {
	files, err := snapshots(ctx, b)
	if err != nil {
		return err
	}
	root, _ := toulmin.OptArg[string](ctx, b, "root")
	mod, err := ReadModulePath(filepath.Join(root, "go.mod"))
	if err != nil {
		return err
	}
	syms, _ := CollectProjectSymbols(files)
	if err := b.Set(ctx, "graph", BuildCallGraph(files, mod, syms)); err != nil {
		return err
	}
	return b.Set(ctx, "index", BuildFuncFileMap(files))
}
