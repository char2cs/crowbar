mod drag_state;
mod drop;
mod line;
mod row;

pub(crate) use drag_state::DragState;
pub(crate) use row::{GhostBuild, RowGhost};
pub(crate) use row::{RowDrag, tracked};
pub(crate) use row::{draggable, drop_target};

use gpui::{Context, Window, px};
use sidebar::{Command, DragArm, DropMode, RowId};

use crate::panels::chats::reorder::drop::DropHint;
use crate::sidebar::DragPoint;
use crate::sidebar::DragPress;
use crate::sidebar::Sidebar;

impl Sidebar {
    pub(crate) fn press_row(
        &mut self,
        press: DragPress,
    ) {
        self.drag.press = Some(press);
    }

    pub fn preview_drag(
        &mut self,
        (subject, target, mode): (RowId, RowId, DropMode),
        cx: &mut Context<'_, Self>,
    ) {
        self.drag.lifted = Some(subject);
        let over = target.clone();
        self.drag.hint = Some(DropHint {
            over,
            row: target,
            mode,
        });
        self.aim_line(cx);
        cx.notify();
    }

    pub(crate) fn drag_over(
        &mut self,
        point: &DragPoint,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.arm_lift(point) {
            return;
        }
        let hint = self.hint_for(point);
        self.aim_hint(hint, cx);
    }

    pub(crate) fn aim_hint(
        &mut self,
        hint: Option<DropHint>,
        cx: &mut Context<'_, Self>,
    ) {
        if hint != self.drag.hint {
            self.drag.hint = hint;
            self.aim_line(cx);
            cx.notify();
        }
    }

    pub(crate) fn drop_on(
        &mut self,
        (subject, target): (RowId, RowId),
        cx: &mut Context<'_, Self>,
    ) {
        let hint = self.drag.hint.clone().filter(|hint| hint.over == target);
        let lifted = self.drag.is_lifted(&subject);
        let pressed = self
            .drag
            .press
            .as_ref()
            .is_some_and(|press| press.row == subject);
        self.end_drag(cx);
        let clicked_in_place = !lifted && pressed && subject == target;
        if clicked_in_place {
            return self.open_row(subject, cx);
        }
        if !lifted {
            return;
        }
        let Some(hint) = hint else {
            return self.say_refused((&subject, &target), cx);
        };
        let command = Command::Drop {
            row: subject,
            target: hint.row,
            mode: hint.mode,
        };
        self.send(command, cx);
    }

    pub(crate) fn pull_edge(
        &mut self,
        pull: f32,
        cx: &mut Context<'_, Self>,
    ) {
        if (pull - self.drag.pull).abs() < f32::EPSILON {
            return;
        }
        self.drag.pull = pull;
        cx.notify();
    }

    pub(crate) fn scroll_edge(
        &mut self,
        window: &mut Window,
    ) {
        if self.drag.pull == 0.0 || self.drag.lifted.is_none() {
            return;
        }
        let Some(project) = self.data.active_project() else {
            return;
        };
        let handle = self.scrolls.of_space(&project);
        let mut offset = handle.offset();
        offset.y -= px(self.drag.pull);
        handle.set_offset(offset);
        window.request_animation_frame();
    }

    pub(crate) fn release_pointer(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.end_resize(cx);
        self.release_drag(cx);
    }

    fn release_drag(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.drag.press.is_some() || self.drag.lifted.is_some() {
            self.end_drag(cx);
        }
        if self.file_drag.is_live() {
            self.end_file_drag(cx);
        }
    }

    pub(crate) fn end_drag(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.drag.end();
        cx.notify();
    }

    fn arm_lift(
        &mut self,
        point: &DragPoint,
    ) -> bool {
        if self.drag.lifted.is_some() {
            return true;
        }
        let Some(press) = self.drag.press.as_ref().filter(|p| p.row == point.subject) else {
            return false;
        };
        let moved = DragArm::at((press.at.x.into(), press.at.y.into()))
            .started((point.at.x.into(), point.at.y.into()));
        if moved {
            self.drag.lifted = Some(point.subject.clone());
        }
        moved
    }

