use gpui::{BoxShadow, Hsla, Pixels, Rems, hsla, point, px};

use crate::foundation::design::tokens::opacity;
use crate::foundation::design::tokens::space::radius;
use crate::foundation::design::tokens::space::spacing;
use crate::foundation::design::tokens::space::stroke;
use crate::foundation::design::tokens::text::text_size;

const DROP_OFFSET: Pixels = px(24.0);
const DROP_BLUR: Pixels = px(70.0);
const DROP_SPREAD: Pixels = px(-20.0);
const DROP_ALPHA: f32 = 115.0 / 255.0;

pub(super) fn sheet_shadow(ring: Hsla) -> Vec<BoxShadow> {
    let drop = BoxShadow {
        color: hsla(0.0, 0.0, 0.0, DROP_ALPHA),
        offset: point(px(0.0), DROP_OFFSET),
        blur_radius: DROP_BLUR,
        spread_radius: DROP_SPREAD,
        inset: false,
    };
    let line = BoxShadow {
        color: ring,
        offset: point(px(0.0), px(0.0)),
        blur_radius: px(0.0),
        spread_radius: stroke::HAIRLINE,
        inset: false,
    };
    vec![drop, line]
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
#[non_exhaustive]
pub enum DialogStyle {
    #[default]
    App,
    Plain,
}

impl DialogStyle {
    pub fn title_size(self) -> Rems {
        match self {
            Self::App => text_size::SM,
            Self::Plain => text_size::XL,
        }
    }

    pub fn title_line(self) -> Rems {
        match self {
            Self::App => text_size::of(f32::from(spacing::STEP_3_5)),
            Self::Plain => text_size::XL,
        }
    }

    pub fn corner(self) -> Pixels {
        match self {
            Self::App | Self::Plain => radius::PANE,
        }
    }

    pub fn header_padding(self) -> (Pixels, Pixels) {
        match self {
            Self::App => (spacing::STEP_4, spacing::STEP_3),
            Self::Plain => (spacing::STEP_6, spacing::STEP_6),
        }
    }

    pub fn footer_padding(self) -> (Pixels, Pixels) {
        match self {
            Self::App => (spacing::STEP_4, spacing::STEP_3),
            Self::Plain => (spacing::STEP_6, spacing::STEP_4),
        }
    }

    pub fn footer_wash(self) -> f32 {
        match self {
            Self::App => 0.5,
            Self::Plain => opacity::PERCENT_72,
        }
    }

    pub fn body_padding(self) -> Pixels {
        match self {
            Self::App => spacing::STEP_4,
            Self::Plain => px(0.0),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (DialogStyle, f32, f32, f32, f32);

    #[test]
    fn each_style_has_the_metrics_of_its_react_component() {
        const CASES: &[Case] = &[
            (DialogStyle::App, 14.0, 14.0, 16.0, 16.0),
            (DialogStyle::Plain, 20.0, 20.0, 16.0, 0.0),
        ];
        for &(style, size, line, corner, body) in CASES {
            assert_eq!(
                f32::from(style.title_size().to_pixels(px(16.0))),
                size,
                "{style:?} size"
            );
            assert_eq!(
                f32::from(style.title_line().to_pixels(px(16.0))),
                line,
                "{style:?} line"
            );
            assert_eq!(f32::from(style.corner()), corner, "{style:?} corner");
            assert_eq!(f32::from(style.body_padding()), body, "{style:?} body");
        }
    }

    #[test]
    fn only_the_plain_footer_is_washed_at_72_percent() {
        assert!((DialogStyle::App.footer_wash() - 0.5).abs() < f32::EPSILON);
        assert!((DialogStyle::Plain.footer_wash() - 0.72).abs() < f32::EPSILON);
    }

    #[test]
    fn the_sheet_drops_a_shadow_and_rings_itself_with_the_border_colour() {
        let ring = hsla(0.5, 0.5, 0.5, 0.5);
        let shadows = sheet_shadow(ring);
        let drawn: Vec<(f32, f32, f32)> = shadows
            .iter()
            .map(|s| {
                (
                    s.offset.y.into(),
                    s.blur_radius.into(),
                    s.spread_radius.into(),
                )
            })
            .collect();
        assert_eq!(drawn, [(24.0, 70.0, -20.0), (0.0, 0.0, 1.0)]);
        assert_eq!(shadows.last().map(|s| s.color), Some(ring));
    }

    #[test]
    fn plain_chrome_is_roomier_than_the_app_chrome() {
        let (app, plain) = (DialogStyle::App, DialogStyle::Plain);
        assert!(plain.header_padding().1 > app.header_padding().1);
        assert!(plain.footer_padding().0 > app.footer_padding().0);
    }
}
