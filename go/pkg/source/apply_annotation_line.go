//ff:func feature=parse type=util control=selection
//ff:what annotation key-value 쌍을 annotation 구조체에 적용
package source

// applyAnnotationLine applies a parsed annotation key-value pair to an annotation.
func applyAnnotationLine(ann *annotation, key, value string) {
	switch key {
	case "func":
		ann.Func = parseFuncPairs(value)
	case "type":
		ann.Type = parseFuncPairs(value)
	case "what":
		ann.What = value
	case "why":
		ann.Why = value
	case "checked":
		ann.Checked = parseFuncPairs(value)
	}
}
