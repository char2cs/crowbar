use crate::ide::pane_group::PaneGroup;
use crate::ide::pane_group::ide_spread::IdeSpread;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum EditorView {
    Closed,
    Open,
    Cover,
}

impl EditorView {
    #[must_use]
    pub fn of(group: &PaneGroup) -> Self {
        if !group.editor_open() {
            return Self::Closed;
        }
        match group.spread {
            IdeSpread::Beside => Self::Open,
            IdeSpread::Cover => Self::Cover,
        }
    }

    #[must_use]
    pub fn flipped(self) -> Self {
        match self {
            Self::Closed => Self::Open,
            Self::Open | Self::Cover => Self::Closed,
        }
    }

    #[must_use]
    pub fn spread_flipped(self) -> Self {
        match self {
            Self::Closed => Self::Closed,
            Self::Open => Self::Cover,
            Self::Cover => Self::Open,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn closing_flips_both_open_looks_and_spreading_flips_between_them() {
        let cases = [
            (EditorView::Closed, EditorView::Open, EditorView::Closed),
            (EditorView::Open, EditorView::Closed, EditorView::Cover),
            (EditorView::Cover, EditorView::Closed, EditorView::Open),
        ];
        for (view, flipped, spread) in cases {
            assert_eq!(view.flipped(), flipped, "{view:?} toggled");
            assert_eq!(view.spread_flipped(), spread, "{view:?} spread");
        }
    }
}
