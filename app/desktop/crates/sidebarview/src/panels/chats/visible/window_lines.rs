mod frame;
mod pass;

pub(crate) use frame::Frame;

use std::collections::HashSet;
use std::ops::Range;
use std::rc::Rc;
use std::time::Instant;

use gpui::{AnyElement, Context, IntoElement, ParentElement, Styled, div, px};
use sidebar::{Editing, Nesting, OperationPhase, Presence, Row, VisibleRow};

use crate::panels::chats::reorder::RowDrag;
use crate::panels::chats::row_elements::{RowGestures, RowInput, Trailing};
use crate::panels::chats::row_kinds::{OperationRow, TreeRow, removing_element};
use crate::panels::chats::tree::{FoldLine, GLIDE_ROWS, nest, resting_share};
use crate::panels::chats::visible::region::widen;
use crate::sidebar::{INDENT_STEP, ROW_MARGIN_X, ROW_PITCH, Sidebar};
use pass::{Layout, Pass};

fn pitched(element: AnyElement) -> AnyElement {
    div()
        .flex()
        .flex_col()
        .flex_none()
        .w_full()
        .h(px(ROW_PITCH))
        .child(element)
        .into_any_element()
}

fn draws_as_operation(row: &Row) -> bool {
    let own_failure = row.operation.as_ref().is_some_and(|operation| {
        matches!(operation.phase, OperationPhase::Failed { .. }) && operation.id.is_none()
    });
    row.operation.is_some() && !(row.owned_root && own_failure)
}

fn glides(
    rows: &[Row],
    at: usize,
) -> bool {
    let Some(parent) = rows.get(at) else {
        return false;
    };
    let below = rows.get(at + 1..).unwrap_or_default().iter();
    let held = below
        .take(GLIDE_ROWS + 1)
        .take_while(|row| row.depth > parent.depth);
    held.count() <= GLIDE_ROWS
}

impl Sidebar {
    pub(in crate::panels::chats) fn window_lines(
        &mut self,
        frame: &Frame,
        range: Range<usize>,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        self.row_bounds.reset();
        let range = widen(range, &frame.regions, frame.shown.lines());
        let handler = Self::row_handler(cx);
        let me = cx.weak_entity();
        let mut pass = Pass {
            frame,
            layout: (&handler, frame.width, &me),
            seen: HashSet::new(),
        };
        let lines: Vec<FoldLine> = range
            .filter_map(|line| self.line_at(&mut pass, line))
            .collect();
        self.lists.folds.keep_seen(&pass.seen, frame.time);
        nest(lines)
    }

    fn line_at(
        &mut self,
        pass: &mut Pass<'_>,
        line: usize,
    ) -> Option<FoldLine> {
        let shown = &pass.frame.shown;
        let index = shown.shown.index(line)?;
        let row = shown.rows().get(index)?;
        let visible = shown.shown.entry(&self.tree, shown.rows(), line)?;
        let share = self.window_share((row, index, line), pass);
        let mut row = row.clone();
        if pass.frame.current.as_ref() == Some(&row.id) {
            row.presence = Presence::Current;
        }
        Some(self.fold_line((row, visible, share), pass))
    }

    fn window_share(
        &mut self,
        (row, index, position): (&Row, usize, usize),
        pass: &mut Pass<'_>,
    ) -> Option<f32> {
        if row.nesting != Nesting::Parent || !glides(pass.frame.shown.rows(), index) {
            return None;
        }
        pass.seen.insert(row.id.clone());
        let expansion = self.tree.expansion_of(row);
        Some(
            self.lists
                .folds
                .share(&row.id, (expansion, position), pass.frame.time),
        )
    }

    fn fold_line(
        &self,
        (row, visible, share): (Row, VisibleRow, Option<f32>),
        pass: &Pass<'_>,
    ) -> FoldLine {
        let time = pass.frame.time;
        let unfolded = share.unwrap_or_else(|| resting_share(visible.expansion));
        let fold = self.lists.folds.moves(&row.id, time).then_some(unfolded);
        FoldLine {
            depth: row.depth,
            fold,
            element: pitched(self.row_element((row, visible, unfolded), time.0, pass.layout)),
        }
    }

