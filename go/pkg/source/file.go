//ff:func feature=parse type=util control=sequence
//ff:what fileFacts — 파일 판정에 쓰는 언어 공통 측정값을 파일 맥락에 담는다
package source

import (
	"go/ast"
	"strconv"
)

func fileFacts(sf *snapshot, src []byte) map[string]any {
	ctx := map[string]any{}
	ctx["lang"] = "go"
	funcs, types, methods, vars := sf.Funcs, sf.Types, sf.Methods, sf.Vars
	ctx["funcs"] = funcs
	ctx["types"] = types
	ctx["methods"] = methods
	ctx["vars"] = vars
	ctx["init"] = sf.HasInit
	named := len(funcs) + len(types)
	declared := named + len(methods)
	ctx["companion-count"] = declared + len(vars)
	if sf.HasInit {
		declared++
	}
	ctx["declarations"] = declared

	ann := sf.Annotation
	ctx["annotated"] = ann != nil
	if ann == nil {
		ann = &annotation{}
	}
	ctx["func-annotation"] = ann.Func
	ctx["type-annotation"] = ann.Type
	ctx["what"] = ann.What
	ctx["control"] = ann.Func["control"]
	dim := ann.Func["dimension"]
	n, err := strconv.Atoi(dim)
	if err != nil {
		n = 0
	}
	ctx["dimension"] = dim
	ctx["dimension-number"] = n
	ctx["depth"] = sf.MaxDepth
	ctx["depth-gap"] = sf.MaxDepth - n

	first, last := annotationPositions(sf, src)
	ctx["first-code"] = first
	ctx["last-annotation"] = last
	saved := ann.Checked["hash"]
	ctx["saved-hash"] = saved
	var stmts []ast.Stmt
	if fd := firstFunc(sf.Syntax); fd != nil {
		stmts = fd.Body.List
	}
	ctx["actual"] = detectFromBody(stmts)
	ctx["has-switch"] = containsSwitch(stmts)
	ctx["has-loop"] = containsLoop(stmts)
	digest, available := bodyHash(sf)
	ctx["current-hash"] = digest
	ctx["hash-available"] = available
	return ctx
}
