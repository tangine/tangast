//ff:func feature=parse type=util control=sequence
//ff:what 함수 이름을 패키지와 결합하여 찾는다
package source

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func ResolveSymbol(ctx toulmin.Context, b toulmin.Backing) error {
	graph, err := toulmin.Arg[*CallGraph](ctx, b, "graph")
	if err != nil {
		return err
	}
	name, err := toulmin.Arg[string](ctx, b, "name")
	if err != nil {
		return err
	}
	pkg, _ := toulmin.OptArg[string](ctx, b, "package")
	target, err := resolveTarget(graph, name, pkg)
	if err != nil {
		return err
	}
	return b.Set(ctx, "name", target)
}
