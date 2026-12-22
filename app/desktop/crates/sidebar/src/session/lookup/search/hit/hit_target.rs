use crate::session::{Row, RowId};

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum HitTarget {
    Opens,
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
        let outermost = ancestry.iter().copied().chain([row]);
        Self::Unfolds(outermost.map(|row| row.id.clone()).collect())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::RowKind;

    const CASES: [(RowKind, bool); 2] = [(RowKind::Folder, true), (RowKind::Chat, false)];

    #[test]
    fn a_container_unfolds_down_to_itself_and_anything_else_opens() {
        let above = Row::new("outer", RowKind::Folder, 0, "acme");
        for (kind, holds) in CASES {
            let row = Row::new("row", kind, 1, "main");
            let unfolds = HitTarget::Unfolds(vec![above.id.clone(), row.id.clone()]);
            let found = HitTarget::of(&[&above], &row);
            assert_eq!(found == unfolds, holds, "{kind:?}");
            assert_eq!(found == HitTarget::Opens, !holds, "{kind:?}");
        }
    }
}
