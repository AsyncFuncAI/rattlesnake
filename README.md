# rattlesnake

An experimental port of [MyGo’s virtual list](https://github.com/egoist/mygo/blob/803ebeeab94e8a0a4ded12d805ee9d74a377f69b/ui/virtual.go) to [Anthropic Rattle](https://github.com/anthropics/rattle). Start with a million rows. Which one is under the cursor, and how many should the UI create?

[Read the port](core/src/lib.rt) · [Migration plan](PLAN.md) · [Independent regression tests](review/check.rs)

**Status** · Fixed-height list calculations only. The tests below run with Rust and Go. Native Rattle compilation and proof checking remain unverified. No window, renderer or webview has been ported.

## Try it on Linux

With Make, sed and rustc installed, run from the repository root.

```sh
make review
```

This removes the Rattle attributes and contracts in a generated Rust copy. Two tests exercise the implementation.

* **Fractional pixels.** A height of 16.1 and gap of 0.2 put row 999,999 at 16,299,984.844408035 pixels because Go adds the stride in float32. Widening both inputs first changes the result. The test probes 12 boundaries at three positions each.
* **A long upward scroll.** Start at row 10,000 with 130,000 pixels of pending upward travel. A layout pass can walk 4,096 rows. The next pass consumes the remaining 23,504 pixels and lands on row 5,000. Pass the previous result’s `off - up_left` as the next offset.

To run the same 36 boundary checks directly inside MyGo with Go 1.27.3 and Python 3, use a clean checkout. The script adds a temporary test via Go’s overlay flag.

```sh
git clone https://github.com/egoist/mygo ../mygo
git -C ../mygo checkout 803ebeeab94e8a0a4ded12d805ee9d74a377f69b
bash review/upstream.sh ../mygo
```

## Scope

Use finite offsets, positive fixed heights, nonnegative gaps and valid indices with representable arithmetic. The window model leaves out pinned rows, transitions, measurement and scheduling. Variable-height lists and platform integration are future work. See the [plan](PLAN.md) for acceptance tests.
