mod editing;
mod files;
mod inline_inputs;
mod layout;
mod removal;
mod reorder;

pub use editing::Editing;
pub use files::FilesState;
pub use files::MenuContext;
pub use layout::Shown;
pub use layout::TreeShape;
pub use layout::VisibleRow;
pub use removal::{Confirmation, Deadline, Hold, RemovalKind, RemovalTray, Removals};
pub use reorder::{DragArm, DropModes, EdgeScroll, FolderTarget, RowTree};

use std::collections::{BTreeSet, HashSet};

use crate::session::Attention;
use crate::session::Expansion;
use crate::session::Nesting;
use crate::session::Row;
use crate::session::RowId;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct Tree {
    pub(crate) folded: BTreeSet<RowId>,
    pub(crate) unfolded: BTreeSet<RowId>,
    pub(crate) editing: Editing,
    pub(crate) files: FilesState,
    pub(crate) removals: Removals,
    pub(crate) shape: TreeShape,
}

impl Tree {
    pub(crate) fn restored(
        folded: impl IntoIterator<Item = RowId>,
        unfolded: impl IntoIterator<Item = RowId>,
    ) -> Self {
        Self {
            folded: folded.into_iter().collect(),
            unfolded: unfolded.into_iter().collect(),
            ..Self::default()
        }
    }

    pub fn folded(&self) -> impl Iterator<Item = &RowId> {
        self.folded.iter()
    }

    pub fn unfolded(&self) -> impl Iterator<Item = &RowId> {
        self.unfolded.iter()
    }

    pub fn is_folded(
        &self,
        row: &Row,
    ) -> bool {
        let starts_folded = row.starts == Expansion::Collapsed;
        let folded_at_start = starts_folded && !self.unfolded.contains(&row.id);
        self.folded.contains(&row.id) || folded_at_start
    }

    pub fn toggle_fold(
        &mut self,
        row: &Row,
    ) {
        self.shape.change();
        if !self.is_folded(row) {
            self.unfolded.remove(&row.id);
            self.folded.insert(row.id.clone());
            return;
        }
        self.folded.remove(&row.id);
        if row.starts == Expansion::Collapsed {
            self.unfolded.insert(row.id.clone());
        }
    }

    pub fn unfold(
        &mut self,
        rows: &[RowId],
    ) {
        self.shape.change();
        self.folded.retain(|folded| !rows.contains(folded));
        self.unfolded.extend(rows.iter().cloned());
    }

