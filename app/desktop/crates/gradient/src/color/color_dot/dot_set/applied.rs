use crate::color::color_dot::{ColorDot, DotSet};
use crate::theme::preset::Preset;

impl DotSet {
    pub fn apply(
        &mut self,
        preset: &Preset,
    ) {
        self.kind = preset.kind();
        self.harmony = preset.harmony();
        self.lightness = preset.lightness().or(self.lightness);
        self.dots.truncate(preset.swatch().len());
        self.arrange(preset.at());
        if let Some((primary, exact)) = self.dots.first_mut().zip(preset.exact()) {
            *primary = ColorDot::new(primary.at(), exact);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::color::color_dot::{DotKind, Point};
    use crate::color::harmony::Harmony;
    use crate::theme::preset::pages;

    type Applied = (
        (usize, usize),
        usize,
        (DotKind, Harmony, u8),
        &'static [[u8; 3]],
    );

    const THREE: &[[u8; 3]] = &[[242, 234, 228], [237, 242, 221], [242, 222, 230]];
    const LIT: DotKind = DotKind::ExplicitLightness;
    const GREY: DotKind = DotKind::ExplicitBlackWhite;
    const APPLIED: &[Applied] = &[
        ((1, 0), 0, (LIT, Harmony::Analogous, 95), THREE),
        ((1, 0), 3, (LIT, Harmony::Analogous, 95), THREE),
        ((6, 0), 0, (GREY, Harmony::Floating, 90), &[[230, 230, 230]]),
        ((6, 4), 3, (GREY, Harmony::Floating, 53), &[[135, 135, 135]]),
        ((0, 0), 3, (LIT, Harmony::Floating, 95), &[[242, 234, 228]]),
        ((0, 3), 0, (LIT, Harmony::Floating, 95), &[[242, 94, 107]]),
    ];

    fn filled(count: usize) -> DotSet {
        let mut set = DotSet::default();
        if count > 0 {
            set.place(Point::new(300.0, 171.0));
        }
        (1..count).for_each(|_| set.add());
        set
    }

    #[test]
    fn a_preset_replaces_the_dots_with_its_own() {
        for &((page, index), before, expected, colors) in APPLIED {
            let mut set = filled(before);
            set.apply(&pages()[page][index]);
            let shown: Vec<[u8; 3]> = set
                .dots()
                .iter()
                .map(|dot| dot.color().channels())
                .collect();
            let state = (set.kind(), set.harmony(), set.lightness());
            assert_eq!(
                (state, shown.as_slice()),
                (expected, colors),
                "[{page}][{index}] over {before}"
            );
        }
    }
}
