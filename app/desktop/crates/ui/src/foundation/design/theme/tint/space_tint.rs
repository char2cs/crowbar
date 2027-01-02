use gpui::Rgba;

use crate::foundation::design::theme::palette::Palette;
use crate::foundation::design::theme::scheme::appearance::Appearance;
use crate::foundation::design::theme::scheme::signals::{Signals, in_255ths};
use crate::foundation::design::theme::scheme::vibrancy::Vibrancy;
use crate::foundation::design::theme::tint::color_mix::{mix, raised_from};

const INK_ON_A_VEIL: f32 = 0.15;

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
        (vibrancy, appearance): (Vibrancy, Appearance),
    ) -> Palette {
        if vibrancy == Vibrancy::None || self.pane_alpha >= 1.0 {
            return *base;
        }
        let veil = Rgba {
            a: self.pane_alpha,
            ..base.pane_chrome_bg
        };
        let seen = Palette {
            pane_chrome_bg: veil,
            ..*base
        };
        if vibrancy == Vibrancy::Translucent {
            return seen;
        }
        let quiet = mix(
            base.muted_foreground.into(),
            base.foreground.into(),
            INK_ON_A_VEIL,
        );
        let card = self
            .solid
            .map(|solid| raised_from(solid.blend(veil), appearance));
        Palette {
            muted_foreground: quiet.into(),
            card: card.unwrap_or(base.card),
            ..seen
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
        let cases = [
            (Vibrancy::None, 1.0),
            (Vibrancy::Translucent, 0.5),
            (Vibrancy::Veiled, 0.5),
        ];
        for (vibrancy, alpha) in cases {
            let found = tint.on_window(
                &Palette::base(Appearance::Light),
                (vibrancy, Appearance::Light),
            );
            let pane = found.pane_chrome_bg().a;
            assert!((pane - alpha).abs() < f32::EPSILON, "{vibrancy:?}: {pane}");
        }
    }

    #[test]
    fn quiet_words_are_stronger_on_a_veil_and_as_ever_on_what_is_plain() {
        let base = Palette::base(Appearance::Light);
        let tint = SpaceTint::of(hex(0x1122_33ff), Appearance::Light);
        let cases = [
            (0.8, Vibrancy::Veiled, true),
            (1.0, Vibrancy::Veiled, false),
            (0.8, Vibrancy::Translucent, false),
            (0.8, Vibrancy::None, false),
        ];
        for (alpha, vibrancy, is_stronger) in cases {
            let found = tint
                .with_pane_alpha(alpha)
                .on_window(&base, (vibrancy, Appearance::Light));
            let darker = found.muted_foreground().l < base.muted_foreground().l;
            assert_eq!(darker, is_stronger, "{alpha} {vibrancy:?}");
        }
    }
}
