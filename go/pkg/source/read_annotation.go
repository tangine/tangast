//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 입력 스트림의 첫 어노테이션 묶음을 파싱한다
package source

import (
	"bufio"

	"io"
	"strings"
)

func readAnnotation(f io.Reader, prefix string) (*annotation, error) {
	ann := &annotation{
		Func:    make(map[string]string),
		Type:    make(map[string]string),
		Checked: make(map[string]string),
	}
	found := false
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if !strings.HasPrefix(line, prefix) && (found || !isSkippableLine(line)) {
			break
		}
		if !strings.HasPrefix(line, prefix) {
			continue
		}

		found = true
		rest := line[len(prefix):]
		spaceIdx := strings.IndexByte(rest, ' ')
		if spaceIdx == -1 {
			continue
		}
		applyAnnotationLine(ann, rest[:spaceIdx], strings.TrimSpace(rest[spaceIdx+1:]))
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}
	return ann, nil
}
