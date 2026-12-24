//ff:func feature=parse type=util control=sequence
//ff:what 프로젝트 호출 그래프와 이름 색인을 생성한다
package source

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"path/filepath"
)

func CallGraphOf(ctx tangine.Context, b tangine.Backing) error {
	files, err := snapshots(ctx, b)
	if err != nil {
		return err
	}
	root, _ := tangine.OptArg[string](ctx, b, "root")
	mod, err := readModulePath(filepath.Join(root, "go.mod"))
	if err != nil {
		return err
	}
	syms := collectProjectSymbols(files)
	if err := b.Set(ctx, "graph", buildCallGraph(files, mod, syms)); err != nil {
		return err
	}
	return b.Set(ctx, "index", buildFuncFileMap(files))
}
