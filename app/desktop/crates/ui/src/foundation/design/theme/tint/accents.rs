use gpui::{Hsla, Rgba};

use crate::foundation::design::theme::palette::Palette;
use crate::foundation::design::theme::palette::hex::hex;
use crate::foundation::design::theme::scheme::appearance::Appearance;
use crate::foundation::design::theme::scheme::signals::shifted;
use crate::foundation::design::theme::tint::color_mix::mix;
use crate::foundation::design::theme::tint::space_tint::SpaceTint;

const WHITE: u32 = 0xffff_ffff;
const DARK_WHITEN: f32 = 0.4;
const LINE_INK: f32 = 0.45;
const LIGHT_SELECTION: f32 = 0.2;
const DARK_SELECTION: f32 = 0.32;
const NEST: f32 = 0.3;
const NEST_EDGE: f32 = 0.65;

fn blend(
    from: Rgba,
    to: Rgba,
    share: f32,
) -> Rgba {
    Rgba::from(mix(Hsla::from(from), Hsla::from(to), share))
}

impl SpaceTint {
    pub(crate) fn accented(
        self,
        palette: &Palette,
        appearance: Appearance,
    ) -> Palette {
        let filled = Palette {
            primary: self.accent,
            primary_foreground: hex(WHITE),
            secondary: self.accent,
            secondary_foreground: hex(WHITE),
            ..*palette
        };
        if self.ink.is_none() {
            return filled;
        }
        self.marked(&filled, appearance)
    }

    pub(crate) fn on_chrome(
        self,
        palette: &Palette,
    ) -> Palette {
        let worn = self.accented(palette, self.chrome);
        self.mark.map_or(worn, |share| Palette {
            pane_accent: shifted(self.accent, share, self.chrome),
            ..worn
        })
    }

    fn marked(
        self,
        palette: &Palette,
        appearance: Appearance,
    ) -> Palette {
        let (whiten, selection) = match appearance {
            Appearance::Light => (0.0, LIGHT_SELECTION),
            Appearance::Dark => (DARK_WHITEN, DARK_SELECTION),
        };
        let mark = blend(self.accent, hex(WHITE), whiten);
        let faded = |alpha| Rgba { a: alpha, ..mark };
        Palette {
            pane_accent: mark,
            editor_selection: faded(selection),
            sidebar_drop_line: blend(mark, palette.foreground, LINE_INK),
            sidebar_drop_nest: faded(NEST),
            sidebar_drop_nest_edge: faded(NEST_EDGE),
            ..*palette
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const ACCENT: u32 = 0x3366_99ff;

    fn close(
        found: Rgba,
        expected: u32,
    ) -> bool {
        let expected = hex(expected);
        let off = [found.r - expected.r, found.b - expected.b];
        off.into_iter().all(|off| off.abs() < 0.01)
    }

    #[test]
    fn marks_are_the_accent_lightened_on_dark_and_need_a_colour_of_the_space_s_own() {
        let base = Palette::base(Appearance::Light);
        let coloured = SpaceTint::of(hex(ACCENT), Appearance::Light).with_ink(hex(ACCENT));
        let cases = [
            (coloured, Appearance::Light, ACCENT),
            (coloured, Appearance::Dark, 0x85a3_c2ff),
        ];
        for (tint, appearance, mark) in cases {
            let found = tint.accented(&base, appearance);
            assert!(close(found.pane_accent, mark), "{appearance:?}");
            let edge = found.sidebar_drop_nest_edge.a;
            assert!((edge - NEST_EDGE).abs() < f32::EPSILON, "{edge}");
        }
        let uncoloured = SpaceTint::of(hex(ACCENT), Appearance::Light);
        let found = uncoloured.accented(&base, Appearance::Light);
        assert_eq!(found.primary, hex(ACCENT), "the fill");
        assert_eq!(found.pane_accent, base.pane_accent, "the designed mark");
    }
}
