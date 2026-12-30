use crate::journey::step::Step;

const CAMERA_COMES: (f32, f32) = (2.6, -0.6);
const CORNER: [Step; 3] = [Step::Address, Step::Print, Step::Code];

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Pose {
    pub(crate) page: f32,
    pub(crate) before: Step,
    pub(crate) after: Step,
    pub(crate) lock: f32,
    pub(crate) open: f32,
    pub(crate) land: f32,
}

impl Pose {
    pub(crate) fn passed(&self) -> f32 {
        self.page.fract()
    }

    pub(crate) fn share_of(
        &self,
        steps: &[Step],
    ) -> f32 {
        let leaving = f32::from(u8::from(steps.contains(&self.before)));
        let coming = f32::from(u8::from(steps.contains(&self.after)));
        leaving.mul_add(1.0 - self.passed(), coming * self.passed())
    }

    pub(crate) fn corner_share(&self) -> f32 {
        self.share_of(&CORNER)
    }

    pub(crate) fn camera_share(&self) -> f32 {
        faded(self.share_of(&[Step::Scan]), CAMERA_COMES)
    }

    pub(crate) fn gone(&self) -> f32 {
        self.land.max(1.0 - self.open)
    }
}

pub(crate) fn faded(
    share: f32,
    (gain, from): (f32, f32),
) -> f32 {
    share.mul_add(gain, from).clamp(0.0, 1.0)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn what_fades_is_never_more_than_whole_or_less_than_nothing() {
        const CASES: [(f32, f32); 4] = [(0.0, 0.0), (0.5, 0.0), (0.75, 0.5), (1.5, 1.0)];
        for (share, wanted) in CASES {
            let found = faded(share, (2.0, -1.0));
            assert!((found - wanted).abs() < f32::EPSILON, "{share}: {found}");
        }
    }

    #[test]
    fn two_pages_share_what_is_seen() {
        let pose = Pose {
            page: 1.25,
            before: Step::Scan,
            after: Step::Address,
            lock: 0.0,
            open: 0.75,
            land: 0.0,
        };
        let shares = [
            (pose.share_of(&[Step::Scan]), 0.75),
            (pose.corner_share(), 0.25),
            (pose.camera_share(), 1.0),
            (pose.share_of(&[Step::Spaces]), 0.0),
            (pose.share_of(&[Step::Scan, Step::Address]), 1.0),
            (pose.gone(), 0.25),
        ];
        for (found, wanted) in shares {
            assert!((found - wanted).abs() < 1e-6, "{found} is not {wanted}");
        }
    }
}
