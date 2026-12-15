//ff:func feature=parse type=util control=sequence
//ff:what test: fakeProvider.Generate — returns the canned response and error
package source

func (f fakeProvider) Generate(prompt string) (string, error) {
	return f.response, f.err
}
