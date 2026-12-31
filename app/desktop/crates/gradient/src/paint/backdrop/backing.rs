use crate::theme::space_theme::{MAX_OPACITY, MIN_OPACITY};

const TRANSLUCENT_FLOOR: f64 = 0.3;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Backing {
    Translucent,
    Opaque,
}

impl Backing {
    pub const OPACITY_STEP: f64 = 0.001;

    pub fn opacity_floor(self) -> f64 {
        match self {
            Self::Translucent => TRANSLUCENT_FLOOR,
            Self::Opaque => MIN_OPACITY,
        }
    }

    pub fn opacity_ceiling(self) -> f64 {
        MAX_OPACITY
    }

    pub fn nudged(
        self,
        opacity: f64,
        steps: f64,
    ) -> f64 {
        let floor = self.opacity_floor();
        let from = ((opacity - floor) / Self::OPACITY_STEP).round();
        let landed = floor + (from + steps) * Self::OPACITY_STEP;
        landed.clamp(floor, self.opacity_ceiling())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_see_through_window_starts_its_opacity_higher() {
        assert!(
            (Backing::Translucent.opacity_floor() - 0.3).abs() < 1e-9,
            "translucent"
        );
        assert!(
            (Backing::Opaque.opacity_floor() - 0.25).abs() < 1e-9,
            "opaque"
        );
        for backing in [Backing::Translucent, Backing::Opaque] {
            assert!((backing.opacity_ceiling() - 0.8).abs() < 1e-9, "ceiling");
        }
    }

    #[test]
    fn a_nudge_moves_one_step_and_stops_at_the_ends() {
        type Nudge = (f64, f64, Backing, f64);
        const CASES: &[Nudge] = &[
            (0.5, 1.0, Backing::Opaque, 0.501),
            (0.5, -1.0, Backing::Opaque, 0.499),
            (0.25, -1.0, Backing::Opaque, 0.25),
            (0.8, 1.0, Backing::Opaque, 0.8),
            (0.3, -1.0, Backing::Translucent, 0.3),
        ];
        for &(value, steps, backing, next) in CASES {
            let found = backing.nudged(value, steps);
            assert!((found - next).abs() < 1e-9, "{value} {steps}: {found}");
        }
    }
}
