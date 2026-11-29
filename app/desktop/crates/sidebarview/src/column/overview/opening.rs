use gpui::{Context, KeyDownEvent, ScrollHandle, Window};
use sidebar::{Editing, Visibility};
use ui::{Motion, Spring};

use crate::column::overview::scroll_settle::ScrollSettle;
use crate::column::overview::search::Search;
use crate::column::overview::{OPEN, Overview, SHUT, Shares, TUNING};
use crate::panels::Outcome;
use crate::sidebar::Sidebar;

const ESCAPE: &str = "escape";

impl Sidebar {
    pub(crate) fn open_overview(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.is_overview_open() {
            return;
        }
        if self.panel.visibility() == Visibility::Closed {
            self.toggle(window, cx);
        }
        if self.inline.is_some() {
            window.blur(cx);
        }
        let search = Self::new_search(cx);
        let focus = cx.focus_handle();
        focus.focus(window, cx);
        let overview = self.overview.get_or_insert_with(|| Overview {
            spring: Spring::resting(SHUT, TUNING),
            search: Search::default(),
            menu: None,
            icon: None,
            settle: None,
            focus: focus.clone(),
            lone: ScrollHandle::new(),
            browsed: None,
        });
        (overview.search, overview.focus, overview.settle) = (search, focus, None);
        let at = (self.clock.now(), Motion::of(cx));
        overview.spring.release((OPEN, 0.0), at.0, at.1);
        cx.notify();
    }

    pub(crate) fn close_overview(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.is_overview_open() {
            return;
        }
        self.commit_space_rename(cx);
        if let Some(overview) = self.overview.as_mut() {
            overview.browsed = None;
        }
        let settle = self.scroll_settle();
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        if let Some(overview) = self.overview.as_mut() {
            overview.settle = settle;
            overview.spring.release((SHUT, 0.0), now, motion);
        }
        cx.notify();
    }

    pub(crate) fn toggle_overview(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.is_overview_open() {
            self.close_overview(cx);
            return;
        }
        self.open_overview(window, cx);
    }

    pub(crate) fn overview_key(
        &mut self,
        event: &KeyDownEvent,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if event.keystroke.key != ESCAPE || !self.is_overview_open() {
            return;
        }
        cx.stop_propagation();
        self.cancel_search(cx);
    }

    pub(crate) fn is_overview_open(&self) -> bool {
        self.overview.as_ref().is_some_and(Overview::is_open)
    }

    pub(crate) fn overview_shares(&self) -> Option<Shares> {
        let overview = self.overview.as_ref()?;
        Some(Shares(overview.spring.value()))
    }

    pub(crate) fn step_overview(
        &mut self,
        window: &mut Window,
    ) {
        let now = self.clock.now();
        let Some(overview) = self.overview.as_mut() else {
            return;
        };
        overview.spring.step(now);
        if overview.spring.is_running() {
            window.request_animation_frame();
        }
        if let Some(settle) = overview.settle.as_ref() {
            settle.apply(overview.spring.value());
        }
        if overview.has_left() {
            self.overview = None;
        }
    }

    fn scroll_settle(&mut self) -> Option<ScrollSettle> {
        let project = self.data.active_project()?;
        let handle = self.scrolls.of_space(&project);
        let leaving = self.new_tail().height();
        let share = self.overview.as_ref()?.spring.value();
        ScrollSettle::of(handle, leaving, share)
    }

    fn commit_space_rename(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if matches!(self.tree.editing(), Editing::RenamingProject(_)) {
            self.finish_edit(Outcome::Confirm, cx);
            self.finish_edit(Outcome::Cancel, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{Entity, VisualTestContext};

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::{context_press, press};

    const FRAME: Duration = Duration::from_millis(16);

    fn is_open(cx: &mut VisualTestContext) -> bool {
        cx.debug_bounds("space-search").is_some()
    }

    fn still(cx: &mut VisualTestContext) {
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
    }

    #[gpui::test]
    fn the_space_button_opens_the_view_and_closes_it(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        still(cx);
        assert!(!is_open(cx));
        press(cx, "space-button");
        assert!(is_open(cx), "opened");
        press(cx, "space-button");
        assert!(!is_open(cx), "closed");
    }

    fn stopped(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) -> Rc<Cell<Instant>> {
        let reading = Rc::new(Cell::new(Instant::now()));
        let seen = Rc::clone(&reading);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || seen.get()));
        reading
    }

    fn frames(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
        time: &Cell<Instant>,
        count: usize,
    ) {
        for _ in 0..count {
            time.set(time.get() + FRAME);
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
        }
    }

    fn head_height(cx: &mut VisualTestContext) -> f32 {
        let head = cx.debug_bounds("overview-head");
        head.map_or(0.0, |head| f32::from(head.size.height))
    }

    #[gpui::test]
    fn the_view_springs_open_and_shut_from_where_it_is(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let time = stopped(&sidebar, cx);
        press(cx, "space-button");
        assert_eq!(head_height(cx), 0.0, "at the first frame");
        frames(&sidebar, cx, &time, 4);
        let middle = head_height(cx);
        assert!(middle > 0.0 && middle < 40.0, "{middle}");
        sidebar.update(cx, Sidebar::close_overview);
        cx.run_until_parked();
        assert_eq!(head_height(cx), middle, "no jump");
        frames(&sidebar, cx, &time, 2);
        assert!(head_height(cx) < middle);
        sidebar.update_in(cx, Sidebar::open_overview);
        frames(&sidebar, cx, &time, 120);
        assert_eq!(head_height(cx), 40.0);
        sidebar.update(cx, Sidebar::close_overview);
        frames(&sidebar, cx, &time, 120);
        assert!(
            sidebar.read_with(cx, |this, _| this.overview.is_none()),
            "dropped"
        );
    }

    #[gpui::test]
    fn closing_commits_the_name_typed_in_a_space_row(cx: &mut TestAppContext) {
        answer_menus_with(cx, Some(vec![0]));
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        still(cx);
        press(cx, "space-button");
        context_press(cx, "space-row-website");
        cx.simulate_input("Atlas");
        press(cx, "space-button");
        let renamed = Command::RenameProject {
            project: ProjectId::from("website"),
            name: "Atlas".into(),
        };
        assert_eq!(recorder.sent(), vec![renamed]);
        assert!(sidebar.read_with(cx, |this, _| this.inline.is_none()));
    }

    #[gpui::test]
    fn opening_commits_a_name_being_typed_in_the_tree(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        still(cx);
        sidebar.update_in(cx, |this, window, cx| {
            window.activate_window();
            this.apply(Intent::StartRename(RowId::from("chat")), window, cx);
        });
        cx.run_until_parked();
        cx.simulate_input("Fresh");
        press(cx, "space-button");
        let sent = recorder.sent();
        let renamed =
            matches!(sent.as_slice(), [Command::Rename { name, .. }] if name.contains("Fresh"));
        assert!(renamed, "{sent:?}");
        assert!(sidebar.read_with(cx, |this, _| this.inline.is_none()));
    }
}
