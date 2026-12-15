//ff:func feature=parse type=util control=sequence
//ff:what 모델 존재를 확인하고 사용자의 승인 후에만 내려받는다
package source

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

func EnsureModel(ctx toulmin.Context, b toulmin.Backing) error {
	endpoint, err := toulmin.Arg[string](ctx, b, "endpoint")
	if err != nil {
		return err
	}
	model, err := toulmin.Arg[string](ctx, b, "model")
	if err != nil {
		return err
	}
	return checkModel(endpoint, model)
}
