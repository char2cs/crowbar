use gpui::{Pixels, px};

const NARROW_AT: Pixels = px(620.0);
const BROAD_AT: Pixels = px(1040.0);
const RAIL: Pixels = px(208.0);
const NARROW_RAIL: Pixels = px(52.0);
const RAIL_INSET: Pixels = px(12.0);
const NARROW_RAIL_INSET: Pixels = px(8.0);
const BODY_INSET: Pixels = px(24.0);
const NARROW_BODY_INSET: Pixels = px(14.0);
const BODY_FOOT: Pixels = px(24.0);
const NARROW_BODY_FOOT: Pixels = px(12.0);
pub(crate) const COLUMN: Pixels = px(640.0);

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(crate) enum PaneWidth {
    Broad,
    #[default]
    Wide,
    Narrow,
}

impl PaneWidth {
    pub(crate) fn of(pane: Pixels) -> Self {
        if pane <= NARROW_AT {
            return Self::Narrow;
        }
        if pane < BROAD_AT {
            return Self::Wide;
        }
        Self::Broad
    }

    pub(crate) fn is_narrow(self) -> bool {
        self == Self::Narrow
    }

    pub(crate) fn room(
        self,
        pane: Pixels,
    ) -> Pixels {
        let taken = self.rail() + self.body_inset() + self.body_inset();
        (pane - taken).min(COLUMN)
    }

    pub(crate) fn rail(self) -> Pixels {
        match self {
            Self::Broad | Self::Wide => RAIL,
            Self::Narrow => NARROW_RAIL,
        }
    }

    pub(crate) fn rail_inset(self) -> Pixels {
        match self {
            Self::Broad | Self::Wide => RAIL_INSET,
            Self::Narrow => NARROW_RAIL_INSET,
        }
    }

    pub(crate) fn body_inset(self) -> Pixels {
        match self {
            Self::Broad | Self::Wide => BODY_INSET,
            Self::Narrow => NARROW_BODY_INSET,
        }
    }

    pub(crate) fn body_foot(self) -> Pixels {
        match self {
            Self::Broad | Self::Wide => BODY_FOOT,
            Self::Narrow => NARROW_BODY_FOOT,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_pane_of_620_or_less_is_narrow_and_one_of_1040_or_more_is_broad() {
        const CASES: &[(f32, PaneWidth, f32)] = &[
            (400.0, PaneWidth::Narrow, 320.0),
            (620.0, PaneWidth::Narrow, 540.0),
            (621.0, PaneWidth::Wide, 365.0),
            (1039.0, PaneWidth::Wide, 640.0),
            (1040.0, PaneWidth::Broad, 640.0),
        ];
        for &(pane, width, room) in CASES {
            assert_eq!(PaneWidth::of(px(pane)), width, "{pane}");
            assert_eq!(width.room(px(pane)), px(room), "{pane}");
        }
    }
}
