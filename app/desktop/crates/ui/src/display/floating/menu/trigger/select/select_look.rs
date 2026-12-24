use crate::foundation::design::tokens::text::text_size;
use gpui::{BoxShadow, Hsla, Pixels, Rems, px};

use crate::foundation::Appearance;
use crate::foundation::ControlScale;
use crate::foundation::Palette;
use crate::foundation::design::tokens::opacity;
use crate::foundation::design::tokens::shadow;
use crate::foundation::design::tokens::space::radius;
use crate::foundation::design::tokens::space::spacing;

const FIELD_WIDTH: f32 = 144.0;
const SLIM_WIDTH: f32 = 150.0;
const SLIM_HEIGHT: f32 = 28.0;
const SLIM_PADDING: f32 = 9.0;
const SLIM_TEXT: f32 = 12.5;
const SLIM_ICON: f32 = 12.0;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(super) enum SelectLook {
    #[default]
    Field,
    Slim,
}

impl SelectLook {
    pub(super) fn min_width(self) -> Pixels {
        match self {
            Self::Field => px(FIELD_WIDTH),
            Self::Slim => px(SLIM_WIDTH),
        }
    }

    pub(super) fn height(
        self,
        field: Pixels,
        scale: ControlScale,
    ) -> Pixels {
        match self {
            Self::Field => field + scale.growth(),
            Self::Slim => px(SLIM_HEIGHT),
        }
    }

    pub(super) fn padding(self) -> Pixels {
        match self {
            Self::Field => spacing::STEP_2_5,
            Self::Slim => px(SLIM_PADDING),
        }
    }

    pub(super) fn radius(self) -> Pixels {
        match self {
            Self::Field => radius::LG,
            Self::Slim => radius::MD,
        }
    }

    pub(super) fn text(
        self,
        scale: ControlScale,
    ) -> Rems {
        match self {
            Self::Field => scale.text(),
            Self::Slim => text_size::of(SLIM_TEXT),
        }
    }

    pub(super) fn icon(
        self,
        scale: ControlScale,
    ) -> Pixels {
        match self {
            Self::Field => scale.icon(),
            Self::Slim => px(SLIM_ICON),
        }
    }

    pub(super) fn fill(
        self,
        appearance: Appearance,
        palette: &Palette,
    ) -> Hsla {
        match (self, appearance) {
            (Self::Slim, _) => palette.popover(),
            (Self::Field, Appearance::Light) => palette.background(),
            (Self::Field, Appearance::Dark) => palette.input().opacity(opacity::DARK_INPUT),
        }
    }

    pub(super) fn shadow(self) -> Vec<BoxShadow> {
        match self {
            Self::Field => shadow::xs(opacity::PERCENT_5),
            Self::Slim => Vec::new(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_field_look_grows_on_a_small_window() {
        let heights = |look: SelectLook| look.height(px(28.0), ControlScale::Base);
        assert_eq!(heights(SelectLook::Field), px(32.0));
        assert_eq!(heights(SelectLook::Slim), px(28.0));
    }
}
