//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 파일과 하위 측정 대상들을 업무가 지정한 맥락에 전달한다
package source

import (
	"fmt"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func MeasureFile(ctx toulmin.Context, b toulmin.Backing) error {
	file, err := toulmin.Arg[*snapshot](ctx, b, "file")
	if err != nil {
		return err
	}
	if file == nil {
		return fmt.Errorf("missing source snapshot")
	}
	book, err := toulmin.OptArg[*codebook](ctx, b, "book")
	if err != nil {
		return err
	}
	src, err := toulmin.OptArg[[]byte](ctx, b, "source")
	if err != nil {
		return err
	}
	limits, err := toulmin.OptArg[map[string]any](ctx, b, "thresholds")
	if err != nil {
		return err
	}
	if src == nil {
		src = file.Source
	}
	facts := fileFacts(file, src)
	facts["limits"] = limits
	if raw, hasGap := limits["gap"]; hasGap {
		gap, ok := raw.(int64)
		if !ok {
			return fmt.Errorf("MeasureFile: expected an integer gap threshold")
		}
		facts["iterationLimit"] = int64(facts["dimension-number"].(int)) + gap
	}
	functions, blocks := goBodies(file, facts["control"].(string))
	annotations := annotations(file, book)
	values := map[string]any{
		"limits":            limits,
		"facts":             facts,
		"path":              file.Path,
		"functions":         functions,
		"blocks":            blocks,
		"declarations":      declarations(file),
		"annotation-values": annotations["annotation-values"],
		"required-keys":     annotations["required-keys"],
	}
	for key, value := range values {
		if err := b.Set(ctx, key, value); err != nil {
			return err
		}
	}
	return nil
}
