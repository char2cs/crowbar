use crate::shell::SearchSpace;

/// Gives the sidebar search every space of every host.
pub trait SearchSource {
    /// Every space of every host, hosts in order, each space with its rows in tree order.
    fn search_spaces(&self) -> Vec<SearchSpace>;
}
