// Package tests provides differential tests comparing MyGo's original Go
// virtual-list row math (`mygo/ui/virtual.go` at commit
// `803ebeeab94e8a0a4ded12d805ee9d74a377f69b`) against the ported implementation
// in `core/src/lib.rt`.
//
// IMPORTANT: This cgo bridge links against `build/librattlesnake_fallback.so`,
// which is the explicitly separated UNVERIFIED Rust fallback build of
// `core/src/lib.rt` (NOT a native Rattle-verified binary).
package tests

/*
#cgo LDFLAGS: -L${SRCDIR}/../build -lrattlesnake_fallback -Wl,-rpath,${SRCDIR}/../build
#include <stdint.h>
#include <stddef.h>

typedef struct {
    double off;
    double content;
    double view;
} BarOut;

typedef struct {
    int64_t anchor;
    double off;
} AnchorOut;

typedef struct {
    int64_t anchor;
    double off;
    uint8_t moved;
    uint8_t want_end;
    uint8_t _pad[6];
} ScrollOut;

typedef struct {
    int64_t anchor;
    double off;
    int64_t first;
    int64_t last;
    int64_t render_start;
    int64_t render_end;
    double lead;
    uint8_t at_end;
    uint8_t _pad[7];
    double up_left;
} WindowOut;

extern int64_t rs_virtual_overscan(void);
extern int64_t rs_virtual_max_rows(void);
extern size_t  rs_clamp_overscan_start(size_t anchor, size_t overscan);
extern size_t  rs_clamp_window_end(size_t anchor, size_t n);
extern double  rs_fixed_total(int64_t n, float fixed, float gap);
extern double  rs_fixed_top(int64_t i, float fixed, float gap);
extern int64_t rs_fixed_row_at(int64_t n, float fixed, float gap, double y);
extern void    rs_fixed_bar(int64_t n, float fixed, float gap, float view_h, int64_t anchor, double off, BarOut *out);
extern void    rs_fixed_move_to(int64_t n, float fixed, float gap, double y, AnchorOut *out);
extern double  rs_reveal_delta(float y, float h, float view_h);
extern double  rs_follow_place(uint8_t justify, double content, double view);
extern void    rs_fixed_scroll_by(int64_t n, float fixed, float gap, float view_h, int64_t anchor, double off, uint8_t at_end, double dy, ScrollOut *out);
extern void    rs_fixed_scroll_to(int64_t n, float fixed, float gap, float view_h, int64_t anchor, double off, int64_t target, uint8_t align, AnchorOut *out);
extern void    rs_fixed_window(int64_t n, float fixed, float gap, float view_h, int64_t anchor, double off, int64_t overscan, uint8_t justify, WindowOut *out);
extern int64_t rs_fixed_page(int64_t n, float fixed, float gap, float view_h, int64_t first, int64_t last, int64_t i, int64_t dir);
*/
import "C"

const (
	AlignAuto   uint8 = 0
	AlignStart  uint8 = 1
	AlignCenter uint8 = 2
	AlignEnd    uint8 = 3
)

type BarMetrics struct {
	Off     float64
	Content float64
	View    float64
}

type AnchorPlace struct {
	Anchor int64
	Off    float64
}

type ScrollResult struct {
	Anchor  int64
	Off     float64
	Moved   bool
	WantEnd bool
}

type WindowResult struct {
	Anchor      int64
	Off         float64
	First       int64
	Last        int64
	RenderStart int64
	RenderEnd   int64
	Lead        float64
	AtEnd       bool
	UpLeft      float64
}

func FallbackVirtualOverscan() int64 {
	return int64(C.rs_virtual_overscan())
}

func FallbackVirtualMaxRows() int64 {
	return int64(C.rs_virtual_max_rows())
}

func FallbackClampOverscanStart(anchor, overscan uint64) uint64 {
	return uint64(C.rs_clamp_overscan_start(C.size_t(anchor), C.size_t(overscan)))
}

func FallbackClampWindowEnd(anchor, n uint64) uint64 {
	return uint64(C.rs_clamp_window_end(C.size_t(anchor), C.size_t(n)))
}

