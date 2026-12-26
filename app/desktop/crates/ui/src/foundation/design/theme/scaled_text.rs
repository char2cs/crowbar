use gpui::{Pixels, px};

use crate::foundation::design::theme::Theme;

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

#[cfg(test)]
mod tests {
    use super::*;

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
