use crate::backdrop::Scheme;
use crate::rgb::{Rgb, Rgba, blend, contrast_ratio, titles};
use crate::tint::painted::Painted;

const WHITE: Rgb = Rgb::new(255, 255, 255);
const BLACK: Rgb = Rgb::new(0, 0, 0);
const TEXT_OPACITY: f64 = 0.9;
const TEXT_FLOOR: f64 = 4.5;
const MUTED_FLOOR: f64 = 3.8;
const LIGHT_FIELD_WASH: f64 = 0.078;
const DARK_FIELD_WASH: f64 = 0.09;
const SIGNAL_FLOOR: f64 = 3.0;
const INK_STEPS: [f64; 5] = [0.0, 0.25, 0.5, 0.75, 1.0];
const MUTED_ALPHAS: [f64; 5] = [0.62, 0.72, 0.82, 0.92, 1.0];
const SIGNAL_STEPS: [f64; 6] = [0.0, 0.2, 0.4, 0.6, 0.8, 1.0];

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) struct Ground {
    color: Rgb,
    pole: Rgb,
}

impl Ground {
    pub(crate) fn of(painted: &Painted) -> Self {
        let [white, black] = [WHITE, BLACK].map(|pole| Self {
            color: painted.worst(pole),
            pole,
        });
        if white.reach() > black.reach() {
            return white;
        }
        black
    }

    pub(crate) fn color(self) -> Rgb {
        self.color
    }

    pub(crate) fn chrome(self) -> Scheme {
        if self.pole == WHITE {
            return Scheme::Dark;
        }
        Scheme::Light
    }

    pub(crate) fn ink(
        self,
        accent: Rgb,
    ) -> Rgba {
        let (on_light, on_dark) = titles(accent);
        let title = match self.chrome() {
            Scheme::Light => on_light,
            Scheme::Dark => on_dark,
        };
        let inks = INK_STEPS.into_iter().map(|step| {
            let color = blend(self.pole, title, step);
            let alpha = TEXT_OPACITY + (1.0 - TEXT_OPACITY) * step;
            Rgba::new(color.exact(), alpha)
        });
        self.first_reading(inks, TEXT_FLOOR)
            .unwrap_or(Rgba::new(self.pole.exact(), 1.0))
    }

    pub(crate) fn muted(
        self,
        ink: Rgba,
    ) -> Rgba {
        let faded = MUTED_ALPHAS
            .into_iter()
            .map(|alpha| Rgba::new(ink.channels(), alpha));
        self.washed()
            .first_reading(faded, MUTED_FLOOR)
            .unwrap_or(Rgba::new(ink.channels(), 1.0))
    }

    pub(crate) fn legible_share(
        self,
        color: Rgb,
    ) -> f64 {
        let found = SIGNAL_STEPS.into_iter().find(|&step| {
            let moved = blend(self.pole, color, step);
            contrast_ratio(moved, self.color) >= SIGNAL_FLOOR
        });
        found.unwrap_or(1.0)
    }

    fn washed(self) -> Self {
        let alpha = match self.chrome() {
            Scheme::Light => LIGHT_FIELD_WASH,
            Scheme::Dark => DARK_FIELD_WASH,
        };
        Self {
            color: blend(self.pole, self.color, alpha),
            ..self
        }
    }

    fn first_reading(
        self,
        mut inks: impl Iterator<Item = Rgba>,
        floor: f64,
    ) -> Option<Rgba> {
        let ground = Rgba::new(self.color.exact(), 1.0);
        inks.find(|ink| {
            let shown = Rgb::rounded(ink.over(ground).channels());
            contrast_ratio(shown, self.color) >= floor
        })
    }

    fn reach(self) -> f64 {
        contrast_ratio(self.pole, self.color)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Signal = (u8, Rgb, [u8; 3], bool);

    fn ground(
        shade: u8,
        pole: Rgb,
    ) -> Ground {
        Ground {
            color: Rgb::from([shade; 3]),
            pole,
        }
    }

    #[test]
    fn a_signal_keeps_its_colour_unless_the_ground_swallows_it() {
        const CASES: &[Signal] = &[
            (240, BLACK, [63, 130, 49], true),
            (40, WHITE, [185, 207, 152], true),
            (60, WHITE, [184, 66, 44], false),
            (200, BLACK, [217, 164, 65], false),
        ];
        for &(shade, pole, signal, kept) in CASES {
            let signal = Rgb::from(signal);
            let under = ground(shade, pole);
            let share = under.legible_share(signal);
            assert_eq!(share <= 0.0, kept, "{shade} {signal:?}: {share}");
            let moved = blend(pole, signal, share);
            let ratio = contrast_ratio(moved, under.color);
            assert!(ratio >= SIGNAL_FLOOR, "{shade} {moved:?}: {ratio}");
        }
    }

    #[test]
    fn muted_ink_fades_only_while_it_still_reads() {
        const CASES: &[(u8, Rgb, f64)] = &[(0, WHITE, 0.62), (110, WHITE, 0.92)];
        for &(shade, pole, alpha) in CASES {
            let found = ground(shade, pole).muted(Rgba::new(pole.exact(), 1.0));
            assert!((found.alpha() - alpha).abs() < 1e-9, "{shade}: {found:?}");
        }
    }
}