    pub fn reconcile<'a>(
        &mut self,
        rows: impl IntoIterator<Item = &'a RowId>,
    ) {
        self.shape.change();
        let chosen = !self.folded.is_empty() || !self.unfolded.is_empty();
        if !chosen && self.removals.tray().is_empty() {
            return;
        }
        let tray = self.removals.tray();
        let choice = |id: &RowId| self.folded.contains(id) || self.unfolded.contains(id);
        let wanted = |id: &RowId| choice(id) || tray.get(id).is_some();
        let found: HashSet<&RowId> = rows.into_iter().filter(|id| wanted(id)).collect();
        self.removals.release_gone(|id| found.contains(id));
        self.folded.retain(|id| found.contains(id));
        self.unfolded.retain(|id| found.contains(id));
    }

    pub fn visible(
        &self,
        rows: &[Row],
    ) -> Vec<VisibleRow> {
        self.visible_holding(rows, &HashSet::new())
    }

    pub fn visible_holding(
        &self,
        rows: &[Row],
        held: &HashSet<RowId>,
    ) -> Vec<VisibleRow> {
        let shown = self.shown(rows, held);
        let entries = (0..shown.len()).filter_map(|at| shown.entry(self, rows, at));
        entries.collect()
    }

    pub fn expansion_of(
        &self,
        row: &Row,
    ) -> Expansion {
        if row.nesting == Nesting::Parent && self.is_folded(row) {
            return Expansion::Collapsed;
        }
        Expansion::Expanded
    }

    fn entry(
        &self,
        index: usize,
        row: &Row,
    ) -> VisibleRow {
        VisibleRow {
            index,
            expansion: self.expansion_of(row),
            removal: self.removals.tray().get(&row.id).cloned(),
            inside: Attention::Quiet,
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::{Duration, Instant};

    use super::*;
    use crate::session::RowKind;
    use crate::view::tree::removal::RemovalTray;

    fn rows() -> Vec<Row> {
        let mut repo = Row::new("repo", RowKind::Folder, 0, "demo");
        repo.nesting = Nesting::Parent;
        let mut main = Row::new("main", RowKind::Folder, 1, "main");
        main.nesting = Nesting::Parent;
        vec![
            repo,
            main,
            Row::new("chat", RowKind::Chat, 2, "Untitled"),
            Row::new("other", RowKind::Chat, 1, "Other"),
        ]
    }

    fn indices(
        state: &Tree,
        rows: &[Row],
    ) -> Vec<usize> {
        state.visible(rows).iter().map(|row| row.index).collect()
    }

    type FoldCase = (&'static str, &'static [&'static str], &'static [usize]);

    const FOLD_CASES: &[FoldCase] = &[
        ("all shown", &[], &[0, 1, 2, 3]),
        ("main's chat hidden", &["main"], &[0, 1, 3]),
        ("everything under the repo hidden", &["main", "repo"], &[0]),
        (
            "unfolding restores",
            &["main", "repo", "repo", "main"],
            &[0, 1, 2, 3],
        ),
    ];

    fn plain(id: &str) -> Row {
        Row::new(id, RowKind::Folder, 0, id)
    }

    fn toggled(ids: &[&str]) -> Tree {
        let mut state = Tree::default();
        for id in ids {
            state.toggle_fold(&plain(id));
        }
        state
    }

    #[test]
    fn folding_hides_descendants_only() {
        let rows = rows();
        for (name, toggles, expected) in FOLD_CASES {
            let state = toggled(toggles);
            assert_eq!(indices(&state, &rows), *expected, "{name}");
        }
    }

    type HeldCase = (&'static [&'static str], &'static [usize]);

    #[test]
    fn a_held_row_keeps_its_descendants_listed_while_folded() {
        let rows = rows();
        let state = toggled(&["main", "repo"]);
        let cases: [HeldCase; 3] = [
            (&[], &[0]),
            (&["repo"], &[0, 1, 3]),
            (&["repo", "main"], &[0, 1, 2, 3]),
        ];
        for (held, expected) in cases {
            let held = held.iter().map(|id| RowId::from(*id)).collect();
            let shown = state.visible_holding(&rows, &held);
            let indices: Vec<usize> = shown.iter().map(|row| row.index).collect();
            assert_eq!(indices, expected, "{held:?}");
            assert_eq!(shown[0].expansion, Expansion::Collapsed, "still folded");
        }
    }

    #[test]
    fn reconciling_forgets_the_folds_of_rows_that_are_gone() {
        let rows = rows();
        let mut state = toggled(&["main", "gone"]);
        state.reconcile(rows.iter().map(|row| &row.id));
        assert_eq!(state.folded, toggled(&["main"]).folded);
        let before = state.shape();
        state.reconcile([]);
        assert_ne!(state.shape(), before, "the shape moves with the read");
        assert_eq!(state.folded().count(), 0, "nothing listed, nothing folded");
    }

    fn folded_at_start() -> Vec<Row> {
        let mut rows = rows();
        rows[0].starts = Expansion::Collapsed;
        rows
    }

    type Choice = fn(&mut Tree, &[Row]);

    fn untouched(
        _: &mut Tree,
        _: &[Row],
    ) {
    }

    fn unfold_once(
        state: &mut Tree,
        rows: &[Row],
    ) {
        state.toggle_fold(&rows[0]);
    }

    fn unfold_then_fold(
        state: &mut Tree,
        rows: &[Row],
    ) {
        state.toggle_fold(&rows[0]);
        state.toggle_fold(&rows[0]);
    }

    fn revealed(
        state: &mut Tree,
        rows: &[Row],
    ) {
        state.unfold(std::slice::from_ref(&rows[0].id));
    }

    type Chosen = (&'static str, Choice, &'static [usize]);

    #[test]
    fn a_row_folded_at_the_start_stays_folded_until_this_device_unfolds_it() {
        let cases: [Chosen; 4] = [
            ("never touched", untouched, &[0]),
            ("unfolded", unfold_once, &[0, 1, 2, 3]),
            ("folded again", unfold_then_fold, &[0]),
            ("opened from elsewhere", revealed, &[0, 1, 2, 3]),
        ];
        for (name, choose, expected) in cases {
            let rows = folded_at_start();
            let mut state = Tree::default();
            choose(&mut state, &rows);
            assert_eq!(indices(&state, &rows), expected, "{name}");
        }
    }

    #[test]
    fn an_unfold_outlives_a_read_that_still_lists_the_row() {
        let rows = folded_at_start();
        let mut state = Tree::default();
        state.toggle_fold(&rows[0]);
        state.reconcile(rows.iter().map(|row| &row.id));
        assert_eq!(indices(&state, &rows), [0, 1, 2, 3]);
        state.reconcile([]);
        assert_eq!(
            state.unfolded().count(),
            0,
            "a row that is gone is forgotten"
        );
    }

    #[test]
    fn a_rows_own_fold_holds_after_it_no_longer_starts_folded() {
        let mut rows = folded_at_start();
        let mut state = Tree::default();
        unfold_then_fold(&mut state, &rows);
        rows[0].starts = Expansion::Expanded;
        assert_eq!(indices(&state, &rows), [0]);
    }

    type Inside = (&'static [&'static str], &'static [Attention]);

    #[test]
    fn only_a_folded_row_carries_what_is_wrong_inside_it() {
        let mut rows = rows();
        rows[2].attention = Attention::Waiting;
        let cases: [Inside; 2] = [
            (
                &[],
                &[
                    Attention::Quiet,
                    Attention::Quiet,
                    Attention::Quiet,
                    Attention::Quiet,
                ],
            ),
            (
                &["main"],
                &[Attention::Quiet, Attention::Waiting, Attention::Quiet],
            ),
        ];
        for (folds, expected) in cases {
            let inside: Vec<Attention> = toggled(folds)
                .visible(&rows)
                .iter()
                .map(|row| row.inside)
                .collect();
            assert_eq!(inside, expected, "{folds:?}");
        }
    }

    #[test]
    fn unfolding_rows_leaves_the_other_folds() {
        let mut state = toggled(&["main", "repo"]);
        state.unfold(&[RowId::from("main"), RowId::from("absent")]);
        assert_eq!(state.folded, toggled(&["repo"]).folded);
    }

    #[test]
    fn a_chat_removal_counts_down_keeps_its_slot_and_hides_children() {
        let rows = rows();
        let now = Instant::now();
        let mut state = Tree::default();
        state.request_removal(&rows[1], now);
        let visible = state.visible(&rows);
        assert_eq!(
            visible.iter().map(|row| row.index).collect::<Vec<_>>(),
            vec![0, 1, 3],
            "children hide"
        );
        assert!(
            visible[1].removal.is_some(),
            "the held row is drawn as a countdown"
        );
        state.removals.keep(&rows[1].id);
        assert_eq!(
            indices(&state, &rows),
            vec![0, 1, 2, 3],
            "keep restores exactly"
        );
    }

    #[test]
    fn due_removals_are_sent_and_then_hidden_until_the_tombstone() {
        let rows = rows();
        let now = Instant::now();
        let mut state = Tree::default();
        state.request_removal(&rows[3], now);
        assert!(
            state
                .removals
                .take_due(now + Duration::from_secs(1))
                .is_empty(),
            "too early"
        );
        let due = state.removals.take_due(now + RemovalTray::DRAIN);
        assert_eq!(due, vec![RowId::from("other")], "sent");
        assert_eq!(
            indices(&state, &rows),
            vec![0, 1, 2],
            "committed row hidden"
        );
        state.reconcile(rows[..3].iter().map(|row| &row.id));
        assert!(
            state.removals.tray().get(&rows[3].id).is_none(),
            "tombstone releases the hold"
        );
    }
}
