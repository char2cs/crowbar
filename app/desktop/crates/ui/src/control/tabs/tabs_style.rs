use gpui::{BoxShadow, Div, Hsla, Pixels, Styled, div, px};

use crate::foundation::Appearance;
use crate::foundation::Palette;
use crate::foundation::design::tokens::opacity;
use crate::foundation::design::tokens::shadow;
use crate::foundation::design::tokens::space::radius;

const PILL_HEIGHT: f32 = 30.0;
const SEGMENT_HEIGHT: f32 = 30.0;
const PILL_REST_TEXT: f32 = 0.7;
const SEGMENT_REST_TEXT: f32 = 0.72;
const PILL_ICON_GAP: f32 = 6.0;
const SEGMENT_ICON_GAP: f32 = 6.0;
const PILL_TRACK_RADIUS: Pixels = px(12.0);

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
#[non_exhaustive]
pub enum TabsStyle {
    #[default]
    Pill,
    Segmented,
}

fn no_fainter_than(
    solved: Hsla,
    designed: Hsla,
) -> Hsla {
    if solved.a > designed.a {
        return solved;
    }
    designed
}

fn pill_shadow(appearance: Appearance) -> Vec<BoxShadow> {
    match appearance {
        Appearance::Light => shadow::tab(),
        Appearance::Dark => Vec::new(),
    }
}

impl TabsStyle {
    pub(crate) fn tab_height(self) -> f32 {
        match self {
            Self::Pill => PILL_HEIGHT,
            Self::Segmented => SEGMENT_HEIGHT,
        }
    }

    pub(crate) fn pill(
        self,
        look: (&Palette, Appearance),
    ) -> Div {
        let (palette, appearance) = look;
        match self {
            Self::Pill => div()
                .rounded(radius::LG)
                .bg(palette.sidebar_selected())
                .shadow(pill_shadow(appearance)),
            Self::Segmented => div()
                .rounded(radius::MD)
                .bg(palette.background())
                .shadow(shadow::sm(opacity::PERCENT_5)),
        }
    }

    pub(crate) fn track_radius(self) -> Pixels {
        match self {
            Self::Pill => PILL_TRACK_RADIUS,
            Self::Segmented => radius::LG,
        }
    }

    pub(crate) fn tab_radius(self) -> Pixels {
        match self {
            Self::Pill => radius::LG,
            Self::Segmented => radius::MD,
        }
    }

    pub(crate) fn track(
        self,
        palette: &Palette,
    ) -> Hsla {
        match self {
            Self::Pill => palette.sidebar_element_hover(),
            Self::Segmented => palette.muted(),
        }
    }

    pub(crate) fn rest_text(
        self,
        palette: &Palette,
    ) -> Hsla {
        match self {
            Self::Pill => no_fainter_than(
                palette.muted_foreground(),
                palette.foreground().opacity(PILL_REST_TEXT),
            ),
            Self::Segmented => palette.muted_foreground().opacity(SEGMENT_REST_TEXT),
        }
    }

    pub(crate) fn icon_gap(self) -> f32 {
        match self {
            Self::Pill => PILL_ICON_GAP,
            Self::Segmented => SEGMENT_ICON_GAP,
        }
    }

    pub(crate) fn active_text(
        self,
        palette: &Palette,
    ) -> Hsla {
        match self {
            Self::Pill => palette.sidebar_selected_foreground(),
            Self::Segmented => palette.foreground(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::foundation::SpaceTint;
    use crate::foundation::Surface;
    use crate::foundation::Theme;

    type Look = (f32, Hsla, Hsla, f32, Hsla);

    fn look(
        style: TabsStyle,
        palette: &Palette,
    ) -> Look {
        (
            style.tab_height(),
            style.track(palette),
            style.rest_text(palette),
            style.icon_gap(),
            style.active_text(palette),
        )
    }

    #[test]
    fn each_style_draws_its_develop_recipe() {
        let palette = &Theme::default().palette(Surface::Chrome);
        let cases: [(TabsStyle, Look); 2] = [
            (
                TabsStyle::Pill,
                (
                    30.0,
                    palette.sidebar_element_hover(),
                    palette.foreground().opacity(0.7),
                    6.0,
                    palette.sidebar_selected_foreground(),
                ),
            ),
            (
                TabsStyle::Segmented,
                (
                    30.0,
                    palette.muted(),
                    palette.muted_foreground().opacity(0.72),
                    6.0,
                    palette.foreground(),
                ),
            ),
        ];
        for (style, expected) in cases {
            assert_eq!(look(style, palette), expected, "{style:?}");
        }
    }

    #[test]
    fn a_pill_label_at_rest_is_never_fainter_than_the_muted_ink_solved_for_the_chrome() {
        let ink = gpui::rgb(0x0022_1133);
        let tint = SpaceTint::of(ink, Appearance::Light)
            .with_ink(ink)
            .with_muted_alpha(0.92);
        let themed = Theme::default().with_tint(tint).palette(Surface::Chrome);
        let rest = TabsStyle::Pill.rest_text(&themed);
        assert_eq!(rest, themed.muted_foreground());
    }

    #[test]
    fn only_the_light_pill_casts_a_shadow() {
        let cases = [(Appearance::Light, 1), (Appearance::Dark, 0)];
        for (appearance, shadows) in cases {
            assert_eq!(pill_shadow(appearance).len(), shadows, "{appearance:?}");
        }
    }
}
