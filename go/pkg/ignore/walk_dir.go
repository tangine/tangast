//ff:func feature=parse type=util control=sequence
//ff:what 제외 규칙을 적용하며 폴더를 훑는다 (제외된 폴더로 내려가지 않고 루트 자신은 판정하지 않음)
//ff:why 제외된 폴더 안의 파일은 ! 로 되살릴 수 없다는 gitignore 규칙을 여기서 지킨다. 읽기 오류와 건너뛰기 정책은 fn이 정한다
package ignore

import (
	"io/fs"
	"path/filepath"
)

// WalkDir walks the tree at root like [filepath.WalkDir], leaving out what m
// excludes: fn is not called for an excluded file or directory, and an excluded
// directory is not read. Paths are judged relative to root; root itself is not
// judged and always reaches fn.
//
// Everything else is as in filepath.WalkDir: lexical order, symbolic links not
// followed, read errors passed to fn, and [fs.SkipDir] and [fs.SkipAll]
// honored. A nil m excludes nothing.
func (m *Matcher) WalkDir(root string, fn fs.WalkDirFunc) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == root {
			return fn(path, d, err)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if !m.Match(filepath.ToSlash(rel), d.IsDir()) {
			return fn(path, d, nil)
		}
		if d.IsDir() {
			return filepath.SkipDir
		}
		return nil
	})
}
