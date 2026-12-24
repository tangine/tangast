//ff:func feature=parse type=util control=sequence
//ff:what test: TestWalkDirCallback (nil Matcher, SkipDir·SkipAll, 오류 전달, 심볼릭 링크를 따라가지 않음, 제외된 폴더는 읽지 않음)
package ignore_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

func TestWalkDirCallback(t *testing.T) {
	root := writeWalkTree(t)
	var none *ignore.Matcher
	var got []string
	err := none.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if d.Name() == "drafts" {
			return filepath.SkipDir
		}
		if d.Name() == "sub" {
			return filepath.SkipAll
		}
		got = append(got, d.Name())
		return err
	})
	if want := []string{filepath.Base(root), "a.tmp", "index.md", "notes", "keep.md", "other.md"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("SkipDir and SkipAll: walked %q, %v; want %q", got, err, want)
	}

	stop := errors.New("stop")
	if err := none.WalkDir(root, func(string, fs.DirEntry, error) error { return stop }); err != stop {
		t.Errorf("error from fn: got %v, want %v", err, stop)
	}
	err = none.WalkDir(filepath.Join(root, "none"), func(_ string, d fs.DirEntry, err error) error {
		if d != nil {
			t.Errorf("missing root: d = %v, want nil", d)
		}
		return err
	})
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing root: got %v, want fs.ErrNotExist", err)
	}

	locked := filepath.Join(root, "notes")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) })
	if _, err := os.ReadDir(locked); err == nil {
		t.Skip("directory permissions are not enforced here")
	}
	if err := os.Symlink(filepath.Join(root, "sub"), filepath.Join(root, "link")); err != nil {
		t.Skip(err)
	}
	// An unreadable directory reaches fn twice, the second time with the error;
	// fn may go on. An excluded one is not read at all.
	for text, wantFailed := range map[string][]string{"": {"notes"}, "/notes/": nil} {
		var failed, seen []string
		err := ignore.Parse(text).WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				failed = append(failed, d.Name())
				return nil
			}
			seen = append(seen, d.Name())
			return nil
		})
		if err != nil || !slices.Equal(failed, wantFailed) {
			t.Errorf("%q: failed %q, %v; want %q", text, failed, err, wantFailed)
		}
		if !slices.Contains(seen, "link") || slices.Index(seen, "in.md") != len(seen)-1 {
			t.Errorf("%q: walked %q; want link itself and nothing under it", text, seen)
		}
	}
}
