use gpui::{Hsla, Rgba};

use crate::foundation::design::theme::palette::Palette;
use crate::foundation::design::theme::palette::hex::hex;
use crate::foundation::design::theme::scheme::appearance::Appearance;
use crate::foundation::design::theme::scheme::signals::shifted;
use crate::foundation::design::theme::scheme::signals::{Signals, in_255ths};
use crate::foundation::design::theme::scheme::vibrancy::Vibrancy;
use crate::foundation::design::theme::tint::color_mix::mix;

const WHITE: u32 = 0xffff_ffff;
const DARK_WHITEN: f32 = 0.4;
const LINE_INK: f32 = 0.45;
const LIGHT_SELECTION: f32 = 0.2;
const DARK_SELECTION: f32 = 0.32;
const NEST: f32 = 0.3;
const NEST_EDGE: f32 = 0.65;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct SpaceTint {
    accent: Rgba,
    ink: Option<Rgba>,
    muted_alpha: Option<f32>,
    signals: Option<Signals>,
    mark: Option<u8>,
    chrome: Appearance,
    solid: Option<Rgba>,
    pane_alpha: f32,
}

impl SpaceTint {
    #[must_use]
    pub fn of(
        accent: Rgba,
        chrome: Appearance,
    ) -> Self {
        Self {
            accent,
            ink: None,
            muted_alpha: None,
            signals: None,
            mark: None,
            chrome,
            solid: None,
            pane_alpha: 1.0,
        }
    }

    #[must_use]
    pub fn with_ink(
        self,
        ink: Rgba,
    ) -> Self {
        Self {
            ink: Some(ink),
            ..self
        }
    }

    #[must_use]
    pub fn with_muted_alpha(
        self,
        alpha: f32,
    ) -> Self {
        Self {
            muted_alpha: Some(alpha),
            ..self
        }
    }

    #[must_use]
    pub fn with_signals(
        self,
        share: impl Fn(Rgba) -> f32,
    ) -> Self {
        let mark = in_255ths(share(self.accent));
        let signals = Signals::of(&Palette::base(self.chrome), share);
        Self {
            mark: Some(mark),
            signals: Some(signals),
            ..self
        }
    }

    #[must_use]
    pub fn with_solid(
        self,
        solid: Rgba,
    ) -> Self {
        Self {
            solid: Some(solid),
            ..self
        }
    }

    #[must_use]
    pub fn with_pane_alpha(
        self,
        pane_alpha: f32,
    ) -> Self {
        Self { pane_alpha, ..self }
    }

    pub(crate) fn chrome(self) -> Appearance {
        self.chrome
    }

    pub(crate) fn ink(self) -> Option<Rgba> {
        self.ink
    }

    pub(crate) fn muted_alpha(self) -> Option<f32> {
        self.muted_alpha
    }

    pub(crate) fn signals(self) -> Option<Signals> {
        self.signals
    }

    pub(crate) fn solid(self) -> Option<Rgba> {
        self.solid
    }

    pub(crate) fn on_window(
        self,
        base: &Palette,
        vibrancy: Vibrancy,
    ) -> Palette {
        let alpha = match vibrancy {
            Vibrancy::None => base.pane_chrome_bg.a,
            Vibrancy::Translucent => self.pane_alpha,
        };
        let pane = Rgba {
            a: alpha,
            ..base.pane_chrome_bg
        };
        Palette {
            pane_chrome_bg: pane,
            ..*base
        }
    }
}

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
    use crate::foundation::design::theme::palette::hex::hex;

    #[test]
    fn only_a_see_through_window_lets_the_pane_alpha_in() {
        let tint = SpaceTint::of(hex(0x1122_33ff), Appearance::Dark).with_pane_alpha(0.5);
        let cases = [(Vibrancy::None, 1.0), (Vibrancy::Translucent, 0.5)];
        for (vibrancy, alpha) in cases {
            let found = tint.on_window(&Palette::base(Appearance::Light), vibrancy);
            let pane = found.pane_chrome_bg().a;
            assert!((pane - alpha).abs() < f32::EPSILON, "{vibrancy:?}: {pane}");
        }
    }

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
