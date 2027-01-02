use std::collections::HashSet;

use crate::session::Departure;
use crate::session::Row;
use crate::session::RowId;
use crate::view::tree::Tree;
use crate::view::tree::removal::Hold;

impl Tree {
    #[must_use]
    pub fn drawn(
        &self,
        rows: &[Row],
        closing: &HashSet<RowId>,
    ) -> Option<Vec<Row>> {
        self.removals.tray().holds().fold(None, |drawn, hold| {
            let settled = departure(drawn.as_deref().unwrap_or(rows), hold)
                .map(|departure| departure.settled(closing));
            settled.or(drawn)
        })
    }

    #[must_use]
    pub fn leaving(
        &self,
        rows: &[Row],
    ) -> HashSet<RowId> {
        let holds = self.removals.tray().holds();
        holds
            .filter_map(|hold| departure(rows, hold))
            .flat_map(|departure| departure.taken())
            .collect()
    }
}

fn departure<'a>(
    rows: &'a [Row],
    hold: &'a Hold,
) -> Option<Departure<'a>> {
    Departure::of(rows, &hold.row, hold.run.as_ref())
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use super::*;
    use crate::session::{Nesting, RowKind};

    fn rows() -> Vec<Row> {
        let mut repo = Row::new("repo", RowKind::Folder, 0, "demo");
        repo.nesting = Nesting::Parent;
        let mut main = Row::new("main", RowKind::Folder, 1, "main");
        main.nesting = Nesting::Parent;
        vec![
            repo,
            main,
            Row::new("chat", RowKind::Chat, 2, "Untitled"),
            Row::new("other", RowKind::Chat, 1, "Other"),
        ]
    }

    fn drawn_ids(
        state: &Tree,
        rows: &[Row],
    ) -> Vec<(String, u8)> {
        let drawn = state.drawn(rows, &HashSet::new());
        let drawn = drawn.unwrap_or_else(|| rows.to_vec()).into_iter();
        drawn
            .map(|row| (row.id.as_str().to_owned(), row.depth))
            .collect()
    }

    fn held_at(
        ids: &[(&str, u8)],
        held: &[&str],
    ) -> (Vec<Row>, Tree) {
        let rows: Vec<Row> = ids
            .iter()
            .map(|(id, depth)| Row::new(*id, RowKind::Chat, *depth, *id))
            .collect();
        let mut state = Tree::default();
        for row in rows.iter().filter(|row| held.contains(&row.id.as_str())) {
            state.request_removal(row, Instant::now());
        }
        (rows, state)
    }

    #[test]
    fn a_held_folder_counts_down_in_its_place_and_its_rows_move_up_until_it_is_kept() {
        let rows = rows();
        let mut state = Tree::default();
        assert_eq!(state.drawn(&rows, &HashSet::new()), None, "nothing is held");
        let listed = drawn_ids(&state, &rows);
        state.request_removal(&rows[1], Instant::now());
        let drawn = state.drawn(&rows, &HashSet::new()).expect("a held row");
        assert!(
            state.visible(&drawn)[1].removal.is_some(),
            "the held row is drawn as a countdown"
        );
        let depths: Vec<u8> = drawn.iter().map(|row| row.depth).collect();
        assert_eq!(depths, [0, 1, 1, 1], "its chat is beside it");
        assert_eq!(state.leaving(&rows), HashSet::from(["main".into()]));
        state.keep(&rows[1].id);
        assert_eq!(drawn_ids(&state, &rows), listed, "keep restores exactly");
    }

    #[test]
    fn several_held_rows_settle_together() {
        let listed = [("a", 0), ("b", 1), ("c", 0), ("d", 1)];
        let line = |id: &str| (id.to_owned(), 0);
        let (rows, state) = held_at(&listed, &["a", "c"]);
        assert_eq!(drawn_ids(&state, &rows), [line("a"), line("c")]);
        let all = ["a", "b", "c", "d"].map(RowId::from);
        assert_eq!(state.leaving(&rows), HashSet::from(all));
        let (rows, state) = held_at(&listed, &["a", "b"]);
        let kept = [line("a"), line("c"), ("d".to_owned(), 1)];
        assert_eq!(drawn_ids(&state, &rows), kept, "one inside the other");
    }
}
