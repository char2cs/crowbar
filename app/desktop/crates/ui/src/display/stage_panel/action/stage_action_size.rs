use crate::foundation::design::tokens::text::text_size;
use gpui::{Pixels, Rems, px};

use crate::display::stage_panel::action::stage_action_kind::StageActionKind;

const LARGE_HEIGHT: Pixels = px(40.0);
const LARGE_PADDING: Pixels = px(24.0);
const LARGE_TEXT: Rems = text_size::of(14.0);
const COMPACT_HEIGHT: Pixels = px(34.0);
const COMPACT_PADDING: Pixels = px(18.0);
const COMPACT_QUIET_PADDING: Pixels = px(14.0);
const COMPACT_TEXT: Rems = text_size::of(13.0);

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(super) enum StageActionSize {
    #[default]
    Large,
    Compact,
}

impl StageActionSize {
    pub(super) fn height(self) -> Pixels {
        match self {
            Self::Large => LARGE_HEIGHT,
            Self::Compact => COMPACT_HEIGHT,
        }
    }

    pub(super) fn padding(
        self,
        kind: StageActionKind,
    ) -> Pixels {
        match (self, kind) {
            (Self::Large, _) => LARGE_PADDING,
            (Self::Compact, StageActionKind::Primary) => COMPACT_PADDING,
            (Self::Compact, StageActionKind::Quiet) => COMPACT_QUIET_PADDING,
        }
    }

    pub(super) fn text(self) -> Rems {
        match self {
            Self::Large => LARGE_TEXT,
            Self::Compact => COMPACT_TEXT,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (StageActionSize, StageActionKind, [f32; 3]);

    const CASES: &[Case] = &[
        (
            StageActionSize::Large,
            StageActionKind::Primary,
            [40.0, 24.0, 14.0],
        ),
        (
            StageActionSize::Large,
            StageActionKind::Quiet,
            [40.0, 24.0, 14.0],
        ),
        (
            StageActionSize::Compact,
            StageActionKind::Primary,
            [34.0, 18.0, 13.0],
        ),
        (
            StageActionSize::Compact,
            StageActionKind::Quiet,
            [34.0, 14.0, 13.0],
        ),
    ];

    #[test]
    fn each_size_has_its_height_padding_and_text() {
        for &(size, kind, [height, padding, text]) in CASES {
            let found = (size.height(), size.padding(kind), size.text());
            assert_eq!(
                found,
                (px(height), px(padding), text_size::of(text)),
                "{size:?} {kind:?}"
            );
        }
    }
}
