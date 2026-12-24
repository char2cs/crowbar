use std::collections::HashSet;
use std::time::Instant;

use gpui::{Context, ScrollHandle, point, px};
use sidebar::{Mode, ProjectId, Row, RowId, ScopeSync};
use ui::Motion;

use crate::panels::Extents;
use crate::panels::chats::tree::arrivals::Arrivals;
use crate::panels::chats::visible::ShownRows;
use crate::sidebar::{ROW_PITCH, Sidebar};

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
) -> Option<f32> {
    if top < shown_from || view < ROW_PITCH {
        return Some(top);
    }
    let end = top + ROW_PITCH;
    (end > shown_from + view).then_some(end - view)
}

fn bring_into_view(
    handle: &ScrollHandle,
    shown: &ShownRows,
    at: usize,
) {
    let Some(line) = shown.shown.position(at) else {
        return;
    };
    let lines = Extents::Uniform {
        pitch: ROW_PITCH,
        count: shown.lines(),
    };
    let top = lines.top_of(line);
    let view = f32::from(handle.bounds().size.height);
    let shown_from = -f32::from(handle.offset().y);
    let Some(wanted) = offset_to_show(top, (shown_from, view)) else {
        return;
    };
    handle.set_offset(point(px(0.0), px(-wanted)));
}

impl Sidebar {
    pub(super) fn follow_arrival(
        &mut self,
        project: &ProjectId,
        time: (Instant, Motion),
        cx: &mut Context<'_, Self>,
    ) {
        if self.lists.folds.is_moving(time) {
            return;
        }
        let named = self.inline.as_ref().map(|field| field.row.clone());
        let wanted = named.or_else(|| self.data.current_chat());
        let listed = self.listed();
        let Some((_, space)) = listed.iter().find(|(listed, _)| &listed.id == project) else {
            return;
        };
        if space.sync != ScopeSync::Ready {
            return;
        }
        let rows = &space.rows;
        let at = (&listed, &rows[..]);
        let spaces = &mut self.lists.arrivals;
        let arrived = Arrivals::arrived(spaces, project, at, wanted.as_ref());
        let Some(id) = arrived else {
            return;
        };
        let Some(at) = rows.iter().position(|row| row.id == id) else {
            return;
        };
        if self.unfold_above(rows, at, cx) {
            Arrivals::wait(&mut self.lists.arrivals, project, id);
            return;
        }
        let Some(shown) = self.shown_rows(project, HashSet::new()) else {
            return;
        };
        bring_into_view(&self.scrolls.of_space(project), &shown, at);
    }

    fn unfold_above(
        &mut self,
        rows: &[Row],
        at: usize,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let above = ancestors_of(rows, at);
        if !self.tree.folded().any(|id| above.contains(id)) {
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
        let Some(project) = self.data.active_project() else {
            return;
        };
        let Some(space) = self.active_listed() else {
            return;
        };
        let rows = space.rows();
        let Some(at) = rows.iter().position(|row| &row.id == folder) else {
            return;
        };
        self.tree.unfold(&ancestors_of(rows, at));
        self.choose_mode(Mode::Chats, cx);
        let Some(shown) = self.shown_rows(&project, HashSet::new()) else {
            return;
        };
        bring_into_view(&self.scrolls.of_space(&project), &shown, at);
        self.changed(cx);
    }
}

#[cfg(test)]
mod tests {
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
            this.tree.toggle_fold(&RowId::from("folder"));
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
            this.tree.toggle_fold(&RowId::from("folder"));
            this.reveal_folder(&RowId::from("ghost"), cx);
        });
        assert!(folded(&sidebar, cx, "folder"));
    }

    fn at_rest(cx: &gpui::App) -> (Instant, Motion) {
        (Instant::now(), Motion::of(cx))
    }

    #[gpui::test]
    fn a_tree_still_landing_is_not_taken_as_the_first_listing(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let project = sidebar.read_with(cx, |this, _| this.data.active_project());
        let project = project.expect("a space");
        recorder.fill(project.as_str(), Vec::new());
        recorder.await_tree(project.clone());
        sidebar.update(cx, |this, cx| {
            this.lists.arrivals = crate::panels::BySpace::default();
            this.data_changed(cx);
            this.follow_arrival(&project, at_rest(cx), cx);
        });
        recorder.land_trees();
        let rows = vec![
            Row::new("folder", sidebar::RowKind::Folder, 0, "folder"),
            Row::new("child", sidebar::RowKind::Chat, 1, "child"),
        ];
        recorder.fill(project.as_str(), rows);
        recorder.make_current("child");
        sidebar.update(cx, |this, cx| {
            this.tree.toggle_fold(&RowId::from("folder"));
            this.data_changed(cx);
            this.follow_arrival(&project, at_rest(cx), cx);
        });
        assert!(folded(&sidebar, cx, "folder"), "nothing here was just made");
    }

    #[test]
    fn a_row_out_of_view_scrolls_just_far_enough_to_show_it() {
        const CASES: [(f32, Option<f32>); 3] =
            [(40.0, Some(40.0)), (400.0, None), (800.0, Some(440.0))];
        for (top, wanted) in CASES {
            assert_eq!(offset_to_show(top, (200.0, 400.0)), wanted, "{top}");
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
