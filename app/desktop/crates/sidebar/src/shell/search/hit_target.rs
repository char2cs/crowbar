use crate::shell::{Row, RowId};

/// What picking a hit does once its space is selected.
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum HitTarget {
    /// The row opens.
    Opens,
    /// The row only holds others: these rows unfold to show it, outermost first.
    Unfolds(Vec<RowId>),
}

impl HitTarget {
    pub(crate) fn of(
        ancestry: &[&Row],
        row: &Row,
    ) -> Self {
        if !row.is_container() {
            return Self::Opens;
        }
        let outermost = ancestry.iter().rev().copied().chain([row]);
        Self::Unfolds(outermost.map(|row| row.id.clone()).collect())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::{Lock, RowKind};

    const CASES: [(RowKind, Lock, bool); 5] = [
        (RowKind::RepoHeader, Lock::Unlocked, true),
        (RowKind::Folder, Lock::Unlocked, true),
        (RowKind::Branch, Lock::Locked, true),
        (RowKind::Branch, Lock::Unlocked, false),
        (RowKind::Chat, Lock::Unlocked, false),
    ];

    #[test]
    fn a_container_unfolds_down_to_itself_and_anything_else_opens() {
        let above = Row::new("repo", RowKind::RepoHeader, 0, "acme");
        for (kind, lock, holds) in CASES {
            let mut row = Row::new("row", kind, 1, "main");
            row.lock = lock;
            let unfolds = HitTarget::Unfolds(vec![above.id.clone(), row.id.clone()]);
            let found = HitTarget::of(&[&above], &row);
            assert_eq!(found == unfolds, holds, "{kind:?} {lock:?}");
            assert_eq!(found == HitTarget::Opens, !holds, "{kind:?} {lock:?}");
        }
    }
}
