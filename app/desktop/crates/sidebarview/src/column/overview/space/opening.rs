pub(in crate::column::overview) mod borrowed;
pub(in crate::column::overview) mod heading;
mod keyboard;
mod opener;
mod stepping;
mod travel;

pub(crate) use opener::Opener;

use gpui::{App, Context, Focusable as _, KeyDownEvent, Window};
use sidebar::{Editing, Visibility};
use ui::Theme;

use crate::column::overview::space::opening::borrowed::Borrowed;
use crate::column::overview::space::opening::heading::Heading;
use crate::column::overview::{OPEN, Overview, SHUT};
use crate::panels::Outcome;
use crate::sidebar::{Event, Sidebar};

const ESCAPE: &str = "escape";

impl Sidebar {
    pub(crate) fn open_overview(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.open_overview_from(Opener::Field, window, cx);
    }

    pub(crate) fn open_overview_from(
        &mut self,
        opener: Opener,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.is_overview_open() {
            return;
        }
        self.raise_overview((opener, Heading::Open), window, cx);
        self.claim_keyboard(window, cx);
        self.release_overview((OPEN, 0.0), cx);
    }

    pub(in crate::column::overview) fn raise_overview(
        &mut self,
        (opener, heading): (Opener, Heading),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.panel.visibility() == Visibility::Closed {
            self.toggle(window, cx);
        }
        let search = Self::new_search(cx);
        let focus = cx.focus_handle();
        let field = search.query().map(|query| query.focus_handle(cx));
        let overview = self
            .overview
            .get_or_insert_with(|| Overview::new((opener, heading), focus.clone()));
        (overview.search, overview.claim) = (search, field);
        overview.focus = focus;
    }

    pub(in crate::column::overview) fn claim_keyboard(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(overview) = self.overview.as_mut() else {
            return;
        };
        let Some(field) = overview.claim.take() else {
            return;
        };
        if self.inline.is_some() {
            window.blur(cx);
        }
        if overview.borrowed.is_none() {
            overview.borrowed = Some(Borrowed::now(window, cx));
            cx.emit(Event::KeyboardTaken);
        }
        field.focus(window, cx);
    }

    pub(crate) fn close_overview(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.is_overview_open() {
            self.leave_overview(0.0, cx);
        }
    }

    pub(in crate::column::overview) fn leave_overview(
        &mut self,
        velocity: f32,
        cx: &mut Context<'_, Self>,
    ) {
        self.commit_space_rename(cx);
        self.forget_looking(cx);
        self.start_leaving(cx);
        if let Some(overview) = self.overview.as_mut() {
            overview.want_keyboard_again(cx);
        }
        self.release_overview((SHUT, velocity), cx);
    }

    pub(in crate::column::overview) fn start_leaving(
        &mut self,
        cx: &App,
    ) {
        let leaving = |view: &Overview| matches!(view.heading, Heading::Leaving(_));
        if self.overview.as_ref().is_none_or(leaving) {
            return;
        }
        let settle = self.scroll_settle(Theme::app(cx).ui_scale());
        if let Some(overview) = self.overview.as_mut() {
            overview.heading = Heading::Leaving(overview.progress());
            overview.settle = settle;
        }
    }

    fn forget_looking(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(overview) = self.overview.as_mut() else {
            return;
        };
        let searched = overview.search.hits().is_some();
        if searched {
            self.clear_query(cx);
            self.fade_in(cx);
        }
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
        self.open_by_press(Opener::Field, window, cx);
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

    type Way = (&'static str, fn(&Entity<Sidebar>, &mut VisualTestContext));

    const WAYS: [Way; 3] = [
        ("space button", |_, cx| press(cx, "space-button")),
        ("host button", |_, cx| press(cx, "sidebar-hosts")),
        ("search command", |sidebar, cx| {
            sidebar.update_in(cx, Sidebar::search);
            cx.run_until_parked();
        }),
    ];

    fn focus_the_handle(
        this: &mut Sidebar,
        window: &mut gpui::Window,
        cx: &mut gpui::Context<'_, Sidebar>,
    ) -> gpui::FocusHandle {
        window.activate_window();
        this.handle_focus.focus(window, cx);
        this.handle_focus.clone()
    }

    #[gpui::test]
    fn every_way_of_opening_types_into_search_and_gives_back(cx: &mut TestAppContext) {
        for (name, way) in WAYS {
            let (_, sidebar, cx) = open(&mut *cx, DemoShell::rich());
            still(cx);
            let before = sidebar.update_in(cx, focus_the_handle);
            cx.run_until_parked();
            way(&sidebar, cx);
            cx.simulate_input("chat");
            cx.run_until_parked();
            assert!(cx.debug_bounds("space-hit-chat").is_some(), "{name}");
            sidebar.update(cx, Sidebar::close_overview);
            cx.run_until_parked();
            let focused = cx.update(|window, cx| window.focused(cx));
            assert_eq!(focused, Some(before), "{name}");
        }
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
