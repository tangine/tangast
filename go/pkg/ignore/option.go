//ff:type feature=parse type=util
//ff:what Parse와 ReadFile의 선택 (FoldCase 대소문자 무시, TrimBOM 첫머리 BOM 제거). 주지 않으면 git과 같게 판정한다
package ignore

// Option changes how Parse and ReadFile compile an ignore file. Without
// options the patterns are case-sensitive and a leading byte order mark is part
// of the first line.
type Option int

const (
	// FoldCase matches letters without regard to case, in literals, ranges
	// and character classes alike: "[[:upper:]]" also matches "a", and "[!a]"
	// matches neither "a" nor "A".
	FoldCase Option = iota + 1
	// TrimBOM drops one UTF-8 byte order mark at the start of the text.
	TrimBOM
)