func FallbackFixedTotal(n int64, fixed, gap float32) float64 {
	return float64(C.rs_fixed_total(C.int64_t(n), C.float(fixed), C.float(gap)))
}

func FallbackFixedTop(i int64, fixed, gap float32) float64 {
	return float64(C.rs_fixed_top(C.int64_t(i), C.float(fixed), C.float(gap)))
}

func FallbackFixedRowAt(n int64, fixed, gap float32, y float64) int64 {
	return int64(C.rs_fixed_row_at(C.int64_t(n), C.float(fixed), C.float(gap), C.double(y)))
}

func FallbackFixedBar(n int64, fixed, gap, viewH float32, anchor int64, off float64) BarMetrics {
	var out C.BarOut
	C.rs_fixed_bar(C.int64_t(n), C.float(fixed), C.float(gap), C.float(viewH), C.int64_t(anchor), C.double(off), &out)
	return BarMetrics{
		Off:     float64(out.off),
		Content: float64(out.content),
		View:    float64(out.view),
	}
}

func FallbackFixedMoveTo(n int64, fixed, gap float32, y float64) AnchorPlace {
	var out C.AnchorOut
	C.rs_fixed_move_to(C.int64_t(n), C.float(fixed), C.float(gap), C.double(y), &out)
	return AnchorPlace{
		Anchor: int64(out.anchor),
		Off:    float64(out.off),
	}
}

func FallbackRevealDelta(y, h, viewH float32) float64 {
	return float64(C.rs_reveal_delta(C.float(y), C.float(h), C.float(viewH)))
}

func FallbackFollowPlace(justify uint8, content, view float64) float64 {
	return float64(C.rs_follow_place(C.uint8_t(justify), C.double(content), C.double(view)))
}

func FallbackFixedScrollBy(n int64, fixed, gap, viewH float32, anchor int64, off float64, atEnd bool, dy float64) ScrollResult {
	var out C.ScrollOut
	var ae C.uint8_t
	if atEnd {
		ae = 1
	}
	C.rs_fixed_scroll_by(C.int64_t(n), C.float(fixed), C.float(gap), C.float(viewH), C.int64_t(anchor), C.double(off), ae, C.double(dy), &out)
	return ScrollResult{
		Anchor:  int64(out.anchor),
		Off:     float64(out.off),
		Moved:   out.moved != 0,
		WantEnd: out.want_end != 0,
	}
}

func FallbackFixedScrollTo(n int64, fixed, gap, viewH float32, anchor int64, off float64, target int64, align uint8) AnchorPlace {
	var out C.AnchorOut
	C.rs_fixed_scroll_to(C.int64_t(n), C.float(fixed), C.float(gap), C.float(viewH), C.int64_t(anchor), C.double(off), C.int64_t(target), C.uint8_t(align), &out)
	return AnchorPlace{
		Anchor: int64(out.anchor),
		Off:    float64(out.off),
	}
}

func FallbackFixedWindow(n int64, fixed, gap, viewH float32, anchor int64, off float64, overscan int64, justify uint8) WindowResult {
	var out C.WindowOut
	C.rs_fixed_window(C.int64_t(n), C.float(fixed), C.float(gap), C.float(viewH), C.int64_t(anchor), C.double(off), C.int64_t(overscan), C.uint8_t(justify), &out)
	return WindowResult{
		Anchor:      int64(out.anchor),
		Off:         float64(out.off),
		First:       int64(out.first),
		Last:        int64(out.last),
		RenderStart: int64(out.render_start),
		RenderEnd:   int64(out.render_end),
		Lead:        float64(out.lead),
		AtEnd:       out.at_end != 0,
		UpLeft:      float64(out.up_left),
	}
}

func FallbackFixedPage(n int64, fixed, gap, viewH float32, first, last, i, dir int64) int64 {
	return int64(C.rs_fixed_page(C.int64_t(n), C.float(fixed), C.float(gap), C.float(viewH), C.int64_t(first), C.int64_t(last), C.int64_t(i), C.int64_t(dir)))
}
