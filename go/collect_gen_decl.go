//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what GenDecl에서 type/var 정보를 File에 수집
package tangoast

import (
	"go/ast"
	"go/token"
)

// collectGenDecl extracts type/var info from a GenDecl into File.
func collectGenDecl(gf *File, d *ast.GenDecl) {
	for _, spec := range d.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if ok {
			gf.Types = append(gf.Types, ts.Name.Name)
			continue
		}
		vs, ok := spec.(*ast.ValueSpec)
		if ok && d.Tok == token.VAR {
			gf.Vars = append(gf.Vars, collectVarNames(vs)...)
		}
	}
}
