package tests

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestOriginalVectors(t *testing.T) {
	path := os.Getenv("VECTORS")
	if path == "" {
		t.Skip("run bash review/upstream.sh ../mygo")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := bufio.NewReader(f)
	for j := 0; j < 10000; j++ {
		var n, i, a int64
		var h, g, v float32
		var y, top, off, offset, total, view float64
		if _, err := fmt.Fscan(r, &n, &h, &g, &v, &y, &i, &top, &a, &off, &offset, &total, &view); err != nil {
			t.Fatal(j, err)
		}
		if FallbackFixedRowAt(n, h, g, y) != i || FallbackFixedTop(i, h, g) != top || FallbackFixedTotal(n, h, g) != total || FallbackFixedMoveTo(n, h, g, y) != (AnchorPlace{a, off}) || FallbackFixedBar(n, h, g, v, a, off) != (BarMetrics{offset, total, view}) {
			t.Fatalf("vector %d n=%d height=%g gap=%g y=%g", j, n, h, g, y)
		}
	}
	t.Log("10,000 original MyGo vectors matched across five functions")
}
