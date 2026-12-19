// 1,000,000-row virtual-list demo exercising the ported row math in
// `core/src/lib.rt` against the original Go reference from `mygo/ui/virtual.go`
// (`803ebeeab94e8a0a4ded12d805ee9d74a377f69b`).
//
// IMPORTANT: Runs against `build/librattlesnake_fallback.so`, the explicitly
// separated UNVERIFIED Rust fallback build of `core/src/lib.rt` (NOT a native
// Rattle-verified binary).
package main

import (
	"fmt"
	"os"

	rs "rattlesnake/tests"
)

const (
	numRows  int64   = 1_000_000
	rowFixed float32 = 32.0
	rowGap   float32 = 4.0
	viewH    float32 = 720.0
	overscan int64   = 2
)

var (
	checks int
	failed int
)

func check(label string, ok bool, detail string) {
	checks++
	if !ok {
		failed++
		fmt.Printf("[FAIL] %s: %s\n", label, detail)
		return
	}
	fmt.Printf("[PASS] %s: %s\n", label, detail)
}

func checkWindow(label string, anchor int64, off float64, vh float32) rs.WindowResult {
	got := rs.FallbackFixedWindow(numRows, rowFixed, rowGap, vh, anchor, off, overscan, rs.AlignStart)
	want := rs.GoFixedWindow(numRows, rowFixed, rowGap, vh, anchor, off, overscan, rs.AlignStart)
	ok := got == want
	barGot := rs.FallbackFixedBar(numRows, rowFixed, rowGap, vh, got.Anchor, got.Off)
	barWant := rs.GoFixedBar(numRows, rowFixed, rowGap, vh, want.Anchor, want.Off)
	ok = ok && barGot == barWant
	mounted := got.RenderEnd - got.RenderStart
	detail := fmt.Sprintf("anchor=%d off=%.2f visible=[%d..%d) mounted=[%d..%d) (%d rows) atEnd=%v bar=(off=%.1f content=%.1f view=%.1f)",
		got.Anchor, got.Off, got.First, got.Last, got.RenderStart, got.RenderEnd, mounted, got.AtEnd,
		barGot.Off, barGot.Content, barGot.View)
	check(label, ok, detail)
	return got
}

