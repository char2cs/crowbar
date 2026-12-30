use std::time::Instant;

use gpui::{Bounds, Context, Pixels, ScrollHandle, point, px};
use sidebar::{Mode, ProjectId, Row, RowId, ScopeSync};
use ui::Motion;

use crate::sidebar::Sidebar;

fn shallower(
    depth: &mut u8,
    above: &Row,
) -> Option<RowId> {
    if above.depth >= *depth {
        return None;
    }
    *depth = above.depth;
    Some(above.id.clone())
}

fn ancestors_of(
    rows: &[Row],
    at: usize,
) -> Vec<RowId> {
    let (Some(row), Some(before)) = (rows.get(at), rows.get(..at)) else {
        return Vec::new();
    };
    let mut depth = row.depth;
    before
        .iter()
        .rev()
        .filter_map(|above| shallower(&mut depth, above))
        .collect()
}

fn offset_to_show(
    top: f32,
    (shown_from, view): (f32, f32),
    pitch: f32,
) -> Option<f32> {
    if top < shown_from || view < pitch {
        return Some(top);
    }
    let end = top + pitch;
    (end > shown_from + view).then_some(end - view)
}

pub(super) fn bring_into_view(
    handle: &ScrollHandle,
    (top, view): (Pixels, Bounds<Pixels>),
    pitch: f32,
) -> bool {
    let into = f32::from(top - view.top());
    let Some(wanted) = offset_to_show(into, (0.0, f32::from(view.size.height)), pitch) else {
        return false;
    };
    let offset = handle.offset();
    handle.set_offset(point(offset.x, offset.y - px(wanted)));
    true
}

impl Sidebar {
    pub(super) fn take_revealed(
        &mut self,
        project: &ProjectId,
        time: (Instant, Motion),
        cx: &mut Context<'_, Self>,
    ) -> Option<RowId> {
        if self.lists.folds.is_moving(time) {
            return None;
        }
        let wanted = self.lists.revealing.clone()?;
        let listed = self.listed();
        let (_, space) = listed.iter().find(|(listed, _)| &listed.id == project)?;
        if space.sync != ScopeSync::Ready {
            return None;
        }
        let at = space.rows.iter().position(|row| row.id == wanted)?;
        if self.unfold_above(&space.rows, at, cx) {
            return None;
        }
        self.lists.revealing.take()
    }

    pub fn reveal_row(
        &mut self,
        row: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.lists.revealing = Some(row.clone());
        cx.notify();
    }

    fn unfold_above(
        &mut self,
        rows: &[Row],
        at: usize,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let above = ancestors_of(rows, at);
        let mut ancestors = rows.iter().filter(|row| above.contains(&row.id));
        if !ancestors.any(|row| self.tree.is_folded(row)) {
            return false;
        }
        self.tree.unfold(&above);
        self.changed(cx);
        let drawn = cx.entity();
        cx.defer(move |cx| drawn.update(cx, |_, cx| cx.notify()));
        true
    }

    pub fn reveal_folder(
        &mut self,
        folder: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(space) = self.active_listed() else {
            return;
        };
        let rows = space.rows();
        let Some(at) = rows.iter().position(|row| &row.id == folder) else {
            return;
        };
        self.tree.unfold(&ancestors_of(rows, at));
        self.choose_mode(Mode::Chats, cx);
        self.lists.revealing = Some(folder.clone());
        self.changed(cx);
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::plain;
    use crate::test_support::prelude::*;

    use super::*;

    fn folded(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
        row: &str,
    ) -> bool {
        sidebar.read_with(cx, |this, _| {
            this.tree.folded().any(|id| id.as_str() == row)
        })
    }

    #[gpui::test]
    fn revealing_a_folder_unfolds_every_row_above_it_and_shows_the_chats(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| {
            this.tree.toggle_fold(&plain("folder"));
            this.set_mode(Mode::Files, cx);
            this.reveal_folder(&RowId::from("child"), cx);
        });
        assert!(!folded(&sidebar, cx, "folder"));
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.shown_mode()),
            Mode::Chats
        );
    }

    #[gpui::test]
    fn revealing_a_folder_the_space_does_not_list_changes_nothing(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| {
            this.tree.toggle_fold(&plain("folder"));
            this.reveal_folder(&RowId::from("ghost"), cx);
        });
        assert!(folded(&sidebar, cx, "folder"));
    }

    #[gpui::test]
    fn revealing_a_row_unfolds_the_rows_that_started_folded_above_it(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let mut group = Row::new("group", sidebar::RowKind::Folder, 0, "group");
        group.nesting = sidebar::Nesting::Parent;
        group.starts = sidebar::Expansion::Collapsed;
        let thread = Row::new("within", sidebar::RowKind::Chat, 1, "Fix");
        recorder.fill("inv", vec![group.clone(), thread]);
        sidebar.update(cx, |this, cx| {
            this.listed.clear();
            cx.notify();
        });
        cx.run_until_parked();
        assert!(sidebar.read_with(cx, |this, _| this.tree.is_folded(&group)));
        sidebar.update(cx, |this, cx| this.reveal_row(&RowId::from("within"), cx));
        cx.run_until_parked();
        assert!(!sidebar.read_with(cx, |this, _| this.tree.is_folded(&group)));
    }

    #[test]
    fn a_row_out_of_view_scrolls_just_far_enough_to_show_it() {
        const CASES: [(f32, Option<f32>); 3] =
            [(40.0, Some(40.0)), (400.0, None), (800.0, Some(440.0))];
        for (top, wanted) in CASES {
            assert_eq!(offset_to_show(top, (200.0, 400.0), 40.0), wanted, "{top}");
        }
    }

    #[test]
    fn the_ancestors_of_a_row_are_the_nearest_shallower_rows_above_it_outward() {
        let rows = [
            Row::new("a", sidebar::RowKind::Folder, 0, "a"),
            Row::new("b", sidebar::RowKind::Folder, 1, "b"),
            Row::new("x", sidebar::RowKind::Folder, 1, "x"),
            Row::new("c", sidebar::RowKind::Folder, 2, "c"),
        ];
        let found = ancestors_of(&rows, 3);
        assert_eq!(found, [RowId::from("x"), RowId::from("a")]);
    }
}
