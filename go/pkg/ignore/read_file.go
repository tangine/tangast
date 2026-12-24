//ff:func feature=parse type=util control=sequence
//ff:what ignore 파일을 읽어 Matcher로 컴파일 (파일이 없으면 아무것도 맞추지 않는 Matcher)
package ignore

import "os"

// ReadFile reads and compiles the ignore file at path. A missing file is not
// an error: it yields a Matcher that matches nothing.
func ReadFile(path string, options ...Option) (*Matcher, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &Matcher{}, nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(string(data), options...), nil
}
