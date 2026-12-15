//ff:func feature=parse type=util control=iteration dimension=1
//ff:what annotationPositions — 주석과 코드의 상대 순서를 확인할 수 있도록 첫 코드와 마지막 어노테이션 줄 번호를 구한다
package source

import (
	"bufio"
	"bytes"

	"math"
	"strings"
)

// Lines are one-based. Missing code sorts after all annotations and
// missing annotations sort before the first code line.
func annotationPositions(sf *snapshot, src []byte) (int, int) {
	prefix := sf.prefix
	first, last, line := math.MaxInt, 0, 0
	s := bufio.NewScanner(bytes.NewReader(src))
	for s.Scan() {
		line++
		text := strings.TrimSpace(s.Text())
		if strings.HasPrefix(text, prefix) {
			last = line
			continue
		}
		if first == math.MaxInt && (strings.HasPrefix(text, "func ") || strings.HasPrefix(text, "type ") || strings.HasPrefix(text, "var ")) {
			first = line
		}
	}
	return first, last
}