    fn hint_for(
        &mut self,
        point: &DragPoint,
    ) -> Option<DropHint> {
        if !self.tree_holds(point.at) {
            return None;
        }
        let space = self.active_listed()?;
        let folded = |row: &RowId| self.tree.folded().any(|id| id == row);
        let hint = DropHint::resolve(space.rows(), point, folded)?;
        let leaving = self.tree.leaving(space.rows());
        (!hint.rests_on(space.rows(), &leaving)).then_some(hint)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, Modifiers, MouseButton, point, px, size};
    use sidebar::{Operation, OperationPhase, Row, RowKind};

    use super::*;
    use crate::test_support::prelude::*;

    const ROW_TOP: f32 = 200.0;
    const BELOW_THE_TREE: f32 = 790.0;

    fn over_at(
        rows: (&str, &str),
        top: f32,
        at: (f32, f32),
    ) -> DragPoint {
        let ((subject, target), (x, y)) = (rows, at);
        DragPoint {
            subject: RowId::from(subject),
            target: RowId::from(target),
            bounds: Bounds::new(point(px(0.0), px(top)), size(px(200.0), px(36.0))),
            at: point(px(x), px(top + y)),
        }
    }

    fn over(
        subject: &str,
        target: &str,
        at: (f32, f32),
    ) -> DragPoint {
        over_at((subject, target), ROW_TOP, at)
    }

    fn press(row: &str) -> DragPress {
        DragPress {
            row: RowId::from(row),
            at: point(px(0.0), px(ROW_TOP)),
        }
    }

    fn mode_over_nested(
        this: &mut Sidebar,
        y: f32,
        cx: &mut Context<'_, Sidebar>,
    ) -> Option<DropMode> {
        this.press_row(press("talk"));
        this.drag_over(&over("talk", "nested", (20.0, y)), cx);
        let mode = this.drag.hint.take().map(|hint| hint.mode);
        this.end_drag(cx);
        mode
    }

    #[gpui::test]
    fn a_row_that_outlives_a_counting_removal_takes_drops_only_into_it(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let lead = Row::new("lead", RowKind::Chat, 0, "Lead");
        let talk = Row::new("talk", RowKind::Chat, 0, "Talk");
        recorder.fill("inv", vec![lead, git_thread("nested", 1), talk]);
        sidebar.update(cx, Sidebar::data_changed);
        let mut mode_at = |y| sidebar.update(cx, |this, cx| mode_over_nested(this, y, cx));
        assert_eq!(mode_at(18.0), Some(DropMode::Into));
        assert_eq!(mode_at(34.0), Some(DropMode::After));
        sidebar.update_in(cx, |this, window, cx| {
            this.apply(Intent::RequestRemoval("lead".into()), window, cx);
        });
        let mut mode_at = |y| sidebar.update(cx, |this, cx| mode_over_nested(this, y, cx));
        assert_eq!(mode_at(18.0), Some(DropMode::Into));
        assert_eq!(mode_at(34.0), None, "its parent is going");
    }

