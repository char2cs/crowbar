use sidebar::{SearchSource, SearchSpace};

use crate::reads::search_rows;
use crate::sidebar_view::SidebarView;

impl SearchSource for SidebarView {
    fn search_spaces(&self) -> Vec<SearchSpace> {
        self.hub.read(search_rows::of)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::live::{Hub, SettingsSlot};
    use crate::test_support::state;

    #[test]
    fn the_view_searches_the_spaces_of_the_shared_state() {
        let (state, _) = state();
        let view = SidebarView::new(
            Hub::new(state, Arc::new(|| {})),
            SettingsSlot::default(),
            crate::test_support::extensions(),
        );
        let names: Vec<String> = view
            .search_spaces()
            .into_iter()
            .map(|space| space.project.name)
            .collect();
        assert_eq!(names, vec!["Demo".to_owned()]);
    }
}
