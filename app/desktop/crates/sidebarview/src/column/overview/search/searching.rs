use gpui::{App, AppContext as _, Context, KeyDownEvent, Window};
use sidebar::{HostId, SearchIndex};
use ui::{Surface, TextInput, TextInputEvent, TextInputStyle};

use crate::column::overview::search::Search;
use crate::sidebar::Sidebar;

const PLACEHOLDER: &str = "Search threads";

impl Sidebar {
    pub(in crate::column::overview) fn new_search(cx: &mut Context<'_, Self>) -> Search {
        let query = cx.new(|cx| {
            TextInput::new(PLACEHOLDER, cx)
                .on(Surface::Chrome)
                .style(TextInputStyle::Bare)
        });
        let typed = cx.subscribe(&query, |this, _, event: &TextInputEvent, cx| {
            this.query_event(event, cx);
        });
        Search {
            query: Some((query, typed)),
            ..Search::default()
        }
    }

    pub(crate) fn search_threads(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.open_overview(window, cx);
        self.clear_query(cx);
        if let Some(overview) = self.overview.as_mut() {
            overview.forget_lost_keyboard(window, cx);
        }
        self.claim_keyboard(window, cx);
        let query = self.overview.as_ref().and_then(|view| view.search.query());
        if let Some(query) = query {
            query.update(cx, |query, cx| query.focus(window, cx));
        }
    }

