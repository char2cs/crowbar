mod menu;
mod reorder;
mod row_elements;
mod row_kinds;
mod tree;
mod visible;

pub(crate) use menu::row_menu::row_menu;
pub(crate) use reorder::DragState;
pub(crate) use reorder::{GhostBuild, RowGhost};
pub(crate) use row_elements::{
    RowBounds, RowInput, Trailing, attention_dot, hovered_by, input_view, ringed, row_focus,
    row_hover, row_shell, row_wash, spinner_of, washed_on_hover,
};
pub(crate) use row_kinds::skeleton_rows::skeleton_rows;
pub(crate) use row_kinds::{OperationRow, ReasonFit, ReasonLines, TreeRow, removing_element};
pub(crate) use tree::Folds;
pub(crate) use visible::ShownCache;
pub(crate) use visible::{Listed, Listing};

use std::rc::Rc;

use gpui::{
    AnyElement, Context, Div, DragMoveEvent, InteractiveElement, IntoElement, ParentElement,
    SharedString, Styled, Window, div, px,
};
use sidebar::{
    EdgeScroll, HostId, HostTone, Notice, Project, ProjectTree, ScopeSync, SpaceOperation,
};
use ui::{DraggedRow, ScrollArea, Theme};

use crate::column::overview::Shares;
use crate::panels::chats::row_kinds::operation::notice_row::NoticeRow;
use crate::panels::chats::row_kinds::operation::space_operation_row::SpaceOperationRow;
use crate::panels::chats::row_kinds::tree_foot::TreeFoot;
use crate::sidebar::SPACE_MD;
use crate::sidebar::Sidebar;
use crate::sidebar::{RowAction, RowHandler};

const SKELETON_MARGIN: f32 = 24.0;

fn departing(content: AnyElement) -> AnyElement {
    div()
        .id("space-departing")
        .flex()
        .flex_col()
        .flex_1()
        .min_h_0()
        .child(content)
        .into_any_element()
}

fn notice_view(
    notice: Notice,
    project: &Project,
    handler: &RowHandler,
) -> AnyElement {
    NoticeRow {
        notice,
        project: project.id.clone(),
        handler: Rc::clone(handler),
    }
    .into_any_element()
}

fn operation_view(
    operation: SpaceOperation,
    handler: &RowHandler,
) -> AnyElement {
    SpaceOperationRow {
        operation,
        handler: Rc::clone(handler),
    }
    .into_any_element()
}

impl Sidebar {
    pub(crate) fn row_handler(cx: &mut Context<'_, Self>) -> RowHandler {
        let entity = cx.entity();
        Rc::new(move |action, window, cx| {
            entity.update(cx, |this, cx| this.act(action, window, cx));
        })
    }

    pub(crate) fn chats_view(
        &mut self,
        width: f32,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        if self.waits_for_spaces(self.data.shown_host().as_ref()) {
            let skeleton = skeleton_rows(width - SKELETON_MARGIN).into_any_element();
            return self.under_modes(skeleton, width, (window, cx));
        }
        let listed = self.listed();
        self.keep_moving(window);
        let panes: Vec<AnyElement> = self
            .shown_spaces(cx)
            .into_iter()
            .filter_map(|(id, share)| {
                let space = listed.iter().find(|(project, _)| project.id == id)?;
                Some(self.space_pane(space, (width, share), (window, cx)))
            })
            .collect();
        div()
            .relative()
            .flex_1()
            .min_h_0()
            .overflow_hidden()
            .children(panes)
            .into_any_element()
    }

    pub(crate) fn keep_moving(
        &mut self,
        window: &mut Window,
    ) {
        self.scroll_edge(window);
        if self.tree.removals().tray().is_counting() {
            window.request_animation_frame();
        }
    }

    fn space_pane(
        &mut self,
        space: &(Project, ProjectTree),
        size: (f32, f32),
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        let (project, _) = space;
        let (width, share) = size;
        let panel = self.space_panel(space, width, (window, cx));
        let mut content = self.under_modes(panel, width, (window, cx));
        if self.data.active_project().as_ref() != Some(&project.id) {
            content = departing(content);
        }
        let selector = format!("space-pane-{}", project.id.as_str());
        div()
            .debug_selector(move || selector)
            .absolute()
            .top_0()
            .bottom_0()
            .left(px(share * width))
            .w(px(width))
            .flex()
            .flex_col()
            .child(content)
            .into_any_element()
    }

    pub(crate) fn waits_for_spaces(
        &mut self,
        host: Option<&HostId>,
    ) -> bool {
        let Some(wanted) = host else {
            return true;
        };
        let active = self.data.active_project();
        let listed = self.read_spaces();
        let shown = listed
            .iter()
            .find(|(project, _)| Some(&project.id) == active.as_ref());
        let sync = shown.map_or_else(|| self.data.sync_on(wanted), |(_, tree)| tree.sync);
        if sync == ScopeSync::Ready {
            return false;
        }
        let hosts = self.data.hosts();
        let host = hosts.iter().find(|host| &host.id == wanted);
        host.is_none_or(|host| matches!(host.state.tone(), HostTone::Online | HostTone::Unsettled))
    }

