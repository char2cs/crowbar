use std::rc::Rc;

use sidebar::VisibleRow;

use crate::column::overview::host_note::HostAction;
use crate::sidebar::ROW_PITCH;

const GAP: f32 = 6.0;
const NOTE: f32 = 32.0;

#[derive(Debug, Clone, PartialEq)]
pub(in crate::column::overview) enum TailLine {
    Gap,
    Space { nth: usize },
    Notice { nth: usize },
    Row { nth: usize, visible: VisibleRow },
    HostNote(Rc<str>),
    HostAction(HostAction),
    NewSpace,
}

impl TailLine {
    pub(super) fn height(&self) -> f32 {
        match self {
            Self::Gap => GAP,
            Self::HostNote(_) => NOTE,
            Self::Space { .. }
            | Self::Notice { .. }
            | Self::Row { .. }
            | Self::HostAction(_)
            | Self::NewSpace => ROW_PITCH,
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
            TailLine::NewSpace,
        ];
        for line in rows {
            assert_eq!(line.height(), 40.0, "{line:?}");
        }
        assert_eq!(TailLine::Gap.height(), 6.0);
    }
}
