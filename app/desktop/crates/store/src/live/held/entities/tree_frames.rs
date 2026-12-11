use daemonapi::Frame;

use crate::live::held::entities::{Entities, FOLDER, THREAD, put};

const TREE_SCOPE_PREFIX: &str = "space:";

pub(super) fn is_tree_scope(scope: &str) -> bool {
    scope.starts_with(TREE_SCOPE_PREFIX)
}

impl Entities {
    pub(super) fn tree_entity(
        &mut self,
        frame: Frame,
    ) {
        let Frame::Entity {
            scope,
            kind,
            id,
            v,
            data,
            gone,
        } = frame
        else {
            return;
        };
        if kind != FOLDER && kind != THREAD {
            return;
        }
        if gone {
            self.trees.release(&scope, &(kind.clone(), id.clone()));
            return self.forget_tree_row(&kind, &id);
        }
        self.trees.hold(&scope, (kind.clone(), id.clone()));
        let Some(data) = data else {
            return;
        };
        match kind.as_str() {
            FOLDER => put(&mut self.folders, (&id, v), data),
            _ => put(&mut self.threads, (&id, v), data),
        }
    }

    pub(super) fn tree_synced(
        &mut self,
        scope: &str,
    ) {
        for (kind, id) in self.trees.land(scope) {
            self.forget_tree_row(&kind, &id);
        }
    }

    pub(super) fn tree_closed(
        &mut self,
        scope: &str,
    ) {
        self.trees.reopen(scope);
    }

    fn forget_tree_row(
        &mut self,
        kind: &str,
        id: &str,
    ) {
        match kind {
            FOLDER => self.folders.remove(id),
            _ => self.threads.remove(id),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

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
