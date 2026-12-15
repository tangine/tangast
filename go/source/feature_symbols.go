//ff:func feature=parse type=util control=sequence
//ff:what 기능 태그가 붙은 함수 이름을 열거한다
package source

import (
	"fmt"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func FeatureSymbols(ctx toulmin.Context, b toulmin.Backing) error {
	files, err := snapshots(ctx, b)
	if err != nil {
		return err
	}
	key, err := toulmin.Arg[string](ctx, b, "feature")
	if err != nil {
		return err
	}
	names := filterByFeature(files, key)
	if len(names) == 0 {
		return fmt.Errorf("no funcs found for feature=%s", key)
	}
	fmt.Printf("feature=%s (%d funcs)\n\n", key, len(names))
	return b.Set(ctx, "names", names)
}