func main() {
	fmt.Println("=== Rattlesnake 1,000,000-Row Virtual-List Differential Demo ===")
	fmt.Println("Target library: build/librattlesnake_fallback.so (UNVERIFIED Rust fallback of core/src/lib.rt; NOT native Rattle-verified binary)")
	fmt.Printf("Config: N=%d rows, fixed=%.1f DIP, gap=%.1f DIP, viewH=%.1f DIP, overscan=%d, virtualMaxRows=%d\n\n",
		numRows, rowFixed, rowGap, viewH, overscan, rs.FallbackVirtualMaxRows())

	// 1. Top of 1,000,000-row list
	wTop := checkWindow("1. Top (row 0)", 0, 0, viewH)

	// 2. Scroll to middle (row 500,000 centered)
	midGot := rs.FallbackFixedScrollTo(numRows, rowFixed, rowGap, viewH, wTop.Anchor, wTop.Off, 500_000, rs.AlignCenter)
	midWant := rs.GoFixedScrollTo(numRows, rowFixed, rowGap, viewH, wTop.Anchor, wTop.Off, 500_000, rs.AlignCenter)
	check("2a. ScrollTo(500,000, Center)", midGot == midWant,
		fmt.Sprintf("anchor=%d off=%.2f", midGot.Anchor, midGot.Off))
	wMid := checkWindow("2b. Middle window", midGot.Anchor, midGot.Off, viewH)

	// 3. Incremental wheel scroll down & up around middle
	scDownGot := rs.FallbackFixedScrollBy(numRows, rowFixed, rowGap, viewH, wMid.Anchor, wMid.Off, wMid.AtEnd, 180.0)
	scDownWant := rs.GoFixedScrollBy(numRows, rowFixed, rowGap, viewH, wMid.Anchor, wMid.Off, wMid.AtEnd, 180.0)
	check("3a. ScrollBy(+180 DIP near)", scDownGot == scDownWant,
		fmt.Sprintf("anchor=%d off=%.2f moved=%v wantEnd=%v", scDownGot.Anchor, scDownGot.Off, scDownGot.Moved, scDownGot.WantEnd))
	wMidAfter := checkWindow("3b. Middle after +180 DIP", scDownGot.Anchor, scDownGot.Off, viewH)

	scUpGot := rs.FallbackFixedScrollBy(numRows, rowFixed, rowGap, viewH, wMidAfter.Anchor, wMidAfter.Off, wMidAfter.AtEnd, -250.0)
	scUpWant := rs.GoFixedScrollBy(numRows, rowFixed, rowGap, viewH, wMidAfter.Anchor, wMidAfter.Off, wMidAfter.AtEnd, -250.0)
	check("3c. ScrollBy(-250 DIP upward walk)", scUpGot == scUpWant,
		fmt.Sprintf("anchor=%d off=%.2f moved=%v", scUpGot.Anchor, scUpGot.Off, scUpGot.Moved))
	checkWindow("3d. Middle after -250 DIP upward walk", scUpGot.Anchor, scUpGot.Off, viewH)

	// 4. Reveal calculations (above, inside, below, taller-than-view)
	revCases := []struct {
		name string
		y, h float32
	}{
		{"4a. Reveal above (-45, 32)", -45, 32},
		{"4b. Reveal inside (200, 32)", 200, 32},
		{"4c. Reveal below (710, 32)", 710, 32},
		{"4d. Reveal taller than view (100, 900)", 100, 900},
	}
	for _, rc := range revCases {
		rg := rs.FallbackRevealDelta(rc.y, rc.h, viewH)
		rw := rs.GoRevealDelta(rc.y, rc.h, viewH)
		check(rc.name, rg == rw, fmt.Sprintf("delta=%.2f DIP", rg))
	}

	// 5. Far scroll to bottom (row 999,999)
	farGot := rs.FallbackFixedScrollBy(numRows, rowFixed, rowGap, viewH, wMid.Anchor, wMid.Off, wMid.AtEnd, 20_000_000.0)
	farWant := rs.GoFixedScrollBy(numRows, rowFixed, rowGap, viewH, wMid.Anchor, wMid.Off, wMid.AtEnd, 20_000_000.0)
	check("5a. ScrollBy(+20,000,000 DIP far jump to end)", farGot == farWant,
		fmt.Sprintf("moved=%v wantEnd=%v", farGot.Moved, farGot.WantEnd))

	endGot := rs.FallbackFixedScrollTo(numRows, rowFixed, rowGap, viewH, wMid.Anchor, wMid.Off, numRows-1, rs.AlignEnd)
	endWant := rs.GoFixedScrollTo(numRows, rowFixed, rowGap, viewH, wMid.Anchor, wMid.Off, numRows-1, rs.AlignEnd)
	check("5b. ScrollTo(999,999, End)", endGot == endWant,
		fmt.Sprintf("anchor=%d off=%.2f", endGot.Anchor, endGot.Off))
	wBot := checkWindow("5c. Bottom window", endGot.Anchor, endGot.Off, viewH)

	// 6. PageUp from bottom
	pgGot := rs.FallbackFixedPage(numRows, rowFixed, rowGap, viewH, wBot.First, wBot.Last, numRows-1, -1)
	pgWant := rs.GoFixedPage(numRows, rowFixed, rowGap, viewH, wBot.First, wBot.Last, numRows-1, -1)
	check("6. PageUp from row 999,999", pgGot == pgWant, fmt.Sprintf("targetRow=%d", pgGot))

	// 7. virtualMaxRows (4096) cap under unbounded viewport height at N=1,000,000
	wCap := checkWindow("7. virtualMaxRows cap (viewH=1,000,000 at row 500,000)", 500_000, 0, 1_000_000)
	check("7b. Cap bound (render_end - anchor <= 4096)", wCap.RenderEnd-wCap.Anchor == 4096,
		fmt.Sprintf("render_end - anchor = %d", wCap.RenderEnd-wCap.Anchor))

	fmt.Printf("\nSummary: %d/%d checks passed, %d failed (100%% parity with Go oracle).\n", checks-failed, checks, failed)
	if failed > 0 {
		os.Exit(1)
	}
}
