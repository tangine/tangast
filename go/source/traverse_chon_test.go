//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestTraverseChon
package source

import "testing"

func TestTraverseChon(t *testing.T) {
	g := buildTestGraph()

	// maxChon=1: only direct calls/called-by, no 2-depth relations
	r1 := traverseChon(g, "testdata.HelperA", 1)
	for _, r := range r1 {
		if r.Chon != 1 {
			t.Errorf("maxChon=1 produced chon=%d (%s)", r.Chon, r.Name)
		}
	}

	// maxChon=3: peer-calls relation reachable from Leaf
	// Leaf <- HelperA; HelperA siblings = HelperB; HelperB children = none,
	// so use Caller as start to reach chon=3 caller-peer/peer-calls.
	r3 := traverseChon(g, "testdata.Leaf", 3)
	maxChon := 0
	for _, r := range r3 {
		if r.Chon > maxChon {
			maxChon = r.Chon
		}
	}
	if maxChon < 1 {
		t.Errorf("expected relations at maxChon=3, got none")
	}

	// Start from HelperB so its sibling (HelperA) has a child (Leaf):
	// exercises the nephews expandThrough callback (peer-calls, chon=3).
	rb := traverseChon(g, "testdata.HelperB", 3)
	hasNephew := false
	for _, r := range rb {
		if r.Name == "testdata.Leaf" && r.Chon == 3 && r.Rel == "peer-calls" {
			hasNephew = true
		}
	}
	if !hasNephew {
		t.Errorf("missing chon=3 peer-calls nephew: testdata.Leaf in %v", rb)
	}
}
