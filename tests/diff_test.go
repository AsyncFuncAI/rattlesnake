package tests

import (
	"math"
	"math/rand/v2"
	"testing"
)

// All tests in this file run against `build/librattlesnake_fallback.so`, the
// UNVERIFIED Rust fallback build of `core/src/lib.rt` (NOT a native
// Rattle-verified binary), comparing it differentially against the original Go
// virtual-list row math from `mygo/ui/virtual.go`
// (`803ebeeab94e8a0a4ded12d805ee9d74a377f69b`).

func floatEqual(a, b float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return a == b
}

func TestConstantsAndClamps(t *testing.T) {
	if got := FallbackVirtualOverscan(); got != GoVirtualOverscan {
		t.Fatalf("rs_virtual_overscan = %d, want %d", got, GoVirtualOverscan)
	}
	if got := FallbackVirtualMaxRows(); got != GoVirtualMaxRows {
		t.Fatalf("rs_virtual_max_rows = %d, want %d", got, GoVirtualMaxRows)
	}

	clampOverscanCases := [][2]uint64{
		{0, 0}, {0, 2}, {1, 2}, {2, 2}, {3, 2},
		{10, 0}, {10, 5}, {10, 10}, {10, 100},
		{1_000_000, 2}, {1_000_000, 4096},
	}
	for _, tc := range clampOverscanCases {
		got := FallbackClampOverscanStart(tc[0], tc[1])
		want := GoClampOverscanStart(tc[0], tc[1])
		if got != want {
			t.Errorf("clamp_overscan_start(%d, %d) = %d, want %d", tc[0], tc[1], got, want)
		}
		if got > tc[0] {
			t.Errorf("contract violation: clamp_overscan_start(%d, %d) = %d > anchor", tc[0], tc[1], got)
		}
	}

	clampWindowCases := [][2]uint64{
		{0, 0}, {0, 1}, {1, 0}, {1, 1},
		{0, 4095}, {0, 4096}, {0, 4097}, {0, 1_000_000},
		{500_000, 1_000_000}, {995_904, 1_000_000}, {995_905, 1_000_000},
		{999_999, 1_000_000}, {1_000_000, 1_000_000}, {1_000_005, 1_000_000},
	}
	for _, tc := range clampWindowCases {
		got := FallbackClampWindowEnd(tc[0], tc[1])
		want := GoClampWindowEnd(tc[0], tc[1])
		if got != want {
			t.Errorf("clamp_window_end(%d, %d) = %d, want %d", tc[0], tc[1], got, want)
		}
		if got > tc[1] {
			t.Errorf("contract violation: clamp_window_end(%d, %d) = %d > n", tc[0], tc[1], got)
		}
		if tc[0] <= tc[1] && got-tc[0] > uint64(GoVirtualMaxRows) {
			t.Errorf("contract violation: clamp_window_end(%d, %d) - anchor = %d > 4096", tc[0], tc[1], got-tc[0])
		}
	}
}

func TestGeometryEdgeCases(t *testing.T) {
	ns := []int64{-5, 0, 1, 2, 10, 4096, 4097, 1_000_000}
	fixeds := []float32{0.5, 1, 24, 28.5, 32, 100}
	gaps := []float32{0, 1, 1.5, 4, 8}
	ys := []float64{-1000, -0.001, 0, 0.5, 24, 27.999, 28, 30, 1000, 1e7, 1e9}

	for _, n := range ns {
		for _, fixed := range fixeds {
			for _, gap := range gaps {
				if got, want := FallbackFixedTotal(n, fixed, gap), GoFixedTotal(n, fixed, gap); !floatEqual(got, want) {
					t.Fatalf("fixed_total(%d, %v, %v) = %v, want %v", n, fixed, gap, got, want)
				}
				for _, idx := range []int64{0, 1, max(0, n-1), n} {
					if got, want := FallbackFixedTop(idx, fixed, gap), GoFixedTop(idx, fixed, gap); !floatEqual(got, want) {
						t.Fatalf("fixed_top(%d, %v, %v) = %v, want %v", idx, fixed, gap, got, want)
					}
				}
				for _, y := range ys {
					if got, want := FallbackFixedRowAt(n, fixed, gap, y), GoFixedRowAt(n, fixed, gap, y); got != want {
						t.Fatalf("fixed_row_at(%d, %v, %v, %v) = %d, want %d", n, fixed, gap, y, got, want)
					}
					gotM := FallbackFixedMoveTo(n, fixed, gap, y)
					wantM := GoFixedMoveTo(n, fixed, gap, y)
					if gotM.Anchor != wantM.Anchor || !floatEqual(gotM.Off, wantM.Off) {
						t.Fatalf("fixed_move_to(%d, %v, %v, %v) = %+v, want %+v", n, fixed, gap, y, gotM, wantM)
					}
				}
			}
		}
	}
}

