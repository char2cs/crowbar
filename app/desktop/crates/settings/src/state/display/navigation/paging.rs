use crate::schema::Client;
use crate::schema::Page;
use crate::schema::PageId;
use crate::schema::Schema;
use crate::state::State;
use crate::state::display::navigation::rail_move::RailMove;

fn rank(page: &Page) -> u8 {
    page.touch.as_ref().map_or(u8::MAX, |place| place.rank)
}

impl State {
    pub fn schema(&self) -> &Schema {
        &self.schema
    }

    pub fn visible_pages(&self) -> Vec<&Page> {
        let ids = self.visibility.pages();
        let shown = self.schema.pages().iter();
        let mut shown: Vec<&Page> = shown.filter(|page| ids.contains(&page.id)).collect();
        if self.client != Client::Desktop {
            shown.sort_by_key(|page| (page.group(), rank(page)));
        }
        shown
    }

    pub fn page_label<'a>(
        &self,
        page: &'a Page,
    ) -> &'a str {
        match (&self.client, &page.touch) {
            (Client::Touch { .. }, Some(place)) => place.label,
            _ => page.label(),
        }
    }

    pub fn visible_page(
        &self,
        id: &PageId,
    ) -> Option<&Page> {
        self.schema
            .page(id)
            .filter(|page| self.visibility.pages().contains(&page.id))
    }

    pub fn page(&self) -> Option<&Page> {
        self.visible_page(self.navigation.active())
    }

    pub fn select_page(
        &mut self,
        id: &PageId,
    ) {
        if self.searching() {
            return;
        }
        let visible: Vec<&PageId> = self.visibility.pages().iter().collect();
        self.navigation.select(id, &visible);
    }

    pub fn move_selection(
        &mut self,
        movement: RailMove,
    ) {
        if self.searching() {
            return;
        }
        let visible: Vec<&PageId> = self.visibility.pages().iter().collect();
        self.navigation.step(movement, &visible);
    }

    pub fn query(&self) -> &str {
        &self.query
    }

    pub fn set_query(
        &mut self,
        query: &str,
    ) {
        query.clone_into(&mut self.query);
        self.refresh();
    }

    fn searching(&self) -> bool {
        !self.query.trim().is_empty()
    }
}

#[cfg(test)]
mod tests {
    use crate::schema::Page;
    use crate::schema::PageId;
    use crate::state::display::navigation::rail_move::RailMove;
    use crate::state::test_support::{engine_row, state};

    #[test]
    fn rail_selection_and_keyboard_movement() {
        let mut state = state();
        state.move_selection(RailMove::Next);
        assert_eq!(state.page().map(Page::label), Some("Browser"));
        state.move_selection(RailMove::Last);
        assert_eq!(state.page().map(Page::label), Some("Keybindings"));
        state.select_page(&PageId::from("appearance"));
        assert_eq!(state.page().map(Page::label), Some("Appearance"));
        assert_eq!(state.visible_pages().len(), 3);
    }

    #[test]
    fn search_filters_pages_and_moves_the_selection_off_a_hidden_page() {
        let mut state = state();
        state.set_query("search engine");
        let labels: Vec<&str> = state
            .visible_pages()
            .iter()
            .map(|page| page.label())
            .collect();
        assert_eq!(labels, ["Browser"]);
        assert_eq!(
            state.page().map(Page::label),
            Some("Browser"),
            "selection follows the only match"
        );
        assert!(state.row_visible(&engine_row()));
        state.set_query("zzz");
        assert_eq!(state.visible_pages().len(), 0);
        assert!(state.page().is_none(), "no match shows no page");
        state.set_query("");
        state.select_page(&PageId::from("browser"));
        state.set_query("font");
        assert_eq!(
            state.page().map(Page::label),
            Some("Appearance"),
            "a search lands on the first page it leaves, even when the selected one stays"
        );
        state.set_query("");
        assert_eq!(state.visible_pages().len(), 3);
        assert_eq!(state.query(), "");
    }

    #[test]
    fn a_search_keeps_its_first_page_selected() {
        const CASES: &[(&str, &str, &str)] = &[
            ("font", "browser", "Appearance"),
            ("", "browser", "Browser"),
        ];
        for &(query, picked, shown) in CASES {
            let mut state = state();
            state.set_query(query);
            state.select_page(&PageId::from(picked));
            state.move_selection(RailMove::First);
            state.select_page(&PageId::from(picked));
            assert_eq!(state.page().map(Page::label), Some(shown), "{query:?}");
        }
    }
}
