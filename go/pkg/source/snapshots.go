//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 측정행에서 원본 스냅샷을 꺼낸다
package source

import (
	"fmt"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func snapshots(ctx tangine.Context, b tangine.Backing) ([]*snapshot, error) {
	rows, err := tangine.Arg[[]map[string]any](ctx, b, "files")
	if err != nil {
		return nil, err
	}
	files := make([]*snapshot, len(rows))
	for i, row := range rows {
		f, ok := row["parsed"].(*snapshot)
		if !ok || f == nil {
			return nil, fmt.Errorf("missing snapshot %d", i)
		}
		files[i] = f
	}
	return files, nil
}
