use std::collections::BTreeSet;

use crate::session::chats::departure::cause::Cause;
use crate::session::chats::departure::lineage::Lineage;
use crate::session::chats::entry::Place;
use crate::session::chats::entry::Row;

#[derive(Debug)]
pub(super) struct Taking<'a> {
    pub(super) rows: &'a [Row],
    pub(super) root: usize,
    pub(super) cause: Cause<'a>,
    pub(super) lineage: &'a Lineage,
}

impl Taking<'_> {
    pub(super) fn gone(&self) -> BTreeSet<usize> {
        (0..self.rows.len()).fold(BTreeSet::from([self.root]), |mut gone, at| {
            gone.extend(self.takes(at, &gone).then_some(at));
            gone
        })
    }

    fn takes(
        &self,
        at: usize,
        gone: &BTreeSet<usize>,
    ) -> bool {
        let (Some(row), Some(root)) = (self.rows.get(at), self.rows.get(self.root)) else {
            return false;
        };
        if !row.is_plain_thread() {
            return self.cause.takes_owned(root, row) && self.lineage.is_filed_in(at, self.root);
        }
        let above = self.lineage.parent(at);
        let follows = above.is_some_and(|above| gone.contains(&above));
        follows && self.cause.takes_threads() && row.place == Place::Held
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::chats::entry::RowKind;

    fn gone_from(
        rows: &[Row],
        cause: Cause<'_>,
    ) -> BTreeSet<usize> {
        let taking = Taking {
            rows,
            root: 0,
            cause,
            lineage: &Lineage::of(rows),
        };
        taking.gone()
    }

    #[test]
    fn a_thread_goes_with_the_one_above_it_unless_it_still_waits_to_be_placed() {
        let drawn = [
            ("root", 0),
            ("sub", 1),
            ("deep", 2),
            ("waits", 1),
            ("next", 0),
        ];
        let mut rows = drawn.map(|(id, depth)| Row::new(id, RowKind::Chat, depth, id));
        rows[3].place = Place::Waiting;
        let gone = |cause| gone_from(&rows, cause);
        assert_eq!(gone(Cause::Thread), [0, 1, 2].into());
        assert_eq!(gone(Cause::Folder), [0].into());
    }
}
