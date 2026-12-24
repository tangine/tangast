//ff:func feature=parse type=util control=sequence
//ff:what test: TestVerifyWhat
package source

import (
	"errors"
	"testing"
)

func TestVerifyWhat(t *testing.T) {
	// success → parsed score
	got, err := verifyWhat(fakeProvider{response: "0.9"}, "what", "body")
	if err != nil || got != 0.9 {
		t.Errorf("success: got %f, %v; want 0.9, nil", got, err)
	}

	// provider error propagates
	if _, err := verifyWhat(fakeProvider{err: errors.New("boom")}, "w", "b"); err == nil {
		t.Error("expected error from provider")
	}

	// unparsable response → parseScore error
	if _, err := verifyWhat(fakeProvider{response: "nan-ish"}, "w", "b"); err == nil {
		t.Error("expected error from parseScore")
	}
}
