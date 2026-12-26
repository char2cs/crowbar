use gpui::Rgba;

use crate::foundation::design::theme::palette::Palette;
use crate::foundation::design::theme::scheme::appearance::Appearance;
use crate::foundation::design::theme::scheme::signals::{Signals, in_255ths};
use crate::foundation::design::theme::scheme::vibrancy::Vibrancy;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct SpaceTint {
    pub(super) accent: Rgba,
    pub(super) ink: Option<Rgba>,
    muted_alpha: Option<f32>,
    signals: Option<Signals>,
    pub(super) mark: Option<u8>,
    pub(super) chrome: Appearance,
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
}
