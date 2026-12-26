use std::cmp::Ordering;
use std::ops::RangeInclusive;

use crate::flip_board::board_run::BoardRun;
use crate::flip_board::field::lit::Lit;
use crate::flip_board::field::tone::Tone;
use crate::flip_board::field::wave::Wave;

pub(crate) const BLOCK: u32 = 7;

const MARK_ACROSS: RangeInclusive<u32> = 2..=4;
const MARK_STROKE: RangeInclusive<u32> = 1..=7;
const MARK_POINT: RangeInclusive<u32> = 9..=11;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) struct Dot {
    pub(crate) tone: Tone,
    pub(crate) lit: Lit,
}

pub(crate) fn goal(
    cell: (u32, u32),
    board: (u32, BoardRun),
    wave: Wave,
) -> Dot {
    let ((column, row), (current, run)) = (cell, board);
    let (block, x) = (column / BLOCK, column % BLOCK);
    let (tone, lit) = match (block.cmp(&current), run) {
        (Ordering::Less, _) => (Tone::Ink, Lit::Lit),
        (Ordering::Greater, _) => (Tone::Ink, Lit::Dark),
        (Ordering::Equal, BoardRun::Running) => (Tone::Accent, wave.over((x, row))),
        (Ordering::Equal, BoardRun::Failed) => (marked(x, row), Lit::Lit),
    };
    Dot { tone, lit }
}

fn marked(
    x: u32,
    row: u32,
) -> Tone {
    let stroke = MARK_STROKE.contains(&row) || MARK_POINT.contains(&row);
    if MARK_ACROSS.contains(&x) && stroke {
        return Tone::Mark;
    }
    Tone::Wash
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;

    type Case = ((u32, u32), BoardRun, Wave, (Tone, Lit));

    const START: Wave = Wave::At(Duration::ZERO);

    const CASES: &[Case] = &[
        ((0, 0), BoardRun::Running, START, (Tone::Ink, Lit::Lit)),
        ((14, 0), BoardRun::Running, START, (Tone::Ink, Lit::Dark)),
        ((7, 0), BoardRun::Running, START, (Tone::Accent, Lit::Dark)),
        ((8, 1), BoardRun::Running, START, (Tone::Accent, Lit::Lit)),
        (
            (7, 0),
            BoardRun::Running,
            Wave::Still,
            (Tone::Accent, Lit::Lit),
        ),
        (
            (9, 1),
            BoardRun::Failed,
            Wave::Still,
            (Tone::Mark, Lit::Lit),
        ),
        (
            (9, 8),
            BoardRun::Failed,
            Wave::Still,
            (Tone::Wash, Lit::Lit),
        ),
        (
            (7, 1),
            BoardRun::Failed,
            Wave::Still,
            (Tone::Wash, Lit::Lit),
        ),
    ];

    #[test]
    fn each_cell_aims_for_its_block_s_state() {
        for &(cell, run, wave, (tone, lit)) in CASES {
            let dot = goal(cell, (1, run), wave);
            assert_eq!((dot.tone, dot.lit), (tone, lit), "{cell:?} {run:?}");
        }
    }
}
