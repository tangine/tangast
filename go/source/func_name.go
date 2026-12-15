//ff:func feature=parse type=util control=sequence
//ff:what 구문 트리 순서대로 측정한 메서드명 또는 일반 함수명을 꺼낸다
package source

import "go/ast"

func funcName(fd *ast.FuncDecl, methods []string) (string, []string) {
	if fd.Recv != nil {
		return methods[0], methods[1:]
	}
	if fd.Name.Name == "init" {
		return "", methods
	}
	return fd.Name.Name, methods
}
