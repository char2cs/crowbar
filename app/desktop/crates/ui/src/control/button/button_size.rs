use gpui::{FontWeight, Pixels, Rems, px};

use crate::foundation::ControlScale;
use crate::foundation::design::tokens::space::radius;
use crate::foundation::design::tokens::space::spacing;
use crate::foundation::design::tokens::text::text_size;

const ICON_XL: Pixels = px(18.0);
const SLIM_TEXT: Rems = text_size::of(12.5);
const BASE_ICON_GROWTH: f32 = 2.0;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
#[non_exhaustive]
pub enum ButtonSize {
    Xs,
    Sm,
    #[default]
    Md,
    Lg,
    Xl,
    Slim,
}

impl ButtonSize {
    pub fn height(self) -> Pixels {
        match self {
            Self::Xs => spacing::STEP_6,
            Self::Sm | Self::Slim => spacing::STEP_7,
            Self::Md => spacing::STEP_8,
            Self::Lg => spacing::STEP_9,
            Self::Xl => spacing::STEP_10,
        }
    }

    pub fn padding_x(self) -> Pixels {
        match self {
            Self::Xs => spacing::STEP_1_5,
            Self::Sm => spacing::STEP_2,
            Self::Md => spacing::STEP_2_5,
            Self::Lg | Self::Slim => spacing::STEP_3,
            Self::Xl => spacing::STEP_3_5,
        }
    }

    pub fn gap(self) -> Pixels {
        match self {
            Self::Xs => spacing::STEP_1,
            Self::Sm | Self::Slim => spacing::STEP_1_5,
            _ => spacing::STEP_2,
        }
    }

    pub fn text(self) -> Rems {
        match self {
            Self::Xs => text_size::XS,
            Self::Xl => text_size::BASE,
            Self::Slim => SLIM_TEXT,
            _ => text_size::SM,
        }
    }

    pub fn icon(self) -> Pixels {
        match self {
            Self::Xs | Self::Slim => spacing::STEP_3_5,
            Self::Xl => ICON_XL,
            _ => spacing::STEP_4,
        }
    }

    pub(crate) fn sized(
        self,
        scale: ControlScale,
    ) -> (Pixels, Rems, Pixels) {
        if scale == ControlScale::Sm || self == Self::Slim {
            return (self.height(), self.text(), self.icon());
        }
        let text = match self {
            Self::Xs => text_size::SM,
            Self::Xl => text_size::LG,
            _ => text_size::BASE,
        };
        (
            self.height() + scale.growth(),
            text,
            self.icon() + px(BASE_ICON_GROWTH),
        )
    }

    pub fn radius(self) -> Pixels {
        match self {
            Self::Xs | Self::Slim => radius::MD,
            _ => radius::LG,
        }
    }

    pub(crate) fn weight(self) -> FontWeight {
        if self == Self::Slim {
            return FontWeight::NORMAL;
        }
        FontWeight::MEDIUM
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_slim_button_keeps_its_metrics_on_any_window() {
        let metrics = (px(28.0), text_size::of(12.5), px(14.0));
        for scale in [ControlScale::Sm, ControlScale::Base] {
            assert_eq!(ButtonSize::Slim.sized(scale), metrics, "{scale:?}");
        }
        assert_eq!(ButtonSize::Slim.padding_x(), px(12.0));
        assert_eq!(ButtonSize::Slim.radius(), px(8.0));
        assert_eq!(ButtonSize::Slim.weight(), FontWeight::NORMAL);
    }

    #[test]
    fn heights_match_the_spec() {
        let cases = [
            (ButtonSize::Xs, 24.0, 6.0, 14.0),
            (ButtonSize::Sm, 28.0, 8.0, 16.0),
            (ButtonSize::Md, 32.0, 10.0, 16.0),
            (ButtonSize::Lg, 36.0, 12.0, 16.0),
            (ButtonSize::Xl, 40.0, 14.0, 18.0),
        ];
        for (size, height, padding, icon) in cases {
            assert_eq!(f32::from(size.height()), height, "{size:?} height");
            assert_eq!(f32::from(size.padding_x()), padding, "{size:?} padding");
            assert_eq!(f32::from(size.icon()), icon, "{size:?} icon");
            let sm = size.sized(ControlScale::Sm);
            assert_eq!(sm, (size.height(), size.text(), size.icon()), "{size:?} sm");
            let (base_height, _, base_icon) = size.sized(ControlScale::Base);
            assert_eq!(f32::from(base_height), height + 4.0, "{size:?} base height");
            assert_eq!(f32::from(base_icon), icon + 2.0, "{size:?} base icon");
        }
    }
}
