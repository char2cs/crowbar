use crate::theme::preset::pages;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum PageTurn {
    Back,
    Forward,
}

impl PageTurn {
    pub fn land(
        self,
        page: usize,
    ) -> usize {
        match self {
            Self::Back => page.saturating_sub(1),
            Self::Forward => last_page().min(page + 1),
        }
    }

    pub fn is_possible(
        self,
        page: usize,
    ) -> bool {
        self.land(page) != page
    }
}

pub fn last_page() -> usize {
    pages().len().saturating_sub(1)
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
            assert_eq!(turn.land(from), to, "{turn:?} from {from}");
            assert_eq!(turn.is_possible(from), from != to, "{turn:?} from {from}");
        }
    }
}