    fn row_element(
        &self,
        entry: (Row, VisibleRow, f32),
        now: Instant,
        layout: Layout<'_>,
    ) -> AnyElement {
        let ((row, visible, unfolded), (handler, width, me)) = (entry, layout);
        let handler = Rc::clone(handler);
        if let Some(hold) = visible.removal {
            return removing_element((row, hold), now, handler);
        }
        if draws_as_operation(&row) {
            return OperationRow { row, handler }.into_any_element();
        }
        let input = self.input_for(&row);
        let expansion = visible.expansion;
        let drag = RowDrag {
            lifted: self.drag.is_lifted(&row.id),
            mode: self.drag.mode_on(&row.id),
            ghost: None,
        };
        let width = width - 2.0 * ROW_MARGIN_X - f32::from(row.depth) * INDENT_STEP;
        let icon_editing = self.edits_icon_of(&row).then(|| me.clone());
        TreeRow {
            row: Rc::new(row),
            expansion,
            unfolded,
            input,
            handler,
            drag,
            bounds: self.row_bounds.clone(),
            width,
            icon_editing,
            gestures: RowGestures::Own,
            rotation: Some((self.lists.rotation, now)),
        }
        .into_any_element()
    }

    fn edits_icon_of(
        &self,
        row: &Row,
    ) -> bool {
        let owner = row.owner.as_deref();
        let project = self.data.active_project();
        owner
            .zip(project)
            .is_some_and(|(owner, project)| self.data.folder_icon(&project, owner).is_some())
    }

    fn input_for(
        &self,
        row: &Row,
    ) -> Option<RowInput> {
        let edit = self.inline.as_ref().filter(|edit| edit.row == row.id)?;
        if !matches!(self.tree.editing(), Editing::Renaming(_)) {
            return None;
        }
        Some(RowInput {
            field: edit.input.clone(),
            error: edit.error.clone(),
            trailing: Trailing::Kept,
        })
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{OperationId, RowKind};

    use super::*;

    fn tree(
        parent_depth: u8,
        descendants: usize,
    ) -> Vec<Row> {
        let parent = Row::new("parent", RowKind::Folder, parent_depth, "parent");
        let kids = (0..descendants).map(|n| Row::new(format!("kid{n}"), RowKind::Chat, 2, "kid"));
        let sibling = Row::new("sibling", RowKind::Chat, parent_depth, "sibling");
        std::iter::once(parent)
            .chain(kids)
            .chain(std::iter::once(sibling))
            .collect()
    }

    fn operation_row(phase: Option<OperationPhase>) -> Row {
        let mut row = Row::new("r", RowKind::Folder, 1, "r");
        row.operation = phase.map(|phase| sidebar::Operation {
            label: "w".into(),
            phase,
            id: None,
            detail: None,
            dismissible: true,
        });
        row
    }

    #[test]
    fn only_a_failed_owned_root_row_is_drawn_as_a_row_instead_of_an_operation() {
        let failed = || Some(OperationPhase::Failed { reason: "r".into() });
        let running = || Some(OperationPhase::Running);
        let cases = [
            (None, false, false),
            (running(), false, true),
            (running(), true, true),
            (failed(), false, true),
            (failed(), true, false),
        ];
        for (phase, owned_root, as_operation) in cases {
            let mut row = operation_row(phase);
            row.owned_root = owned_root;
            assert_eq!(draws_as_operation(&row), as_operation);
        }
        let mut held = operation_row(failed());
        held.owned_root = true;
        if let Some(operation) = held.operation.as_mut() {
            operation.id = Some(OperationId::from("action"));
        }
        assert!(draws_as_operation(&held), "a failed action of the root row");
    }

    #[test]
    fn only_a_parent_with_few_enough_rows_below_it_glides() {
        let cases = [(GLIDE_ROWS, true), (GLIDE_ROWS + 1, false), (0, true)];
        for (descendants, glides_open) in cases {
            let rows = tree(1, descendants);
            assert_eq!(glides(&rows, 0), glides_open, "{descendants} rows below");
        }
        assert!(!glides(&tree(1, 3), 99), "a row that is not there");
    }
}
