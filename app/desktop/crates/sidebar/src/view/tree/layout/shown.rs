use std::collections::HashSet;

use crate::session::Attention;
use crate::session::Expansion;
use crate::session::Nesting;
use crate::session::Row;
use crate::session::RowId;
use crate::view::tree::Tree;
use crate::view::tree::VisibleRow;
use crate::view::tree::removal::Deadline;

use crate::view::tree::layout::lines::Lines;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Shown(Lines);

impl Shown {
    #[must_use]
    pub fn len(&self) -> usize {
        self.0.len()
    }

    #[must_use]
    pub fn is_empty(&self) -> bool {
        self.len() == 0
    }

    #[must_use]
    pub fn index(
        &self,
        at: usize,
    ) -> Option<usize> {
        self.0.index(at)
    }

    #[must_use]
    pub fn position(
        &self,
        index: usize,
    ) -> Option<usize> {
        self.0.position(index)
    }

    #[must_use]
    pub fn entry(
        &self,
        tree: &Tree,
        rows: &[Row],
        at: usize,
    ) -> Option<VisibleRow> {
        let index = self.index(at)?;
        let mut entry = tree.entry(index, rows.get(index)?);
        if entry.expansion == Expansion::Collapsed {
            entry.inside = Attention::below(rows, index);
        }
        Some(entry)
    }
}

impl Tree {
    #[must_use]
    pub fn shown(
        &self,
        rows: &[Row],
        held: &HashSet<RowId>,
    ) -> Shown {
        let folds_nothing =
            self.folded.is_empty() && !rows.iter().any(|row| row.starts == Expansion::Collapsed);
        if folds_nothing && self.removals.tray().is_empty() {
            return Shown(Lines::Every(rows.len()));
        }
        let mut hidden_below: Option<u8> = None;
        let indices = rows
            .iter()
            .enumerate()
            .filter(|(_, row)| !self.is_hidden(row, held, &mut hidden_below))
            .filter(|(_, row)| !self.is_dropped(row))
            .filter_map(|(index, _)| u32::try_from(index).ok())
            .collect();
        Shown(Lines::Some(indices))
    }

    fn is_hidden(
        &self,
        row: &Row,
        held: &HashSet<RowId>,
        hidden_below: &mut Option<u8>,
    ) -> bool {
        if hidden_below.is_some_and(|depth| row.depth > depth) {
            return true;
        }
        let folded =
            row.nesting == Nesting::Parent && self.is_folded(row) && !held.contains(&row.id);
        let held_by_tray =
            !self.removals.tray().is_empty() && self.removals.tray().get(&row.id).is_some();
        *hidden_below = (folded || held_by_tray).then_some(row.depth);
        false
    }

    fn is_dropped(
        &self,
        row: &Row,
    ) -> bool {
        if self.removals.tray().is_empty() {
            return false;
        }
        let hold = self.removals.tray().get(&row.id);
        hold.is_some_and(|hold| hold.deadline == Deadline::Committed)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::RowKind;

    fn rows(count: usize) -> Vec<Row> {
        let mut repo = Row::new("repo", RowKind::Folder, 0, "demo");
        repo.nesting = Nesting::Parent;
        let chats = (0..count).map(|n| Row::new(format!("c{n}"), RowKind::Chat, 1, "Chat"));
        std::iter::once(repo).chain(chats).collect()
    }

    fn lines(
        shown: &Shown,
        tree: &Tree,
        rows: &[Row],
    ) -> Vec<usize> {
        let entries = (0..shown.len()).filter_map(|at| shown.entry(tree, rows, at));
        entries.map(|entry| entry.index).collect()
    }

    fn folded(ids: &[&str]) -> Tree {
        let mut tree = Tree::default();
        for id in ids {
            tree.toggle_fold(&Row::new(*id, RowKind::Folder, 0, *id));
        }
        tree
    }

    #[test]
    fn what_a_fold_and_a_held_fold_leave_is_listed_by_the_shown_lines() {
        let cases = [
            (5, &[][..], &[][..], Lines::Every(6)),
            (2, &["repo"][..], &[][..], Lines::Some(vec![0])),
            (2, &["repo"][..], &["repo"][..], Lines::Some(vec![0, 1, 2])),
        ];
        for (chats, folds, held, expected) in cases {
            let rows = rows(chats);
            let held: HashSet<RowId> = held.iter().map(|id| RowId::from(*id)).collect();
            assert_eq!(folded(folds).shown(&rows, &held), Shown(expected));
        }
    }

    #[test]
    fn a_row_folded_at_the_start_hides_its_rows_in_a_tree_with_no_choices_yet() {
        let mut rows = rows(2);
        rows[0].starts = Expansion::Collapsed;
        let shown = Tree::default().shown(&rows, &HashSet::new());
        assert_eq!(shown, Shown(Lines::Some(vec![0])));
    }

    #[test]
    fn a_fold_lists_the_rows_it_leaves_and_finds_them_both_ways() {
        let mut rows = rows(5);
        rows.push(Row::new("sibling", RowKind::Folder, 0, "other"));
        let mut tree = Tree::default();
        tree.toggle_fold(&rows[0]);
        let shown = tree.shown(&rows, &HashSet::new());
        assert_eq!(lines(&shown, &tree, &rows), vec![0, 6]);
        assert_eq!((shown.index(1), shown.position(6)), (Some(6), Some(1)));
        assert_eq!(shown.position(3), None, "a hidden row has no line");
        let entry = shown.entry(&tree, &rows, 0).expect("the folded repo");
        assert_eq!(entry.expansion, Expansion::Collapsed);
        assert_eq!(shown.entry(&tree, &rows, 2), None, "past the lines");
    }
}
