mod browsing;
mod gesture;
mod host_note;
mod opening;
mod picking;
mod rail;
mod scroll_settle;
mod search;
mod shares;
mod space_head;
mod tail;
mod view;

pub(crate) use opening::Opener;
pub(crate) use rail::{BUTTON_GLYPH, host_icon};
pub(crate) use shares::Shares;

use std::rc::Rc;
use std::time::Duration;

use gpui::{App, Entity, FocusHandle, Focusable as _, ScrollHandle, UniformListScrollHandle};
use sidebar::{HostId, ProjectId};
use ui::{CubicBezier, Glide, PopoverHandle, SPRING, Spring, SpringTuning, TextInput};

use crate::column::overview::opening::borrowed::Borrowed;
use crate::column::overview::opening::heading::Heading;
use crate::column::overview::scroll_settle::ScrollSettle;
use crate::column::overview::search::Search;
use crate::column::overview::tail::Tail;

const TUNING: SpringTuning = SpringTuning {
    stiffness: 720.0,
    damping: 47.0,
    mass: 1.2,
};
const SHUT: f32 = 0.0;
const OPEN: f32 = 1.0;
const DIP_RETURN: Duration = Duration::from_millis(320);
const FADE: Duration = Duration::from_millis(100);
const FADE_CURVE: CubicBezier = CubicBezier::new(0.42, 0.0, 0.58, 1.0);

#[derive(Debug)]
pub(crate) struct Overview {
    spring: Spring,
    search: Search,
    menu: Option<ProjectId>,
    icon: Option<(ProjectId, PopoverHandle)>,
    settle: Option<ScrollSettle>,
    focus: FocusHandle,
    claim: Option<FocusHandle>,
    borrowed: Option<Borrowed>,
    lone: ScrollHandle,
    list: Option<ScrollHandle>,
    hosts: ScrollHandle,
    tail: Option<Rc<Tail>>,
    browsed: Option<HostId>,
    heading: Heading,
    opener: Opener,
    dip: Glide,
    fade: Glide,
}

impl Overview {
    fn new(
        (opener, heading): (Opener, Heading),
        focus: FocusHandle,
    ) -> Self {
        Self {
            spring: Spring::resting(SHUT, TUNING),
            search: Search::default(),
            menu: None,
            icon: None,
            settle: None,
            claim: None,
            borrowed: None,
            focus,
            lone: ScrollHandle::new(),
            list: None,
            hosts: ScrollHandle::new(),
            tail: None,
            browsed: None,
            heading,
            opener,
            dip: Glide::resting(0.0, DIP_RETURN, SPRING),
            fade: Glide::resting(1.0, FADE, FADE_CURVE),
        }
    }

    pub(crate) fn focus(&self) -> &FocusHandle {
        &self.focus
    }

    fn lone_scroll(&self) -> ScrollHandle {
        self.lone.clone()
    }

    fn hosts_scroll(&self) -> ScrollHandle {
        self.hosts.clone()
    }

    fn hits_scroll(&self) -> UniformListScrollHandle {
        self.search.scroll.clone()
    }

    pub(crate) fn search_query(&self) -> Option<Entity<TextInput>> {
        self.search.query()
    }

    fn want_keyboard_again(
        &mut self,
        cx: &App,
    ) {
        let query = self.search.query();
        self.claim = query.map(|query| query.focus_handle(cx));
    }

    fn menu_is_open_for(
        &self,
        project: &ProjectId,
    ) -> bool {
        self.menu.as_ref() == Some(project)
    }

    fn icon_handle(
        &self,
        project: &ProjectId,
    ) -> Option<&PopoverHandle> {
        let (edited, handle) = self.icon.as_ref()?;
        (edited == project).then_some(handle)
    }

    fn is_open(&self) -> bool {
        self.spring.target() > SHUT
    }

    fn has_left(&self) -> bool {
        let closed = !self.spring.is_running() || self.spring.value() < SHUT;
        !self.is_open() && closed
    }

    fn progress(&self) -> f32 {
        self.spring.value()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, Entity, Pixels, ScrollDelta, ScrollEvent, VisualTestContext, size};
    use sidebar::{Row, RowKind};
    use ui::Motion;

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::{Recorder, context_press, menu_labels, press};

