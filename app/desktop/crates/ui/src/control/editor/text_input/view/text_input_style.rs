use gpui::{AbsoluteLength, Pixels, px};

use crate::foundation::ControlScale;
use crate::foundation::ScaledText;
use crate::foundation::Theme;
use crate::foundation::design::tokens::space::radius;
use crate::foundation::design::tokens::text::text_size;

const STANDARD_HEIGHT: f32 = 32.0;
const COMPACT_HEIGHT: f32 = 28.0;
const STEPPER_HEIGHT: f32 = 24.0;
const BARE_HEIGHT: f32 = 20.0;
const BARE_TEXT: f32 = 13.0;
const TOUCH_HEIGHT: f32 = 44.0;
const TOUCH_TEXT: f32 = 17.0;
const STANDARD_PADDING: f32 = 10.0;
const COMPACT_PADDING: f32 = 9.0;
const STEPPER_PADDING: f32 = 4.0;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
#[non_exhaustive]
pub enum TextInputStyle {
    #[default]
    Standard,
    Compact,
    Stepper,
    Bare,
    Touch,
    Outlined,
}

impl TextInputStyle {
    pub fn height(self) -> Pixels {
        px(match self {
            Self::Standard | Self::Outlined => STANDARD_HEIGHT,
            Self::Compact => COMPACT_HEIGHT,
            Self::Stepper => STEPPER_HEIGHT,
            Self::Bare => BARE_HEIGHT,
            Self::Touch => TOUCH_HEIGHT,
        })
    }

    pub(crate) fn padding(self) -> Pixels {
        px(match self {
            Self::Standard | Self::Outlined => STANDARD_PADDING,
            Self::Compact => COMPACT_PADDING,
            Self::Stepper => STEPPER_PADDING,
            Self::Bare | Self::Touch => 0.0,
        })
    }

    pub(crate) fn radius(self) -> Pixels {
        match self {
            Self::Stepper => radius::MD,
            Self::Bare | Self::Touch => px(0.0),
            Self::Standard | Self::Compact | Self::Outlined => radius::LG,
        }
    }

    pub(crate) fn sized(
        self,
        theme: Theme,
        point: ControlScale,
    ) -> (Pixels, AbsoluteLength) {
        match self {
            Self::Standard | Self::Compact | Self::Outlined => {
                (self.height() + point.growth(), point.text().into())
            },
            Self::Stepper | Self::Bare | Self::Touch => (self.height(), self.text(theme)),
        }
    }

    fn text(
        self,
        theme: Theme,
    ) -> AbsoluteLength {
        match self {
            Self::Bare => text_size::of(BARE_TEXT).into(),
            Self::Touch => text_size::of(TOUCH_TEXT).into(),
            Self::Stepper => ScaledText::Sm.size(&theme).into(),
            Self::Standard | Self::Compact | Self::Outlined => text_size::SM.into(),
        }
    }

    pub(crate) fn bare(self) -> bool {
        matches!(self, Self::Bare | Self::Touch)
    }

    pub(crate) fn centered(self) -> bool {
        self == Self::Stepper
    }
}

#[cfg(test)]
mod tests {
    use gpui::{App, AppContext as _, ParentElement as _, Styled as _, TestAppContext, px};

    use super::*;
    use crate::testing::test_support::probe::measure;
    use crate::{IconName, TextInput};

    fn field_of(
        style: TextInputStyle,
        cx: &mut App,
    ) -> gpui::Div {
        let input = cx.new(|cx| {
            TextInput::new("x", cx)
                .style(style)
                .leading_icon(IconName::MagnifyingGlass)
        });
        gpui::div().w(px(120.0)).child(input)
    }

    #[test]
    fn heights_follow_the_style() {
        const CASES: &[(TextInputStyle, f32)] = &[
            (TextInputStyle::Standard, 32.0),
            (TextInputStyle::Outlined, 32.0),
            (TextInputStyle::Compact, 28.0),
            (TextInputStyle::Stepper, 24.0),
            (TextInputStyle::Bare, 20.0),
            (TextInputStyle::Touch, 44.0),
        ];
        for &(style, height) in CASES {
            assert_eq!(style.height(), px(height), "{style:?}");
        }
    }

    #[test]
    fn only_the_stepper_is_centred() {
        assert!(TextInputStyle::Stepper.centered());
        assert!(!TextInputStyle::Compact.centered());
    }

    #[gpui::test]
    fn a_stepper_squeezed_into_a_settings_row_shows_a_hundred_whole(cx: &mut TestAppContext) {
        const SETTINGS_ROW_FIELD: f32 = 40.0;
        crate::control::editor::test_support::field::install(cx);
        let (input, cx) =
            cx.add_window_view(|_, cx| TextInput::new("", cx).style(TextInputStyle::Stepper));
        cx.simulate_resize(gpui::size(px(SETTINGS_ROW_FIELD), px(100.0)));
        cx.update(|_, cx| input.update(cx, |input, cx| input.set_text("100", cx)));
        cx.run_until_parked();
        assert_eq!(input.read_with(cx, |input, _| input.scroll), px(0.0));
    }

    #[gpui::test]
    fn the_rendered_field_has_the_style_height(cx: &mut TestAppContext) {
        const CASES: &[(TextInputStyle, f32)] = &[
            (TextInputStyle::Compact, 28.0),
            (TextInputStyle::Stepper, 24.0),
        ];
        for &(style, height) in CASES {
            let bounds = measure(cx, move |_, cx| field_of(style, cx));
            assert_eq!(f32::from(bounds.size.height), height, "{style:?}");
        }
    }
}
