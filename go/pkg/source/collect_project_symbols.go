//ff:func feature=parse type=util control=iteration dimension=2
//ff:what 패키지별 호출 후보로 사용할 최상위 함수 이름을 수집한다
package source

func collectProjectSymbols(files []*snapshot) map[string]map[string]string {
	byPkg := make(map[string]map[string]string)
	for _, sf := range files {
		if sf.IsTest {
			continue
		}
		if byPkg[sf.Package] == nil {
			byPkg[sf.Package] = make(map[string]string)
		}
		for _, name := range sf.Funcs {
			byPkg[sf.Package][name] = sf.Package
		}
	}
	return byPkg
}
