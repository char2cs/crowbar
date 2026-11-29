use crate::sidebar::{INDENT_STEP, ROW_PITCH};

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Shares(pub(crate) f32);

impl Shares {
    fn clamped(self) -> f32 {
        self.0.clamp(0.0, 1.0)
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
