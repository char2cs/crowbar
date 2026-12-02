use std::collections::HashSet;

use crate::shell::Nesting;
use crate::shell::Row;
use crate::shell::RowId;
use crate::tree::Tree;
use crate::tree::VisibleRow;
use crate::tree::deletion::Deadline;

#[derive(Debug, Clone, PartialEq, Eq)]
enum Lines {
    Every(usize),
    Some(Vec<u32>),
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Shown(Lines);

impl Shown {
    #[must_use]
    pub fn len(&self) -> usize {
        match &self.0 {
            Lines::Every(count) => *count,
            Lines::Some(indices) => indices.len(),
        }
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
        match &self.0 {
            Lines::Every(count) => (at < *count).then_some(at),
            Lines::Some(indices) => indices
                .get(at)
                .map(|index| usize::try_from(*index).unwrap_or(usize::MAX)),
        }
    }

    #[must_use]
    pub fn position(
        &self,
        index: usize,
    ) -> Option<usize> {
        match &self.0 {
            Lines::Every(count) => (index < *count).then_some(index),
            Lines::Some(indices) => {
                let index = u32::try_from(index).ok()?;
                indices.binary_search(&index).ok()
            },
        }
    }

    #[must_use]
    pub fn entry(
        &self,
        tree: &Tree,
        rows: &[Row],
        at: usize,
    ) -> Option<VisibleRow> {
        let index = self.index(at)?;
        Some(tree.entry(index, rows.get(index)?))
    }
}

impl Tree {
    #[must_use]
    pub fn shown(
        &self,
        rows: &[Row],
        held: &HashSet<RowId>,
    ) -> Shown {
        if self.folded.is_empty() && self.removals.tray().is_empty() {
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
        let folded = row.nesting == Nesting::Parent
            && self.folded.contains(&row.id)
            && !held.contains(&row.id);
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
        hold.is_some_and(|hold| {
            hold.deadline == Deadline::Committed || hold.kind.needs_confirmation()
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::RowKind;

    fn rows(count: usize) -> Vec<Row> {
        let mut repo = Row::new("repo", RowKind::RepoHeader, 0, "demo");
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

    #[test]
    fn nothing_hidden_lists_every_row_without_naming_them() {
        let rows = rows(5);
        let shown = Tree::default().shown(&rows, &HashSet::new());
        assert_eq!(shown, Shown(Lines::Every(6)));
        assert_eq!(shown.index(5), Some(5));
        assert_eq!(shown.index(6), None, "past the rows");
        assert_eq!(shown.position(5), Some(5));
    }

    #[test]
    fn a_fold_lists_the_rows_it_leaves_and_finds_them_both_ways() {
        let mut rows = rows(5);
        rows.push(Row::new("sibling", RowKind::RepoHeader, 0, "other"));
        let mut tree = Tree::default();
        tree.toggle_fold(&RowId::from("repo"));
        let shown = tree.shown(&rows, &HashSet::new());
        assert_eq!(lines(&shown, &tree, &rows), vec![0, 6]);
        assert_eq!((shown.index(1), shown.position(6)), (Some(6), Some(1)));
        assert_eq!(shown.position(3), None, "a hidden row has no line");
        let entry = shown.entry(&tree, &rows, 0).expect("the folded repo");
        assert_eq!(entry.expansion, crate::shell::Expansion::Collapsed);
        assert_eq!(shown.entry(&tree, &rows, 2), None, "past the lines");
    }

    #[test]
    fn a_held_fold_keeps_its_rows_for_the_glide() {
        let rows = rows(2);
        let mut tree = Tree::default();
        tree.toggle_fold(&RowId::from("repo"));
        let held = HashSet::from([RowId::from("repo")]);
        assert_eq!(tree.shown(&rows, &held).len(), 3);
        assert_eq!(tree.shown(&rows, &HashSet::new()).len(), 1);
    }
}
