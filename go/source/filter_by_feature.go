//ff:func feature=parse type=util control=iteration dimension=1
//ff:what feature별 func 필터링 — 어노테이션의 feature 값으로 선별
package source

// FilterByFeature returns func names whose //ff:func or //ff:type annotation control=iteration dimension=1
// has the given feature value.
func FilterByFeature(files []*snapshot, feature string) []string {
	var result []string
	for _, sf := range files {
		if !hasFeature(sf, feature) {
			continue
		}
		for _, name := range sf.Funcs {
			result = append(result, qualifiedName(sf.Package, name))
		}
	}
	return result
}