    pub(crate) fn space_panel(
        &mut self,
        space: &(Project, ProjectTree),
        width: f32,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        let (project, _) = space;
        let handler = Self::row_handler(cx);
        let list = self.space_rows(space, width, (window, cx));
        let handle = self.scrolls.of_space(&project.id);
        let id = SharedString::from(format!("space-scroll-{}", project.id.as_str()));
        let lock = self.drag.lifted.is_some().then(wheel_lock);
        div()
            .relative()
            .w(px(width))
            .h_full()
            .on_drag_move(move |event: &DragMoveEvent<DraggedRow>, window, cx| {
                let (top, bottom) = (event.bounds.top(), event.bounds.bottom());
                let pull = EdgeScroll::between((top.into(), bottom.into()))
                    .pull(event.event.position.y.into());
                handler(RowAction::Edge(pull), window, cx);
            })
            .child(ScrollArea::new(id, &handle, list))
            .children(lock)
            .into_any_element()
    }

    fn space_rows(
        &mut self,
        space: &(Project, ProjectTree),
        width: f32,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Div {
        let (project, tree) = space;
        let shares = self.overview_shares();
        let indent = shares.map_or(0.0, Shares::indent);
        let head = shares.map(|shares| self.current_head(project, shares, (window, cx)));
        let handler = Self::row_handler(cx);
        let notice = tree
            .notice
            .clone()
            .map(|notice| notice_view(notice, project, &handler));
        let operation = tree
            .operation
            .clone()
            .map(|operation| operation_view(operation, &handler));
        let rows = self.tree_rows(&project.id, width - indent, (window, cx));
        let own = div()
            .flex()
            .flex_col()
            .pl(px(indent))
            .children(notice)
            .children(operation)
            .children(rows);
        let foot = TreeFoot {
            project: project.id.clone(),
            handler,
            share: shares.map_or(1.0, Shares::foot_share),
        };
        let tail = shares.map(|_| self.tail_view(width, cx));
        div()
            .flex()
            .flex_col()
            .relative()
            .top(px(self.overview_dip(cx)))
            .pb(SPACE_MD)
            .children(head)
            .child(own)
            .child(foot)
            .children(tail)
    }

    fn current_head(
        &mut self,
        project: &Project,
        shares: Shares,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        let head = self.space_head(project, window, cx);
        div()
            .debug_selector(|| "overview-head".into())
            .flex()
            .flex_col()
            .flex_none()
            .h(px(shares.head_height(Theme::app(cx).ui_scale())))
            .overflow_hidden()
            .opacity(shares.view_alpha())
            .child(head)
            .into_any_element()
    }
}

fn wheel_lock() -> AnyElement {
    div()
        .absolute()
        .inset_0()
        .on_scroll(|_, _, cx| cx.stop_propagation())
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use crate::test_support::plain;
    use sidebar::{OperationId, OperationPhase};

    use super::*;
    use crate::test_support::fixture::blank::Blank;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn the_row_handler_forwards_actions_to_the_sidebar(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        let handler = sidebar.update(cx, |_, cx| Sidebar::row_handler(cx));
        cx.update(|window, cx| handler(RowAction::Open(RowId::from("chat")), window, cx));
        cx.run_until_parked();
        assert_eq!(recorder.sent(), vec![Command::OpenRow(RowId::from("chat"))]);
    }

    #[gpui::test]
    fn the_active_spaces_failed_operation_retries_through_its_line(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        let active = sidebar.read_with(cx, |this, _| this.data.active_project());
        let active = active.expect("an active space");
        let failed = OperationPhase::Failed {
            reason: "no".into(),
        };
        recorder.operation(
            active.as_str(),
            SpaceOperation::new(OperationId::from("op"), "Import".into(), failed),
        );
        sidebar.update(cx, Sidebar::data_changed);
        assert!(cx.debug_bounds("space-operation").is_some());
        crate::test_support::press(cx, "space-operation-retry");
        let retried = Command::RetryOperation(OperationId::from("op"));
        assert_eq!(recorder.sent(), vec![retried]);
    }

    #[gpui::test]
    fn selecting_a_space_makes_it_the_active_one(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let other = sidebar.read_with(cx, |this, _| {
            let active = this.data.active_project();
            this.data
                .projects()
                .into_iter()
                .map(|project| project.id)
                .find(|id| Some(id) != active.as_ref())
        });
        let other = other.expect("a second space");
        sidebar.update(cx, |this, cx| {
            this.send(Command::SelectProject(other.clone()), cx);
        });
        cx.run_until_parked();
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.data.active_project()),
            Some(other)
        );
    }

    type Setup = fn(&mut Sidebar, &mut Context<'_, Sidebar>);

    fn untouched(
        _: &mut Sidebar,
        _: &mut Context<'_, Sidebar>,
    ) {
    }

    fn lift_a_row(
        this: &mut Sidebar,
        cx: &mut Context<'_, Sidebar>,
    ) {
        let held = (RowId::from("working"), RowId::from("folder"));
        this.preview_drag((held.0, held.1, sidebar::DropMode::Into), cx);
    }

    fn scrolled_by_the_wheel(
        cx: &mut TestAppContext,
        setup: Setup,
    ) -> f32 {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        cx.simulate_resize(gpui::size(px(1200.0), px(320.0)));
        sidebar.update(cx, setup);
        cx.run_until_parked();
        cx.simulate_event(gpui::ScrollEvent {
            position: point(px(100.0), px(240.0)),
            delta: gpui::ScrollDelta::Pixels(point(px(0.0), px(-60.0))),
            ..gpui::ScrollEvent::default()
        });
        cx.run_until_parked();
        sidebar.update(cx, |this, _| {
            let project = this.data.active_project().expect("a space");
            -f32::from(this.scrolls.of_space(&project).offset().y)
        })
    }

    #[gpui::test]
    fn the_wheel_scrolls_the_tree(cx: &mut TestAppContext) {
        assert!(scrolled_by_the_wheel(cx, untouched) > 0.0);
    }

    #[gpui::test]
    fn the_wheel_leaves_the_tree_still_while_a_row_is_dragged(cx: &mut TestAppContext) {
        assert_eq!(scrolled_by_the_wheel(cx, lift_a_row), 0.0);
    }

    const FRAMES: usize = 3;
    const PULL: f32 = 10.0;

    #[gpui::test]
    fn a_row_held_at_the_edge_keeps_scrolling_the_tree_every_frame(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        cx.simulate_resize(gpui::size(px(1200.0), px(320.0)));
        sidebar.update(cx, lift_a_row);
        cx.run_until_parked();
        sidebar.update_in(cx, |this, window, cx| {
            this.act(RowAction::Edge(PULL), window, cx);
        });
        for _ in 0..FRAMES {
            cx.update(Window::simulate_next_frame);
            cx.run_until_parked();
        }
        let scrolled = sidebar.update(cx, |this, _| {
            let project = this.data.active_project().expect("a space");
            -f32::from(this.scrolls.of_space(&project).offset().y)
        });
        assert!(scrolled >= PULL * 2.0, "scrolled {scrolled}");
    }

    fn panes_renders(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> usize {
        sidebar.read_with(cx, |this, cx| {
            let blank = this.content.clone().downcast::<Blank>().ok();
            blank.map_or(0, |blank| blank.read(cx).renders)
        })
    }

    #[gpui::test]
    fn an_edge_scroll_frame_leaves_the_panes_area_as_it_was(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        cx.simulate_resize(gpui::size(px(1200.0), px(320.0)));
        sidebar.update(cx, lift_a_row);
        sidebar.update_in(cx, |this, window, cx| {
            this.act(RowAction::Edge(PULL), window, cx);
        });
        cx.run_until_parked();
        let before = panes_renders(&sidebar, cx);
        assert!(before > 0, "the panes area was drawn");
        for _ in 0..FRAMES {
            cx.update(Window::simulate_next_frame);
            cx.run_until_parked();
        }
        assert_eq!(panes_renders(&sidebar, cx), before);
    }

    fn shows_skeleton(
        cx: &mut TestAppContext,
        data: DemoShell,
    ) -> bool {
        let (_, _, cx) = open(cx, data);
        cx.run_until_parked();
        cx.debug_bounds(row_kinds::skeleton_rows::SELECTOR)
            .is_some()
    }

    #[gpui::test]
    fn a_shown_host_that_is_down_holds_no_skeleton(cx: &mut TestAppContext) {
        let waiting = shows_skeleton(cx, DemoShell::loading());
        let down = shows_skeleton(cx, DemoShell::showing_down_host());
        assert_eq!(
            (waiting, down),
            (true, false),
            "(waiting for a host, its host down)"
        );
    }

    fn skeleton_after_a_change(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> bool {
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
        cx.debug_bounds(row_kinds::skeleton_rows::SELECTOR)
            .is_some()
    }

    #[gpui::test]
    fn the_rows_stay_while_another_space_is_still_landing(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        recorder.keep_landing("local");
        assert!(!skeleton_after_a_change(&sidebar, cx));
    }

    #[gpui::test]
    fn the_shown_space_draws_once_its_own_tree_landed_and_no_fold_is_pruned(
        cx: &mut TestAppContext
    ) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let shown = sidebar.read_with(cx, |this, _| this.data.active_project());
        recorder.keep_landing("local");
        recorder.await_tree(shown.expect("a shown space"));
        sidebar.update(cx, |this, _| this.tree.toggle_fold(&plain("gone")));
        assert!(skeleton_after_a_change(&sidebar, cx));
        recorder.land_trees();
        assert!(!skeleton_after_a_change(&sidebar, cx));
        let folds = sidebar.read_with(cx, |this, _| this.tree.folded().count());
        assert_eq!(folds, 1, "the other spaces are still landing");
    }

    #[gpui::test]
    fn the_loading_state_renders_a_skeleton_instead_of_rows(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::loading());
        cx.run_until_parked();
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.mode.clone()),
            Mode::Chats
        );
    }
}
