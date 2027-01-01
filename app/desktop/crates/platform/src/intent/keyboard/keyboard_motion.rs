const SPRING_CURVE: u8 = 7;
const SPRING_SECONDS: f64 = 0.5;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct KeyboardMotion {
    pub seconds: f64,
    pub curve: u8,
}

impl KeyboardMotion {
    #[must_use]
    pub fn lasts(self) -> f64 {
        let springs = self.curve == SPRING_CURVE && self.seconds > 0.0;
        if springs {
            return SPRING_SECONDS;
        }
        self.seconds
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_keyboard_s_spring_runs_its_own_time_whatever_is_announced() {
        for (curve, seconds, lasts) in [(7, 0.25, 0.5), (7, 0.0, 0.0), (2, 0.25, 0.25)] {
            let motion = KeyboardMotion { seconds, curve };
            assert!((motion.lasts() - lasts).abs() < f64::EPSILON, "{motion:?}");
        }
    }
}
