mod hit_row;
mod search_field;
mod searching;

pub(super) use hit_row::no_matches;

use std::rc::Rc;

use gpui::{App, Entity, ScrollStrategy, Subscription, UniformListScrollHandle};
use sidebar::{HostId, SearchHit, SearchIndex};
use ui::TextInput;

#[derive(Debug, Default)]
pub(super) struct Search {
    query: Option<(Entity<TextInput>, Subscription)>,
    index: Option<SearchIndex>,
    indexed: Option<(u64, HostId)>,
    hits: Option<Rc<[SearchHit]>>,
    chosen: usize,
    pub(super) scroll: UniformListScrollHandle,
}

impl Search {
    pub(super) fn query(&self) -> Option<Entity<TextInput>> {
        self.query.as_ref().map(|(query, _)| query.clone())
    }

    pub(super) fn hits(&self) -> Option<Rc<[SearchHit]>> {
        self.hits.clone()
    }

    pub(super) fn chosen(&self) -> usize {
        self.chosen
    }

    fn chosen_hit(&self) -> Option<&SearchHit> {
        self.hits.as_ref()?.get(self.chosen)
    }

    fn choose(
        &mut self,
        at: usize,
    ) {
        self.chosen = self.within_hits(at);
        self.scroll
            .scroll_to_item(self.chosen, ScrollStrategy::Nearest);
    }

    fn within_hits(
        &self,
        at: usize,
    ) -> usize {
        let count = self.hits.as_ref().map_or(0, |hits| hits.len());
        at.min(count.saturating_sub(1))
    }

    fn typed(
        &self,
        cx: &App,
    ) -> Option<String> {
        let (query, _) = self.query.as_ref()?;
        Some(query.read(cx).text().trim().to_owned())
    }

    fn match_query(
        &mut self,
        query: &str,
    ) {
        let index = self.index.as_ref();
        let found = || index.map_or_else(Vec::new, |index| index.matching(query));
        self.hits = (!query.is_empty()).then(|| found().into());
        self.chosen = self.within_hits(self.chosen);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_blank_query_shows_the_tree_and_any_other_one_shows_hits() {
        let mut search = Search::default();
        search.match_query("demo");
        assert_eq!(search.hits().map(|hits| hits.len()), Some(0));
        search.match_query("");
        assert!(search.hits().is_none());
    }
}
