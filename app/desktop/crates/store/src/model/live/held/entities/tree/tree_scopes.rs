use std::collections::{HashMap, HashSet};

const TREE_SCOPE_PREFIX: &str = "space:";

pub(in super::super) type RowKey = (String, String);

pub(in super::super) fn is_tree_scope(scope: &str) -> bool {
    scope.starts_with(TREE_SCOPE_PREFIX)
}

#[derive(Debug, Clone, Default)]
pub(in super::super) struct TreeScopes {
    synced: HashSet<String>,
    landing: HashMap<String, HashSet<RowKey>>,
    held: HashMap<String, HashSet<RowKey>>,
}

impl TreeScopes {
    pub(in super::super) fn hold(
        &mut self,
        scope: &str,
        key: RowKey,
    ) {
        if !self.synced.contains(scope) {
            self.landing
                .entry(scope.to_owned())
                .or_default()
                .insert(key.clone());
        }
        self.held.entry(scope.to_owned()).or_default().insert(key);
    }

    pub(in super::super) fn release(
        &mut self,
        scope: &str,
        key: &RowKey,
    ) {
        if let Some(held) = self.held.get_mut(scope) {
            held.remove(key);
        }
    }

    pub(in super::super) fn land(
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

    pub(in super::super) fn reopen(
        &mut self,
        scope: &str,
    ) {
        self.synced.remove(scope);
        self.landing.remove(scope);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    enum Step {
        Hold(&'static str, &'static str),
        Release(&'static str, &'static str),
        Reopen(&'static str),
        Land(&'static str),
    }

    use Step::{Hold, Land, Release, Reopen};

    fn key(id: &str) -> RowKey {
        ("folder".to_owned(), id.to_owned())
    }

    fn last_stale(steps: &[Step]) -> Vec<RowKey> {
        let mut scopes = TreeScopes::default();
        let mut stale = Vec::new();
        for step in steps {
            match step {
                Hold(scope, id) => scopes.hold(scope, key(id)),
                Release(scope, id) => scopes.release(scope, &key(id)),
                Reopen(scope) => scopes.reopen(scope),
                Land(scope) => stale = scopes.land(scope),
            }
        }
        stale
    }

    type Case = (&'static str, Vec<Step>, Vec<RowKey>);

    fn cases() -> [Case; 3] {
        [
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
    fn only_a_spaces_scope_carries_a_tree() {
        let cases = [
            ("space:s", true),
            ("spaces", false),
            ("files:w", false),
            ("", false),
        ];
        for (scope, expected) in cases {
            assert_eq!(is_tree_scope(scope), expected, "{scope}");
        }
    }
}
