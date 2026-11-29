use crate::sidebar::{INDENT_STEP, RAIL_WIDTH, ROW_PITCH};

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

    pub(crate) fn modes_alpha(self) -> f32 {
        (1.0 - self.clamped() * 2.0).max(0.0)
    }

    pub(crate) fn find_alpha(self) -> f32 {
        (self.clamped() * 2.0 - 1.0).max(0.0)
    }

    pub(crate) fn view_alpha(self) -> f32 {
        self.clamped()
    }

    pub(crate) fn head_height(self) -> f32 {
        self.clamped() * ROW_PITCH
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
    fn shares_follow_the_progress() {
        for &(progress, wanted) in CASES {
            let shares = Shares(progress);
            let seen = [
                shares.modes_alpha(),
                shares.find_alpha(),
                shares.view_alpha(),
                shares.head_height(),
                shares.foot_share(),
                shares.indent(),
            ];
            assert_eq!(seen, wanted, "at {progress}");
        }
    }
}
