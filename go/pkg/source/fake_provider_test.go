//ff:type feature=parse type=util
//ff:what test: fakeProvider — a stub textProvider returning a canned response/error
package source

type fakeProvider struct {
	response string
	err      error
}
