//ff:type feature=parse type=model
//ff:what 선별한 스냅샷과 각 스냅샷의 점수
package source

type selection struct {
	files    []*snapshot
	scores   map[int]float64
	provider textProvider
	prompt   string
}
