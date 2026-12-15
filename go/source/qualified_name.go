//ff:func feature=parse type=util control=sequence
//ff:what 패키지명과 함수명을 결합하여 qualified name(pkg.FuncName) 생성
package source

func qualifiedName(pkg, name string) string {
	return pkg + "." + name
}
