//ff:func feature=parse type=util control=sequence
//ff:what 검토 대상과 동일한 함수 본문의 SHA-256 앞 네 바이트를 반환한다
package source

import (
	"crypto/sha256"
	"fmt"
)

func bodyHash(f *snapshot) (string, bool) {
	src := extractFuncSource(f.File)
	if src == nil {
		return "", false
	}
	h := sha256.Sum256(src)
	return fmt.Sprintf("%x", h[:4]), true
}
