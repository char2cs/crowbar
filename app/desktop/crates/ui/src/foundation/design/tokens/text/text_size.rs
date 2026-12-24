use gpui::{Rems, rems};

const REM_POINTS: f32 = 16.0;

pub const fn of(points: f32) -> Rems {
    rems(points / REM_POINTS)
}

pub const XS: Rems = of(12.0);
pub const SM: Rems = of(14.0);
pub const BASE: Rems = of(16.0);
pub const LG: Rems = of(18.0);
pub const XL: Rems = of(20.0);
pub const LINE_HEIGHT: Rems = of(20.0);

#[cfg(test)]
mod tests {
    use gpui::px;

    use super::*;

    #[test]
    fn a_size_is_its_points_at_the_default_rem_and_follows_a_larger_one() {
        const CASES: &[(f32, f32)] = &[(16.0, 12.0), (32.0, 24.0)];
        for &(rem, expected) in CASES {
            let shown = f32::from(XS.to_pixels(px(rem)));
            assert!((shown - expected).abs() < 1e-4, "{rem}: {shown}");
        }
    }
}
