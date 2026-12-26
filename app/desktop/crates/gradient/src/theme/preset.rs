mod table;

pub use table::pages;

use crate::color::color_dot::{DotKind, Point};
use crate::color::harmony::Harmony;
use crate::color::rgb::Rgb;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Preset {
    at: Point,
    kind: DotKind,
    lightness: Option<u8>,
    harmony: Harmony,
    swatch: &'static [Rgb],
}

impl Preset {
    pub fn swatch(self) -> &'static [Rgb] {
        self.swatch
    }

    pub(crate) fn at(self) -> Point {
        self.at
    }

    pub(crate) fn kind(self) -> DotKind {
        self.kind
    }

    pub(crate) fn lightness(self) -> Option<u8> {
        self.lightness
    }

    pub(crate) fn harmony(self) -> Harmony {
        self.harmony
    }

    pub(crate) fn exact(self) -> Option<Rgb> {
        let lit = self.kind != DotKind::ExplicitBlackWhite;
        self.swatch.first().copied().filter(|_| lit)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_swatch_shows_the_picker_colours() {
        type Case = ((usize, usize), &'static [[u8; 3]]);
        const CASES: &[Case] = &[
            ((0, 0), &[[242, 234, 228]]),
            ((1, 0), &[[242, 234, 228], [238, 242, 228], [242, 228, 234]]),
            ((6, 8), &[[0, 0, 0]]),
        ];
        for &((page, index), colors) in CASES {
            let swatch: Vec<[u8; 3]> = pages()[page][index]
                .swatch()
                .iter()
                .map(|color| color.channels())
                .collect();
            assert_eq!(swatch, colors, "[{page}][{index}]");
        }
    }

    #[test]
    fn only_a_lit_preset_names_an_exact_colour() {
        assert_eq!(pages()[0][3].exact(), Some(Rgb::new(242, 94, 107)), "lit");
        assert_eq!(pages()[6][0].exact(), None, "grey");
    }
}
