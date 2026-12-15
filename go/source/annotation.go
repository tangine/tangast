//ff:type feature=parse type=model
//ff:what 파싱된 어노테이션 메타데이터를 담는 구조체
package source

// annotation holds parsed annotation metadata from a Go source file.
type annotation struct {
	Func    map[string]string // key-value pairs from function (e.g. feature=validate type=rule)
	Type    map[string]string // key-value pairs from type (e.g. feature=validate type=model)
	What    string            // what this func/type does (required)
	Why     string            // why it was designed this way (optional)
	Checked map[string]string // LLM verification signature (llm=model hash=xxx)
}
