//ff:func feature=parse type=util control=sequence
//ff:what SourceFile의 어노테이션이 지정된 feature 값을 가지는지 판별
package source

func hasFeature(sf *snapshot, feature string) bool {
	ann := sf.Annotation
	if ann == nil {
		return false
	}
	return ann.Func["feature"] == feature || ann.Type["feature"] == feature
}
