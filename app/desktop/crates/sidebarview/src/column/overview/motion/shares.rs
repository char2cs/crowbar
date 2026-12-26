use crate::sidebar::{INDENT_STEP, RAIL_WIDTH, row_pitch};

const STAGGER: f32 = 0.15;
const LAST_STAGGERED: usize = 3;
const DROP_STEP: f32 = 18.0;
const DROP_BASE: f32 = 22.0;
const FIND_RISE: f32 = 14.0;

fn as_float(count: usize) -> f32 {
    f32::from(u16::try_from(count).unwrap_or(u16::MAX))
}

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Shares(pub(crate) f32);

impl Shares {
    fn clamped(self) -> f32 {
        self.0.clamp(0.0, 1.0)
    }

    pub(crate) fn shift(self) -> f32 {
        (self.0.max(0.0) * RAIL_WIDTH).round()
    }

    pub(crate) fn rail_offset(self) -> f32 {
        self.shift() - RAIL_WIDTH
    }

    pub(crate) fn other(
        self,
        nth: usize,
    ) -> (f32, f32) {
        let lag = as_float(nth.min(LAST_STAGGERED)) * STAGGER;
        let alpha = ((self.clamped() - lag) / (1.0 - lag)).clamp(0.0, 1.0);
        let drop = (1.0 - self.clamped()) * (as_float(nth) * DROP_STEP + DROP_BASE);
        (alpha, drop)
    }

    pub(crate) fn find_drop(self) -> f32 {
        (1.0 - self.clamped()) * -FIND_RISE
    }

    pub(crate) fn modes_alpha(self) -> f32 {
        (1.0 - self.clamped() * 2.0).max(0.0)
    }

    pub(crate) fn find_alpha(self) -> f32 {
        (self.clamped() * 2.0 - 1.0).max(0.0)
    }

    pub(crate) fn view_alpha(self) -> f32 {
        self.clamped()
    }

    pub(crate) fn head_height(
        self,
        ui_scale: f32,
    ) -> f32 {
        self.clamped() * row_pitch(ui_scale)
    }

    pub(crate) fn foot_share(self) -> f32 {
        1.0 - self.clamped()
    }

    pub(crate) fn indent(self) -> f32 {
        self.clamped() * INDENT_STEP
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (f32, [f32; 6]);

    const CASES: &[Case] = &[
        (-0.1, [1.0, 0.0, 0.0, 0.0, 1.0, 0.0]),
        (0.0, [1.0, 0.0, 0.0, 0.0, 1.0, 0.0]),
        (0.5, [0.0, 0.0, 0.5, 20.0, 0.5, 7.0]),
        (1.0, [0.0, 1.0, 1.0, 40.0, 0.0, 14.0]),
        (1.1, [0.0, 1.0, 1.0, 40.0, 0.0, 14.0]),
    ];

    #[test]
    fn the_rail_meets_the_shell_it_pushes_even_past_open() {
        let cases = [
            (-0.2, 0.0),
            (0.0, 0.0),
            (0.5, 55.0),
            (0.333, 37.0),
            (1.0, 110.0),
            (1.2, 132.0),
        ];
        for (progress, shift) in cases {
            let shares = Shares(progress);
            let placed = (shares.shift(), shares.rail_offset());
            assert_eq!(placed, (shift, shift - 110.0), "at {progress}");
        }
    }

    #[test]
    fn the_lowest_space_fades_first_and_falls_furthest() {
        let shares = Shares(0.8);
        let alphas: Vec<f32> = (0..5).map(|nth| shares.other(nth).0).collect();
        assert!(
            alphas.windows(2).take(3).all(|pair| pair[0] > pair[1]),
            "{alphas:?}"
        );
        assert_eq!(alphas[3], alphas[4], "no more than three steps late");
        assert_eq!(Shares(1.2).other(2).0, 1.0);
        assert_eq!(Shares(0.4).other(3).0, 0.0);
        let drops = [0, 1, 4].map(|nth| Shares(0.5).other(nth).1);
        assert_eq!(drops, [11.0, 20.0, 47.0]);
        assert_eq!(Shares(1.0).other(4).1, 0.0);
        assert_eq!(Shares(0.5).find_drop(), -7.0);
        assert_eq!(Shares(1.1).find_drop(), 0.0);
    }

    #[test]
    fn shares_follow_the_progress() {
        for &(progress, wanted) in CASES {
            let shares = Shares(progress);
            let seen = [
                shares.modes_alpha(),
                shares.find_alpha(),
                shares.view_alpha(),
                shares.head_height(1.0),
                shares.foot_share(),
                shares.indent(),
            ];
            assert_eq!(seen, wanted, "at {progress}");
        }
    }
}
