use std::collections::HashSet;

use serde::Serialize;
use sidebar::{ActiveSpace, Activity, Expansion, Lock, Nesting, Row, Tree};

use crate::automation::snapshot::row_activity::RowActivity;
use crate::automation::snapshot::row_state::RowState;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct TreeEntry {
    id: String,
    label: String,
    depth: u8,
    visible: bool,
    state: Vec<RowState>,
    activity: RowActivity,
}

impl TreeEntry {
    pub(crate) fn listed<S: ActiveSpace>(
        source: &S,
        (tree, chat): (&Tree, Option<&str>),
    ) -> Vec<Self> {
        let Some(space) = source.active_project() else {
            return Vec::new();
        };
        Self::of_rows(&source.tree(&space).rows, (tree, chat))
    }

    fn of_rows(
        rows: &[Row],
        (tree, chat): (&Tree, Option<&str>),
    ) -> Vec<Self> {
        let shown = tree.shown(rows, &HashSet::new());
        rows.iter()
            .enumerate()
            .map(|(index, row)| Self::of(row, (tree, chat), shown.position(index)))
            .collect()
    }

    fn of(
        row: &Row,
        (tree, chat): (&Tree, Option<&str>),
        position: Option<usize>,
    ) -> Self {
        let open = row.nesting == Nesting::Parent && tree.expansion_of(row) == Expansion::Expanded;
        let facts = [
            (chat == Some(row.id.as_str()), RowState::Selected),
            (row.lock == Lock::Locked, RowState::Disabled),
            (open, RowState::Expanded),
            (row.activity == Activity::Working, RowState::Busy),
        ];
        Self {
            id: row.id.as_str().to_owned(),
            label: row.label.clone(),
            depth: row.depth,
            visible: position.is_some(),
            activity: RowActivity::of(row),
            state: facts
                .into_iter()
                .filter_map(|(holds, state)| holds.then_some(state))
                .collect(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use sidebar::RowKind;

    fn row(
        activity: Activity,
        lock: Lock,
        nesting: Nesting,
    ) -> Row {
        Row {
            activity,
            lock,
            nesting,
            ..Row::new("c1", RowKind::Chat, 1, "Fix")
        }
    }

    #[test]
    fn a_row_lists_the_states_it_holds() {
        let cases = [
            (Activity::Idle, Lock::Unlocked, Nesting::Leaf, None, vec![]),
            (
                Activity::Working,
                Lock::Locked,
                Nesting::Leaf,
                Some("c1"),
                vec![RowState::Selected, RowState::Disabled, RowState::Busy],
            ),
            (
                Activity::Idle,
                Lock::Unlocked,
                Nesting::Parent,
                Some("c2"),
                vec![RowState::Expanded],
            ),
        ];
        for (activity, lock, nesting, chat, expected) in cases {
            let entry = TreeEntry::of(
                &row(activity, lock, nesting),
                (&Tree::default(), chat),
                Some(0),
            );
            assert_eq!(entry.state, expected, "{activity:?} {lock:?} {nesting:?}");
            let named = [RowActivity::Idle, RowActivity::Working]
                [usize::from(activity == Activity::Working)];
            assert_eq!(entry.activity, named, "{activity:?}");
            assert_eq!(
                (entry.id.as_str(), entry.label.as_str(), entry.depth),
                ("c1", "Fix", 1)
            );
        }
    }

    #[test]
    fn the_rows_under_a_folded_parent_are_not_visible() {
        let repo = Row {
            nesting: Nesting::Parent,
            ..Row::new("repo", RowKind::RepoHeader, 0, "demo")
        };
        let rows = [repo, Row::new("c1", RowKind::Chat, 1, "Fix")];
        let open = TreeEntry::of_rows(&rows, (&Tree::default(), None));
        let folded = sidebar::Preferences {
            folded: vec!["repo".to_owned()],
            ..sidebar::Preferences::default()
        }
        .tree();
        let closed = TreeEntry::of_rows(&rows, (&folded, None));
        let seen =
            |entries: &[TreeEntry]| entries.iter().map(|row| row.visible).collect::<Vec<_>>();
        assert_eq!(seen(&open), [true, true], "open");
        assert_eq!(seen(&closed), [true, false], "folded");
    }
}
