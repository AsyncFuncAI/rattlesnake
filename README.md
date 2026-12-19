# rattlesnake

An experimental port of [MyGo’s virtual list](https://github.com/egoist/mygo/blob/803ebeeab94e8a0a4ded12d805ee9d74a377f69b/ui/virtual.go) to [Anthropic Rattle](https://github.com/anthropics/rattle). Start with a million rows. Which one is under the cursor, and how many should the UI create?

[Read the port](core/src/lib.rt) · [Migration plan](PLAN.md) · [Independent regression tests](review/check.rs)

**Status** · Fixed-height list calculations only. The tests below run with Rust and Go. Native Rattle compilation and proof checking remain unverified. No window, renderer or webview has been ported.

## A million rows in a 720-pixel viewport

Run `make demo` to replay the [headless example](tests/demo). With 32-pixel rows, a 4-pixel gap and two extra rows on each side, the calculation returns these ranges. Indices start at zero.

| Position | Visible rows, inclusive | Rows requested including overscan |
| --- | --- | ---: |
| Top | 0–19 | 22 |
| Center on row 500,000 | 499,990–500,010 | 25 |
| Bottom | 999,979–999,999 | 23 |

All 17 demo checks passed against a [simplified Go reference](tests/oracle_go.go). The demo computes ranges without drawing a window. Run `make test` for edge cases and 5,000 randomized trials against that same reference. Both commands require Go 1.23 or later, a C compiler and cgo for the test bridge only.

## Try it on Linux

With Make, sed and rustc installed, run from the repository root.

```sh
make review
```

This removes the Rattle attributes and contracts in a generated Rust copy. Two tests exercise the implementation.

* **Fractional pixels.** A height of 16.1 and gap of 0.2 put row 999,999 at 16,299,984.844408035 pixels because Go adds the stride in float32. Widening both inputs first changes the result. The test probes 12 boundaries at three positions each.
* **A long upward scroll.** Start at row 10,000 with 130,000 pixels of pending upward travel. A layout pass can walk 4,096 rows. The next pass consumes the remaining 23,504 pixels and lands on row 5,000. Pass the previous result’s `off - up_left` as the next offset.

**Direct comparison** · All 10,000 inputs matched MyGo at commit 803ebee for row lookup, row top, total height, move-to and scrollbar metrics. This check compares the Rust fallback with the original Go package. It does not cover the full layout loop.

To run the 36 boundary checks inside MyGo and compare 10,000 generated inputs across five functions with the fallback, install Go 1.27.3, a C compiler and Python 3, then use a clean checkout. The script adds a temporary test via Go’s overlay flag.

```sh
git clone https://github.com/egoist/mygo ../mygo
git -C ../mygo checkout 803ebeeab94e8a0a4ded12d805ee9d74a377f69b
bash review/upstream.sh ../mygo
```

## Scope

Use finite offsets, positive fixed heights, nonnegative gaps and valid indices with representable arithmetic. The window model leaves out pinned rows, transitions, measurement and scheduling. Variable-height lists and platform integration are future work. See the [plan](PLAN.md) for acceptance tests.

## Native build target (untested)

The Bazel module expects the Rattle repository at `../rattlesnake-deps/rattle` relative to this repository. Check out [3237c14](https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle), follow its bootstrap and library instructions on x86-64 Linux, then run `bazel build //:rattlesnake_core` from `core/`. This is a library target. It does not run the Rust tests or verify the foreign interface. The development machine had 7.6 GiB RAM against the documented 32 GiB bootstrap configuration.
