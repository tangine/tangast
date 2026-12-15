//ff:func feature=parse type=util control=selection
//ff:what 호출 관계를 방향과 거리로 탐색한다
package source

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func Trace(ctx toulmin.Context, b toulmin.Backing) error {
	graph, err := toulmin.Arg[*callGraph](ctx, b, "graph")
	if err != nil {
		return err
	}
	name, err := toulmin.Arg[string](ctx, b, "name")
	if err != nil {
		return err
	}
	child, _ := toulmin.OptArg[int64](ctx, b, "child-depth")
	parent, _ := toulmin.OptArg[int64](ctx, b, "parent-depth")
	distance, err := toulmin.Arg[int64](ctx, b, "distance")
	if err != nil {
		return err
	}
	pkg, _ := toulmin.OptArg[string](ctx, b, "package")
	var rows []chonResult
	switch {
	case child > 0:
		rows = traverseDepth(graph, name, "calls", int(child))
	case parent > 0:
		rows = traverseDepth(graph, name, "called-by", int(parent))
	default:
		rows = traverseChon(graph, name, int(distance))
	}
	if pkg != "" {
		rows = filterByPackage(rows, pkg)
	}
	return b.Set(ctx, "rows", rows)
}
