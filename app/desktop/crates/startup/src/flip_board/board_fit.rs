use crate::flip_board::field::dot_field::ROWS;

const AROUND_THE_DOTS: f32 = 461.0;
pub(crate) const NUMBERS_HEIGHT: f32 = 34.0;
const SMALLEST_NUMBERED_CELL: f32 = 6.0;
const SMALLEST_CELL: f32 = 1.5;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) enum BoardFit {
    Numbered(f32),
    Bare(f32),
}

impl BoardFit {
    pub(crate) fn within(
        largest: f32,
        window_height: f32,
    ) -> Self {
        let spare = window_height - AROUND_THE_DOTS;
        let rows = f32::from(u16::try_from(ROWS).unwrap_or(u16::MAX));
        let numbered = (spare - NUMBERS_HEIGHT) / rows;
        if numbered >= SMALLEST_NUMBERED_CELL {
            return Self::Numbered(numbered.min(largest));
        }
        Self::Bare((spare / rows).max(SMALLEST_CELL).min(largest))
    }

    pub(crate) fn cell(self) -> f32 {
        match self {
            Self::Numbered(cell) | Self::Bare(cell) => cell,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_board_keeps_its_size_then_shrinks_then_drops_its_numbers() {
        const CASES: &[(f32, BoardFit)] = &[
            (900.0, BoardFit::Numbered(15.0)),
            (690.0, BoardFit::Numbered(15.0)),
            (625.0, BoardFit::Numbered(10.0)),
            (526.0, BoardFit::Bare(5.0)),
            (480.0, BoardFit::Bare(1.5)),
            (300.0, BoardFit::Bare(1.5)),
        ];
        for &(height, fit) in CASES {
            assert_eq!(BoardFit::within(15.0, height), fit, "{height}");
        }
    }
}
