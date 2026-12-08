use serde::Serialize;
use sidebar::{ActiveSpace, Activity, Expansion, Lock, Nesting, Row, Tree};

use crate::automation::snapshot::row_activity::RowActivity;
use crate::automation::snapshot::row_state::RowState;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct TreeEntry {
    id: String,
    label: String,
    depth: u8,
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
        let rows = source.tree(&space).rows;
        rows.iter().map(|row| Self::of(row, tree, chat)).collect()
    }

    fn of(
        row: &Row,
        tree: &Tree,
        chat: Option<&str>,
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
            let entry = TreeEntry::of(&row(activity, lock, nesting), &Tree::default(), chat);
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
}
