use std::collections::{HashMap, HashSet};

use crate::model::live::held::entities::entity_kind::EntityKind;

const TREE_SCOPE_PREFIX: &str = "space:";
pub(crate) const OPERATIONS_SCOPE: &str = "operations";

pub(crate) type RowKey = (EntityKind, String);

pub(crate) fn tree_scope(space: &str) -> String {
    format!("{TREE_SCOPE_PREFIX}{space}")
}

pub(crate) fn is_tree_scope(scope: &str) -> bool {
    scope.starts_with(TREE_SCOPE_PREFIX) || scope == OPERATIONS_SCOPE
}

#[derive(Debug, Clone, Default)]
pub(crate) struct TreeScopes {
    synced: HashSet<String>,
    landing: HashMap<String, HashSet<RowKey>>,
    held: HashMap<String, HashSet<RowKey>>,
}

impl TreeScopes {
    pub(crate) fn hold(
        &mut self,
        scope: &str,
        key: RowKey,
    ) {
        let collecting = !self.synced.contains(scope) || self.landing.contains_key(scope);
        if collecting {
            self.landing
                .entry(scope.to_owned())
                .or_default()
                .insert(key.clone());
        }
        self.held.entry(scope.to_owned()).or_default().insert(key);
    }

    pub(crate) fn release(
        &mut self,
        scope: &str,
        key: &RowKey,
    ) {
        if let Some(held) = self.held.get_mut(scope) {
            held.remove(key);
        }
    }

    pub(crate) fn land(
        &mut self,
        scope: &str,
    ) -> Vec<RowKey> {
        let landed = self.landing.remove(scope).unwrap_or_default();
        self.synced.insert(scope.to_owned());
        let held = self.held.entry(scope.to_owned()).or_default();
        let stale = held.difference(&landed).cloned().collect();
        held.retain(|key| landed.contains(key));
        stale
    }

    pub(crate) fn has_landed(
        &self,
        scope: &str,
    ) -> bool {
        self.synced.contains(scope)
    }

    pub(crate) fn is_whole(
        &self,
        scope: &str,
    ) -> bool {
        self.has_landed(scope) && !self.landing.contains_key(scope)
    }

    pub(crate) fn forget(
        &mut self,
        scope: &str,
    ) {
        self.synced.remove(scope);
        self.landing.remove(scope);
        self.held.remove(scope);
    }

    pub(crate) fn reopen_all(&mut self) {
        let open = self.synced.iter().chain(self.landing.keys());
        let open: Vec<String> = open.cloned().collect();
        self.landing = open
            .into_iter()
            .map(|scope| (scope, HashSet::new()))
            .collect();
    }

    pub(crate) fn reopen(
        &mut self,
        scope: &str,
    ) {
        self.landing.insert(scope.to_owned(), HashSet::new());
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    enum Step {
        Hold(&'static str, &'static str),
        Release(&'static str, &'static str),
        Reopen(&'static str),
        ReopenAll,
        Land(&'static str),
    }

    use Step::{Hold, Land, Release, Reopen, ReopenAll};

    fn key(id: &str) -> RowKey {
        (EntityKind::Folder, id.to_owned())
    }

    fn last_stale(steps: &[Step]) -> Vec<RowKey> {
        let mut scopes = TreeScopes::default();
        let mut stale = Vec::new();
        for step in steps {
            match step {
                Hold(scope, id) => scopes.hold(scope, key(id)),
                Release(scope, id) => scopes.release(scope, &key(id)),
                Reopen(scope) => scopes.reopen(scope),
                ReopenAll => scopes.reopen_all(),
                Land(scope) => stale = scopes.land(scope),
            }
        }
        stale
    }

    type Case = (&'static str, Vec<Step>, Vec<RowKey>);

    fn lost_link() -> Case {
        (
            "a lost link keeps what is held for the next snapshot to prune",
            vec![
                Hold("space:s", "a"),
                Hold("space:s", "b"),
                Land("space:s"),
                ReopenAll,
                Hold("space:s", "a"),
                Land("space:s"),
            ],
            vec![key("b")],
        )
    }

    fn cases() -> [Case; 4] {
        [
            lost_link(),
            (
                "a second snapshot drops the row it omits",
                vec![
                    Hold("space:s", "a"),
                    Hold("space:s", "b"),
                    Land("space:s"),
                    Reopen("space:s"),
                    Hold("space:s", "a"),
                    Land("space:s"),
                ],
                vec![key("b")],
            ),
            (
                "a delta after the sync is held but joins no snapshot",
                vec![
                    Land("space:s"),
                    Hold("space:s", "a"),
                    Hold("space:s", "b"),
                    Release("space:s", "b"),
                    Reopen("space:s"),
                    Land("space:s"),
                ],
                vec![key("a")],
            ),
            (
                "scopes do not share rows",
                vec![
                    Hold("space:s", "a"),
                    Land("space:s"),
                    Hold("space:t", "b"),
                    Land("space:t"),
                ],
                vec![],
            ),
        ]
    }

    #[test]
    fn a_sync_reports_what_the_snapshot_left_out() {
        for (name, steps, expected) in cases() {
            assert_eq!(last_stale(&steps), expected, "{name}");
        }
    }

    #[test]
    fn a_spaces_tree_and_the_operations_land_with_their_own_sync() {
        let cases = [
            ("space:s", true),
            ("spaces", false),
            ("operations", true),
            ("files:w", false),
            ("", false),
        ];
        for (scope, expected) in cases {
            assert_eq!(is_tree_scope(scope), expected, "{scope}");
        }
    }
}
