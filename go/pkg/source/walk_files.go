//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 디렉토리를 재귀 순회하며 지정 확장자 파일 경로 목록 반환 (ignore 적용)
package source

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/tangine/tangast/go/pkg/ignore"
)

// walkFiles recursively walks a directory and returns file paths matching the given extension.
// Skips testdata directories and paths excluded by matcher
// (relative to root). Excluded directories are not descended into.
func walkFiles(root string, extensions []string, matcher *ignore.Matcher) (map[string][]string, error) {
	files := make(map[string][]string)
	for _, ext := range extensions {
		files[ext] = nil
	}
	err := matcher.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		for ext := range files {
			if strings.HasSuffix(path, ext) {
				files[ext] = append(files[ext], path)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
