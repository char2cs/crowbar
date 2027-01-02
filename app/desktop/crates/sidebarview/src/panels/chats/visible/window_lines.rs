mod frame;
mod pass;

pub(crate) use frame::Frame;

use std::collections::HashSet;
use std::ops::Range;
use std::rc::Rc;
use std::time::Instant;

use gpui::{AnyElement, App, Context, Div, IntoElement, ParentElement, Styled, div, px};
use sidebar::{Editing, Nesting, Presence, Row, VisibleRow};

use ui::Theme;

use crate::panels::ReasonFit;
use crate::panels::chats::reorder::RowDrag;
use crate::panels::chats::row_elements::{RowGestures, RowInput, Trailing};
use crate::panels::chats::row_kinds::{OperationRow, TreeRow, removing_element};
use crate::panels::chats::tree::{FoldLine, GLIDE_ROWS, nest, resting_share};
use crate::panels::chats::visible::region::widen;
use crate::sidebar::{INDENT_STEP, ROW_MARGIN_X, Sidebar, reason_height, row_pitch};
use pass::{Layout, Pass};

fn pitched(
    element: AnyElement,
    pitch: f32,
) -> Div {
    div()
        .flex()
        .flex_col()
        .flex_none()
        .w_full()
        .h(px(pitch))
        .child(element)
}

fn shifted(
    line: Div,
    (steps, share): (f32, f32),
    height: f32,
) -> AnyElement {
    let moved = div().ml(px(steps * INDENT_STEP)).child(line);
    pitched(moved.into_any_element(), height * share)
        .overflow_hidden()
        .opacity(share)
        .into_any_element()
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
        let scale = Theme::app(cx).ui_scale();
        let pitch = row_pitch(scale);
        let mut pass = Pass {
            frame,
            layout: (&handler, frame.width, &me),
            seen: HashSet::new(),
            pitch,
            fit: ReasonFit::of(frame.width, cx),
        };
        let lines: Vec<FoldLine> = range
            .filter_map(|line| self.line_at(&mut pass, line, cx))
            .collect();
        self.lists.folds.keep_seen(&pass.seen, frame.time);
        nest(lines, pitch)
    }

    fn line_at(
        &mut self,
        pass: &mut Pass<'_>,
        line: usize,
        cx: &App,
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
        let lines = self.lists.reasons.borrow_mut().in_tree(&row, pass.fit, cx);
        Some(self.fold_line((row, visible, share, lines), pass))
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
        entry: (Row, VisibleRow, Option<f32>, u8),
        pass: &Pass<'_>,
    ) -> FoldLine {
        let (row, visible, share, lines) = entry;
        let time = pass.frame.time;
        let unfolded = share.unwrap_or_else(|| resting_share(visible.expansion));
        let fold = self.lists.folds.moves(&row.id, time).then_some(unfolded);
        let height = pass.pitch + reason_height(lines, pass.fit.ui_scale);
        let moves = &pass.frame.moves;
        let moved = (!moves.is_empty()).then(|| (moves.steps_of(&row), moves.share_of(&row.id)));
        let depth = row.depth;
        let line = pitched(
            self.row_element((row, visible, unfolded, lines), time.0, pass.layout),
            height,
        );
        FoldLine {
            depth,
            fold,
            element: match moved {
                Some(moved) => shifted(line, moved, height),
                None => line.into_any_element(),
            },
        }
    }

    fn row_element(
        &self,
        entry: (Row, VisibleRow, f32, u8),
        now: Instant,
        layout: Layout<'_>,
    ) -> AnyElement {
        let ((row, visible, unfolded, lines), (handler, width, me)) = (entry, layout);
        let handler = Rc::clone(handler);
        if let Some(hold) = visible.removal {
            return removing_element((row, hold), now, handler);
        }
        if row.draws_as_operation() {
            return OperationRow::element(row, handler, (lines, Some(self.row_bounds.clone())));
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
            reason_lines: lines,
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
    use sidebar::RowKind;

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
