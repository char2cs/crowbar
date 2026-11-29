use gpui::{
    AnyElement, App, AppContext as _, Context, ElementId, Entity, FontWeight, InteractiveElement,
    IntoElement, MouseButton, ParentElement, StatefulInteractiveElement, Styled, Subscription,
    Window, div, px,
};
use sidebar::{HostId, SearchIndex};
use ui::{Icon, IconName, Surface, TextInput, TextInputEvent, TextInputStyle, Theme};

use crate::sidebar::{ICON_LARGE, ICON_SMALL, Sidebar};

const PLACEHOLDER: &str = "Search threads";
const HEIGHT: f32 = 36.0;
const MARGIN_X: f32 = 8.0;
const MARGIN_Y: f32 = 6.0;
const PADDING_LEFT: f32 = 8.0;
const PADDING_RIGHT: f32 = 6.0;
const RADIUS: f32 = 10.0;
const GAP: f32 = 6.0;
const CLEAR: f32 = 28.0;
const CLEAR_RADIUS: f32 = 8.0;

impl Sidebar {
    pub(super) fn new_query(cx: &mut Context<'_, Self>) -> (Entity<TextInput>, Subscription) {
        let query = cx.new(|cx| {
            TextInput::new(PLACEHOLDER, cx)
                .on(Surface::Chrome)
                .style(TextInputStyle::Bare)
        });
        let typed = cx.subscribe(&query, |this, _, event: &TextInputEvent, cx| {
            this.query_event(event, cx);
        });
        (query, typed)
    }

    pub(crate) fn search_threads(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.space_list.is_none() {
            self.toggle_space_list(window, cx);
        }
        self.clear_query(cx);
        if let Some(list) = self.space_list.as_ref() {
            list.query.update(cx, |query, cx| query.focus(window, cx));
        }
    }

    pub fn data_changed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.data_moved(cx);
        let stamp = self.index_stamp();
        let stale = self.space_list.as_mut();
        if let Some(list) = stale.filter(|list| stamp.is_none() || list.indexed != stamp) {
            list.index = None;
        }
        self.refresh_hits(cx);
        cx.notify();
    }

    fn refresh_hits(
        &mut self,
        cx: &App,
    ) {
        let Some(list) = self.space_list.as_ref() else {
            return;
        };
        let query = list.query.read(cx).text().trim().to_owned();
        let unread = list.index.is_none() && !query.is_empty();
        if unread {
            self.rebuild_index();
        }
        if let Some(list) = self.space_list.as_mut() {
            list.match_query(&query);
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
        if let Some(list) = self.space_list.as_mut() {
            list.index = index;
            list.indexed = stamp;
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
                cx.notify();
            },
            TextInputEvent::Cancelled => self.cancel_search(cx),
            _ => {},
        }
    }

    fn cancel_search(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(list) = self.space_list.as_ref() else {
            return;
        };
        if list.query.read(cx).text().is_empty() {
            self.close_space_list(cx);
            return;
        }
        self.clear_query(cx);
    }

    fn clear_query(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(list) = self.space_list.as_ref() else {
            return;
        };
        list.query.update(cx, |query, cx| query.set_text("", cx));
        self.refresh_hits(cx);
        cx.notify();
    }

    pub(super) fn search_field(
        query: &Entity<TextInput>,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = &Theme::of(cx).palette(Surface::Chrome);
        let clear = (!query.read(cx).text().is_empty()).then(|| Self::clear_button(cx));
        let focused = query.clone();
        let text = div()
            .flex_1()
            .min_w_0()
            .font_weight(FontWeight::MEDIUM)
            .child(query.clone());
        div()
            .id("space-search")
            .debug_selector(|| "space-search".into())
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(px(HEIGHT))
            .mx(px(MARGIN_X))
            .my(px(MARGIN_Y))
            .pl(px(PADDING_LEFT))
            .pr(px(PADDING_RIGHT))
            .rounded(px(RADIUS))
            .bg(palette.sidebar_element_hover())
            .on_mouse_down(MouseButton::Left, move |_, window, cx| {
                window.prevent_default();
                focused.update(cx, |query, cx| query.focus(window, cx));
            })
            .child(Icon::new(IconName::MagnifyingGlass).size(ICON_LARGE))
            .child(text)
            .children(clear)
            .into_any_element()
    }

    fn clear_button(cx: &mut Context<'_, Self>) -> AnyElement {
        let palette = &Theme::of(cx).palette(Surface::Chrome);
        let soft = palette.sidebar_element_hover();
        div()
            .id(ElementId::from("space-search-clear"))
            .debug_selector(|| "space-search-clear".into())
            .flex()
            .flex_none()
            .items_center()
            .justify_center()
            .size(px(CLEAR))
            .rounded(px(CLEAR_RADIUS))
            .cursor_pointer()
            .hover(move |style| style.bg(soft))
            .child(Icon::new(IconName::X).size(ICON_SMALL))
            .on_click(cx.listener(|this, _, _, cx| this.clear_query(cx)))
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Entity, Modifiers, VisualTestContext};
    use sidebar::{SearchHit, SearchSource as _};

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::{press, shown};

    fn search(
        cx: &mut VisualTestContext,
        query: &str,
    ) {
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
    fn the_field_is_36px_with_a_6_by_8_margin(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        press(cx, "space-button");
        let field = cx.debug_bounds("space-search").expect("the field");
        let list = cx.debug_bounds("space-list").expect("the list");
        assert_eq!(field.size.height, px(36.0));
        assert_eq!(field.top() - list.top(), px(6.0));
        assert_eq!(list.right() - field.right(), px(8.0));
    }

    #[gpui::test]
    fn typing_replaces_the_spaces_with_hits(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        search(cx, "chat");
        assert_eq!(listed(cx), (false, true), "(spaces, hit)");
        assert!(cx.debug_bounds("space-list-new").is_none());
    }

    #[gpui::test]
    fn clicking_the_magnifier_types_into_the_field(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        press(cx, "space-button");
        let field = cx.debug_bounds("space-search").expect("the field");
        let magnifier = point(field.left() + px(20.0), field.center().y);
        cx.simulate_click(magnifier, Modifiers::none());
        cx.run_until_parked();
        cx.simulate_input("chat");
        cx.run_until_parked();
        assert_eq!(listed(cx), (false, true));
    }

    #[gpui::test]
    fn escape_clears_the_query_then_closes_the_list(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        search(cx, "chat");
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert_eq!(listed(cx), (true, false), "cleared");
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert_eq!(shown(cx), (false, true), "closed");
    }

    #[gpui::test]
    fn the_clear_button_shows_with_a_query_and_empties_it(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        press(cx, "space-button");
        assert!(cx.debug_bounds("space-search-clear").is_none());
        press(cx, "space-search");
        cx.simulate_input("chat");
        cx.run_until_parked();
        press(cx, "space-search-clear");
        assert_eq!(listed(cx), (true, false));
        cx.simulate_input("chat");
        cx.run_until_parked();
        assert_eq!(listed(cx), (false, true), "the field keeps the keyboard");
    }

    #[gpui::test]
    fn opening_the_list_again_starts_with_an_empty_query(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        search(cx, "chat");
        press(cx, "space-button");
        press(cx, "space-button");
        assert_eq!(listed(cx), (true, false));
    }

    #[gpui::test]
    fn a_query_with_no_hits_says_so(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        search(cx, "zzz");
        assert!(cx.debug_bounds("space-list-no-matches").is_some());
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
            this.space_list.as_ref().and_then(|list| list.hits.clone())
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
