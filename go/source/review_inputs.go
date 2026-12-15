//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 함수 요약, 본문, 해시를 수집한다
package source

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func ReviewInputs(ctx toulmin.Context, b toulmin.Backing) error {
	files, err := snapshots(ctx, b)
	if err != nil {
		return err
	}
	var rows []map[string]any
	for _, f := range files {
		if f.IsTest || len(f.Funcs) == 0 || f.Annotation == nil {
			continue
		}
		digest, err := bodyHash(f.Path, f.Positions, f.Syntax, f.Source)
		rows = append(rows, map[string]any{"file": f, "digest": digest, "saved": f.Annotation.Checked["hash"], "available": err == nil, "what": f.Annotation.What})
	}
	if err := b.Set(ctx, "items", rows); err != nil {
		return err
	}
	return b.Set(ctx, "stats", map[string]int{"total": len(rows)})
}
