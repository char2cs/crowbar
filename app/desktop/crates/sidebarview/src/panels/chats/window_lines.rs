mod frame;
mod pass;

pub(crate) use frame::Frame;

use std::collections::HashSet;
use std::ops::Range;
use std::rc::Rc;
use std::time::Instant;

use gpui::{AnyElement, Context, IntoElement, ParentElement, Styled, div, px};
use sidebar::{
    Command, Editing, Expansion, Nesting, Presence, Row, RowKind, SpaceIcon, VisibleRow, Worktree,
};

use crate::panels::chats::folds::{FoldLine, GLIDE_ROWS, nest, resting_share};
use crate::panels::chats::kinds::{OperationRow, TreeRow, removing_element};
use crate::panels::chats::parts::{RowGestures, RowInput, Trailing};
use crate::panels::chats::region::widen;
use crate::panels::chats::reorder::RowDrag;
use crate::panels::chats::shown_cache::{Line, ShownRows};
use crate::sidebar::{INDENT_STEP, ROW_MARGIN_X, ROW_PITCH, RowHandler, Sidebar};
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
    pub(super) fn window_lines(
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
        let position = match shown.at(line)? {
            Line::Row(position) => position,
            Line::Draft => return self.draft_line(shown, pass.layout.0),
        };
        let index = shown.shown.index(position)?;
        let row = shown.rows().get(index)?;
        let visible = shown.shown.entry(&self.tree, shown.rows(), position)?;
        let share = self.window_share((row, index, position), pass);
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

    fn draft_line(
        &self,
        shown: &ShownRows,
        handler: &RowHandler,
    ) -> Option<FoldLine> {
        let owner = shown.rows().get(shown.draft.as_ref()?.owner)?;
        Some(FoldLine {
            depth: owner.depth + 1,
            fold: None,
            element: pitched(self.draft_below(owner, handler)?),
        })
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
        if row.operation.is_some() {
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
        }
        .into_any_element()
    }

    fn edits_icon_of(
        &self,
        row: &Row,
    ) -> bool {
        let command = Command::SetRepoIcon {
            row: row.id.clone(),
            icon: SpaceIcon::Default,
        };
        row.kind == RowKind::RepoHeader && self.data.serves(&command)
    }

    fn input_for(
        &self,
        row: &Row,
    ) -> Option<RowInput> {
        let edit = self.inline.as_ref().filter(|edit| edit.row == row.id)?;
        let trailing = match self.tree.editing() {
            Editing::Renaming(_) => Trailing::Kept,
            Editing::Branching(_) => Trailing::Hidden,
            _ => return None,
        };
        Some(RowInput {
            field: edit.input.clone(),
            error: edit.error.clone(),
            trailing,
        })
    }

    fn draft_below(
        &self,
        parent: &Row,
        handler: &RowHandler,
    ) -> Option<AnyElement> {
        let Editing::Drafting(owner) = self.tree.editing() else {
            return None;
        };
        let edit = self.inline.as_ref().filter(|edit| &edit.row == owner)?;
        if owner != &parent.id {
            return None;
        }
        let id = format!("draft:{}", parent.id.as_str());
        let mut draft = Row::new(id, RowKind::Branch, parent.depth + 1, "");
        draft.worktree = Worktree::Owned;
        let input = RowInput {
            field: edit.input.clone(),
            error: edit.error.clone(),
            trailing: Trailing::Hidden,
        };
        let handler = Rc::clone(handler);
        let expansion = Expansion::Expanded;
        Some(
            TreeRow {
                row: Rc::new(draft),
                expansion,
                unfolded: resting_share(expansion),
                input: Some(input),
                handler,
                drag: RowDrag::default(),
                bounds: self.row_bounds.clone(),
                width: 0.0,
                icon_editing: None,
                gestures: RowGestures::Own,
            }
            .into_any_element(),
        )
    }
}

#[cfg(test)]
mod tests {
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