func TestScrollbarEdgeCases(t *testing.T) {
	cases := []struct {
		n      int64
		fixed  float32
		gap    float32
		viewH  float32
		anchor int64
		off    float64
	}{
		{0, 32, 0, 600, 0, 0},
		{0, 32, 4, 0, 0, 0},
		{0, 32, 4, -50, 0, -10},
		{1, 32, 4, 600, 0, 0},
		{1, 32, 4, 10, 0, 22},
		{100, 28.5, 1.5, 400, 0, -15},
		{100, 28.5, 1.5, 400, 99, 50},
		{1_000_000, 32, 4, 720, 0, 0},
		{1_000_000, 32, 4, 720, 500_000, 12.25},
		{1_000_000, 32, 4, 720, 999_980, 0},
	}
	for _, tc := range cases {
		got := FallbackFixedBar(tc.n, tc.fixed, tc.gap, tc.viewH, tc.anchor, tc.off)
		want := GoFixedBar(tc.n, tc.fixed, tc.gap, tc.viewH, tc.anchor, tc.off)
		if !floatEqual(got.Off, want.Off) || !floatEqual(got.Content, want.Content) || !floatEqual(got.View, want.View) {
			t.Errorf("fixed_bar(%+v) = %+v, want %+v", tc, got, want)
		}
	}
}

func TestRevealEdgeCases(t *testing.T) {
	cases := [][3]float32{
		// Above viewport
		{-50, 20, 400},
		{-0.5, 20, 400},
		{-10, 500, 400},
		// Inside viewport
		{0, 20, 400},
		{0, 400, 400},
		{100, 50, 400},
		{380, 20, 400},
		// Below viewport
		{390, 20, 400},
		{400, 20, 400},
		{500, 20, 400},
		// Element taller than viewport (y+h-viewH > y => clamps to y)
		{50, 600, 400},
		{0, 600, 400},
		// Zero / negative viewport height
		{0, 20, 0},
		{10, 20, 0},
		{-10, 20, 0},
		{10, 20, -100},
		{-10, 20, -100},
	}
	for _, tc := range cases {
		got := FallbackRevealDelta(tc[0], tc[1], tc[2])
		want := GoRevealDelta(tc[0], tc[1], tc[2])
		if !floatEqual(got, want) {
			t.Errorf("reveal_delta(%v, %v, %v) = %v, want %v", tc[0], tc[1], tc[2], got, want)
		}
	}
}

func TestFollowPlaceEdgeCases(t *testing.T) {
	justifies := []uint8{AlignAuto, AlignStart, AlignCenter, AlignEnd}
	contents := []float64{0, 100, 400, 800, 36_000_000}
	views := []float64{-10, 0, 400, 600}
	for _, j := range justifies {
		for _, c := range contents {
			for _, v := range views {
				got := FallbackFollowPlace(j, c, v)
				want := GoFollowPlace(j, c, v)
				if !floatEqual(got, want) {
					t.Errorf("follow_place(%d, %v, %v) = %v, want %v", j, c, v, got, want)
				}
			}
		}
	}
}

