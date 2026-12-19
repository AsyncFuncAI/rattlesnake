package tests

import "testing"

func TestDeferredTravel(t *testing.T) {
	a := FallbackFixedWindow(1000000, 24, 2, 260, 10000, -130000, 2, 0)
	if a != GoFixedWindow(1000000, 24, 2, 260, 10000, -130000, 2, 0) || a.UpLeft != 23504 {
		t.Fatal(a)
	}
	b := FallbackFixedWindow(1000000, 24, 2, 260, a.Anchor, a.Off-a.UpLeft, 2, 0)
	if b.Anchor != 5000 || b.UpLeft != 0 {
		t.Fatal(b)
	}
}
