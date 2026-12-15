//ff:type feature=parse type=model
//ff:what 원본과 태그 측정값
package source

import "github.com/toulminhq/tangoast/go"

type snapshot struct {
	*tangoast.File
	Annotation *annotation
	prefix     string
}
