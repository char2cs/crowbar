use crate::intent::card::Card;
use crate::linux::x11::page_shape::rounded::Rounded;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum PageCut {
    Trimmed {
        hole: Option<Card>,
        round: Option<Rounded>,
    },
    Everything,
}
