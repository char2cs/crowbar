use crate::session::chats::departure::seat::Seat;
use crate::session::chats::entry::Row;
use crate::session::chats::row_display::Nesting;

#[derive(Debug)]
pub(super) struct Settling<'a> {
    rows: &'a [Row],
    top: Vec<Seat>,
    below: Vec<Vec<Seat>>,
    last: Vec<(Option<usize>, Seat)>,
}

impl<'a> Settling<'a> {
    pub(super) fn of(rows: &'a [Row]) -> Self {
        Self {
            rows,
            top: Vec::new(),
            below: vec![Vec::new(); rows.len()],
            last: Vec::new(),
        }
    }

    pub(super) fn keep_in(
        &mut self,
        parent: Option<usize>,
        at: usize,
    ) {
        self.level(parent).push(Seat::Kept(at));
    }

    pub(super) fn close_in(
        &mut self,
        parent: Option<usize>,
        closing: Option<usize>,
    ) {
        self.level(parent).extend(closing.map(Seat::Closing));
    }

    pub(super) fn append_to(
        &mut self,
        parent: Option<usize>,
        at: usize,
    ) {
        self.last.push((parent, Seat::Kept(at)));
    }

    pub(super) fn rows(mut self) -> Vec<Row> {
        for (parent, seat) in std::mem::take(&mut self.last) {
            self.level(parent).push(seat);
        }
        let top = self.rows.iter().map(|row| row.depth).min();
        self.drawn(&self.top, top.unwrap_or_default())
    }

    fn level(
        &mut self,
        parent: Option<usize>,
    ) -> &mut Vec<Seat> {
        let below = parent.and_then(|parent| self.below.get_mut(parent));
        below.unwrap_or(&mut self.top)
    }

    fn drawn(
        &self,
        level: &[Seat],
        depth: u8,
    ) -> Vec<Row> {
        let seats = level.iter().copied();
        seats
            .flat_map(|seat| match seat {
                Seat::Kept(at) => self.kept(at, depth),
                Seat::Closing(at) => self.at_depth(at, depth).into_iter().collect(),
            })
            .collect()
    }

    fn kept(
        &self,
        at: usize,
        depth: u8,
    ) -> Vec<Row> {
        let below = self.below.get(at).map_or(&[][..], Vec::as_slice);
        let row = self.at_depth(at, depth).map(|row| Row {
            nesting: nesting_over(below),
            ..row
        });
        let rows = row.into_iter();
        rows.chain(self.drawn(below, depth.saturating_add(1)))
            .collect()
    }

    fn at_depth(
        &self,
        at: usize,
        depth: u8,
    ) -> Option<Row> {
        let row = self.rows.get(at)?.clone();
        Some(Row { depth, ..row })
    }
}

fn nesting_over(below: &[Seat]) -> Nesting {
    if below.iter().any(|seat| matches!(seat, Seat::Kept(_))) {
        return Nesting::Parent;
    }
    Nesting::Leaf
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::chats::entry::RowKind;

    #[test]
    fn rows_are_drawn_level_by_level_from_the_depth_the_list_starts_at() {
        let ids = ["repo", "a", "gone", "late", "b"];
        let rows = ids.map(|id| Row::new(id, RowKind::Chat, 1, id));
        let mut settling = Settling::of(&rows);
        settling.keep_in(None, 0);
        settling.keep_in(Some(0), 1);
        settling.close_in(Some(1), Some(2));
        settling.append_to(Some(0), 3);
        settling.keep_in(Some(0), 4);
        let drawn = settling.rows();
        let lines: Vec<_> = drawn
            .iter()
            .map(|row| (row.id.as_str(), row.depth, row.nesting))
            .collect();
        let wanted = [
            ("repo", 1, Nesting::Parent),
            ("a", 2, Nesting::Leaf),
            ("gone", 3, Nesting::Leaf),
            ("b", 2, Nesting::Leaf),
            ("late", 2, Nesting::Leaf),
        ];
        assert_eq!(lines, wanted);
    }
}
