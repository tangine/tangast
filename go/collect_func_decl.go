//ff:func feature=parse type=parser control=sequence
//ff:what FuncDecl에서 func/method/init 정보를 File에 수집
package tangoast

import (
	"go/ast"
)

// collectFuncDecl extracts func/method/init info from a FuncDecl into File.
func collectFuncDecl(gf *File, d *ast.FuncDecl) {
	if d.Recv == nil && d.Name.Name == "init" {
		gf.HasInit = true
		return
	}
	if d.Recv != nil {
		recvType := receiverTypeName(d.Recv)
		gf.Methods = append(gf.Methods, recvType+"."+d.Name.Name)
		return
	}
	gf.Funcs = append(gf.Funcs, d.Name.Name)
}