    type Opened<'a> = (
        std::rc::Rc<Recorder>,
        Entity<Sidebar>,
        &'a mut VisualTestContext,
    );

    fn still(
        cx: &mut TestAppContext,
        data: DemoShell,
    ) -> Opened<'_> {
        let (recorder, sidebar, cx) = open(cx, data);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        (recorder, sidebar, cx)
    }

    fn filled(cx: &mut TestAppContext) -> Opened<'_> {
        let (recorder, sidebar, cx) = still(cx, DemoShell::rich());
        let mut folder = Row::new("far-folder", RowKind::Folder, 1, "Later");
        folder.nesting = sidebar::Nesting::Parent;
        recorder.fill(
            "website",
            vec![
                Row::new("far-repo", RowKind::RepoHeader, 0, "site"),
                folder,
                Row::new("far-thread", RowKind::Chat, 2, "Landing page"),
            ],
        );
        sidebar.update(cx, Sidebar::data_changed);
        press(cx, "space-button");
        (recorder, sidebar, cx)
    }

    fn bounds(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> Bounds<Pixels> {
        cx.debug_bounds(selector).expect(selector)
    }

    fn is_open(cx: &mut VisualTestContext) -> bool {
        cx.debug_bounds("space-search").is_some()
    }

    fn top_of(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
        row: &str,
    ) -> f32 {
        let bounds = sidebar.read_with(cx, |this, _| this.row_bounds.of(&RowId::from(row)));
        f32::from(bounds.expect("a drawn row").top())
    }

    fn scrolled(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) -> f32 {
        sidebar.update(cx, |this, _| {
            let project = this.data.active_project().expect("a space");
            -f32::from(this.scrolls.of_space(&project).offset().y)
        })
    }

    fn wheel(
        cx: &mut VisualTestContext,
        by: f32,
    ) {
        cx.simulate_event(ScrollEvent {
            position: point(px(100.0), px(240.0)),
            delta: ScrollDelta::Pixels(point(px(0.0), px(by))),
            ..ScrollEvent::default()
        });
        cx.run_until_parked();
    }

    #[gpui::test]
    fn opening_keeps_the_current_tree_and_adds_its_space_row(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = still(cx, DemoShell::rich());
        cx.simulate_resize(size(px(1200.0), px(320.0)));
        cx.run_until_parked();
        wheel(cx, -40.0);
        let ids = ["demo", "main", "chat"];
        let before = ids.map(|row| top_of(&sidebar, cx, row));
        let offset = scrolled(&sidebar, cx);
        assert!(offset > 0.0, "scrolled");
        press(cx, "space-button");
        assert_eq!(scrolled(&sidebar, cx), offset, "the same scroll");
        let after = ids.map(|row| top_of(&sidebar, cx, row));
        assert_eq!(after, before.map(|top| top + 40.0), "pushed by one row");
        let head = bounds(cx, "space-row-inv");
        assert!(f32::from(head.bottom()) <= after[0], "{head:?}");
    }

    #[gpui::test]
    fn other_spaces_follow_in_order_after_the_current_one(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = still(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| {
            this.send(Command::SelectProject("website".into()), cx);
        });
        press(cx, "space-button");
        let tops = ["space-row-website", "space-row-api", "space-row-inv"]
            .map(|row| bounds(cx, row).top());
        assert!(tops[0] < tops[1] && tops[1] < tops[2], "{tops:?}");
    }

    #[gpui::test]
    fn redrawing_the_open_view_reads_no_tree(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = filled(cx);
        assert!(cx.debug_bounds("tail-row-far-thread").is_some());
        let (trees, lists) = (recorder.trees_read(), recorder.projects_listed());
        for _ in 0..3 {
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
        }
        assert_eq!(recorder.trees_read(), trees, "the cached trees are drawn");
        assert_eq!(recorder.projects_listed() - lists, 3, "the header's own");
    }

    #[gpui::test]
    fn a_thread_of_another_space_switches_and_opens_it(cx: &mut TestAppContext) {
        let (recorder, _, cx) = filled(cx);
        press(cx, "tail-row-far-thread");
        let wanted = vec![
            Command::SelectProject("website".into()),
            Command::OpenRow("far-thread".into()),
        ];
        assert_eq!(recorder.sent(), wanted);
        assert!(!is_open(cx));
    }

    #[gpui::test]
    fn any_other_row_of_another_space_only_switches(cx: &mut TestAppContext) {
        for row in [
            "tail-row-far-repo",
            "tail-row-far-folder",
            "space-row-website",
        ] {
            let (recorder, sidebar, cx) = filled(&mut *cx);
            press(cx, row);
            let wanted = vec![Command::SelectProject("website".into())];
            assert_eq!(recorder.sent(), wanted, "{row}");
            assert!(!is_open(cx), "{row}");
            let folded = sidebar.read_with(cx, |this, _| this.tree.folded().count());
            assert_eq!(folded, 0, "{row}");
        }
    }

    #[gpui::test]
    fn picking_a_thread_of_the_current_space_closes_the_view(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = still(cx, DemoShell::reference());
        press(cx, "space-button");
        let row = sidebar.read_with(cx, |this, _| this.row_bounds.of(&"chat".into()));
        cx.simulate_click(row.expect("the row").center(), gpui::Modifiers::none());
        cx.run_until_parked();
        assert_eq!(recorder.sent(), vec![Command::OpenRow("chat".into())]);
        assert!(!is_open(cx));
    }

    #[gpui::test]
    fn folding_a_parent_of_the_current_space_keeps_the_view(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = still(cx, DemoShell::reference());
        press(cx, "space-button");
        let row = sidebar.read_with(cx, |this, _| this.row_bounds.of(&"demo".into()));
        cx.simulate_click(row.expect("the row").center(), gpui::Modifiers::none());
        cx.run_until_parked();
        assert_eq!(recorder.sent(), vec![]);
        assert!(is_open(cx));
    }

    #[gpui::test]
    fn rows_of_other_spaces_take_no_drag_or_menu(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let (recorder, sidebar, cx) = filled(cx);
        context_press(cx, "sidebar-header");
        context_press(cx, "tail-row-far-thread");
        let menus: Vec<_> = popped
            .borrow()
            .iter()
            .map(|request| menu_labels(&request.entries))
            .collect();
        assert_eq!(menus.len(), 2);
        assert_eq!(menus[0], menus[1], "the column's own menu, no row menu");
        let from = bounds(cx, "tail-row-far-thread").center();
        let none = gpui::Modifiers::none();
        cx.simulate_mouse_down(from, gpui::MouseButton::Left, none);
        for step in 1..4_u8 {
            let to = point(from.x, from.y - px(20.0 * f32::from(step)));
            cx.simulate_mouse_move(to, gpui::MouseButton::Left, none);
        }
        cx.run_until_parked();
        assert!(sidebar.read_with(cx, |this, _| this.drag.lifted.is_none()));
        assert_eq!(recorder.sent(), vec![]);
    }

    #[gpui::test]
    fn the_search_field_takes_the_mode_switchers_box(cx: &mut TestAppContext) {
        let (_, _, cx) = still(cx, DemoShell::rich());
        let modes = bounds(cx, "mode-track");
        press(cx, "space-button");
        let mut taken = bounds(cx, "space-search");
        taken.origin.x -= px(110.0);
        assert_eq!(taken, modes, "pushed along by the rail");
    }

    #[gpui::test]
    fn the_new_thread_row_collapses(cx: &mut TestAppContext) {
        let (_, _, cx) = still(cx, DemoShell::rich());
        let height =
            |cx: &mut VisualTestContext| f32::from(bounds(cx, "foot-slot-inv").size.height);
        assert_eq!(height(cx), 40.0);
        press(cx, "space-button");
        assert_eq!(height(cx), 0.0);
        press(cx, "space-button");
        assert_eq!(height(cx), 40.0);
    }

    #[gpui::test]
    fn escape_clears_the_query_then_closes(cx: &mut TestAppContext) {
        let (_, _, cx) = still(cx, DemoShell::rich());
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("chat");
        cx.run_until_parked();
        assert!(cx.debug_bounds("space-hit-chat").is_some());
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert!(cx.debug_bounds("space-hit-chat").is_none(), "cleared");
        assert!(is_open(cx));
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert!(!is_open(cx), "closed");
    }

    #[gpui::test]
    fn escape_closes_without_the_search_field_focused(cx: &mut TestAppContext) {
        let (_, _, cx) = still(cx, DemoShell::rich());
        press(cx, "space-button");
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert!(!is_open(cx));
    }
}
