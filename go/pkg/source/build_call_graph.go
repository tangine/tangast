//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 파일별 호출 정보를 양방향 그래프에 수집한다
package source

func buildCallGraph(files []*snapshot, modulePath string, functions map[string]map[string]string) *callGraph {
	g := &callGraph{Children: map[string][]string{}, Parents: map[string][]string{}}
	for _, sf := range files {
		if !sf.IsTest {
			extractCallsForFile(g, sf, modulePath, functions[sf.Package])
		}
	}
	return g
}
