use gpui::{AbsoluteLength, FontWeight, Pixels, px};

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
const TYPED_HEIGHT: f32 = 58.0;
const TYPED_TEXT: f32 = 18.0;
const TYPED_PADDING: f32 = 20.0;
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
    Typed,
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
            Self::Typed => TYPED_HEIGHT,
        })
    }

    pub(crate) fn padding(self) -> Pixels {
        px(match self {
            Self::Standard | Self::Outlined => STANDARD_PADDING,
            Self::Compact => COMPACT_PADDING,
            Self::Stepper => STEPPER_PADDING,
            Self::Bare | Self::Touch => 0.0,
            Self::Typed => TYPED_PADDING,
        })
    }

    pub(crate) fn radius(self) -> Pixels {
        match self {
            Self::Stepper => radius::MD,
            Self::Bare | Self::Touch | Self::Typed => px(0.0),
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
            Self::Typed => {
                let height = self.height() * theme.ui_scale().max(1.0);
                (height, self.text(theme))
            },
        }
    }

    fn text(
        self,
        theme: Theme,
    ) -> AbsoluteLength {
        match self {
            Self::Bare => text_size::of(BARE_TEXT).into(),
            Self::Touch => text_size::of(TOUCH_TEXT).into(),
            Self::Typed => px(TYPED_TEXT * theme.ui_scale()).into(),
            Self::Stepper => ScaledText::Sm.size(&theme).into(),
            Self::Standard | Self::Compact | Self::Outlined => text_size::SM.into(),
        }
    }

    pub(crate) fn bare(self) -> bool {
        matches!(self, Self::Bare | Self::Touch | Self::Typed)
    }

    pub(crate) fn family(
        self,
        theme: &Theme,
    ) -> &'static str {
        match self {
            Self::Typed => theme.mono_family(),
            _ => theme.ui_family(),
        }
    }

    pub(crate) fn weight(self) -> FontWeight {
        match self {
            Self::Bare | Self::Touch => FontWeight::MEDIUM,
            _ => FontWeight::NORMAL,
        }
    }

    pub(crate) fn shrinks_hint(self) -> bool {
        self == Self::Touch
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
            (TextInputStyle::Typed, 58.0),
        ];
        for &(style, height) in CASES {
            assert_eq!(style.height(), px(height), "{style:?}");
        }
    }

    #[test]
    fn what_is_typed_letter_by_letter_grows_with_the_text() {
        const CASES: [(f32, f32, f32); 3] =
            [(1.0, 58.0, 18.0), (2.0, 116.0, 36.0), (0.75, 58.0, 13.5)];
        for (scale, height, letters) in CASES {
            let theme = Theme::default().with_text_scale(scale);
            let sized = TextInputStyle::Typed.sized(theme, ControlScale::Base);
            assert_eq!(sized, (px(height), px(letters).into()), "{scale}");
        }
    }

    #[test]
    fn what_is_typed_letter_by_letter_stands_in_a_mono_font() {
        let theme = Theme::default();
        assert_eq!(TextInputStyle::Typed.family(&theme), theme.mono_family());
        assert_eq!(TextInputStyle::Bare.family(&theme), theme.ui_family());
        assert_eq!(TextInputStyle::Bare.weight(), FontWeight::MEDIUM);
        assert_eq!(TextInputStyle::Touch.weight(), FontWeight::MEDIUM);
        assert_eq!(TextInputStyle::Typed.weight(), FontWeight::NORMAL);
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
