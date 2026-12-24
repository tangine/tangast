//ff:func feature=parse type=util control=iteration dimension=2
//ff:what Go 파일 한 번 파싱으로 함수 길이와 제어문별 측정값을 함께 계산
package source

import (
	"go/ast"
)

func goBodies(gf *snapshot, control string) (functions, blocks []map[string]any) {
	if gf.Syntax == nil {
		return nil, nil
	}
	fset, file := gf.Positions, gf.Syntax
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		lines := fset.Position(fd.End()).Line - fset.Position(fd.Body.Pos()).Line + 1
		functions = append(functions, functionContext(fd.Name.Name, lines, hasBacktick(fd), control))
		for _, stmt := range fd.Body.List {
			blocks = appendGoBlocks(blocks, fset, fd.Name.Name, stmt)
		}
	}
	return functions, blocks
}