func TestScrollByEdgeCases(t *testing.T) {
	cases := []struct {
		name   string
		n      int64
		fixed  float32
		gap    float32
		viewH  float32
		anchor int64
		off    float64
		atEnd  bool
		dy     float64
	}{
		{"zero_rows", 0, 32, 4, 600, 0, 0, false, 100},
		{"dy_zero", 100, 32, 4, 600, 10, 5, false, 0},
		{"at_top_scroll_up", 100, 32, 4, 600, 0, 0, false, -50},
		{"at_top_neg_off_up", 100, 32, 4, 600, 0, -5, false, -10},
		{"at_end_scroll_down", 100, 32, 4, 600, 83, 0, true, 50},
		{"at_end_scroll_up", 100, 32, 4, 600, 83, 0, true, -50},
		{"near_down_cross_rows", 100, 32, 4, 600, 10, 10, false, 100},
		{"near_up_from_anchor_gt0", 100, 32, 4, 600, 10, 10, false, -50},
		{"near_up_clamped_at_0", 100, 32, 4, 600, 0, 10, false, -50},
		{"far_down_middle", 1000, 32, 4, 200, 0, 0, false, 5000},
		{"far_down_to_end_snap", 100, 32, 4, 200, 0, 0, false, 10000},
		{"far_up_past_top", 1000, 32, 4, 200, 50, 0, false, -10000},
		{"zero_viewport", 100, 32, 4, 0, 10, 0, false, 40},
		{"neg_viewport", 100, 32, 4, -50, 10, 0, false, 40},
		{"single_row_scroll", 1, 32, 0, 10, 0, 0, false, 5},
		{"million_far_jump", 1_000_000, 32, 4, 720, 0, 0, false, 18_000_000},
		{"million_far_end", 1_000_000, 32, 4, 720, 0, 0, false, 40_000_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FallbackFixedScrollBy(tc.n, tc.fixed, tc.gap, tc.viewH, tc.anchor, tc.off, tc.atEnd, tc.dy)
			want := GoFixedScrollBy(tc.n, tc.fixed, tc.gap, tc.viewH, tc.anchor, tc.off, tc.atEnd, tc.dy)
			if got.Anchor != want.Anchor || !floatEqual(got.Off, want.Off) || got.Moved != want.Moved || got.WantEnd != want.WantEnd {
				t.Errorf("fixed_scroll_by = %+v, want %+v", got, want)
			}
		})
	}
}

func TestScrollToEdgeCases(t *testing.T) {
	aligns := []uint8{AlignAuto, AlignStart, AlignCenter, AlignEnd}
	cases := []struct {
		n      int64
		fixed  float32
		gap    float32
		viewH  float32
		anchor int64
		off    float64
		target int64
	}{
		{0, 32, 4, 600, 0, 0, 0},
		{10, 32, 4, 600, 0, 0, -1},
		{10, 32, 4, 600, 0, 0, 10},
		{1, 32, 4, 600, 0, 0, 0},
		{1, 32, 4, 10, 0, 0, 0},
		{100, 32, 4, 200, 50, 10, 50},
		{100, 32, 4, 200, 50, 0, 52},
		{100, 32, 4, 200, 50, 0, 20},
		{100, 32, 4, 200, 50, 0, 80},
		{100, 32, 4, 0, 10, 0, 25},
		{100, 32, 4, -50, 10, 0, 25},
		{1_000_000, 32, 4, 720, 0, 0, 500_000},
		{1_000_000, 32, 4, 720, 0, 0, 999_999},
	}
	for _, tc := range cases {
		for _, align := range aligns {
			got := FallbackFixedScrollTo(tc.n, tc.fixed, tc.gap, tc.viewH, tc.anchor, tc.off, tc.target, align)
			want := GoFixedScrollTo(tc.n, tc.fixed, tc.gap, tc.viewH, tc.anchor, tc.off, tc.target, align)
			if got.Anchor != want.Anchor || !floatEqual(got.Off, want.Off) {
				t.Errorf("fixed_scroll_to(%+v, align=%d) = %+v, want %+v", tc, align, got, want)
			}
		}
	}
}