    #[gpui::test]
    fn a_drop_after_the_threshold_sends_the_placement(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| {
            this.press_row(press("chat"));
            this.drag_over(&over("chat", "folder", (20.0, 18.0)), cx);
            this.drop_on((RowId::from("chat"), RowId::from("folder")), cx);
        });
        let want = Command::Drop {
            row: RowId::from("chat"),
            target: RowId::from("folder"),
            mode: DropMode::Into,
        };
        assert_eq!(recorder.sent(), vec![want]);
    }

    #[gpui::test]
    fn a_drag_over_reads_no_tree(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let read = recorder.trees_read();
        sidebar.update(cx, |this, cx| {
            this.press_row(press("chat"));
            let steps =
                (0..5_u8).map(|step| over("chat", "folder", (20.0, 12.0 + f32::from(step))));
            steps.for_each(|point| this.drag_over(&point, cx));
            assert!(this.drag.hint.is_some(), "the drag is over a row");
        });
        assert_eq!(recorder.trees_read(), read, "the cached rows are read");
    }

    #[gpui::test]
    fn a_release_below_the_threshold_is_not_a_drop(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| {
            this.press_row(press("chat"));
            this.drag_over(&over("chat", "folder", (2.0, 2.0)), cx);
            this.drop_on((RowId::from("chat"), RowId::from("folder")), cx);
        });
        assert_eq!(recorder.sent(), vec![]);
    }

    #[gpui::test]
    fn a_release_below_the_threshold_on_the_pressed_row_is_a_click_that_opens_it(
        cx: &mut TestAppContext
    ) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| {
            this.press_row(press("chat"));
            this.drag_over(&over("chat", "chat", (5.0, 0.0)), cx);
            this.drop_on((RowId::from("chat"), RowId::from("chat")), cx);
        });
        assert_eq!(recorder.sent(), vec![Command::OpenRow(RowId::from("chat"))]);
    }

    #[gpui::test]
    fn the_gallery_preview_marks_the_source_and_the_target(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (subject, target) = (RowId::from("chat"), RowId::from("folder"));
        sidebar.update(cx, |this, cx| {
            this.preview_drag((subject.clone(), target.clone(), DropMode::After), cx);
            assert!(this.drag.is_lifted(&subject), "source");
            assert_eq!(this.drag.mode_on(&target), Some(DropMode::After), "target");
        });
    }

    #[gpui::test]
    fn a_release_anywhere_ends_a_drag_that_never_reached_a_row(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| {
            this.press_row(press("chat"));
            this.drag_over(&over("chat", "folder", (20.0, 18.0)), cx);
            assert!(this.drag.lifted.is_some(), "lifted");
            this.release_drag(cx);
            assert!(this.drag.lifted.is_none(), "dropped elsewhere");
            assert!(this.drag.press.is_none(), "press forgotten");
        });
    }

    #[gpui::test]
    fn a_row_scrolled_out_of_the_tree_is_no_drop_target(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| {
            this.press_row(press("chat"));
            this.drag_over(&over("chat", "folder", (20.0, 18.0)), cx);
            let hidden = over_at(("chat", "folder"), BELOW_THE_TREE, (20.0, 4.0));
            this.drag_over(&hidden, cx);
            assert_eq!(this.drag.hint, None);
        });
    }

    #[gpui::test]
    fn hovering_selects_a_hint_and_ending_clears_it(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| {
            this.press_row(press("chat"));
            this.drag_over(&over("chat", "folder", (20.0, 18.0)), cx);
            let target = RowId::from("folder");
            assert_eq!(this.drag.mode_on(&target), Some(DropMode::Into), "hint");
            this.end_drag(cx);
            assert_eq!(this.drag.mode_on(&target), None, "cleared");
        });
    }

    fn failed_among() -> Vec<Row> {
        let mut failed = Row::new("failed", RowKind::Chat, 0, "New thread");
        let reason = "no".into();
        failed.operation = Some(Operation {
            label: "New thread".into(),
            phase: OperationPhase::Failed { reason },
            id: None,
            detail: None,
            dismissible: true,
        });
        vec![
            Row::new("lambda", RowKind::Chat, 0, "lambda"),
            failed,
            Row::new("beta", RowKind::Chat, 0, "beta"),
        ]
    }

    type Release = (&'static str, f32, DropMode);

    const BESIDE_A_FAILED_ROW: [Release; 2] = [
        ("beta", 0.2, DropMode::Before),
        ("lambda", 0.8, DropMode::After),
    ];

    #[gpui::test]
    fn a_row_dragged_beside_a_failed_one_is_sent_where_the_line_shows(cx: &mut TestAppContext) {
        for (subject, share, mode) in BESIDE_A_FAILED_ROW {
            released_on_the_failed_row(&mut *cx, (subject, share, mode));
        }
    }

    fn released_on_the_failed_row(
        cx: &mut TestAppContext,
        (subject, share, mode): Release,
    ) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        recorder.fill("inv", failed_among());
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
        let at = |id: &str, cx: &mut gpui::VisualTestContext| {
            let id = RowId::from(id);
            sidebar.read_with(cx, |this, _| this.row_bounds.of(&id))
        };
        let from = at(subject, cx).expect("the dragged row").center();
        let over = at("failed", cx).expect("the failed row is a target");
        let to = point(from.x, over.top() + over.size.height * share);
        let none = Modifiers::none();
        cx.simulate_mouse_down(from, MouseButton::Left, none);
        for step in [from + point(px(0.0), px(12.0)), to, to] {
            cx.simulate_mouse_move(step, MouseButton::Left, none);
        }
        cx.simulate_mouse_up(to, MouseButton::Left, none);
        cx.run_until_parked();
        let want = Command::Drop {
            row: RowId::from(subject),
            target: RowId::from("failed"),
            mode,
        };
        assert_eq!(recorder.sent().last(), Some(&want), "{subject}");
    }
}
