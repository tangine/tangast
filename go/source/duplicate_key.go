//ff:func feature=parse type=util control=iteration dimension=1
//ff:what Go YAML 디코더가 거절한 원문에 중복 키가 있는지 조사한다
package source

func duplicateKey(raw string) bool {
	for _, row := range bookKeys(raw) {
		if row["occurrence"].(int) > 1 {
			return true
		}
	}
	return false
}
