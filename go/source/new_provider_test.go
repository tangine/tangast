//ff:func feature=parse type=util control=sequence
//ff:what test: TestNewProvider
package source

import "testing"

func TestNewProvider(t *testing.T) {
	p, err := newProvider("ollama", "http://localhost:11434", "llama3")
	if err != nil {
		t.Fatalf("ollama: unexpected error %v", err)
	}
	op, ok := p.(*ollamaProvider)
	if !ok {
		t.Fatalf("expected *ollamaProvider, got %T", p)
	}
	if op.Endpoint != "http://localhost:11434" || op.Model != "llama3" {
		t.Errorf("provider fields not set: %+v", op)
	}

	if _, err := newProvider("bogus", "", ""); err == nil {
		t.Error("expected error for unsupported provider")
	}
}
