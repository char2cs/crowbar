use std::collections::HashMap;

use crate::session::chats::entry::Row;
use crate::session::chats::entry::RowId;

#[derive(Debug)]
pub(super) struct Lineage {
    parents: Vec<Option<usize>>,
    filed_apart: HashMap<usize, usize>,
}

impl Lineage {
    pub(super) fn of(rows: &[Row]) -> Self {
        let parents = rows.iter().enumerate().scan(Vec::new(), |open, (at, row)| {
            Some(opened_under(open, (row.depth, at)))
        });
        Self {
            parents: parents.collect(),
            filed_apart: filed_apart(rows),
        }
    }

    pub(super) fn parent(
        &self,
        at: usize,
    ) -> Option<usize> {
        self.parents.get(at).copied().flatten()
    }

    pub(super) fn above(
        &self,
        at: usize,
    ) -> impl Iterator<Item = usize> {
        std::iter::successors(self.parent(at), |above| self.parent(*above))
    }

    pub(super) fn filed_apart(
        &self,
        at: usize,
    ) -> Option<usize> {
        self.filed_apart.get(&at).copied()
    }

    pub(super) fn is_filed_in(
        &self,
        at: usize,
        root: usize,
    ) -> bool {
        let filed = |at: usize| self.filed_apart(at).or_else(|| self.parent(at));
        std::iter::successors(filed(at), |above| filed(*above))
            .take(self.parents.len())
            .any(|above| above == root)
    }
}

fn opened_under(
    open: &mut Vec<(u8, usize)>,
    row: (u8, usize),
) -> Option<usize> {
    let parent = open.iter().rposition(|(depth, _)| *depth < row.0);
    let above = parent.and_then(|parent| open.get(parent).copied());
    open.truncate(parent.map_or(0, |parent| parent + 1));
    open.push(row);
    above.map(|(_, at)| at)
}

fn filed_apart(rows: &[Row]) -> HashMap<usize, usize> {
    let index = |id: &RowId| rows.iter().position(|row| &row.id == id);
    rows.iter()
        .enumerate()
        .filter_map(|(at, row)| Some((at, index(row.filed_in.as_ref()?)?)))
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::chats::entry::RowKind;

    fn rows() -> Vec<Row> {
        let drawn = [("a", 0), ("b", 1), ("c", 2), ("d", 1), ("e", 0)];
        let mut rows: Vec<Row> = drawn
            .into_iter()
            .map(|(id, depth)| Row::new(id, RowKind::Chat, depth, id))
            .collect();
        rows[2].filed_in = Some("e".into());
        rows
    }

    #[test]
    fn a_row_knows_the_rows_above_it_and_where_it_is_filed() {
        let lineage = Lineage::of(&rows());
        let above = |at| lineage.above(at).collect::<Vec<_>>();
        assert_eq!(above(2), [1, 0]);
        assert_eq!(above(3), [0]);
        assert!(above(4).is_empty(), "the top level");
        let cases = [(1, 0, true), (2, 0, false), (2, 4, true), (4, 4, false)];
        for (at, root, filed) in cases {
            assert_eq!(lineage.is_filed_in(at, root), filed, "{at} in {root}");
        }
    }
}
