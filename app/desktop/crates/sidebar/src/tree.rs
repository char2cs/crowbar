mod deletion;
mod editing;
mod file_panel;
mod files_state;
mod inline_inputs;
mod menu_context;
mod removing;
mod reorder;
mod shown;
mod tree_shape;
mod visible_row;

pub use deletion::{
    Confirmation, Deadline, Hold, RemovalKind, RemovalTarget, RemovalTray, Removals, WorkAtRisk,
};
pub use editing::Editing;
pub use files_state::FilesState;
pub use menu_context::MenuContext;
pub use reorder::{DragArm, DropModes, EdgeScroll, FolderTarget, RowTree};
pub use shown::Shown;
pub use tree_shape::TreeShape;
pub use visible_row::VisibleRow;

use std::collections::{BTreeSet, HashSet};

use crate::shell::Expansion;
use crate::shell::Nesting;
use crate::shell::Row;
use crate::shell::RowId;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct Tree {
    pub(crate) folded: BTreeSet<RowId>,
    pub(crate) editing: Editing,
    pub(crate) files: FilesState,
    pub(crate) removals: Removals,
    pub(crate) shape: TreeShape,
}

impl Tree {
    pub(crate) fn with_folded(folded: impl IntoIterator<Item = RowId>) -> Self {
        Self {
            folded: folded.into_iter().collect(),
            ..Self::default()
        }
    }

    pub fn folded(&self) -> impl Iterator<Item = &RowId> {
        self.folded.iter()
    }

    pub fn toggle_fold(
        &mut self,
        row: &RowId,
    ) {
        self.shape.change();
        if !self.folded.remove(row) {
            self.folded.insert(row.clone());
        }
    }

    pub fn unfold(
        &mut self,
        rows: &[RowId],
    ) {
        self.shape.change();
        self.folded.retain(|folded| !rows.contains(folded));
    }

    pub fn reconcile<'a>(
        &mut self,
        rows: impl IntoIterator<Item = &'a RowId>,
    ) {
        self.shape.change();
        if self.folded.is_empty() && self.removals.tray().is_empty() {
            return;
        }
        let tray = self.removals.tray();
        let wanted = |id: &RowId| self.folded.contains(id) || tray.get(id).is_some();
        let found: HashSet<&RowId> = rows.into_iter().filter(|id| wanted(id)).collect();
        self.removals.release_gone(|id| found.contains(id));
        self.folded.retain(|id| found.contains(id));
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
        if row.nesting == Nesting::Parent {
            return self.expansion_of_parent(&row.id);
        }
        Expansion::Expanded
    }

    pub fn expansion_of_parent(
        &self,
        row: &RowId,
    ) -> Expansion {
        if self.folded.contains(row) {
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
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::{Duration, Instant};

    use super::*;
    use crate::shell::RowKind;
    use crate::tree::deletion::Confirmation;
    use crate::tree::deletion::RemovalTarget;
    use crate::tree::deletion::RemovalTray;

    fn rows() -> Vec<Row> {
        let mut repo = Row::new("repo", RowKind::RepoHeader, 0, "demo");
        repo.nesting = Nesting::Parent;
        let mut main = Row::new("main", RowKind::Branch, 1, "main");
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

    fn toggled(ids: &[&str]) -> Tree {
        let mut state = Tree::default();
        for id in ids {
            state.toggle_fold(&RowId::from(*id));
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

    #[test]
    fn unfolding_rows_leaves_the_other_folds() {
        let mut state = toggled(&["main", "repo"]);
        state.unfold(&[RowId::from("main"), RowId::from("absent")]);
        assert_eq!(state.folded, toggled(&["repo"]).folded);
    }

    #[test]
    fn a_draft_unfolds_its_parent() {
        let rows = rows();
        let mut state = Tree::default();
        state.toggle_fold(&rows[1].id);
        state.start_draft(&rows[1].id);
        assert_eq!(indices(&state, &rows), vec![0, 1, 2, 3], "parent unfolded");
        assert_eq!(
            state.editing(),
            &Editing::Drafting(RowId::from("main")),
            "draft open"
        );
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

    #[test]
    fn repositories_ask_and_cancelling_brings_the_row_back() {
        let rows = rows();
        let mut state = Tree::default();
        state.request_removal(&rows[0], Instant::now());
        assert_eq!(
            state.removals.confirmation().map(Confirmation::title),
            Some("Delete repository “demo”?".into()),
            "asks"
        );
        assert_eq!(
            indices(&state, &rows),
            Vec::<usize>::new(),
            "an asking repository hides whole, as develop's does"
        );
        state.removals.cancel();
        assert!(
            state.removals.confirmation().is_none()
                && state.removals.tray().get(&rows[0].id).is_none(),
            "cancelled"
        );
        state.request_removal(&rows[0], Instant::now());
        let accepted = state.removals.accept();
        assert_eq!(
            accepted.map(|confirmation| confirmation.target),
            Some(RemovalTarget::Row(RowId::from("repo"))),
            "accepted"
        );
        assert_eq!(
            indices(&state, &rows),
            Vec::<usize>::new(),
            "repo and children hidden after sending"
        );
    }
}
