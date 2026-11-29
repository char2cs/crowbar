use crate::shell::SearchSpace;

pub trait SearchSource {
    fn search_spaces(&self) -> Vec<SearchSpace>;
}
