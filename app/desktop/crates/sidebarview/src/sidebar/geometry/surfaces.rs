use gpui::{Context, Window};
use sidebar::{Mode, Visibility};
use ui::Motion;

use crate::sidebar::Sidebar;
use crate::sidebar::geometry::Geometry;

impl Sidebar {
    pub fn is_drawer_open(
        &self,
        window: &Window,
    ) -> bool {
        self.geometry(window).is_drawer()
    }

    pub fn shows_files(
        &self,
        window: &Window,
    ) -> bool {
        let geometry = self.geometry(window);
        let files = self.shown_mode() == Mode::Files && !self.is_overview_open();
        files && (geometry.is_docked() || geometry.is_drawer())
    }

    pub(crate) fn shown_mode(&self) -> Mode {
        let panels = self.data.extension_panels();
        self.scope.shown(&self.mode, (self.data.focus(), &panels))
    }

    pub fn dismiss_drawer(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.is_open() {
            return;
        }
        self.peek.slide_to(0.0, Motion::of(cx));
        self.panel.toggle();
        self.panel_changed(cx);
    }

    pub(crate) fn panel_changed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.panel.visibility() == Visibility::Closed {
            self.close_overview(cx);
            self.withdraw_panel(cx);
        }
        self.changed(cx);
    }

    pub fn search(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.shows_files(window) {
            self.search_files(window, cx);
            return;
        }
        if self.scope.is_window_wide() {
            self.search_threads(window, cx);
            return;
        }
        self.reveal_files(window, cx);
        self.search_files(window, cx);
    }

    fn reveal_files(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.is_open() {
            self.toggle(window, cx);
        }
        self.set_mode(Mode::Files, cx);
    }

    fn search_files(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match self.search.as_ref() {
            Some(search) => search.field.update(cx, |field, cx| field.focus(window, cx)),
            None => self.open_file_search(window, cx),
        }
    }

    fn is_open(&self) -> bool {
        self.panel.visibility() == Visibility::Open
    }

    fn geometry(
        &self,
        window: &Window,
    ) -> Geometry {
        let container = Self::container_width(window);
        Geometry::new(container, self.live_width(container), self.panel)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{px, size};

    use super::*;
    use crate::test_support::prelude::*;

    type Case = (&'static str, f32, Mode, (bool, bool));

    const CASES: &[Case] = &[
        ("docked chats", 1200.0, Mode::Chats, (false, false)),
        ("docked files", 1200.0, Mode::Files, (false, true)),
        ("files in a drawer", 600.0, Mode::Files, (true, true)),
        ("chats in a drawer", 600.0, Mode::Chats, (true, false)),
    ];

    fn shown(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> (bool, bool) {
        sidebar.update_in(cx, |this, window, _| {
            (this.is_drawer_open(window), this.shows_files(window))
        })
    }

    #[gpui::test]
    fn the_drawer_and_the_files_tree_show_by_window_width_and_mode(cx: &mut TestAppContext) {
        for (name, width, mode, wanted) in CASES {
            let (_, sidebar, cx) = open(&mut *cx, DemoShell::reference());
            cx.simulate_resize(size(px(*width), px(800.0)));
            sidebar.update(cx, |this, cx| this.set_mode(mode.clone(), cx));
            assert_eq!(shown(&sidebar, cx), *wanted, "{name}");
        }
    }

    #[gpui::test]
    fn escape_on_the_drawer_closes_it_and_nothing_shows(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        cx.simulate_resize(size(px(600.0), px(800.0)));
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        sidebar.update(cx, Sidebar::dismiss_drawer);
        assert_eq!(shown(&sidebar, cx), (false, false));
    }

    fn found(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> (bool, bool) {
        let list = cx.debug_bounds("space-search").is_some();
        (list, sidebar.read_with(cx, |this, _| this.search.is_some()))
    }

    fn search(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) {
        sidebar.update_in(cx, Sidebar::search);
        cx.run_until_parked();
    }

    fn types_a_query(cx: &mut gpui::VisualTestContext) -> bool {
        cx.simulate_input("chat");
        cx.run_until_parked();
        cx.debug_bounds("space-hit-chat").is_some()
    }

    #[gpui::test]
    fn search_opens_the_thread_list_with_its_field_focused(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        search(&sidebar, cx);
        assert_eq!(found(&sidebar, cx), (true, false), "(list, file search)");
        assert!(types_a_query(cx), "the field has the keyboard");
    }

    #[gpui::test]
    fn search_stays_in_a_showing_files_tree(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        cx.run_until_parked();
        search(&sidebar, cx);
        assert_eq!(found(&sidebar, cx), (false, true), "(list, file search)");
        assert!(sidebar.read_with(cx, |this, _| this.overview.is_none()));
    }

    #[gpui::test]
    fn search_takes_the_thread_list_when_files_mode_has_nothing_to_show(cx: &mut TestAppContext) {
        let unfocused = DemoShell::rich().with_focus(sidebar::Focus::Nothing);
        let (_, sidebar, cx) = open(cx, unfocused);
        sidebar.update(cx, |this, cx| {
            this.mode = Mode::Files;
            this.changed(cx);
        });
        cx.run_until_parked();
        assert_eq!(shown(&sidebar, cx), (false, false), "the chats panel");
        search(&sidebar, cx);
        assert_eq!(found(&sidebar, cx), (true, false), "(list, file search)");
        assert!(types_a_query(cx), "the field has the keyboard");
    }

    #[gpui::test]
    fn search_reopens_a_hidden_sidebar(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update_in(cx, Sidebar::toggle);
        cx.run_until_parked();
        search(&sidebar, cx);
        assert!(sidebar.read_with(cx, |this, _| this.is_open()), "reopened");
        assert_eq!(found(&sidebar, cx), (true, false), "(list, file search)");
        assert!(types_a_query(cx), "the field has the keyboard");
    }

    #[gpui::test]
    fn search_in_a_chat_sidebar_reveals_the_files_tree_and_searches_it(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open_chat(cx, with_changes_panel(DemoShell::rich()));
        sidebar.update(cx, |this, cx| this.set_mode(changes_mode(), cx));
        cx.run_until_parked();
        search(&sidebar, cx);
        assert_eq!(found(&sidebar, cx), (false, true), "(list, file search)");
        let state = sidebar.read_with(cx, |this, _| (this.is_open(), this.mode.clone()));
        assert_eq!(state, (true, Mode::Files));
        assert!(sidebar.read_with(cx, |this, _| this.overview.is_none()));
    }

    #[gpui::test]
    fn search_again_refocuses_the_open_list(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        search(&sidebar, cx);
        assert!(types_a_query(cx), "first query");
        sidebar.update_in(cx, |_, window, cx| window.blur(cx));
        search(&sidebar, cx);
        assert_eq!(found(&sidebar, cx), (true, false), "not toggled shut");
        assert!(cx.debug_bounds("space-hit-chat").is_none(), "cleared");
        assert!(types_a_query(cx), "focused again");
    }

    #[gpui::test]
    fn the_space_list_hides_the_files_tree(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        sidebar.update_in(cx, Sidebar::toggle_overview);
        assert_eq!(shown(&sidebar, cx), (false, false));
    }
}
