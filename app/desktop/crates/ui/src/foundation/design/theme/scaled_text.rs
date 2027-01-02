use gpui::{Pixels, px};

use crate::foundation::design::theme::Theme;
use crate::foundation::design::theme::variant::{DEFAULT_UI_FONT_SIZE, MIN_UI_FONT_SIZE};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ScaledText {
    Xs,
    Sm,
    Base,
    Lg,
    Xl,
}

const SIZE_XS: f32 = 11.0;
const SIZE_SM: f32 = 12.0;
const SIZE_BASE: f32 = 14.0;
const SIZE_LG: f32 = 16.0;
const SIZE_XL: f32 = 20.0;
const LEAST_TEXT_SCALE: f32 = MIN_UI_FONT_SIZE / DEFAULT_UI_FONT_SIZE;

impl ScaledText {
    pub fn size(
        self,
        theme: &Theme,
    ) -> Pixels {
        let base = match self {
            Self::Xs => SIZE_XS,
            Self::Sm => SIZE_SM,
            Self::Base => SIZE_BASE,
            Self::Lg => SIZE_LG,
            Self::Xl => SIZE_XL,
        };
        px(base * theme.ui_scale())
    }
}

impl Theme {
    pub const LARGEST_TEXT_SCALE: f32 = 53.0 / 17.0;
    pub const ACCESSIBILITY_TEXT_SCALE: f32 = 28.0 / 17.0 - 0.01;

    #[must_use]
    pub fn with_text_scale(
        self,
        scale: f32,
    ) -> Self {
        Self {
            ui_scale: scale.clamp(LEAST_TEXT_SCALE, Self::LARGEST_TEXT_SCALE),
            ..self
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_scale_is_kept_within_what_can_be_read() {
        let largest = Theme::LARGEST_TEXT_SCALE;
        for (scale, want) in [
            (1.0, 1.0),
            (1.2, 1.2),
            (3.0, 3.0),
            (largest, largest),
            (4.0, largest),
            (0.1, 10.0 / 15.0),
        ] {
            let found = Theme::default().with_text_scale(scale).ui_scale();
            assert!((found - want).abs() < 1e-4, "{scale}: {found}");
        }
    }

    #[test]
    fn ui_text_scales_with_the_setting() {
        const CASES: &[(ScaledText, f32, f32)] = &[
            (ScaledText::Xs, 15.0, 11.0),
            (ScaledText::Sm, 15.0, 12.0),
            (ScaledText::Base, 15.0, 14.0),
            (ScaledText::Sm, 30.0, 19.2),
            (ScaledText::Xl, 12.0, 16.0),
        ];
        for &(size, setting, expected) in CASES {
            let theme = Theme::default().with_ui_font_size(setting);
            let actual: f32 = size.size(&theme).into();
            assert!(
                (actual - expected).abs() < 1e-4,
                "{size:?} at {setting}: {actual}"
            );
        }
    }
}
