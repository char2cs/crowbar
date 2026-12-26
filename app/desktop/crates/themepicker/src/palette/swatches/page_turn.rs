#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(super) enum PageTurn {
    Back,
    Forward,
}

impl PageTurn {
    pub(super) fn land(
        self,
        page: usize,
        count: usize,
    ) -> usize {
        match self {
            Self::Back => page.saturating_sub(1),
            Self::Forward => (page + 1).min(count.saturating_sub(1)),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_turn_stops_at_both_ends() {
        const CASES: &[(PageTurn, usize, usize)] = &[
            (PageTurn::Back, 0, 0),
            (PageTurn::Back, 3, 2),
            (PageTurn::Forward, 3, 4),
            (PageTurn::Forward, 6, 6),
        ];
        for &(turn, from, to) in CASES {
            assert_eq!(turn.land(from, 7), to, "{turn:?} from {from}");
        }
    }
}
