//ff:func feature=parse type=util control=sequence
//ff:what test: TestRankFiles
package source

import (
	"crypto/sha256"
	"fmt"
	"github.com/tangine/tangast/go/pkg/tangast"
	"testing"
)

func TestRankFiles(t *testing.T) {
	const body = "func Run() {}"
	f, err := tangast.ParseFile("sample.go", []byte("package x\nfunc init(){}\n"+body))
	if err != nil {
		t.Fatal(err)
	}
	s := &snapshot{File: f, Annotation: &annotation{What: "run task"}}
	if rankText(s, false) != " Run: \"run task\"" || rankText(s, true) != "\n"+body {
		t.Fatal("unexpected prompt inputs")
	}
	h := sha256.Sum256([]byte(body))
	if digest, ok := bodyHash(s); !ok || digest != fmt.Sprintf("%x", h[:4]) {
		t.Fatal(digest)
	}
	model := fakeProvider{response: "0.75"}
	files := []*snapshot{s}
	kept, scores, dropped, err := rankFiles(files, "job", false, 0.75, model.Generate)
	if err != nil || len(kept) != 1 || scores[0] != 0.75 || dropped != 0 {
		t.Fatal(kept, scores, dropped, err)
	}
	kept, scores, dropped, err = rankFiles(files, "job", true, 0.8, model.Generate)
	if err != nil || len(kept) != 0 || len(scores) != 0 || dropped != 1 {
		t.Fatal(kept, scores, dropped, err)
	}
}
