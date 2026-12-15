//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestSourceActions
package source

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestSourceActions(t *testing.T) {
	root := t.TempDir()
	for name, data := range map[string]string{
		"go.mod": "module demo\n", "skip.list": "bad.go\nskip.py\n",
		"bad.go": "broken", "skip.py": "", "keep.py": "", "a.ts": "",
		"run.go": "//tag:func dimension=2\n//tag:what works\npackage demo\nfunc init() { B() }\nfunc A() { B() }\nfunc B() {}\ntype T struct{}\nfunc (T) C(){ A() }\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx := toulmin.NewContext()
	if err := ReadProject(ctx, toulmin.Backing{
		toulmin.InSpec{Name: "request", Value: map[string]any{"root": root}},
		toulmin.InSpec{Name: "prefix", Value: "//tag:"},
		toulmin.InSpec{Name: "ignore", Value: "skip.list"},
		toulmin.InSpec{Name: "extensions", Value: ".ts .py"},
		toulmin.OutSpec{Name: "files", Path: []string{"files"}},
		toulmin.OutSpec{Name: "groups", Path: []string{"groups"}},
	}); err != nil {
		t.Fatal(err)
	}
	groups, _ := ctx.Get("groups")
	list := groups.([]map[string]any)
	if len(list) != 2 || list[0]["ext"] != ".ts" || !slices.Equal(list[1]["files"].([]string), []string{filepath.Join(root, "keep.py")}) {
		t.Fatal(groups)
	}
	files, _ := ctx.Get("files")
	input := files.([]map[string]any)[0]["parsed"].(*snapshot)
	if err := MeasureFile(ctx, toulmin.Backing{
		toulmin.InSpec{Name: "file", Value: input},
		toulmin.OutSpec{Name: "facts", Path: []string{"facts"}},
	}); err != nil {
		t.Fatal(err)
	}
	facts, _ := ctx.Get("facts")
	checkObservation(t, facts.(map[string]any), "what", "works")
	checkObservation(t, facts.(map[string]any), "last-annotation", 2)
	if err := CallGraphOf(ctx, toulmin.Backing{
		toulmin.InSpec{Name: "files", Path: []string{"files"}},
		toulmin.InSpec{Name: "root", Value: root},
		toulmin.OutSpec{Name: "graph", Path: []string{"graph"}},
	}); err != nil {
		t.Fatal(err)
	}
	graph, _ := ctx.Get("graph")
	g := graph.(*callGraph)
	if len(g.Children) != 3 || len(g.Children["demo.B"]) != 0 || !slices.Equal(g.Children["demo.A"], []string{"demo.B"}) || !slices.Equal(g.Children["demo.T.C"], []string{"demo.A"}) {
		t.Fatal(g)
	}
}
