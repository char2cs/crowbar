use crate::gesture::search::Search;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub struct List {
    pub space: usize,
    pub search: Search,
}
