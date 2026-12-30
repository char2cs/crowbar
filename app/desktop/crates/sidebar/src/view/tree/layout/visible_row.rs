use crate::session::Attention;
use crate::session::Expansion;
use crate::view::tree::removal::Hold;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct VisibleRow {
    pub index: usize,
    pub expansion: Expansion,
    pub removal: Option<Hold>,
    pub inside: Attention,
}
