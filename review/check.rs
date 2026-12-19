include!("../build/core_stripped.rs");

#[test]
fn row_edges() {
    for (fixed, gap) in [(24., 2.), (16.1, 0.2), (32., 0.), (1., 0.)] {
        for i in [1, 2, 999999] {
            let edge = fixed_top(i, fixed, gap);
            if fixed == 16.1 && i == 999999 {
                assert_eq!(edge, 16299984.844408035);
            }
            for (y, expected) in [
                (edge, i),
                (f64::from_bits(edge.to_bits() - 1), i - 1),
                (edge - 0.01, i - 1),
            ] {
                assert_eq!(fixed_row_at(1000000, fixed, gap, y), expected);
            }
        }
    }
}

#[test]
fn resume_long_scroll() {
    let a = fixed_window(1000000, 24., 2., 260., 10000, -130000., 2, 0);
    assert_eq!((a.anchor, a.off, a.up_left), (5904, 0., 23504.));
    let b = fixed_window(1000000, 24., 2., 260., a.anchor, a.off - a.up_left, 2, 0);
    assert_eq!((b.anchor, b.off, b.up_left), (5000, 0., 0.));
}
