//ff:type feature=parse type=model
//ff:what 원본과 태그 측정값
package source

import "github.com/tangine/tangast/go/pkg/tangast"

type snapshot struct {
	*tangast.File
	Annotation *annotation
	prefix     string
}
