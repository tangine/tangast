//ff:func feature=parse type=util control=sequence
//ff:what 파싱된 첫 일반 함수의 서명과 본문을 원본에서 잘라낸다
package source

import "github.com/toulminhq/tangoast/go"

func extractFuncSource(f *tangoast.File) []byte {
	if f == nil {
		return nil
	}
	fd := firstFunc(f.Syntax)
	if fd == nil {
		return nil
	}
	return f.Source[f.Positions.Position(fd.Pos()).Offset:f.Positions.Position(fd.End()).Offset]
}
