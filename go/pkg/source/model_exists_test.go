//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 모델 조회 실패와 빈 목록을 구분한다
package source

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModelExists(t *testing.T) {
	for _, tc := range []struct {
		status       int
		body         string
		want, failed bool
	}{
		{200, `{"models":[{"name":"demo:latest"}]}`, true, false},
		{200, `{"models":[]}`, false, false},
		{200, `{}`, false, true},
		{503, `{"models":[]}`, false, true},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); w.Write([]byte(tc.body)) }))
		got, err := modelExists(s.URL, "demo")
		s.Close()
		if got != tc.want || (err != nil) != tc.failed {
			t.Fatal(tc, got, err)
		}
	}
}