    pub fn data_changed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.lists.reasons.borrow_mut().clear();
        self.data_moved(cx);
        let stamp = self.index_stamp();
        let stale = self.overview.as_mut().map(|view| &mut view.search);
        if let Some(search) = stale.filter(|search| stamp.is_none() || search.indexed != stamp) {
            search.index = None;
        }
        self.refresh_hits(cx);
        cx.notify();
    }

    fn refresh_hits(
        &mut self,
        cx: &App,
    ) {
        let Some(overview) = self.overview.as_ref() else {
            return;
        };
        let Some(query) = overview.search.typed(cx) else {
            return;
        };
        if overview.search.index.is_none() && !query.is_empty() {
            self.rebuild_index();
        }
        if let Some(overview) = self.overview.as_mut() {
            overview.search.match_query(&query);
        }
    }

    fn index_stamp(&self) -> Option<(u64, HostId)> {
        self.data.revision().zip(self.data.shown_host())
    }

    fn rebuild_index(&mut self) {
        let index = self
            .data
            .shown_host()
            .map(|shown| SearchIndex::new(&self.data.search_spaces(), &shown));
        let stamp = self.index_stamp();
        if let Some(overview) = self.overview.as_mut() {
            overview.search.index = index;
            overview.search.indexed = stamp;
        }
    }

    fn query_event(
        &mut self,
        event: &TextInputEvent,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            TextInputEvent::Changed(_) => {
                self.refresh_hits(cx);
                self.choose_first_hit();
                cx.notify();
            },
            TextInputEvent::Submitted => self.pick_chosen(cx),
            TextInputEvent::Cancelled => self.cancel_search(cx),
            _ => {},
        }
    }

    fn choose_first_hit(&mut self) {
        if let Some(overview) = self.overview.as_mut() {
            overview.search.choose(0);
        }
    }

    pub(in crate::column::overview) fn walk_hits(
        &mut self,
        event: &KeyDownEvent,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(search) = self.overview.as_mut().map(|view| &mut view.search) else {
            return;
        };
        if event.keystroke.modifiers.modified() {
            return;
        }
        let at = match event.keystroke.key.as_str() {
            "up" => search.chosen.saturating_sub(1),
            "down" => search.chosen + 1,
            _ => return,
        };
        search.choose(at);
        cx.stop_propagation();
        cx.notify();
    }

    fn pick_chosen(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let search = self.overview.as_ref().map(|view| &view.search);
        if let Some(hit) = search.and_then(|search| search.chosen_hit().cloned()) {
            self.pick_hit(&hit, cx);
        }
    }

    pub(in crate::column::overview) fn cancel_search(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let typed = self
            .overview
            .as_ref()
            .and_then(|view| view.search.query())
            .is_some_and(|query| !query.read(cx).text().is_empty());
        if !typed {
            self.close_overview(cx);
            return;
        }
        self.clear_query(cx);
    }

    pub(in crate::column::overview) fn clear_query(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let query = self.overview.as_ref().and_then(|view| view.search.query());
        let Some(query) = query else {
            return;
        };
        query.update(cx, |query, cx| query.set_text("", cx));
        self.refresh_hits(cx);
        cx.notify();
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Entity, VisualTestContext};
    use sidebar::{SearchHit, SearchSource as _};

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::press;

    fn search(
        cx: &mut VisualTestContext,
        query: &str,
    ) {
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input(query);
        cx.run_until_parked();
    }

    fn listed(cx: &mut VisualTestContext) -> (bool, bool) {
        let spaces = cx.debug_bounds("space-row-inv").is_some();
        (spaces, cx.debug_bounds("space-hit-chat").is_some())
    }

    #[gpui::test]
    fn typing_replaces_the_spaces_with_hits(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        search(cx, "chat");
        assert_eq!(listed(cx), (false, true), "(spaces, hit)");
    }

    #[gpui::test]
    fn a_query_with_no_hits_says_so(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        search(cx, "zzz");
        assert!(cx.debug_bounds("overview-no-matches").is_some());
    }

    #[gpui::test]
    fn a_blank_query_never_reads_search_rows(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        search(cx, "  ");
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
        assert_eq!(recorder.searches(), 0);
        assert!(cx.debug_bounds("space-row-inv").is_some());
    }

    #[gpui::test]
    fn drawing_again_does_not_reread_search_rows(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        search(cx, "chat");
        for _ in 0..2 {
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
        }
        assert_eq!(recorder.searches(), 1);
    }

    #[gpui::test]
    fn changed_data_under_a_cleared_query_is_read_with_the_next_one(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        search(cx, "chat");
        press(cx, "space-search-clear");
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
        assert_eq!(recorder.searches(), 1, "nothing shows, nothing is read");
        press(cx, "space-search");
        cx.simulate_input("chat");
        cx.run_until_parked();
        assert_eq!(recorder.searches(), 2);
        assert_eq!(listed(cx), (false, true));
    }

    fn matches(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) -> Rc<[SearchHit]> {
        let hits = sidebar.read_with(cx, |this, _| {
            this.overview.as_ref().and_then(|view| view.search.hits())
        });
        hits.expect("a query with hits")
    }

    #[gpui::test]
    fn drawing_again_does_not_match_again(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        search(cx, "chat");
        let first = matches(&sidebar, cx);
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        assert!(Rc::ptr_eq(&first, &matches(&sidebar, cx)));
        cx.simulate_input("z");
        cx.run_until_parked();
        assert!(!Rc::ptr_eq(&first, &matches(&sidebar, cx)), "a new query");
    }

    #[gpui::test]
    fn the_index_is_built_once_for_one_revision_and_shown_host(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        recorder.at_revision(1);
        search(cx, "later");
        let built = recorder.searches();
        let changed = |cx: &mut VisualTestContext| {
            sidebar.update(cx, Sidebar::data_changed);
            cx.run_until_parked();
            recorder.searches() - built
        };
        assert_eq!([changed(cx), changed(cx)], [0, 0], "nothing moved");
        recorder.at_revision(2);
        assert_eq!([changed(cx), changed(cx)], [1, 1], "new data");
        recorder.show_host("elsewhere");
        assert_eq!([changed(cx), changed(cx)], [2, 2], "another host");
    }

    #[gpui::test]
    fn changed_data_rebuilds_the_index(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        search(cx, "later");
        let mut space = DemoShell::rich().search_spaces().remove(0);
        space.rows.retain(|row| row.id == RowId::from("chat"));
        space.rows[0].label = "later".into();
        recorder.also_search(space);
        assert!(cx.debug_bounds("space-hit-chat").is_none(), "not read yet");
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
        assert!(cx.debug_bounds("space-hit-chat").is_some());
    }
}
