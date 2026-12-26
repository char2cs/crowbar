use gpui::Context;
use sidebar::{DropMode, DropModes, Row, RowId};
use ui::{ToastContent, ToastKind, ToastLifetime};

use crate::sidebar::Sidebar;

const OTHER_HOME: &str = "A row stays in the project home or the repo it belongs to";

impl Sidebar {
    pub(in crate::panels::chats::reorder) fn say_refused(
        &mut self,
        (subject, target): (&RowId, &RowId),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(content) = self.refusal((subject, target)) else {
            return;
        };
        self.toast(content, (None, ToastLifetime::Auto), cx);
    }

    fn refusal(
        &mut self,
        (subject, target): (&RowId, &RowId),
    ) -> Option<ToastContent> {
        let space = self.active_listed()?;
        refusal_over(space.rows(), (subject, target))
    }
}

fn refusal_over(
    rows: &[Row],
    (subject, target): (&RowId, &RowId),
) -> Option<ToastContent> {
    let index = |id: &RowId| rows.iter().position(|row| &row.id == id);
    let (dragged, over) = (index(subject)?, index(target)?);
    if dragged == over {
        return None;
    }
    let allowed = DropModes::allowed(rows, dragged, over);
    let elsewhere = DropModes::leaves_home(rows, dragged, over);
    if elsewhere && !allowed.contains(DropMode::Into) {
        return Some(ToastContent::new(ToastKind::Error, OTHER_HOME).titled("Move"));
    }
    if allowed != DropModes::NONE {
        return None;
    }
    let label = Some(rows.get(dragged)?.label.as_str()).filter(|label| !label.is_empty());
    let named = label.unwrap_or("this row");
    let message = format!("Can't move {named} there");
    Some(ToastContent::new(ToastKind::Error, message))
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, point, px, size};
    use sidebar::{Row, RowKind};
    use ui::{ToastContent, ToastKind};

    use crate::sidebar::{DragPoint, DragPress};
    use crate::test_support::prelude::*;

    fn dragged_onto(
        sidebar: &gpui::Entity<crate::sidebar::Sidebar>,
        (subject, target): (&str, &str),
        cx: &mut gpui::VisualTestContext,
    ) {
        let (subject, target) = (RowId::from(subject), RowId::from(target));
        let press = DragPress {
            row: subject.clone(),
            at: point(px(0.0), px(200.0)),
        };
        let over = DragPoint {
            subject: subject.clone(),
            target: target.clone(),
            bounds: Bounds::new(point(px(0.0), px(200.0)), size(px(200.0), px(36.0))),
            at: point(px(20.0), px(218.0)),
        };
        sidebar.update(cx, |this, cx| {
            this.press_row(press);
            this.drag_over(&over, cx);
            this.drop_on((subject, target), cx);
        });
    }

    fn toasts(
        sidebar: &gpui::Entity<crate::sidebar::Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> usize {
        let queue = sidebar.read_with(cx, |this, _| this.toasts.clone());
        queue.read_with(cx, |queue, _| queue.len())
    }

    #[test]
    fn a_drop_into_another_repo_says_where_a_row_stays() {
        let row = |id: &str, depth| Row::new(id, RowKind::Chat, depth, id);
        let mut rows = vec![row("app", 0), row("thread", 1), row("other", 0)];
        rows[0].owned_root = true;
        rows[1].owner = Some("git".into());
        rows[2].owned_root = true;
        let over = |target: &str| {
            let pair = (&RowId::from("thread"), &RowId::from(target));
            super::refusal_over(&rows, pair)
        };
        let stays = ToastContent::new(ToastKind::Error, super::OTHER_HOME).titled("Move");
        assert_eq!(over("other"), Some(stays));
        assert_eq!(over("app"), None);
        assert_eq!(over("thread"), None);
    }

    #[gpui::test]
    fn a_release_over_a_row_that_refuses_the_drag_says_so_and_moves_nothing(
        cx: &mut TestAppContext
    ) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        dragged_onto(&sidebar, ("demo", "folder"), cx);
        assert_eq!(recorder.sent(), vec![], "nothing moves");
        assert_eq!(toasts(&sidebar, cx), 1, "a repo cannot go into a folder");
        dragged_onto(&sidebar, ("chat", "folder"), cx);
        assert_eq!(toasts(&sidebar, cx), 1, "an allowed drop says nothing");
    }
}
