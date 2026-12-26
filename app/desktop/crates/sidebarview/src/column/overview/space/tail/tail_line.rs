use std::rc::Rc;

use sidebar::VisibleRow;

use crate::column::overview::host::HostAction;
use crate::sidebar::{reason_height, row_pitch};

const GAP: f32 = 6.0;
pub(super) const UNDER_ITS_SPACE: u8 = 1;
const NOTE: f32 = 32.0;

#[derive(Debug, Clone, PartialEq)]
pub(in crate::column::overview) enum TailLine {
    Gap,
    Space {
        nth: usize,
    },
    Notice {
        nth: usize,
    },
    Operation {
        nth: usize,
    },
    Row {
        nth: usize,
        visible: VisibleRow,
        reason_lines: u8,
    },
    HostNote(Rc<str>),
    HostAction(HostAction),
}

impl TailLine {
    pub(super) fn space_nth(&self) -> Option<usize> {
        match self {
            Self::Space { nth }
            | Self::Notice { nth }
            | Self::Operation { nth }
            | Self::Row { nth, .. } => Some(*nth),
            Self::Gap | Self::HostNote(_) | Self::HostAction(_) => None,
        }
    }

    pub(super) fn height(
        &self,
        ui_scale: f32,
    ) -> f32 {
        match self {
            Self::Gap => GAP,
            Self::HostNote(_) => NOTE,
            Self::Row { reason_lines, .. } => {
                row_pitch(ui_scale) + reason_height(*reason_lines, ui_scale)
            },
            Self::Space { .. }
            | Self::Notice { .. }
            | Self::Operation { .. }
            | Self::HostAction(_) => row_pitch(ui_scale),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_row_kind_is_one_row_pitch() {
        let rows = [
            TailLine::Space { nth: 0 },
            TailLine::Notice { nth: 0 },
            TailLine::Operation { nth: 0 },
        ];
        for line in rows {
            assert_eq!(line.height(1.0), 40.0, "{line:?}");
        }
        let grown = TailLine::Space { nth: 0 }.height(1.6);
        assert!((grown - 61.6).abs() < 1e-3, "{grown}");
        assert_eq!(TailLine::Gap.height(1.0), 6.0);
    }
}
