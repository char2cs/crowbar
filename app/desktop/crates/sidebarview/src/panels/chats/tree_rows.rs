use std::collections::HashMap;
use std::rc::Rc;
use std::time::Instant;

use gpui::{AnyElement, Context, IntoElement, WeakEntity, Window};
use sidebar::{
    Command, Editing, Expansion, Hold, Nesting, Presence, ProjectTree, Row, RowId, RowKind,
    SpaceIcon, VisibleRow, Worktree,
};
use ui::Motion;

use crate::panels::chats::folds::{FoldLine, nest, resting_share};

use crate::panels::chats::kinds::OperationRow;
use crate::panels::chats::kinds::RemovingRow;
use crate::panels::chats::kinds::TreeRow;
use crate::panels::chats::parts::RowGestures;
use crate::panels::chats::parts::RowInput;
use crate::panels::chats::parts::Trailing;
use crate::panels::chats::reorder::RowDrag;
use crate::sidebar::RowHandler;
use crate::sidebar::Sidebar;
use crate::sidebar::{INDENT_STEP, ROW_MARGIN_X};

type Frame<'a> = (&'a HashMap<RowId, f32>, (Instant, Motion));

fn standing(
    mut row: Row,
    current: Option<&RowId>,
) -> Row {
    if current == Some(&row.id) {
        row.presence = Presence::Current;
    }
    row
}

pub(crate) fn removing_element(
    (row, hold): (Row, Hold),
    now: Instant,
    handler: RowHandler,
) -> AnyElement {
    RemovingRow {
        row,
        hold,
        now,
        handler,
    }
    .into_any_element()
}

