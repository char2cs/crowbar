use crate::session::Row;

#[derive(Debug, Clone, Copy)]
pub struct RowTree<'a> {
    rows: &'a [Row],
}

impl<'a> RowTree<'a> {
    pub fn new(rows: &'a [Row]) -> Self {
        Self { rows }
    }

    pub fn parent(
        self,
        index: usize,
    ) -> Option<usize> {
        let depth = self.rows.get(index)?.depth;
        self.rows
            .iter()
            .take(index)
            .rposition(|row| row.depth < depth)
    }

    pub fn children(
        self,
        container: Option<usize>,
    ) -> impl Iterator<Item = usize> + use<'a> {
        (0..self.rows.len()).filter(move |index| self.parent(*index) == container)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::RowKind;

    fn rows() -> Vec<Row> {
        vec![
            Row::new("home", RowKind::Folder, 0, "notes"),
            Row::new("folder", RowKind::Folder, 1, "src"),
            Row::new("chat", RowKind::Chat, 2, "loose"),
            Row::new("after", RowKind::Chat, 0, "home chat"),
        ]
    }

    #[test]
    fn a_row_knows_its_parent_and_children_by_depth() {
        let rows = rows();
        let tree = RowTree::new(&rows);
        assert_eq!(tree.parent(2), Some(1), "parent");
        assert_eq!(tree.parent(3), None, "top level");
        assert_eq!(tree.children(None).collect::<Vec<_>>(), [0, 3], "top level");
        assert_eq!(tree.children(Some(0)).collect::<Vec<_>>(), [1], "folder");
    }
}
