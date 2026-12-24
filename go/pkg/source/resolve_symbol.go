//ff:func feature=parse type=util control=sequence
//ff:what 함수 이름을 패키지와 결합하여 찾는다
package source

import (
	"github.com/tangine/tangine/go/pkg/tangine"
)

func ResolveSymbol(ctx tangine.Context, b tangine.Backing) error {
	graph, err := tangine.Arg[*callGraph](ctx, b, "graph")
	if err != nil {
		return err
	}
	name, err := tangine.Arg[string](ctx, b, "name")
	if err != nil {
		return err
	}
	pkg, _ := tangine.OptArg[string](ctx, b, "package")
	target, err := resolveTarget(graph, name, pkg)
	if err != nil {
		return err
	}
	return b.Set(ctx, "name", target)
}
