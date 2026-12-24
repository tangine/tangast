//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 디렉토리를 재귀 순회하며 지정 확장자 파일 경로 목록 반환 (ignore 적용)
package source

import (
	"os"
	"path/filepath"
	"strings"
)

// walkFiles recursively walks a directory and returns file paths matching the given extension.
// Skips testdata directories and paths excluded by ignorePatterns (ignore lines,
// gitignore syntax, relative to root). Excluded directories are not descended into.
func walkFiles(root string, extensions []string, ignorePatterns []string) (map[string][]string, error) {
	rules := compileIgnorePatterns(ignorePatterns)
	files := make(map[string][]string)
	for _, ext := range extensions {
		files[ext] = nil
	}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		if info.IsDir() && info.Name() == "testdata" {
			return filepath.SkipDir
		}
		if isIgnored(root, path, info.IsDir(), rules) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.IsDir() {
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
