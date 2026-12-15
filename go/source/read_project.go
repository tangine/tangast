//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 주어진 루트에서 무시 규칙을 적용하여 Go 구문 스냅샷과 다른 확장자별 목록을 만든다
package source

import (
	"bytes"
	"fmt"
	"github.com/toulminhq/tangoast/go"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"os"
	"path/filepath"
	"strings"
)

func ReadProject(ctx toulmin.Context, b toulmin.Backing) error {
	req, err := toulmin.Arg[map[string]any](ctx, b, "request")
	if err != nil {
		return err
	}
	prefix, err := toulmin.Arg[string](ctx, b, "prefix")
	if err != nil {
		return err
	}
	root, _ := req["root"].(string)
	if root == "" {
		root = "."
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return err
	}
	marker, _ := toulmin.OptArg[string](ctx, b, "marker")
	if marker != "" {
		if _, err := os.Stat(filepath.Join(root, marker)); err != nil {
			return err
		}
	}
	if prefix == "" {
		return fmt.Errorf("missing annotation prefix")
	}

	ignore, _ := b.Get(ctx, "ignore")
	patterns := ParseFFIgnore(filepath.Join(root, fmt.Sprint(ignore)))
	paths, err := WalkFiles(root, ".go", patterns)
	if err != nil {
		return err
	}
	files := make([]map[string]any, 0, len(paths))
	for _, p := range paths {
		f, err := tangoast.ParseFile(p, nil)
		if err != nil {
			return err
		}
		a, err := readAnnotation(bytes.NewReader(f.Source), prefix)
		if err != nil {
			return err
		}
		files = append(files, map[string]any{"parsed": &snapshot{f, a, prefix}, "source": f.Source})
	}
	if err := b.Set(ctx, "files", files); err != nil {
		return err
	}
	exts, _ := b.Get(ctx, "extensions")
	if exts == nil || exts == "" {
		return nil
	}
	var groups []map[string]any
	for _, ext := range strings.Fields(fmt.Sprint(exts)) {
		other, err := WalkFiles(root, ext, patterns)
		if err != nil {
			return err
		}
		groups = append(groups, map[string]any{"files": other, "lang": "go", "ext": ext, "root": root})
	}
	return b.Set(ctx, "groups", groups)
}
