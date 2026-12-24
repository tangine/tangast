//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 주어진 루트에서 무시 규칙을 적용하여 Go 구문 스냅샷과 다른 확장자별 목록을 만든다
package source

import (
	"bytes"
	"fmt"
	"github.com/tangine/tangast/go/pkg/ignore"
	"github.com/tangine/tangast/go/pkg/tangast"
	"github.com/tangine/tangine/go/pkg/tangine"
	"os"
	"path/filepath"
	"strings"
)

func ReadProject(ctx tangine.Context, b tangine.Backing) error {
	req, err := tangine.Arg[map[string]any](ctx, b, "request")
	if err != nil {
		return err
	}
	prefix, err := tangine.Arg[string](ctx, b, "prefix")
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
	marker, _ := tangine.OptArg[string](ctx, b, "marker")
	if marker != "" {
		if _, err := os.Stat(filepath.Join(root, marker)); err != nil {
			return err
		}
	}
	if prefix == "" {
		return fmt.Errorf("missing annotation prefix")
	}

	ignoreFile, err := tangine.OptArg[string](ctx, b, "ignore")
	if err != nil {
		return err
	}
	exts, err := tangine.OptArg[string](ctx, b, "extensions")
	if err != nil {
		return err
	}
	extensions := strings.Fields(exts)
	var matcher *ignore.Matcher
	if ignoreFile != "" {
		matcher, err = ignore.ReadFile(filepath.Join(root, ignoreFile))
		if err != nil {
			return err
		}
	}
	byExt, err := walkFiles(root, append(extensions, ".go"), matcher)
	if err != nil {
		return err
	}
	paths := byExt[".go"]
	files := make([]map[string]any, 0, len(paths))
	for _, p := range paths {
		f, err := tangast.ParseFile(p, nil)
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
	if exts == "" {
		return nil
	}
	var groups []map[string]any
	for _, ext := range extensions {
		other := byExt[ext]
		groups = append(groups, map[string]any{"files": other, "lang": "go", "ext": ext, "root": root})
	}
	return b.Set(ctx, "groups", groups)
}
