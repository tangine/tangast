//ff:func feature=parse type=util control=selection
//ff:what //ff: key-value 쌍을 Annotation 구조체에 적용
package source

// ApplyAnnotationLine applies a parsed //ff: key-value pair to an Annotation.
func ApplyAnnotationLine(ann *Annotation, key, value string) {
	switch key {
	case "func":
		ann.Func = ParseFuncPairs(value)
	case "type":
		ann.Type = ParseFuncPairs(value)
	case "what":
		ann.What = value
	case "why":
		ann.Why = value
	case "checked":
		ann.Checked = ParseFuncPairs(value)
	}
}
