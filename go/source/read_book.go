//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 읽은 YAML 사전과 키의 출현 횟수를 반환한다
package source

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
)

func ReadBook(ctx toulmin.Context, b toulmin.Backing) error {
	req, err := toulmin.Arg[map[string]any](ctx, b, "request")
	if err != nil {
		return err
	}
	name, err := toulmin.Arg[string](ctx, b, "name")
	if err != nil {
		return err
	}
	root, _ := req["root"].(string)
	path, _ := req["codebook"].(string)
	if path == "" {
		path = filepath.Join(root, name)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	book := new(codebook)
	if err := yaml.Unmarshal(raw, book); err != nil {
		if !duplicateKey(string(raw)) {
			return err
		}
		book = nil
	}
	if err := b.Set(ctx, "book", book); err != nil {
		return err
	}

	for k, v := range bookFacts(book, string(raw)) {
		if err := b.Set(ctx, k, v); err != nil {
			return err
		}
	}
	return nil
}
