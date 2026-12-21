//ff:func feature=parse type=util control=sequence
//ff:what 판정 결과를 집계하고 승인된 원본에만 검증 서명을 남긴다
package source

import (
	"bytes"
	"fmt"
	"github.com/tangine/tangine/go/pkg/tangine"
	"os"
	"strings"
)

func RecordScore(ctx tangine.Context, b tangine.Backing) error {
	row, err := tangine.Arg[map[string]any](ctx, b, "item")
	if err != nil {
		return err
	}
	stats, err := tangine.Arg[map[string]int](ctx, b, "stats")
	if err != nil {
		return err
	}
	f, ok := row["file"].(*snapshot)
	if !ok {
		return fmt.Errorf("missing snapshot")
	}
	accepted, err := tangine.Arg[bool](ctx, b, "accepted")
	if err != nil {
		return err
	}
	score, err := tangine.Arg[float64](ctx, b, "score")
	if err != nil {
		return err
	}
	if score < 0 && accepted {
		return fmt.Errorf("cannot approve a failed measurement")
	}
	if !accepted {
		stats["failed"]++
		fmt.Fprintf(os.Stderr, "[FAIL] %s: score=%.2f\n", f.Path, score)
		return nil
	}
	model, err := tangine.Arg[string](ctx, b, "model")
	if err != nil {
		return err
	}
	tag, err := tangine.Arg[string](ctx, b, "tag")
	if err != nil {
		return err
	}
	if strings.ContainsAny(model+tag, "\r\n") {
		return fmt.Errorf("invalid annotation")
	}
	current, err := os.ReadFile(f.Path)
	if err != nil {
		return err
	}
	if !bytes.Equal(f.Source, current) {
		return fmt.Errorf("%s: source changed during review", f.Path)
	}
	_, err = writeAnnotationLine(f.Path, f.prefix, tag, fmt.Sprintf("llm=%s hash=%s", model, row["digest"]))
	if err != nil {
		return err
	}
	stats["passed"]++
	fmt.Printf("[PASS] %s: score=%.2f\n", f.Path, score)
	return nil
}
