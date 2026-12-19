package tests

// Reduced Go reference adapted from MyGo's
// `ui/virtual.go` at pinned commit `803ebeeab94e8a0a4ded12d805ee9d74a377f69b`.
//
// Models the arithmetic, conversions,
// and control flow of `mygo/ui/virtual.go` for fixed-height rows.

const (
	// ui/virtual.go
	GoVirtualOverscan int64 = 2
	// ui/virtual.go
	GoVirtualMaxRows int64 = 4096
)

// ui/virtual.go — top overscan start bound
func GoClampOverscanStart(anchor, overscan uint64) uint64 {
	if anchor > overscan {
		return anchor - overscan
	}
	return 0
}

// ui/virtual.go — virtualMaxRows window end cap
func GoClampWindowEnd(anchor, n uint64) uint64 {
	if anchor >= n {
		return n
	}
	if n-anchor > uint64(GoVirtualMaxRows) {
		return anchor + uint64(GoVirtualMaxRows)
	}
	return n
}

// ui/virtual.go — (*virtual).total() for fixed > 0
func GoFixedTotal(n int64, fixed, gap float32) float64 {
	if n <= 0 {
		return 0
	}
	return float64(n)*float64(fixed+gap) - float64(gap)
}

// ui/virtual.go — (*virtual).top(i) for fixed > 0
func GoFixedTop(i int64, fixed, gap float32) float64 {
	return float64(i) * float64(fixed+gap)
}

// ui/virtual.go — (*virtual).rowAt(y) for fixed > 0
func GoFixedRowAt(n int64, fixed, gap float32, y float64) int64 {
	if n <= 0 {
		return 0
	}
	stride := float64(fixed + gap)
	if stride <= 0 {
		return 0
	}
	return max(int64(0), min(int64(y/stride), n-1))
}

// ui/virtual.go — (*virtual).bar()
func GoFixedBar(n int64, fixed, gap, viewH float32, anchor int64, off float64) BarMetrics {
	return BarMetrics{
		Off:     GoFixedTop(anchor, fixed, gap) + off,
		Content: GoFixedTotal(n, fixed, gap),
		View:    float64(viewH),
	}
}

// ui/virtual.go — (*virtual).moveTo(y)
func GoFixedMoveTo(n int64, fixed, gap float32, y float64) AnchorPlace {
	y = max(y, 0)
	anchor := GoFixedRowAt(n, fixed, gap, y)
	off := max(y-GoFixedTop(anchor, fixed, gap), 0)
	return AnchorPlace{Anchor: anchor, Off: off}
}

// ui/virtual.go — (*virtual).reveal(y, h)
func GoRevealDelta(y, h, viewH float32) float64 {
	switch {
	case y < 0:
		return float64(y)
	case y+h > viewH:
		return float64(min(y+h-viewH, y))
	default:
		return 0
	}
}

// ui/virtual.go — followPlace(justify, C, H)
func GoFollowPlace(justify uint8, content, view float64) float64 {
	switch {
	case content > view || justify == AlignEnd:
		return view - content
	case justify == AlignCenter:
		return (view - content) / 2
	}
	return 0
}

// ui/virtual.go — (*virtual).scrollBy(dy) for fixed-height rows
func GoFixedScrollBy(n int64, fixed, gap, viewH float32, anchor int64, off float64, atEnd bool, dy float64) ScrollResult {
	if n <= 0 || dy == 0 || dy < 0 && anchor == 0 && off <= 0 || dy > 0 && atEnd {
		return ScrollResult{Anchor: anchor, Off: off, Moved: false, WantEnd: false}
	}
	gap64 := float64(gap)
	if dy > float64(viewH)*4 || -dy > float64(viewH)*4 {
		if to := GoFixedTop(anchor, fixed, gap) + off + dy; dy > 0 && to >= GoFixedTotal(n, fixed, gap)-float64(viewH)-0.5 {
			return ScrollResult{Anchor: anchor, Off: off, Moved: true, WantEnd: true}
		} else {
			p := GoFixedMoveTo(n, fixed, gap, to)
			return ScrollResult{Anchor: p.Anchor, Off: p.Off, Moved: true, WantEnd: false}
		}
	}
	off += dy
	step := float64(fixed) + gap64
	if step > 0 {
		for anchor < n-1 && off >= step {
			off -= step
			anchor++
		}
	}
	if anchor == 0 {
		off = max(off, 0)
	}
	return ScrollResult{Anchor: anchor, Off: off, Moved: true, WantEnd: false}
}