func TestWindowEdgeCases(t *testing.T) {
	cases := []struct {
		name     string
		n        int64
		fixed    float32
		gap      float32
		viewH    float32
		anchor   int64
		off      float64
		overscan int64
		justify  uint8
	}{
		{"zero_rows", 0, 32, 4, 600, 0, 0, 2, AlignStart},
		{"zero_rows_bad_anchor", 0, 32, 4, 600, 10, 50, 2, AlignEnd},
		{"one_row_start", 1, 32, 4, 600, 0, 0, 2, AlignStart},
		{"one_row_center", 1, 32, 4, 600, 0, 0, 2, AlignCenter},
		{"one_row_end", 1, 32, 4, 600, 0, 0, 2, AlignEnd},
		{"neg_anchor_neg_off", 100, 32, 4, 600, -5, -100, 2, AlignStart},
		{"oob_anchor", 100, 32, 4, 600, 500, 20, 2, AlignStart},
		{"upward_walk_neg_off", 100, 32, 4, 600, 20, -150, 2, AlignStart},
		{"upward_walk_capped_4096", 10_000, 10, 0, 600, 5000, -50_000, 2, AlignStart},
		{"zero_viewport", 100, 32, 4, 0, 10, 0, 2, AlignStart},
		{"neg_viewport", 100, 32, 4, -100, 10, 0, 2, AlignStart},
		{"overscan_zero", 100, 32, 4, 200, 10, 0, 0, AlignStart},
		{"overscan_neg", 100, 32, 4, 200, 10, 0, -3, AlignStart},
		{"overscan_large", 100, 32, 4, 200, 5, 0, 50, AlignStart},
		{"bottom_clamp_reanchor", 50, 32, 4, 600, 48, 0, 2, AlignStart},
		{"virtual_max_rows_cap", 10_000, 1, 0, 100_000, 0, 0, 2, AlignStart},
		{"million_rows_max_cap", 1_000_000, 1, 0, 1_000_000, 500_000, 0, 2, AlignStart},
		{"million_rows_middle", 1_000_000, 32, 4, 720, 500_000, 12.5, 2, AlignStart},
		{"million_rows_bottom", 1_000_000, 32, 4, 720, 999_999, 0, 2, AlignStart},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FallbackFixedWindow(tc.n, tc.fixed, tc.gap, tc.viewH, tc.anchor, tc.off, tc.overscan, tc.justify)
			want := GoFixedWindow(tc.n, tc.fixed, tc.gap, tc.viewH, tc.anchor, tc.off, tc.overscan, tc.justify)
			if got.Anchor != want.Anchor ||
				!floatEqual(got.Off, want.Off) ||
				got.First != want.First ||
				got.Last != want.Last ||
				got.RenderStart != want.RenderStart ||
				got.RenderEnd != want.RenderEnd ||
				!floatEqual(got.Lead, want.Lead) ||
				got.AtEnd != want.AtEnd {
				t.Errorf("fixed_window = %+v, want %+v", got, want)
			}
			// Also verify virtualMaxRows invariant directly.
			if got.RenderEnd-got.Anchor > GoVirtualMaxRows {
				t.Errorf("virtualMaxRows cap violated: render_end(%d) - anchor(%d) = %d > %d",
					got.RenderEnd, got.Anchor, got.RenderEnd-got.Anchor, GoVirtualMaxRows)
			}
		})
	}
}

func TestPageEdgeCases(t *testing.T) {
	cases := []struct {
		n     int64
		fixed float32
		gap   float32
		viewH float32
		first int64
		last  int64
		i     int64
		dir   int64
	}{
		{0, 32, 4, 600, 0, 0, 0, 1},
		{0, 32, 4, 600, 0, 0, 0, -1},
		{1, 32, 4, 600, 0, 1, 0, 1},
		{1, 32, 4, 600, 0, 1, 0, -1},
		{100, 32, 4, 360, 10, 20, 12, 1},
		{100, 32, 4, 360, 10, 20, 19, 1},
		{100, 32, 4, 360, 10, 20, 15, -1},
		{100, 32, 4, 360, 10, 20, 10, -1},
		{100, 32, 4, 0, 10, 10, 10, 1},
		{100, 32, 4, 0, 10, 10, 10, -1},
		{100, 500, 0, 200, 10, 11, 10, 1},
		{1_000_000, 32, 4, 720, 500_000, 500_020, 500_019, 1},
		{1_000_000, 32, 4, 720, 500_000, 500_020, 500_000, -1},
	}
	for _, tc := range cases {
		got := FallbackFixedPage(tc.n, tc.fixed, tc.gap, tc.viewH, tc.first, tc.last, tc.i, tc.dir)
		want := GoFixedPage(tc.n, tc.fixed, tc.gap, tc.viewH, tc.first, tc.last, tc.i, tc.dir)
		if got != want {
			t.Errorf("fixed_page(%+v) = %d, want %d", tc, got, want)
		}
	}
}

