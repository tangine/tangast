//ff:func feature=parse type=util control=iteration dimension=1
//ff:what SourceFile 어노테이션에서 key=value AND 매칭 필터
package source

// filterSearch keeps SourceFiles whose annotation matches all key=value pairs (AND).
func filterSearch(files []*snapshot, query map[string]string) []*snapshot {
	var kept []*snapshot
	for _, sf := range files {
		ann := sf.Annotation
		if ann == nil {
			continue
		}
		if matchAnnotation(ann, query) {
			kept = append(kept, sf)
		}
	}
	return kept
}
