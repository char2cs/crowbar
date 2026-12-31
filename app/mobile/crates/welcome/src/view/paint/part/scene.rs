use crate::journey::step::Step;

const FIRST_WAY: f32 = 96.0;
const EACH_WAY: f32 = 44.0;
const HIDDEN_FROM: f32 = 0.999;
const FADES: f32 = -2.0;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Scene {
    pub(crate) step: Step,
    pub(crate) distance: f32,
    pub(crate) is_current: bool,
}

impl Scene {
    pub(crate) fn is_seen(self) -> bool {
        self.distance.abs() < HIDDEN_FROM
    }

    pub(crate) fn away(
        self,
        order: f32,
    ) -> f32 {
        self.distance * order.mul_add(EACH_WAY, FIRST_WAY)
    }

    pub(crate) fn shown(self) -> f32 {
        self.distance.abs().mul_add(FADES, 1.0).max(0.0)
    }

    pub(crate) fn turned(
        self,
        order: f32,
    ) -> (f32, f32) {
        if self.step == Step::Welcome {
            return (0.0, 1.0);
        }
        (self.away(order), self.shown())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn scene(distance: f32) -> Scene {
        Scene {
            step: Step::Scan,
            distance,
            is_current: false,
        }
    }

    #[test]
    fn what_comes_later_comes_from_farther_away() {
        const CASES: [(f32, f32, f32, f32); 4] = [
            (0.0, 2.0, 0.0, 1.0),
            (0.5, 0.0, 48.0, 0.0),
            (0.25, 1.0, 35.0, 0.5),
            (-0.25, 1.0, -35.0, 0.5),
        ];
        for (distance, order, away, shown) in CASES {
            let scene = scene(distance);
            let found = (scene.away(order), scene.shown());
            assert_eq!(found, (away, shown), "{distance} in {order}");
        }
    }
}