// TestRandomizedDifferentialProperty runs 5,000 randomized differential trials
// across all 13 behavioral functions (65,000+ differential comparisons) using a
// fixed deterministic seed so results are 100% reproducible.
func TestRandomizedDifferentialProperty(t *testing.T) {
	rng := rand.New(rand.NewPCG(0x524154544c45, 0x534e414b45))
	const trials = 5000

	pickN := func() int64 {
		switch rng.IntN(6) {
		case 0:
			return 0
		case 1:
			return 1
		case 2:
			return int64(rng.IntN(50))
		case 3:
			return int64(rng.IntN(5000))
		case 4:
			return 1_000_000
		default:
			return int64(rng.IntN(200_000))
		}
	}

	for iter := range trials {
		n := pickN()
		fixed := float32(rng.IntN(200)+1) * 0.5
		gap := float32(rng.IntN(25)) * 0.5
		viewH := float32(rng.IntN(1400)-100) * 0.5
		anchor := int64(0)
		if n > 0 {
			anchor = rng.Int64N(n+20) - 5
		} else {
			anchor = rng.Int64N(10) - 2
		}
		off := (rng.Float64() - 0.3) * 400.0
		overscan := int64(rng.IntN(10) - 2)
		justify := uint8(rng.IntN(4))
		align := uint8(rng.IntN(4))
		atEnd := rng.IntN(2) == 1
		y := (rng.Float64() - 0.1) * float64(max(n, 10)) * float64(fixed+gap)
		dy := (rng.Float64() - 0.5) * 8000.0

		// 1. clamp_overscan_start & clamp_window_end
		ua := uint64(max(anchor, 0))
		uo := uint64(max(overscan, 0))
		un := uint64(max(n, 0))
		if got, want := FallbackClampOverscanStart(ua, uo), GoClampOverscanStart(ua, uo); got != want {
			t.Fatalf("trial %d: clamp_overscan_start(%d,%d) = %d, want %d", iter, ua, uo, got, want)
		}
		if got, want := FallbackClampWindowEnd(ua, un), GoClampWindowEnd(ua, un); got != want {
			t.Fatalf("trial %d: clamp_window_end(%d,%d) = %d, want %d", iter, ua, un, got, want)
		}

		// 2. fixed_total
		if got, want := FallbackFixedTotal(n, fixed, gap), GoFixedTotal(n, fixed, gap); !floatEqual(got, want) {
			t.Fatalf("trial %d: fixed_total = %v, want %v", iter, got, want)
		}

		// 3. fixed_top
		if got, want := FallbackFixedTop(max(anchor, 0), fixed, gap), GoFixedTop(max(anchor, 0), fixed, gap); !floatEqual(got, want) {
			t.Fatalf("trial %d: fixed_top = %v, want %v", iter, got, want)
		}

		// 4. fixed_row_at
		if got, want := FallbackFixedRowAt(n, fixed, gap, y), GoFixedRowAt(n, fixed, gap, y); got != want {
			t.Fatalf("trial %d: fixed_row_at(%d,%v,%v,%v) = %d, want %d", iter, n, fixed, gap, y, got, want)
		}

		// 5. fixed_bar
		if got, want := FallbackFixedBar(n, fixed, gap, viewH, anchor, off), GoFixedBar(n, fixed, gap, viewH, anchor, off); !floatEqual(got.Off, want.Off) || !floatEqual(got.Content, want.Content) || !floatEqual(got.View, want.View) {
			t.Fatalf("trial %d: fixed_bar = %+v, want %+v", iter, got, want)
		}

		// 6. fixed_move_to
		if got, want := FallbackFixedMoveTo(n, fixed, gap, y), GoFixedMoveTo(n, fixed, gap, y); got.Anchor != want.Anchor || !floatEqual(got.Off, want.Off) {
			t.Fatalf("trial %d: fixed_move_to = %+v, want %+v", iter, got, want)
		}

		// 7. reveal_delta
		ry := float32(rng.IntN(1200) - 200)
		rh := float32(rng.IntN(800))
		if got, want := FallbackRevealDelta(ry, rh, viewH), GoRevealDelta(ry, rh, viewH); !floatEqual(got, want) {
			t.Fatalf("trial %d: reveal_delta(%v,%v,%v) = %v, want %v", iter, ry, rh, viewH, got, want)
		}

		// 8. follow_place
		fc := rng.Float64() * 2000.0
		fv := (rng.Float64() - 0.1) * 1000.0
		if got, want := FallbackFollowPlace(justify, fc, fv), GoFollowPlace(justify, fc, fv); !floatEqual(got, want) {
			t.Fatalf("trial %d: follow_place = %v, want %v", iter, got, want)
		}

		// 9. fixed_scroll_by
		safeAnchor := max(int64(0), min(anchor, max(n-1, 0)))
		if got, want := FallbackFixedScrollBy(n, fixed, gap, viewH, safeAnchor, off, atEnd, dy), GoFixedScrollBy(n, fixed, gap, viewH, safeAnchor, off, atEnd, dy); got.Anchor != want.Anchor || !floatEqual(got.Off, want.Off) || got.Moved != want.Moved || got.WantEnd != want.WantEnd {
			t.Fatalf("trial %d: fixed_scroll_by = %+v, want %+v", iter, got, want)
		}

		// 10. fixed_scroll_to
		target := int64(0)
		if n > 0 {
			target = rng.Int64N(n+4) - 2
		}
		if got, want := FallbackFixedScrollTo(n, fixed, gap, viewH, safeAnchor, off, target, align), GoFixedScrollTo(n, fixed, gap, viewH, safeAnchor, off, target, align); got.Anchor != want.Anchor || !floatEqual(got.Off, want.Off) {
			t.Fatalf("trial %d: fixed_scroll_to = %+v, want %+v", iter, got, want)
		}

		// 11. fixed_window
		gotW := FallbackFixedWindow(n, fixed, gap, viewH, anchor, off, overscan, justify)
		wantW := GoFixedWindow(n, fixed, gap, viewH, anchor, off, overscan, justify)
		if gotW.Anchor != wantW.Anchor ||
			!floatEqual(gotW.Off, wantW.Off) ||
			gotW.First != wantW.First ||
			gotW.Last != wantW.Last ||
			gotW.RenderStart != wantW.RenderStart ||
			gotW.RenderEnd != wantW.RenderEnd ||
			!floatEqual(gotW.Lead, wantW.Lead) ||
			gotW.AtEnd != wantW.AtEnd {
			t.Fatalf("trial %d: fixed_window(n=%d,fixed=%v,gap=%v,viewH=%v,anchor=%d,off=%v,overscan=%d,justify=%d) = %+v, want %+v",
				iter, n, fixed, gap, viewH, anchor, off, overscan, justify, gotW, wantW)
		}

		// 12. fixed_page
		dir := int64(1)
		if rng.IntN(2) == 0 {
			dir = -1
		}
		pageIdx := safeAnchor
		if got, want := FallbackFixedPage(n, fixed, gap, viewH, gotW.First, gotW.Last, pageIdx, dir), GoFixedPage(n, fixed, gap, viewH, wantW.First, wantW.Last, pageIdx, dir); got != want {
			t.Fatalf("trial %d: fixed_page = %d, want %d", iter, got, want)
		}
	}
}
