use gpui::{Pixels, px};

const NARROW_AT: Pixels = px(620.0);
const RAIL: Pixels = px(208.0);
const NARROW_RAIL: Pixels = px(52.0);
const RAIL_INSET: Pixels = px(12.0);
const NARROW_RAIL_INSET: Pixels = px(8.0);
const BODY_INSET: Pixels = px(24.0);
const NARROW_BODY_INSET: Pixels = px(14.0);
const BODY_FOOT: Pixels = px(24.0);
const NARROW_BODY_FOOT: Pixels = px(12.0);

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(crate) enum PaneWidth {
    #[default]
    Wide,
    Narrow,
}

impl PaneWidth {
    pub(crate) fn of(pane: Pixels) -> Self {
        if pane <= NARROW_AT {
            return Self::Narrow;
        }
        Self::Wide
    }

    pub(crate) fn rail(self) -> Pixels {
        match self {
            Self::Wide => RAIL,
            Self::Narrow => NARROW_RAIL,
        }
    }

    pub(crate) fn rail_inset(self) -> Pixels {
        match self {
            Self::Wide => RAIL_INSET,
            Self::Narrow => NARROW_RAIL_INSET,
        }
    }

    pub(crate) fn body_inset(self) -> Pixels {
        match self {
            Self::Wide => BODY_INSET,
            Self::Narrow => NARROW_BODY_INSET,
        }
    }

    pub(crate) fn body_foot(self) -> Pixels {
        match self {
            Self::Wide => BODY_FOOT,
            Self::Narrow => NARROW_BODY_FOOT,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_pane_of_620_or_less_is_narrow() {
        const CASES: &[(f32, PaneWidth)] = &[
            (400.0, PaneWidth::Narrow),
            (620.0, PaneWidth::Narrow),
            (621.0, PaneWidth::Wide),
        ];
        for &(pane, width) in CASES {
            assert_eq!(PaneWidth::of(px(pane)), width, "{pane}");
        }
    }
}
