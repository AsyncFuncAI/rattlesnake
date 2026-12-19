# Migrating MyGo in runnable pieces

Start with [MyGo at 803ebee](https://github.com/egoist/mygo/blob/803ebeeab94e8a0a4ded12d805ee9d74a377f69b/ui/virtual.go). A list with one million rows should be able to locate the row under a scroll offset without creating one million UI nodes.

1. **Port the fixed-height math.** Compare row starts, total height and lookup with the same Go source. Include empty lists, exact edges, gaps, negative scroll, and the final row. State which inputs are supported. Go adds height and gap in float32 before widening. Integer tests alone cannot establish fractional parity.
2. **Run the same cases through Rattle.** Record compiler revision, build command and actual output. Keep any host-language checks separate. A native executable and a checked proof are separate milestones. See [Rattle build requirements](https://github.com/anthropics/rattle/tree/main/rattle).
3. **Connect a headless list.** Replay scroll and resize events against MyGo. Compare visible keys and offsets after every event. Then add variable heights and test that measuring an earlier row preserves the anchor.
4. **Try one window on Linux.** Keep the existing Go window and renderer. Test an optional process boundary with the Go implementation as fallback. Measure complete frame times including communication against the same app with the Go path. Publish failures and regressions alongside wins.

The first release is an experiment. Desktop backends, mobile, rendering and the web bridge remain upstream. No claim of a faster framework or verified binary follows from a passing math test.
