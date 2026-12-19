// EXPLICITLY SEPARATED UNVERIFIED RUST FALLBACK BRIDGE.
//
// This crate is NOT verified by Rattle/AnTT. It includes the stripped copy of
// `core/src/lib.rt` (`build/core_stripped.rs`, with `#![dialect(Rust)]`,
// `#![targets(...)]`, `#[total]`, and `requires`/`ensures` contract clauses
// removed by `Makefile`) and exposes a flat C-ABI shared library
// (`build/librattlesnake_fallback.so`) so Go differential tests can exercise
// the exact ported algorithms immediately via purego/cgo while Rattle's Bazel
// toolchain is built separately.

#[path = "../build/core_stripped.rs"]
pub mod core_math;

/// C-ABI mirror of `core_math::BarMetrics` (24 bytes, 8-byte aligned).
#[repr(C)]
pub struct BarOut {
    pub off: f64,
    pub content: f64,
    pub view: f64,
}

/// C-ABI mirror of `core_math::AnchorPlace` (16 bytes, 8-byte aligned).
#[repr(C)]
pub struct AnchorOut {
    pub anchor: i64,
    pub off: f64,
}

/// C-ABI mirror of `core_math::ScrollResult` (24 bytes, 8-byte aligned).
#[repr(C)]
pub struct ScrollOut {
    pub anchor: i64,
    pub off: f64,
    pub moved: u8,
    pub want_end: u8,
    pub _pad: [u8; 6],
}

/// C-ABI mirror of `core_math::WindowResult` (72 bytes, 8-byte aligned).
#[repr(C)]
pub struct WindowOut {
    pub anchor: i64,
    pub off: f64,
    pub first: i64,
    pub last: i64,
    pub render_start: i64,
    pub render_end: i64,
    pub lead: f64,
    pub at_end: u8,
    pub _pad: [u8; 7],
    pub up_left: f64,
}

#[no_mangle]
pub extern "C" fn rs_virtual_overscan() -> i64 {
    core_math::VIRTUAL_OVERSCAN
}

#[no_mangle]
pub extern "C" fn rs_virtual_max_rows() -> i64 {
    core_math::VIRTUAL_MAX_ROWS
}

#[no_mangle]
pub extern "C" fn rs_clamp_overscan_start(anchor: usize, overscan: usize) -> usize {
    core_math::clamp_overscan_start(anchor, overscan)
}

#[no_mangle]
pub extern "C" fn rs_clamp_window_end(anchor: usize, n: usize) -> usize {
    core_math::clamp_window_end(anchor, n)
}

#[no_mangle]
pub extern "C" fn rs_fixed_total(n: i64, fixed: f32, gap: f32) -> f64 {
    core_math::fixed_total(n, fixed, gap)
}

#[no_mangle]
pub extern "C" fn rs_fixed_top(i: i64, fixed: f32, gap: f32) -> f64 {
    core_math::fixed_top(i, fixed, gap)
}

#[no_mangle]
pub extern "C" fn rs_fixed_row_at(n: i64, fixed: f32, gap: f32, y: f64) -> i64 {
    core_math::fixed_row_at(n, fixed, gap, y)
}

#[no_mangle]
pub extern "C" fn rs_fixed_bar(
    n: i64,
    fixed: f32,
    gap: f32,
    view_h: f32,
    anchor: i64,
    off: f64,
    out: *mut BarOut,
) {
    if out.is_null() {
        return;
    }
    let res = core_math::fixed_bar(n, fixed, gap, view_h, anchor, off);
    unsafe {
        *out = BarOut {
            off: res.off,
            content: res.content,
            view: res.view,
        };
    }
}

#[no_mangle]
pub extern "C" fn rs_fixed_move_to(
    n: i64,
    fixed: f32,
    gap: f32,
    y: f64,
    out: *mut AnchorOut,
) {
    if out.is_null() {
        return;
    }
    let res = core_math::fixed_move_to(n, fixed, gap, y);
    unsafe {
        *out = AnchorOut {
            anchor: res.anchor,
            off: res.off,
        };
    }
}

#[no_mangle]
pub extern "C" fn rs_reveal_delta(y: f32, h: f32, view_h: f32) -> f64 {
    core_math::reveal_delta(y, h, view_h)
}

#[no_mangle]
pub extern "C" fn rs_follow_place(justify: u8, content: f64, view: f64) -> f64 {
    core_math::follow_place(justify, content, view)
}

#[no_mangle]
pub extern "C" fn rs_fixed_scroll_by(
    n: i64,
    fixed: f32,
    gap: f32,
    view_h: f32,
    anchor: i64,
    off: f64,
    at_end: u8,
    dy: f64,
    out: *mut ScrollOut,
) {
    if out.is_null() {
        return;
    }
    let res = core_math::fixed_scroll_by(n, fixed, gap, view_h, anchor, off, at_end != 0, dy);
    unsafe {
        *out = ScrollOut {
            anchor: res.anchor,
            off: res.off,
            moved: if res.moved { 1 } else { 0 },
            want_end: if res.want_end { 1 } else { 0 },
            _pad: [0; 6],
        };
    }
}

#[no_mangle]
pub extern "C" fn rs_fixed_scroll_to(
    n: i64,
    fixed: f32,
    gap: f32,
    view_h: f32,
    anchor: i64,
    off: f64,
    target: i64,
    align: u8,
    out: *mut AnchorOut,
) {
    if out.is_null() {
        return;
    }
    let res = core_math::fixed_scroll_to(n, fixed, gap, view_h, anchor, off, target, align);
    unsafe {
        *out = AnchorOut {
            anchor: res.anchor,
            off: res.off,
        };
    }
}

#[no_mangle]
pub extern "C" fn rs_fixed_window(
    n: i64,
    fixed: f32,
    gap: f32,
    view_h: f32,
    anchor: i64,
    off: f64,
    overscan: i64,
    justify: u8,
    out: *mut WindowOut,
) {
    if out.is_null() {
        return;
    }
    let res = core_math::fixed_window(n, fixed, gap, view_h, anchor, off, overscan, justify);
    unsafe {
        *out = WindowOut {
            anchor: res.anchor,
            off: res.off,
            first: res.first,
            last: res.last,
            render_start: res.render_start,
            render_end: res.render_end,
            lead: res.lead,
            at_end: if res.at_end { 1 } else { 0 },
            _pad: [0; 7],
            up_left: res.up_left,
        };
    }
}

#[no_mangle]
pub extern "C" fn rs_fixed_page(
    n: i64,
    fixed: f32,
    gap: f32,
    view_h: f32,
    first: i64,
    last: i64,
    i: i64,
    dir: i64,
) -> i64 {
    core_math::fixed_page(n, fixed, gap, view_h, first, last, i, dir)
}