// ui/virtual.go — (*virtual).scrollTo(i, align, l, t) for fixed-height rows (no sticky header)
func GoFixedScrollTo(n int64, fixed, gap, viewH float32, anchor int64, off float64, target int64, align uint8) AnchorPlace {
	if target < 0 || target >= n {
		return AnchorPlace{Anchor: anchor, Off: off}
	}
	H := float64(viewH)
	gap64 := float64(gap)
	hi := float64(fixed)
	if align == AlignAuto {
		y := GoFixedTop(target, fixed, gap) - GoFixedTop(anchor, fixed, gap) - off
		switch {
		case target < anchor || target == anchor && off > 0 || y < 0:
			align = AlignStart
		case y+hi > H:
			align = AlignEnd
		default:
			return AnchorPlace{Anchor: anchor, Off: off}
		}
	}
	switch align {
	case AlignStart:
		return AnchorPlace{Anchor: target, Off: 0}
	case AlignEnd, AlignCenter:
		room := H
		if align == AlignCenter {
			room = (H + hi) / 2
		}
		acc := hi
		j := target
		for acc < room && j > 0 {
			j--
			acc += hi + gap64
		}
		return AnchorPlace{Anchor: j, Off: max(acc-room, 0)}
	}
	return AnchorPlace{Anchor: anchor, Off: off}
}

// ui/virtual.go — (*virtual).layout() fixed-height windowing
func GoFixedWindow(n int64, fixed, gap, viewH float32, anchor int64, off float64, overscan int64, justify uint8) WindowResult {
	if n <= 0 {
		anchor, off = 0, 0
	} else {
		anchor = max(int64(0), min(anchor, n-1))
	}
	mounts := int64(0)
	for off < 0 && anchor > 0 {
		if mounts >= GoVirtualMaxRows {
			break
		}
		anchor--
		mounts++
		off += float64(fixed + gap)
	}
	upLeft := 0.0
	if anchor > 0 && off < 0 {
		upLeft = -off
	}
	off = max(off, 0)

	gap64 := float64(gap)
	H := float64(viewH)
	rh := float64(fixed)
	effOverscan := max(overscan, int64(0))

	var end int64
	lead := 0.0
	last := anchor
	atEnd := false
	for range 4 {
		y := lead - off
		i := anchor
		below := int64(0)
		last = anchor
		for ; i < n && i-anchor < GoVirtualMaxRows; i++ {
			if y >= H {
				if below >= effOverscan {
					break
				}
				below++
			} else {
				last = i + 1
			}
			y += rh + gap64
		}
		end = i
		bottom := y - gap64
		if end == n && below == 0 && bottom < H-0.01 && (anchor > 0 || off > 0) {
			off -= H - bottom
			for off < 0 && anchor > 0 {
				anchor--
				off += rh + gap64
			}
			off = max(off, 0)
			continue
		}
		if lead == 0 && end == n && below == 0 && anchor == 0 && off <= 0 && bottom < H-0.01 {
			switch justify {
			case AlignEnd:
				lead = H - bottom
			case AlignCenter:
				lead = (H - bottom) / 2
			}
			if lead > 0 {
				continue
			}
		}
		atEnd = end == n && bottom <= H+0.01
		break
	}
	first := anchor
	renderStart := max(anchor-effOverscan, int64(0))
	return WindowResult{
		Anchor:      anchor,
		Off:         off,
		First:       first,
		Last:        last,
		RenderStart: renderStart,
		RenderEnd:   end,
		Lead:        lead,
		AtEnd:       atEnd,
		UpLeft:      upLeft,
	}
}

// ui/virtual.go — (*virtual).page(i, d) for fixed-height rows (no pinned header)
func GoFixedPage(n int64, fixed, gap, viewH float32, first, last, i, dir int64) int64 {
	if n <= 0 {
		return 0
	}
	h := float64(viewH)
	switch {
	case dir > 0 && i >= first && i < last-1:
		return last - 1
	case dir < 0 && i > first && i < last:
		return first
	}
	if dir > 0 {
		return max(GoFixedRowAt(n, fixed, gap, GoFixedTop(i, fixed, gap)+h), min(i+1, n-1))
	}
	return GoFixedRowAt(n, fixed, gap, max(0, GoFixedTop(i, fixed, gap)-h))
}
