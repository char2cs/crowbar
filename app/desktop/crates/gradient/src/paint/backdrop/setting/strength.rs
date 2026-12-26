use crate::paint::backdrop::Backing;
use crate::theme::space_theme::MAX_OPACITY;

const MIN_LAYER: f64 = 0.2;
const MAX_LAYER: f64 = 0.88;
const MIN_TRANSLUCENT: f64 = 0.85;
const MIN_WINDOW: f64 = 0.35;
const MAX_WINDOW: f64 = 1.0;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Strength {
    share: f64,
}

impl Strength {
    pub fn of(
        opacity: f64,
        backing: Backing,
    ) -> Self {
        let floor = backing.opacity_floor();
        let share = ((opacity - floor) / (MAX_OPACITY - floor)).clamp(0.0, 1.0);
        Self { share }
    }

    pub fn share(self) -> f64 {
        self.share
    }

    pub fn layer_alpha(self) -> f64 {
        self.rise(MIN_LAYER, MAX_LAYER)
    }

    pub fn translucent_alpha(self) -> f64 {
        self.rise(MIN_TRANSLUCENT, MAX_LAYER)
    }

    pub fn window_alpha(self) -> f64 {
        self.rise(MIN_WINDOW, MAX_WINDOW)
    }

    fn rise(
        self,
        from: f64,
        to: f64,
    ) -> f64 {
        from + (to - from) * (self.share * self.share)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (f64, Backing, [f64; 4]);

    const CASES: &[Case] = &[
        (0.30, Backing::Translucent, [0.0, 0.2, 0.85, 0.35]),
        (0.5, Backing::Translucent, [0.4, 0.3088, 0.8548, 0.454]),
        (0.55, Backing::Translucent, [0.5, 0.37, 0.8575, 0.5125]),
        (0.8, Backing::Translucent, [1.0, 0.88, 0.88, 1.0]),
        (0.5, Backing::Opaque, [0.4545, 0.3405, 0.8562, 0.4843]),
        (0.1, Backing::Opaque, [0.0, 0.2, 0.85, 0.35]),
        (0.9, Backing::Opaque, [1.0, 0.88, 0.88, 1.0]),
    ];

    #[test]
    fn the_opacity_places_every_alpha_in_its_range() {
        for &(opacity, backing, expected) in CASES {
            let strength = Strength::of(opacity, backing);
            let found = [
                strength.share(),
                strength.layer_alpha(),
                strength.translucent_alpha(),
                strength.window_alpha(),
            ];
            let off = found
                .iter()
                .zip(expected)
                .any(|(a, b)| (a - b).abs() > 0.0001);
            assert!(!off, "{opacity} {backing:?}: {found:?}");
        }
    }
}