impl Sidebar {
    pub(crate) fn tree_rows(
        &mut self,
        tree: &ProjectTree,
        width: f32,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Vec<AnyElement> {
        let handler = Self::row_handler(cx);
        let me = cx.weak_entity();
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        let shares = self.fold_shares(&tree.rows, (now, motion), (window, cx));
        let held = self.folds.closing(now, motion);
        let current = self.data.current_chat();
        let rows: Vec<(Row, VisibleRow)> = self
            .tree
            .visible_holding(&tree.rows, &held)
            .into_iter()
            .filter_map(|visible| Some((tree.rows.get(visible.index)?.clone(), visible)))
            .map(|(row, visible)| (standing(row, current.as_ref()), visible))
            .collect();
        let draft = self.draft_slot(&rows, &handler);
        let (frame, layout) = ((&shares, (now, motion)), (&handler, width, &me));
        let mut lines: Vec<FoldLine> = rows
            .into_iter()
            .map(|entry| self.fold_line(entry, frame, layout))
            .collect();
        if let Some((slot, draft)) = draft {
            lines.insert(slot, draft);
        }
        nest(lines)
    }

    fn fold_line(
        &self,
        entry: (Row, VisibleRow),
        frame: Frame<'_>,
        layout: (&RowHandler, f32, &WeakEntity<Self>),
    ) -> FoldLine {
        let ((row, visible), (shares, at)) = (entry, frame);
        let share = shares.get(&row.id).copied();
        let unfolded = share.unwrap_or_else(|| resting_share(visible.expansion));
        let fold = self.folds.moves(&row.id, at).then_some(unfolded);
        FoldLine {
            depth: row.depth,
            fold,
            element: self.row_element((row, visible, unfolded), at.0, layout),
        }
    }

    fn fold_shares(
        &mut self,
        rows: &[Row],
        at: (Instant, Motion),
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> HashMap<RowId, f32> {
        let shares = rows
            .iter()
            .filter(|row| row.nesting == Nesting::Parent)
            .map(|row| {
                let expansion = self.tree.expansion_of(row);
                (row.id.clone(), self.folds.share(&row.id, expansion, at))
            })
            .collect();
        if self.folds.is_moving(at) {
            cx.on_next_frame(window, |_, _, cx| cx.notify());
        }
        shares
    }

    fn draft_slot(
        &self,
        rows: &[(Row, VisibleRow)],
        handler: &RowHandler,
    ) -> Option<(usize, FoldLine)> {
        let Editing::Drafting(owner) = self.tree.editing() else {
            return None;
        };
        let at = rows.iter().position(|(row, _)| &row.id == owner)?;
        let (parent, _) = rows.get(at)?;
        let end = rows
            .get(at + 1..)?
            .iter()
            .position(|(row, _)| row.depth <= parent.depth)
            .map_or(rows.len(), |after| at + 1 + after);
        let line = FoldLine {
            depth: parent.depth + 1,
            fold: None,
            element: self.draft_below(parent, handler)?,
        };
        Some((end, line))
    }

    fn row_element(
        &self,
        entry: (Row, VisibleRow, f32),
        now: Instant,
        layout: (&RowHandler, f32, &WeakEntity<Self>),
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
    use std::cell::Cell;
    use std::time::Duration;

    use super::*;
    use crate::test_support::prelude::*;

    fn drawn(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> (usize, usize) {
        sidebar.update_in(cx, |this, window, cx| {
            let project = this.data.active_project().expect("an active space");
            let tree = this.data.tree(&project);
            let drawn = this.tree_rows(&tree, 294.0, (window, cx));
            (drawn.len(), tree.rows.len())
        })
    }

    fn clip_height(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> Option<f32> {
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        let clip = cx.debug_bounds("fold-clip");
        clip.map(|bounds| f32::from(bounds.size.height))
    }

    fn rows_below(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
        id: &str,
    ) -> u16 {
        sidebar.read_with(cx, |this, _| {
            let project = this.data.active_project().expect("an active space");
            let rows = this.data.tree(&project).rows;
            let at = rows.iter().position(|row| row.id == RowId::from(id));
            let at = at.expect("the row");
            let below = rows.iter().skip(at + 1);
            let held = below.take_while(|row| row.depth > rows[at].depth);
            u16::try_from(held.count()).expect("a small tree")
        })
    }

    fn foot_top(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> f32 {
        let project = sidebar.read_with(cx, |this, _| this.data.active_project());
        let project = project.expect("a space");
        let selector = format!("foot-new-thread-{}", project.as_str());
        let foot = cx.debug_bounds(selector.leak()).expect("the foot");
        f32::from(foot.top())
    }

    #[gpui::test]
    fn a_folding_subtree_shrinks_inside_one_clip_then_leaves(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let start = Instant::now();
        let time = Rc::new(Cell::new(start));
        let read = Rc::clone(&time);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
        assert_eq!(clip_height(&sidebar, cx), None, "flat at rest");
        let rows = f32::from(rows_below(&sidebar, cx, "demo"));
        let unfolded = foot_top(&sidebar, cx);
        assert!(rows > 0.0, "a subtree to fold");
        sidebar.update(cx, |this, cx| this.toggle_fold(&RowId::from("demo"), cx));
        cx.run_until_parked();
        time.set(start + Duration::from_millis(90));
        let halfway = clip_height(&sidebar, cx).expect("a clip while moving");
        assert!((halfway - rows * 40.0 * 0.5).abs() < 1.0, "{halfway}");
        time.set(start + Duration::from_millis(180));
        assert_eq!(clip_height(&sidebar, cx), None, "flat again");
        let lost = unfolded - foot_top(&sidebar, cx);
        assert!((lost - rows * 40.0).abs() < 1.0, "a row is 40px: {lost}");
    }

    #[gpui::test]
    fn a_fold_toggle_asks_for_its_own_next_frame(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let start = Instant::now();
        let time = Rc::new(Cell::new(start));
        let read = Rc::clone(&time);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
        assert_eq!(clip_height(&sidebar, cx), None, "flat at rest");
        let rows = f32::from(rows_below(&sidebar, cx, "demo"));
        sidebar.update(cx, |this, cx| this.toggle_fold(&RowId::from("demo"), cx));
        cx.run_until_parked();
        time.set(start + Duration::from_millis(90));
        cx.update(Window::simulate_next_frame);
        cx.run_until_parked();
        let clip = cx.debug_bounds("fold-clip").expect("a clip while moving");
        let halfway = f32::from(clip.size.height);
        assert!((halfway - rows * 40.0 * 0.5).abs() < 1.0, "{halfway}");
    }

    #[gpui::test]
    fn every_visible_row_is_drawn(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (shown, listed) = drawn(&sidebar, cx);
        assert!(shown > 0 && shown <= listed + 1);
    }

    #[gpui::test]
    fn a_fork_input_takes_the_final_slot_under_its_parent(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update_in(cx, |this, window, cx| {
            this.start_draft(&RowId::from("folder"), window, cx);
        });
        cx.run_until_parked();
        let bounds = sidebar.read_with(cx, |this, _| this.row_bounds.clone());
        let tops = ["child", "draft:folder"]
            .map(|id| f32::from(bounds.of(&RowId::from(id)).unwrap_or_default().top()));
        assert!(
            tops[1] > tops[0],
            "the input follows the parent's last child, as develop's: {tops:?}"
        );
    }

    #[gpui::test]
    fn folding_a_parent_draws_fewer_rows(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (before, _) = drawn(&sidebar, cx);
        sidebar.update(cx, |this, _| this.tree.toggle_fold(&RowId::from("demo")));
        assert!(drawn(&sidebar, cx).0 < before);
    }
}
