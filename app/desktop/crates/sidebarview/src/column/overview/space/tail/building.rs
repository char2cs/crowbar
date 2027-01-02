use std::collections::{HashMap, HashSet};
use std::ops::Range;
use std::rc::Rc;

use gpui::{AnyElement, App, Context, IntoElement};
use sidebar::{ProjectTree, Row};

use crate::column::overview::space::tail::tail_key::TailKey;
use crate::column::overview::space::tail::tail_line::UNDER_ITS_SPACE;
use crate::column::overview::space::tail::{Tail, TailLine, others_after};
use crate::panels::{ReasonFit, VirtualRows};
use crate::sidebar::Sidebar;
use sidebar::VisibleRow;

impl Sidebar {
    pub(in crate::column::overview) fn tail(
        &mut self,
        width: f32,
        cx: &App,
    ) -> Rc<Tail> {
        let key = TailKey {
            spaces: self.listed(),
            active: self.data.active_project(),
            shape: self.tree.shape(),
            fit: ReasonFit::of(width, cx),
        };
        let held = self.overview.as_ref().and_then(|view| view.tail.as_ref());
        if let Some(tail) = held.filter(|tail| tail.key == key) {
            return Rc::clone(tail);
        }
        let tail = Rc::new(self.flatten(key, cx));
        if let Some(overview) = self.overview.as_mut() {
            overview.tail = Some(Rc::clone(&tail));
        }
        tail
    }

    fn flatten(
        &self,
        key: TailKey,
        cx: &App,
    ) -> Tail {
        let spaces = &key.spaces;
        let order = others_after(spaces, key.active.as_ref());
        let others = || order.iter().filter_map(|&at| spaces.get(at)).enumerate();
        let settled: HashMap<usize, Vec<Row>> = others()
            .filter_map(|(nth, (_, tree))| {
                Some((nth, self.tree.drawn(&tree.rows, &HashSet::new())?))
            })
            .collect();
        let mut lines = Vec::new();
        for (nth, (_, tree)) in others() {
            let rows = settled.get(&nth).unwrap_or(&tree.rows);
            lines.extend(head_lines(nth, tree));
            lines.extend(self.row_lines((nth, rows), (key.fit, cx)));
        }
        lines.extend(self.host_note_lines(spaces.len()));
        Tail::new(key, (order, settled), lines)
    }

    fn row_lines(
        &self,
        (nth, rows): (usize, &[Row]),
        (fit, cx): (ReasonFit, &App),
    ) -> Vec<TailLine> {
        let visible = self.tree.visible(rows).into_iter();
        visible
            .map(|visible| {
                let row = rows.get(visible.index);
                let reason_lines = row.map_or(0, |row| self.tail_reason(row, (fit, cx)));
                row_line(nth, visible, reason_lines)
            })
            .collect()
    }

    fn tail_reason(
        &self,
        row: &Row,
        (fit, cx): (ReasonFit, &App),
    ) -> u8 {
        let depth = row.depth + UNDER_ITS_SPACE;
        self.lists.reasons.borrow_mut().of((row, depth), fit, cx)
    }

    pub(crate) fn tail_view(
        &mut self,
        width: f32,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let tail = self.tail(width, cx);
        let extents = tail.extents.clone();
        let build = cx.processor(move |this, range: Range<usize>, window, cx| {
            range
                .filter_map(|at| this.tail_line((&tail, at), window, cx))
                .collect()
        });
        VirtualRows::new(extents, build).into_any_element()
    }
}

fn head_lines(
    nth: usize,
    tree: &ProjectTree,
) -> impl Iterator<Item = TailLine> {
    let notice = tree.notice.is_some().then_some(TailLine::Notice { nth });
    let operation = tree.operation.is_some();
    let operation = operation.then_some(TailLine::Operation { nth });
    [TailLine::Gap, TailLine::Space { nth }]
        .into_iter()
        .chain(notice)
        .chain(operation)
}

fn row_line(
    nth: usize,
    visible: VisibleRow,
    reason_lines: u8,
) -> TailLine {
    TailLine::Row {
        nth,
        visible,
        reason_lines,
    }
}

#[cfg(test)]
mod tests {
    use gpui::px;
    use sidebar::{Operation, OperationPhase, Row, RowKind};

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::press;

    #[gpui::test]
    fn a_held_row_hides_the_rows_that_go_with_it_until_it_is_kept(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let parent = Row::new("far-parent", RowKind::Chat, 0, "Parent");
        let child = Row::new("far-child", RowKind::Chat, 1, "Child");
        recorder.fill("website", vec![parent, child, git_thread("far-git", 1)]);
        let held = RowId::from("far-parent");
        let ask = Intent::RequestRemoval(held.clone());
        let select = |project: &str| Intent::Send(Command::SelectProject(project.into()));
        sidebar.update_in(cx, |this, window, cx| {
            this.data_changed(cx);
            this.apply(select("website"), window, cx);
            this.apply(ask, window, cx);
            this.apply(select("inv"), window, cx);
        });
        press(cx, "space-button");
        assert!(cx.debug_bounds("tail-row-far-parent").is_some());
        assert!(cx.debug_bounds("tail-row-far-child").is_none(), "held");
        assert!(cx.debug_bounds("tail-row-far-git").is_some(), "it stays");
        sidebar.update_in(cx, |this, window, cx| {
            this.apply(Intent::Keep(held), window, cx);
        });
        cx.run_until_parked();
        assert!(cx.debug_bounds("tail-row-far-child").is_some(), "kept");
    }

    const REASON: &str = "Crowbar couldn't find the claude program. Install it and make sure it's on your PATH, then try again.";

    #[gpui::test]
    fn the_row_below_starts_right_after_a_long_reason_in_the_tail(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let mut failed = Row::new("far-failed", RowKind::Chat, 0, "New thread");
        let reason = REASON.into();
        failed.operation = Some(Operation {
            label: "New thread".into(),
            phase: OperationPhase::Failed { reason },
            id: None,
            detail: None,
            dismissible: true,
        });
        let next = Row::new("far-next", RowKind::Chat, 0, "Next");
        recorder.fill("website", vec![failed, next]);
        sidebar.update(cx, Sidebar::data_changed);
        press(cx, "space-button");
        let next = cx.debug_bounds("tail-row-far-next").expect("the next row");
        let reason = cx.debug_bounds("operation-reason").expect("the reason");
        assert!(reason.bottom() <= next.top(), "{reason:?} {next:?}");
        assert!(next.top() - reason.bottom() < px(24.0), "no blank line");
    }
}
